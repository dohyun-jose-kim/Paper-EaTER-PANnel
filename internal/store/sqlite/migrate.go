package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
)

// Migration is one forward-only schema step. Applied migrations are recorded
// with a SHA-256 of their SQL; a changed body for an applied version fails.
type Migration struct {
	Version int
	Name    string
	SQL     string
}

// ErrMigrationDrift reports that an applied migration's SQL changed.
var ErrMigrationDrift = errors.New("sqlite: applied migration checksum differs")

// Migrations is the application schema in version order.
var Migrations = []Migration{
	{1, "equivalence_judgments", schemaV1},
}

// schemaV1 is the H-01 judgment log (derived index; the paper review event
// in review/events.jsonl is authoritative). Column set is LLM-Proposed.
const schemaV1 = `
CREATE TABLE equivalence_judgments (
  judgment_id        TEXT PRIMARY KEY,
  judged_at          TEXT NOT NULL,
  paper_id           TEXT NOT NULL,
  run_id             TEXT NOT NULL,
  item_id            TEXT NOT NULL,
  element_type       TEXT NOT NULL,
  candidate_a        TEXT NOT NULL,
  candidate_b        TEXT NOT NULL,
  metric             TEXT NOT NULL,
  similarity         REAL NOT NULL CHECK (similarity >= 0 AND similarity < 1),
  edit_distance      INTEGER NOT NULL CHECK (edit_distance > 0),
  len_a              INTEGER NOT NULL CHECK (len_a >= 0),
  len_b              INTEGER NOT NULL CHECK (len_b >= 0),
  diff_classes       TEXT NOT NULL,
  threshold_at_time  REAL NOT NULL CHECK (threshold_at_time > 0 AND threshold_at_time < 1),
  human_decision     TEXT NOT NULL CHECK (human_decision IN ('same','different','unsure')),
  source_event_id    TEXT NOT NULL UNIQUE,
  CHECK (candidate_a < candidate_b)
) STRICT;
CREATE INDEX equivalence_judgments_similarity ON equivalence_judgments(metric, similarity);
`

func checksum(sqlText string) string {
	s := sha256.Sum256([]byte(sqlText))
	return hex.EncodeToString(s[:])
}

// Migrate applies pending migrations in one transaction each and verifies the
// checksums of applied ones. It returns the resulting schema version.
func (db *DB) Migrate(ctx context.Context, ms []Migration) (int, error) {
	err := db.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY, name TEXT NOT NULL, checksum TEXT NOT NULL, applied_at TEXT NOT NULL) STRICT`)
		return err
	})
	if err != nil {
		return 0, err
	}
	applied := map[int]string{}
	rows, err := db.read.QueryContext(ctx, "SELECT version, checksum FROM schema_migrations")
	if err != nil {
		return 0, err
	}
	for rows.Next() {
		var v int
		var c string
		if err := rows.Scan(&v, &c); err != nil {
			rows.Close()
			return 0, err
		}
		applied[v] = c
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return 0, err
	}
	version := 0
	for i, m := range ms {
		if m.Version != i+1 {
			return version, fmt.Errorf("sqlite: migration %d out of order", m.Version)
		}
		sum := checksum(m.SQL)
		if c, ok := applied[m.Version]; ok {
			if c != sum {
				return version, fmt.Errorf("%w: version %d", ErrMigrationDrift, m.Version)
			}
			version = m.Version
			continue
		}
		err := db.Write(ctx, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, m.SQL); err != nil {
				return fmt.Errorf("migration %d %s: %w", m.Version, m.Name, err)
			}
			_, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations VALUES (?,?,?,?)",
				m.Version, m.Name, sum, now().Format("2006-01-02T15:04:05.000Z"))
			return err
		})
		if err != nil {
			return version, err
		}
		version = m.Version
	}
	return version, nil
}
