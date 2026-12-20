package api

import (
	"bytes"
	"errors"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/result"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/resultfs"
)

// markdownRun is a paper with one finished whole-paper Markdown run.
type markdownRun struct {
	*loopTest
	paper, run string
	dir        string // folder of the library entry
}

func finishedMarkdownRun(t *testing.T) *markdownRun {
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
	h := testLoop(t, routes)
	p := h.file("paper.pdf", pdf, 200)
	var draft DraftResponse
	h.command("/api/plans", PlanRequest{Paper: p.Digest, Routes: []RouteChoice{{cli.DefaultProfiles[cli.Claude]}}}, 200, &draft)
	h.command("/api/plans/"+draft.RunID+"/approve", ApproveRequest{draft.Digest}, 200, nil)
	until := time.Now().Add(60 * time.Second)
	for h.s.cfg.Loop.Scheduler.Snapshot().Done < 1 {
		if time.Now().After(until) {
			t.Fatal(h.s.cfg.Loop.Scheduler.Snapshot())
		}
		time.Sleep(10 * time.Millisecond)
	}
	return &markdownRun{h, p.Digest, draft.RunID, filepath.Join(h.s.cfg.Root, p.Digest)}
}

func (m *markdownRun) approve(decision string) ConfirmResponse {
	m.t.Helper()
	var ref PreviewRef
	m.command("/api/changeset/preview", PreviewRequest{Paper: m.paper, Run: m.run}, 200, &ref)
	var out ConfirmResponse
	m.command("/api/changeset/confirm", ConfirmRequest{ref, decision}, 200, &out)
	return out
}

func (m *markdownRun) state() ResultState {
	m.t.Helper()
	var v ResultState
	m.send(m.request("GET", "/api/result?paper="+m.paper, "", nil), 200, &v)
	return v
}

func (m *markdownRun) fail(at string) {
	applyStep = func(name string) error {
		if name == at {
			return errors.New("simulated crash after " + name)
		}
		return nil
	}
	m.t.Cleanup(func() { applyStep = nil })
}

func TestApplyWritesRevisionAndRollsBack(t *testing.T) {
	m := finishedMarkdownRun(t)
	if got := m.approve("yes"); got.ApplyError != "" {
		t.Fatal(got.ApplyError)
	}
	st := m.state()
	if st.Current == nil || st.Current.Revision != "0001" || st.Pending != nil || len(st.Revisions) != 1 {
		t.Fatalf("%+v", st)
	}
	snap := m.snapshotText()
	if st.Current.Markdown != snap || !strings.HasPrefix(st.Current.Folder, m.dir) {
		t.Fatal("the stored Markdown is not the approved text")
	}
	got := map[string]bool{}
	for _, img := range st.Current.Images {
		got[img.ID] = img.File != ""
	}
	if !got["fig-1"] || !got["tab-1"] || !got["eq-1"] {
		t.Fatalf("images %+v", st.Current.Images)
	}
	for _, id := range []string{"fig-1", "tab-1", "eq-1"} {
		w := httptest.NewRecorder()
		m.ServeHTTP(w, m.request("GET", "/api/result/image?paper="+m.paper+"&revision=0001&id="+id, "", nil))
		if w.Code != 200 || w.Header().Get("Content-Type") != "image/png" || !bytes.HasPrefix(w.Body.Bytes(), []byte("\x89PNG")) {
			t.Fatalf("%s: %d %s", id, w.Code, w.Header().Get("Content-Type"))
		}
	}
	for _, q := range []string{"revision=0001&id=..%2Fprovenance", "revision=0001&id=missing", "revision=0009&id=fig-1", "revision=../x&id=fig-1"} {
		w := httptest.NewRecorder()
		m.ServeHTTP(w, m.request("GET", "/api/result/image?paper="+m.paper+"&"+q, "", nil))
		if w.Code != 400 && w.Code != 404 {
			t.Fatalf("%s: %d", q, w.Code)
		}
	}
	for _, mode := range [][2]string{{m.dir + "/current.json", "-rw-------"}, {m.dir + "/result/0001", "drwx------"}, {m.dir + "/result/0001/provenance.json", "-rw-------"}} {
		if info, err := os.Stat(mode[0]); err != nil || info.Mode().String() != mode[1] {
			t.Fatalf("%s: %v %v", mode[0], info, err)
		}
	}

	// A second revision, then the move back and forth.
	staging := filepath.Join(resultfs.Dir(m.dir), ".staging-x")
	if err := os.MkdirAll(staging, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(staging, "paper.md"), []byte("# Other"), 0600); err != nil {
		t.Fatal(err)
	}
	prov, err := resultfs.Publish(m.dir, staging, nil, resultfs.Provenance{Entry: m.paper, Markdown: paperfs.Digest([]byte("# Other")), Images: []result.Image{}})
	if err != nil || prov.Revision != "0002" {
		t.Fatal(prov, err)
	}
	use := func(id, revision, expected string, code int) {
		m.command("/api/result/revision", UseRevisionRequest{id, m.paper, revision, &expected}, code, nil)
	}
	use("r1", "0002", "0001", 200)
	if st := m.state(); st.Current.Revision != "0002" || st.Current.Markdown != "# Other" {
		t.Fatal(st.Current)
	}
	use("r1", "0002", "0001", 200) // the same request again
	use("r2", "0001", "0001", 409) // the expected revision is stale
	use("r2", "0002", "0002", 400) // already current
	use("r2", "0009", "0002", 400) // unknown
	use("r2", "0001", "0002", 200)
	st = m.state()
	if st.Current.Revision != "0001" || len(st.Revisions) != 2 || st.Revisions[0].Revision != "0002" || !st.Revisions[1].Current {
		t.Fatalf("%+v", st)
	}
	hist, err := m.s.history(m.paper)
	if err != nil || len(hist.rollbacks) != 2 || len(hist.applications) != 1 {
		t.Fatal(hist.rollbacks, hist.applications, err)
	}
	// A No never applies anything.
	if _, err := os.Stat(filepath.Join(resultfs.Dir(m.dir), "0003")); err == nil {
		t.Fatal("unexpected revision")
	}
}

