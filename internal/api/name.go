package api

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/naming"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/exportfs"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/resultfs"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

// nameMu serializes name collision checks together with ApproveName inserts
// across papers, because two papers hold different paper locks.
var nameMu sync.Mutex

func (s *Server) nameRoutes(m *http.ServeMux) {
	if s.cfg.Workspace == nil {
		return
	}
	s.registerRoutes(m, map[string]handler{
		"GET /api/name":        s.getName,
		"POST /api/name/check": s.checkName,
		"POST /api/name":       s.saveName,
	})
}

func (s *Server) exportsDir() string { return exportfs.Dir(s.cfg.Workspace.Root) }

// proposeName builds a NameProposal from typed fields, else the latest approved
// name, else user bibliography corrections over naming.FromMarkdown.
func (s *Server) proposeName(ctx context.Context, entry workspace.Entry, markdown string, typed *NameInput) (NameProposal, error) {
	latest, err := s.cfg.Workspace.Name(ctx, entry.ID)
	hasLatest := err == nil
	if err != nil && !errors.Is(err, workspace.ErrNoName) {
		return NameProposal{}, err
	}
	expected := ""
	var base naming.Fields
	if hasLatest {
		expected = latest.Revision
		base = latest.Fields
	} else {
		journals, err := naming.Journals()
		if err != nil {
			return NameProposal{}, err
		}
		base, _ = naming.FromMarkdown(markdown, journals)
		meta, err := s.cfg.Workspace.Metadata(ctx, entry.Paper, entry.Profile)
		if err != nil {
			return NameProposal{}, err
		}
		if isUserBibliography(meta.Title) {
			orig := base.Title.Original
			if orig == "" && base.Title.Origin == naming.OriginSource && base.Title.Value != meta.Title.Value {
				orig = base.Title.Value
			}
			base.Title = naming.Field{Value: meta.Title.Value, Origin: naming.OriginUser, Original: orig}
		}
		if isUserBibliography(meta.Journal) {
			val := meta.Journal.Value
			orig := base.Journal.Original
			if orig == "" && base.Journal.Origin == naming.OriginSource && base.Journal.Value != val {
				orig = base.Journal.Value
			}
			if abbr, ok := journals[val]; ok && abbr != "" {
				orig = val
				val = abbr
			}
			base.Journal = naming.Field{Value: val, Origin: naming.OriginUser, Original: orig}
		}
	}
	fields := base
	if typed != nil {
		fields.Year = applyTypedField(base.Year, typed.Year)
		fields.Journal = applyTypedField(base.Journal, typed.Journal)
		fields.ShortName = applyTypedField(base.ShortName, typed.ShortName)
		fields.Title = applyTypedField(base.Title, typed.Title)
		fields.OtherDetails = applyTypedField(base.OtherDetails, typed.OtherDetails)
	}
	missing := missingNameFields(fields)
	exportsDir := s.exportsDir()
	short, shortenErr := naming.Shorten(fields, exportsDir)
	if shortenErr == nil {
		fields = short.Fields
	}
	originalTitle := ""
	if short.Changed {
		originalTitle = short.OriginalTitle
	}
	stem, changes := naming.Build(fields)
	latestNames, err := s.cfg.Workspace.LatestNames(ctx)
	if err != nil {
		return NameProposal{}, err
	}
	taken := map[string]bool{}
	for id, name := range latestNames {
		if id != entry.ID {
			taken[naming.Key(name)] = true
		}
	}
	isTaken := func(cand string) bool { return taken[naming.Key(cand)] }
	// A name that another paper has needs room for -v<n>.
	if shortenErr == nil && isTaken(stem) {
		again, err := naming.ShortenVersioned(fields, exportsDir)
		if err == nil && again.Changed {
			fields, originalTitle = again.Fields, again.OriginalTitle
			stem, changes = naming.Build(fields)
		}
	}
	if changes == nil {
		changes = []naming.Change{}
	}
	displayName, availErr := naming.Available(stem, isTaken)
	if availErr != nil {
		displayName = stem
	}
	problem := ""
	if vErr := naming.Validate(displayName, exportsDir); vErr != nil {
		problem = vErr.Error()
	} else if shortenErr != nil {
		problem = shortenErr.Error()
	} else if availErr != nil {
		problem = availErr.Error()
	}
	return NameProposal{
		Fields:        fields,
		DisplayName:   displayName,
		Changes:       changes,
		Missing:       missing,
		Problem:       problem,
		OriginalTitle: originalTitle,
		Expected:      expected,
	}, nil
}

