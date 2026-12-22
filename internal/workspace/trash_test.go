package workspace

import (
	"database/sql"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
)

type fixture struct {
	t              *testing.T
	s              *Store
	tr             *Trash
	root, papers   string
	profile, other string
	entry, source  string
	dir            string // entry directory
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}

// newFixture builds one entry with an approved run, a review log, a result
// revision and a second profile that shares the source PDF.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	ctx := t.Context()
	root := t.TempDir()
	db, err := sqlite.Open(ctx, filepath.Join(root, "app.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Migrate(ctx, sqlite.Migrations); err != nil {
		t.Fatal(err)
	}
	s, err := Open(ctx, db, root)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := s.Create(ctx, "first", "")
	b, _ := s.Create(ctx, "second", "")
	f := &fixture{t: t, s: s, root: root, papers: filepath.Join(root, "papers"), profile: a.ID, other: b.ID, entry: ID(), source: ID()}
	f.tr, err = NewTrash(ctx, s, f.papers, nil)
	if err != nil {
		t.Fatal(err)
	}
	f.tr.pause = 0
	write(t, filepath.Join(f.papers, f.source, "source.pdf"), "%PDF-1.7 fixture")
	write(t, filepath.Join(f.papers, f.source, "paper.json"), `{"Digest":"`+f.source+`"}`)
	catalog, otherEntry := ID(), ID()
	f.exec("INSERT INTO sources VALUES(?,?,?)", f.source, "x.pdf", 1)
	f.exec("INSERT INTO catalog VALUES(?,?)", catalog, f.source)
	f.exec("INSERT INTO library_entries(id,profile,paper,source,role) VALUES(?,?,?,?,'main')", f.entry, a.ID, catalog, f.source)
	f.exec("INSERT INTO library_entries(id,profile,paper,source,role) VALUES(?,?,?,?,'main')", otherEntry, b.ID, catalog, f.source)
	f.dir = filepath.Join(root, "profiles", a.ID, "papers", f.entry)
	write(t, filepath.Join(root, "profiles", b.ID, "papers", otherEntry, "note.txt"), "other profile")
	f.run("run1", "usable")
	f.revision("0001", "run1")
	// The review log holds one response for run1.
	payload := `{"Command":{"Run":"run1"}}`
	digest := paperfs.Digest([]byte(payload))
	write(t, filepath.Join(f.dir, "review", "payloads", digest+".json"), payload)
	l, _, err := paperfs.OpenLog(filepath.Join(f.dir, "review", "events.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.Append("response", map[string]any{"Schema": 1, "Digest": digest}); err != nil {
		t.Fatal(err)
	}
	l.Close()
	// Usage: one started call.
	f.exec("INSERT INTO dispatch_grants(call,profile,cli,day,state,generation) VALUES('call-run1',?,'codex',?,'started','')", a.ID, time.Now().Format(time.DateOnly))
	return f
}

func (f *fixture) exec(q string, args ...any) {
	f.t.Helper()
	err := f.s.DB.Write(f.t.Context(), func(tx *sql.Tx) error {
		_, err := tx.Exec(q, args...)
		return err
	})
	if err != nil {
		f.t.Fatal(err)
	}
}
func (f *fixture) count(q string, args ...any) int {
	f.t.Helper()
	var n int
	if err := f.s.DB.Reader().QueryRow(q, args...).Scan(&n); err != nil {
		f.t.Fatal(err)
	}
	return n
}

// run adds an approved run with one call in the given job state.
func (f *fixture) run(id, state string) {
	rel := filepath.Join("profiles", f.profile, "papers", f.entry, "runs", id)
	plan, approval := `{"runId":"`+id+`"}`, `{"approved":true}`
	write(f.t, filepath.Join(f.root, rel, "plan.json"), plan)
	write(f.t, filepath.Join(f.root, rel, "approval.json"), approval)
	f.exec("INSERT OR IGNORE INTO app_sessions VALUES('sess','closed','2026-01-01T00:00:00Z',0)")
	f.exec("INSERT INTO approved_plans VALUES(?,?,?,?,?)", id, filepath.Join(rel, "plan.json"), paperfs.Digest([]byte(plan)), filepath.Join(rel, "approval.json"), paperfs.Digest([]byte(approval)))
	f.exec("INSERT INTO jobs(call_id,run_id,owner,state) VALUES(?,?,'sess',?)", "call-"+id, id, state)
}
func (f *fixture) revision(name, run string) {
	write(f.t, filepath.Join(f.dir, "result", name, "paper.md"), "# text")
	write(f.t, filepath.Join(f.dir, "result", name, "provenance.json"), `{"runId":"`+run+`"}`)
}
func (f *fixture) current(name string) {
	b, err := os.ReadFile(filepath.Join(f.dir, "result", name, "provenance.json"))
	if err != nil {
		f.t.Fatal(err)
	}
	write(f.t, filepath.Join(f.dir, "current.json"), `{"schema":1,"revision":"`+name+`","digest":"`+paperfs.Digest(b)+`"}`)
}
func (f *fixture) exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}
func (f *fixture) usage() int {
	u, err := f.s.Usage(f.t.Context(), f.profile, time.Now())
	if err != nil {
		f.t.Fatal(err)
	}
	for _, v := range u {
		if v.CLI == "codex" {
			return v.Counted
		}
	}
	return -1
}
func (f *fixture) move(kind, run string) (TrashItem, error) {
	p, err := f.tr.Plan(f.t.Context(), f.profile, kind, f.entry, run)
	if err != nil {
		f.t.Fatal(err)
	}
	return f.tr.Move(f.t.Context(), f.profile, kind, f.entry, run, p.Digest)
}

