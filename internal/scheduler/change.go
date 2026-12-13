package scheduler

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
)

// A CLI change detected at claim time pauses the calls of that run and CLI
// until the user decides (Confirmed 2026-12-13, decision A). Continue
// re-approves the CLI state the user saw as the run's new baseline for that
// CLI; Cancel records the paused calls as cancelled, which counts as a
// missing output. The app never runs a CLI state the user did not see.

// ChangeError reports a pausable CLI change found by the gate.
type ChangeError struct {
	Reasons  []string
	Observed cli.Snapshot
	SHA256   string
}

func (e *ChangeError) Error() string { return "CLI changed: " + strings.Join(e.Reasons, ", ") }

var (
	ErrNoPause = errors.New("no open pause")
	// ErrPauseChanged: the CLI changed again after the user saw the pause.
	ErrPauseChanged = errors.New("the CLI changed again; review the new state")
)

// PauseBlocked explains why Continue is not possible now.
type PauseBlocked string

func (e PauseBlocked) Error() string { return string(e) }

// Pause is one open CLI change pause.
type Pause struct {
	ID         int64    `json:"id"`
	Paper      string   `json:"paper"`
	Run        string   `json:"run"`
	CLI        cli.Name `json:"cli"`
	Reasons    []string `json:"reasons"`
	DetectedAt string   `json:"detectedAt"`
	Calls      int      `json:"calls"`
}

func probeWith(path string) cli.Runner {
	return func(ctx context.Context, _ string, args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, path, args...)
		cmd.WaitDelay = time.Second
		return cmd.CombinedOutput()
	}
}

// baseline applies the run's latest accepted CLI state to the planned call.
func (s *Scheduler) baseline(ctx context.Context, run string, c Call) (Call, error) {
	var observed, sha string
	err := s.db.Reader().QueryRowContext(ctx, "SELECT observed,executable_sha256 FROM change_pauses WHERE run_id=? AND cli=? AND state='continued' ORDER BY id DESC LIMIT 1", run, string(c.Profile.CLI)).Scan(&observed, &sha)
	if errors.Is(err, sql.ErrNoRows) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	var snap cli.Snapshot
	if err := json.Unmarshal([]byte(observed), &snap); err != nil {
		return c, err
	}
	c.Account, c.ExecutableSHA256 = snap, sha
	return c, nil
}

// changes lists pausable differences between the accepted state and now.
func changes(base Call, sha string, now cli.Snapshot, probeErr error) []string {
	var r []string
	if sha != base.ExecutableSHA256 {
		r = append(r, "executable changed")
	}
	if probeErr != nil {
		return append(r, "account or version probe failed")
	}
	if check := cli.Compare(base.Account, now); check.Decision != cli.Dispatch {
		r = append(r, check.Reasons...)
	}
	return r
}

