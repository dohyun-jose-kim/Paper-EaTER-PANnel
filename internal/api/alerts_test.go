package api

import (
	"database/sql"
	"path/filepath"
	"slices"
	"testing"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

func TestBatchAlerts(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	db, err := sqlite.Open(ctx, filepath.Join(root, "app.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	store, err := workspace.Open(ctx, db, root)
	if err != nil {
		t.Fatal(err)
	}
	sched, err := scheduler.Open(db, scheduler.Config{Root: root, Workspace: store})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sched.Close() })
	profile, err := store.Create(ctx, "fixture", "")
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{cfg: Config{Workspace: store, Loop: &Loop{Scheduler: sched}, Retain: 50}}
	s.profile.active = profile.ID

	register := func(batch string, n int) []string {
		t.Helper()
		files := map[string]workspace.Source{}
		var d []workspace.Decision
		for range n {
			row := workspace.ID()
			files[row] = workspace.Source{Digest: workspace.ID(), Filename: "paper.pdf", Pages: 1}
			d = append(d, workspace.Decision{Row: row, Action: "register"})
		}
		out, err := store.Register(ctx, profile.ID, workspace.Registration{Request: workspace.ID(), Batch: batch, Decisions: d}, files)
		if err != nil {
			t.Fatal(err)
		}
		return out.Entries
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if err := db.Write(ctx, func(tx *sql.Tx) error { _, err := tx.Exec(q, args...); return err }); err != nil {
			t.Fatal(err)
		}
	}
	// run adds one approved run of one call, claimed by this session.
	run := func(id, entry, state string, waiting, open int) {
		t.Helper()
		exec("INSERT INTO approved_plans VALUES(?,?,'d',?,'d')", id, "profiles/"+profile.ID+"/papers/"+entry+"/runs/"+id+"/plan.json", id)
		exec("INSERT INTO jobs(call_id,run_id,owner,state,review_waiting) SELECT ?,?,id,?,? FROM app_sessions LIMIT 1", id, id, state, waiting)
		sched.SetOpenItems(entry, open)
	}
	alerts := func() map[string]Alert {
		t.Helper()
		list, err := s.currentAlerts(ctx)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]Alert{}
		for _, a := range list {
			out[a.ID] = a
		}
		return out
	}
	check := func(id string, k, n int) Alert {
		t.Helper()
		a, ok := alerts()[id]
		if !ok || a.Count != k || a.Total != n {
			t.Fatalf("%s: want %d/%d: %+v", id, k, n, alerts())
		}
		return a
	}

	three := register("b3", 3)
	s.announceImport(ctx, "b3")
	check("batch:b3:import", 3, 3)
	if len(alerts()) != 1 {
		t.Fatalf("after import: %+v", alerts())
	}

	run("r1", three[0], "running", 0, 0)
	if len(alerts()) != 0 {
		t.Fatalf("the first run ends the import alert: %+v", alerts())
	}
	exec("UPDATE jobs SET state='usable',review_waiting=1 WHERE run_id='r1'")
	sched.SetOpenItems(three[0], 1)
	if a := check("batch:b3:review", 1, 3); a.Paper != three[0] || !a.Own {
		t.Fatalf("review target: %+v", a)
	}
	run("r2", three[1], "usable", 1, 1)
	if a := check("batch:b3:review", 2, 3); !slices.Equal(slices.Sorted(slices.Values(a.Waiting)), slices.Sorted(slices.Values(three[:2]))) {
		t.Fatalf("waiting papers: %+v", a)
	}
	s.profile.active = "other"
	if a := check("batch:b3:review", 2, 3); a.Own || a.Waiting != nil || a.Paper != "" {
		t.Fatalf("another profile: %+v", a)
	}
	s.profile.active = profile.ID
	if len(alerts()) != 1 { // no "complete" beside the review alert
		t.Fatalf("one alert per batch: %+v", alerts())
	}
	// A rerun in progress takes the paper out of k.
	run("r3", three[0], "queued", 0, 1)
	check("batch:b3:review", 1, 3)

	// A resolved review ends the alert. No completion alert follows.
	exec("UPDATE jobs SET review_waiting=0")
	exec("UPDATE jobs SET state='usable' WHERE run_id='r3'")
	if len(alerts()) != 0 {
		t.Fatalf("k = 0: %+v", alerts())
	}

	single := register("b1", 1)
	run("r4", single[0], "usable", 1, 1)
	check("batch:b1:review", 1, 1)

	failed := register("bf", 1)
	run("r5", failed[0], "invalid", 0, 0)
	if a := alerts()["r5:failed"]; a.Paper != failed[0] {
		t.Fatalf("run error: %+v", alerts())
	}

	// Entries registered before the batch record: each is a batch of 1.
	legacy := register("old", 2)
	exec("DELETE FROM import_batches WHERE batch='old'")
	run("r6", legacy[0], "usable", 1, 1)
	run("r7", legacy[1], "usable", 1, 1)
	check("batch:"+legacy[0]+":review", 1, 1)
	check("batch:"+legacy[1]+":review", 1, 1)

	// An entry that left the library counts in neither k nor n.
	two := register("b2", 2)
	run("r8", two[0], "usable", 1, 1)
	check("batch:b2:review", 1, 2)
	if err := store.Unlink(ctx, profile.ID, two[1]); err != nil {
		t.Fatal(err)
	}
	check("batch:b2:review", 1, 1)

	// A supplement is a file of the batch but not a paper: the import alert
	// counts it, k/n does not.
	main, supp := workspace.ID(), workspace.ID()
	files := map[string]workspace.Source{
		main: {Digest: workspace.ID(), Filename: "paper.pdf", Pages: 1},
		supp: {Digest: workspace.ID(), Filename: "supplement.pdf", Pages: 1},
	}
	withSupp, err := store.Register(ctx, profile.ID, workspace.Registration{Request: workspace.ID(), Batch: "bs", Decisions: []workspace.Decision{
		{Row: main, Action: "register"},
		{Row: supp, Action: "link", Target: "row:" + main, Role: "supplement"},
	}}, files)
	if err != nil {
		t.Fatal(err)
	}
	s.announceImport(ctx, "bs")
	check("batch:bs:import", 2, 2)
	var paper string
	for _, id := range withSupp.Entries {
		if e, _ := store.Entry(ctx, id); e.Role == "main" {
			paper = id
		}
	}
	run("r9", paper, "usable", 1, 1)
	check("batch:bs:review", 1, 1)

	// A batch of one supplement to an existing paper has no paper of its own:
	// no import alert, and it never stays.
	e, err := store.Entry(ctx, paper)
	if err != nil {
		t.Fatal(err)
	}
	row := workspace.ID()
	if _, err := store.Register(ctx, profile.ID, workspace.Registration{Request: workspace.ID(), Batch: "so", Decisions: []workspace.Decision{
		{Row: row, Action: "link", Target: e.Paper, Role: "supplement"},
	}}, map[string]workspace.Source{row: {Digest: workspace.ID(), Filename: "s2.pdf", Pages: 1}}); err != nil {
		t.Fatal(err)
	}
	s.announceImport(ctx, "so")
	if _, ok := alerts()["batch:so:import"]; ok {
		t.Fatalf("supplement-only import: %+v", alerts())
	}
}