func TestRunDeletionListsDependentsAndSurvivesPutBack(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	p, err := f.tr.Plan(ctx, f.profile, "run", f.entry, "run1")
	if err != nil {
		t.Fatal(err)
	}
	var kinds []string
	for _, i := range p.Items {
		kinds = append(kinds, i.Kind)
	}
	if strings.Join(kinds, ",") != "review-responses,revision,run-files,run" || strings.Contains(p.Title+p.Entry, f.other) {
		t.Fatalf("dependency list: %v", kinds)
	}
	// The current revision of this run blocks deletion.
	f.current("0001")
	if _, err := f.move("run", "run1"); !errors.As(err, new(Refused)) {
		t.Fatalf("current revision must refuse: %v", err)
	}
	f.revision("0002", "run0")
	f.current("0002")
	// A stale digest returns the new list and changes nothing.
	_, err = f.tr.Move(ctx, f.profile, "run", f.entry, "run1", "stale")
	var changed Changed
	if !errors.As(err, &changed) || changed.Plan.Digest == "stale" || !f.exists(filepath.Join(f.dir, "runs", "run1")) {
		t.Fatalf("stale confirm: %v", err)
	}
	item, err := f.move("run", "run1")
	if err != nil {
		t.Fatal(err)
	}
	if f.exists(filepath.Join(f.dir, "runs", "run1")) || f.exists(filepath.Join(f.dir, "result", "0001")) || !f.exists(filepath.Join(f.dir, "result", "0002")) {
		t.Fatal("files did not move as listed")
	}
	if f.count("SELECT count(*) FROM approved_plans")+f.count("SELECT count(*) FROM jobs") != 0 {
		t.Fatal("run rows remain")
	}
	if h, _ := f.tr.HiddenRuns(ctx, f.entry); !h["run1"] {
		t.Fatal("run is not hidden")
	}
	if f.usage() != 1 {
		t.Fatal("usage must survive deletion")
	}
	if !f.exists(filepath.Join(f.papers, f.source, "source.pdf")) {
		t.Fatal("source removed")
	}
	// Put back restores files and rows.
	if err := f.tr.PutBack(ctx, f.profile, item.ID); err != nil {
		t.Fatal(err)
	}
	if !f.exists(filepath.Join(f.dir, "runs", "run1", "plan.json")) || !f.exists(filepath.Join(f.dir, "result", "0001", "paper.md")) || f.count("SELECT count(*) FROM jobs") != 1 || f.exists(filepath.Join(f.root, "trash", item.ID)) {
		t.Fatal("put back incomplete")
	}
	// A conflict refuses and changes nothing.
	item, err = f.move("run", "run1")
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(f.dir, "runs", "run1", "other.txt"), "new")
	if err := f.tr.PutBack(ctx, f.profile, item.ID); !errors.As(err, new(Refused)) {
		t.Fatalf("conflict must refuse: %v", err)
	}
	if !f.exists(filepath.Join(f.root, "trash", item.ID, "data", "run", "plan.json")) || f.count("SELECT count(*) FROM jobs") != 0 {
		t.Fatal("refused put back changed state")
	}
}

