package workspace

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/naming"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
)

// namesTestStore opens a store with one linked library entry.
func namesTestStore(t *testing.T) (*Store, string) {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "app.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	s, err := Open(ctx, db, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	entry := ID()
	err = db.Write(ctx, func(tx *sql.Tx) error {
		for _, q := range []string{
			"INSERT INTO user_profiles VALUES('p','P','{}')",
			"INSERT INTO sources VALUES('s','invented.pdf',1)",
			"INSERT INTO catalog VALUES('c','s')",
		} {
			if _, err := tx.ExecContext(ctx, q); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, "INSERT INTO library_entries(id,profile,paper,source,role) VALUES(?,?,?,?,?)", entry, "p", "c", "s", "main")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return s, entry
}

func nameFields(short string) naming.Fields {
	return naming.Fields{
		Year:         naming.Field{Value: "2025", Origin: naming.OriginSource},
		Journal:      naming.Field{Value: "JTT", Origin: naming.OriginSource, Original: "Journal of Tiny Things"},
		ShortName:    naming.Field{Value: short, Origin: naming.OriginUser},
		Title:        naming.Field{Value: "Lumina: a toy model", Origin: naming.OriginSource},
		OtherDetails: naming.Field{Value: "optics", Origin: naming.OriginProposal},
	}
}

func TestPaperNames(t *testing.T) {
	ctx := context.Background()
	s, entry := namesTestStore(t)

	if _, err := s.Name(ctx, entry); !errors.Is(err, ErrNoName) {
		t.Fatalf("Name before approval: %v", err)
	}
	first, err := s.ApproveName(ctx, entry, nameFields("Lumina"), "2025__JTT__Lumina__Lumina[colon]-a-toy-model__optics", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApproveName(ctx, entry, nameFields("Lux"), "2025__JTT__Lux__t__o", ""); !errors.Is(err, ErrStale) {
		t.Errorf("approval without the current revision: got %v, want ErrStale", err)
	}
	if _, err := s.ApproveName(ctx, entry, nameFields("Lux"), "2025__JTT__Lux__t__o", "no-such-revision"); !errors.Is(err, ErrStale) {
		t.Errorf("approval with another revision: got %v, want ErrStale", err)
	}
	second, err := s.ApproveName(ctx, entry, nameFields("Lux"), "2025__JTT__Lux__t__o", first.Revision)
	if err != nil {
		t.Fatal(err)
	}

	latest, err := s.Name(ctx, entry)
	if err != nil {
		t.Fatal(err)
	}
	if latest.Revision != second.Revision || latest.DisplayName != "2025__JTT__Lux__t__o" || latest.Fields != nameFields("Lux") {
		t.Errorf("latest name: %+v", latest)
	}
	history, err := s.NameHistory(ctx, entry)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 || history[0].Revision != first.Revision || history[1].Revision != second.Revision {
		t.Fatalf("history: %+v", history)
	}
	if history[0].Fields != nameFields("Lumina") || history[0].Fields.Journal.Original != "Journal of Tiny Things" {
		t.Errorf("the first name changed: %+v", history[0])
	}
	if history[1].ApprovedAt.Before(history[0].ApprovedAt) {
		t.Errorf("approval times are out of order: %v, %v", history[0].ApprovedAt, history[1].ApprovedAt)
	}
}

func TestPaperNamesRejects(t *testing.T) {
	ctx := context.Background()
	s, entry := namesTestStore(t)
	if _, err := s.ApproveName(ctx, "unknown", nameFields("Lumina"), "name", ""); err == nil {
		t.Error("an unknown entry was accepted")
	}
	if _, err := s.ApproveName(ctx, entry, nameFields("Lumina"), "", ""); err == nil {
		t.Error("an empty name was accepted")
	}
	history, err := s.NameHistory(ctx, entry)
	if err != nil || len(history) != 0 {
		t.Errorf("history after rejected approvals: %+v, %v", history, err)
	}
}
