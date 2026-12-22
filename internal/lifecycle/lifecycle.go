// Package lifecycle coordinates quit decisions, work shutdown and client presence.
package lifecycle

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"time"
)

const (
	LongCallThreshold = 120 * time.Second // Confirmed (H-05, 2026-12-12).
	SlowStopThreshold = 10 * time.Second  // LLM-Proposed.
	LogoutBound       = 5 * time.Second
	TabGrace          = 5 * time.Second
)

type Progress struct {
	Phase        string  `json:"phase"`
	Done         int     `json:"done"`
	Planned      int     `json:"planned"`
	Current      string  `json:"current"`
	ElapsedS     float64 `json:"elapsedS"`
	CallElapsedS float64 `json:"callElapsedS"`
	// ReviewsWaiting counts unresolved review items across papers: the unit
	// the user answers. CallsWaiting counts usable calls whose results still
	// wait for review; the scheduler uses it to release calls.
	ReviewsWaiting int `json:"reviewsWaiting"`
	CallsWaiting   int `json:"callsWaiting"`
	// CallsPaused counts calls paused by a detected CLI change; they wait
	// for the user to continue or cancel them.
	CallsPaused int `json:"callsPaused"`
}

// Work methods are safe to call concurrently. StopOrderly stops dispatch,
// finishes or cancels calls and saves state before returning. ForceStop
// signals immediate termination and must return promptly.
type Work interface {
	Snapshot() Progress
	StopOrderly(context.Context)
	ForceStop()
}

type State struct {
	Progress
	NeedsQuitChoice bool `json:"needsQuitChoice,omitempty"`
	LongCall        bool `json:"longCall"`
	Tabs            int  `json:"tabs"`
	Spines          int  `json:"spines"`
	// Pipelines counts runs that have not finished. The API fills it from
	// work state, not from connections, calls, or review items.
	Pipelines      int       `json:"pipelines"`
	Background     bool      `json:"background"`
	ForceAvailable bool      `json:"forceAvailable"`
	Ask            *Question `json:"ask,omitempty"`
}

type Question struct {
	ID     string `json:"id"`
	Source string `json:"source"`
}
type Result struct {
	Via    string `json:"via"`
	Choice string `json:"choice,omitempty"`
}
type pending struct {
	Question
	done    chan struct{}
	result  Result
	waiters int
}

type Clock interface {
	Now() time.Time
	AfterFunc(time.Duration, func()) *time.Timer
}
type wallClock struct{}

func (wallClock) Now() time.Time { return time.Now() }

func (wallClock) AfterFunc(d time.Duration, f func()) *time.Timer { return time.AfterFunc(d, f) }

type Lifecycle struct {
	mu                    sync.Mutex
	work                  Work
	clock                 Clock
	phase                 string
	lastProgress          Progress
	tabs, spines          int
	background, force     bool
	slow, deadline, grace *time.Timer
	generation            uint64
	beacon                time.Time
	cancel                context.CancelFunc
	done                  chan struct{}
	publish               func(string, any)
	question              *pending
	nextID                uint64
}

func New(work Work, clock Clock) *Lifecycle {
	if clock == nil {
		clock = wallClock{}
	}
	return &Lifecycle{work: work, clock: clock, done: make(chan struct{})}
}

func (l *Lifecycle) Done() <-chan struct{} { return l.done }

// SetPublisher installs a synchronous event sink. It must not call back into Lifecycle.
func (l *Lifecycle) SetPublisher(f func(string, any)) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.publish = f
}

func (l *Lifecycle) emit(kind string, v any) {
	if l.publish != nil {
		l.publish(kind, v)
	}
}

func (l *Lifecycle) snapshot() State {
	p := Progress{Phase: "idle"}
	if l.work != nil {
		p = l.work.Snapshot()
	}
	if l.phase != "" {
		p.Phase = l.phase
	}
	if p.Phase == "stopped" {
		p.Current = ""
		p.CallElapsedS = 0
	}
	s := State{
		Progress: p, Tabs: l.tabs, Spines: l.spines, Background: l.background, ForceAvailable: l.force,
		LongCall: p.Phase == "processing" && p.CallElapsedS >= LongCallThreshold.Seconds(),
	}
	if l.question != nil {
		q := l.question.Question
		s.Ask = &q
	}
	return s
}

func (l *Lifecycle) Snapshot() State {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.snapshot()
}

func (l *Lifecycle) changed() {
	s := l.snapshot()
	l.lastProgress = s.Progress
	l.emit("lifecycle", s)
}

// Refresh publishes changes from the scheduler, including transitions to idle.
func (l *Lifecycle) Refresh() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if s := l.snapshot(); s.Progress != l.lastProgress {
		l.lastProgress = s.Progress
		l.emit("lifecycle", s)
	}
}

func active(s State) bool { return s.Phase == "processing" || s.Phase == "waiting" }

func (l *Lifecycle) finish() {
	if l.phase == "stopped" {
		return
	}
	l.phase = "stopped"
	l.force = false
	if l.slow != nil {
		l.slow.Stop()
	}
	if l.deadline != nil {
		l.deadline.Stop()
	}
	if l.cancel != nil {
		l.cancel()
	}
	l.resolve(Result{Via: "idle", Choice: "stop"})
	l.changed()
	close(l.done)
}

