package api

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	strict "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"maps"
	"mime"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/benchmark"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/importer"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/plan"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/protocol"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

type Loop struct {
	Scheduler *scheduler.Scheduler
	Routes    map[cli.Name]scheduler.Route
	TempDir   string
	// Voters lists the allowed calls per run. Empty means one call: the 3 and 5
	// vote configurations are suspended (Confirmed 2026-12-20).
	Voters []int
}
type commandError struct {
	code int
	body Conflict
}

func (e commandError) Error() string { return e.body.Error }
func invalid(message string) error   { return commandError{400, Conflict{Error: message}} }
func stale(p string) error {
	return commandError{409, Conflict{Error: "version_conflict", Latest: reviewRef(p)}}
}
func reviewRef(p string) string { return "/api/review?paper=" + p }

type handler func(http.ResponseWriter, *http.Request) (any, error)

func (s *Server) loopRoutes(m *http.ServeMux) {
	routes := map[string]handler{
		"GET /api/routes":                 s.listRoutes,
		"GET /api/papers":                 s.listPapers,
		"GET /api/papers/{id}":            s.getPaper,
		"POST /api/papers":                s.upload,
		"POST /api/plans":                 s.createPlan,
		"GET /api/plans/{runId}":          s.getPlan,
		"POST /api/plans/{runId}/approve": s.approve,
		"GET /api/review":                 s.loopReview,
		"POST /api/review/responses":      s.respond,
		"POST /api/changeset/preview":     s.preview,
		"POST /api/changeset/confirm":     s.confirm,
		"GET /api/pauses":                 s.listPauses,
		"POST /api/pauses/resolve":        s.resolvePause,
	}

	s.registerRoutes(m, routes)
	s.resultRoutes(m)
	s.nameRoutes(m)
	s.exportRoutes(m)
	s.promptRoutes(m)
}
func (s *Server) noticeRoutes(m *http.ServeMux) {
	s.registerRoutes(m, map[string]handler{"GET /api/notices": s.notices, "POST /api/notices/ack": s.ackNotice})
}
func (s *Server) notices(_ http.ResponseWriter, _ *http.Request) (any, error) {
	notices := []FileVaultNotice{}
	if s.cfg.PendingWarning != nil {
		w, e := s.cfg.PendingWarning()
		if e != nil {
			return nil, e
		}
		if w != nil {
			notices = append(notices, *w)
		}
	}
	return notices, nil
}
func (s *Server) ackNotice(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in NoticeAck
	if e := decode(r, &in); e != nil {
		return nil, e
	}
	if in.ID == "" || s.cfg.AckWarning == nil {
		return nil, invalid("unknown notice")
	}
	if e := s.cfg.AckWarning(in.ID); e != nil {
		return nil, e
	}
	return in, nil
}
func (s *Server) registerRoutes(m *http.ServeMux, routes map[string]handler) {
	for pattern, f := range routes {
		m.Handle(pattern, s.guard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == "POST" {
				if r.Header.Get("Origin") != s.origin {
					writeJSON(w, 403, Conflict{Error: "origin required"})
					return
				}
				expected := "application/json"
				limit := int64(1 << 20)
				if pattern == "POST /api/papers" || pattern == "POST /api/batch/open" || pattern == "POST /api/batch/append" {
					expected = "multipart/form-data"
					limit = 200 << 20
				} // LLM-Proposed request limits.
				media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
				if err != nil || media != expected {
					writeJSON(w, 415, Conflict{Error: "unsupported content type"})
					return
				}
				r.Body = http.MaxBytesReader(w, r.Body, limit)
			}
			v, err := s.scopedRoute(pattern, r, f, w)
			if _, ok := v.(served); ok && err == nil {
				return
			}
			if err == nil {
				writeJSON(w, 200, v)
				return
			}
			var ce commandError
			var size *http.MaxBytesError
			switch {
			case errors.As(err, &size):
				writeJSON(w, 413, Conflict{Error: "request too large"})
			case errors.As(err, &ce):
				writeJSON(w, ce.code, ce.body)
			case errors.Is(err, workspace.ErrStale):
				writeJSON(w, 409, Conflict{Error: err.Error()})
			case errors.Is(err, os.ErrNotExist):
				writeJSON(w, 404, Conflict{Error: "not found"})
			default:
				log.Printf("%s: %v", pattern, err)
				writeJSON(w, 500, Conflict{Error: "operation failed"})
			}
		})))
	}
}
func decode(r *http.Request, v any) error {
	b, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	if err = strict.Unmarshal(b, v, strict.RejectUnknownMembers(true)); err != nil {
		return invalid("invalid JSON command")
	}
	return nil
}
func digestID(p string) bool {
	b, err := hex.DecodeString(p)
	return err == nil && len(b) == 32 && p == strings.ToLower(p)
}

