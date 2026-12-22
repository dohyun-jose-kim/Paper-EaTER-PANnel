package workspace

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
)

type Field struct {
	Value    string `json:"value"`
	Source   string `json:"source"`
	Revision string `json:"revision"`
}
type Metadata struct {
	Title   Field `json:"title"`
	Journal Field `json:"journal"`
}
type Candidate struct {
	ID     string `json:"id"`
	Source string `json:"source"`
	Metadata
}

// ImportBatches maps a library entry to the import batch that registered it.
// An entry without a record is its own batch: it was registered before the
// record existed, or it came from a Catalog link. A row stays when its entry
// goes to the trash, so Put back restores the membership.
func (s *Store) ImportBatches(ctx context.Context) (map[string]string, error) {
	rows, err := s.DB.Reader().QueryContext(ctx, "SELECT entry,batch FROM import_batches")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var entry, batch string
		if err := rows.Scan(&entry, &batch); err != nil {
			return nil, err
		}
		out[entry] = batch
	}
	return out, rows.Err()
}

type Query interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func field(ctx context.Context, q Query, paper, profile, key string) (Field, error) {
	var f Field
	err := q.QueryRowContext(ctx, `SELECT value,CASE WHEN origin='PDF metadata' THEN origin WHEN scope='' THEN 'Global' ELSE 'This profile only' END,revision FROM bibliography WHERE paper=? AND field=? AND scope IN ('',?) ORDER BY seq DESC LIMIT 1`, paper, key, profile).Scan(&f.Value, &f.Source, &f.Revision)
	if !errors.Is(err, sql.ErrNoRows) {
		return f, err
	}
	if key == "journal" {
		return Field{Source: "Unknown"}, nil
	}
	var name, source string
	err = q.QueryRowContext(ctx, "SELECT coalesce(f.name,''),c.source FROM catalog c LEFT JOIN profile_filenames f ON f.source=c.source AND f.profile=? WHERE c.id=?", profile, paper).Scan(&name, &source)
	if err == nil && name == "" {
		return Field{Value: "PDF " + source[:min(12, len(source))], Source: "Source digest"}, nil
	}
	return Field{Value: strings.TrimSuffix(name, filepath.Ext(name)), Source: "Filename"}, err
}
func metadata(ctx context.Context, q Query, paper, profile string) (Metadata, error) {
	var m Metadata
	var err error
	if m.Title, err = field(ctx, q, paper, profile, "title"); err != nil {
		return m, err
	}
	m.Journal, err = field(ctx, q, paper, profile, "journal")
	return m, err
}
func (s *Store) Metadata(ctx context.Context, paper, profile string) (Metadata, error) {
	tx, err := s.DB.Reader().BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return Metadata{}, err
	}
	defer tx.Rollback()
	m, err := metadata(ctx, tx, paper, profile)
	if err != nil {
		return m, err
	}
	return m, tx.Commit()
}
func (s *Store) Catalog(ctx context.Context, profile string) ([]Candidate, error) {
	tx, err := s.DB.Reader().BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, "SELECT id,source FROM catalog ORDER BY id")
	if err != nil {
		return nil, err
	}
	out := []Candidate{}
	for rows.Next() {
		var c Candidate
		if err := rows.Scan(&c.ID, &c.Source); err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, c)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Metadata, err = metadata(ctx, tx, out[i].ID, profile)
		if err != nil {
			return nil, err
		}
	}
	return out, tx.Commit()
}

type Correction struct {
	Paper    string `json:"paper"`
	Field    string `json:"field"`
	Scope    string `json:"scope"`
	Value    string `json:"value"`
	Revision string `json:"revision"`
}

var ErrStale = errors.New("selection changed; review the current value")

