package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/naming"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/result"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/vote"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/source/poppler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/resultfs"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

// Application is the review-log record of a finished Apply. An approval
// without it counts as not applied.
type Application struct {
	PreviewID string `json:"previewId"`
	Revision  string `json:"revision"`
	Digest    string `json:"digest"` // SHA-256 of the revision's provenance.json
}

// Rollback is the review-log record of a move of current.json.
type Rollback struct {
	RequestID string `json:"requestId"`
	Paper     string `json:"paper"`
	From      string `json:"from"`
	To        string `json:"to"`
}

type ConfirmResponse struct {
	ConfirmRequest
	ApplyError string `json:"applyError,omitempty"`
}

type ResultRevision struct {
	Revision string    `json:"revision"`
	Created  time.Time `json:"created"`
	Run      string    `json:"run"`
	Markdown string    `json:"markdown"`
	Images   int       `json:"images"`
	Failed   int       `json:"failed"`
	Current  bool      `json:"current"`
	Error    string    `json:"error,omitempty"`
}
type ResultCurrent struct {
	Revision string         `json:"revision"`
	Folder   string         `json:"folder"`
	Markdown string         `json:"markdown"`
	Images   []result.Image `json:"images"`
	Warnings []string       `json:"warnings"`
}

// ResultPending offers to finish an approval that has no recorded Apply.
type ResultPending struct {
	PreviewID string `json:"previewId"`
	Remaining int    `json:"remaining"`
	Blocked   string `json:"blocked,omitempty"`
}
type ResultState struct {
	Paper     string           `json:"paper"`
	Current   *ResultCurrent   `json:"current"`
	Revisions []ResultRevision `json:"revisions"`
	Pending   *ResultPending   `json:"pending"`
	Error     string           `json:"error,omitempty"`
}
type ContinueRequest struct {
	Paper     string `json:"paper"`
	PreviewID string `json:"previewId"`
	Remaining *int   `json:"remaining"`
}
type UseRevisionRequest struct {
	RequestID string  `json:"requestId"`
	Paper     string  `json:"paper"`
	Revision  string  `json:"revision"`
	Expected  *string `json:"expected"` // the current revision the user saw; empty for none
}

// served marks a handler that wrote its own response.
type served struct{}

// applyStep is a test hook. It runs after each step of Apply. A returned error
// stops Apply there, like a crash.
var applyStep func(step string) error

func step(name string) error {
	if applyStep != nil {
		return applyStep(name)
	}
	return nil
}

func (s *Server) resultRoutes(m *http.ServeMux) {
	s.registerRoutes(m, map[string]handler{
		"GET /api/result":           s.resultState,
		"GET /api/result/image":     s.resultImage,
		"POST /api/result/continue": s.continueApply,
		"POST /api/result/revision": s.useRevision,
	})
}

func (s *Server) entryDir(p string) (string, error) {
	e, base, err := s.location(p)
	if err != nil {
		return "", err
	}
	return filepath.Join(base, e.Directory()), nil
}

// applyPlan is the state of the newest approval of a Markdown result that has
// no recorded Apply.
type applyPlan struct {
	approval  ChangeDecision
	prev      frozenPreview
	doc       pipeline.Document
	call      scheduler.Call
	entry     string // folder of the library entry
	source    string // the source digest
	pdf       string
	images    []result.Image
	pages     []poppler.Page
	published string // revision already published for this approval
	pointer   bool   // current.json already names it
	named     bool   // approved name is already stored, or approval has no name
	remaining int
	blocked   string
}

func (pl *applyPlan) block(reason string) *applyPlan {
	pl.blocked = reason + " Prepare a new change set and approve it again."
	return pl
}