// pauseForChange runs under mu. It pauses the attempt and every queued call
// of the same run and CLI, and returns how many calls it paused.
func (s *Scheduler) pauseForChange(a *attempt, ce *ChangeError) (int, error) {
	name := a.call.Profile.CLI
	ids := []string{a.call.ID}
	var keep []job
	for _, j := range s.queue {
		if j.run == a.run && j.call.Profile.CLI == name {
			ids = append(ids, j.call.ID)
		} else {
			keep = append(keep, j)
		}
	}
	observed, err := json.Marshal(ce.Observed)
	if err != nil {
		return 0, err
	}
	reasons, err := json.Marshal(ce.Reasons)
	if err != nil {
		return 0, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	err = s.db.Write(context.Background(), func(tx *sql.Tx) error {
		res, err := tx.Exec("UPDATE change_pauses SET reasons=?,observed=?,executable_sha256=?,calls=calls+? WHERE run_id=? AND cli=? AND state='open'", string(reasons), string(observed), ce.SHA256, len(ids), a.run, string(name))
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil {
			return err
		} else if n == 0 {
			_, err = tx.Exec("INSERT INTO change_pauses(run_id,cli,detected_at,reasons,observed,executable_sha256,calls,state) VALUES (?,?,?,?,?,?,?,'open')", a.run, string(name), now, string(reasons), string(observed), ce.SHA256, len(ids))
			if err != nil {
				return err
			}
		}
		// The gate stopped before spawn, so no process exists for this lease.
		if _, err := tx.Exec("DELETE FROM process_leases WHERE call_id=? AND pid IS NULL", a.call.ID); err != nil {
			return err
		}
		for _, id := range ids {
			if _, err := tx.Exec("UPDATE jobs SET state='change_paused' WHERE call_id=?", id); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	s.queue = keep
	return len(ids), nil
}

// Pauses lists open CLI change pauses.
func (s *Scheduler) Pauses(ctx context.Context) ([]Pause, error) {
	rows, err := s.db.Reader().QueryContext(ctx, `SELECT c.id,p.plan_path,c.run_id,c.cli,c.reasons,c.detected_at,c.calls
 FROM change_pauses c JOIN approved_plans p ON p.run_id=c.run_id WHERE c.state='open' ORDER BY c.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Pause{}
	for rows.Next() {
		var p Pause
		var plan, reasons string
		if err := rows.Scan(&p.ID, &plan, &p.Run, &p.CLI, &reasons, &p.DetectedAt, &p.Calls); err != nil {
			return nil, err
		}
		p.Paper, _, _ = strings.Cut(plan, "/")
		if err := json.Unmarshal([]byte(reasons), &p.Reasons); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

type pauseRecord struct {
	run      string
	name     cli.Name
	observed cli.Snapshot
	sha      string
	records  records
	calls    []Call // planned calls of this CLI still paused
}

func (s *Scheduler) openPause(ctx context.Context, id int64) (pauseRecord, error) {
	var p pauseRecord
	var observed string
	err := s.db.Reader().QueryRowContext(ctx, `SELECT c.run_id,c.cli,c.observed,c.executable_sha256,p.plan_path,p.approval_path,p.plan_digest,p.approval_digest
 FROM change_pauses c JOIN approved_plans p ON p.run_id=c.run_id WHERE c.id=? AND c.state='open'`, id).Scan(&p.run, &p.name, &observed, &p.sha, &p.records.planPath, &p.records.approvalPath, &p.records.planDigest, &p.records.approvalDigest)
	if errors.Is(err, sql.ErrNoRows) {
		return p, ErrNoPause
	}
	if err != nil {
		return p, err
	}
	if err := json.Unmarshal([]byte(observed), &p.observed); err != nil {
		return p, err
	}
	plan, _, err := s.read(p.records)
	if err != nil {
		return p, err
	}
	paused := map[string]bool{}
	rows, err := s.db.Reader().QueryContext(ctx, "SELECT call_id FROM jobs WHERE run_id=? AND state='change_paused'", p.run)
	if err != nil {
		return p, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return p, err
		}
		paused[id] = true
	}
	if err := rows.Err(); err != nil {
		return p, err
	}
	for _, c := range plan.Calls {
		if c.Profile.CLI == p.name && paused[c.ID] {
			p.calls = append(p.calls, c)
		}
	}
	return p, nil
}

// ResolvePause applies the user's decision to one open pause.
func (s *Scheduler) ResolvePause(ctx context.Context, id int64, proceed bool) error {
	p, err := s.openPause(ctx, id)
	if err != nil {
		return err
	}
	if !proceed {
		return s.cancelPaused(id, p)
	}
	if len(p.calls) == 0 {
		return ErrNoPause
	}
	route := s.cfg.Routes[p.name]
	if route.Verify == nil {
		return PauseBlocked("this CLI route is not configured")
	}
	base, err := s.baseline(ctx, p.run, p.calls[0])
	if err != nil {
		return err
	}
	fp, err := paperfs.FingerprintFile(route.Executable)
	if err != nil || (route.PinnedSHA256 != "" && fp.SHA256 != route.PinnedSHA256) {
		return PauseBlocked("the CLI executable cannot be verified")
	}
	fresh, probeErr := cli.Take(ctx, probeWith(route.Executable), p.run, p.name)
	if probeErr != nil {
		return PauseBlocked(fmt.Sprintf("the %s status check still fails; check the CLI, then continue", p.name))
	}
	// The change can resolve itself, for example after logging in again.
	if len(changes(base, fp.SHA256, fresh, nil)) > 0 {
		if !fresh.LoggedIn {
			return PauseBlocked(fmt.Sprintf("%s is not logged in; log in, then continue", p.name))
		}
		seen := base
		seen.Account, seen.ExecutableSHA256 = p.observed, p.sha
		if len(changes(seen, fp.SHA256, fresh, nil)) > 0 {
			return s.updatePause(id, &ChangeError{changes(base, fp.SHA256, fresh, nil), fresh, fp.SHA256})
		}
		next := base
		next.Account, next.ExecutableSHA256 = fresh, fp.SHA256
		if err := route.Verify(ctx, next); err != nil {
			return PauseBlocked(fmt.Sprintf("this app build does not support %s %s; cancel these calls", p.name, fresh.Version))
		}
	}
	observed, err := json.Marshal(fresh)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped || s.failure != nil {
		return errors.New("dispatch closed")
	}
	var calls []Call
	err = s.db.Write(ctx, func(tx *sql.Tx) error {
		res, err := tx.Exec("UPDATE change_pauses SET state='continued',observed=?,executable_sha256=?,decided_at=? WHERE id=? AND state='open'", string(observed), fp.SHA256, time.Now().UTC().Format(time.RFC3339Nano), id)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n != 1 {
			return errors.Join(err, ErrNoPause)
		}
		for _, c := range p.calls {
			res, err := tx.Exec("UPDATE jobs SET state='queued',owner=? WHERE call_id=? AND state='change_paused' AND NOT EXISTS(SELECT 1 FROM process_leases WHERE call_id=?)", s.session, c.ID, c.ID)
			if err != nil {
				return err
			}
			if n, err := res.RowsAffected(); err != nil {
				return err
			} else if n == 1 {
				calls = append(calls, c)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.progress.CallsPaused -= len(calls)
	s.resume(p.run, p.records, calls)
	return s.failure
}

func (s *Scheduler) updatePause(id int64, ce *ChangeError) error {
	observed, err := json.Marshal(ce.Observed)
	if err != nil {
		return err
	}
	reasons, err := json.Marshal(ce.Reasons)
	if err != nil {
		return err
	}
	err = s.db.Write(context.Background(), func(tx *sql.Tx) error {
		_, err := tx.Exec("UPDATE change_pauses SET reasons=?,observed=?,executable_sha256=? WHERE id=? AND state='open'", string(reasons), string(observed), ce.SHA256, id)
		return err
	})
	return errors.Join(err, ErrPauseChanged)
}

func (s *Scheduler) cancelPaused(id int64, p pauseRecord) error {
	// Same lock order as run: the paper lock, then mu.
	paper, _, _ := strings.Cut(p.records.planPath, "/")
	unlock := s.LockPaper(paper)
	defer unlock()
	s.mu.Lock()
	err := s.db.Write(context.Background(), func(tx *sql.Tx) error {
		res, err := tx.Exec("UPDATE change_pauses SET state='cancelled',decided_at=? WHERE id=? AND state='open'", time.Now().UTC().Format(time.RFC3339Nano), id)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n != 1 {
			return errors.Join(err, ErrNoPause)
		}
		return nil
	})
	n := 0
	for _, c := range p.calls {
		if err != nil {
			break
		}
		now := time.Now().UTC()
		a := &attempt{job: job{p.records, p.run, c}, claimed: now}
		res := cli.Result{Start: now, ExitCode: -1, SpawnErr: "cancelled by the user after a CLI change"}
		if err = s.finish(a, res, cli.OutcomeCancelled, "cancelled"); err == nil {
			n++
		}
	}
	s.progress.CallsPaused -= n
	s.progress.Done += n
	publish := s.committed
	s.mu.Unlock()
	if n > 0 && publish != nil {
		publish(paper, p.run)
	}
	return err
}
