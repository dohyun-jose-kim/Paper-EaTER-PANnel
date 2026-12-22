package api

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

// Alert kinds (issue 41). macOS shows these four. A successful run end and
// "review needed" are one alert: AlertReview.
const (
	AlertImport = "import" // an import batch was registered
	AlertFailed = "failed" // a run finished without a usable result
	AlertReview = "review" // results of an import batch wait for review
	AlertChange = "change" // calls are paused after a CLI change
)

// Alert is one reason to notify the user. The set of alerts is derived from
// backend state. It is never an event log, so a reconnect cannot replay it.
//
// IDs: "batch:<batch>:import", "batch:<batch>:review", "<run>:failed" and
// "<run>:change". <batch> is the entry ID for a paper without an import batch.
type Alert struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	// Own is true when the paper belongs to the selected profile. Only then
	// the alert names the paper. The launcher panel shows counts for other
	// profiles only, and so do these alerts.
	Own   bool   `json:"own"`
	Paper string `json:"paper,omitempty"`
	Title string `json:"title,omitempty"`
	// Count is k for review, the papers for import and the paused calls for
	// change. Total is n, the papers of the import batch (review, import).
	//
	// For review, n counts the linked papers (role main) of the batch and k
	// those whose latest run is finished, has a usable result and waits for
	// review. For import, Count and Total are the linked entries, supplements
	// included. A running, held, interrupted or failed
	// latest run does not count, even if an earlier run still waits. The
	// review alert goes when k is 0.
	Count int `json:"count,omitempty"`
	Total int `json:"total,omitempty"`
	// Waiting lists the papers that Count counts. Only an own review alert has
	// it. The launcher's native window lists these papers.
	Waiting []string `json:"waiting,omitempty"`
}

type alertState struct {
	mu sync.Mutex
	// refresh orders refreshAlerts calls, so an older snapshot is never
	// published after a newer one.
	refresh sync.Mutex
	// imports holds the batches registered in this session whose first run
	// has not started. The value is the set of runs that existed at
	// registration. It is memory only: an old import is never announced again.
	imports map[string]map[string]bool
	last    []byte
}

// announceImport starts the "import finished" alert of a registered batch.
// The alert goes when a run of one of its papers starts.
func (s *Server) announceImport(ctx context.Context, batch string) {
	if s.cfg.Loop == nil {
		return
	}
	runs, err := s.cfg.Loop.Scheduler.RunSummaries(ctx)
	if err != nil {
		log.Printf("alerts: %v", err)
		return
	}
	before := map[string]bool{}
	for _, r := range runs {
		before[r.Run] = true
	}
	s.alerts.mu.Lock()
	if s.alerts.imports == nil {
		s.alerts.imports = map[string]map[string]bool{}
	}
	s.alerts.imports[batch] = before
	s.alerts.mu.Unlock()
	s.refreshAlerts()
}

func (s *Server) alertRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/alerts", s.guard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		list, err := s.currentAlerts(r.Context())
		if err != nil {
			log.Printf("alerts: %v", err)
			http.Error(w, "alerts unavailable", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, list)
	})))
}