// LLM-Proposed: route opaque run and preview IDs using a digest prefix and a random 128-bit suffix.
func owner(id string) (string, error) {
	p, suffix, ok := strings.Cut(id, "-")
	b, err := hex.DecodeString(suffix)
	if !ok || !digestID(p) || err != nil || len(b) != 16 || suffix != strings.ToLower(suffix) {
		return "", invalid("invalid record ID")
	}
	return p, nil
}

// LLM-Proposed: version refresh notifications in publication order within each SSE epoch.
func (s *Server) notify(kind, p, run string) {
	s.invalidateSummary(p)
	s.noticeMu.Lock()
	defer s.noticeMu.Unlock()
	s.noticeVersion++
	real := p
	if s.cfg.Workspace != nil {
		p, run = "", ""
	}
	b, _ := json.Marshal(Notification{p, run, s.noticeVersion})
	s.Publish(kind, b)
	if real != "" {
		s.publishSummary(real)
	}
}
func (s *Server) paper(p string) (importer.Paper, error) {
	var rec importer.Paper
	if !digestID(p) {
		return rec, invalid("invalid paper")
	}
	entry, _, e := s.location(p)
	if e != nil {
		return rec, e
	}
	b, e := s.root.ReadFile(filepath.Join(entry.Source, "paper.json"))
	if e != nil {
		return rec, e
	}
	e = json.Unmarshal(b, &rec)
	if rec.Digest != entry.Source {
		return rec, fmt.Errorf("paper identity mismatch")
	}
	return rec, e
}
func (s *Server) upload(_ http.ResponseWriter, r *http.Request) (any, error) {
	if s.cfg.Workspace != nil {
		return nil, invalid("Use Batch Review to register PDFs.")
	}
	mr, err := r.MultipartReader()
	if err != nil {
		return nil, invalid("invalid multipart body")
	}
	f, err := os.CreateTemp(s.cfg.Loop.TempDir, "upload-*.pdf")
	if err != nil {
		return nil, err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	part, err := mr.NextPart()
	if err != nil || part.FormName() != "file" || part.FileName() == "" {
		var size *http.MaxBytesError
		if errors.As(err, &size) {
			return nil, err
		}
		return nil, invalid("expected a file part")
	}
	name := filepath.Base(part.FileName())
	if _, err = io.Copy(f, part); err != nil {
		return nil, err
	}
	if _, err = mr.NextPart(); err != io.EOF {
		var size *http.MaxBytesError
		if errors.As(err, &size) {
			return nil, err
		}
		return nil, invalid("expected exactly one file")
	}
	if _, err = io.Copy(io.Discard, r.Body); err != nil {
		return nil, err
	}
	var magic [5]byte
	if _, err = f.ReadAt(magic[:], 0); err != nil || string(magic[:]) != "%PDF-" {
		return nil, invalid("expected PDF header")
	}
	rec, err := importer.ImportUpload(r.Context(), s.cfg.Root, f.Name(), name)
	if err != nil {
		return nil, invalid("PDF import failed")
	}
	s.notify("paper", rec.Digest, "")
	d, err := s.detail(r.Context(), rec.Digest)
	return d.PaperRecord, err
}
func (s *Server) listPapers(_ http.ResponseWriter, r *http.Request) (any, error) {
	var ids []string
	if s.cfg.Workspace != nil {
		es, err := s.cfg.Workspace.Entries(r.Context(), requestOwner(r.Context()), false)
		if err != nil {
			return nil, err
		}
		for _, entry := range es {
			ids = append(ids, entry.ID)
		}
	} else {
		dirs, err := os.ReadDir(s.cfg.Root)
		if err != nil {
			return nil, err
		}
		for _, dir := range dirs {
			if dir.IsDir() && digestID(dir.Name()) {
				ids = append(ids, dir.Name())
			}
		}
	}
	q := r.URL.Query()
	limit, offset := -1, 0
	if v, ok := q["limit"]; ok {
		n, err := strconv.Atoi(v[0])
		if err != nil || n < 1 || n > 500 {
			return nil, invalid("limit must be 1 to 500")
		}
		limit = n
	}
	if v := q.Get("offset"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return nil, invalid("offset must be 0 or more")
		}
		offset = n
	}
	query := strings.ToLower(q.Get("q"))
	out := []PaperRecord{}
	for _, id := range ids {
		rec, err := s.summary(r.Context(), id)
		if err != nil {
			return nil, err
		}
		if query == "" || strings.Contains(strings.ToLower(rec.Title+" "+rec.Filename), query) {
			out = append(out, rec)
		}
	}
	if limit < 0 {
		return out, nil
	}
	total := len(out)
	out = out[min(offset, total):]
	return PaperPage{Items: out[:min(limit, len(out))], Total: total}, nil
}
func (s *Server) getPaper(_ http.ResponseWriter, r *http.Request) (any, error) {
	return s.detail(r.Context(), r.PathValue("id"))
}
func (s *Server) detail(ctx context.Context, p string) (PaperDetail, error) {
	var d PaperDetail
	rec, e := s.paper(p)
	if e != nil {
		return d, e
	}
	unlock := s.cfg.Loop.Scheduler.LockPaper(p)
	defer unlock()
	results, e := s.cfg.Loop.Scheduler.Results(ctx, p)
	if e != nil {
		return d, e
	}
	h, e := s.history(p)
	if e != nil {
		return d, e
	}
	raw, e := pipeline.ReviewResults(p, results)
	if e != nil {
		return d, e
	}
	snap := applyHistory(raw, h, nil)
	if rec.Filename == "" {
		rec.Filename = "source.pdf"
	}
	d = PaperDetail{PaperRecord: PaperRecord{Digest: p, Filename: rec.Filename, Title: strings.TrimSuffix(rec.Filename, filepath.Ext(rec.Filename)), Pages: len(rec.Pages), ReviewCounts: map[string]int{"resolved": 0, "unresolved": 0}}, Runs: []RunState{}, Review: reviewRef(p)}
	for _, v := range snap.ItemStates {
		d.ReviewCounts[v]++
	}
	entry, base, e := s.location(p)
	if e != nil {
		return d, e
	}
	root, err := os.OpenRoot(base)
	if err != nil {
		return d, err
	}
	defer root.Close()
	if s.cfg.Workspace != nil {
		meta, err := s.cfg.Workspace.Metadata(ctx, entry.Paper, entry.Profile)
		if err != nil {
			return d, err
		}
		name := ""
		err = s.cfg.Workspace.DB.Reader().QueryRowContext(ctx, "SELECT name FROM profile_filenames WHERE profile=? AND source=?", entry.Profile, entry.Source).Scan(&name)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return d, err
		}
		if name != "" {
			d.Filename = name
		} else if !entry.Legacy {
			d.Filename = "source.pdf"
		}
		d.Metadata = &meta
		d.Title = meta.Title.Value
		d.CatalogID = entry.Paper
		d.SourceDigest = entry.Source
		d.Role = entry.Role
	}
	dirs, e := fs.ReadDir(root.FS(), filepath.Join(entry.Directory(), "runs"))
	if e != nil && !errors.Is(e, os.ErrNotExist) {
		return d, e
	}
	type dated struct {
		state RunState
		t     time.Time
	}
	var list []dated
	approved := map[string]string{}
	for _, r := range results {
		approved[r.Plan.RunID] = r.PlanDigest
	}
	for _, dir := range dirs {
		if !dir.IsDir() {
			continue
		}
		path := filepath.Join(entry.Directory(), "runs", dir.Name(), "plan.json")
		info, e := root.Stat(path)
		if e != nil {
			return d, e
		}
		// The results already hold the checked digest of an approved plan.
		digest, ok := approved[dir.Name()]
		if !ok {
			b, e := root.ReadFile(path)
			if e != nil {
				return d, e
			}
			digest = paperfs.Digest(b)
		}
		// Approved runs follow the order of their approvals, as in the review snapshot.
		if a, e := root.Stat(filepath.Join(filepath.Dir(path), "approval.json")); e == nil {
			info = a
		}
		list = append(list, dated{stateOf(dir.Name(), digest, results), info.ModTime()})
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].t.Before(list[j].t) })
	for _, v := range list {
		d.Runs = append(d.Runs, v.state)
	}
	if len(d.Runs) > 0 {
		d.LatestRun = &d.Runs[len(d.Runs)-1]
		for _, run := range snap.Runs {
			if run.RunID == d.LatestRun.RunID && len(run.Documents) > 0 {
				d.DocumentStatus = string(run.Documents[0].Status)
			}
		}
	}
	if e = s.fillStage(ctx, &d.PaperRecord, snap, h, filepath.Join(base, entry.Directory())); e != nil {
		return d, e
	}
	return d, nil
}
func stateOf(id, digest string, results []scheduler.RunResults) RunState {
	v := RunState{id, "draft", digest}
	for _, r := range results {
		if r.Plan.RunID == id {
			v.State = "finished"
			for _, c := range r.Calls {
				if c.Outcome == "" || c.State == "interrupted" {
					v.State = c.State
					break
				}
			}
			break
		}
	}
	return v
}
func (s *Server) listRoutes(_ http.ResponseWriter, _ *http.Request) (any, error) {
	out := []AvailableRoute{}
	for _, name := range slices.Sorted(maps.Keys(cli.DefaultProfiles)) {
		p := cli.DefaultProfiles[name]
		entry := AvailableRoute{CLI: name, Model: p.Model, Effort: p.Effort}
		route, ok := s.cfg.Loop.Routes[name]
		switch {
		case !ok || route.Executable == "" || route.Verify == nil || route.Validate == nil:
			entry.Reason = "route not configured"
		default:
			if _, err := exec.LookPath(route.Executable); err != nil {
				entry.Reason = "executable unavailable"
			} else {
				entry.Available = true
			}
		}
		out = append(out, entry)
	}
	return out, nil
}

