package workspace

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

const usageSchema = `
CREATE TABLE IF NOT EXISTS allowance_periods(profile TEXT NOT NULL,cli TEXT NOT NULL,day TEXT NOT NULL,cutoff INTEGER NOT NULL,PRIMARY KEY(profile,cli,day));
CREATE TABLE IF NOT EXISTS dispatch_grants(seq INTEGER PRIMARY KEY,call TEXT NOT NULL UNIQUE,profile TEXT NOT NULL,cli TEXT NOT NULL,day TEXT NOT NULL,state TEXT NOT NULL,generation TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS dispatch_period ON dispatch_grants(profile,cli,day,seq);
CREATE TABLE IF NOT EXISTS quota_holds(cli TEXT PRIMARY KEY,generation TEXT NOT NULL,trial TEXT NOT NULL DEFAULT '',owner TEXT NOT NULL DEFAULT '');
CREATE TABLE IF NOT EXISTS quota_attempts(call TEXT PRIMARY KEY,generation TEXT NOT NULL,profile TEXT NOT NULL,outcome TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS pending_dispatch(call TEXT PRIMARY KEY,profile TEXT NOT NULL,cli TEXT NOT NULL,reason TEXT NOT NULL);
`

type Usage struct {
	CLI       string   `json:"cli"`
	Counted   int      `json:"counted"`
	Possible  int      `json:"possible"`
	DayStarts int      `json:"dayStarts"`
	Warning   bool     `json:"warning"`
	Hold      string   `json:"hold"`
	Pending   []string `json:"pending"`
}
type ChangeSettings struct {
	Base     *Settings         `json:"base,omitempty"`
	Settings Settings          `json:"settings"`
	Apply    map[string]string `json:"apply"`
	CopyFrom string            `json:"copyFrom"`
}

var ErrSettings = errors.New("choose valid limits and an application mode for each decreased hard limit")

func validCLI(cli string) bool { return cli == "claude" || cli == "codex" || cli == "agy" }
func readSettings(ctx context.Context, q Query, owner string) (Settings, error) {
	var b []byte
	var v Settings
	if e := q.QueryRowContext(ctx, "SELECT settings FROM user_profiles WHERE id=?", owner).Scan(&b); e != nil {
		return v, e
	}
	err := json.Unmarshal(b, &v)
	return v, err
}
func (s *Store) ChangeSettings(ctx context.Context, owner string, change ChangeSettings, now time.Time) error {
	return s.DB.Write(ctx, func(tx *sql.Tx) error {
		old, e := readSettings(ctx, tx, owner)
		if e != nil {
			return e
		}
		if change.Base != nil {
			a, e := json.Marshal(old)
			if e != nil {
				return e
			}
			b, e := json.Marshal(change.Base)
			if e != nil {
				return e
			}
			if string(a) != string(b) {
				return ErrStale
			}
		}
		next := change.Settings
		if change.CopyFrom != "" {
			next, e = readSettings(ctx, tx, change.CopyFrom)
			if e != nil {
				return e
			}
		}
		for cli, lim := range next.Limits {
			if !validCLI(cli) || (lim.Mode != "hard" && lim.Mode != "warning") || lim.Value < 1 {
				return ErrSettings
			}
			prev := old.Limits[cli]
			if lim.Mode == "hard" && (prev.Mode != "hard" || prev.Value > lim.Value) {
				switch change.Apply[cli] {
				case "retroactive", "reset":
				default:
					return ErrSettings
				}
				cutoff := 0
				if change.Apply[cli] == "reset" {
					if e := tx.QueryRowContext(ctx, "SELECT coalesce(max(seq),0) FROM dispatch_grants").Scan(&cutoff); e != nil {
						return e
					}
				}
				if _, e := tx.ExecContext(ctx, "INSERT INTO allowance_periods VALUES(?,?,?,?) ON CONFLICT(profile,cli,day) DO UPDATE SET cutoff=excluded.cutoff", owner, cli, now.Format(time.DateOnly), cutoff); e != nil {
					return e
				}
			}
		}
		b, e := json.Marshal(next)
		if e != nil {
			return e
		}
		_, e = tx.ExecContext(ctx, "UPDATE user_profiles SET settings=? WHERE id=?", string(b), owner)
		return e
	})
}
func usageAt(ctx context.Context, q Query, owner, cli, day string) (Usage, error) {
	u := Usage{CLI: cli, Pending: []string{}}
	e := q.QueryRowContext(ctx, `SELECT count(*) FILTER(WHERE state='started' AND seq>cutoff),count(*) FILTER(WHERE state='possible' AND seq>cutoff),count(*) FILTER(WHERE state='started') FROM dispatch_grants CROSS JOIN(SELECT coalesce((SELECT cutoff FROM allowance_periods WHERE profile=? AND cli=? AND day=?),0) cutoff) WHERE profile=? AND cli=? AND day=?`, owner, cli, day, owner, cli, day).Scan(&u.Counted, &u.Possible, &u.DayStarts)
	return u, e
}
func (s *Store) Usage(ctx context.Context, owner string, now time.Time) ([]Usage, error) {
	settings, e := s.Settings(ctx, owner)
	if e != nil {
		return nil, e
	}
	var out []Usage
	for _, cli := range []string{"codex", "claude", "agy"} {
		u, e := usageAt(ctx, s.DB.Reader(), owner, cli, now.Format(time.DateOnly))
		if e != nil {
			return nil, e
		}
		lim := settings.Limits[cli]
		u.Warning = lim.Mode == "warning" && u.Counted+u.Possible >= lim.Value
		e = s.DB.Reader().QueryRowContext(ctx, "SELECT generation FROM quota_holds WHERE cli=?", cli).Scan(&u.Hold)
		if e != nil && !errors.Is(e, sql.ErrNoRows) {
			return nil, e
		}
		rows, e := s.DB.Reader().QueryContext(ctx, "SELECT call FROM pending_dispatch WHERE profile=? AND cli=? ORDER BY rowid", owner, cli)
		if e != nil {
			return nil, e
		}
		for rows.Next() {
			var id string
			if e := rows.Scan(&id); e != nil {
				rows.Close()
				return nil, e
			}
			u.Pending = append(u.Pending, id)
		}
		if e := errors.Join(rows.Err(), rows.Close()); e != nil {
			return nil, e
		}
		out = append(out, u)
	}
	return out, nil
}

