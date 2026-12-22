package lifecycle

import (
	"context"
	"sync"
	"time"
)

// FakeRun simulates five sequential calls and their pending reviews. It is a
// test double for lifecycle tests; the app runs the scheduler only.
type FakeRun struct {
	mu        sync.Mutex
	clock     Clock
	start     time.Time
	frozen    *Progress
	skipped   time.Duration
	cancelled int
}

func NewFakeRun(clock Clock) *FakeRun {
	if clock == nil {
		clock = wallClock{}
	}
	return &FakeRun{clock: clock, start: clock.Now()}
}

func callDuration(index int) time.Duration {
	if index == 2 {
		return LongCallThreshold + 15*time.Second
	}
	return 15 * time.Second
}

func (f *FakeRun) progress(elapsed time.Duration) Progress {
	if f.frozen != nil {
		return *f.frozen
	}
	pages := [...]string{"2612.13658v1 p3", "2612.13658v1 p5", "2612.17307v1 p2", "2612.17307v1 p6", "2612.17337v1 p3"}
	p := Progress{Phase: "processing", ElapsedS: elapsed.Seconds(), Planned: len(pages)}
	elapsed += f.skipped
	p.ReviewsWaiting = -f.cancelled
	for i, page := range pages {
		duration := callDuration(i)
		if elapsed < duration {
			p.Current = page
			p.CallElapsedS = elapsed.Seconds()
			return p
		}
		elapsed -= duration
		p.Done++
		p.ReviewsWaiting++
	}
	p.Phase = "waiting"
	return p
}

func (f *FakeRun) CancelCall(current string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	elapsed := f.clock.Now().Sub(f.start)
	p := f.progress(elapsed)
	if f.frozen != nil || p.Phase != "processing" || p.Current != current {
		return false
	}
	var nextStart time.Duration
	for i := 0; i <= p.Done; i++ {
		nextStart += callDuration(i)
	}
	f.skipped = nextStart - elapsed
	f.cancelled++
	return true
}

func (f *FakeRun) Snapshot() Progress {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.progress(f.clock.Now().Sub(f.start))
}

func (f *FakeRun) ForceStop() {
	f.mu.Lock()
	defer f.mu.Unlock()
	p := f.progress(f.clock.Now().Sub(f.start))
	f.frozen = &p
}

func (f *FakeRun) StopOrderly(ctx context.Context) {
	f.ForceStop()
	saved := make(chan struct{})
	timer := f.clock.AfterFunc(2*time.Second, func() { close(saved) })
	defer timer.Stop()
	select {
	case <-saved:
	case <-ctx.Done():
	}
}