func (s *Server) voters() []int {
	if len(s.cfg.Loop.Voters) == 0 {
		return []int{1}
	}
	return s.cfg.Loop.Voters
}

func (s *Server) createPlan(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in PlanRequest
	if e := decode(r, &in); e != nil {
		return nil, e
	}
	for _, route := range in.Routes {
		if e := route.Profile.Validate(); e != nil {
			return nil, invalid(e.Error())
		}
	}
	if in.Repeats == 0 {
		in.Repeats = 1
	}
	if in.Repeats < 0 || in.Repeats > 5 || len(in.Routes) > 5 || !slices.Contains(s.voters(), len(in.Routes)*in.Repeats) {
		return nil, invalid("choose one route and one run")
	}
	custom, e := s.resolvePrompt(r.Context(), in.Prompt)
	if e != nil {
		return nil, e
	}
	return s.build(r.Context(), in, custom)
}
func (s *Server) build(ctx context.Context, in PlanRequest, custom *protocol.Custom) (any, error) {
	if _, e := s.paper(in.Paper); e != nil {
		return nil, e
	}
	entry, base, e := s.location(in.Paper)
	if e != nil {
		return nil, e
	}
	cfg := plan.Config{ExpectedPaper: entry.Source, RunID: in.Paper + "-" + randHex(16), Repeats: in.Repeats, Custom: custom}
	if s.cfg.Workspace != nil {
		cfg.PrivateRoot, cfg.EntryDirectory, cfg.LibraryEntry, cfg.OwnerProfile = base, entry.Directory(), entry.ID, entry.Profile
	}
	for _, choice := range in.Routes {
		route, ok := s.cfg.Loop.Routes[choice.CLI]
		if !ok {
			return nil, invalid("route unavailable")
		}
		account, e := cli.Take(ctx, func(ctx context.Context, _ string, args ...string) ([]byte, error) {
			if route.PinnedSHA256 != "" {
				fp, e := paperfs.FingerprintFile(route.Executable)
				if e != nil || fp.SHA256 != route.PinnedSHA256 {
					return nil, errors.New("fake executable changed")
				}
			}
			return cli.ExecRunner(ctx, route.Executable, args...)
		}, cfg.RunID, choice.CLI)
		if e != nil {
			return nil, invalid("account probe failed")
		}
		cfg.Routes = append(cfg.Routes, plan.Route{Profile: choice.Profile, Executable: route.Executable, Account: account})
	}
	b, e := s.workspaceBenchmarks(ctx)
	if e != nil {
		return nil, e
	}
	d, e := plan.Build(ctx, s.cfg.Root, filepath.Join(s.cfg.Root, entry.Source, "source.pdf"), cfg)
	if e != nil {
		log.Printf("plan build for %s: %v", in.Paper, e)
		return nil, invalid("could not freeze the paper and route")
	}
	out := draftResponse(cfg.RunID, d.Digest, d.Plan, b)
	s.notify("plan", in.Paper, cfg.RunID)
	return out, nil
}

