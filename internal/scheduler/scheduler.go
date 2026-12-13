package scheduler

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/lifecycle"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

type job struct {
	records
	run  string
	call Call
}
type attempt struct {
	job
	ctx              context.Context
	cancel           context.CancelFunc
	force            chan struct{}
	claimed, started time.Time
	concurrency      int
	inputBytes       int64
	rejected         bool
	holdEpoch        uint64
	hold             string
	change           *ChangeError
}

type Scheduler struct {
	paperLocks      sync.Map
	committed       func(string, string)
	mu              sync.Mutex
	cfg             Config
	db              *sqlite.DB
	lock            *os.File
	session         string
	policyEpoch     uint64
	pendingLimits   int
	queue           []job
	active          map[string]*attempt
	wg              sync.WaitGroup
	stopped, forced bool
	failure         error
	progress        lifecycle.Progress
	since, until    time.Time
	openItems       map[string]int // unresolved review items by paper, from the API
}

var _ lifecycle.Work = (*Scheduler)(nil)

// Open holds exclusive scheduler ownership until Close. The caller owns db.
func Open(db *sqlite.DB, cfg Config) (*Scheduler, error) {
	root, err := filepath.Abs(cfg.Root)
	if err != nil {
		return nil, err
	}
	if cfg.Workspace != nil {
		canonical, e := filepath.EvalSymlinks(cfg.Workspace.Root)
		if e != nil {
			return nil, e
		}
		absolute, e := filepath.Abs(canonical)
		if e != nil {
			return nil, e
		}
		cfg.Workspace = &workspace.Store{DB: db, Root: absolute}
	}
	cfg.Root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return nil, err
	}
	if cfg.Concurrency == 0 {
		cfg.Concurrency = 1
	}
	if cfg.Concurrency < 1 {
		return nil, errors.New("invalid concurrency")
	}
	cfg.PerCLI = maps.Clone(cfg.PerCLI)
	cfg.Routes = maps.Clone(cfg.Routes)
	for _, n := range cfg.PerCLI {
		if n < 1 {
			return nil, errors.New("invalid CLI concurrency")
		}
	}
	lock, err := os.OpenFile(db.Path()+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		lock.Close()
		return nil, fmt.Errorf("scheduler ownership: %w", err)
	}
	s := &Scheduler{db: db, cfg: cfg, session: rand.Text(), lock: lock, active: map[string]*attempt{}}
	ctx := context.Background()
	_, err = db.Migrate(ctx, sqlite.Migrations)
	if err == nil && cfg.Workspace != nil {
		_, err = workspace.Open(ctx, db, cfg.Workspace.Root)
	}
	if err == nil {
		err = db.Write(ctx, func(tx *sql.Tx) error {
			_, err := tx.Exec(`UPDATE process_leases SET state='interrupted' WHERE state IN ('dispatching','running');
 UPDATE jobs SET state='interrupted', observation='execution_unknown' WHERE state IN ('dispatching','running');
 UPDATE jobs SET state='paused' WHERE state='queued';
 UPDATE app_sessions SET state='interrupted' WHERE state='active'`)
			if err != nil {
				return err
			}
			_, err = tx.Exec("INSERT INTO app_sessions (id,state,started_at) VALUES (?,'active',?)", s.session, time.Now().UTC().Format(time.RFC3339Nano))
			return err
		})
	}
	if err == nil {
		err = db.Reader().QueryRow("SELECT count(*) FROM jobs WHERE review_waiting=1").Scan(&s.progress.CallsWaiting)
	}
	if err == nil {
		// Calls paused by a CLI change still wait for the user's decision.
		err = db.Reader().QueryRow("SELECT count(*) FROM jobs WHERE state='change_paused'").Scan(&s.progress.CallsPaused)
		s.progress.Planned = s.progress.CallsPaused
	}
	if err == nil && cfg.Workspace != nil {
		err = db.Write(ctx, func(tx *sql.Tx) error {
			_, e := tx.Exec(`UPDATE quota_attempts SET outcome='inconclusive' WHERE outcome='possible';
 UPDATE quota_holds SET trial='',owner='' WHERE trial!='';
 DELETE FROM process_leases WHERE pid IS NULL AND call_id IN(SELECT call FROM pending_dispatch) AND call_id NOT IN(SELECT call FROM dispatch_grants);
 UPDATE jobs SET state=(SELECT reason FROM pending_dispatch WHERE call=jobs.call_id) WHERE call_id IN(SELECT call FROM pending_dispatch) AND NOT EXISTS(SELECT 1 FROM process_leases p WHERE p.call_id=jobs.call_id)`)
			return e
		})
		var n int
		if err == nil {
			err = db.Reader().QueryRow("SELECT count(*) FROM jobs WHERE state IN('hard_limit','provider_quota')").Scan(&n)
			s.progress.Planned += n
			s.pendingLimits = n
		}
		if err == nil {
			err = s.WakePending(ctx)
		}
	}
	if err != nil {
		lock.Close()
		return nil, err
	}
	return s, nil
}

