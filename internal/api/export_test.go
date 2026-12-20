package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/naming"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/benchmark"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/importer"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/exportfs"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

type workspaceRun struct {
	t      *testing.T
	s      *Server
	h      http.Handler
	store  *workspace.Store
	root   string
	p1, p2 workspace.Profile
	entry  string
	run    string
}

func finishedWorkspaceMarkdownRun(t *testing.T) *workspaceRun {
	t.Helper()
	pdf, err := os.ReadFile("../../testdata/fixtures/arxiv-2612.17337v1.pdf")
	if os.IsNotExist(err) {
		t.Skip("fixture missing")
	}
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "fakecli")
	if b, err := exec.Command("go", "build", "-o", bin, "../../cmd/fakecli").CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, b)
	}
	if err := os.Symlink(bin, filepath.Join(filepath.Dir(bin), "claude")); err != nil {
		t.Fatal(err)
	}
	routes, err := InstalledRoutes(filepath.Dir(bin))
	if err != nil {
		t.Fatal(err)
	}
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
	p2, err := store.Create(ctx, "profile-two", "")
	if err != nil {
		t.Fatal(err)
	}
	tmpPDF := filepath.Join(t.TempDir(), "invented.pdf")
	if err := os.WriteFile(tmpPDF, pdf, 0600); err != nil {
		t.Fatal(err)
	}
	rec, err := importer.ImportUpload(ctx, papers, tmpPDF, "invented.pdf")
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := store.Register(ctx, p1.ID, workspace.Registration{
		Request:   "reg-1",
		Batch:     "batch-1",
		Decisions: []workspace.Decision{{Row: "r1", Action: "register"}},
	}, map[string]workspace.Source{
		"r1": {Digest: rec.Digest, Filename: "invented.pdf", Pages: len(rec.Pages)},
	})
	if err != nil {
		t.Fatal(err)
	}
	entry := receipt.Entries[0]
	fsRoot, err := os.OpenRoot(papers)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { fsRoot.Close() })
	s := &Server{
		root:   fsRoot,
		origin: "http://127.0.0.1:9999",
		addr:   "127.0.0.1:9999",
		token:  "secret",
		cfg: Config{
			Root:      papers,
			Workspace: store,
			Loop:      &Loop{Scheduler: sched, Routes: routes, TempDir: t.TempDir()},
			Retain:    200,
			Benchmark: func(ctx context.Context) ([]benchmark.Record, error) { return benchmark.Read(ctx, sched, nil) },
		},
	}
	s.profile.active, s.profile.scope = p1.ID, "scope-1"
	mux := http.NewServeMux()
	s.loopRoutes(mux)
	s.profileActivity(mux)
	sched.SetResultPublisher(s.resultCommitted)
	w := &workspaceRun{t: t, s: s, h: s.hostCheck(mux), store: store, root: root, p1: p1, p2: p2, entry: entry}
	var draft DraftResponse
	w.call("POST", "/api/plans", PlanRequest{Paper: entry, Routes: []RouteChoice{{cli.DefaultProfiles[cli.Claude]}}}, 200, &draft)
	w.call("POST", "/api/plans/"+draft.RunID+"/approve", ApproveRequest{draft.Digest}, 200, nil)
	until := time.Now().Add(60 * time.Second)
	for sched.Snapshot().Done < 1 {
		if time.Now().After(until) {
			t.Fatal(sched.Snapshot())
		}
		time.Sleep(10 * time.Millisecond)
	}
	w.run = draft.RunID
	return w
}

func (w *workspaceRun) call(method, path string, in any, code int, out any) {
	w.t.Helper()
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			w.t.Fatal(err)
		}
		body = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, w.s.origin+path, body)
	req.Header.Set("X-App-Token", w.s.token)
	req.Header.Set("X-Profile-Scope", w.s.profile.scope)
	req.Header.Set("Origin", w.s.origin)
	if method == "POST" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	w.h.ServeHTTP(rec, req)
	if rec.Code != code {
		w.t.Fatalf("%s %s: got %d want %d: %s", method, path, rec.Code, code, rec.Body.String())
	}
	if out != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
			w.t.Fatal(err)
		}
	}
}