// draftResponse is the plan table and prompt that both build and getPlan return.
func draftResponse(runID, digest string, p scheduler.Plan, bench []benchmark.Record) DraftResponse {
	out := DraftResponse{RunID: runID, Digest: digest, CallCount: len(p.Calls), Benchmark: []PlanBenchmark{}}
	indices := map[RouteCount]int{}
	for _, c := range p.Calls {
		k := RouteCount{Kind: c.TaskKind, Profile: c.Profile, AccountVersion: c.Account.Version}
		i, ok := indices[k]
		if !ok {
			i = len(out.Calls)
			indices[k] = i
			out.Calls = append(out.Calls, k)
		}
		out.Calls[i].Count++
		if out.Prompt == nil && c.PromptMode != "" {
			out.Prompt = &DraftPrompt{Mode: c.PromptMode, Name: c.PromptName, BaseVersion: cmp.Or(c.PromptVersion, protocol.PromptVersion)}
			if c.PromptMode == "replace" {
				out.Prompt.Warning = replaceWarning
			}
		}
	}
	for _, row := range bench {
		for _, k := range out.Calls {
			if row.Kind == k.Kind && row.CLI == k.CLI && row.Model == k.Model {
				out.Benchmark = append(out.Benchmark, PlanBenchmark{row.Kind, row.CLI, row.Model, row.Calls, row.Outcomes, row.P50, row.P90, row.Max, row.Tokens, row.UsageSource, row.UsageCalls, row.Cohorts, row.Agreement, row.Scored, row.Accuracy})
				break
			}
		}
	}
	return out
}