func (l *Lifecycle) stop() {
	if l.phase != "" {
		return
	}
	if l.snapshot().Phase == "idle" {
		l.finish()
		return
	}
	l.phase = "stopping"
	l.resolve(Result{Via: "tab", Choice: "stop"})
	ctx, cancel := context.WithCancel(context.Background())
	l.cancel = cancel
	l.slow = l.clock.AfterFunc(SlowStopThreshold, func() {
		l.mu.Lock()
		defer l.mu.Unlock()
		if l.phase == "stopping" {
			l.force = true
			l.changed()
		}
	})
	l.changed()
	go func() {
		l.work.StopOrderly(ctx)
		l.mu.Lock()
		defer l.mu.Unlock()
		l.finish()
	}()
}

func (l *Lifecycle) forceStop() {
	l.cancel()
	l.work.ForceStop()
	l.finish()
}

var ErrChoice = errors.New("invalid or unavailable quit choice")
var ErrQuestion = errors.New("no such question")

func (l *Lifecycle) valid(choice string) bool {
	switch choice {
	case "stop", "background", "cancel":
		return true
	case "force":
		return l.force
	}
	return false
}

func (l *Lifecycle) Quit(choice, source string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.valid(choice) {
		return ErrChoice
	}
	switch choice {
	case "stop":
		l.stop()
	case "force":
		l.forceStop()
	case "background":
		l.background = true
		l.changed()
	}
	return nil
}

// CancelCall targets the item shown when the user opened the confirmation.
func (l *Lifecycle) CancelCall(current string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	work, ok := l.work.(interface{ CancelCall(string) bool })
	if l.phase != "" || !ok || !work.CancelCall(current) {
		return false
	}
	l.changed()
	return true
}

func (l *Lifecycle) Logout() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.stop()
	if l.phase == "stopping" && l.deadline == nil {
		l.deadline = l.clock.AfterFunc(LogoutBound, func() {
			l.mu.Lock()
			defer l.mu.Unlock()
			if l.phase == "stopping" {
				l.forceStop()
			}
		})
	}
}

func (l *Lifecycle) Connect(kind string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	switch kind {
	case "tab":
		l.tabs++
		l.generation++
		l.beacon = time.Time{}
		if l.grace != nil {
			l.grace.Stop()
		}
	case "spine":
		l.spines++
	default:
		return
	}
	l.changed()
}

func (l *Lifecycle) Disconnect(kind string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	switch kind {
	case "tab":
		if l.tabs == 0 {
			return
		}
		l.tabs--
		if l.tabs > 0 {
			l.beacon = time.Time{}
		} else {
			l.lastTabLeft()
		}
	case "spine":
		if l.spines == 0 {
			return
		}
		l.spines--
	default:
		return
	}
	l.changed()
}

// lastTabLeft runs under the presence lock. A beacon can arrive on either
// side of disconnect, so read it when the grace timer fires.
func (l *Lifecycle) lastTabLeft() {
	l.resolve(Result{Via: "none"})
	if st := l.snapshot(); !active(st) || st.Background {
		return
	}
	generation := l.generation
	l.grace = l.clock.AfterFunc(TabGrace, func() {
		l.mu.Lock()
		defer l.mu.Unlock()
		st := l.snapshot()
		if generation != l.generation || !active(st) || st.Background {
			return
		}
		intentional := !l.beacon.IsZero() && l.clock.Now().Sub(l.beacon) <= 2*TabGrace
		l.emit("tab-closed", map[string]any{"state": st, "closingBeacon": intentional})
	})
}

func (l *Lifecycle) Closing() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.beacon = l.clock.Now()
}

// Concurrent launcher requests share one question and receive the same answer.
func (l *Lifecycle) Ask(ctx context.Context, source string) Result {
	l.mu.Lock()
	if phase := l.snapshot().Phase; phase == "idle" || phase == "stopped" {
		l.stop()
		l.mu.Unlock()
		return Result{Via: "idle", Choice: "stop"}
	}
	if l.tabs == 0 {
		l.mu.Unlock()
		return Result{Via: "none"}
	}
	q := l.question
	if q == nil {
		l.nextID++
		q = &pending{Question: Question{ID: strconv.FormatUint(l.nextID, 10), Source: source}, done: make(chan struct{})}
		l.question = q
		l.emit("ask", q.Question)
	}
	q.waiters++
	l.mu.Unlock()
	select {
	case <-q.done:
		return q.result
	case <-ctx.Done():
		l.mu.Lock()
		defer l.mu.Unlock()
		q.waiters--
		if l.question == q && q.waiters == 0 {
			l.resolve(Result{})
		}
		return Result{}
	}
}

func (l *Lifecycle) resolve(result Result) {
	if q := l.question; q != nil {
		l.question = nil
		q.result = result
		l.emit("asked", q.Question)
		close(q.done)
	}
}

func (l *Lifecycle) Answer(id, choice string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.question == nil || id != l.question.ID {
		return ErrQuestion
	}
	if !l.valid(choice) {
		return ErrChoice
	}
	l.resolve(Result{Via: "tab", Choice: choice})
	return nil
}

// PublishSnapshot adds an ordered snapshot to the event stream after resync.
func (l *Lifecycle) PublishSnapshot() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.changed()
}