func TestWorkspaceNameAndExport(t *testing.T) {
	w := finishedWorkspaceMarkdownRun(t)
	ctx := t.Context()

	// Without a current result, export is blocked and name routes refuse.
	var blocked ExportState
	w.call("GET", "/api/export?paper="+w.entry, nil, 200, &blocked)
	if blocked.Blocked == "" {
		t.Fatalf("expected blocked export before apply: %+v", blocked)
	}
	w.call("GET", "/api/name?paper="+w.entry, nil, 409, nil)

	// Empty required title is refused on Yes and writes no record.
	var badPrev PreviewResponse
	w.call("POST", "/api/changeset/preview", PreviewRequest{
		Paper:      w.entry,
		Run:        w.run,
		NameFields: &NameInput{Year: "2026", Journal: "Tiny Journal", ShortName: "Colony", Title: "", OtherDetails: "optics"},
	}, 200, &badPrev)
	w.call("POST", "/api/changeset/confirm", ConfirmRequest{badPrev.PreviewRef, "yes"}, 400, nil)
	if h, err := w.s.history(w.entry); err != nil || len(h.decisions) != 0 {
		t.Fatalf("refused Yes wrote a record: %+v %v", h.decisions, err)
	}

	// Approve with an edited name.
	edited := NameInput{Year: "2026", Journal: "Tiny Journal", ShortName: "Colony", Title: "Lumina: a toy colony model", OtherDetails: "optics"}
	var prev PreviewResponse
	w.call("POST", "/api/changeset/preview", PreviewRequest{Paper: w.entry, Run: w.run, NameFields: &edited}, 200, &prev)
	wantFirst := "2026__Tiny-Journal__Colony__Lumina[colon]-a-toy-colony-model__optics"
	if prev.Name == nil || prev.Name.DisplayName != wantFirst || prev.Name.Fields.ShortName.Origin != naming.OriginUser || len(prev.Name.Changes) == 0 {
		t.Fatalf("unexpected name proposal: %+v", prev.Name)
	}
	var conf ConfirmResponse
	w.call("POST", "/api/changeset/confirm", ConfirmRequest{prev.PreviewRef, "yes"}, 200, &conf)
	if conf.ApplyError != "" {
		t.Fatal(conf.ApplyError)
	}
	stored, err := w.store.Name(ctx, w.entry)
	if err != nil || stored.DisplayName != wantFirst || stored.Fields.ShortName.Value != "Colony" {
		t.Fatalf("stored name: %+v %v", stored, err)
	}

	// Export once; check files and provenance.
	var plan ExportState
	w.call("GET", "/api/export?paper="+w.entry, nil, 200, &plan)
	wantFolder := filepath.Join(exportfs.Dir(w.root), wantFirst)
	if plan.Blocked != "" || plan.Exported || plan.Name != wantFirst || plan.Folder != wantFolder || plan.Revision != "0001" || plan.NameRevision != stored.Revision || plan.Images != 3 {
		t.Fatalf("export plan: %+v", plan)
	}
	w.call("POST", "/api/export", ExportRequest{Paper: w.entry, Name: "stale", Revision: plan.Revision, NameRevision: plan.NameRevision}, 409, nil)
	var exported ExportState
	w.call("POST", "/api/export", ExportRequest{Paper: w.entry, Name: plan.Name, Revision: plan.Revision, NameRevision: plan.NameRevision}, 200, &exported)
	if !exported.Exported || exported.Folder != wantFolder {
		t.Fatalf("exported state: %+v", exported)
	}
	firstMD, err := os.ReadFile(filepath.Join(wantFolder, wantFirst+".md"))
	if err != nil || len(firstMD) == 0 {
		t.Fatalf("exported markdown: %v", err)
	}

	// Second export says already exported.
	var again ExportState
	w.call("GET", "/api/export?paper="+w.entry, nil, 200, &again)
	if !again.Exported || again.Folder != wantFolder {
		t.Fatalf("second GET export: %+v", again)
	}
	var dup Conflict
	w.call("POST", "/api/export", ExportRequest{Paper: w.entry, Name: plan.Name, Revision: plan.Revision, NameRevision: plan.NameRevision}, 409, &dup)
	if !strings.Contains(dup.Error, "already exported") {
		t.Fatalf("second POST export: %+v", dup)
	}

	// Rename on the Result tab gives a new export folder and leaves the old one unchanged.
	renamed := NameInput{Year: "2026", Journal: "Tiny Journal", ShortName: "Nova", Title: "Nova toy model", OtherDetails: "optics"}
	var checked NameProposal
	w.call("POST", "/api/name/check", NameCheckRequest{Paper: w.entry, Fields: renamed}, 200, &checked)
	if hist, err := w.store.NameHistory(ctx, w.entry); err != nil || len(hist) != 1 {
		t.Fatalf("check wrote a name row: %+v %v", hist, err)
	}
	var saved NameState
	w.call("POST", "/api/name", NameSaveRequest{Paper: w.entry, Fields: renamed, DisplayName: checked.DisplayName, Expected: checked.Expected}, 200, &saved)
	if saved.Current == nil || saved.Current.DisplayName != checked.DisplayName {
		t.Fatalf("saved name: %+v", saved)
	}
	var nextPlan ExportState
	w.call("GET", "/api/export?paper="+w.entry, nil, 200, &nextPlan)
	if nextPlan.Exported || nextPlan.Name != checked.DisplayName || nextPlan.Folder == wantFolder {
		t.Fatalf("export plan after rename: %+v", nextPlan)
	}
	var nextExported ExportState
	w.call("POST", "/api/export", ExportRequest{Paper: w.entry, Name: nextPlan.Name, Revision: nextPlan.Revision, NameRevision: nextPlan.NameRevision}, 200, &nextExported)
	if !nextExported.Exported {
		t.Fatalf("second folder export: %+v", nextExported)
	}
	afterMD, err := os.ReadFile(filepath.Join(wantFolder, wantFirst+".md"))
	if err != nil || !bytes.Equal(afterMD, firstMD) {
		t.Fatalf("old export changed: %v", err)
	}

	// Another profile is refused on every name and export route.
	w.s.profile.active, w.s.profile.scope = w.p2.ID, "scope-2"
	w.call("GET", "/api/name?paper="+w.entry, nil, 404, nil)
	w.call("POST", "/api/name/check", NameCheckRequest{Paper: w.entry, Fields: renamed}, 404, nil)
	w.call("POST", "/api/name", NameSaveRequest{Paper: w.entry, Fields: renamed, DisplayName: checked.DisplayName, Expected: saved.Current.Revision}, 404, nil)
	w.call("GET", "/api/export?paper="+w.entry, nil, 404, nil)
	w.call("POST", "/api/export", ExportRequest{Paper: w.entry, Name: nextPlan.Name, Revision: nextPlan.Revision, NameRevision: nextPlan.NameRevision}, 404, nil)
}