func isUserBibliography(f workspace.Field) bool {
	return f.Value != "" && (f.Source == "Global" || f.Source == "This profile only")
}

func applyTypedField(base naming.Field, val string) naming.Field {
	val = strings.TrimSpace(val)
	if val == base.Value {
		return base
	}
	orig := base.Original
	if orig == "" && base.Origin == naming.OriginSource && base.Value != "" {
		orig = base.Value
	}
	return naming.Field{Value: val, Origin: naming.OriginUser, Original: orig}
}

func missingNameFields(f naming.Fields) []string {
	out := []string{}
	if f.Year.Value == "" || f.Year.Value == "unknown-year" {
		out = append(out, naming.FieldYear)
	}
	if f.Journal.Value == "" || f.Journal.Value == "unknown-journal" {
		out = append(out, naming.FieldJournal)
	}
	if f.ShortName.Value == "" {
		out = append(out, naming.FieldShortName)
	}
	if f.Title.Value == "" {
		out = append(out, naming.FieldTitle)
	}
	if f.OtherDetails.Value == "" {
		out = append(out, naming.FieldOtherDetails)
	}
	return out
}

// nameRefusal returns a clear error message when the proposed name cannot be
// approved, or "" when it is allowed.
func nameRefusal(p NameProposal) string {
	if p.Problem != "" {
		return p.Problem
	}
	var empty []string
	if strings.TrimSpace(p.Fields.Year.Value) == "" {
		empty = append(empty, "year")
	}
	if strings.TrimSpace(p.Fields.Journal.Value) == "" {
		empty = append(empty, "journal")
	}
	if strings.TrimSpace(p.Fields.Title.Value) == "" {
		empty = append(empty, "title")
	}
	if len(empty) > 0 {
		return "Enter a " + strings.Join(empty, ", ") + " before approving the name."
	}
	return ""
}

func (s *Server) nameTakenByOther(ctx context.Context, entryID, displayName string) (bool, error) {
	latestNames, err := s.cfg.Workspace.LatestNames(ctx)
	if err != nil {
		return false, err
	}
	want := naming.Key(displayName)
	for id, name := range latestNames {
		if id != entryID && naming.Key(name) == want {
			return true, nil
		}
	}
	return false, nil
}

// storeApprovedName records the approved name during Apply. It is safe to
// repeat when the latest name already matches.
func (s *Server) storeApprovedName(ctx context.Context, p string, name NameProposal) error {
	nameMu.Lock()
	defer nameMu.Unlock()
	latest, err := s.cfg.Workspace.Name(ctx, p)
	switch {
	case err == nil && latest.DisplayName == name.DisplayName && latest.Fields == name.Fields:
		return nil
	case err == nil && latest.Revision != name.Expected:
		return commandError{409, Conflict{Error: "The paper name changed after the approval. Prepare a new change set and approve it again.", Latest: "/api/result?paper=" + p}}
	case errors.Is(err, workspace.ErrNoName) && name.Expected != "":
		return commandError{409, Conflict{Error: "The paper name changed after the approval. Prepare a new change set and approve it again.", Latest: "/api/result?paper=" + p}}
	case err != nil && !errors.Is(err, workspace.ErrNoName):
		return err
	}
	taken, err := s.nameTakenByOther(ctx, p, name.DisplayName)
	if err != nil {
		return err
	}
	if taken {
		return commandError{409, Conflict{Error: "Another paper took this name after the approval. Prepare a new change set and approve it again.", Latest: "/api/result?paper=" + p}}
	}
	_, err = s.cfg.Workspace.ApproveName(ctx, p, name.Fields, name.DisplayName, name.Expected)
	if errors.Is(err, workspace.ErrStale) {
		return commandError{409, Conflict{Error: "The paper name changed after the approval. Prepare a new change set and approve it again.", Latest: "/api/result?paper=" + p}}
	}
	return err
}

