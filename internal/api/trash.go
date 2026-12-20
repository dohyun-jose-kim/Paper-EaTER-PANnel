package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

// Deletion moves a paper or a run to the app trash after the user confirmed a
// dependency list (H-02). The confirmation carries the digest of that list.

type MoveRequest struct {
	Kind   string `json:"kind"` // "paper" or "run"
	Entry  string `json:"entry"`
	Run    string `json:"run,omitempty"`
	Digest string `json:"digest"`
}
type TrashList struct {
	Items         []workspace.TrashItem `json:"items"`
	Digest        string                `json:"digest"`
	RetentionDays int                   `json:"retentionDays"`
}
type itemRequest struct {
	ID string `json:"id"`
}
type emptyRequest struct {
	Digest    string `json:"digest"`
	Permanent bool   `json:"permanent"` // the user confirmed that this cannot be undone
}

func (s *Server) trashRoutes(m *http.ServeMux) {
	if s.cfg.Trash == nil || s.cfg.Loop == nil {
		return
	}
	s.registerRoutes(m, map[string]handler{
		"GET /api/trash/plan":   s.trashPlan,
		"POST /api/trash/move":  s.trashMove,
		"GET /api/trash":        s.trashList,
		"POST /api/trash/put":   s.trashPutBack,
		"POST /api/trash/empty": s.trashEmpty,
		"GET /api/consistency":  s.consistency,
	})
}

// hiddenRuns lists runs of one entry that are in the trash or were purged.
func (s *Server) hiddenRuns(p string) (map[string]bool, error) {
	if s.cfg.Trash == nil {
		return nil, nil
	}
	return s.cfg.Trash.HiddenRuns(context.Background(), p)
}

// previewHidden reports whether a change-set preview belongs to a hidden run.
func (s *Server) previewHidden(p, id string, hidden map[string]bool) bool {
	if len(hidden) == 0 {
		return false
	}
	b, err := s.previewFile(p, id)
	var pv struct{ Run string }
	return err == nil && json.Unmarshal(b, &pv) == nil && hidden[pv.Run]
}

func trashError(err error, entry, kind, run string) error {
	var refused workspace.Refused
	var changed workspace.Changed
	switch {
	case errors.As(err, &changed):
		q := url.Values{"kind": {kind}, "entry": {entry}, "run": {run}}
		return commandError{409, Conflict{Error: "list_changed", Digest: changed.Plan.Digest, Latest: "/api/trash/plan?" + q.Encode()}}
	case errors.As(err, &refused):
		return commandError{409, Conflict{Error: refused.Error()}}
	}
	return err
}

func (s *Server) trashPlan(_ http.ResponseWriter, r *http.Request) (any, error) {
	q := r.URL.Query()
	if !digestID(q.Get("entry")) {
		return nil, invalid("invalid paper")
	}
	unlock := s.cfg.Loop.Scheduler.LockPaper(q.Get("entry"))
	defer unlock()
	return s.cfg.Trash.Plan(r.Context(), requestOwner(r.Context()), q.Get("kind"), q.Get("entry"), q.Get("run"))
}

func (s *Server) trashMove(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in MoveRequest
	if e := decode(r, &in); e != nil {
		return nil, e
	}
	if !digestID(in.Entry) || in.Digest == "" {
		return nil, invalid("kind, entry and digest required")
	}
	// The paper lock keeps new approvals, responses and previews out while the files move.
	unlock := s.cfg.Loop.Scheduler.LockPaper(in.Entry)
	item, err := s.cfg.Trash.Move(r.Context(), requestOwner(r.Context()), in.Kind, in.Entry, in.Run, in.Digest)
	unlock()
	if err != nil {
		return nil, trashError(err, in.Entry, in.Kind, in.Run)
	}
	s.afterTrashChange(in.Entry, in.Run, in.Kind == "paper")
	return item, nil
}

// afterTrashChange refreshes derived state and tells open tabs.
func (s *Server) afterTrashChange(entry, run string, gone bool) {
	if gone {
		s.cfg.Loop.Scheduler.SetOpenItems(entry, 0)
	} else {
		s.refreshWaiting(entry)
	}
	s.notify("paper", entry, run)
	s.notify("run", entry, run)
	s.notify("review", entry, run)
	s.notify("trash", "", "")
}

func (s *Server) trashList(_ http.ResponseWriter, r *http.Request) (any, error) {
	items, err := s.cfg.Trash.List(r.Context(), requestOwner(r.Context()))
	if err != nil {
		return nil, err
	}
	return TrashList{items, workspace.ListDigest(items), int(s.cfg.Trash.Retention().Hours() / 24)}, nil
}

func (s *Server) trashPutBack(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in itemRequest
	if e := decode(r, &in); e != nil {
		return nil, e
	}
	profile := requestOwner(r.Context())
	items, err := s.cfg.Trash.List(r.Context(), profile)
	if err != nil {
		return nil, err
	}
	for _, it := range items {
		if it.ID != in.ID {
			continue
		}
		unlock := s.cfg.Loop.Scheduler.LockPaper(it.Entry)
		err := s.cfg.Trash.PutBack(r.Context(), profile, in.ID)
		unlock()
		if err != nil {
			return nil, trashError(err, it.Entry, it.Kind, it.Run)
		}
		s.afterTrashChange(it.Entry, it.Run, false)
		return struct{}{}, nil
	}
	return nil, os.ErrNotExist
}

func (s *Server) trashEmpty(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in emptyRequest
	if e := decode(r, &in); e != nil {
		return nil, e
	}
	if !in.Permanent {
		return nil, invalid("Confirm that emptying the trash is permanent.")
	}
	n, err := s.cfg.Trash.Empty(r.Context(), requestOwner(r.Context()), in.Digest)
	if err != nil {
		return nil, trashError(err, "", "", "")
	}
	s.notify("trash", "", "")
	return map[string]int{"purged": n}, nil
}

func (s *Server) consistency(_ http.ResponseWriter, r *http.Request) (any, error) {
	return s.cfg.Trash.Report(requestOwner(r.Context())), nil
}