func validID(id string) bool { return filepath.IsLocal(id) && id != "." && filepath.Base(id) == id }

// LockPaper serializes domain commands with candidate admission.
func (s *Scheduler) LockPaper(paper string) func() {
	v, _ := s.paperLocks.LoadOrStore(paper, new(sync.Mutex))
	mu := v.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}
func (s *Scheduler) SetResultPublisher(f func(string, string)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.committed = f
}

// Enqueue accepts an explicit execution approval and its matching frozen plan.
// Duplicate call IDs reject the entire submission.
func (s *Scheduler) Enqueue(ctx context.Context, planPath, approvalPath string) error {
	p, r, err := s.read(records{planPath: planPath, approvalPath: approvalPath})
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped || s.failure != nil {
		return errors.New("dispatch closed")
	}
	if !validID(p.RunID) {
		return errors.New("invalid run ID")
	}
	for _, c := range p.Calls {
		suffix := filepath.Join("runs", p.RunID, "calls", c.ID, "work")
		if !validID(c.ID) || !filepath.IsLocal(c.Dir) || filepath.Clean(c.Dir) != c.Dir || (c.Dir != suffix && !strings.HasSuffix(c.Dir, "/"+suffix)) || c.Profile.Model == "" || cli.DefaultProfiles[c.Profile.CLI].CLI == "" {
			return errors.New("invalid call identity, staging directory or profile")
		}
	}
	err = s.db.Write(ctx, func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT INTO approved_plans VALUES (?,?,?,?,?)", p.RunID, r.planPath, r.planDigest, r.approvalPath, r.approvalDigest)
		if err != nil {
			return err
		}
		for _, c := range p.Calls {
			if _, err := tx.Exec("INSERT INTO jobs(call_id,run_id,owner,state) VALUES (?,?,?,'queued')", c.ID, p.RunID, s.session); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.schedule(p.RunID, r, p.Calls)
	return s.failure
}

// resume runs under mu. It requeues calls already counted as planned.
func (s *Scheduler) resume(run string, r records, calls []Call) {
	s.progress.Planned -= len(calls)
	s.schedule(run, r, calls)
}

func (s *Scheduler) schedule(run string, r records, calls []Call) {
	// The run clock starts when work arrives while nothing is queued or
	// running, and stops when the last call finishes (defect F5).
	if s.since.IsZero() || len(s.queue)+len(s.active) == 0 {
		s.since, s.until = time.Now(), time.Time{}
	}
	for _, c := range calls {
		s.queue = append(s.queue, job{r, run, c})
	}
	s.progress.Planned += len(calls)
	s.dispatch()
}

// Continue explicitly releases only unclaimed work from an earlier session.
// Claimed attempts, including interrupted ones, can never enter this queue.
func (s *Scheduler) Continue(ctx context.Context, run string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped || s.failure != nil {
		return errors.New("dispatch closed")
	}
	var r records
	err := s.db.Reader().QueryRowContext(ctx, "SELECT plan_path,approval_path,plan_digest,approval_digest FROM approved_plans WHERE run_id=?", run).Scan(&r.planPath, &r.approvalPath, &r.planDigest, &r.approvalDigest)
	if err != nil {
		return err
	}
	p, _, err := s.read(r)
	if err != nil {
		return err
	}
	var calls []Call
	err = s.db.Write(ctx, func(tx *sql.Tx) error {
		for _, c := range p.Calls {
			res, err := tx.Exec("UPDATE jobs SET state='queued',owner=? WHERE run_id=? AND call_id=? AND state='paused' AND NOT EXISTS(SELECT 1 FROM process_leases WHERE call_id=?)", s.session, run, c.ID, c.ID)
			if err != nil {
				return err
			}
			n, err := res.RowsAffected()
			if err != nil {
				return err
			}
			if n == 1 {
				calls = append(calls, c)
			}
		}
		if len(calls) == 0 {
			return errors.New("no paused calls")
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.schedule(run, r, calls)
	return s.failure
}

// dispatch runs under mu. Capacity is reserved before the worker starts.
func (s *Scheduler) dispatch() {
	for !s.stopped && s.failure == nil && len(s.active) < s.cfg.Concurrency {
		selected := -1
		for i, j := range s.queue {
			n := 0
			for _, a := range s.active {
				if a.call.Profile.CLI == j.call.Profile.CLI {
					n++
				}
			}
			if limit := s.cfg.PerCLI[j.call.Profile.CLI]; limit == 0 || n < limit {
				selected = i
				break
			}
		}
		if selected < 0 {
			return
		}
		j := s.queue[selected]
		a := &attempt{job: j, force: make(chan struct{}), claimed: time.Now().UTC()}
		err := s.db.Write(context.Background(), func(tx *sql.Tx) error {
			_, err := tx.Exec("INSERT INTO process_leases(call_id,session_id,claimed_at,state) VALUES (?,?,?,'dispatching')", j.call.ID, s.session, a.claimed.Format(time.RFC3339Nano))
			if err != nil {
				return err
			}
			_, err = tx.Exec("UPDATE jobs SET state='dispatching' WHERE call_id=?", j.call.ID)
			return err
		})
		if err != nil {
			s.failure = err
			return
		}
		s.queue = append(s.queue[:selected], s.queue[selected+1:]...)
		a.ctx, a.cancel = context.WithCancel(context.Background())
		s.active[j.call.ID] = a
		s.wg.Add(1)
		go s.run(a)
	}
}

func (s *Scheduler) run(a *attempt) {
	defer s.wg.Done()
	c := a.call
	start := func(cmd *exec.Cmd, spawn func() error) error {
		bytes, effective, err := s.gate(a.ctx, a.job)
		s.mu.Lock()
		defer s.mu.Unlock()
		if a.ctx.Err() != nil || s.stopped || s.failure != nil {
			return context.Canceled
		}
		var change *ChangeError
		if errors.As(err, &change) {
			a.change = change
			return err
		}
		if err != nil {
			a.rejected = true
			return err
		}
		// Record the CLI state the call actually ran under.
		a.call = effective
		a.inputBytes = bytes
		if ws := s.cfg.Workspace; ws != nil {
			entry, e := ws.Entry(a.ctx, planEntry(a.planPath))
			if e != nil {
				return e
			}
			a.holdEpoch = s.policyEpoch
			a.hold, e = ws.Grant(a.ctx, entry.Profile, string(effective.Profile.CLI), effective.ID, time.Now())
			if e != nil {
				s.failure = e
				return e
			}
			if a.hold != "" {
				return errors.New(a.hold)
			}
		}
		if err := spawn(); err != nil {
			if s.cfg.Workspace != nil {
				e := s.db.Write(context.Background(), func(tx *sql.Tx) error {
					_, e := tx.Exec("UPDATE dispatch_grants SET state='released' WHERE call=?", c.ID)
					return e
				})
				if e != nil {
					s.failure = e
				}
			}
			return err
		}
		a.started = time.Now()
		for _, other := range s.active {
			if !other.started.IsZero() {
				a.concurrency++
			}
		}
		err = s.db.Write(context.Background(), func(tx *sql.Tx) error {
			if s.cfg.Workspace != nil {
				if _, e := tx.Exec("UPDATE dispatch_grants SET state='started' WHERE call=?", c.ID); e != nil {
					return e
				}
			}
			_, err := tx.Exec("UPDATE process_leases SET state='running',pid=?,spawned_at=? WHERE call_id=?", cmd.Process.Pid, a.started.UTC().Format(time.RFC3339Nano), c.ID)
			if err != nil {
				return err
			}
			_, err = tx.Exec("UPDATE jobs SET state='running' WHERE call_id=?", c.ID)
			return err
		})
		if err != nil {
			s.failure = err
			a.cancel()
		}
		return nil
	}
	// Resolve before handing the directory to the runner; the gate checks it again at Start.
	dir, err := resolve(s.storageRoot(c.Dir), c.Dir)
	var res cli.Result
	if err != nil {
		a.rejected = true
		res = cli.Result{Start: time.Now().UTC(), ExitCode: -1, SpawnErr: err.Error()}
	} else {
		res = cli.RunManaged(a.ctx, c.Profile, cli.Request{ID: c.ID, Prompt: c.Prompt, Images: c.Images, Schema: c.Schema, Dir: dir}, cli.Launch{Executable: c.Executable, Start: start, Force: a.force})
	}
	paper := planEntry(a.planPath)
	unlock := s.LockPaper(paper)
	defer unlock()
	s.mu.Lock()
	if a.hold != "" {
		err = s.park(a)
		if err == nil {
			s.pendingLimits++
		}
		if err != nil {
			s.failure = err
		}
	} else if a.change != nil && a.ctx.Err() == nil && !s.stopped {
		var n int
		if n, err = s.pauseForChange(a, a.change); err != nil {
			s.failure = err
		} else {
			s.progress.CallsPaused += n
		}
	} else {
		if a.change != nil {
			a.rejected = true // stopped while pausing: keep the claim-time hold
		}
		outcome := s.outcome(a, res)
		state := outcome
		if a.rejected {
			state = "held"
		}
		err = s.finish(a, res, outcome, state)
		if err != nil {
			s.failure = err
		} else {
			s.progress.Done++
			if outcome == cli.OutcomeUsable {
				s.progress.CallsWaiting++
			}
		}
	}
	delete(s.active, c.ID)
	a.cancel()
	s.dispatch()
	if len(s.queue)+len(s.active) == 0 {
		s.until = time.Now()
	}
	publish := s.committed
	recheck := a.hold != "" && a.holdEpoch != s.policyEpoch
	s.mu.Unlock()
	if recheck && err == nil {
		err = s.WakePending(context.Background())
		if err != nil {
			s.mu.Lock()
			s.failure = err
			s.mu.Unlock()
		}
	}
	if err == nil && a.hold == "" && s.cfg.Workspace != nil && !a.started.IsZero() {
		if e := s.wakeAfterRecovery(c.ID); e != nil {
			s.mu.Lock()
			s.failure = e
			s.mu.Unlock()
		}
	}
	if err == nil && publish != nil {
		publish(paper, a.run)
	}
}

func (s *Scheduler) Snapshot() lifecycle.Progress {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.progress
	p.Phase = "idle"
	for _, n := range s.openItems {
		p.ReviewsWaiting += n
	}
	if p.CallsWaiting > 0 || p.ReviewsWaiting > 0 || p.CallsPaused > 0 || s.pendingLimits > 0 {
		p.Phase = "waiting"
	}
	if len(s.queue)+len(s.active) > 0 {
		p.Phase = "processing"
	}
	// LLM-Proposed: show the oldest running call and cancel by its stable ID.
	var first time.Time
	for id, a := range s.active {
		if !a.started.IsZero() && (first.IsZero() || a.started.Before(first)) {
			first = a.started
			p.Current = id
		}
	}
	if !first.IsZero() {
		p.CallElapsedS = time.Since(first).Seconds()
	}
	if !s.since.IsZero() && p.Phase != "idle" {
		end := time.Now()
		if p.Phase != "processing" && !s.until.IsZero() {
			end = s.until
		}
		p.ElapsedS = end.Sub(s.since).Seconds()
	}
	if s.stopped {
		p.Phase = "stopped"
	}
	if s.failure != nil {
		p.Phase = "error"
		p.Current = s.failure.Error()
	}
	return p
}

// ReviewResolved clears the projection after the review service has saved its decision.
// SetOpenItems records the unresolved review items of one paper for the
// progress snapshot.
func (s *Scheduler) OpenItems(id string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.openItems[id]
}
func (s *Scheduler) CurrentFor(entries map[string]bool) (string, float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var start time.Time
	id := ""
	for _, a := range s.active {
		if entries[planEntry(a.planPath)] && !a.started.IsZero() && (start.IsZero() || a.started.Before(start)) {
			id = a.call.ID
			start = a.started
		}
	}
	if id != "" {
		return id, time.Since(start).Seconds()
	}
	return "", 0
}
func (s *Scheduler) SetOpenItems(paper string, n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.openItems == nil {
		s.openItems = map[string]int{}
	}
	s.openItems[paper] = n
}

func (s *Scheduler) ReviewResolved(ctx context.Context, id string) error {
	return s.setWaiting(ctx, id, false)
}
func (s *Scheduler) ReviewWaiting(ctx context.Context, id string) error {
	return s.setWaiting(ctx, id, true)
}
func (s *Scheduler) setWaiting(ctx context.Context, id string, wait bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return errors.New("scheduler stopped")
	}
	var n int64
	err := s.db.Write(ctx, func(tx *sql.Tx) error {
		res, err := tx.Exec("UPDATE jobs SET review_waiting=? WHERE call_id=? AND review_waiting!=? AND state='usable'", wait, id, wait)
		if err != nil {
			return err
		}
		n, err = res.RowsAffected()
		return err
	})
	if err == nil {
		if wait {
			s.progress.CallsWaiting += int(n)
		} else {
			s.progress.CallsWaiting -= int(n)
		}
	}
	return err
}

func (s *Scheduler) CancelCall(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.active[id]
	if a == nil || a.ctx.Err() != nil {
		return false
	}
	err := s.db.Write(context.Background(), func(tx *sql.Tx) error {
		_, err := tx.Exec("UPDATE jobs SET stop_intent='cancel' WHERE call_id=?", id)
		return err
	})
	if err != nil {
		s.failure = err
		return false
	}
	a.cancel()
	return true
}

func (s *Scheduler) stop(force bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.forced || (s.stopped && !force) {
		return
	}
	s.stopped = true
	s.forced = force
	intent := "orderly"
	if force {
		intent = "force"
	}
	err := s.db.Write(context.Background(), func(tx *sql.Tx) error {
		_, err := tx.Exec("UPDATE jobs SET state='paused' WHERE owner=? AND state='queued'", s.session)
		if err != nil {
			return err
		}
		_, err = tx.Exec("UPDATE jobs SET stop_intent=? WHERE owner=? AND state IN ('running','dispatching')", intent, s.session)
		return err
	})
	if err != nil {
		s.failure = err
	}
	s.queue = nil
	for _, a := range s.active {
		if force {
			close(a.force)
		}
		a.cancel()
	}
}

func (s *Scheduler) ForceStop() { s.stop(true) }
func (s *Scheduler) StopOrderly(ctx context.Context) {
	s.stop(false)
	done := make(chan struct{})
	go func() { s.wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-ctx.Done():
	}
}

// Close drains workers before releasing the database ownership lock.
func (s *Scheduler) Close() error {
	s.StopOrderly(context.Background())
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lock == nil {
		return s.failure
	}
	err := s.db.Write(context.Background(), func(tx *sql.Tx) error {
		_, err := tx.Exec("UPDATE app_sessions SET state='closed' WHERE id=?", s.session)
		return err
	})
	err = errors.Join(s.failure, err, s.lock.Close())
	s.lock = nil
	return err
}