func (s *Server) currentResultMarkdown(p string) (workspace.Entry, string, error) {
	entry, base, err := s.location(p)
	if err != nil {
		return workspace.Entry{}, "", err
	}
	dir := filepath.Join(base, entry.Directory())
	ptr, _, err := resultfs.Current(dir)
	if errors.Is(err, os.ErrNotExist) {
		return workspace.Entry{}, "", commandError{409, Conflict{Error: "This paper has no current result yet."}}
	}
	if err != nil {
		return workspace.Entry{}, "", commandError{409, Conflict{Error: "The current result cannot be read: " + err.Error()}}
	}
	b, err := os.ReadFile(filepath.Join(resultfs.Dir(dir), ptr.Revision, resultfs.Markdown))
	if err != nil {
		return workspace.Entry{}, "", err
	}
	return entry, string(b), nil
}

func (s *Server) getName(_ http.ResponseWriter, r *http.Request) (any, error) {
	p := r.URL.Query().Get("paper")
	if !digestID(p) {
		return nil, invalid("invalid paper")
	}
	s.metadataMu.RLock()
	defer s.metadataMu.RUnlock()
	unlock := s.cfg.Loop.Scheduler.LockPaper(p)
	defer unlock()
	entry, md, err := s.currentResultMarkdown(p)
	if err != nil {
		return nil, err
	}
	var current *workspace.PaperName
	if pn, err := s.cfg.Workspace.Name(r.Context(), entry.ID); err == nil {
		current = &pn
	} else if !errors.Is(err, workspace.ErrNoName) {
		return nil, err
	}
	prop, err := s.proposeName(r.Context(), entry, md, nil)
	if err != nil {
		return nil, err
	}
	return NameState{Current: current, Proposal: prop}, nil
}

func (s *Server) checkName(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in NameCheckRequest
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	if !digestID(in.Paper) {
		return nil, invalid("invalid paper")
	}
	s.metadataMu.RLock()
	defer s.metadataMu.RUnlock()
	unlock := s.cfg.Loop.Scheduler.LockPaper(in.Paper)
	defer unlock()
	entry, md, err := s.currentResultMarkdown(in.Paper)
	if err != nil {
		return nil, err
	}
	return s.proposeName(r.Context(), entry, md, &in.Fields)
}

func (s *Server) saveName(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in NameSaveRequest
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	if !digestID(in.Paper) {
		return nil, invalid("invalid paper")
	}
	s.metadataMu.RLock()
	defer s.metadataMu.RUnlock()
	unlock := s.cfg.Loop.Scheduler.LockPaper(in.Paper)
	defer unlock()
	entry, md, err := s.currentResultMarkdown(in.Paper)
	if err != nil {
		return nil, err
	}
	saved, err := func() (workspace.PaperName, error) {
		nameMu.Lock()
		defer nameMu.Unlock()
		prop, err := s.proposeName(r.Context(), entry, md, &in.Fields)
		if err != nil {
			return workspace.PaperName{}, err
		}
		if prop.DisplayName != in.DisplayName || prop.Expected != in.Expected {
			return workspace.PaperName{}, stale(in.Paper)
		}
		if msg := nameRefusal(prop); msg != "" {
			return workspace.PaperName{}, invalid(msg)
		}
		return s.cfg.Workspace.ApproveName(r.Context(), entry.ID, prop.Fields, prop.DisplayName, prop.Expected)
	}()
	if err != nil {
		return nil, err
	}
	s.notify("result", in.Paper, "")
	prop, err := s.proposeName(r.Context(), entry, md, nil)
	if err != nil {
		return nil, err
	}
	return NameState{Current: &saved, Proposal: prop}, nil
}