func TestPaperDeletionKeepsSharedSourceAndOtherProfile(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	if _, err := f.tr.Plan(ctx, f.other, "paper", f.entry, ""); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("another profile must not reach this entry: %v", err)
	}
	item, err := f.move("paper", "")
	if err != nil {
		t.Fatal(err)
	}
	es, _ := f.s.Entries(ctx, f.profile, true)
	others, _ := f.s.Entries(ctx, f.other, true)
	if len(es) != 0 || len(others) != 1 || f.exists(f.dir) || !f.exists(filepath.Join(f.papers, f.source, "source.pdf")) || f.count("SELECT count(*) FROM catalog") != 1 {
		t.Fatal("deletion reached shared or foreign records")
	}
	if f.usage() != 1 {
		t.Fatal("usage must survive deletion")
	}
	if err := f.tr.PutBack(ctx, f.profile, item.ID); err != nil {
		t.Fatal(err)
	}
	es, _ = f.s.Entries(ctx, f.profile, true)
	if len(es) != 1 || !f.exists(filepath.Join(f.dir, "review", "events.jsonl")) || f.count("SELECT count(*) FROM approved_plans") != 1 {
		t.Fatal("put back incomplete")
	}
}

func TestActiveRunIsRefused(t *testing.T) {
	f := newFixture(t)
	f.run("run2", "running")
	if _, err := f.move("run", "run2"); !errors.As(err, new(Refused)) {
		t.Fatalf("running run must refuse: %v", err)
	}
	if _, err := f.move("paper", ""); !errors.As(err, new(Refused)) {
		t.Fatalf("paper with a running run must refuse: %v", err)
	}
	f.exec("DELETE FROM jobs WHERE run_id='run2'")
	f.exec("DELETE FROM approved_plans WHERE run_id='run2'")
}

func TestCrashBetweenStepsFinishesAtNextStart(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	crash := errors.New("crash")
	for _, step := range []string{"intent", "moved-0"} {
		f.tr.afterStep = func(s string) error {
			if s == step {
				return crash
			}
			return nil
		}
		p, _ := f.tr.Plan(ctx, f.profile, "paper", f.entry, "")
		if _, err := f.tr.Move(ctx, f.profile, "paper", f.entry, "", p.Digest); !errors.Is(err, crash) {
			t.Fatal(err)
		}
		f.tr.afterStep = nil
		if f.count("SELECT count(*) FROM trash_items WHERE state='moving'") != 1 {
			t.Fatal("intent not recorded")
		}
		if err := f.tr.Recover(ctx); err != nil {
			t.Fatal(err)
		}
		items, _ := f.tr.List(ctx, f.profile)
		if len(items) != 1 || f.exists(f.dir) || !f.exists(filepath.Join(f.root, "trash", items[0].ID, "data", "review", "events.jsonl")) {
			t.Fatalf("recovery after %s incomplete", step)
		}
		// Put back with a crash after the rows came back.
		f.tr.afterStep = func(s string) error {
			if s == "restore-intent" {
				return crash
			}
			return nil
		}
		if err := f.tr.PutBack(ctx, f.profile, items[0].ID); !errors.Is(err, crash) {
			t.Fatal(err)
		}
		f.tr.afterStep = nil
		if err := f.tr.Recover(ctx); err != nil {
			t.Fatal(err)
		}
		if !f.exists(filepath.Join(f.dir, "review", "events.jsonl")) || f.count("SELECT count(*) FROM trash_items") != 0 || f.count("SELECT count(*) FROM library_entries WHERE id=?", f.entry) != 1 {
			t.Fatalf("restore recovery after %s incomplete", step)
		}
	}
}

