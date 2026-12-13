package workspace_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
	w "github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

func profiles(t *testing.T) (*w.Store, w.Profile, w.Profile) {
	t.Helper()
	ctx := t.Context()
	root := t.TempDir()
	db, e := sqlite.Open(ctx, filepath.Join(root, "workspace.sqlite"))
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Close() })
	s, e := w.Open(ctx, db, root)
	if e != nil {
		t.Fatal(e)
	}
	a, e := s.Create(ctx, "first fixture", "")
	if e != nil {
		t.Fatal(e)
	}
	b, e := s.Create(ctx, "second fixture", "")
	if e != nil {
		t.Fatal(e)
	}
	return s, a, b
}
func TestBatchIsolationAndReplay(t *testing.T) {
	ctx := t.Context()
	s, a, b := profiles(t)
	original := w.Source{Digest: w.ID(), Filename: "private label.pdf", Pages: 1}
	files := map[string]w.Source{"first": original, "last": original}
	req := w.Registration{Request: w.ID(), Batch: w.ID(), Decisions: []w.Decision{{Row: "first", Action: "link", Role: "main", Target: "row:last"}, {Row: "last", Action: "register"}}}
	var receipts [2]w.Receipt
	var wg sync.WaitGroup
	for i := range receipts {
		wg.Go(func() {
			r, e := s.Register(ctx, a.ID, req, files)
			if e != nil {
				t.Error(e)
			}
			receipts[i] = r
		})
	}
	wg.Wait()
	if !reflect.DeepEqual(receipts[0], receipts[1]) || len(receipts[0].Entries) != 2 || receipts[0].Entries[0] != receipts[0].Entries[1] {
		t.Fatal(receipts)
	}
	entry, e := s.Entry(ctx, receipts[0].Entries[0])
	if e != nil {
		t.Fatal(e)
	}
	req.Decisions[0].Role = "supplement"
	if _, e = s.Register(ctx, a.ID, req, files); !errors.Is(e, w.ErrStale) {
		t.Fatal(e)
	}
	req.Request = w.ID()
	if _, e = s.Register(ctx, a.ID, req, files); !errors.Is(e, w.ErrStale) {
		t.Fatal(e)
	}
	req.Batch = w.ID()
	if _, e = s.Register(ctx, a.ID, req, files); !errors.Is(e, w.ErrStale) {
		t.Fatal(e)
	}
	c, e := s.Catalog(ctx, b.ID)
	if e != nil || len(c) != 1 || c[0].Title.Value == "private label" {
		t.Fatal(c, e)
	}
	original.Filename = "independent.pdf"
	req = w.Registration{Request: w.ID(), Batch: w.ID(), Decisions: []w.Decision{{Row: "x", Action: "link", Target: entry.Paper, Role: "supplement"}}}
	r, e := s.Register(ctx, b.ID, req, map[string]w.Source{"x": original})
	if e != nil || r.Entries[0] == entry.ID {
		t.Fatal(r, e)
	}
	correct := func(owner, field, scope, value string) {
		t.Helper()
		m, e := s.Metadata(ctx, entry.Paper, owner)
		if e != nil {
			t.Fatal(e)
		}
		f := m.Title
		if field == "journal" {
			f = m.Journal
		}
		if e = s.Correct(ctx, owner, w.Correction{Paper: entry.Paper, Field: field, Scope: scope, Value: value, Revision: f.Revision}); e != nil {
			t.Fatal(e)
		}
	}
	correct(a.ID, "title", "profile", "local")
	correct(a.ID, "journal", "profile", "local journal")
	m, e := s.Metadata(ctx, entry.Paper, b.ID)
	if e != nil || m.Title.Value != "independent" || m.Journal.Value != "" {
		t.Fatal(m, e)
	}
	correct(b.ID, "title", "global", "global")
	m, e = s.Metadata(ctx, entry.Paper, a.ID)
	if e != nil || m.Title.Value != "global" || m.Journal.Value != "local journal" {
		t.Fatal(m, e)
	}
	if e = s.Unlink(ctx, a.ID, entry.ID); e != nil {
		t.Fatal(e)
	}
	if e = s.Unlink(ctx, b.ID, r.Entries[0]); e != nil {
		t.Fatal(e)
	}
	c, e = s.Catalog(ctx, b.ID)
	if e != nil || len(c) != 1 {
		t.Fatal(c, e)
	}
	var n int
	if e = s.DB.Reader().QueryRow("SELECT count(*) FROM sources").Scan(&n); e != nil || n != 1 {
		t.Fatal(n, e)
	}
}
func TestAllowanceAcrossProfilesAndPeriods(t *testing.T) {
	ctx := t.Context()
	s, a, b := profiles(t)
	now := time.Date(2026, 1, 3, 23, 59, 0, 0, time.FixedZone("fixture", 9*3600))
	set := func(n int, mode string) {
		t.Helper()
		cfg := w.Defaults()
		cfg.Limits["codex"] = w.Limit{Mode: "hard", Value: n}
		if e := s.ChangeSettings(ctx, a.ID, w.ChangeSettings{Settings: cfg, Apply: map[string]string{"codex": mode}}, now); e != nil {
			t.Fatal(e)
		}
	}
	grant := func(owner, call string, at time.Time) string {
		t.Helper()
		r, e := s.Grant(ctx, owner, "codex", call, at)
		if e != nil {
			t.Fatal(e)
		}
		return r
	}
	set(3, "retroactive")
	var wg sync.WaitGroup
	var mu sync.Mutex
	grants := 0
	for range 8 {
		wg.Go(func() {
			r, e := s.Grant(ctx, a.ID, "codex", w.ID(), now)
			if e != nil {
				t.Error(e)
			}
			if r == "" {
				mu.Lock()
				grants++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if grants != 3 {
		t.Fatal(grants)
	}
	set(2, "retroactive")
	if grant(a.ID, "held", now) != "hard_limit" {
		t.Fatal("retroactive limit")
	}
	set(1, "reset")
	if grant(a.ID, "fresh", now) != "" || grant(a.ID, "second", now) != "hard_limit" || grant(b.ID, "other", now) != "" || grant(a.ID, "midnight", now.Add(2*time.Minute)) != "" {
		t.Fatal("allowance boundaries")
	}
}
func TestQuotaTrialOwnerGenerationAndOutcome(t *testing.T) {
	ctx := context.Background()
	s, a, b := profiles(t)
	grant := func(p, id string) string {
		r, e := s.Grant(ctx, p, "agy", id, time.Now())
		if e != nil {
			t.Fatal(e)
		}
		return r
	}
	finish := func(id string, ex, ok bool) {
		t.Helper()
		if e := s.DB.Write(ctx, func(tx *sql.Tx) error { return w.RecordQuota(tx, "agy", id, ex, ok) }); e != nil {
			t.Fatal(e)
		}
	}
	grant(a.ID, "older")
	grant(a.ID, "exhausted")
	finish("exhausted", true, false)
	if grant(b.ID, "trial") != "provider_quota" || grant(a.ID, "other") != "provider_quota" {
		t.Fatal("hold not shared")
	}
	u, e := s.Usage(ctx, b.ID, time.Now())
	if e != nil {
		t.Fatal(e)
	}
	g := u[2].Hold
	if s.AuthorizeTrial(ctx, a.ID, "agy", g, "trial") == nil {
		t.Fatal("other owner authorized trial")
	}
	if e = s.AuthorizeTrial(ctx, b.ID, "agy", g, "trial"); e != nil {
		t.Fatal(e)
	}
	if s.AuthorizeTrial(ctx, a.ID, "agy", g, "other") == nil {
		t.Fatal("two trials")
	}
	finish("older", false, true)
	if grant(b.ID, "trial") != "" {
		t.Fatal("authorized call blocked")
	}
	finish("trial", false, false)
	u, e = s.Usage(ctx, a.ID, time.Now())
	if e != nil || u[2].Hold == "" || u[2].Hold == g {
		t.Fatal(u, e)
	}
	if e = s.AuthorizeTrial(ctx, a.ID, "agy", u[2].Hold, "other"); e != nil {
		t.Fatal(e)
	}
	grant(a.ID, "other")
	finish("other", false, true)
	if grant(b.ID, "next") != "" {
		t.Fatal("recovery failed")
	}
}
