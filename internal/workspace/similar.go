package workspace

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/naming"
)

// Similar is a catalog paper that can be the same paper as another PDF, for
// example its preprint. It is a hint for the user. Nothing is merged.
type Similar struct {
	Candidate
	Reason string `json:"reason"` // "doi" or "title"
}

// minTitleKey is the shortest title, in letters and digits, that is compared.
const minTitleKey = 10

// titleKey ignores case, spaces and punctuation. A short title gives "".
func titleKey(title string) string {
	key := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, title)
	if utf8.RuneCountInString(key) < minTitleKey {
		return ""
	}
	return key
}

// SetDOI records the DOI that an approved Markdown result gives for its source
// PDF. An empty DOI changes nothing.
func (s *Store) SetDOI(ctx context.Context, source, doi string) error {
	if doi == "" {
		return nil
	}
	return s.DB.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO source_dois(source,doi) VALUES(?,?) ON CONFLICT(source) DO UPDATE SET doi=excluded.doi", source, doi)
		return err
	})
}

// Similar lists the catalog papers with the same DOI or the same title. It
// leaves out the paper exceptPaper and papers registered from exceptSource.
// Titles come from the shared catalog and from the approved names of this
// profile; names of other profiles stay private.
func (s *Store) Similar(ctx context.Context, profile, exceptPaper, exceptSource, doi, title string) ([]Similar, error) {
	sameDOI := map[string]bool{}
	if doi != "" {
		if err := s.eachPair(ctx, func(paper, _ string) { sameDOI[paper] = true },
			`SELECT c.id,'' FROM source_dois d JOIN catalog c ON c.source=d.source WHERE d.doi=?1
UNION SELECT e.paper,'' FROM source_dois d JOIN library_entries e ON e.source=d.source WHERE d.doi=?1`, doi); err != nil {
			return nil, err
		}
	}
	want := titleKey(title)
	sameTitle := map[string]bool{}
	if want != "" {
		err := s.eachPair(ctx, func(paper, raw string) {
			var f naming.Field
			if json.Unmarshal([]byte(raw), &f) == nil && (titleKey(f.Value) == want || titleKey(f.Original) == want) {
				sameTitle[paper] = true
			}
		}, "SELECT e.paper,n.title FROM paper_names n JOIN library_entries e ON e.id=n.entry WHERE e.profile=?", profile)
		if err != nil {
			return nil, err
		}
	}
	all, err := s.Catalog(ctx, profile)
	if err != nil {
		return nil, err
	}
	var out []Similar
	for _, c := range all {
		switch {
		case c.ID == exceptPaper || c.Source == exceptSource:
		case sameDOI[c.ID]:
			out = append(out, Similar{c, "doi"})
		case want != "" && (sameTitle[c.ID] || titleKey(c.Title.Value) == want):
			out = append(out, Similar{c, "title"})
		}
	}
	return out, nil
}

// eachPair calls f for every row of a query with two text columns.
func (s *Store) eachPair(ctx context.Context, f func(a, b string), query string, args ...any) error {
	rows, err := s.DB.Reader().QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var a, b string
		if err := rows.Scan(&a, &b); err != nil {
			return err
		}
		f(a, b)
	}
	return rows.Err()
}
