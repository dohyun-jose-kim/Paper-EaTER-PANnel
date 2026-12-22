package scheduler

import (
	"context"
	"errors"
)

// SetConcurrency changes the number of simultaneous model calls. A lower
// value never cancels a running call. It only limits new dispatches. Other
// limits (per CLI, provider, daily) stay as they are.
func (s *Scheduler) SetConcurrency(n int) error {
	if n < 1 {
		return errors.New("invalid concurrency")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cfg.Concurrency = n
	s.dispatch()
	return s.failure
}

// Concurrency returns the current limit.
func (s *Scheduler) Concurrency() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg.Concurrency
}

// Session returns the ID of this app session.
func (s *Scheduler) Session() string { return s.session }

// RunSummary is the state of one run (one pipeline), derived from its calls.
type RunSummary struct {
	Run, Paper string
	// ThisSession is true when this session claimed the run's calls.
	ThisSession bool
	// Active: a call is queued, starting or running.
	Active bool
	// Waiting: no call runs, but a limit or a CLI change decision holds a call.
	Waiting bool
	// Interrupted: a call was interrupted or paused by an earlier stop.
	Interrupted bool
	// Calls with a usable result, with a failed result, and cancelled.
	Usable, Failed, Cancelled int
	// ReviewWaiting counts usable calls that wait for review.
	ReviewWaiting int
}

// Finished reports that every call of the run has ended.
func (r RunSummary) Finished() bool { return !r.Active && !r.Waiting && !r.Interrupted }

// RunSummaries lists every approved run with the state of its calls.
func (s *Scheduler) RunSummaries(ctx context.Context) ([]RunSummary, error) {
	rows, err := s.db.Reader().QueryContext(ctx, `SELECT j.run_id,p.plan_path,j.state,j.review_waiting,j.owner
 FROM jobs j JOIN approved_plans p ON p.run_id=j.run_id ORDER BY p.rowid,j.rowid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RunSummary
	at := map[string]int{}
	for rows.Next() {
		var run, plan, state, owner string
		var waiting int
		if err := rows.Scan(&run, &plan, &state, &waiting, &owner); err != nil {
			return nil, err
		}
		i, ok := at[run]
		if !ok {
			i = len(out)
			at[run] = i
			out = append(out, RunSummary{Run: run, Paper: planEntry(plan)})
		}
		r := &out[i]
		r.ThisSession = r.ThisSession || owner == s.session
		switch state {
		case "queued", "dispatching", "running":
			r.Active = true
		case "change_paused", "hard_limit", "provider_quota":
			r.Waiting = true
		case "usable":
			r.Usable++
			r.ReviewWaiting += waiting
		case "cancelled":
			r.Cancelled++
		case "invalid", "absent", "spawn_failed", "held":
			r.Failed++
		default:
			r.Interrupted = true
		}
	}
	return out, rows.Err()
}
