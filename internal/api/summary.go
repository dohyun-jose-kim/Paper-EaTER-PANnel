package api

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"sync/atomic"
)

// summaryCache holds settled PaperRecords in memory. The zero value is ready.
type summaryCache struct {
	mu      sync.Mutex
	rec     map[string]PaperRecord
	gen     map[string]uint64 // per-paper invalidation counter
	all     uint64            // global invalidation counter
	pending map[string]bool   // papers with a queued paper-summary computation
	closed  bool
	wg      sync.WaitGroup
	misses  atomic.Int64 // test hook: detail computations by summary
}

// summary returns the paper's PaperRecord from the cache or computes it.
// LLM-Proposed: a record is stored only if no invalidation ran meanwhile and
// the paper is not in the run stage and has no unfinished Apply. Run-stage
// state changes (job dispatch, quota pause) send no notification, and the
// blocking reason of an unfinished Apply can depend on other papers' names,
// so both are always recomputed.
func (s *Server) summary(ctx context.Context, p string) (PaperRecord, error) {
	c := &s.sums
	c.mu.Lock()
	if r, ok := c.rec[p]; ok {
		c.mu.Unlock()
		return r, nil
	}
	pg, ag := c.gen[p], c.all
	c.mu.Unlock()
	c.misses.Add(1)
	d, err := s.detail(ctx, p)
	if err != nil {
		return PaperRecord{}, err
	}
	if d.Stage != "run" && d.Finalize == nil {
		c.mu.Lock()
		if c.gen[p] == pg && c.all == ag {
			if c.rec == nil {
				c.rec = map[string]PaperRecord{}
			}
			c.rec[p] = d.PaperRecord
		}
		c.mu.Unlock()
	}
	return d.PaperRecord, nil
}

// invalidateSummary drops one paper, or every paper when p is empty.
func (s *Server) invalidateSummary(p string) {
	c := &s.sums
	c.mu.Lock()
	defer c.mu.Unlock()
	if p == "" {
		clear(c.rec)
		c.all++
		return
	}
	delete(c.rec, p)
	if c.gen == nil {
		c.gen = map[string]uint64{}
	}
	c.gen[p]++
}

// publishSummary computes the paper's summary in the background and publishes
// one paper-summary event. It never runs in the caller: callers may hold the
// paper lock that detail takes.
func (s *Server) publishSummary(p string) {
	if s.cfg.Loop == nil {
		return
	}
	c := &s.sums
	c.mu.Lock()
	if c.closed || c.pending[p] {
		c.mu.Unlock()
		return
	}
	if c.pending == nil {
		c.pending = map[string]bool{}
	}
	c.pending[p] = true
	c.wg.Add(1)
	c.mu.Unlock()
	go func() {
		defer c.wg.Done()
		// Cleared before the computation, so a later change starts a new one.
		c.mu.Lock()
		delete(c.pending, p)
		c.mu.Unlock()
		ctx := context.Background()
		if ws := s.cfg.Workspace; ws != nil {
			entry, err := ws.Entry(ctx, p)
			if err != nil || !entry.Linked {
				return // gone or unlinked: the paper and trash events make clients refetch
			}
			s.profile.mu.RLock()
			active := s.profile.active
			s.profile.mu.RUnlock()
			if entry.Profile != active {
				return // notifications are profile-scoped
			}
		}
		rec, err := s.summary(ctx, p)
		if err != nil {
			log.Printf("paper summary %s: %v", p, err)
			return
		}
		b, err := json.Marshal(rec)
		if err != nil {
			log.Printf("paper summary %s: %v", p, err)
			return
		}
		select {
		case <-s.done:
		default:
			s.Publish("paper-summary", b)
		}
	}()
}

// closeSummaries stops new background work and waits for running work.
func (s *Server) closeSummaries() {
	s.sums.mu.Lock()
	s.sums.closed = true
	s.sums.mu.Unlock()
	s.sums.wg.Wait()
}
