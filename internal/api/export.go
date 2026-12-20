package api

import (
	"context"
	"errors"
	"net/http"
	"os"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/exportfs"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/resultfs"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

func (s *Server) exportRoutes(m *http.ServeMux) {
	if s.cfg.Workspace == nil {
		return
	}
	s.registerRoutes(m, map[string]handler{
		"GET /api/export":  s.getExport,
		"POST /api/export": s.postExport,
	})
}

func (s *Server) planExport(ctx context.Context, p string) (ExportState, error) {
	dir, err := s.entryDir(p)
	if err != nil {
		return ExportState{}, err
	}
	ptr, cur, err := resultfs.Current(dir)
	if errors.Is(err, os.ErrNotExist) {
		return ExportState{Blocked: "No current result yet. Approve a Markdown result first."}, nil
	}
	if err != nil {
		return ExportState{Blocked: "The current result cannot be read: " + err.Error()}, nil
	}
	images := 0
	for _, img := range cur.Images {
		if img.File != "" {
			images++
		}
	}
	pn, err := s.cfg.Workspace.Name(ctx, p)
	if errors.Is(err, workspace.ErrNoName) {
		return ExportState{Revision: ptr.Revision, Images: images, Blocked: "No approved name yet. Approve a name first."}, nil
	}
	if err != nil {
		return ExportState{}, err
	}
	target, err := exportfs.Plan(s.exportsDir(), p, ptr.Revision, cur.Markdown, pn.DisplayName)
	if err != nil {
		return ExportState{Revision: ptr.Revision, NameRevision: pn.Revision, Images: images, Blocked: err.Error()}, nil
	}
	return ExportState{
		Folder:       target.Folder,
		Name:         target.Name,
		Revision:     ptr.Revision,
		NameRevision: pn.Revision,
		Images:       images,
		Exported:     target.Exported,
	}, nil
}

func (s *Server) getExport(_ http.ResponseWriter, r *http.Request) (any, error) {
	p := r.URL.Query().Get("paper")
	if !digestID(p) {
		return nil, invalid("invalid paper")
	}
	unlock := s.cfg.Loop.Scheduler.LockPaper(p)
	defer unlock()
	return s.planExport(r.Context(), p)
}

func (s *Server) postExport(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in ExportRequest
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	if !digestID(in.Paper) {
		return nil, invalid("invalid paper")
	}
	unlock := s.cfg.Loop.Scheduler.LockPaper(in.Paper)
	defer unlock()
	st, err := s.planExport(r.Context(), in.Paper)
	if err != nil {
		return nil, err
	}
	if st.Blocked != "" {
		return nil, commandError{409, Conflict{Error: st.Blocked}}
	}
	if st.Name != in.Name || st.Revision != in.Revision || st.NameRevision != in.NameRevision {
		return nil, stale(in.Paper)
	}
	if st.Exported {
		return nil, commandError{409, Conflict{Error: "This revision is already exported."}}
	}
	dir, err := s.entryDir(in.Paper)
	if err != nil {
		return nil, err
	}
	_, err = exportfs.Export(exportfs.Request{
		ExportsDir:       s.exportsDir(),
		EntryDir:         dir,
		Name:             st.Name,
		NameRevision:     st.NameRevision,
		ExpectedRevision: st.Revision,
	})
	if errors.Is(err, exportfs.ErrExists) || errors.Is(err, exportfs.ErrStaleRevision) {
		return nil, stale(in.Paper)
	}
	if errors.Is(err, exportfs.ErrExportsSymlink) {
		return nil, commandError{409, Conflict{Error: err.Error()}}
	}
	if err != nil {
		return nil, err
	}
	s.notify("result", in.Paper, "")
	return s.planExport(r.Context(), in.Paper)
}