func TestPurgeStaysInsideTrash(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	item, err := f.move("paper", "")
	if err != nil {
		t.Fatal(err)
	}
	items, _ := f.tr.List(ctx, f.profile)
	if _, err := f.tr.Empty(ctx, f.profile, "wrong"); !errors.As(err, new(Refused)) {
		t.Fatalf("stale list must refuse: %v", err)
	}
	// Replace the item folder with a link to a folder outside the trash.
	outside := t.TempDir()
	write(t, filepath.Join(outside, "keep.txt"), "keep")
	held := filepath.Join(f.root, "held")
	trashDir := filepath.Join(f.root, "trash", item.ID)
	if err := os.Rename(trashDir, held); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, trashDir); err != nil {
		t.Fatal(err)
	}
	if _, err := f.tr.Empty(ctx, f.profile, ListDigest(items)); err == nil || !f.exists(filepath.Join(outside, "keep.txt")) {
		t.Fatalf("purge followed a link: %v", err)
	}
	os.Remove(trashDir)
	os.Rename(held, trashDir)
	// Retention: nothing is old yet, then everything is.
	if n, err := f.tr.PurgeExpired(ctx); err != nil || n != 0 {
		t.Fatal(n, err)
	}
	f.tr.Now = func() time.Time { return time.Now().Add(31 * 24 * time.Hour) }
	f.tr.afterStep = nil
	// The link attempt left the item in state "purging". Recover finishes it.
	if err := f.tr.Recover(ctx); err != nil {
		t.Fatal(err)
	}
	if f.exists(trashDir) || f.count("SELECT count(*) FROM trash_items") != 0 || !f.exists(filepath.Join(outside, "keep.txt")) || !f.exists(filepath.Join(f.papers, f.source, "source.pdf")) {
		t.Fatal("purge incomplete or too wide")
	}
}

func TestConsistencyCheckReportsAndChangesNothing(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	f.current("0001")
	if _, found, err := f.tr.Check(ctx); err != nil || len(found) != 0 {
		t.Fatalf("clean workspace reported %v %v", found, err)
	}
	write(t, filepath.Join(f.dir, "current.json"), `{"schema":1,"revision":"0001","digest":"`+strings.Repeat("0", 64)+`"}`)
	os.Remove(filepath.Join(f.papers, f.source, "source.pdf"))
	os.Remove(filepath.Join(f.dir, "runs", "run1", "plan.json"))
	before := snapshot(t, f.root)
	rows := f.count("SELECT count(*) FROM approved_plans") + f.count("SELECT count(*) FROM library_entries")
	_, found, err := f.tr.Check(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, m := range found {
		got[m.Kind] = true
	}
	if !got["result"] || !got["source"] || !got["run"] {
		t.Fatalf("missing mismatches: %v", found)
	}
	if after := snapshot(t, f.root); after != before || rows != f.count("SELECT count(*) FROM approved_plans")+f.count("SELECT count(*) FROM library_entries") {
		t.Fatal("check changed files or records")
	}
	f.tr.StartCheck(ctx)
	for range 100 {
		if f.tr.Report(f.profile).State == "done" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if r := f.tr.Report(f.profile); r.State != "done" || len(r.Mismatches) != 3 {
		t.Fatalf("report %+v", r)
	}
	if r := f.tr.Report(f.other); len(r.Mismatches) != 1 || r.Mismatches[0].Kind != "source" {
		t.Fatalf("another profile sees %+v", r.Mismatches)
	}
}

// snapshot describes every file except the database, whose files change when it opens.
func snapshot(t *testing.T, root string) string {
	t.Helper()
	var b strings.Builder
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !strings.Contains(d.Name(), "app.sqlite") {
			fi, _ := d.Info()
			data, _ := os.ReadFile(p)
			b.WriteString(p + "|" + fi.ModTime().String() + "|" + string(data) + "\n")
		}
		return nil
	})
	return b.String()
}

func TestPurgedRunStaysHiddenAndPaperPurgeRemovesTombstones(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	f.revision("0002", "run0")
	f.current("0002")
	if _, err := f.move("run", "run1"); err != nil {
		t.Fatal(err)
	}
	items, _ := f.tr.List(ctx, f.profile)
	if n, err := f.tr.Empty(ctx, f.profile, ListDigest(items)); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if h, err := f.tr.HiddenRuns(ctx, f.entry); err != nil || !h["run1"] {
		t.Fatalf("purged run is visible again: %v %v", h, err)
	}
	if items, _ := f.tr.List(ctx, f.profile); len(items) != 0 {
		t.Fatal("tombstone listed")
	}
	if n, err := f.tr.PurgeExpired(ctx); err != nil || n != 0 {
		t.Fatal(n, err)
	}
	if err := f.tr.Recover(ctx); err != nil {
		t.Fatal(err)
	}
	if _, found, err := f.tr.Check(ctx); err != nil || len(found) != 0 {
		t.Fatalf("check: %v %v", found, err)
	}
	var raw string
	f.s.DB.Reader().QueryRow("SELECT manifest FROM trash_items WHERE state='purged'").Scan(&raw)
	tomb, _ := readManifest(raw)
	if len(tomb.Tables) != 0 || len(tomb.Moves) != 0 || tomb.Plan.Title != "" || len(tomb.Plan.Items) != 0 {
		t.Fatalf("tombstone keeps content: %s", raw)
	}
	if _, err := f.move("paper", ""); err != nil {
		t.Fatal(err)
	}
	items, _ = f.tr.List(ctx, f.profile)
	if _, err := f.tr.Empty(ctx, f.profile, ListDigest(items)); err != nil {
		t.Fatal(err)
	}
	if f.count("SELECT count(*) FROM trash_items") != 0 {
		t.Fatal("tombstone outlived its entry")
	}
}

