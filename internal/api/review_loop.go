package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/naming"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/align"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/items"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/vote"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

type entryRef struct {
	Schema int
	Digest string
	Actor  string
	Time   time.Time
}
type responseRecord struct {
	Command     ResponseRequest
	Ack         SavedResponse
	Pair        *align.Pair `json:",omitempty"`
	ElementType string      `json:",omitempty"`
}
type history struct {
	plans     map[string]string
	sequence  int
	responses map[string]ResponseRequest
	requests  map[string]responseRecord
	decisions map[string]ChangeDecision
	accepted  []ChangeDecision
	judgments int
	// applications are the recorded Apply outcomes by preview ID.
	applications map[string]Application
	// rollbacks are the recorded revision changes by request ID.
	rollbacks map[string]Rollback
}

func (s *Server) reviewDir(p string) string {
	e, base, err := s.location(p)
	if err != nil {
		return ""
	}
	return filepath.Join(base, e.Directory(), "review")
}
func (s *Server) history(p string) (history, error) {
	h := history{responses: map[string]ResponseRequest{}, requests: map[string]responseRecord{}, decisions: map[string]ChangeDecision{}, plans: map[string]string{}, applications: map[string]Application{}, rollbacks: map[string]Rollback{}}
	dir := s.reviewDir(p)
	if dir == "" {
		return h, os.ErrNotExist
	}
	log, e := paperfs.Replay(filepath.Join(dir, "events.jsonl"))
	if e != nil {
		return h, e
	}
	h.sequence = len(log.Events)
	hidden, e := s.hiddenRuns(p)
	if e != nil {
		return h, e
	}
	for _, event := range log.Events {
		var ref entryRef
		if json.Unmarshal(event.Payload, &ref) != nil || ref.Schema != 1 || !digestID(ref.Digest) {
			return h, errors.New("invalid review reference")
		}
		data, e := readInside(dir, filepath.Join("payloads", ref.Digest+".json"))
		if e != nil {
			return h, e
		}
		if paperfs.Digest(data) != ref.Digest {
			return h, errors.New("review payload changed")
		}
		switch event.Type {
		case "response":
			var rec responseRecord
			if e = json.Unmarshal(data, &rec); e != nil {
				return h, e
			}
			if rec.Command.Paper != p || rec.Ack.ResponseVersion != len(h.requests)+1 {
				return h, errors.New("invalid response history")
			}
			h.requests[rec.Command.RequestID] = rec
			if hidden[rec.Command.Run] {
				continue // the run is in the trash; the log keeps the record
			}
			prev := h.responses[rec.Command.Item]
			h.responses[rec.Command.Item] = rec.Command
			if rec.Command.Kind == "judgment" || prev.Kind == "judgment" {
				h.judgments++
			}
		case "execution-approval":
			var state RunState
			if e = json.Unmarshal(data, &state); e != nil {
				return h, e
			}
			h.plans[state.RunID] = state.Digest
		case "cli-change-decision":
			// Provenance only: the scheduler owns pause state.
		case "changeset":
			var d ChangeDecision
			if e = json.Unmarshal(data, &d); e != nil {
				return h, e
			}
			h.decisions[d.PreviewID] = d
			if d.Decision == "yes" && !s.previewHidden(p, d.PreviewID, hidden) {
				h.accepted = append(h.accepted, d)
			}
		case "application":
			var a Application
			if e = json.Unmarshal(data, &a); e != nil {
				return h, e
			}
			h.applications[a.PreviewID] = a
		case "rollback":
			var r Rollback
			if e = json.Unmarshal(data, &r); e != nil {
				return h, e
			}
			h.rollbacks[r.RequestID] = r
		default:
			return h, errors.New("unknown review event")
		}
	}
	return h, nil
}
func (s *Server) appendRecord(p, kind string, v any) error {
	dir := s.reviewDir(p)
	if dir == "" {
		return os.ErrNotExist
	}
	data, e := json.Marshal(v)
	if e != nil {
		return e
	}
	digest := paperfs.Digest(data)
	if e = paperfs.WriteImmutable(filepath.Join(dir, "payloads", digest+".json"), data); e != nil {
		return e
	}
	l, _, e := paperfs.OpenLog(filepath.Join(dir, "events.jsonl"))
	if e != nil {
		return e
	}
	_, e = l.Append(kind, entryRef{1, digest, "local-user", time.Now().UTC()})
	return errors.Join(e, l.Close())
}
func (s *Server) snapshot(ctx context.Context, p string) (ReviewSnapshot, error) {
	h, e := s.history(p)
	if e != nil {
		return ReviewSnapshot{}, e
	}
	return s.project(ctx, p, h, nil)
}
func (s *Server) project(ctx context.Context, p string, h history, majoritySources map[string]bool) (ReviewSnapshot, error) {
	snap, e := pipeline.Review(ctx, s.cfg.Loop.Scheduler, p)
	if e != nil {
		return ReviewSnapshot{}, e
	}
	return applyHistory(snap, h, majoritySources), nil
}

