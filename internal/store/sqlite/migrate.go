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
	{2, "call_timings", schemaV2},
	{3, "scheduler", schemaV3},
	{4, "change_pauses", schemaV4},
	{5, "workspace_sessions", "ALTER TABLE app_sessions ADD COLUMN generation INTEGER NOT NULL DEFAULT 0"},
	{6, "library_indexes", "CREATE INDEX approved_plans_path ON approved_plans(plan_path); CREATE INDEX jobs_run ON jobs(run_id);"},
}

// schemaV4 records CLI changes detected at claim time and the user's
// decision (Confirmed 2026-12-13, decision A: pause and ask). A continued
// row's observed snapshot and executable digest are the run's accepted
// baseline for that CLI from then on.
const schemaV4 = `
CREATE TABLE change_pauses (
  id INTEGER PRIMARY KEY, run_id TEXT NOT NULL REFERENCES approved_plans,
  cli TEXT NOT NULL CHECK (cli IN ('claude','codex','agy')),
  detected_at TEXT NOT NULL, reasons TEXT NOT NULL, observed TEXT NOT NULL,
  executable_sha256 TEXT NOT NULL, calls INTEGER NOT NULL DEFAULT 0,
  state TEXT NOT NULL CHECK (state IN ('open','continued','cancelled')), decided_at TEXT
) STRICT;
CREATE UNIQUE INDEX change_pauses_open ON change_pauses(run_id, cli) WHERE state = 'open';
`

const schemaV3 = `
CREATE TABLE app_sessions (
  id TEXT PRIMARY KEY, state TEXT NOT NULL, started_at TEXT NOT NULL
) STRICT;
CREATE TABLE approved_plans (
  run_id TEXT PRIMARY KEY, plan_path TEXT NOT NULL, plan_digest TEXT NOT NULL,
  approval_path TEXT NOT NULL, approval_digest TEXT NOT NULL
) STRICT;
CREATE TABLE jobs (
  call_id TEXT PRIMARY KEY, run_id TEXT NOT NULL REFERENCES approved_plans,
  owner TEXT NOT NULL REFERENCES app_sessions, state TEXT NOT NULL,
  observation TEXT NOT NULL DEFAULT '', stop_intent TEXT, review_waiting INTEGER NOT NULL DEFAULT 0
) STRICT;
CREATE TABLE process_leases (
  call_id TEXT PRIMARY KEY REFERENCES jobs, session_id TEXT NOT NULL REFERENCES app_sessions,
  claimed_at TEXT NOT NULL, pid INTEGER, spawned_at TEXT, state TEXT NOT NULL
) STRICT;
`

// schemaV2 is the call-timing/v1 wall-time index (derived; the per-call run
// record is authoritative). Column set is LLM-Proposed.
const schemaV2 = `
CREATE TABLE call_timings (
  call_id              TEXT PRIMARY KEY,
  schema               TEXT NOT NULL CHECK (schema = 'call-timing/v1'),
  run_id               TEXT NOT NULL,
  cli                  TEXT NOT NULL CHECK (cli IN ('claude','codex','agy')),
  cli_version          TEXT NOT NULL,
  model                TEXT NOT NULL,
  effort               TEXT,
  task_kind            TEXT NOT NULL,
  task_ref             TEXT NOT NULL,
  prompt_chars         INTEGER NOT NULL,
  image_count          INTEGER NOT NULL,
  input_bytes          INTEGER,
  claimed_at           TEXT,
  spawned_at           TEXT NOT NULL,
  exited_at            TEXT NOT NULL,
  wall_ms              INTEGER NOT NULL CHECK (wall_ms >= 0),
  outcome              TEXT NOT NULL CHECK (outcome IN ('usable','invalid','absent','cancelled','spawn_failed')),
  exit_code            INTEGER NOT NULL,
  signal               TEXT,
  peak_rss_kb          INTEGER NOT NULL,
  max_procs            INTEGER NOT NULL,
  concurrency_at_spawn INTEGER NOT NULL,
  usage_source         TEXT NOT NULL CHECK (usage_source IN ('reported','none')),
  usage_raw            TEXT,
  host_os              TEXT NOT NULL,
  host_arch            TEXT NOT NULL,
  host_cpu             TEXT NOT NULL,
  power_source         TEXT
) STRICT;
CREATE INDEX call_timings_group ON call_timings(cli, model, task_kind, outcome);
`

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
		if v > len(ms) {
			rows.Close()
			return 0, fmt.Errorf("%w: database schema %d exceeds supported version %d", ErrMigrationDrift, v, len(ms))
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
