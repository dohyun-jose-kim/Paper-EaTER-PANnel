package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/lifecycle"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

func readInside(base, rel string) ([]byte, error) {
	root, e := os.OpenRoot(base)
	if e != nil {
		return nil, e
	}
	defer root.Close()
	return root.ReadFile(rel)
}
func (s *Server) profileActivity(m *http.ServeMux) {
	s.registerRoutes(m, map[string]handler{
		"GET /api/settings": func(_ http.ResponseWriter, r *http.Request) (any, error) {
			id := r.URL.Query().Get("from")
			if id == "" {
				id = requestOwner(r.Context())
			}
			return s.cfg.Workspace.Settings(r.Context(), id)
		},
		"GET /api/usage": func(_ http.ResponseWriter, r *http.Request) (any, error) {
			return s.cfg.Workspace.Usage(r.Context(), requestOwner(r.Context()), time.Now())
		},
		"POST /api/settings": func(_ http.ResponseWriter, r *http.Request) (any, error) {
			var cmd workspace.ChangeSettings
			if e := decode(r, &cmd); e != nil {
				return nil, e
			}
			e := s.cfg.Loop.Scheduler.UpdateSettings(r.Context(), requestOwner(r.Context()), cmd)
			if errors.Is(e, workspace.ErrSettings) {
				return nil, invalid(e.Error())
			}
			return struct{}{}, e
		},
		"POST /api/quota/attempt": func(_ http.ResponseWriter, r *http.Request) (any, error) {
			var in struct {
				CLI        string `json:"cli"`
				Generation string `json:"generation"`
				Call       string `json:"call"`
			}
			if e := decode(r, &in); e != nil {
				return nil, e
			}
			if e := s.cfg.Workspace.AuthorizeTrial(r.Context(), requestOwner(r.Context()), in.CLI, in.Generation, in.Call); e != nil {
				return nil, e
			}
			return struct{}{}, s.cfg.Loop.Scheduler.WakePending(r.Context())
		},
		"GET /api/papers/{id}/approvals": func(_ http.ResponseWriter, r *http.Request) (any, error) {
			id := r.PathValue("id")
			unlock := s.cfg.Loop.Scheduler.LockPaper(id)
			defer unlock()
			h, e := s.history(id)
			return h.accepted, e
		},
		"GET /api/attention": s.attention,
	})
}

type target struct {
	Profile string `json:"profile"`
	Paper   string `json:"paper,omitempty"`
	Count   int    `json:"count"`
}

func (s *Server) attention(_ http.ResponseWriter, r *http.Request) (any, error) {
	ctx := r.Context()
	active := requestOwner(ctx)
	out := []target{}
	if r.URL.Query().Get("kind") == "pauses" {
		list, e := s.cfg.Loop.Scheduler.Pauses(ctx)
		if e != nil {
			return nil, e
		}
		for _, p := range list {
			entry, _, e := s.location(p.Paper)
			if e != nil {
				return nil, e
			}
			id := ""
			if entry.Profile == active {
				id = entry.ID
			}
			out = append(out, target{entry.Profile, id, p.Calls})
		}
	} else {
		entries, e := s.cfg.Workspace.Entries(ctx, active, true)
		if e != nil {
			return nil, e
		}
		for _, p := range entries {
			if n := s.cfg.Loop.Scheduler.OpenItems(p.ID); n > 0 {
				out = append(out, target{active, p.ID, n})
			}
		}
	}
	return out, nil
}
func (s *Server) projected(ctx context.Context, st lifecycle.State) lifecycle.State {
	if s.cfg.Workspace == nil {
		st.Pipelines = s.pipelines(ctx, nil)
		return st
	}
	s.profile.mu.RLock()
	active := s.profile.active
	s.profile.mu.RUnlock()
	st.NeedsQuitChoice = st.Phase == "waiting" || st.Phase == "processing"
	st.Current = ""
	st.CallElapsedS = 0
	st.LongCall = false
	st.ReviewsWaiting = 0
	st.CallsWaiting = 0
	st.Done = 0
	st.Planned = 0
	st.Pipelines = 0
	if active != "" {
		entries, e := s.cfg.Workspace.Entries(ctx, active, true)
		if e == nil {
			ids := map[string]bool{}
			for _, e := range entries {
				ids[e.ID] = true
				st.ReviewsWaiting += s.cfg.Loop.Scheduler.OpenItems(e.ID)
			}
			st.Pipelines = s.pipelines(ctx, ids)
			st.Current, st.CallElapsedS = s.cfg.Loop.Scheduler.CurrentFor(ids)
			st.LongCall = st.Current != "" && st.CallElapsedS >= lifecycle.LongCallThreshold.Seconds()
			_ = s.cfg.Workspace.DB.Reader().QueryRowContext(ctx, `SELECT count(*),count(*) FILTER(WHERE j.observation!='' OR j.state='cancelled'),count(*) FILTER(WHERE j.review_waiting=1) FROM jobs j JOIN approved_plans p ON p.run_id=j.run_id JOIN library_entries e ON e.profile=? AND (p.plan_path LIKE 'profiles/'||e.profile||'/papers/'||e.id||'/%' OR p.plan_path LIKE e.id||'/%')`, active).Scan(&st.Planned, &st.Done, &st.CallsWaiting)
		}
	}
	if st.Phase == "waiting" && st.ReviewsWaiting == 0 && st.CallsPaused == 0 && st.CallsWaiting == 0 && st.Done == st.Planned {
		st.Phase = "idle"
	}
	if st.Planned == 0 {
		st.ElapsedS = 0
	}
	return st
}
func (s *Server) currentBatch() string {
	s.profile.batchMu.Lock()
	defer s.profile.batchMu.Unlock()
	if b := s.profile.batch; b != nil {
		return b.ID
	}
	return ""
}
func (s *Server) discardForQuit(id string) error {
	s.profile.batchMu.Lock()
	defer s.profile.batchMu.Unlock()
	if b := s.profile.batch; b != nil {
		if id != b.ID {
			return workspace.ErrStale
		}
		if err := s.cfg.Workspace.DiscardStaging(context.Background(), b.dir, s.cfg.Root); err != nil {
			return err
		}
		s.profile.batch = nil
		s.Publish("batch-discarded", json.RawMessage("{}"))
	}
	return nil
}
func (s *Server) previewFile(p, id string) ([]byte, error) {
	e, base, err := s.location(p)
	if err != nil {
		return nil, err
	}
	return readInside(base, filepath.Join(e.Directory(), "review", "previews", id+".json"))
}

// pipelines counts the runs that have not finished. A nil set counts all
// runs. A run waiting for a limit or a CLI change decision still counts.
func (s *Server) pipelines(ctx context.Context, papers map[string]bool) int {
	if s.cfg.Loop == nil {
		return 0
	}
	runs, err := s.cfg.Loop.Scheduler.RunSummaries(ctx)
	if err != nil {
		return 0
	}
	n := 0
	for _, r := range runs {
		if (r.Active || r.Waiting) && (papers == nil || papers[r.Paper]) {
			n++
		}
	}
	return n
}
