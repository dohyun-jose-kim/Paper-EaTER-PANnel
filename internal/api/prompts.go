package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/protocol"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

// replaceWarning is shown on Plan approval for a replacement prompt.
const replaceWarning = "This prompt replaces the standard prompt. The output format may break. The result is still checked for omitted text."

type PromptList struct {
	Base    PromptBase              `json:"base"`
	Prompts []workspace.NamedPrompt `json:"prompts"`
}
type PromptBase struct {
	Version string `json:"version"`
	Text    string `json:"text"`
}

func (s *Server) promptRoutes(m *http.ServeMux) {
	if s.cfg.Workspace == nil {
		return
	}
	s.registerRoutes(m, map[string]handler{
		"GET /api/prompts":         s.listPrompts,
		"POST /api/prompts":        s.savePrompt,
		"POST /api/prompts/rename": s.renamePrompt,
		"POST /api/prompts/hide":   s.hidePrompt,
	})
}

func (s *Server) listPrompts(_ http.ResponseWriter, r *http.Request) (any, error) {
	list, err := s.cfg.Workspace.Prompts(r.Context(), requestOwner(r.Context()), r.URL.Query().Get("hidden") == "1")
	if err != nil {
		return nil, err
	}
	return PromptList{PromptBase{protocol.PromptVersion, protocol.Base()}, list}, nil
}

func promptError(err error) error {
	switch {
	case errors.Is(err, workspace.ErrPromptExists):
		return commandError{409, Conflict{Error: err.Error()}}
	case errors.Is(err, workspace.ErrPromptName):
		return invalid(err.Error())
	case errors.Is(err, workspace.ErrNoPrompt):
		return commandError{404, Conflict{Error: err.Error()}}
	}
	return err
}

func (s *Server) savePrompt(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in struct {
		Name string `json:"name"`
		Mode string `json:"mode"`
		Text string `json:"text"`
	}
	if e := decode(r, &in); e != nil {
		return nil, e
	}
	if e := (protocol.Custom{Mode: in.Mode, Text: in.Text}).Validate(); e != nil {
		return nil, invalid(e.Error())
	}
	p, err := s.cfg.Workspace.SavePrompt(r.Context(), requestOwner(r.Context()), in.Name, in.Mode, in.Text, protocol.PromptVersion)
	if err != nil {
		return nil, promptError(err)
	}
	return p, nil
}

func (s *Server) renamePrompt(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if e := decode(r, &in); e != nil {
		return nil, e
	}
	p, err := s.cfg.Workspace.RenamePrompt(r.Context(), requestOwner(r.Context()), in.ID, in.Name)
	if err != nil {
		return nil, promptError(err)
	}
	return p, nil
}

func (s *Server) hidePrompt(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in struct {
		ID     string `json:"id"`
		Hidden bool   `json:"hidden"`
	}
	if e := decode(r, &in); e != nil {
		return nil, e
	}
	p, err := s.cfg.Workspace.HidePrompt(r.Context(), requestOwner(r.Context()), in.ID, in.Hidden)
	if err != nil {
		return nil, promptError(err)
	}
	return p, nil
}

// resolvePrompt turns the request's prompt choice into a protocol.Custom.
// A saved prompt must belong to the active profile and be visible.
func (s *Server) resolvePrompt(ctx context.Context, in *PromptChoice) (*protocol.Custom, error) {
	if in == nil {
		return nil, nil
	}
	if in.Saved != "" {
		if in.Mode != "" || in.Text != "" {
			return nil, invalid("choose a saved prompt or enter a prompt, not both")
		}
		if s.cfg.Workspace == nil {
			return nil, invalid("saved prompts need a workspace")
		}
		p, err := s.cfg.Workspace.Prompt(ctx, requestOwner(ctx), in.Saved)
		if errors.Is(err, workspace.ErrNoPrompt) || err == nil && p.Hidden {
			return nil, invalid("unknown prompt")
		}
		if err != nil {
			return nil, err
		}
		return &protocol.Custom{Mode: p.Mode, Text: p.Text, Name: p.Name}, nil
	}
	c := &protocol.Custom{Mode: in.Mode, Text: in.Text}
	if err := c.Validate(); err != nil {
		return nil, invalid(err.Error())
	}
	return c, nil
}