func (s *Store) Correct(ctx context.Context, profile string, in Correction) error {
	if (in.Field != "title" && in.Field != "journal") || (in.Scope != "global" && in.Scope != "profile") || strings.TrimSpace(in.Value) == "" {
		return errors.New("choose a field, scope and value")
	}
	return s.DB.Write(ctx, func(tx *sql.Tx) error {
		var owned int
		if err := tx.QueryRowContext(ctx, "SELECT 1 FROM library_entries WHERE profile=? AND paper=? AND linked=1 LIMIT 1", profile, in.Paper).Scan(&owned); err != nil {
			return ErrStale
		}
		current, err := field(ctx, tx, in.Paper, profile, in.Field)
		if err != nil {
			return err
		}
		if current.Revision != in.Revision {
			return ErrStale
		}
		scope := profile
		if in.Scope == "global" {
			scope = ""
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO bibliography(revision,paper,field,scope,value) VALUES(?,?,?,?,?)", ID(), in.Paper, in.Field, scope, strings.TrimSpace(in.Value))
		return err
	})
}

type Source struct {
	Digest, Filename string
	Pages            int
	Title, Journal   string
}
type Decision struct {
	Row      string   `json:"row"`
	Action   string   `json:"action"`
	Role     string   `json:"role"`
	Target   string   `json:"target"`
	Rejected []string `json:"rejected,omitempty"`
}
type Registration struct {
	Request   string     `json:"request"`
	Batch     string     `json:"batch"`
	Decisions []Decision `json:"decisions"`
}
type Receipt struct {
	Entries []string `json:"entries"`
}

func (s *Store) Prior(ctx context.Context, profile string, in Registration) (Receipt, bool, error) {
	b, _ := json.Marshal(in)
	return prior(ctx, s.DB.Reader(), profile, in.Request, paperfs.Digest(b))
}
func prior(ctx context.Context, q Query, profile, key, hash string) (Receipt, bool, error) {
	var h, b string
	var out Receipt
	err := q.QueryRowContext(ctx, "SELECT payload,receipt FROM registrations WHERE profile=? AND request=?", profile, key).Scan(&h, &b)
	if errors.Is(err, sql.ErrNoRows) {
		return out, false, nil
	}
	if err != nil {
		return out, false, err
	}
	if h != hash {
		return out, false, ErrStale
	}
	err = json.Unmarshal([]byte(b), &out)
	return out, true, err
}

// Register publishes the catalog, all relationships and the replay receipt together.
// Source bytes and paper records must already be durable in the shared store.
func (s *Store) Register(ctx context.Context, profile string, in Registration, files map[string]Source) (Receipt, error) {
	var out Receipt
	if (in.Request == "" || len(in.Request) > 128) || in.Batch == "" || len(in.Decisions) != len(files) || len(files) == 0 {
		return out, ErrStale
	}
	b, _ := json.Marshal(in)
	hash := paperfs.Digest(b)
	err := s.DB.Write(ctx, func(tx *sql.Tx) error {
		prev, ok, err := prior(ctx, tx, profile, in.Request, hash)
		if err != nil || ok {
			out = prev
			return err
		}
		parents := map[string]string{}
		seen := map[string]bool{}
		out.Entries = []string{}
		for _, d := range in.Decisions {
			f, ok := files[d.Row]
			if !ok || seen[d.Row] {
				return ErrStale
			}
			seen[d.Row] = true
			for _, id := range d.Rejected {
				var one int
				if id == d.Target || tx.QueryRowContext(ctx, "SELECT 1 FROM catalog WHERE id=?", id).Scan(&one) != nil {
					return ErrStale
				}
			}
			if in.Batch != "catalog" {
				var used bool
				if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM batch_decisions WHERE profile=? AND batch=? AND row_id=?)", profile, in.Batch, d.Row).Scan(&used); err != nil {
					return err
				}
				if used {
					return ErrStale
				}
				payload, err := json.Marshal(d)
				if err != nil {
					return err
				}
				if _, err = tx.ExecContext(ctx, "INSERT INTO batch_decisions VALUES(?,?,?,?,?)", profile, in.Batch, d.Row, f.Digest, string(payload)); err != nil {
					return err
				}
			}
			switch d.Action {
			case "exclude":
				continue
			case "register", "link":
			default:
				return ErrStale
			}
			_, err = tx.ExecContext(ctx, "INSERT INTO sources(digest,filename,pages) VALUES(?,?,?) ON CONFLICT(digest) DO NOTHING", f.Digest, f.Filename, f.Pages)
			if err != nil {
				return err
			}
			if in.Batch != "catalog" {
				if _, err = tx.ExecContext(ctx, "INSERT INTO profile_filenames VALUES(?,?,?) ON CONFLICT(profile,source) DO NOTHING", profile, f.Digest, f.Filename); err != nil {
					return err
				}
			}
			if d.Action == "register" {
				id := ID()
				_, err = tx.ExecContext(ctx, "INSERT INTO catalog(id,source) VALUES(?,?)", id, f.Digest)
				if err != nil {
					return err
				}
				for key, value := range map[string]string{"title": f.Title, "journal": f.Journal} {
					if value != "" {
						_, err = tx.ExecContext(ctx, "INSERT INTO bibliography(revision,paper,field,scope,value,origin) VALUES(?,?,?,?,?,'PDF metadata')", ID(), id, key, "", value)
						if err != nil {
							return err
						}
					}
				}
				parents[d.Row] = id
			}
		}
		edges := map[string]string{}
		for _, d := range in.Decisions {
			if d.Action == "exclude" {
				continue
			}
			target, role := d.Target, d.Role
			if d.Action == "register" {
				target, role = parents[d.Row], "main"
			} else if strings.HasPrefix(target, "row:") {
				target = parents[strings.TrimPrefix(target, "row:")]
			}
			if target == "" || (role != "main" && role != "supplement") {
				return ErrStale
			}
			edge := target + "/" + files[d.Row].Digest
			if prev, exists := edges[edge]; exists && prev != role {
				return ErrStale
			}
			edges[edge] = role
			var id string
			err = tx.QueryRowContext(ctx, `INSERT INTO library_entries(id,profile,paper,source,role) VALUES(?,?,?,?,?) ON CONFLICT(profile,paper,source) DO UPDATE SET role=excluded.role,linked=1 RETURNING id`, ID(), profile, target, files[d.Row].Digest, role).Scan(&id)
			if err != nil {
				return err
			}
			out.Entries = append(out.Entries, id)
			// The latest import that holds an entry owns it. A Catalog link
			// is not an import.
			if in.Batch != "catalog" {
				if _, err = tx.ExecContext(ctx, "INSERT OR REPLACE INTO import_batches(entry,batch) VALUES(?,?)", id, in.Batch); err != nil {
					return err
				}
			} else if _, err = tx.ExecContext(ctx, "DELETE FROM import_batches WHERE entry=?", id); err != nil {
				// A re-linked entry leaves its earlier import batch.
				return err
			}
		}
		encoded, err := json.Marshal(out)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO registrations VALUES(?,?,?,?)", profile, in.Request, hash, string(encoded))
		return err
	})
	return out, err
}
