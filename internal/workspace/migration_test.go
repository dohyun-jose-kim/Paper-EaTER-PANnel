package workspace_test

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/importer"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

func TestLegacyMigrationAndRollback(t *testing.T) {
	root := t.TempDir()
	ctx := t.Context()
	db, err := sqlite.Open(ctx, filepath.Join(root, "app.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Migrate(ctx, sqlite.Migrations[:4]); err != nil {
		t.Fatal(err)
	}
	pdf := []byte("%PDF-fixture")
	id := paperfs.Digest(pdf)
	base := filepath.Join(root, "papers", id)
	if err = paperfs.WriteImmutable(filepath.Join(base, "source.pdf"), pdf); err != nil {
		t.Fatal(err)
	}
	if err = paperfs.WriteRecord(filepath.Join(base, "paper.json"), importer.Paper{Digest: id, Filename: "fixture.pdf"}); err != nil {
		t.Fatal(err)
	}
	plan := filepath.Join(id, "runs", "legacy", "plan.json")
	approval := filepath.Join(id, "runs", "legacy", "approval.json")
	for _, p := range []string{plan, approval} {
		if err = paperfs.WriteImmutable(filepath.Join(root, "papers", p), []byte("{}")); err != nil {
			t.Fatal(err)
		}
	}
	err = db.Write(ctx, func(tx *sql.Tx) error {
		_, e := tx.Exec("INSERT INTO approved_plans VALUES(?,?,?,?,?)", "legacy", plan, paperfs.Digest([]byte("{}")), approval, paperfs.Digest([]byte("{}")))
		return e
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err = workspace.ActiveRoot(root, root); err == nil {
		t.Fatal("implicitly adopted old data")
	}
	if err = workspace.Migrate(ctx, root, root, "fixture owner"); err != nil {
		t.Fatal(err)
	}
	if err = workspace.Migrate(ctx, root, root, "fixture owner"); err != nil {
		t.Fatal(err)
	}
	active, err := workspace.ActiveRoot(root, root)
	if err != nil {
		t.Fatal(err)
	}
	checkV4 := func(root string) error {
		db, e := sqlite.Open(ctx, filepath.Join(root, "app.sqlite"))
		if e != nil {
			return e
		}
		defer db.Close()
		return db.Write(ctx, func(tx *sql.Tx) error {
			_, e := tx.Exec("INSERT INTO app_sessions VALUES('v4','active','fixture')")
			return e
		})
	}
	if checkV4(root) == nil || checkV4(active) == nil {
		t.Fatal("v4 writer succeeded")
	}
	current, err := sqlite.Open(ctx, filepath.Join(active, "app.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	store, err := workspace.Open(ctx, current, active)
	if err != nil {
		t.Fatal(err)
	}
	entry, err := store.Entry(ctx, id)
	if err != nil || !entry.Legacy || entry.Profile == "" {
		t.Fatal(entry, err)
	}
	if err = current.Close(); err != nil {
		t.Fatal(err)
	}
	if err = workspace.Rollback(ctx, root, root); err != nil {
		t.Fatal(err)
	}
	if err = checkV4(root); err != nil {
		t.Fatal(err)
	}
	if err = workspace.Migrate(ctx, root, root, "another fixture owner"); err != nil {
		t.Fatal(err)
	}
	active, err = workspace.ActiveRoot(root, root)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(active, "new-data"), []byte("preserve"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = workspace.Rollback(ctx, root, root); err == nil {
		t.Fatal("discarded a modified generation")
	}
	if _, err = os.Stat(filepath.Join(active, "new-data")); err != nil {
		t.Fatal(err)
	}
}

func TestMigrationRejectsChangedApproval(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(root, "app.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Migrate(ctx, sqlite.Migrations[:4]); err != nil {
		t.Fatal(err)
	}
	err = db.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT INTO approved_plans VALUES('missing','not-found','mismatch','missing','mismatch')")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	if err := workspace.Migrate(ctx, root, root, "fixture"); err == nil {
		t.Fatal("activated a broken migration")
	}
	if _, err = os.Stat(filepath.Join(root, "profile-workspace-v1", "ready.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
}