// applyHistory joins the recorded responses and approvals to a paper's runs.
func applyHistory(snap pipeline.Snapshot, h history, majoritySources map[string]bool) ReviewSnapshot {
	out := ReviewSnapshot{Snapshot: snap, Responses: h.responses, ItemStates: map[string]string{}}
	// LLM-Proposed: count immutable run admissions, completed calls (once across
	// whole-paper pages), and human judgments for the paper eligibility watermark.
	out.ResponseVersion = len(h.requests)
	out.EligibilityVersion = len(snap.Runs) + h.judgments
	for ri := range out.Runs {
		run := &out.Runs[ri]
		seen := map[string]bool{}
		for _, d := range run.Documents {
			if d.Status != vote.StatusRunning {
				seen[d.CallID] = true
			}
			if d.Status != vote.StatusUsable {
				continue
			}
			// A newer run replaces an open Markdown result. Approvals stay on record.
			if h.approved(d) {
				out.ItemStates[d.CallID] = "resolved"
			} else if ri == len(out.Runs)-1 {
				out.ItemStates[d.CallID] = "unresolved"
			}
		}
		for i := range run.Pages {
			pg := &run.Pages[i]
			applyJudgments(pg, h, majoritySources)
			for _, o := range pg.Observations {
				if o.Outcome != "" || o.Status == "execution_unknown" {
					seen[o.CallID] = true
				}
			}
			for _, it := range pg.Items {
				state := "unresolved"
				if a, ok := h.responses[it.ID]; ok && resolved(a) {
					state = "resolved"
				}
				out.ItemStates[it.ID] = state
			}
		}
		for i := range run.Pages {
			pg := &run.Pages[i]
			if pg.Comparison != nil {
				for j := range run.Pages {
					other := &run.Pages[j]
					if other.Number == pg.Number && other.CallKind != pg.CallKind {
						pg.Comparison.Groups = other.Groups
						break
					}
				}
			}
		}
		out.EligibilityVersion += len(seen)
	}
	return out
}

