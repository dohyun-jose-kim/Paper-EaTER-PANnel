// Package workspace owns shared paper references and profile-specific library records.
package workspace

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
)

type Store struct {
	DB   *sqlite.DB
	Root string
}

type Profile struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Limit struct {
	Mode  string `json:"mode"`
	Value int    `json:"value"`
}
type Settings struct {
	Presets map[string]json.RawMessage `json:"presets"`
	Limits  map[string]Limit           `json:"limits"`
}

func Defaults() Settings { return Settings{map[string]json.RawMessage{}, map[string]Limit{}} }

func ID() string {
	var b [32]byte
	rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func Open(ctx context.Context, db *sqlite.DB, root string) (*Store, error) {
	s := &Store{db, root}
	err := db.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `
CREATE TABLE IF NOT EXISTS user_profiles(id TEXT PRIMARY KEY,name TEXT NOT NULL UNIQUE,settings TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS sources(digest TEXT PRIMARY KEY,filename TEXT NOT NULL,pages INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS catalog(id TEXT PRIMARY KEY,source TEXT NOT NULL REFERENCES sources(digest));
CREATE TABLE IF NOT EXISTS library_entries(id TEXT PRIMARY KEY,profile TEXT NOT NULL REFERENCES user_profiles(id),paper TEXT NOT NULL REFERENCES catalog(id),source TEXT NOT NULL REFERENCES sources(digest),role TEXT NOT NULL,linked INTEGER NOT NULL DEFAULT 1,legacy INTEGER NOT NULL DEFAULT 0,UNIQUE(profile,paper,source));
CREATE INDEX IF NOT EXISTS library_owner ON library_entries(profile,linked);
CREATE TABLE IF NOT EXISTS bibliography(seq INTEGER PRIMARY KEY,revision TEXT NOT NULL UNIQUE,paper TEXT NOT NULL REFERENCES catalog(id),field TEXT NOT NULL,scope TEXT NOT NULL,value TEXT NOT NULL,origin TEXT NOT NULL DEFAULT 'User correction');
CREATE INDEX IF NOT EXISTS bibliography_field ON bibliography(paper,field,seq);
CREATE TABLE IF NOT EXISTS source_dois(source TEXT PRIMARY KEY REFERENCES sources(digest),doi TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS source_dois_doi ON source_dois(doi);
CREATE TABLE IF NOT EXISTS profile_filenames(profile TEXT NOT NULL,source TEXT NOT NULL,name TEXT NOT NULL,PRIMARY KEY(profile,source));
CREATE TABLE IF NOT EXISTS batch_decisions(profile TEXT NOT NULL,batch TEXT NOT NULL,row_id TEXT NOT NULL,source TEXT NOT NULL,decision TEXT NOT NULL,PRIMARY KEY(profile,batch,row_id));
CREATE TABLE IF NOT EXISTS import_batches(entry TEXT PRIMARY KEY,batch TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS registrations(profile TEXT NOT NULL,request TEXT NOT NULL,payload TEXT NOT NULL,receipt TEXT NOT NULL,PRIMARY KEY(profile,request));
`+usageSchema+namesSchema+promptsSchema)
		return err
	})
	return s, err
}

