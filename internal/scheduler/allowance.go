package scheduler

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

// WakePending rechecks unstarted calls against current policy. Claimed or
// possibly started calls never enter this path.
func (s *Scheduler) WakePending(ctx context.Context) error {
	if s.cfg.Workspace == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return nil
	}
	s.policyEpoch++
	rows, e := s.db.Reader().QueryContext(ctx, `SELECT DISTINCT p.plan_path,p.approval_path,p.plan_digest,p.approval_digest FROM pending_dispatch d JOIN jobs j ON j.call_id=d.call JOIN approved_plans p ON p.run_id=j.run_id WHERE j.state IN('hard_limit','provider_quota') ORDER BY p.rowid`)
	if e != nil {
		return e
	}
	var plans []records
	for rows.Next() {
		var r records
		if e := rows.Scan(&r.planPath, &r.approvalPath, &r.planDigest, &r.approvalDigest); e != nil {
			rows.Close()
			return e
		}
		plans = append(plans, r)
	}
	if e := errors.Join(rows.Err(), rows.Close()); e != nil {
		return e
	}
	for _, r := range plans {
		p, _, e := s.read(r)
		if e != nil {
			return e
		}
		var pending []Call
		e = s.db.Write(ctx, func(tx *sql.Tx) error {
			for _, c := range p.Calls {
				changed, e := tx.ExecContext(ctx, "UPDATE jobs SET state='queued',owner=? WHERE call_id=? AND state IN('hard_limit','provider_quota') AND NOT EXISTS(SELECT 1 FROM process_leases WHERE call_id=?)", s.session, c.ID, c.ID)
				if e != nil {
					return e
				}
				n, e := changed.RowsAffected()
				if e != nil {
					return e
				}
				if n == 1 {
					pending = append(pending, c)
				}
			}
			return nil
		})
		if e != nil {
			return e
		}
		s.pendingLimits -= len(pending)
		s.resume(p.RunID, r, pending)
	}
	return s.failure
}
func (s *Scheduler) wakeAfterRecovery(call string) error {
	var ok bool
	if err := s.db.Reader().QueryRow("SELECT EXISTS(SELECT 1 FROM quota_attempts WHERE call=? AND outcome='recovered')", call).Scan(&ok); err != nil {
		return err
	}
	if ok {
		return s.WakePending(context.Background())
	}
	return nil
}
func (s *Scheduler) park(a *attempt) error {
	return s.db.Write(context.Background(), func(tx *sql.Tx) error {
		if _, e := tx.Exec("DELETE FROM process_leases WHERE call_id=? AND pid IS NULL", a.call.ID); e != nil {
			return e
		}
		_, e := tx.Exec("UPDATE jobs SET state=? WHERE call_id=?", a.hold, a.call.ID)
		return e
	})
}

// Only a structured provider error can establish exhaustion. Candidate text,
// diagnostic prose and generic nonzero exits are never quota evidence.
func quotaExhausted(r cli.Result) bool {
	if r.ExitCode == 0 || r.SpawnErr != "" {
		return false
	}
	var msg struct {
		Type  string
		Error struct{ Code string }
	}
	return json.Unmarshal(r.Stdout, &msg) == nil && msg.Type == "error" && msg.Error.Code == "quota_exhausted"
}
func (s *Scheduler) UpdateSettings(ctx context.Context, owner string, cmd workspace.ChangeSettings) error {
	s.mu.Lock()
	err := s.cfg.Workspace.ChangeSettings(ctx, owner, cmd, time.Now())
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.WakePending(ctx)
}