// approved reports whether the user answered Yes for exactly this Markdown text.
func (h history) approved(d pipeline.Document) bool {
	return slices.ContainsFunc(h.accepted, func(c ChangeDecision) bool {
		return c.PreviewContent != nil && c.Document != nil && *c.Document == DocumentChange{d.CallID, d.Digest}
	})
}
func resolved(in ResponseRequest) bool {
	return in.Kind != "unresolved" && in.Kind != "reject" && in.Judgment != "unsure"
}
func findItem(s ReviewSnapshot, run, item string) (items.Page, items.Item, bool) {
	for _, r := range s.Runs {
		if r.RunID == run {
			for _, p := range r.Pages {
				for _, it := range p.Items {
					if it.ID == item {
						return p, it, true
					}
				}
			}
		}
	}
	return items.Page{}, items.Item{}, false
}
func validateResponse(in ResponseRequest, p items.Page, it items.Item) error {
	candidateOK := false
	for _, o := range p.Observations {
		for _, c := range o.Candidates {
			if c.ID == in.Candidate && c.Order == it.Order {
				candidateOK = true
			}
		}
	}
	if (in.Kind != "select" && in.Candidate != "") || (in.Kind != "edit" && in.Text != nil) || (in.Kind != "judgment" && in.Judgment != "") {
		return invalid("unexpected response fields")
	}
	switch in.Kind {
	case "select":
		if candidateOK && it.Kind == "no-majority" {
			return nil
		}
	case "edit":
		if it.Kind != "near-match" && in.Text != nil {
			return nil
		}
	case "judgment":
		if it.Kind == "near-match" && slices.Contains([]string{"same", "different", "unsure"}, in.Judgment) {
			return nil
		}
	case "acknowledge-absence":
		if it.Kind == "coverage" || (it.Kind == "no-majority" && p.Groups[it.Order-1].Tally.MissingOutputs() > 0) {
			return nil
		}
	case "unresolved", "reject":
		return nil
	case "approve-current":
		if it.Kind == "no-majority" {
			return nil
		}
	}
	return invalid("invalid decision for item")
}
func (s *Server) respond(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in ResponseRequest
	if e := decode(r, &in); e != nil {
		return nil, e
	}
	if !digestID(in.Paper) || in.RequestID == "" || in.BaseResponseVersion == nil || in.BaseEligibilityVersion == nil {
		return nil, invalid("paper, requestId and versions required")
	}
	unlock := s.cfg.Loop.Scheduler.LockPaper(in.Paper)
	defer unlock()
	h, e := s.history(in.Paper)
	if e != nil {
		return nil, e
	}
	if saved, ok := h.requests[in.RequestID]; ok {
		a, _ := json.Marshal(saved.Command)
		b, _ := json.Marshal(in)
		if string(a) != string(b) {
			return nil, stale(in.Paper)
		}
		s.refreshWaiting(in.Paper)
		return saved.Ack, nil
	}
	snap, e := s.project(r.Context(), in.Paper, h, nil)
	if e != nil {
		return nil, e
	}
	if *in.BaseResponseVersion != snap.ResponseVersion || *in.BaseEligibilityVersion != snap.EligibilityVersion {
		return nil, stale(in.Paper)
	}
	p, it, ok := findItem(snap, in.Run, in.Item)
	if !ok {
		return nil, invalid("unknown item for run")
	}
	if e = validateResponse(in, p, it); e != nil {
		return nil, e
	}
	ack := SavedResponse{in.RequestID, snap.Versions}
	ack.ResponseVersion++
	if in.Kind == "judgment" || h.responses[in.Item].Kind == "judgment" {
		ack.EligibilityVersion++
	}
	rec := responseRecord{Command: in, Ack: ack, Pair: it.Pair}
	if it.Pair != nil {
		for _, o := range p.Observations {
			for _, c := range o.Candidates {
				if c.ID == it.Pair.A {
					rec.ElementType = c.Kind
				}
			}
		}
	}
	if e = s.appendRecord(in.Paper, "response", rec); e != nil {
		return nil, e
	}
	s.notify("review", in.Paper, in.Run)
	s.refreshWaiting(in.Paper)
	return ack, nil
}

// Contributions are per ordinal/pair or the exact absent call, across all pages.
func (s *Server) refreshWaiting(paper string) {
	ctx := context.Background()
	snap, e := s.snapshot(ctx, paper)
	if e != nil {
		log.Printf("refresh review waiting: %v", e)
		return
	}
	open := 0
	for _, state := range snap.ItemStates {
		if state == "unresolved" {
			open++
		}
	}
	s.cfg.Loop.Scheduler.SetOpenItems(paper, open)
	for id, wait := range waitingCalls(snap) {
		if wait {
			e = s.cfg.Loop.Scheduler.ReviewWaiting(ctx, id)
		} else {
			e = s.cfg.Loop.Scheduler.ReviewResolved(ctx, id)
		}
		if e != nil {
			log.Printf("refresh review waiting: %v", e)
			return
		}
	}
}

// waitingCalls reports, for each call with a result, whether it has open review items.
func waitingCalls(snap ReviewSnapshot) map[string]bool {
	pending := map[string]bool{}
	for _, run := range snap.Runs {
		for _, d := range run.Documents {
			if d.Status != vote.StatusRunning {
				pending[d.CallID] = snap.ItemStates[d.CallID] == "unresolved"
			}
		}
		for _, pg := range run.Pages {
			unfinished := slices.ContainsFunc(pg.Observations, func(o align.Observation) bool { return !o.Status.Terminal() })
			for _, o := range pg.Observations {
				if o.Outcome != "usable" {
					continue
				}
				wait := pending[o.CallID] || unfinished
				for _, it := range pg.Items {
					if snap.ItemStates[it.ID] == "resolved" {
						continue
					}
					switch it.Kind {
					case "coverage":
						wait = wait || it.CallID == o.CallID
					case "no-majority":
						wait = true
					case "near-match":
						for _, c := range o.Candidates {
							if c.ID == it.Pair.A || c.ID == it.Pair.B {
								wait = true
							}
						}
					}
				}
				pending[o.CallID] = wait
			}
		}
	}
	return pending
}

