package api

import (
	"errors"
	"net/http"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/appsettings"
)

// AppSettings is the wire form of the app-wide settings.
type AppSettings struct {
	Concurrency    int `json:"concurrency"`
	MaxConcurrency int `json:"maxConcurrency"`
	// Problem is set when settings.json is broken. The values are then the defaults.
	Problem string `json:"problem,omitempty"`
}

func (s *Server) appSettings() AppSettings {
	out := AppSettings{Concurrency: s.cfg.Settings.Get().Concurrency, MaxConcurrency: appsettings.MaxConcurrency}
	if err := s.cfg.Settings.Problem(); err != nil {
		out.Problem = err.Error()
	}
	return out
}

func (s *Server) appSettingsRoutes(m *http.ServeMux) {
	if s.cfg.Settings == nil {
		return
	}
	s.registerRoutes(m, map[string]handler{
		"GET /api/app-settings": func(http.ResponseWriter, *http.Request) (any, error) { return s.appSettings(), nil },
		"POST /api/app-settings": func(_ http.ResponseWriter, r *http.Request) (any, error) {
			var in struct {
				Concurrency int `json:"concurrency"`
			}
			if e := decode(r, &in); e != nil {
				return nil, e
			}
			v := s.cfg.Settings.Get()
			v.Concurrency = in.Concurrency
			if e := s.cfg.Settings.Set(v); e != nil {
				if errors.Is(e, appsettings.ErrInvalid) || errors.Is(e, appsettings.ErrBroken) {
					return nil, invalid(e.Error())
				}
				return nil, e
			}
			// Apply at once. A lower value limits new calls and cancels none.
			if s.cfg.Loop != nil {
				if e := s.cfg.Loop.Scheduler.SetConcurrency(in.Concurrency); e != nil {
					return nil, e
				}
			}
			return s.appSettings(), nil
		},
	})
}
