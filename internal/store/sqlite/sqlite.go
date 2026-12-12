// Package sqlite opens the application's operational SQLite database with the
// LLM-Confirmed connection settings (P-05): rollback journal (DELETE),
// synchronous=EXTRA, foreign keys on, and a busy timeout. Writes go through
// one serialized connection. Reads use a separate query-only pool.
//
// SQLite owns operational state and derived indexes only. Paper files own
// domain history. EV-03 evidence for this package is recorded in
// docs/evidence/ev-03.md.
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"time"

	_ "modernc.org/sqlite" // registers the "sqlite" driver (pure Go, no cgo)
)

// Settings are the connection settings read back from SQLite.
type Settings struct {
	JournalMode   string
	Synchronous   int // 0 OFF, 1 NORMAL, 2 FULL, 3 EXTRA
	ForeignKeys   bool
	BusyTimeoutMS int
	QueryOnly     bool
}

// Wanted is the selected write-connection profile.
var Wanted = Settings{JournalMode: "delete", Synchronous: 3, ForeignKeys: true, BusyTimeoutMS: 5000}

// DB is an open operational database.
type DB struct {
	path  string
	write *sql.DB // exactly one connection
	read  *sql.DB // query-only connections
	mu    sync.Mutex
}

func dsn(path string, queryOnly bool) string {
	q := url.Values{}
	q.Add("_pragma", "journal_mode(DELETE)")
	q.Add("_pragma", "synchronous(EXTRA)")
	q.Add("_pragma", "foreign_keys(1)")
	q.Add("_pragma", fmt.Sprintf("busy_timeout(%d)", Wanted.BusyTimeoutMS))
	if queryOnly {
		q.Add("_pragma", "query_only(1)")
	}
	return "file:" + path + "?" + q.Encode()
}

// Open opens or creates the database at path and checks the effective
// settings. It fails closed when SQLite does not apply the profile.
func Open(ctx context.Context, path string) (*DB, error) {
	w, err := sql.Open("sqlite", dsn(path, false))
	if err != nil {
		return nil, err
	}
	w.SetMaxOpenConns(1)
	w.SetMaxIdleConns(1)
	w.SetConnMaxLifetime(0)
	r, err := sql.Open("sqlite", dsn(path, true))
	if err != nil {
		w.Close()
		return nil, err
	}
	r.SetMaxOpenConns(4)
	db := &DB{path: path, write: w, read: r}
	ws, err := readSettings(ctx, w)
	if err == nil {
		err = checkSettings(ws, false)
	}
	if err == nil {
		var rs Settings
		rs, err = readSettings(ctx, r)
		if err == nil {
			err = checkSettings(rs, true)
		}
	}
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// Close closes both pools.
func (db *DB) Close() error {
	return errors.Join(db.write.Close(), db.read.Close())
}

// Path returns the database file path.
func (db *DB) Path() string { return db.path }

// Reader returns the query-only pool.
func (db *DB) Reader() *sql.DB { return db.read }

// WriteSettings reads the effective settings of the write connection.
func (db *DB) WriteSettings(ctx context.Context) (Settings, error) {
	return readSettings(ctx, db.write)
}

// ReadSettings reads the effective settings of a read connection.
func (db *DB) ReadSettings(ctx context.Context) (Settings, error) { return readSettings(ctx, db.read) }

func readSettings(ctx context.Context, q *sql.DB) (Settings, error) {
	conn, err := q.Conn(ctx)
	if err != nil {
		return Settings{}, err
	}
	defer conn.Close()
	var s Settings
	var fk, qo int
	for _, p := range []struct {
		pragma string
		dst    any
	}{
		{"journal_mode", &s.JournalMode},
		{"synchronous", &s.Synchronous},
		{"foreign_keys", &fk},
		{"busy_timeout", &s.BusyTimeoutMS},
		{"query_only", &qo},
	} {
		if err := conn.QueryRowContext(ctx, "PRAGMA "+p.pragma).Scan(p.dst); err != nil {
			return Settings{}, fmt.Errorf("read PRAGMA %s: %w", p.pragma, err)
		}
	}
	s.ForeignKeys, s.QueryOnly = fk == 1, qo == 1
	return s, nil
}

func checkSettings(s Settings, queryOnly bool) error {
	want := Wanted
	want.QueryOnly = queryOnly
	if s != want {
		return fmt.Errorf("sqlite: effective settings %+v differ from profile %+v", s, want)
	}
	return nil
}

// Write runs fn in one transaction on the single write connection. Calls are
// serialized; the transaction commits only if fn returns nil.
func (db *DB) Write(ctx context.Context, fn func(*sql.Tx) error) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	tx, err := db.write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	return tx.Commit()
}

// IntegrityCheck runs PRAGMA integrity_check and returns its first row.
func (db *DB) IntegrityCheck(ctx context.Context) (string, error) {
	var res string
	err := db.read.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&res)
	return res, err
}

// BackupTo writes a consistent copy to dest with VACUUM INTO and verifies it
// by opening the copy and running an integrity check. dest must not exist.
func (db *DB) BackupTo(ctx context.Context, dest string) error {
	db.mu.Lock()
	_, err := db.write.ExecContext(ctx, "VACUUM INTO ?", dest)
	db.mu.Unlock()
	if err != nil {
		return fmt.Errorf("backup: %w", err)
	}
	cp, err := Open(ctx, dest)
	if err != nil {
		return fmt.Errorf("backup verify open: %w", err)
	}
	defer cp.Close()
	res, err := cp.IntegrityCheck(ctx)
	if err != nil {
		return fmt.Errorf("backup verify: %w", err)
	}
	if res != "ok" {
		return fmt.Errorf("backup integrity_check: %s", res)
	}
	return nil
}

// now is replaceable in tests.
var now = func() time.Time { return time.Now().UTC() }