// LLM-Proposed: the first revision uses the retained source digest as its base.
// Freeze all same-run candidates, decisions and pending disclosures together.
type frozenPreview struct {
	PreviewContent
	EventSequence int `json:"eventSequence"`
	PreviewRequest
	Versions
	BaseRevision string                     `json:"baseRevision"`
	Base         string                     `json:"base"`
	Scope        pipeline.Run               `json:"scope"`
	Selections   map[string]ResponseRequest `json:"selections"`
	Fingerprints map[string]string          `json:"candidateFingerprints"`
}

func (s *Server) freeze(ctx context.Context, in PreviewRequest) (frozenPreview, error) {
	h, e := s.history(in.Paper)
	if e != nil {
		return frozenPreview{}, e
	}
	majoritySources := map[string]bool{}
	snap, e := s.project(ctx, in.Paper, h, majoritySources)
	out := frozenPreview{EventSequence: h.sequence, PreviewRequest: in, Versions: snap.Versions, Selections: map[string]ResponseRequest{}, Fingerprints: map[string]string{}, PreviewContent: PreviewContent{Changes: []Change{}, Unresolved: []Unresolved{}, Warnings: []string{}}}
	if e != nil {
		return out, e
	}
	entry, base, e := s.location(in.Paper)
	if e != nil {
		return out, e
	}
	if s.cfg.Workspace != nil {
		m, err := s.cfg.Workspace.Metadata(ctx, entry.Paper, entry.Profile)
		if err != nil {
			return out, err
		}
		out.Bibliography = &m
	}
	fp, e := paperfs.FingerprintFile(filepath.Join(s.cfg.Root, entry.Source, "source.pdf"))
	if e != nil {
		return out, e
	}
	if fp.SHA256 != entry.Source {
		return out, stale(in.Paper)
	}
	out.Base = fp.SHA256
	out.BaseRevision = "source:" + fp.SHA256
	pointer, e := readInside(base, filepath.Join(entry.Directory(), "current.json"))
	if e == nil {
		out.BaseRevision = "current:" + paperfs.Digest(pointer)
	} else if !errors.Is(e, os.ErrNotExist) {
		return out, e
	}
	for i, run := range snap.Runs {
		if run.RunID != in.Run {
			continue
		}
		out.Scope = run
		if len(run.Documents) > 0 {
			if err := out.describeDocument(run.Documents, i == len(snap.Runs)-1); err != nil {
				return out, err
			}
			if s.cfg.Workspace != nil {
				j := slices.IndexFunc(run.Documents, func(d pipeline.Document) bool { return d.CallID == out.Document.CallID })
				prop, err := s.proposeName(ctx, entry, run.Documents[j].Text, in.NameFields)
				if err != nil {
					return out, err
				}
				out.Name = &prop
			}
			return out, nil
		}
		for _, pg := range run.Unscored {
			out.Unresolved = append(out.Unresolved, Unresolved{fmt.Sprintf("unscored:%d:%s", pg.Number, pg.CallKind), pg.Number, pg.Reason})
		}
		for _, pg := range run.Pages {
			for _, o := range pg.Observations {
				for _, c := range o.Candidates {
					b, _ := json.Marshal(c)
					out.Fingerprints[c.ID] = paperfs.Digest(b)
				}
			}
			out.describePage(pg, snap.Responses, majoritySources)
		}
		for id, response := range snap.Responses {
			if response.Run == in.Run {
				out.Selections[id] = response
			}
		}
		return out, nil
	}
	return out, invalid("unknown preview run")
}
func (s *Server) preview(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in PreviewRequest
	if e := decode(r, &in); e != nil {
		return nil, e
	}
	if !digestID(in.Paper) {
		return nil, invalid("invalid paper")
	}
	unlock := s.cfg.Loop.Scheduler.LockPaper(in.Paper)
	defer unlock()
	v, e := s.freeze(r.Context(), in)
	if e != nil {
		return nil, e
	}
	b, e := json.Marshal(v)
	if e != nil {
		return nil, e
	}
	content, e := json.Marshal(v.PreviewContent)
	if e != nil {
		return nil, e
	}
	ref := PreviewRef{in.Paper + "-" + randHex(16), paperfs.Digest(content)}
	dir := s.reviewDir(in.Paper)
	if dir == "" {
		return nil, os.ErrNotExist
	}
	e = paperfs.WriteImmutable(filepath.Join(dir, "previews", ref.PreviewID+".json"), b)
	if e == nil {
		s.notify("changeset", in.Paper, in.Run)
	}
	if e != nil {
		return nil, e
	}
	similar, e := s.similarPapers(r.Context(), in.Paper, v)
	return PreviewResponse{ref, v.PreviewContent, similar}, e
}

