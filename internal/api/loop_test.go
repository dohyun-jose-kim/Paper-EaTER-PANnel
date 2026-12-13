package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/benchmark"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/vote"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

type loopTest struct {
	t *testing.T
	s *Server
	http.Handler
}

func testLoop(t *testing.T, routes map[cli.Name]scheduler.Route) *loopTest {
	root := t.TempDir()
	db, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "app.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	sched, err := scheduler.Open(db, scheduler.Config{Root: root, Routes: routes})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sched.Close() })
	fs, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { fs.Close() })
	s := &Server{root: fs, origin: "http://127.0.0.1:9999", addr: "127.0.0.1:9999", token: "secret", cfg: Config{Root: root, Loop: &Loop{sched, routes, t.TempDir()}, Retain: 200, Benchmark: func(ctx context.Context) ([]benchmark.Record, error) { return benchmark.Read(ctx, sched, nil) }}}
	mux := http.NewServeMux()
	s.loopRoutes(mux)
	s.noticeRoutes(mux)
	sched.SetResultPublisher(s.resultCommitted)
	return &loopTest{t, s, s.hostCheck(mux)}
}
func (h *loopTest) request(method, path, media string, body io.Reader) *http.Request {
	req := httptest.NewRequest(method, h.s.origin+path, body)
	req.Header.Set("X-App-Token", h.s.token)
	req.Header.Set("Origin", h.s.origin)
	req.Header.Set("Content-Type", media)
	return req
}
func (h *loopTest) send(req *http.Request, code int, out any) {
	h.t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != code {
		h.t.Fatalf("%s got %d want %d: %s", req.URL.Path, w.Code, code, w.Body.String())
	}
	if out != nil {
		if e := json.Unmarshal(w.Body.Bytes(), out); e != nil {
			h.t.Fatal(e)
		}
	}
}
func (h *loopTest) command(path string, in any, code int, out any) {
	h.t.Helper()
	b, e := json.Marshal(in)
	if e != nil {
		h.t.Fatal(e)
	}
	h.send(h.request("POST", path, "application/json", bytes.NewReader(b)), code, out)
}
func (h *loopTest) file(name string, body []byte, code int) PaperRecord {
	h.t.Helper()
	var b bytes.Buffer
	m := multipart.NewWriter(&b)
	p, e := m.CreateFormFile("file", name)
	if e != nil {
		h.t.Fatal(e)
	}
	p.Write(body)
	m.Close()
	var rec PaperRecord
	h.send(h.request("POST", "/api/papers", m.FormDataContentType(), &b), code, &rec)
	return rec
}
func TestLoopBoundary(t *testing.T) {
	h := testLoop(t, nil)
	for _, path := range []string{"/api/papers", "/api/plans", "/api/plans/example/approve", "/api/review/responses", "/api/review/rerun", "/api/changeset/preview", "/api/changeset/confirm", "/api/pauses/resolve"} {
		for _, tc := range []struct {
			key, value string
			code       int
		}{{"Origin", "", 403}, {"Origin", "http://example.invalid", 403}, {"X-App-Token", "", 401}, {"Content-Type", "text/plain", 415}, {"Host", "example.invalid", 421}} {
			r := h.request("POST", path, "application/json", nil)
			r.Header.Set(tc.key, tc.value)
			if tc.key == "Host" {
				r.Host = tc.value
			}
			h.send(r, tc.code, nil)
		}
	}
	h.file("a.pdf", []byte("garbage"), 400)
	h.file("a.pdf", []byte("%PDF-broken"), 400)
	prefix := "--boundary\r\nContent-Disposition: form-data; name=\"file\"; filename=\"a.pdf\"\r\n\r\n"
	h.send(h.request("POST", "/api/papers", "multipart/form-data; boundary=boundary", io.MultiReader(strings.NewReader(prefix), io.LimitReader(zeros{}, 201<<20))), 413, nil)
	for _, dir := range []string{h.s.cfg.Root, h.s.cfg.Loop.TempDir} {
		v, e := os.ReadDir(dir)
		if e != nil || len(v) != 0 {
			t.Fatalf("staging cleanup: %v %v", v, e)
		}
	}
}

