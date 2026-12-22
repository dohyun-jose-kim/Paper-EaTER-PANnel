package workspace

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// promptsSchema stores named prompts. Mode and text are immutable: no function
// updates them. The unique index adds the case-insensitive rule.
const promptsSchema = `
CREATE TABLE IF NOT EXISTS named_prompts(id TEXT PRIMARY KEY,profile TEXT NOT NULL REFERENCES user_profiles(id),name TEXT NOT NULL,mode TEXT NOT NULL,text TEXT NOT NULL,base_version TEXT NOT NULL,digest TEXT NOT NULL,hidden INTEGER NOT NULL DEFAULT 0,created TEXT NOT NULL,UNIQUE(profile,name));
CREATE UNIQUE INDEX IF NOT EXISTS named_prompts_name ON named_prompts(profile,lower(name));
`

const promptColumns = "id,name,mode,text,base_version,digest,hidden,created"

// promptTime has fixed width, so text order is time order.
const promptTime = "2006-01-02T15:04:05.000000000Z"

// maxPromptBytes matches protocol.MaxCustomBytes. LLM-Proposed: 64 KiB.
const maxPromptBytes = 64 << 10

var (
	// ErrPromptName means that the name is empty or too long.
	ErrPromptName = errors.New("enter a prompt name of 1 to 80 characters")
	// ErrPromptExists means that the profile already has a prompt of this name.
	ErrPromptExists = errors.New("a prompt with this name exists")
	// ErrNoPrompt means that the profile has no such prompt.
	ErrNoPrompt = errors.New("unknown prompt")
)

// NamedPrompt is a saved custom prompt of one profile.
type NamedPrompt struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Mode        string    `json:"mode"`
	Text        string    `json:"text"`
	BaseVersion string    `json:"baseVersion"`
	Digest      string    `json:"digest"`
	Hidden      bool      `json:"hidden"`
	Created     time.Time `json:"created"`
}

// cleanPromptName trims the name. LLM-Proposed: 1 to 80 characters.
func cleanPromptName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if n := utf8.RuneCountInString(name); n < 1 || n > 80 {
		return "", ErrPromptName
	}
	return name, nil
}

func scanPrompt(row interface{ Scan(...any) error }) (NamedPrompt, error) {
	var p NamedPrompt
	var hidden int
	var created string
	if err := row.Scan(&p.ID, &p.Name, &p.Mode, &p.Text, &p.BaseVersion, &p.Digest, &hidden, &created); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return p, ErrNoPrompt
		}
		return p, err
	}
	p.Hidden = hidden != 0
	p.Created, _ = time.Parse(time.RFC3339Nano, created)
	return p, nil
}

// SavePrompt stores a new named prompt of the profile.
func (s *Store) SavePrompt(ctx context.Context, profile, name, mode, text, baseVersion string) (NamedPrompt, error) {
	name, err := cleanPromptName(name)
	if err != nil {
		return NamedPrompt{}, err
	}
	if (mode != "add" && mode != "replace") || strings.TrimSpace(text) == "" || len(text) > maxPromptBytes {
		return NamedPrompt{}, errors.New("invalid prompt")
	}
	sum := sha256.Sum256([]byte(text))
	p := NamedPrompt{ID: ID(), Name: name, Mode: mode, Text: text, BaseVersion: baseVersion, Digest: hex.EncodeToString(sum[:]), Created: time.Now().UTC()}
	err = s.DB.Write(ctx, func(tx *sql.Tx) error {
		if e := nameTaken(ctx, tx, profile, name, ""); e != nil {
			return e
		}
		_, e := tx.ExecContext(ctx, "INSERT INTO named_prompts("+promptColumns+",profile) VALUES(?,?,?,?,?,?,0,?,?)",
			p.ID, p.Name, p.Mode, p.Text, p.BaseVersion, p.Digest, p.Created.Format(promptTime), profile)
		return e
	})
	return p, err
}

// Prompts lists the named prompts of the profile, oldest first.
func (s *Store) Prompts(ctx context.Context, profile string, includeHidden bool) ([]NamedPrompt, error) {
	q := "SELECT " + promptColumns + " FROM named_prompts WHERE profile=?"
	if !includeHidden {
		q += " AND hidden=0"
	}
	rows, err := s.DB.Reader().QueryContext(ctx, q+" ORDER BY created,id", profile)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []NamedPrompt{}
	for rows.Next() {
		p, err := scanPrompt(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// Prompt returns one prompt of the profile, hidden or not.
func (s *Store) Prompt(ctx context.Context, profile, id string) (NamedPrompt, error) {
	return scanPrompt(s.DB.Reader().QueryRowContext(ctx, "SELECT "+promptColumns+" FROM named_prompts WHERE profile=? AND id=?", profile, id))
}

// RenamePrompt changes the name only.
func (s *Store) RenamePrompt(ctx context.Context, profile, id, newName string) (NamedPrompt, error) {
	newName, err := cleanPromptName(newName)
	if err != nil {
		return NamedPrompt{}, err
	}
	err = s.DB.Write(ctx, func(tx *sql.Tx) error {
		var one int
		if e := tx.QueryRowContext(ctx, "SELECT 1 FROM named_prompts WHERE profile=? AND id=?", profile, id).Scan(&one); e != nil {
			if errors.Is(e, sql.ErrNoRows) {
				return ErrNoPrompt
			}
			return e
		}
		if e := nameTaken(ctx, tx, profile, newName, id); e != nil {
			return e
		}
		_, e := tx.ExecContext(ctx, "UPDATE named_prompts SET name=? WHERE profile=? AND id=?", newName, profile, id)
		return e
	})
	if err != nil {
		return NamedPrompt{}, err
	}
	return s.promptFresh(ctx, profile, id)
}

// HidePrompt hides or shows a prompt. A hidden prompt keeps its name.
func (s *Store) HidePrompt(ctx context.Context, profile, id string, hidden bool) (NamedPrompt, error) {
	v := 0
	if hidden {
		v = 1
	}
	err := s.DB.Write(ctx, func(tx *sql.Tx) error {
		r, e := tx.ExecContext(ctx, "UPDATE named_prompts SET hidden=? WHERE profile=? AND id=?", v, profile, id)
		if e != nil {
			return e
		}
		if n, _ := r.RowsAffected(); n == 0 {
			return ErrNoPrompt
		}
		return nil
	})
	if err != nil {
		return NamedPrompt{}, err
	}
	return s.promptFresh(ctx, profile, id)
}

// promptFresh reads after a write; the writer connection is the safest source.
func (s *Store) promptFresh(ctx context.Context, profile, id string) (NamedPrompt, error) {
	var p NamedPrompt
	err := s.DB.Write(ctx, func(tx *sql.Tx) error {
		var e error
		p, e = scanPrompt(tx.QueryRowContext(ctx, "SELECT "+promptColumns+" FROM named_prompts WHERE profile=? AND id=?", profile, id))
		return e
	})
	return p, err
}

// nameTaken compares names with Unicode case folding; SQLite lower() folds
// ASCII only. except is the ID of the prompt being renamed.
func nameTaken(ctx context.Context, tx *sql.Tx, profile, name, except string) error {
	rows, err := tx.QueryContext(ctx, "SELECT id,name FROM named_prompts WHERE profile=?", profile)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, other string
		if err := rows.Scan(&id, &other); err != nil {
			return err
		}
		if id != except && strings.EqualFold(other, name) {
			return ErrPromptExists
		}
	}
	return rows.Err()
}
