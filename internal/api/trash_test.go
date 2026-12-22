package api

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/resultfs"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

func TestTrashCommandsAndHiddenRunHistory(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	papers := filepath.Join(root, "papers")
	os.MkdirAll(papers, 0o700)
	db, err := sqlite.Open(ctx, filepath.Join(root, "app.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	store := &workspace.Store{DB: db, Root: root}
	sched, err := scheduler.Open(db, scheduler.Config{Root: papers, Workspace: store})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sched.Close() })
	trash, err := workspace.NewTrash(ctx, store, papers, nil)
	if err != nil {
		t.Fatal(err)
	}
	profile, _ := store.Create(ctx, "fixture", "")
	source, catalog, entry := workspace.ID(), workspace.ID(), workspace.ID()
	for _, q := range []string{
		"INSERT INTO sources VALUES('" + source + "','x.pdf',1)",
		"INSERT INTO catalog VALUES('" + catalog + "','" + source + "')",
		"INSERT INTO library_entries(id,profile,paper,source,role) VALUES('" + entry + "','" + profile.ID + "','" + catalog + "','" + source + "','main')",
	} {
		if err := db.Write(ctx, func(tx *sql.Tx) error { _, err := tx.Exec(q); return err }); err != nil {
			t.Fatal(err)
		}
	}
	dir := filepath.Join(root, "profiles", profile.ID, "papers", entry)
	os.MkdirAll(filepath.Join(dir, "runs", "run1"), 0o700)
	os.WriteFile(filepath.Join(dir, "runs", "run1", "plan.json"), []byte("{}"), 0o600)
	fs, _ := os.OpenRoot(papers)
	t.Cleanup(func() { fs.Close() })
	s := &Server{root: fs, origin: "http://127.0.0.1:9999", addr: "127.0.0.1:9999", token: "secret", cfg: Config{Root: papers, Workspace: store, Trash: trash, Loop: &Loop{Scheduler: sched}, Retain: 50}}
	t.Cleanup(s.closeSummaries)
	s.profile.active, s.profile.scope = profile.ID, "scope"
	// The trash must read what Apply writes: the run of the current revision stays.
	staging := resultfs.Staging(dir, "x")
	os.MkdirAll(staging, 0o700)
	os.WriteFile(filepath.Join(staging, resultfs.Markdown), []byte("# Text"), 0o600)
	if _, err := resultfs.Publish(dir, staging, nil, resultfs.Provenance{Entry: entry, Run: "run1", Markdown: paperfs.Digest([]byte("# Text"))}); err != nil {
		t.Fatal(err)
	}
	if err := resultfs.WritePointer(dir, "0001"); err != nil {
		t.Fatal(err)
	}
	if p, err := trash.Plan(ctx, profile.ID, "run", entry, "run1"); err != nil || !strings.Contains(p.Blocked, "0001 is the current result") {
		t.Fatalf("the run of the current result can be deleted: %+v %v", p, err)
	}
	os.RemoveAll(resultfs.Dir(dir))
	os.Remove(filepath.Join(dir, resultfs.PointerFile))
	// One review response of run1 sits in the review log.
	one := 1
	rec := responseRecord{Command: ResponseRequest{RequestID: "r1", Paper: entry, Run: "run1", Item: "i", Kind: "reject", BaseResponseVersion: &one, BaseEligibilityVersion: &one}, Ack: SavedResponse{"r1", Versions{ResponseVersion: 1}}}
	if err := s.appendRecord(entry, "response", rec); err != nil {
		t.Fatal(err)
	}
	if h, err := s.history(entry); err != nil || len(h.responses) != 1 {
		t.Fatalf("history before: %v %v", h.responses, err)
	}
	mux := http.NewServeMux()
	s.trashRoutes(mux)
	call := func(method, path string, in any, code int, out any) {
		t.Helper()
		var body bytes.Buffer
		json.NewEncoder(&body).Encode(in)
		req := httptest.NewRequest(method, s.origin+path, &body)
		req.Header.Set("X-App-Token", "secret")
		req.Header.Set("X-Profile-Scope", "scope")
		req.Header.Set("Origin", s.origin)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.hostCheck(mux).ServeHTTP(w, req)
		if w.Code != code {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
		if out != nil {
			json.Unmarshal(w.Body.Bytes(), out)
		}
	}
	var plan workspace.Plan
	call("GET", "/api/trash/plan?kind=run&entry="+entry+"&run=run1", nil, 200, &plan)
	var conflict Conflict
	call("POST", "/api/trash/move", MoveRequest{"run", entry, "run1", "stale"}, 409, &conflict)
	if conflict.Error != "list_changed" || conflict.Digest != plan.Digest {
		t.Fatalf("stale confirm: %+v", conflict)
	}
	call("POST", "/api/trash/move", MoveRequest{"run", entry, "run1", plan.Digest}, 200, nil)
	// The log keeps the record and replays; the hidden run's response no longer counts.
	h, err := s.history(entry)
	if err != nil || len(h.responses) != 0 || len(h.requests) != 1 {
		t.Fatalf("history after: %+v %v", h, err)
	}
	if _, err := paperfs.Replay(filepath.Join(dir, "review", "events.jsonl")); err != nil {
		t.Fatal(err)
	}
	var list TrashList
	call("GET", "/api/trash", nil, 200, &list)
	if len(list.Items) != 1 || list.RetentionDays != 30 {
		t.Fatalf("%+v", list)
	}
	call("POST", "/api/trash/empty", emptyRequest{Digest: list.Digest}, 400, nil) // no permanent confirmation
	call("POST", "/api/trash/put", itemRequest{list.Items[0].ID}, 200, nil)
	if h, _ := s.history(entry); len(h.responses) != 1 {
		t.Fatal("put back did not restore the response")
	}
	// A purged run stays hidden: its tombstone outlives the files.
	call("GET", "/api/trash/plan?kind=run&entry="+entry+"&run=run1", nil, 200, &plan)
	call("POST", "/api/trash/move", MoveRequest{"run", entry, "run1", plan.Digest}, 200, nil)
	call("GET", "/api/trash", nil, 200, &list)
	call("POST", "/api/trash/empty", emptyRequest{Digest: list.Digest, Permanent: true}, 200, nil)
	if h, err := s.history(entry); err != nil || len(h.responses) != 0 || len(h.requests) != 1 {
		t.Fatalf("history after purge: %+v %v", h, err)
	}
}