// Profiles lists the profiles in creation order, oldest first. Profiles are
// never deleted, so the rowid order is the creation order.
func (s *Store) Profiles(ctx context.Context) ([]Profile, error) {
	rows, err := s.DB.Reader().QueryContext(ctx, "SELECT id,name FROM user_profiles ORDER BY rowid")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Profile{}
	for rows.Next() {
		var p Profile
		if err := rows.Scan(&p.ID, &p.Name); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// Create stores a profile with Global defaults, or with another profile's
// settings as they are now. Only non-interactive callers use it.
func (s *Store) Create(ctx context.Context, name, from string) (Profile, error) {
	cfg := Defaults()
	if from != "" {
		var err error
		if cfg, err = s.Settings(ctx, from); err != nil {
			return Profile{}, err
		}
	}
	return s.CreateWithSettings(ctx, name, cfg)
}

// CreateWithSettings stores exactly the given settings. Interactive creation
// sends the setup the user saw, so a later change to the copy source cannot
// reach the new profile unseen (Freeze, AC-01-2b).
func (s *Store) CreateWithSettings(ctx context.Context, name string, cfg Settings) (Profile, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 200 {
		return Profile{}, errors.New("enter a profile name of 1 to 200 bytes")
	}
	if cfg.Presets == nil {
		cfg.Presets = map[string]json.RawMessage{}
	}
	if cfg.Limits == nil {
		cfg.Limits = map[string]Limit{}
	}
	for k, v := range cfg.Limits {
		if !validCLI(k) || v.Value < 1 || (v.Mode != "hard" && v.Mode != "warning") {
			return Profile{}, ErrSettings
		}
	}
	b, err := json.Marshal(cfg)
	if err != nil {
		return Profile{}, err
	}
	p := Profile{ID(), name}
	err = s.DB.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO user_profiles VALUES (?,?,?)", p.ID, p.Name, string(b))
		return err
	})
	return p, err
}
func (s *Store) Settings(ctx context.Context, id string) (Settings, error) {
	var b string
	v := Defaults()
	if err := s.DB.Reader().QueryRowContext(ctx, "SELECT settings FROM user_profiles WHERE id=?", id).Scan(&b); err != nil {
		return v, err
	}
	err := json.Unmarshal([]byte(b), &v)
	return v, err
}

type Entry struct {
	ID      string `json:"id"`
	Profile string `json:"profile"`
	Paper   string `json:"paper"`
	Source  string `json:"source"`
	Role    string `json:"role"`
	Linked  bool   `json:"linked"`
	Legacy  bool   `json:"-"`
}

func (e Entry) Directory() string {
	if e.Legacy {
		return e.ID
	}
	return filepath.Join("profiles", e.Profile, "papers", e.ID)
}
func (s *Store) Entry(ctx context.Context, id string) (Entry, error) {
	var e Entry
	err := s.DB.Reader().QueryRowContext(ctx, "SELECT id,profile,paper,source,role,linked,legacy FROM library_entries WHERE id=?", id).Scan(&e.ID, &e.Profile, &e.Paper, &e.Source, &e.Role, &e.Linked, &e.Legacy)
	if err == nil && (!validKey(e.ID) || !validKey(e.Profile) || !validKey(e.Source)) {
		return Entry{}, errors.New("invalid workspace identifier")
	}
	return e, err
}

func validKey(v string) bool {
	if len(v) != 64 {
		return false
	}
	_, err := hex.DecodeString(v)
	return err == nil && v == strings.ToLower(v)
}
func (s *Store) Entries(ctx context.Context, profile string, includeUnlinked bool) ([]Entry, error) {
	rows, err := s.DB.Reader().QueryContext(ctx, "SELECT id,profile,paper,source,role,linked,legacy FROM library_entries WHERE (profile=? OR ?='') AND (linked=1 OR ?) ORDER BY rowid", profile, profile, includeUnlinked)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Entry{}
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.ID, &e.Profile, &e.Paper, &e.Source, &e.Role, &e.Linked, &e.Legacy); err != nil {
			return nil, err
		}
		if !validKey(e.ID) || !validKey(e.Profile) || !validKey(e.Source) {
			return nil, errors.New("invalid workspace identifier")
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) Unlink(ctx context.Context, profile, id string) error {
	return s.DB.Write(ctx, func(tx *sql.Tx) error {
		r, err := tx.ExecContext(ctx, "UPDATE library_entries SET linked=0 WHERE profile=? AND id=?", profile, id)
		if err != nil {
			return err
		}
		n, err := r.RowsAffected()
		if err == nil && n != 1 {
			return fmt.Errorf("unknown library entry")
		}
		return err
	})
}