func TestPaperNamesMoveWithPaper(t *testing.T) {
	f := newFixture(t)
	f.exec("INSERT INTO paper_names(entry,revision,year,journal,short_name,title,other_details,display_name,approved_at) VALUES(?,'r1','{}','{}','{}','{}','{}','n','2026-12-20T00:00:00Z')", f.entry)
	item, err := f.move("paper", "")
	if err != nil {
		t.Fatal(err)
	}
	if f.count("SELECT count(*) FROM paper_names") != 0 {
		t.Fatal("names remain")
	}
	if err := f.tr.PutBack(t.Context(), f.profile, item.ID); err != nil {
		t.Fatal(err)
	}
	if f.count("SELECT count(*) FROM paper_names WHERE entry=?", f.entry) != 1 {
		t.Fatal("names not restored")
	}
}

func TestLegacyPaperAndRunMoveOnlyOwnedChildren(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	f.exec("DELETE FROM jobs")
	f.exec("DELETE FROM approved_plans")
	f.exec("UPDATE library_entries SET legacy=1 WHERE id=?", f.entry)
	f.exec("INSERT INTO sources VALUES(?,'y.pdf',1)", f.entry)
	f.exec("UPDATE library_entries SET source=? WHERE id=?", f.entry, f.entry)
	f.exec("UPDATE library_entries SET paper=(SELECT id FROM catalog LIMIT 1) WHERE id=?", f.entry)
	d := filepath.Join(f.papers, f.entry)
	write(t, filepath.Join(d, "source.pdf"), "%PDF-1.7 legacy")
	write(t, filepath.Join(d, "paper.json"), `{"Digest":"`+f.entry+`"}`)
	write(t, filepath.Join(d, "evidence", "v", "1-100", "x"), "e")
	write(t, filepath.Join(d, "stray.txt"), "?")
	write(t, filepath.Join(d, "current.json"), "{}")
	write(t, filepath.Join(d, "result", "0001", "provenance.json"), `{"runId":"run1"}`)
	rel := filepath.Join(f.entry, "runs", "run1")
	write(t, filepath.Join(f.papers, rel, "plan.json"), "{}")
	write(t, filepath.Join(f.papers, rel, "approval.json"), "{}")
	f.exec("INSERT OR IGNORE INTO app_sessions VALUES('sess','closed','2026-01-01T00:00:00Z',0)")
	f.exec("INSERT INTO approved_plans VALUES('run1',?,'',?,'')", filepath.Join(rel, "plan.json"), filepath.Join(rel, "approval.json"))
	f.exec("INSERT INTO jobs(call_id,run_id,owner,state) VALUES('c','run1','sess','usable')")
	// Run deletion in a legacy entry.
	item, err := f.move("run", "run1")
	if err != nil || f.exists(filepath.Join(d, "runs", "run1")) || f.exists(filepath.Join(d, "result", "0001")) || !f.exists(filepath.Join(d, "source.pdf")) {
		t.Fatalf("legacy run: %v", err)
	}
	if err := f.tr.PutBack(ctx, f.profile, item.ID); err != nil || !f.exists(filepath.Join(d, "runs", "run1", "plan.json")) {
		t.Fatalf("legacy run put back: %v", err)
	}
	// Paper deletion leaves the shared children and names the unclear one.
	p, err := f.tr.Plan(ctx, f.profile, "paper", f.entry, "")
	if err != nil || p.Blocked != "" || !strings.Contains(fmtItems(p), "Left in place: stray.txt") {
		t.Fatalf("plan: %v %q %v", err, p.Blocked, fmtItems(p))
	}
	item, err = f.move("paper", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, keep := range []string{"source.pdf", "paper.json", "evidence", "stray.txt"} {
		if !f.exists(filepath.Join(d, keep)) {
			t.Fatalf("%s moved", keep)
		}
	}
	for _, gone := range []string{"runs", "result", "current.json"} {
		if f.exists(filepath.Join(d, gone)) {
			t.Fatalf("%s stayed", gone)
		}
	}
	if err := f.tr.PutBack(ctx, f.profile, item.ID); err != nil || !f.exists(filepath.Join(d, "runs", "run1", "plan.json")) || !f.exists(filepath.Join(d, "current.json")) || f.count("SELECT count(*) FROM approved_plans") != 1 {
		t.Fatalf("legacy paper put back: %v", err)
	}
}

func fmtItems(p Plan) string {
	var b strings.Builder
	for _, i := range p.Items {
		b.WriteString(i.Label + "\n")
	}
	return b.String()
}

// Another paper can take the order number of a trashed name.
func TestPutBackAfterAnotherNameWasApproved(t *testing.T) {
	f := newFixture(t)
	const q = "INSERT INTO paper_names(entry,revision,year,journal,short_name,title,other_details,display_name,approved_at) VALUES(?,?,'{}','{}','{}','{}','{}',?,'2026-12-20T00:00:00Z')"
	f.exec(q, f.entry, "r1", "old")
	f.exec(q, f.entry, "r2", "new")
	item, err := f.move("paper", "")
	if err != nil {
		t.Fatal(err)
	}
	var other string
	if err := f.s.DB.Reader().QueryRow("SELECT id FROM library_entries WHERE profile=?", f.other).Scan(&other); err != nil {
		t.Fatal(err)
	}
	f.exec(q, other, "r3", "other")
	f.exec(q, other, "r4", "other 2")
	if err := f.tr.PutBack(t.Context(), f.profile, item.ID); err != nil {
		t.Fatal(err)
	}
	names, err := f.s.LatestNames(t.Context())
	if err != nil || names[f.entry] != "new" || names[other] != "other 2" {
		t.Fatalf("names %v, %v", names, err)
	}
	// An unlinked paper keeps its name.
	if err := f.s.Unlink(t.Context(), f.profile, f.entry); err != nil {
		t.Fatal(err)
	}
	if names, err := f.s.LatestNames(t.Context()); err != nil || names[f.entry] != "new" {
		t.Fatalf("names after unlink %v, %v", names, err)
	}
}

func TestRunOwnerOfLegacyPath(t *testing.T) {
	entry, profile := ID(), ID()
	owners := map[string]string{entry: profile}
	if got := runOwner(entry+"/runs/r/plan.json", owners); got != profile {
		t.Fatalf("legacy owner %q", got)
	}
	if got := runOwner("profiles/"+profile+"/papers/"+entry+"/runs/r/plan.json", nil); got != profile {
		t.Fatalf("owner %q", got)
	}
}

func TestSimilarPapers(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	var paper string
	if err := f.s.DB.Reader().QueryRow("SELECT paper FROM library_entries WHERE id=?", f.entry).Scan(&paper); err != nil {
		t.Fatal(err)
	}
	f.exec("INSERT INTO bibliography(revision,paper,field,scope,value,origin) VALUES('t',?,'title','','Pangenome graphs: a review','PDF metadata')", paper)
	if err := f.s.SetDOI(ctx, f.source, "10.1038/abc"); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, exceptPaper, exceptSource, doi, title, want string }{
		{"doi", "", "", "10.1038/abc", "", "doi"},
		{"title", "", "", "10.1101/xyz", "PANGENOME  graphs - a Review", "title"},
		{"short title", "", "", "", "A review", ""},
		{"same paper", paper, "", "10.1038/abc", "", ""},
		{"same bytes", "", f.source, "10.1038/abc", "", ""},
	} {
		got, err := f.s.Similar(ctx, f.profile, c.exceptPaper, c.exceptSource, c.doi, c.title)
		if err != nil {
			t.Fatal(err)
		}
		reason := ""
		if len(got) == 1 && got[0].ID == paper {
			reason = got[0].Reason
		}
		if reason != c.want || len(got) > 1 {
			t.Errorf("%s: %v, want %q", c.name, got, c.want)
		}
	}
}
