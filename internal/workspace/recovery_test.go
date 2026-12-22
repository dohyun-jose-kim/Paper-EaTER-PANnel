package workspace

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
)

func TestInterruptedCutover(t *testing.T) {
	for _, retry := range []bool{true, false} {
		root := t.TempDir()
		ctx := t.Context()
		db, e := sqlite.Open(ctx, filepath.Join(root, "app.sqlite"))
		if e != nil {
			t.Fatal(e)
		}
		if _, e = db.Migrate(ctx, sqlite.Migrations[:4]); e != nil {
			t.Fatal(e)
		}
		// Simulate process death after the durable retirement and before rename.
		if e = fence(ctx, db, true); e != nil {
			t.Fatal(e)
		}
		db.Close()
		if retry {
			if e = Migrate(ctx, root, root, "fixture"); e != nil {
				t.Fatal(e)
			}
		}
		if e = Rollback(ctx, root, root); e != nil {
			t.Fatal(e)
		}
		db, e = sqlite.Open(ctx, filepath.Join(root, "app.sqlite"))
		if e != nil {
			t.Fatal(e)
		}
		e = db.Write(ctx, func(tx *sql.Tx) error {
			_, e := tx.Exec("INSERT INTO app_sessions VALUES('v4','active','fixture')")
			return e
		})
		db.Close()
		if e != nil {
			t.Fatal(e)
		}
	}
}
func TestAbandonedPublication(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	db, e := sqlite.Open(ctx, filepath.Join(root, "app.sqlite"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	s, e := Open(ctx, db, root)
	if e != nil {
		t.Fatal(e)
	}
	sourceRoot := filepath.Join(root, "papers")
	for _, committed := range []bool{false, true} {
		stage := t.TempDir()
		data := []byte("unpublished")
		if committed {
			data = []byte("committed")
		}
		id := paperfs.Digest(data)
		if e = MarkPublication(stage, sourceRoot, id); e != nil {
			t.Fatal(e)
		}
		dst := filepath.Join(sourceRoot, id, "source.pdf")
		if e = paperfs.WriteImmutable(dst, data); e != nil {
			t.Fatal(e)
		}
		if committed {
			e = db.Write(ctx, func(tx *sql.Tx) error {
				_, e := tx.Exec("INSERT INTO sources VALUES(?,?,1)", id, "fixture.pdf")
				return e
			})
			if e != nil {
				t.Fatal(e)
			}
		}
		if e = s.DiscardStaging(ctx, stage, sourceRoot); e != nil {
			t.Fatal(e)
		}
		_, e = os.Stat(dst)
		if committed && e != nil || !committed && !os.IsNotExist(e) {
			t.Fatal(committed, e)
		}
	}
}