// inspect finds the newest approval of a Markdown result and checks what is
// left to do. It returns nil when no approval waits for Apply.
func (s *Server) inspect(ctx context.Context, p string, h history) (*applyPlan, error) {
	i := len(h.accepted) - 1
	for i >= 0 && (h.accepted[i].PreviewContent == nil || h.accepted[i].Document == nil) {
		i--
	}
	if i < 0 {
		return nil, nil
	}
	d := h.accepted[i]
	if _, done := h.applications[d.PreviewID]; done {
		return nil, nil
	}
	e, base, err := s.location(p)
	if err != nil {
		return nil, err
	}
	pl := &applyPlan{approval: d, entry: filepath.Join(base, e.Directory()), source: e.Source, pdf: filepath.Join(s.cfg.Root, e.Source, "source.pdf")}
	b, err := s.previewFile(p, d.PreviewID)
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(b, &pl.prev); err != nil {
		return nil, err
	}
	snap, err := s.project(ctx, p, h, nil)
	if err != nil {
		return nil, err
	}
	// The newest run must still hold exactly the approved text.
	if n := len(snap.Runs); n > 0 && snap.Runs[n-1].RunID == pl.prev.Run {
		for _, doc := range snap.Runs[n-1].Documents {
			if doc.CallID == d.Document.CallID && doc.Status == vote.StatusUsable && doc.Digest == d.Document.Digest && paperfs.Digest([]byte(doc.Text)) == doc.Digest {
				pl.doc = doc
			}
		}
	}
	if pl.doc.CallID == "" {
		return pl.block("The Markdown result changed after the approval."), nil
	}
	runs, err := s.cfg.Loop.Scheduler.Results(ctx, p)
	if err != nil {
		return nil, err
	}
	for _, r := range runs {
		if r.Plan.RunID == pl.prev.Run {
			for _, c := range r.Plan.Calls {
				if c.ID == pl.doc.CallID {
					pl.call = c
				}
			}
		}
	}
	fp, err := paperfs.FingerprintFile(pl.pdf)
	if err != nil {
		return nil, err
	}
	if fp.SHA256 != e.Source || pl.prev.Base != e.Source {
		return pl.block("The source PDF changed after the approval."), nil
	}
	revisions, err := resultfs.Revisions(pl.entry)
	if err != nil {
		return nil, err
	}
	var publishedBase string
	for _, rev := range revisions {
		if prov, _, err := resultfs.ReadProvenance(pl.entry, rev); err == nil && prov.Approval.PreviewID == d.PreviewID {
			pl.published, publishedBase = rev, prov.Base
		}
	}
	// The base is the revision that was active at the approval.
	ptr, raw, err := resultfs.ReadPointer(pl.entry)
	now := "source:" + e.Source
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return pl.block("current.json cannot be read."), nil
	case pl.published != "" && ptr.Revision == pl.published:
		pl.pointer, now = true, publishedBase
	default:
		now = "current:" + paperfs.Digest(raw)
	}
	if now != pl.prev.BaseRevision {
		return pl.block("The result changed after the approval."), nil
	}
	pl.named = true
	if s.cfg.Workspace != nil && pl.prev.Name != nil {
		name := pl.prev.Name
		latest, err := s.cfg.Workspace.Name(ctx, p)
		switch {
		case err == nil && latest.DisplayName == name.DisplayName && latest.Fields == name.Fields:
			// Already stored (safe to repeat) or unchanged.
		case err == nil && latest.Revision != name.Expected:
			return pl.block("The paper name changed after the approval."), nil
		case errors.Is(err, workspace.ErrNoName) && name.Expected != "":
			return pl.block("The paper name changed after the approval."), nil
		case err != nil && !errors.Is(err, workspace.ErrNoName):
			return nil, err
		default:
			if taken, err := s.nameTakenByOther(ctx, p, name.DisplayName); err != nil {
				return nil, err
			} else if taken {
				return pl.block("Another paper took this name after the approval."), nil
			}
			pl.named = false
		}
	}
	// Remaining operations: one per missing image, the document, the pointer, the name and the record.
	pl.remaining = 1
	if !pl.named {
		pl.remaining++
	}
	if !pl.pointer {
		pl.remaining++
	}
	if pl.published == "" {
		pl.remaining++
		if pl.pages, err = poppler.Info(ctx, pl.pdf); err != nil {
			return nil, err
		}
		pl.images = result.Images(pl.doc.Text)
		result.Check(pl.images, pl.pages)
		pl.remaining += result.Missing(filepath.Join(resultfs.Staging(pl.entry, d.PreviewID), resultfs.Figures), pl.images)
	}
	return pl, nil
}