// similarPapers looks for other papers with the DOI or the title of the
// Markdown result. It only informs the user.
func (s *Server) similarPapers(ctx context.Context, p string, v frozenPreview) ([]workspace.Similar, error) {
	if s.cfg.Workspace == nil || v.Document == nil {
		return nil, nil
	}
	i := slices.IndexFunc(v.Scope.Documents, func(d pipeline.Document) bool { return d.CallID == v.Document.CallID })
	if i < 0 {
		return nil, nil
	}
	entry, _, e := s.location(p)
	if e != nil {
		return nil, e
	}
	text := v.Scope.Documents[i].Text
	fields, _ := naming.FromMarkdown(text, nil)
	return s.cfg.Workspace.Similar(ctx, entry.Profile, entry.Paper, "", naming.DOI(text), fields.Title.Value)
}
func (s *Server) confirm(_ http.ResponseWriter, r *http.Request) (any, error) {
	s.metadataMu.RLock()
	defer s.metadataMu.RUnlock()
	var in ConfirmRequest
	if e := decode(r, &in); e != nil {
		return nil, e
	}
	if in.Decision != "yes" && in.Decision != "no" {
		return nil, invalid("explicit yes or no required")
	}
	p, e := owner(in.PreviewID)
	if e != nil {
		return nil, e
	}
	unlock := s.cfg.Loop.Scheduler.LockPaper(p)
	defer unlock()
	b, e := s.previewFile(p, in.PreviewID)
	if e != nil {
		return nil, e
	}
	var prev frozenPreview
	if e = json.Unmarshal(b, &prev); e != nil {
		return nil, e
	}
	if prev.Paper != p {
		return nil, fmt.Errorf("preview identity mismatch")
	}
	h, e := s.history(p)
	if e != nil {
		return nil, e
	}
	if saved, ok := h.decisions[in.PreviewID]; ok {
		if saved.ConfirmRequest == in {
			s.refreshWaiting(p)
			return saved.ConfirmRequest, nil
		}
		return nil, stale(p)
	}
	content, e := json.Marshal(prev.PreviewContent)
	if e != nil {
		return nil, e
	}
	if paperfs.Digest(content) != in.Digest {
		return nil, stale(p)
	}
	d := ChangeDecision{ConfirmRequest: in, Override: prev.Override, PreviewContent: &prev.PreviewContent}
	current, e := s.freeze(r.Context(), prev.PreviewRequest)
	if e != nil {
		return nil, e
	}
	fresh, e := json.Marshal(current)
	if e != nil {
		return nil, e
	}
	if !bytes.Equal(fresh, b) {
		return nil, stale(p)
	}
	if in.Decision == "yes" && !prev.Override && len(current.Unresolved) > 0 {
		return nil, commandError{409, Conflict{Error: "review incomplete", Latest: reviewRef(p)}}
	}
	if in.Decision == "yes" && current.Name != nil {
		if msg := nameRefusal(*current.Name); msg != "" {
			return nil, invalid(msg)
		}
	}
	if e = s.appendRecord(p, "changeset", d); e != nil {
		return nil, e
	}
	s.refreshWaiting(p)
	s.notify("changeset", p, prev.Run)
	out := ConfirmResponse{ConfirmRequest: d.ConfirmRequest}
	// Yes on a Markdown result starts Apply at once. A failure leaves the
	// approval without an application record. The user decides about Continue.
	if in.Decision == "yes" && prev.Document != nil {
		if e = s.apply(r.Context(), p, in.PreviewID); e != nil {
			out.ApplyError = resultMessage(e)
		}
	}
	return out, nil
}