type zeros struct{}

func (zeros) Read(b []byte) (int, error) { clear(b); return len(b), nil }
func TestLoopIntegration(t *testing.T) {
	pdf, e := os.ReadFile("../../testdata/fixtures/arxiv-2612.17337v1.pdf")
	if os.IsNotExist(e) {
		t.Skip("fixture missing")
	}
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "fakecli")
	cmd := exec.Command("go", "build", "-o", bin, "../../cmd/fakecli")
	if b, e := cmd.CombinedOutput(); e != nil {
		t.Fatalf("build: %v %s", e, b)
	}
	for _, n := range []string{"claude", "codex"} {
		if e := os.Symlink(bin, filepath.Join(dir, n)); e != nil {
			t.Fatal(e)
		}
	}
	routes, e := InstalledRoutes(dir)
	if e != nil {
		t.Fatal(e)
	}
	held := make(chan struct{})
	release := make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	defer unblock()
	agy := routes[cli.Agy]
	verify := agy.Verify
	agy.Verify = func(ctx context.Context, c scheduler.Call) error {
		if c.TaskKind == "whole-paper" {
			close(held)
			select {
			case <-release:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return verify(ctx, c)
	}
	routes[cli.Agy] = agy
	for name, route := range routes {
		validate := route.Validate
		route.Validate = func(call scheduler.Call, b json.RawMessage) bool {
			if call.Profile.Model == "missing-output" && (call.TaskRef == "1" || call.Profile.CLI != cli.Codex) {
				return false
			}
			return validate(call, b)
		}
		routes[name] = route
	}
	h := testLoop(t, routes)
	p := h.file("../paper.pdf", pdf, 200)
	if p.Filename != "paper.pdf" || p.Pages < 3 {
		t.Fatal(p)
	}
	if got := h.file("second.pdf", pdf, 200); got.Filename != p.Filename || got.Digest != p.Digest {
		t.Fatal(got)
	}
	var list []PaperRecord
	h.send(h.request("GET", "/api/papers", "", nil), 200, &list)
	if len(list) != 1 {
		t.Fatal(list)
	}
	choices := MethodChoice{Repeats: 1}
	for _, c := range []cli.Name{cli.Claude, cli.Codex, cli.Agy} {
		choices.Routes = append(choices.Routes, RouteChoice{cli.DefaultProfiles[c]})
	}
	in := PlanRequest{p.Digest, map[string]MethodChoice{"whole-paper": choices}, []int{1, 2, 3}}
	var draft DraftResponse
	h.command("/api/plans", in, 200, &draft)
	sched := h.s.cfg.Loop.Scheduler
	if draft.CallCount != 3 || sched.Snapshot().Planned != 0 {
		t.Fatal(draft)
	}
	path := "/api/plans/" + draft.RunID + "/approve"
	var conflict Conflict
	h.command(path, ApproveRequest{"wrong"}, 409, &conflict)
	if conflict.Digest != draft.Digest {
		t.Fatal(conflict)
	}
	h.command(path, ApproveRequest{draft.Digest}, 200, nil)
	h.command(path, ApproveRequest{draft.Digest}, 200, nil)
	select {
	case <-held:
	case <-time.After(30 * time.Second):
		t.Fatalf("call did not reach verify: %+v", sched.Snapshot())
	}
	preview := func() PreviewRef {
		var v PreviewRef
		h.command("/api/changeset/preview", PreviewRequest{Paper: p.Digest, Run: draft.RunID}, 200, &v)
		return v
	}
	var late PreviewResponse
	override := PreviewRequest{Paper: p.Digest, Run: draft.RunID, Override: true}
	h.command("/api/changeset/preview", override, 200, &late)
	stalePreview := late.PreviewRef
	unblock()
	until := time.Now().Add(30 * time.Second)
	for sched.Snapshot().Done < 3 {
		if time.Now().After(until) {
			t.Fatal(sched.Snapshot())
		}
		time.Sleep(10 * time.Millisecond)
	}
	h.command("/api/changeset/confirm", ConfirmRequest{stalePreview, "yes"}, 409, nil)
	review := func() ReviewSnapshot {
		var v ReviewSnapshot
		h.send(h.request("GET", reviewRef(p.Digest), "", nil), 200, &v)
		return v
	}
	snap := review()
	if len(snap.Runs) != 1 || len(snap.Runs[0].Pages) != 3 || len(snap.ItemStates) != 4 {
		t.Fatalf("unexpected review obligations: %v", snap.ItemStates)
	}
	var incomplete Conflict
	h.command("/api/changeset/confirm", ConfirmRequest{preview(), "yes"}, 409, &incomplete)
	if incomplete.Error != "review incomplete" {
		t.Fatal(incomplete)
	}
	pages := snap.Runs[0].Pages
	first := pages[0].Items[0]
	selected := pages[0].Observations[1].Candidates[0]
	candidate := selected.ID
	seq := 0
	respond := func(item, kind, candidate, judgment string, text *string) ResponseRequest {
		v := review()
		seq++
		req := ResponseRequest{fmt.Sprint(seq), p.Digest, draft.RunID, item, kind, candidate, text, judgment, &v.ResponseVersion, &v.EligibilityVersion}
		h.command("/api/review/responses", req, 200, nil)
		return req
	}
	a := respond(first.ID, "unresolved", "", "", nil)
	h.command("/api/review/responses", a, 200, nil)
	a.RequestID = "stale"
	h.command("/api/review/responses", a, 409, nil)
	respond(first.ID, "select", candidate, "", nil)
	var displayed PreviewResponse
	h.command("/api/changeset/preview", override, 200, &displayed)
	content, _ := json.Marshal(displayed.PreviewContent)
	if displayed.Digest != paperfs.Digest(content) {
		t.Fatal("displayed content digest mismatch")
	}
	confirm := ConfirmRequest{displayed.PreviewRef, "yes"}
	h.command("/api/changeset/confirm", confirm, 200, nil)
	h.command("/api/changeset/confirm", confirm, 200, nil)
	history, err := h.s.history(p.Digest)
	if err != nil {
		t.Fatal(err)
	}
	saved := history.decisions[displayed.PreviewID]
	if !saved.Override || !reflect.DeepEqual(saved.PreviewContent, &displayed.PreviewContent) {
		t.Fatal(saved)
	}
	bases := map[string]bool{}
	for _, change := range displayed.Changes {
		bases[change.Basis] = true
		if change.Item == first.ID && (change.Basis != "selected" || change.Proposed == nil || *change.Proposed != selected.Text) {
			t.Fatal("explicit choice replaced", change)
		}

	}
	if !bases["selected"] || !bases["query1-fallback"] || !bases["majority-fallback"] {
		t.Fatal(bases)
	}
	if n := sched.Snapshot().CallsWaiting; n != 3 {
		t.Fatalf("released calls with remaining items: %d", n)
	}
	var mid PaperDetail
	h.send(h.request("GET", "/api/papers/"+p.Digest, "", nil), 200, &mid)
	if n := sched.Snapshot().ReviewsWaiting; n == 0 || n != mid.ReviewCounts["unresolved"] {
		t.Fatalf("progress items %d, paper unresolved %d", n, mid.ReviewCounts["unresolved"])
	}
	edit := "Edited"
	respond(first.ID, "edit", "", "", &edit)
	near := ""
	for _, it := range pages[1].Items {
		if it.Kind == "near-match" {
			near = it.ID
		}
	}
	respond(near, "judgment", "", "unsure", nil)
	respond(near, "judgment", "", "different", nil)
	respond(near, "judgment", "", "same", nil)
	if v := review().Runs[0].Pages[1].Groups[0].Tally; !v.HasMajority() || v.Top.Votes != 2 {
		t.Fatal(v)
	}
	respond(pages[2].Items[0].ID, "acknowledge-absence", "", "", nil)
	if n := sched.Snapshot().CallsWaiting; n != 0 {
		t.Fatalf("still waiting: %d", n)
	}
	// Progress reports open review items, the same unit as the paper counts.
	if p := sched.Snapshot(); p.ReviewsWaiting != 0 {
		t.Fatalf("open items after answering all: %d", p.ReviewsWaiting)
	}
	complete := preview()
	h.command("/api/changeset/confirm", ConfirmRequest{complete, ""}, 400, nil)
	h.command("/api/changeset/confirm", ConfirmRequest{complete, "no"}, 200, nil)
	if v := review().Responses[first.ID]; v.Text == nil || *v.Text != edit {
		t.Fatal(v)
	}
	final := preview()
	h.command("/api/changeset/confirm", ConfirmRequest{final, "yes"}, 200, nil)
	hist, e := h.s.history(p.Digest)
	if e != nil || hist.decisions[final.PreviewID].Decision != "yes" {
		t.Fatal(hist, e)
	}
	var rerun DraftResponse
	h.command("/api/review/rerun", RerunRequest{p.Digest, draft.RunID, []string{near}, map[string]MethodChoice{"page": choices}}, 200, &rerun)
	if rerun.RunID == draft.RunID || rerun.CallCount != 3 || sched.Snapshot().Planned != 3 {
		t.Fatal(rerun)
	}
	b, e := h.s.root.ReadFile(filepath.Join(p.Digest, "runs", rerun.RunID, "plan.json"))
	var frozen scheduler.Plan
	if e != nil || json.Unmarshal(b, &frozen) != nil || frozen.OriginRun != draft.RunID || !slices.Equal(frozen.OriginItems, []string{near}) {
		t.Fatal("origin missing", e)
	}
	for _, c := range frozen.Calls {
		if len(c.Evidence) != 1 || c.Evidence[0].Page != 2 {
			t.Fatal(c.Evidence)
		}
	}
	h.command("/api/plans/"+rerun.RunID+"/approve", ApproveRequest{rerun.Digest}, 200, nil)
	until = time.Now().Add(20 * time.Second)
	for sched.Snapshot().Done != 6 {
		if time.Now().After(until) {
			t.Fatal(sched.Snapshot())
		}
		time.Sleep(10 * time.Millisecond)
	}
	if runs := review().Runs; len(runs) != 2 || len(runs[1].Pages) != 1 || runs[1].Pages[0].Groups[0].Tally.Planned != 3 {
		t.Fatalf("incorrect rerun scope")
	}
	var detail PaperDetail
	h.send(h.request("GET", "/api/papers/"+p.Digest, "", nil), 200, &detail)
	if len(detail.Runs) != 2 {
		t.Fatal(detail)
	}

	// Keep one candidate on page two and none on page one.
	for i := range choices.Routes {
		choices.Routes[i].Model = "missing-output"
	}
	var failed DraftResponse
	h.command("/api/plans", PlanRequest{p.Digest, map[string]MethodChoice{"page": choices}, []int{1, 2}}, 200, &failed)
	h.command("/api/plans/"+failed.RunID+"/approve", ApproveRequest{failed.Digest}, 200, nil)
	until = time.Now().Add(30 * time.Second)
	for sched.Snapshot().Done < 12 {
		if time.Now().After(until) {
			t.Fatal(sched.Snapshot())
		}
		time.Sleep(10 * time.Millisecond)
	}
	var failedPreview PreviewResponse
	h.command("/api/changeset/preview", PreviewRequest{Paper: p.Digest, Run: failed.RunID, Override: true}, 200, &failedPreview)
	// Confirmed failure boundary: a failed cohort (1/3 or 0/3 usable) never
	// receives an automatic fallback, even under override.
	if len(failedPreview.Changes) != 0 || len(failedPreview.Unresolved) != 2 {
		t.Fatal(failedPreview)
	}
	for _, u := range failedPreview.Unresolved {
		want := map[int]string{1: overrideReasons[vote.ReasonNoUsableCandidate], 2: overrideReasons[vote.ReasonFailedOutcome]}[u.Page]
		if u.Reason != want {
			t.Fatal(u)
		}
	}
	h.command("/api/changeset/confirm", ConfirmRequest{failedPreview.PreviewRef, "yes"}, 200, nil)
	recorded, err := h.s.history(p.Digest)
	if err != nil || !reflect.DeepEqual(recorded.decisions[failedPreview.PreviewID].PreviewContent, &failedPreview.PreviewContent) {
		t.Fatal("failed cohort decision changed", err)
	}
}

// TestChangePauseLoop: a CLI version change after approval pauses the
// calls; Continue accepts the new version and the run completes (decision A).
func TestChangePauseLoop(t *testing.T) {
	pdf, e := os.ReadFile("../../testdata/fixtures/arxiv-2612.17337v1.pdf")
	if os.IsNotExist(e) {
		t.Skip("fixture missing")
	}
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "fakecli")
	if b, e := exec.Command("go", "build", "-o", bin, "../../cmd/fakecli").CombinedOutput(); e != nil {
		t.Fatalf("build: %v %s", e, b)
	}
	if e := os.Symlink(bin, filepath.Join(dir, "claude")); e != nil {
		t.Fatal(e)
	}
	routes, e := InstalledRoutes(dir)
	if e != nil {
		t.Fatal(e)
	}
	h := testLoop(t, routes)
	p := h.file("paper.pdf", pdf, 200)
	in := PlanRequest{p.Digest, map[string]MethodChoice{"page": {[]RouteChoice{{cli.DefaultProfiles[cli.Claude]}}, 3}}, []int{1}}
	var draft DraftResponse
	h.command("/api/plans", in, 200, &draft)
	if e := os.WriteFile(filepath.Join(dir, "fakecli.version"), []byte("fakecli/v1 rev2"), 0600); e != nil {
		t.Fatal(e)
	}
	h.command("/api/plans/"+draft.RunID+"/approve", ApproveRequest{draft.Digest}, 200, nil)
	sched := h.s.cfg.Loop.Scheduler
	wait := func(ok func() bool) {
		t.Helper()
		deadline := time.Now().Add(30 * time.Second)
		for !ok() {
			if time.Now().After(deadline) {
				t.Fatal(sched.Snapshot())
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	wait(func() bool { return sched.Snapshot().CallsPaused == 3 })
	var pauses []ChangePause
	h.send(h.request("GET", "/api/pauses", "", nil), 200, &pauses)
	if len(pauses) != 1 || pauses[0].Paper != p.Digest || pauses[0].Run != draft.RunID || pauses[0].Calls != 3 ||
		pauses[0].Reasons[0] != "version changed fakecli fakecli/v1 -> fakecli fakecli/v1 rev2" {
		t.Fatal(pauses)
	}
	h.command("/api/pauses/resolve", PauseResolveRequest{pauses[0].ID, "maybe"}, 400, nil)
	h.command("/api/pauses/resolve", PauseResolveRequest{pauses[0].ID + 1, "continue"}, 409, nil)
	// The user sees rev2; a further change before Continue asks again.
	if e := os.WriteFile(filepath.Join(dir, "fakecli.version"), []byte("fakecli/v1 rev3"), 0600); e != nil {
		t.Fatal(e)
	}
	var conflict Conflict
	h.command("/api/pauses/resolve", PauseResolveRequest{pauses[0].ID, "continue"}, 409, &conflict)
	if conflict.Error != "cli_changed_again" {
		t.Fatal(conflict)
	}
	var left []ChangePause
	h.command("/api/pauses/resolve", PauseResolveRequest{pauses[0].ID, "continue"}, 200, &left)
	if len(left) != 0 {
		t.Fatal(left)
	}
	wait(func() bool { return sched.Snapshot().Done == 3 })
	var review ReviewSnapshot
	h.send(h.request("GET", reviewRef(p.Digest), "", nil), 200, &review)
	for _, o := range review.Runs[0].Pages[0].Observations {
		if o.Status != "usable" {
			t.Fatal(o)
		}
	}
}

func TestRejectProfileBeforeProbe(t *testing.T) {
	h := testLoop(t, nil)
	valid := cli.DefaultProfiles[cli.Claude]
	for _, bad := range []string{"-flag", "a=b", "two words", "newline\n", strings.Repeat("a", 81), ""} {
		for _, field := range []string{"model", "effort", "cli"} {
			p := valid
			switch field {
			case "model":
				p.Model = bad
			case "effort":
				if bad == "" {
					continue
				}
				p.Effort = bad
			case "cli":
				p.CLI = cli.Name(bad)
			}
			kinds := map[string]MethodChoice{"page": {Repeats: 1, Routes: []RouteChoice{{valid}, {valid}, {p}}}}
			var c Conflict
			h.command("/api/plans", PlanRequest{Paper: strings.Repeat("a", 64), Kinds: kinds}, 400, &c)
			if c.Error != p.Validate().Error() {
				t.Fatal(c)
			}
			h.command("/api/review/rerun", RerunRequest{Kinds: kinds}, 400, &c)
			if c.Error != p.Validate().Error() {
				t.Fatal(c)
			}
		}
	}
}
func TestRoutesAndNotices(t *testing.T) {
	dir := t.TempDir()
	fake := filepath.Join(dir, "fakecli")
	if err := os.WriteFile(fake, []byte("test"), 0700); err != nil {
		t.Fatal(err)
	}
	route := scheduler.Route{Executable: fake, Verify: func(context.Context, scheduler.Call) error { return nil }, Validate: func(scheduler.Call, json.RawMessage) bool { return true }}
	missing := route
	missing.Executable += "-missing"
	h := testLoop(t, map[cli.Name]scheduler.Route{cli.Claude: route, cli.Agy: missing})
	for _, path := range []string{"/api/routes", "/api/notices"} {
		req := h.request("GET", path, "", nil)
		req.Header.Del("X-App-Token")
		h.send(req, 401, nil)
	}
	var routes []AvailableRoute
	h.send(h.request("GET", "/api/routes", "", nil), 200, &routes)
	if len(routes) != len(cli.DefaultProfiles) {
		t.Fatal(routes)
	}
	for _, r := range routes {
		if r.Available != (r.CLI == cli.Claude) || (!r.Available && r.Reason == "") {
			t.Fatal(r)
		}
	}
	n := &FileVaultNotice{"period", true, "warning"}
	h.s.cfg.PendingWarning = func() (*FileVaultNotice, error) { return n, nil }
	h.s.cfg.AckWarning = func(id string) error {
		if n == nil || id != n.ID {
			return os.ErrNotExist
		}
		n = nil
		return nil
	}
	for range 2 {
		var out []FileVaultNotice
		h.send(h.request("GET", "/api/notices", "", nil), 200, &out)
		if len(out) != 1 || out[0] != *n {
			t.Fatal(out)
		}
	}
	h.command("/api/notices/ack", NoticeAck{"old"}, 404, nil)
	h.command("/api/notices/ack", NoticeAck{n.ID}, 200, nil)
	var out []FileVaultNotice
	h.send(h.request("GET", "/api/notices", "", nil), 200, &out)
	if out == nil || len(out) != 0 {
		t.Fatal(out)
	}
}
func TestUnexpectedErrorLog(t *testing.T) {
	h := testLoop(t, nil)
	var logs bytes.Buffer
	old := log.Writer()
	log.SetOutput(&logs)
	defer log.SetOutput(old)
	h.s.cfg.AckWarning = func(string) error { return errors.New("marker unavailable") }
	h.command("/api/notices/ack", NoticeAck{"private-body"}, 500, nil)
	line := logs.String()
	if !strings.Contains(line, "POST /api/notices/ack: marker unavailable") || strings.Contains(line, h.s.token) || strings.Contains(line, "private-body") {
		t.Fatal(line)
	}
}

func TestSupportedRouteVersions(t *testing.T) {
	dir := t.TempDir()
	for name := range cli.DefaultProfiles {
		if err := os.WriteFile(filepath.Join(dir, string(name)), []byte("fixture"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
	routes, err := InstalledRoutes("")
	if err != nil || len(routes) != len(cli.DefaultProfiles) {
		t.Fatal(err, routes)
	}
	for name, route := range routes {
		call := scheduler.Call{Profile: cli.DefaultProfiles[name], Account: cli.Snapshot{Version: string(name) + " " + cli.SupportedVersions[name]}}
		if err := route.Verify(t.Context(), call); err != nil {
			t.Fatal(err)
		}
		call.Account.Version += "0"
		if route.Verify(t.Context(), call) == nil {
			t.Fatal("unsupported version accepted", name)
		}
	}
}