func (m *markdownRun) snapshotText() string {
	m.t.Helper()
	var v ReviewSnapshot
	m.send(m.request("GET", reviewRef(m.paper), "", nil), 200, &v)
	return v.Runs[0].Documents[0].Text
}

func TestApplyContinuesAfterInterruptions(t *testing.T) {
	m := finishedMarkdownRun(t)
	// Without a Yes nothing is written.
	m.approve("no")
	if st := m.state(); st.Current != nil || st.Pending != nil || len(st.Revisions) != 0 {
		t.Fatalf("%+v", st)
	}
	continueWith := func(remaining, code int) ResultState {
		var st ResultState
		var pending = m.state().Pending
		if pending == nil {
			t.Fatal("no offer")
		}
		m.command("/api/result/continue", ContinueRequest{m.paper, pending.PreviewID, &remaining}, code, &st)
		return st
	}

	// Three figures, the document, the pointer and the record.
	m.fail("start")
	if got := m.approve("yes"); got.ApplyError == "" {
		t.Fatal("the crash was not reported")
	}
	st := m.state()
	if st.Current != nil || len(st.Revisions) != 0 || st.Pending == nil || st.Pending.Remaining != 6 {
		t.Fatalf("%+v %+v", st, st.Pending)
	}
	// Nothing runs by itself, and a stale count is refused.
	time.Sleep(50 * time.Millisecond)
	continueWith(5, 409)

	m.fail("document")
	continueWith(6, 500)
	if st = m.state(); st.Pending.Remaining != 3 {
		t.Fatalf("%+v", st.Pending)
	}
	fig := filepath.Join(resultfs.Staging(m.dir, st.Pending.PreviewID), "figures", "fig-1.png")
	before, err := os.Stat(fig)
	if err != nil {
		t.Fatal(err)
	}

	// The images stay done. The document is published; the pointer is not moved.
	m.fail("published")
	continueWith(3, 500)
	if st = m.state(); st.Current != nil || len(st.Revisions) != 1 || st.Pending.Remaining != 2 {
		t.Fatalf("%+v %+v", st, st.Pending)
	}
	after, err := os.Stat(filepath.Join(resultfs.Dir(m.dir), "0001", "figures", "fig-1.png"))
	if err != nil || !after.ModTime().Equal(before.ModTime()) || after.Size() != before.Size() {
		t.Fatalf("a finished image was written again: %v %v", after, err)
	}

	m.fail("pointer")
	continueWith(2, 500)
	if st = m.state(); st.Current == nil || st.Current.Revision != "0001" || st.Pending.Remaining != 1 {
		t.Fatalf("%+v %+v", st, st.Pending)
	}
	applyStep = nil
	continueWith(1, 200)
	st = m.state()
	if st.Pending != nil || len(st.Revisions) != 1 || st.Current.Revision != "0001" {
		t.Fatalf("%+v", st)
	}
	hist, err := m.s.history(m.paper)
	if err != nil || len(hist.applications) != 1 {
		t.Fatal(hist.applications, err)
	}
	// There is nothing left to continue.
	m.command("/api/result/continue", ContinueRequest{m.paper, "x", new(int)}, 409, nil)
}

func TestContinueRefusesAChangedBase(t *testing.T) {
	m := finishedMarkdownRun(t)
	m.fail("images")
	if got := m.approve("yes"); got.ApplyError == "" {
		t.Fatal("the crash was not reported")
	}
	pending := m.state().Pending
	if pending == nil || pending.Blocked != "" {
		t.Fatalf("%+v", pending)
	}
	// Another revision becomes current after the approval.
	staging := filepath.Join(resultfs.Dir(m.dir), ".staging-x")
	if err := os.MkdirAll(staging, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(staging, "paper.md"), []byte("# Other"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := resultfs.Publish(m.dir, staging, nil, resultfs.Provenance{Entry: m.paper, Markdown: paperfs.Digest([]byte("# Other")), Images: []result.Image{}}); err != nil {
		t.Fatal(err)
	}
	if err := resultfs.WritePointer(m.dir, "0001"); err != nil {
		t.Fatal(err)
	}
	applyStep = nil
	st := m.state()
	if st.Pending == nil || !strings.Contains(st.Pending.Blocked, "Prepare a new change set") {
		t.Fatalf("%+v", st.Pending)
	}
	var c Conflict
	m.command("/api/result/continue", ContinueRequest{m.paper, pending.PreviewID, &st.Pending.Remaining}, 409, &c)
	if !strings.Contains(c.Error, "changed after the approval") {
		t.Fatal(c)
	}
	if revs, _ := resultfs.Revisions(m.dir); len(revs) != 1 {
		t.Fatalf("revisions %v", revs)
	}
	// A new preview and a new Yes apply on top of the new base.
	if got := m.approve("yes"); got.ApplyError != "" {
		t.Fatal(got.ApplyError)
	}
	if st = m.state(); st.Current == nil || st.Current.Revision != "0002" || st.Pending != nil {
		t.Fatalf("%+v", st)
	}
}
