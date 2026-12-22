package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/benchmark"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/importer"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

// Server-level checks that replace the removed browser tests (ae78965).
// The fake CLI answers every call; its folder holds the quota marker.

func restoredFixture(t *testing.T) []byte {
	t.Helper()
	pdf, err := os.ReadFile("../../testdata/fixtures/arxiv-2612.17337v1.pdf")
	if os.IsNotExist(err) {
		t.Skip("fixture missing")
	}
	if err != nil {
		t.Fatal(err)
	}
	return pdf
}

// restoredRoutes builds the fake CLI and returns its routes and folder.
func restoredRoutes(t *testing.T) (map[cli.Name]scheduler.Route, string) {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "fakecli")
	if b, err := exec.Command("go", "build", "-o", bin, "../../cmd/fakecli").CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, b)
	}
	if err := os.Symlink(bin, filepath.Join(dir, "claude")); err != nil {
		t.Fatal(err)
	}
	routes, err := InstalledRoutes(dir)
	if err != nil {
		t.Fatal(err)
	}
	return routes, dir
}

func restoredSettled(t *testing.T, sched *scheduler.Scheduler, n int) {
	t.Helper()
	until := time.Now().Add(60 * time.Second)
	for {
		p := sched.Snapshot()
		if p.Done == n && p.Phase != "processing" {
			return
		}
		if time.Now().After(until) {
			t.Fatalf("run did not settle: %+v", p)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// 1. A provider quota holds the profile's calls; one trial attempt releases them.
func TestQuotaHoldAndRecovery(t *testing.T) {
	pdf := restoredFixture(t)
	routes, bin := restoredRoutes(t)
	ctx := t.Context()
	root := t.TempDir()
	papers := filepath.Join(root, "papers")
	if err := os.MkdirAll(papers, 0700); err != nil {
		t.Fatal(err)
	}
	db, err := sqlite.Open(ctx, filepath.Join(root, "app.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	store, err := workspace.Open(ctx, db, root)
	if err != nil {
		t.Fatal(err)
	}
	sched, err := scheduler.Open(db, scheduler.Config{Root: papers, Routes: routes, Workspace: store})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sched.Close() })
	p1, err := store.Create(ctx, "profile-one", "")
	if err != nil {
		t.Fatal(err)
	}
	tmp := filepath.Join(t.TempDir(), "p.pdf")
	if err = os.WriteFile(tmp, pdf, 0600); err != nil {
		t.Fatal(err)
	}
	rec, err := importer.ImportUpload(ctx, papers, tmp, "p.pdf")
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := store.Register(ctx, p1.ID, workspace.Registration{Request: "reg-1", Batch: "batch-1", Decisions: []workspace.Decision{{Row: "r1", Action: "register"}}},
		map[string]workspace.Source{"r1": {Digest: rec.Digest, Filename: "p.pdf", Pages: len(rec.Pages)}})
	if err != nil {
		t.Fatal(err)
	}
	fsRoot, err := os.OpenRoot(papers)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { fsRoot.Close() })
	s := &Server{root: fsRoot, origin: "http://127.0.0.1:9999", addr: "127.0.0.1:9999", token: "secret", cfg: Config{
		Root: papers, Workspace: store, Retain: 200,
		Loop:      &Loop{Scheduler: sched, Routes: routes, TempDir: t.TempDir(), Voters: []int{1, 3}},
		Benchmark: func(ctx context.Context) ([]benchmark.Record, error) { return benchmark.Read(ctx, sched, nil) },
	}}
	t.Cleanup(s.closeSummaries)
	s.profile.active, s.profile.scope = p1.ID, "scope-1"
	mux := http.NewServeMux()
	s.loopRoutes(mux)
	s.profileActivity(mux)
	sched.SetResultPublisher(s.resultCommitted)
	w := &workspaceRun{t: t, s: s, h: s.hostCheck(mux), store: store, root: root, p1: p1, entry: receipt.Entries[0]}

	marker := filepath.Join(bin, "fakecli.quota")
	if err = os.WriteFile(marker, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	var draft DraftResponse
	w.call("POST", "/api/plans", PlanRequest{Paper: w.entry, Routes: []RouteChoice{{cli.DefaultProfiles[cli.Claude]}}, Repeats: 3}, 200, &draft)
	if draft.CallCount != 3 {
		t.Fatal(draft)
	}
	w.call("POST", "/api/plans/"+draft.RunID+"/approve", ApproveRequest{draft.Digest}, 200, nil)
	usage := func() workspace.Usage {
		t.Helper()
		var all []workspace.Usage
		w.call("GET", "/api/usage", nil, 200, &all)
		for _, u := range all {
			if u.CLI == "claude" {
				return u
			}
		}
		t.Fatal(all)
		return workspace.Usage{}
	}
	var hold workspace.Usage
	for until := time.Now().Add(30 * time.Second); ; {
		if hold = usage(); hold.Hold != "" && len(hold.Pending) == 2 {
			break
		}
		if time.Now().After(until) {
			t.Fatal(hold, sched.Snapshot())
		}
		time.Sleep(10 * time.Millisecond)
	}
	if hold.Counted != 1 || hold.Possible != 0 {
		t.Fatal(hold)
	}
	// A stale generation is refused; the hold stays.
	w.call("POST", "/api/quota/attempt", map[string]string{"cli": "claude", "generation": "old", "call": hold.Pending[0]}, 409, nil)
	if err = os.Remove(marker); err != nil {
		t.Fatal(err)
	}
	w.call("POST", "/api/quota/attempt", map[string]string{"cli": "claude", "generation": hold.Hold, "call": hold.Pending[0]}, 200, nil)
	restoredSettled(t, sched, 3)
	after := usage()
	if after.Counted != 3 || after.Hold != "" || after.Possible != 0 || len(after.Pending) != 0 {
		t.Fatal(after)
	}
}

// 2. A second page gets no stream, is not a tab and cannot act. A reload is no duplicate.
func TestDuplicateDashboardStream(t *testing.T) {
	s := lifecycleServer(t)
	hdr := func(page string) map[string]string {
		return map[string]string{"X-App-Token": s.Token(), "Origin": s.Origin(), "X-Page": page, "X-Client": "tab", "Sec-Fetch-Site": "same-origin"}
	}
	post := func(path, page string) int {
		return do(t, s, "POST", path, hdr(page)).StatusCode
	}
	// stream opens the event stream of a page and returns its status and a closer.
	stream := func(page string) (int, func()) {
		ctx, cancel := context.WithCancel(t.Context())
		req, _ := http.NewRequestWithContext(ctx, "GET", s.Origin()+"/api/events", nil)
		for k, v := range hdr(page) {
			req.Header.Set(k, v)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			cancel()
			t.Fatal(err)
		}
		t.Cleanup(cancel)
		return resp.StatusCode, func() { cancel(); resp.Body.Close() }
	}
	tabs := func(want int) {
		t.Helper()
		for until := time.Now().Add(5 * time.Second); s.cfg.Lifecycle.Snapshot().Tabs != want; time.Sleep(10 * time.Millisecond) {
			if time.Now().After(until) {
				t.Fatalf("tabs %d, want %d", s.cfg.Lifecycle.Snapshot().Tabs, want)
			}
		}
	}
	if got := post("/api/dashboard/claim", "first"); got != 200 {
		t.Fatal(got)
	}
	code, closeFirst := stream("first")
	if code != 200 {
		t.Fatal(code)
	}
	tabs(1)
	// The duplicate gets no stream, no tab and no command.
	if code, _ = stream("second"); code != 403 {
		t.Fatalf("duplicate stream %d", code)
	}
	if got := post("/api/closing", "second"); got != 403 {
		t.Fatalf("duplicate closing %d", got)
	}
	tabs(1)
	if s.dashboard.holds("second") || !s.dashboard.holds("first") {
		t.Fatal("wrong holder")
	}
	// A reload of the first page: the stream drops, and the same page ID attaches again.
	closeFirst()
	tabs(0)
	if got := post("/api/dashboard/claim", "first"); got != 200 || !s.dashboard.holds("first") {
		t.Fatal("reload lost the role")
	}
	code, closeFirst = stream("first")
	if code != 200 {
		t.Fatalf("reload stream %d", code)
	}
	tabs(1)
	// A claim of the second page fails while the first page is open.
	post("/api/dashboard/claim", "second")
	if s.dashboard.holds("second") {
		t.Fatal("second page took the role")
	}
	// The first page leaves with its closing beacon; the second page claims.
	closeFirst()
	if got := post("/api/closing", "first"); got != 204 {
		t.Fatalf("closing %d", got)
	}
	if got := post("/api/dashboard/claim", "second"); got != 200 || !s.dashboard.holds("second") {
		t.Fatal("second page could not claim")
	}
	code, closeSecond := stream("second")
	if code != 200 {
		t.Fatalf("second stream %d", code)
	}
	defer closeSecond()
	tabs(1)
}

// 3. A failed read gives an error and no snapshot; an empty paper gives an empty one.
func TestReviewReadFailures(t *testing.T) {
	pdf := restoredFixture(t)
	h := testLoop(t, nil)
	get := func(path string) (int, string) {
		t.Helper()
		w := restoredServe(h, h.request("GET", path, "", nil))
		return w.Code, w.Body.String()
	}
	for _, q := range []string{"", "?paper=x", "?paper=" + strings.Repeat("g", 64), "?paper=" + strings.Repeat("0", 63)} {
		if code, body := get("/api/review" + q); code != 400 || strings.Contains(body, "responseVersion") {
			t.Fatalf("%q: %d %s", q, code, body)
		}
	}
	if code, body := get("/api/review?paper=" + strings.Repeat("0", 64)); code < 400 || strings.Contains(body, "responseVersion") {
		t.Fatalf("unknown paper: %d %s", code, body)
	}
	// Cited: TestLoopIntegration (confirm with a stale preview gives 409),
	// TestDocumentReview (no usable result has no review item).
	p := h.file("paper.pdf", pdf, 200)
	var snap ReviewSnapshot
	h.send(h.request("GET", reviewRef(p.Digest), "", nil), 200, &snap)
	if snap.Paper != p.Digest || len(snap.Runs) != 0 || len(snap.ItemStates) != 0 || snap.ResponseVersion != 0 {
		t.Fatalf("%+v", snap)
	}
	// A preview for a run that does not exist writes nothing.
	before, err := h.s.history(p.Digest)
	if err != nil {
		t.Fatal(err)
	}
	for _, run := range []string{"", "no-such-run", p.Digest + "-" + strings.Repeat("0", 32)} {
		w := restoredServe(h, h.request("POST", "/api/changeset/preview", "application/json", strings.NewReader(`{"paper":"`+p.Digest+`","run":"`+run+`"}`)))
		if w.Code < 400 || w.Code >= 500 {
			t.Fatalf("preview of %q: %d %s", run, w.Code, w.Body.String())
		}
	}
	after, err := h.s.history(p.Digest)
	if err != nil || len(after.requests) != len(before.requests) || len(after.decisions) != len(before.decisions) {
		t.Fatal("a failed preview wrote a record", err)
	}
}

func restoredServe(h *loopTest, req *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

// 4. A response on an outdated version is refused, writes nothing and succeeds on retry.
// Cited: TestLoopIntegration (repeat of a request with new content gives 409),
// contract_test response-conflict (body shape). This adds the edit, the body, the history and the retry.
func TestEditedResponseVersionConflict(t *testing.T) {
	pdf := restoredFixture(t)
	routes, _ := restoredRoutes(t)
	h := testLoop(t, routes)
	h.s.cfg.Loop.Voters = []int{1, 3}
	p := h.file("paper.pdf", pdf, 200)
	var draft DraftResponse
	h.command("/api/plans", PlanRequest{Paper: p.Digest, Routes: []RouteChoice{{cli.DefaultProfiles[cli.Claude]}}, Repeats: 3}, 200, &draft)
	h.command("/api/plans/"+draft.RunID+"/approve", ApproveRequest{draft.Digest}, 200, nil)
	restoredSettled(t, h.s.cfg.Loop.Scheduler, 3)
	review := func() ReviewSnapshot {
		var v ReviewSnapshot
		h.send(h.request("GET", reviewRef(p.Digest), "", nil), 200, &v)
		return v
	}
	v0 := review()
	item := v0.Runs[0].Pages[0].Items[0].ID
	req := func(id, kind string, text *string, v ReviewSnapshot) ResponseRequest {
		return ResponseRequest{RequestID: id, Paper: p.Digest, Run: draft.RunID, Item: item, Kind: kind, Text: text, BaseResponseVersion: &v.ResponseVersion, BaseEligibilityVersion: &v.EligibilityVersion}
	}
	// Another response is saved first. The editor still holds version 0.
	h.command("/api/review/responses", req("other", "unresolved", nil, v0), 200, nil)
	text := "edited text"
	var conflict Conflict
	h.command("/api/review/responses", req("edit-1", "edit", &text, v0), 409, &conflict)
	if conflict.Error != "version_conflict" || conflict.Latest != reviewRef(p.Digest) {
		t.Fatal(conflict)
	}
	hist, err := h.s.history(p.Digest)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := hist.requests["edit-1"]; ok || len(hist.requests) != 1 || hist.responses[item].Kind != "unresolved" {
		t.Fatalf("a refused response left a record: %+v", hist.responses[item])
	}
	// The retry on the current version succeeds and keeps the text.
	v1 := review()
	if v1.ResponseVersion != 1 {
		t.Fatal(v1.Versions)
	}
	var ack SavedResponse
	h.command("/api/review/responses", req("edit-2", "edit", &text, v1), 200, &ack)
	if ack.RequestID != "edit-2" || ack.ResponseVersion != 2 {
		t.Fatal(ack)
	}
	got := review().Responses[item]
	if got.Kind != "edit" || got.Text == nil || *got.Text != text {
		t.Fatalf("%+v", got)
	}
}

// 5. Two drafts of one paper: only the approved digest runs (#31, server part).
func TestTwoDraftsApproveOnlyMatchingDigest(t *testing.T) {
	pdf := restoredFixture(t)
	routes, _ := restoredRoutes(t)
	h := testLoop(t, routes)
	sched := h.s.cfg.Loop.Scheduler
	p := h.file("paper.pdf", pdf, 200)
	route := []RouteChoice{{cli.DefaultProfiles[cli.Claude]}}
	// Two builds with the same inputs differ: the run ID is part of the frozen plan.
	var older, newer DraftResponse
	h.command("/api/plans", PlanRequest{Paper: p.Digest, Routes: route}, 200, &older)
	h.command("/api/plans", PlanRequest{Paper: p.Digest, Routes: route}, 200, &newer)
	if older.RunID == newer.RunID || older.Digest == newer.Digest || sched.Snapshot().Planned != 0 {
		t.Fatal(older.RunID, newer.RunID, sched.Snapshot())
	}
	for _, d := range []DraftResponse{older, newer} {
		var got DraftResponse
		h.send(h.request("GET", "/api/plans/"+d.RunID, "", nil), 200, &got)
		if got.RunID != d.RunID || got.Digest != d.Digest {
			t.Fatalf("read-back %s: %+v", d.RunID, got)
		}
	}
	// The displayed digest of the other draft does not match.
	var conflict Conflict
	h.command("/api/plans/"+older.RunID+"/approve", ApproveRequest{newer.Digest}, 409, &conflict)
	if conflict.Error != "digest mismatch" || conflict.Digest != older.Digest || sched.Snapshot().Planned != 0 {
		t.Fatal(conflict, sched.Snapshot())
	}
	h.command("/api/plans/"+newer.RunID+"/approve", ApproveRequest{older.Digest}, 409, nil)
	if sched.Snapshot().Planned != 0 {
		t.Fatal(sched.Snapshot())
	}
	h.command("/api/plans/"+newer.RunID+"/approve", ApproveRequest{newer.Digest}, 200, nil)
	restoredSettled(t, sched, newer.CallCount)
	if n := sched.Snapshot().Planned; n != newer.CallCount {
		t.Fatalf("planned %d, want %d", n, newer.CallCount)
	}
	var detail PaperDetail
	h.send(h.request("GET", "/api/papers/"+p.Digest, "", nil), 200, &detail)
	states := map[string]string{}
	for _, r := range detail.Runs {
		states[r.RunID] = r.State
	}
	if states[older.RunID] != "draft" || states[newer.RunID] == "draft" || states[newer.RunID] == "" {
		t.Fatalf("%v", states)
	}
}
