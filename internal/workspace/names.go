package workspace

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/naming"
)

// namesSchema is append-only: every approved name is a new row. The five field
// columns hold a naming.Field as JSON (value, origin and original).
const namesSchema = `
CREATE TABLE IF NOT EXISTS paper_names(seq INTEGER PRIMARY KEY,entry TEXT NOT NULL REFERENCES library_entries(id),revision TEXT NOT NULL UNIQUE,year TEXT NOT NULL,journal TEXT NOT NULL,short_name TEXT NOT NULL,title TEXT NOT NULL,other_details TEXT NOT NULL,display_name TEXT NOT NULL,approved_at TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS paper_names_entry ON paper_names(entry,seq);
`

const nameColumns = "seq,entry,revision,year,journal,short_name,title,other_details,display_name,approved_at"

// ErrNoName means that no name has been approved for the entry yet.
var ErrNoName = errors.New("no name has been approved for this paper")

// PaperName is one approved name. DisplayName is the stem the user approved;
// it may differ from the stem that naming.Build gives for Fields.
type PaperName struct {
	Seq         int64         `json:"seq"`
	Entry       string        `json:"entry"`
	Revision    string        `json:"revision"`
	Fields      naming.Fields `json:"fields"`
	DisplayName string        `json:"displayName"`
	ApprovedAt  time.Time     `json:"approvedAt"`
}

// ApproveName adds the approved name of a library entry and returns it.
// expectedRevision is the revision of the name that the user saw, or "" if
// there was none; another value gives ErrStale. It never touches a directory.
func (s *Store) ApproveName(ctx context.Context, entry string, fields naming.Fields, displayName, expectedRevision string) (PaperName, error) {
	if displayName == "" {
		return PaperName{}, errors.New("enter a name")
	}
	enc := make([]string, 0, 5)
	for _, f := range []naming.Field{fields.Year, fields.Journal, fields.ShortName, fields.Title, fields.OtherDetails} {
		b, err := json.Marshal(f)
		if err != nil {
			return PaperName{}, err
		}
		enc = append(enc, string(b))
	}
	out := PaperName{Entry: entry, Revision: ID(), Fields: fields, DisplayName: displayName, ApprovedAt: time.Now().UTC()}
	err := s.DB.Write(ctx, func(tx *sql.Tx) error {
		var one int
		if e := tx.QueryRowContext(ctx, "SELECT 1 FROM library_entries WHERE id=? AND linked=1", entry).Scan(&one); e != nil {
			if errors.Is(e, sql.ErrNoRows) {
				return errors.New("unknown library entry")
			}
			return e
		}
		var current string
		if e := tx.QueryRowContext(ctx, "SELECT revision FROM paper_names WHERE entry=? ORDER BY seq DESC LIMIT 1", entry).Scan(&current); e != nil && !errors.Is(e, sql.ErrNoRows) {
			return e
		}
		if current != expectedRevision {
			return ErrStale
		}
		r, e := tx.ExecContext(ctx, "INSERT INTO paper_names(entry,revision,year,journal,short_name,title,other_details,display_name,approved_at) VALUES(?,?,?,?,?,?,?,?,?)",
			entry, out.Revision, enc[0], enc[1], enc[2], enc[3], enc[4], displayName, out.ApprovedAt.Format(time.RFC3339Nano))
		if e != nil {
			return e
		}
		out.Seq, e = r.LastInsertId()
		return e
	})
	if err != nil {
		return PaperName{}, err
	}
	return out, nil
}

// Name returns the latest approved name of the entry, or ErrNoName.
func (s *Store) Name(ctx context.Context, entry string) (PaperName, error) {
	n, err := scanPaperName(s.DB.Reader().QueryRowContext(ctx, "SELECT "+nameColumns+" FROM paper_names WHERE entry=? ORDER BY seq DESC LIMIT 1", entry))
	if errors.Is(err, sql.ErrNoRows) {
		return PaperName{}, ErrNoName
	}
	return n, err
}

// NameHistory returns every approved name of the entry, oldest first.
func (s *Store) NameHistory(ctx context.Context, entry string) ([]PaperName, error) {
	rows, err := s.DB.Reader().QueryContext(ctx, "SELECT "+nameColumns+" FROM paper_names WHERE entry=? ORDER BY seq", entry)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PaperName{}
	for rows.Next() {
		n, err := scanPaperName(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// LatestNames returns the latest approved display name of each linked library
// entry across all profiles, keyed by entry ID.
func (s *Store) LatestNames(ctx context.Context) (map[string]string, error) {
	rows, err := s.DB.Reader().QueryContext(ctx, `
SELECT p.entry, p.display_name
FROM paper_names p
JOIN library_entries e ON e.id = p.entry
WHERE e.linked = 1
  AND p.seq = (SELECT MAX(seq) FROM paper_names WHERE entry = p.entry)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var entry, name string
		if err := rows.Scan(&entry, &name); err != nil {
			return nil, err
		}
		out[entry] = name
	}
	return out, rows.Err()
}

type nameScanner interface{ Scan(...any) error }

func scanPaperName(r nameScanner) (PaperName, error) {
	var n PaperName
	var enc [5]string
	var at string
	if err := r.Scan(&n.Seq, &n.Entry, &n.Revision, &enc[0], &enc[1], &enc[2], &enc[3], &enc[4], &n.DisplayName, &at); err != nil {
		return PaperName{}, err
	}
	dst := []*naming.Field{&n.Fields.Year, &n.Fields.Journal, &n.Fields.ShortName, &n.Fields.Title, &n.Fields.OtherDetails}
	for i, e := range enc {
		if err := json.Unmarshal([]byte(e), dst[i]); err != nil {
			return PaperName{}, err
		}
	}
	var err error
	n.ApprovedAt, err = time.Parse(time.RFC3339Nano, at)
	return n, err
}
