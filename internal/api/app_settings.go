package api

import (
	"errors"
	"fmt"
	"net/http"
	"sync"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/appsettings"
)

// appSettingsWrite orders each save with its scheduler change, so that two
// concurrent POSTs cannot leave the scheduler on the older value.
var appSettingsWrite sync.Mutex

// AppSettings is the wire form of the app-wide settings.
type AppSettings struct {
	Concurrency           int `json:"concurrency"`
	MaxConcurrency        int `json:"maxConcurrency"`
	TrashRetentionDays    int `json:"trashRetentionDays"`
	MaxTrashRetentionDays int `json:"maxTrashRetentionDays"`
	// Problem is set when settings.json is broken. The values are then the defaults.
	Problem string `json:"problem,omitempty"`
}

func (s *Server) appSettings() AppSettings {
	v := s.cfg.Settings.Get()
	out := AppSettings{
		Concurrency: v.Concurrency, MaxConcurrency: appsettings.MaxConcurrency,
		TrashRetentionDays: v.TrashRetentionDays, MaxTrashRetentionDays: appsettings.MaxTrashRetentionDays,
	}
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
			// An absent field keeps its value.
			var in struct {
				Concurrency        *int `json:"concurrency"`
				TrashRetentionDays *int `json:"trashRetentionDays"`
			}
			if e := decode(r, &in); e != nil {
				return nil, e
			}
			// A new period must be in range. Only an untouched earlier value may be over it.
			if d := in.TrashRetentionDays; d != nil && (*d < appsettings.MinTrashRetentionDays || *d > appsettings.MaxTrashRetentionDays) {
				return nil, invalid(fmt.Sprintf("trashRetentionDays must be %d to %d", appsettings.MinTrashRetentionDays, appsettings.MaxTrashRetentionDays))
			}
			appSettingsWrite.Lock()
			defer appSettingsWrite.Unlock()
			v, e := s.cfg.Settings.Update(func(v *appsettings.Values) {
				if in.Concurrency != nil {
					v.Concurrency = *in.Concurrency
				}
				if in.TrashRetentionDays != nil {
					v.TrashRetentionDays = *in.TrashRetentionDays
				}
			})
			if e != nil {
				if errors.Is(e, appsettings.ErrInvalid) || errors.Is(e, appsettings.ErrBroken) {
					return nil, invalid(e.Error())
				}
				return nil, e
			}
			// Apply at once. A lower value limits new calls and cancels none.
			if in.Concurrency != nil && s.cfg.Loop != nil {
				if e := s.cfg.Loop.Scheduler.SetConcurrency(v.Concurrency); e != nil {
					return nil, e
				}
			}
			// The trash list shows the period and the deletion dates.
			if in.TrashRetentionDays != nil {
				s.notify("trash", "", "")
			}
			return s.appSettings(), nil
		},
	})
}
