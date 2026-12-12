package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func open(t *testing.T) *DB {
	t.Helper()
	db, err := Open(context.Background(), filepath.Join(t.TempDir(), "app.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestEffectiveSettings(t *testing.T) {
	db := open(t)
	ctx := context.Background()
	w, err := db.WriteSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if w != Wanted {
		t.Fatalf("write settings %+v want %+v", w, Wanted)
	}
	r, err := db.ReadSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !r.QueryOnly || r.JournalMode != "delete" || r.Synchronous != 3 || !r.ForeignKeys {
		t.Fatalf("read settings %+v", r)
	}
	if _, err := db.Reader().ExecContext(ctx, "CREATE TABLE t(x)"); err == nil {
		t.Fatal("query-only pool accepted a write")
	}
}

func judgment(i int, decision string) []any {
	return []any{fmt.Sprintf("j%03d", i), "2026-12-12T00:00:00.000Z", "paper-1", "run-1", fmt.Sprintf("item-%d", i), "caption",
		"cand-a", "cand-b", "codepoint-levenshtein/v1", 0.9985, 1, 700, 700, `["punctuation"]`, 0.998, decision, fmt.Sprintf("ev-%d", i)}
}

const insertJudgment = `INSERT INTO equivalence_judgments VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`

func TestMigrateAndJudgmentConstraints(t *testing.T) {
	db := open(t)
	ctx := context.Background()
	v, err := db.Migrate(ctx, Migrations)
	if err != nil || v != len(Migrations) {
		t.Fatalf("migrate: v=%d err=%v", v, err)
	}
	if v, err := db.Migrate(ctx, Migrations); err != nil || v != len(Migrations) {
		t.Fatalf("re-migrate: v=%d err=%v", v, err)
	}
	ins := func(args []any) error {
		return db.Write(ctx, func(tx *sql.Tx) error { _, err := tx.ExecContext(ctx, insertJudgment, args...); return err })
	}
	if err := ins(judgment(1, "same")); err != nil {
		t.Fatal(err)
	}
	bad := map[string][]any{
		"decision":    judgment(2, "maybe"),
		"dup event":   append(judgment(3, "same")[:16:16], "ev-1"),
		"similarity1": func() []any { a := judgment(4, "same"); a[9] = 1.0; return a }(),
		"order":       func() []any { a := judgment(5, "same"); a[6], a[7] = "z", "a"; return a }(),
		"type":        func() []any { a := judgment(6, "same"); a[10] = "one"; return a }(),
	}
	for name, a := range bad {
		if err := ins(a); err == nil {
			t.Errorf("%s: constraint did not reject", name)
		}
	}
	// Calibration query shape (LLM-Proposed): judgments per similarity band.
	var n int
	if err := db.Reader().QueryRowContext(ctx, `SELECT count(*) FROM equivalence_judgments
		WHERE metric='codepoint-levenshtein/v1' AND similarity >= 0.998 AND human_decision='same'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("calibration query n=%d err=%v", n, err)
	}
}

func TestMigrationDrift(t *testing.T) {
	db := open(t)
	ctx := context.Background()
	if _, err := db.Migrate(ctx, Migrations); err != nil {
		t.Fatal(err)
	}
	changed := []Migration{{1, "equivalence_judgments", schemaV1 + "\n-- edited"}}
	if _, err := db.Migrate(ctx, changed); !errors.Is(err, ErrMigrationDrift) {
		t.Fatalf("got %v want drift", err)
	}
}

func TestFailedMigrationRollsBack(t *testing.T) {
	db := open(t)
	ctx := context.Background()
	ms := append(append([]Migration{}, Migrations...), Migration{len(Migrations) + 1, "broken", "CREATE TABLE ok2(x INTEGER); CREATE TABLE ;"})
	v, err := db.Migrate(ctx, ms)
	if err == nil || v != len(Migrations) {
		t.Fatalf("v=%d err=%v", v, err)
	}
	var n int
	db.Reader().QueryRowContext(ctx, "SELECT count(*) FROM sqlite_schema WHERE name='ok2'").Scan(&n)
	if n != 0 {
		t.Fatal("partial migration left table ok2")
	}
	db.Reader().QueryRowContext(ctx, "SELECT count(*) FROM schema_migrations").Scan(&n)
	if n != len(Migrations) {
		t.Fatalf("schema_migrations rows=%d", n)
	}
}

func TestSerializedWritersAndRollback(t *testing.T) {
	db := open(t)
	ctx := context.Background()
	if err := db.Write(ctx, func(tx *sql.Tx) error { _, err := tx.Exec("CREATE TABLE c(n INTEGER)"); return err }); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 64)
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs <- db.Write(ctx, func(tx *sql.Tx) error {
				_, err := tx.Exec("INSERT INTO c VALUES (?)", i)
				if i%8 == 0 && err == nil {
					return errors.New("injected")
				}
				return err
			})
		}(i)
	}
	wg.Wait()
	close(errs)
	failed := 0
	for err := range errs {
		if err != nil {
			if !strings.Contains(err.Error(), "injected") {
				t.Fatal(err)
			}
			failed++
		}
	}
	var n int
	db.Reader().QueryRow("SELECT count(*) FROM c").Scan(&n)
	if failed != 8 || n != 56 {
		t.Fatalf("failed=%d rows=%d", failed, n)
	}
}

func TestBackupRestore(t *testing.T) {
	db := open(t)
	ctx := context.Background()
	if _, err := db.Migrate(ctx, Migrations); err != nil {
		t.Fatal(err)
	}
	db.Write(ctx, func(tx *sql.Tx) error { _, err := tx.Exec(insertJudgment, judgment(1, "different")...); return err })
	dest := filepath.Join(t.TempDir(), "backup.sqlite")
	if err := db.BackupTo(ctx, dest); err != nil {
		t.Fatal(err)
	}
	cp, err := Open(ctx, dest)
	if err != nil {
		t.Fatal(err)
	}
	defer cp.Close()
	if v, err := cp.Migrate(ctx, Migrations); err != nil || v != len(Migrations) {
		t.Fatalf("restored schema v=%d err=%v", v, err)
	}
	var d string
	if err := cp.Reader().QueryRow("SELECT human_decision FROM equivalence_judgments").Scan(&d); err != nil || d != "different" {
		t.Fatalf("restored row %q err=%v", d, err)
	}
	if err := db.BackupTo(ctx, dest); err == nil {
		t.Fatal("backup overwrote an existing file")
	}
}

func TestQueryCancellation(t *testing.T) {
	db := open(t)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	var n int64
	err := db.Reader().QueryRowContext(ctx, `WITH RECURSIVE r(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM r) SELECT count(*) FROM r`).Scan(&n)
	if err == nil {
		t.Fatal("unbounded query finished")
	}
	if el := time.Since(start); el > 2*time.Second {
		t.Fatalf("cancellation took %v", el)
	}
	t.Logf("cancel latency %v err=%v", time.Since(start), err)
	// The pool stays usable after an interrupted query.
	if err := db.Reader().QueryRow("SELECT 1").Scan(&n); err != nil {
		t.Fatal(err)
	}
}

func TestBusyAcrossProcessesSimulated(t *testing.T) {
	// A second handle on the same file stands in for a second process.
	db := open(t)
	ctx := context.Background()
	db.Write(ctx, func(tx *sql.Tx) error { _, err := tx.Exec("CREATE TABLE b(x)"); return err })
	other, err := Open(ctx, db.Path())
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	release := make(chan struct{})
	held := make(chan struct{})
	go db.Write(ctx, func(tx *sql.Tx) error {
		tx.Exec("INSERT INTO b VALUES (1)")
		close(held)
		<-release
		return nil
	})
	<-held
	time.AfterFunc(300*time.Millisecond, func() { close(release) })
	start := time.Now()
	if err := other.Write(ctx, func(tx *sql.Tx) error { _, err := tx.Exec("INSERT INTO b VALUES (2)"); return err }); err != nil {
		t.Fatalf("busy_timeout did not wait: %v", err)
	}
	if el := time.Since(start); el < 250*time.Millisecond {
		t.Fatalf("second writer did not wait (%v)", el)
	}
}
