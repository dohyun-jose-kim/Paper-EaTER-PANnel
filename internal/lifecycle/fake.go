package lifecycle

import (
	"context"
	"sync"
	"time"
)

// FakeRun simulates five sequential calls and their pending reviews for development.
type FakeRun struct {
	mu     sync.Mutex
	clock  Clock
	start  time.Time
	frozen *Progress
}

func NewFakeRun(clock Clock) *FakeRun {
	if clock == nil {
		clock = wallClock{}
	}
	return &FakeRun{clock: clock, start: clock.Now()}
}

func (f *FakeRun) progress() Progress {
	if f.frozen != nil {
		return *f.frozen
	}
	pages := [...]string{"2612.13658v1 p3", "2612.13658v1 p5", "2612.17307v1 p2", "2612.17307v1 p6", "2612.17337v1 p3"}
	elapsed := f.clock.Now().Sub(f.start)
	p := Progress{Phase: "processing", ElapsedS: elapsed.Seconds(), Planned: len(pages)}
	for i, page := range pages {
		duration := 15 * time.Second
		if i == 2 {
			duration = LongCallThreshold + 15*time.Second
		}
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

func (f *FakeRun) Snapshot() Progress {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.progress()
}

func (f *FakeRun) ForceStop() {
	f.mu.Lock()
	defer f.mu.Unlock()
	p := f.progress()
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
