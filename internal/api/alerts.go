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

// Alert kinds. A run is one pipeline. A run whose result waits for review
// is "review" only, not also "complete" (issue 41).
const (
	AlertReview   = "review"   // a finished result waits for the user's review
	AlertChange   = "change"   // a CLI change waits for the user's decision
	AlertComplete = "complete" // the pipeline finished with a usable result
	AlertFailed   = "failed"   // the pipeline finished without a usable result
)

// Alert is one reason to notify the user. The set of alerts is derived from
// backend state. It is never an event log, so a reconnect cannot replay it.
// The ID is stable for one run and kind.
type Alert struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	// Own is true when the paper belongs to the selected profile. Only then
	// the alert names the paper. The launcher panel shows counts for other
	// profiles only, and so do these alerts.
	Own   bool   `json:"own"`
	Paper string `json:"paper,omitempty"`
	Title string `json:"title,omitempty"`
	Count int    `json:"count,omitempty"`
}

type alertState struct {
	mu       sync.Mutex
	reviewed map[string]bool // runs that had a review alert in this session
	last     []byte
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
	s.profile.mu.RLock()
	active := s.profile.active
	s.profile.mu.RUnlock()
	s.alerts.mu.Lock()
	defer s.alerts.mu.Unlock()
	if s.alerts.reviewed == nil {
		s.alerts.reviewed = map[string]bool{}
	}
	add := func(id, kind, paper string, count int) {
		e, err := s.cfg.Workspace.Entry(ctx, paper)
		if err != nil {
			return // a removed paper has nothing to announce
		}
		a := Alert{ID: id, Kind: kind, Own: active != "" && e.Profile == active, Count: count}
		if a.Own {
			a.Paper, a.Title = paper, s.paperTitle(ctx, e)
		}
		out = append(out, a)
	}
	for _, r := range runs {
		kind := classifyRun(r, sched.OpenItems(r.Paper), s.alerts.reviewed)
		if kind == "" {
			continue
		}
		n := 0
		if kind == AlertReview {
			n = sched.OpenItems(r.Paper)
		}
		add(r.Run+":"+kind, kind, r.Paper, n)
	}
	byRun := map[string]int{}
	paper := map[string]string{}
	for _, p := range pauses {
		byRun[p.Run] += p.Calls
		paper[p.Run] = p.Paper
	}
	for run, n := range byRun {
		add(run+":"+AlertChange, AlertChange, paper[run], n)
	}
	slices.SortFunc(out, func(a, b Alert) int { return strings.Compare(a.ID, b.ID) })
	return out, nil
}

// classifyRun names the alert of a run, or "" for none. A run is one
// pipeline. reviewed holds the runs that had a review alert in this session:
// it keeps a resolved review from turning into a completion alert.
func classifyRun(r scheduler.RunSummary, openItems int, reviewed map[string]bool) string {
	if !r.Finished() {
		return ""
	}
	switch {
	case r.Usable > 0 && r.ReviewWaiting > 0:
		// The review count of the paper is set after the commit. Until then
		// the run is unsettled and announces nothing.
		if openItems > 0 {
			reviewed[r.Run] = true
			return AlertReview
		}
	case !r.ThisSession:
		// Old results do not announce completion again.
	case r.Usable > 0 && !reviewed[r.Run]:
		return AlertComplete
	case r.Usable == 0 && r.Failed > 0 && r.Cancelled == 0:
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