// apply runs the remaining operations of the approval. The caller holds the
// paper lock. A closed browser tab does not stop it.
func (s *Server) apply(ctx context.Context, p, previewID string) error {
	ctx = context.WithoutCancel(ctx)
	h, err := s.history(p)
	if err != nil {
		return err
	}
	pl, err := s.inspect(ctx, p, h)
	if err != nil {
		return err
	}
	if pl == nil || pl.approval.PreviewID != previewID {
		return stale(p)
	}
	if pl.blocked != "" {
		return commandError{409, Conflict{Error: pl.blocked, Latest: "/api/result?paper=" + p}}
	}
	if err = step("start"); err != nil {
		return err
	}
	rev := pl.published
	if rev == "" {
		staging := resultfs.Staging(pl.entry, previewID)
		figures := filepath.Join(staging, resultfs.Figures)
		if err = os.MkdirAll(figures, 0700); err != nil {
			return err
		}
		if err = result.Crop(ctx, pl.pdf, figures, pl.images, pl.pages); err != nil {
			return err
		}
		if err = step("images"); err != nil {
			return err
		}
		if err = paperfs.WriteAtomic(filepath.Join(staging, resultfs.Markdown), []byte(pl.doc.Text), 0600); err != nil {
			return err
		}
		if err = step("document"); err != nil {
			return err
		}
		// Check again immediately before the rename.
		if h, err = s.history(p); err != nil {
			return err
		}
		again, err := s.inspect(ctx, p, h)
		if err != nil {
			return err
		}
		if again == nil || again.approval.PreviewID != previewID || again.blocked != "" || again.published != "" {
			return stale(p)
		}
		var used []string
		for _, a := range h.applications {
			used = append(used, a.Revision)
		}
		prov, err := resultfs.Publish(pl.entry, staging, used, resultfs.Provenance{
			Entry: p, Source: pl.source, Run: pl.prev.Run, Call: pl.doc.CallID, Markdown: pl.doc.Digest,
			Approval: resultfs.Approval{PreviewID: previewID, Digest: pl.approval.Digest},
			Base:     pl.prev.BaseRevision,
			Route: resultfs.Route{CLI: string(pl.call.Profile.CLI), Model: pl.call.Profile.Model, Effort: pl.call.Profile.Effort,
				PromptVersion: pl.call.PromptVersion, SchemaVersion: pl.call.SchemaVersion, PromptDigest: paperfs.Digest([]byte(pl.call.Prompt))},
			Warnings: append([]string{}, pl.prev.Warnings...), Override: pl.prev.Override,
			Created: time.Now().UTC(), Images: pl.images,
		})
		if err != nil {
			return err
		}
		rev = prov.Revision
		if err = step("published"); err != nil {
			return err
		}
	}
	if !pl.pointer {
		if err = resultfs.WritePointer(pl.entry, rev); err != nil {
			return err
		}
		if err = step("pointer"); err != nil {
			return err
		}
	}
	if s.cfg.Workspace != nil {
		if err = s.cfg.Workspace.SetDOI(ctx, pl.source, naming.DOI(pl.doc.Text)); err != nil {
			return err
		}
	}
	if !pl.named {
		if err = s.storeApprovedName(ctx, p, *pl.prev.Name); err != nil {
			return err
		}
		if err = step("name"); err != nil {
			return err
		}
	}
	_, digest, err := resultfs.ReadProvenance(pl.entry, rev)
	if err != nil {
		return err
	}
	if err = s.appendRecord(p, "application", Application{previewID, rev, digest}); err != nil {
		return err
	}
	s.notify("result", p, pl.prev.Run)
	return nil
}

func (s *Server) resultState(_ http.ResponseWriter, r *http.Request) (any, error) {
	p := r.URL.Query().Get("paper")
	if !digestID(p) {
		return nil, invalid("invalid paper")
	}
	unlock := s.cfg.Loop.Scheduler.LockPaper(p)
	defer unlock()
	return s.readResult(r.Context(), p)
}

func (s *Server) readResult(ctx context.Context, p string) (ResultState, error) {
	out := ResultState{Paper: p, Revisions: []ResultRevision{}}
	dir, err := s.entryDir(p)
	if err != nil {
		return out, err
	}
	ptr, cur, err := resultfs.Current(dir)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		out.Error = "The current result cannot be read: " + err.Error()
	default:
		md, err := os.ReadFile(filepath.Join(resultfs.Dir(dir), ptr.Revision, resultfs.Markdown))
		if err != nil {
			return out, err
		}
		out.Current = &ResultCurrent{ptr.Revision, filepath.Join(resultfs.Dir(dir), ptr.Revision), string(md), cur.Images, cur.Warnings}
	}
	revisions, err := resultfs.Revisions(dir)
	if err != nil {
		return out, err
	}
	for _, rev := range slices.Backward(revisions) {
		row := ResultRevision{Revision: rev, Current: out.Current != nil && out.Current.Revision == rev}
		prov, _, err := resultfs.ReadProvenance(dir, rev)
		if err != nil {
			row.Error = err.Error()
		} else {
			row.Created, row.Run, row.Markdown = prov.Created, prov.Run, prov.Markdown
			for _, img := range prov.Images {
				if img.File != "" {
					row.Images++
				} else {
					row.Failed++
				}
			}
		}
		out.Revisions = append(out.Revisions, row)
	}
	h, err := s.history(p)
	if err != nil {
		return out, err
	}
	if pl, err := s.inspect(ctx, p, h); err != nil {
		return out, err
	} else if pl != nil {
		out.Pending = &ResultPending{pl.approval.PreviewID, pl.remaining, pl.blocked}
	}
	return out, nil
}