// getPlan reads a frozen plan back, so a reload keeps the plan table.
func (s *Server) getPlan(_ http.ResponseWriter, r *http.Request) (any, error) {
	id := r.PathValue("runId")
	p, e := owner(id)
	if e != nil {
		return nil, e
	}
	unlock := s.cfg.Loop.Scheduler.LockPaper(p)
	defer unlock()
	entry, base, e := s.location(p)
	if e != nil {
		return nil, e
	}
	b, e := readInside(base, filepath.Join(entry.Directory(), "runs", id, "plan.json"))
	if e != nil {
		return nil, e
	}
	var pl scheduler.Plan
	if e = json.Unmarshal(b, &pl); e != nil {
		return nil, e
	}
	bench, e := s.workspaceBenchmarks(r.Context())
	if e != nil {
		return nil, e
	}
	return draftResponse(id, paperfs.Digest(b), pl, bench), nil
}
func (s *Server) approve(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in ApproveRequest
	if e := decode(r, &in); e != nil {
		return nil, e
	}
	id := r.PathValue("runId")
	p, e := owner(id)
	if e != nil {
		return nil, e
	}
	unlock := s.cfg.Loop.Scheduler.LockPaper(p)
	defer unlock()
	entry, base, e := s.location(p)
	if e != nil {
		return nil, e
	}
	path := filepath.Join(entry.Directory(), "runs", id, "plan.json")
	b, e := readInside(base, path)
	if e != nil {
		return nil, e
	}
	digest := paperfs.Digest(b)
	if digest != in.DisplayedDigest {
		return nil, commandError{409, Conflict{Error: "digest mismatch", Digest: digest}}
	}
	results, e := s.cfg.Loop.Scheduler.Results(r.Context(), p)
	if e != nil {
		return nil, e
	}
	state := stateOf(id, digest, results)
	if state.State != "draft" {
		return state, nil
	}
	a, e := plan.Approve(base, plan.Draft{Path: path, Digest: digest}, digest)
	if e != nil {
		return nil, e
	}
	h, e := s.history(p)
	if e != nil {
		return nil, e
	}
	if previous, ok := h.plans[id]; ok {
		if previous != digest {
			return nil, stale(p)
		}
	} else if e = s.appendRecord(p, "execution-approval", RunState{id, "approved", digest}); e != nil {
		return nil, e
	}
	if e = s.cfg.Loop.Scheduler.Enqueue(r.Context(), path, a); e != nil {
		return nil, e
	}
	s.refreshWaiting(p) // the new run replaces an open Markdown result
	s.notify("plan", p, id)
	s.notify("run", p, id)
	s.notify("review", p, id)
	state.State = "queued"
	return state, nil
}
func (s *Server) loopReview(_ http.ResponseWriter, r *http.Request) (any, error) {
	p := r.URL.Query().Get("paper")
	if !digestID(p) {
		return nil, invalid("invalid paper")
	}
	unlock := s.cfg.Loop.Scheduler.LockPaper(p)
	defer unlock()
	out, err := s.snapshot(r.Context(), p)
	if err != nil {
		return nil, err
	}
	entry, _, err := s.location(p)
	if err != nil {
		return nil, err
	}
	s.warnOmissions(entry.Source, out.Runs)
	return out, nil
}