func TestWorkspaceApplyCrashAfterPointerStoresNameOnce(t *testing.T) {
	w := finishedWorkspaceMarkdownRun(t)
	ctx := t.Context()

	applyStep = func(name string) error {
		if name == "pointer" {
			return errors.New("simulated crash after pointer")
		}
		return nil
	}
	t.Cleanup(func() { applyStep = nil })

	var prev PreviewResponse
	w.call("POST", "/api/changeset/preview", PreviewRequest{Paper: w.entry, Run: w.run}, 200, &prev)
	var conf ConfirmResponse
	w.call("POST", "/api/changeset/confirm", ConfirmRequest{prev.PreviewRef, "yes"}, 200, &conf)
	if conf.ApplyError == "" {
		t.Fatal("expected apply error after pointer crash")
	}
	var st ResultState
	w.call("GET", "/api/result?paper="+w.entry, nil, 200, &st)
	if st.Current == nil || st.Current.Revision != "0001" || st.Pending == nil || st.Pending.Remaining != 2 {
		t.Fatalf("result after pointer crash: %+v %+v", st, st.Pending)
	}
	if _, err := w.store.Name(ctx, w.entry); !errors.Is(err, workspace.ErrNoName) {
		t.Fatalf("name stored before name step: %v", err)
	}

	// Crash right after the name step, then Continue must skip the duplicate insert.
	applyStep = func(name string) error {
		if name == "name" {
			return errors.New("simulated crash after name")
		}
		return nil
	}
	rem := 2
	w.call("POST", "/api/result/continue", ContinueRequest{w.entry, st.Pending.PreviewID, &rem}, 500, nil)
	if hist, err := w.store.NameHistory(ctx, w.entry); err != nil || len(hist) != 1 {
		t.Fatalf("name history after name step: %+v %v", hist, err)
	}
	w.call("GET", "/api/result?paper="+w.entry, nil, 200, &st)
	if st.Pending == nil || st.Pending.Remaining != 1 {
		t.Fatalf("result after name crash: %+v", st.Pending)
	}

	applyStep = nil
	rem = 1
	w.call("POST", "/api/result/continue", ContinueRequest{w.entry, st.Pending.PreviewID, &rem}, 200, &st)
	if st.Pending != nil {
		t.Fatalf("still pending: %+v", st.Pending)
	}
	if hist, err := w.store.NameHistory(ctx, w.entry); err != nil || len(hist) != 1 || hist[0].DisplayName != prev.Name.DisplayName {
		t.Fatalf("name history after continue: %+v %v", hist, err)
	}
}