// Grant leaves a possible start durable until spawn succeeds or proves failure.
func (s *Store) Grant(ctx context.Context, owner, cli, call string, now time.Time) (reason string, err error) {
	err = s.DB.Write(ctx, func(tx *sql.Tx) error {
		day := now.Format(time.DateOnly)
		cfg, e := readSettings(ctx, tx, owner)
		if e != nil {
			return e
		}
		u, e := usageAt(ctx, tx, owner, cli, day)
		if e != nil {
			return e
		}
		var generation, trial, trialOwner string
		e = tx.QueryRowContext(ctx, "SELECT generation,trial,owner FROM quota_holds WHERE cli=?", cli).Scan(&generation, &trial, &trialOwner)
		if e != nil && !errors.Is(e, sql.ErrNoRows) {
			return e
		}
		lim := cfg.Limits[cli]
		if lim.Mode == "hard" && u.Counted+u.Possible >= lim.Value {
			reason = "hard_limit"
		} else if generation != "" && (trial != call || trialOwner != owner) {
			reason = "provider_quota"
		}
		if reason != "" {
			_, e = tx.ExecContext(ctx, "INSERT INTO pending_dispatch VALUES(?,?,?,?) ON CONFLICT(call) DO UPDATE SET reason=excluded.reason", call, owner, cli, reason)
			return e
		}
		if generation != "" {
			if _, e = tx.ExecContext(ctx, "INSERT INTO quota_attempts VALUES(?,?,?,'possible')", call, generation, owner); e != nil {
				return e
			}
		}
		if _, e = tx.ExecContext(ctx, "DELETE FROM pending_dispatch WHERE call=?", call); e != nil {
			return e
		}
		_, e = tx.ExecContext(ctx, "INSERT INTO dispatch_grants(call,profile,cli,day,state,generation) VALUES(?,?,?,?,'possible',?)", call, owner, cli, day, generation)
		return e
	})
	return
}
func (s *Store) AuthorizeTrial(ctx context.Context, owner, cli, generation, call string) error {
	return s.DB.Write(ctx, func(tx *sql.Tx) error {
		r, e := tx.ExecContext(ctx, `UPDATE quota_holds SET trial=?,owner=? WHERE cli=? AND generation=? AND trial='' AND EXISTS(SELECT 1 FROM pending_dispatch WHERE call=? AND profile=? AND cli=?)`, call, owner, cli, generation, call, owner, cli)
		if e != nil {
			return e
		}
		n, e := r.RowsAffected()
		if e == nil && n != 1 {
			return ErrStale
		}
		return e
	})
}

// RecordQuota runs in the outcome transaction. An unrelated older success cannot release a hold.
func RecordQuota(tx *sql.Tx, cli, call string, exhausted, usable bool) error {
	if _, e := tx.Exec("DELETE FROM pending_dispatch WHERE call=?", call); e != nil {
		return e
	}
	var gen string
	e := tx.QueryRow("SELECT generation FROM dispatch_grants WHERE call=?", call).Scan(&gen)
	if errors.Is(e, sql.ErrNoRows) {
		_, e = tx.Exec("UPDATE quota_holds SET generation=?,trial='',owner='' WHERE cli=? AND trial=?", ID(), cli, call)
		return e
	}
	if e != nil {
		return e
	}
	if gen != "" {
		outcome := "inconclusive"
		if exhausted {
			outcome = "exhausted"
		} else if usable {
			outcome = "recovered"
		}
		if _, e = tx.Exec("UPDATE quota_attempts SET outcome=? WHERE call=?", outcome, call); e != nil {
			return e
		}
		if usable && !exhausted {
			_, e = tx.Exec("DELETE FROM quota_holds WHERE cli=? AND generation=? AND trial=?", cli, gen, call)
			return e
		}
		_, e = tx.Exec("UPDATE quota_holds SET generation=?,trial='',owner='' WHERE cli=? AND generation=? AND trial=?", ID(), cli, gen, call)
		return e
	}
	if exhausted {
		_, e = tx.Exec("INSERT INTO quota_holds(cli,generation) VALUES(?,?) ON CONFLICT(cli) DO UPDATE SET generation=excluded.generation,trial='',owner=''", cli, ID())
	}
	return e
}
