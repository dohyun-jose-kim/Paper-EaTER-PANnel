package api

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

func TestBatchAppend(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	papers := filepath.Join(root, "papers")
	os.MkdirAll(papers, 0o700)
	db, err := sqlite.Open(ctx, filepath.Join(root, "app.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	store, err := workspace.Open(ctx, db, root)
	if err != nil {
		t.Fatal(err)
	}
	sched, err := scheduler.Open(db, scheduler.Config{Root: papers, Workspace: store})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sched.Close() })
	profile, _ := store.Create(ctx, "fixture", "")
	fs, _ := os.OpenRoot(papers)
	t.Cleanup(func() { fs.Close() })
	s := &Server{root: fs, origin: "http://127.0.0.1:9999", addr: "127.0.0.1:9999", token: "secret", cfg: Config{Root: papers, Workspace: store, Loop: &Loop{Scheduler: sched, TempDir: t.TempDir()}, Retain: 50}}
	t.Cleanup(s.closeSummaries)
	s.profile.active, s.profile.scope = profile.ID, "scope"
	mux := http.NewServeMux()
	s.batchRoutes(mux)
	h := s.hostCheck(mux)
	send := func(path, media string, body *bytes.Buffer, code int, out any) {
		t.Helper()
		req := httptest.NewRequest("POST", s.origin+path, body)
		req.Header.Set("X-App-Token", "secret")
		req.Header.Set("X-Profile-Scope", "scope")
		req.Header.Set("Origin", s.origin)
		req.Header.Set("Content-Type", media)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != code {
			t.Fatalf("%s: %d want %d: %s", path, w.Code, code, w.Body.String())
		}
		if out != nil {
			json.Unmarshal(w.Body.Bytes(), out)
		}
	}
	upload := func(path string, code int, names ...string) importBatch {
		t.Helper()
		var b bytes.Buffer
		m := multipart.NewWriter(&b)
		for _, n := range names {
			data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", n))
			if err != nil {
				t.Fatal(err)
			}
			p, _ := m.CreateFormFile("file", n)
			p.Write(data)
		}
		m.Close()
		var out importBatch
		send(path, m.FormDataContentType(), &b, code, &out)
		return out
	}
	const a, b = "arxiv-2612.13658v1.pdf", "arxiv-2612.17307v1.pdf"
	upload("/api/batch/append?batch=none", 409, a) // no batch is open
	open := upload("/api/batch/open", 200, a)
	if len(open.Rows) != 1 {
		t.Fatalf("open: %+v", open.Rows)
	}
	upload("/api/batch/append?batch=wrong", 409, b)
	if got := upload("/api/batch/append?batch="+open.ID, 400); len(got.Rows) != 0 {
		t.Fatal("empty append returned rows")
	}
	two := upload("/api/batch/append?batch="+open.ID, 200, b)
	if two.ID != open.ID || len(two.Rows) != 2 || two.Rows[0].ID != open.Rows[0].ID || two.Rows[1].ID == open.Rows[0].ID {
		t.Fatalf("append: %+v", two.Rows)
	}
	// The same PDF again follows the open rule: a new row with the same digest.
	three := upload("/api/batch/append?batch="+open.ID, 200, a)
	if len(three.Rows) != 3 || three.Rows[2].Digest != three.Rows[0].Digest || three.Rows[2].ID == three.Rows[0].ID {
		t.Fatalf("duplicate append: %+v", three.Rows)
	}
	var d []workspace.Decision
	for _, r := range three.Rows[:2] {
		d = append(d, workspace.Decision{Row: r.ID, Action: "register"})
	}
	d = append(d, workspace.Decision{Row: three.Rows[2].ID, Action: "exclude"})
	var reg workspace.Receipt
	body, _ := json.Marshal(workspace.Registration{Request: "r1", Batch: open.ID, Decisions: d})
	send("/api/batch/register", "application/json", bytes.NewBuffer(body), 200, &reg)
	if len(reg.Entries) != 2 {
		t.Fatalf("register: %+v", reg)
	}
	// Registration announces the import: n counts the two registered papers.
	alerts, err := s.currentAlerts(ctx)
	if err != nil || len(alerts) != 1 || alerts[0].ID != "batch:"+open.ID+":import" || alerts[0].Total != 2 || !alerts[0].Own {
		t.Fatalf("import alert: %+v %v", alerts, err)
	}
	upload("/api/batch/append?batch="+open.ID, 409, b) // batch closed by register
}