// currentAlerts derives the alerts from run state.
func (s *Server) currentAlerts(ctx context.Context) ([]Alert, error) {
	out := []Alert{}
	if s.cfg.Workspace == nil || s.cfg.Loop == nil {
		return out, nil
	}
	sched := s.cfg.Loop.Scheduler
	runs, err := sched.RunSummaries(ctx)
	if err != nil {
		return nil, err
	}
	pauses, err := sched.Pauses(ctx)
	if err != nil {
		return nil, err
	}
	// Unlinked entries left the library. They do not count.
	entries, err := s.cfg.Workspace.Entries(ctx, "", false)
	if err != nil {
		return nil, err
	}
	batches, err := s.cfg.Workspace.ImportBatches(ctx)
	if err != nil {
		return nil, err
	}
	s.profile.mu.RLock()
	active := s.profile.active
	s.profile.mu.RUnlock()
	add := func(a Alert, e workspace.Entry, name bool) {
		a.Own = active != "" && e.Profile == active
		if a.Own && name {
			a.Paper, a.Title = e.ID, s.paperTitle(ctx, e)
		}
		if !a.Own {
			a.Waiting = nil
		}
		out = append(out, a)
	}
	addRun := func(run, kind, paper string, count int) {
		e, err := s.cfg.Workspace.Entry(ctx, paper)
		if err != nil {
			return // a removed paper has nothing to announce
		}
		add(Alert{ID: run + ":" + kind, Kind: kind, Count: count}, e, true)
	}

	latest := map[string]scheduler.RunSummary{} // runs are in approval order
	for _, r := range runs {
		latest[r.Paper] = r
		if classifyRun(r, sched.OpenItems(r.Paper)) == AlertFailed {
			addRun(r.Run, AlertFailed, r.Paper, 0)
		}
	}

	type batch struct {
		// n counts the papers (role main) of the batch and k those of them
		// that wait for review. files counts every registered entry,
		// supplements included, for the import alert (LLM-Confirmed).
		k, n, files int
		first       workspace.Entry // names the profile
		waiting     workspace.Entry // the first paper that waits for review
		papers      []string        // the k papers
		runs        []string
	}
	groups := map[string]*batch{}
	for _, e := range entries {
		key := batches[e.ID]
		if key == "" {
			key = e.ID
		}
		g := groups[key]
		if g == nil {
			g = &batch{first: e}
			groups[key] = g
		}
		g.files++
		if e.Role == "supplement" {
			continue
		}
		g.n++
		r, ok := latest[e.ID]
		if !ok {
			continue
		}
		g.runs = append(g.runs, r.Run)
		if classifyRun(r, sched.OpenItems(e.ID)) == AlertReview {
			if g.k == 0 {
				g.waiting = e
			}
			g.k++
			g.papers = append(g.papers, e.ID)
		}
	}
	for key, g := range groups {
		if g.k > 0 {
			add(Alert{ID: "batch:" + key + ":" + AlertReview, Kind: AlertReview, Count: g.k, Total: g.n, Waiting: g.papers}, g.waiting, true)
		}
	}
	s.alerts.mu.Lock()
	for key, before := range s.alerts.imports {
		g := groups[key]
		if g == nil {
			// Not visible in this snapshot (registered after the read, or all
			// entries in the trash). Keep it without announcing it.
			continue
		}
		// The latest run of a paper is enough: a new run is always the latest.
		// A batch of supplements only has no run of its own and is not announced.
		if g.n == 0 || slices.ContainsFunc(g.runs, func(run string) bool { return !before[run] }) {
			delete(s.alerts.imports, key)
			continue
		}
		add(Alert{ID: "batch:" + key + ":" + AlertImport, Kind: AlertImport, Count: g.files, Total: g.files}, g.first, false)
	}
	s.alerts.mu.Unlock()

	byRun := map[string]int{}
	paper := map[string]string{}
	for _, p := range pauses {
		byRun[p.Run] += p.Calls
		paper[p.Run] = p.Paper
	}
	for run, n := range byRun {
		addRun(run, AlertChange, paper[run], n)
	}
	slices.SortFunc(out, func(a, b Alert) int { return strings.Compare(a.ID, b.ID) })
	return out, nil
}

// classifyRun names what a run asks of the user, or "" for nothing. A run is
// one pipeline. AlertReview marks the paper for the k of its batch.
func classifyRun(r scheduler.RunSummary, openItems int) string {
	switch {
	case !r.Finished():
	case r.Usable > 0:
		// The review count of the paper is set after the commit. Until then
		// the run is unsettled and announces nothing. A run of an earlier
		// session still waits for the user; the launcher does not post the
		// first set after launch.
		if r.ReviewWaiting > 0 && openItems > 0 {
			return AlertReview
		}
	case r.ThisSession && r.Failed > 0 && r.Cancelled == 0:
		// Old errors are not announced again.
		return AlertFailed
	}
	return ""
}

func (s *Server) paperTitle(ctx context.Context, e workspace.Entry) string {
	meta, err := s.cfg.Workspace.Metadata(ctx, e.Paper, e.Profile)
	if err == nil && strings.TrimSpace(meta.Title.Value) != "" {
		return strings.TrimSpace(meta.Title.Value)
	}
	var name string
	err = s.cfg.Workspace.DB.Reader().QueryRowContext(ctx, "SELECT name FROM profile_filenames WHERE profile=? AND source=?", e.Profile, e.Source).Scan(&name)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return ""
	}
	return strings.TrimSuffix(name, filepath.Ext(name))
}

// refreshAlerts publishes the full alert set when it changed.
func (s *Server) refreshAlerts() {
	s.alerts.refresh.Lock()
	defer s.alerts.refresh.Unlock()
	list, err := s.currentAlerts(context.Background())
	if err != nil {
		log.Printf("alerts: %v", err)
		return
	}
	data, _ := json.Marshal(list)
	s.alerts.mu.Lock()
	same := bytes.Equal(data, s.alerts.last)
	s.alerts.last = data
	s.alerts.mu.Unlock()
	if !same {
		s.Publish("alerts", data)
	}
}