// resultImage serves one PNG of a revision. Only the entry's own result folder is read.
func (s *Server) resultImage(w http.ResponseWriter, r *http.Request) (any, error) {
	q := r.URL.Query()
	p, rev, id := q.Get("paper"), q.Get("revision"), q.Get("id")
	if !digestID(p) || !resultfs.ValidRevision(rev) || !result.SafeImageID(id) {
		return nil, invalid("invalid image request")
	}
	dir, err := s.entryDir(p)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(resultfs.Dir(dir))
	if err != nil {
		return nil, os.ErrNotExist
	}
	defer root.Close()
	f, err := root.Open(filepath.Join(rev, resultfs.Figures, id+".png"))
	if err != nil {
		return nil, os.ErrNotExist
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		return nil, os.ErrNotExist
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Content-Length", strconv.FormatInt(st.Size(), 10))
	io.Copy(w, f)
	return served{}, nil
}

func (s *Server) continueApply(_ http.ResponseWriter, r *http.Request) (any, error) {
	s.metadataMu.RLock()
	defer s.metadataMu.RUnlock()
	var in ContinueRequest
	if e := decode(r, &in); e != nil {
		return nil, e
	}
	if !digestID(in.Paper) || in.PreviewID == "" || in.Remaining == nil {
		return nil, invalid("paper, previewId and remaining required")
	}
	unlock := s.cfg.Loop.Scheduler.LockPaper(in.Paper)
	defer unlock()
	h, e := s.history(in.Paper)
	if e != nil {
		return nil, e
	}
	pl, e := s.inspect(r.Context(), in.Paper, h)
	if e != nil {
		return nil, e
	}
	// Only the pending approval, and only the work the user saw.
	if pl == nil || pl.approval.PreviewID != in.PreviewID || pl.remaining != *in.Remaining {
		return nil, stale(in.Paper)
	}
	if e = s.apply(r.Context(), in.Paper, in.PreviewID); e != nil {
		return nil, e
	}
	return s.readResult(r.Context(), in.Paper)
}

func (s *Server) useRevision(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in UseRevisionRequest
	if e := decode(r, &in); e != nil {
		return nil, e
	}
	if !digestID(in.Paper) || in.RequestID == "" || in.Expected == nil || !resultfs.ValidRevision(in.Revision) {
		return nil, invalid("paper, requestId, revision and expected required")
	}
	unlock := s.cfg.Loop.Scheduler.LockPaper(in.Paper)
	defer unlock()
	h, e := s.history(in.Paper)
	if e != nil {
		return nil, e
	}
	if saved, ok := h.rollbacks[in.RequestID]; ok {
		if saved.Paper != in.Paper || saved.To != in.Revision || saved.From != *in.Expected {
			return nil, stale(in.Paper)
		}
		return s.readResult(r.Context(), in.Paper)
	}
	dir, e := s.entryDir(in.Paper)
	if e != nil {
		return nil, e
	}
	from := ""
	if ptr, _, e := resultfs.ReadPointer(dir); e == nil {
		from = ptr.Revision
	} else if !errors.Is(e, os.ErrNotExist) {
		return nil, e
	}
	if from != *in.Expected {
		return nil, stale(in.Paper)
	}
	if from == in.Revision {
		return nil, invalid("this revision is already the current one")
	}
	if e = resultfs.WritePointer(dir, in.Revision); e != nil {
		if errors.Is(e, os.ErrNotExist) {
			return nil, invalid("unknown revision")
		}
		return nil, e
	}
	if e = s.appendRecord(in.Paper, "rollback", Rollback{in.RequestID, in.Paper, from, in.Revision}); e != nil {
		log.Printf("record revision change: %v", e)
		return nil, e
	}
	s.notify("result", in.Paper, "")
	return s.readResult(r.Context(), in.Paper)
}

// resultMessage is what the user sees when Apply stops. The cause goes to the log.
func resultMessage(err error) string {
	var ce commandError
	if errors.As(err, &ce) {
		return ce.body.Error
	}
	log.Printf("apply: %v", err)
	return "The result could not be written completely."
}