func (s *Server) listPauses(_ http.ResponseWriter, r *http.Request) (any, error) {
	return s.ownerPauses(r.Context())
}

func (s *Server) resolvePause(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in PauseResolveRequest
	if e := decode(r, &in); e != nil {
		return nil, e
	}
	if in.Decision != "continue" && in.Decision != "cancel" {
		return nil, invalid("choose continue or cancel")
	}
	pauses, e := s.cfg.Loop.Scheduler.Pauses(r.Context())
	if e != nil {
		return nil, e
	}
	i := slices.IndexFunc(pauses, func(p ChangePause) bool { return p.ID == in.ID })
	if i < 0 {
		return nil, commandError{409, Conflict{Error: "no_open_pause"}}
	}
	p := pauses[i]
	if s.cfg.Workspace != nil {
		e, _, err := s.location(p.Paper)
		if err != nil || e.Profile != requestOwner(r.Context()) {
			return nil, os.ErrNotExist
		}
	}
	var blocked scheduler.PauseBlocked
	switch e = s.cfg.Loop.Scheduler.ResolvePause(r.Context(), in.ID, in.Decision == "continue"); {
	case errors.Is(e, scheduler.ErrNoPause):
		return nil, commandError{409, Conflict{Error: "no_open_pause"}}
	case errors.Is(e, scheduler.ErrPauseChanged):
		return nil, commandError{409, Conflict{Error: "cli_changed_again"}}
	case errors.As(e, &blocked):
		return nil, commandError{409, Conflict{Error: blocked.Error()}}
	case e != nil:
		return nil, e
	}
	unlock := s.cfg.Loop.Scheduler.LockPaper(p.Paper)
	e = s.appendRecord(p.Paper, "cli-change-decision", PauseDecision{in, p.Run, p.CLI, p.Reasons})
	unlock()
	if e != nil {
		log.Printf("record pause decision: %v", e)
	}
	s.notify("run", p.Paper, p.Run)
	s.notify("review", p.Paper, p.Run)
	return s.ownerPauses(r.Context())
}

func (s *Server) ownerPauses(ctx context.Context) ([]ChangePause, error) {
	ps, err := s.cfg.Loop.Scheduler.Pauses(ctx)
	if err != nil || s.cfg.Workspace == nil {
		return ps, err
	}
	out := []ChangePause{}
	for _, p := range ps {
		e, _, err := s.location(p.Paper)
		if err != nil {
			return nil, err
		}
		if e.Profile == requestOwner(ctx) {
			out = append(out, p)
		}
	}
	return out, nil
}
