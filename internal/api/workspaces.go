package api

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/benchmark"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

type profileState struct {
	mu      sync.RWMutex
	active  string
	scope   string
	batchMu sync.Mutex
	batch   *importBatch
}
type scopeKey struct{}

func requestOwner(ctx context.Context) string { p, _ := ctx.Value(scopeKey{}).(string); return p }

type profileSelection struct {
	Enabled  bool                `json:"enabled"`
	Profiles []workspace.Profile `json:"profiles"`
	Active   string              `json:"active"`
	Scope    string              `json:"scope"`
}

func (s *Server) choices(ctx context.Context) (profileSelection, error) {
	out := profileSelection{Enabled: s.cfg.Workspace != nil, Active: s.profile.active, Scope: s.profile.scope}
	if !out.Enabled {
		return out, nil
	}
	p, err := s.cfg.Workspace.Profiles(ctx)
	out.Profiles = p
	return out, err
}

func (s *Server) profileRoutes(m *http.ServeMux) {
	s.registerRoutes(m, map[string]handler{
		"GET /api/profiles": func(_ http.ResponseWriter, r *http.Request) (any, error) {
			s.profile.mu.RLock()
			defer s.profile.mu.RUnlock()
			return s.choices(r.Context())
		},
		"GET /api/profiles/settings": func(_ http.ResponseWriter, r *http.Request) (any, error) {
			if s.cfg.Workspace == nil {
				return nil, os.ErrNotExist
			}
			id := r.URL.Query().Get("from")
			if id == "" {
				return workspace.Defaults(), nil
			}
			return s.cfg.Workspace.Settings(r.Context(), id)
		},
		"POST /api/profiles": s.chooseProfile,
	})
}
func (s *Server) chooseProfile(_ http.ResponseWriter, r *http.Request) (any, error) {
	if s.cfg.Workspace == nil {
		return nil, os.ErrNotExist
	}
	var in struct {
		ID       string              `json:"id"`
		Name     string              `json:"name"`
		CopyFrom string              `json:"copyFrom"` // record of the source; content comes from Settings
		Scope    string              `json:"scope"`
		Settings *workspace.Settings `json:"settings,omitempty"` // the setup the user saw
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	s.profile.mu.Lock()
	defer s.profile.mu.Unlock()
	if in.Scope != s.profile.scope {
		return nil, commandError{409, Conflict{Error: "profile selection changed"}}
	}
	if s.currentBatch() != "" {
		return nil, commandError{409, Conflict{Error: "Register or discard the open batch first."}}
	}
	if in.Name != "" {
		if in.CopyFrom != "" && in.Settings == nil {
			return nil, invalid("Send the displayed settings to create a copied profile.")
		}
		cfg := workspace.Defaults()
		if in.Settings != nil {
			cfg = *in.Settings
		}
		p, err := s.cfg.Workspace.CreateWithSettings(r.Context(), in.Name, cfg)
		if err != nil {
			return nil, invalid("Could not create this profile. Check the name and settings source.")
		}
		in.ID = p.ID
	}
	if _, err := s.cfg.Workspace.Settings(r.Context(), in.ID); err != nil {
		return nil, invalid("Unknown profile.")
	}
	s.profile.active, s.profile.scope = in.ID, randHex(16)
	s.Publish("profile", json.RawMessage("{}"))
	if s.cfg.Lifecycle != nil {
		s.Publish("lifecycle", json.RawMessage("{}"))
	}
	return s.choices(r.Context())
}

func (s *Server) scopedRoute(pattern string, r *http.Request, f handler, w http.ResponseWriter) (any, error) {
	if s.cfg.Workspace == nil || (strings.HasSuffix(pattern, " /api/profiles") || pattern == "GET /api/profiles/settings") || strings.Contains(pattern, "/api/notices") {
		return f(w, r)
	}
	s.profile.mu.RLock()
	defer s.profile.mu.RUnlock()
	if s.profile.active == "" || r.Header.Get("X-Profile-Scope") != s.profile.scope {
		return nil, commandError{409, Conflict{Error: "Choose the current profile again."}}
	}
	ctx := context.WithValue(r.Context(), scopeKey{}, s.profile.active)
	if err := s.checkCommandOwner(ctx, pattern, r); err != nil {
		return nil, err
	}
	return f(w, r.WithContext(ctx))
}

func (s *Server) checkCommandOwner(ctx context.Context, pattern string, r *http.Request) error {
	var entry string
	switch pattern {
	case "GET /api/papers/{id}", "GET /api/papers/{id}/approvals":
		entry = r.PathValue("id")
	case "GET /api/review", "GET /api/result", "GET /api/result/image", "GET /api/name", "GET /api/export":
		entry = r.URL.Query().Get("paper")
	case "POST /api/plans/{runId}/approve":
		id, err := owner(r.PathValue("runId"))
		if err != nil {
			return err
		}
		entry = id
	case "POST /api/plans", "POST /api/review/responses", "POST /api/changeset/preview", "POST /api/changeset/confirm", "POST /api/result/continue", "POST /api/result/revision", "POST /api/name/check", "POST /api/name", "POST /api/export":
		b, err := io.ReadAll(r.Body)
		if err != nil {
			return err
		}
		r.Body = io.NopCloser(bytes.NewReader(b))
		var cmd struct{ Paper, PreviewID string }
		if json.Unmarshal(b, &cmd) != nil {
			return invalid("invalid command")
		}
		entry = cmd.Paper
		if pattern == "POST /api/changeset/confirm" {
			entry, err = owner(cmd.PreviewID)
			if err != nil {
				return err
			}
		}
	default:
		return nil
	}
	e, err := s.cfg.Workspace.Entry(ctx, entry)
	if err != nil || e.Profile != requestOwner(ctx) {
		return os.ErrNotExist
	}
	return nil
}

// A legacy entry keeps its signed paths. New plans store a generation-relative private path.
func (s *Server) location(p string) (workspace.Entry, string, error) {
	if !digestID(p) {
		return workspace.Entry{}, "", invalid("invalid paper")
	}
	if s.cfg.Workspace == nil {
		return workspace.Entry{ID: p, Source: p, Paper: p, Legacy: true}, s.cfg.Root, nil
	}
	e, err := s.cfg.Workspace.Entry(context.Background(), p)
	if errors.Is(err, sql.ErrNoRows) {
		err = os.ErrNotExist
	}
	if e.Legacy {
		return e, s.cfg.Root, err
	}
	return e, s.cfg.Workspace.Root, err
}

func (s *Server) workspaceBenchmarks(ctx context.Context) ([]benchmark.Record, error) {
	if s.cfg.Workspace == nil {
		return s.cfg.Benchmark(ctx)
	}
	es, err := s.cfg.Workspace.Entries(ctx, requestOwner(ctx), true)
	if err != nil {
		return nil, err
	}
	var runs []scheduler.RunResults
	for _, e := range es {
		r, err := s.cfg.Loop.Scheduler.Results(ctx, e.ID)
		if err != nil {
			return nil, err
		}
		runs = append(runs, r...)
	}
	return benchmark.Aggregate(runs, s.cfg.Reference)
}

func (s *Server) privateFile(r *http.Request, rel string) (*os.File, error) {
	s.profile.mu.RLock()
	defer s.profile.mu.RUnlock()
	if s.profile.active == "" || r.Header.Get("X-Profile-Scope") != s.profile.scope {
		return nil, os.ErrNotExist
	}
	id, rest, _ := strings.Cut(rel, "/")
	e, _, err := s.location(id)
	if err != nil || e.Profile != s.profile.active {
		return nil, os.ErrNotExist
	}
	if rest == "source.pdf" {
		return s.root.Open(filepath.Join(e.Source, rest))
	}
	return nil, os.ErrNotExist
}
