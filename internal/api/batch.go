package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/naming"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/importer"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

type inputRow struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Digest  string `json:"digest"`
	Title   string `json:"title"`
	Journal string `json:"journal"`
	// Similar lists catalog papers that can be the same paper.
	Similar []workspace.Similar `json:"similar,omitempty"`
}
type importBatch struct {
	ID         string     `json:"id"`
	Rows       []inputRow `json:"rows"`
	owner, dir string
	files      map[string]workspace.Source
}

func (s *Server) batchRoutes(m *http.ServeMux) {
	s.registerRoutes(m, map[string]handler{
		"GET /api/catalog": func(_ http.ResponseWriter, r *http.Request) (any, error) {
			return s.cfg.Workspace.Catalog(r.Context(), requestOwner(r.Context()))
		},
		"GET /api/batch/status": func(_ http.ResponseWriter, r *http.Request) (any, error) {
			s.profile.batchMu.Lock()
			defer s.profile.batchMu.Unlock()
			id := ""
			if b := s.profile.batch; b != nil && b.owner == requestOwner(r.Context()) {
				id = b.ID
			}
			return map[string]string{"id": id}, nil
		},
		"POST /api/batch/open": s.openBatch, "POST /api/batch/append": s.appendBatch, "POST /api/batch/discard": s.discardBatch, "POST /api/batch/register": s.commitBatch,
		"POST /api/catalog/link": s.linkCatalog, "POST /api/library/unlink": s.unlinkEntry, "POST /api/bibliography": s.correctMetadata,
	})
}
func readBibliography(ctx context.Context, pdf string) (string, string) {
	out, err := exec.CommandContext(ctx, "pdfinfo", pdf).Output()
	if err != nil {
		return "", ""
	}
	var title, journal string
	for _, line := range strings.Split(string(out), "\n") {
		k, v, _ := strings.Cut(line, ":")
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "title":
			title = strings.TrimSpace(v)
		case "journal":
			journal = strings.TrimSpace(v)
		}
	}
	return title, journal
}

// readFirstDOI returns the first DOI on page 1, or "". It can be the DOI of
// another paper, so use it only for a hint.
func readFirstDOI(ctx context.Context, pdf string) string {
	out, err := exec.CommandContext(ctx, "pdftotext", "-f", "1", "-l", "1", "-enc", "UTF-8", pdf, "-").Output()
	if err != nil {
		return ""
	}
	return naming.FindDOI(string(out))
}
func (s *Server) openBatch(_ http.ResponseWriter, r *http.Request) (any, error) {
	s.profile.batchMu.Lock()
	defer s.profile.batchMu.Unlock()
	if s.profile.batch != nil {
		return nil, commandError{409, Conflict{Error: "Another batch is already open."}}
	}
	mr, err := r.MultipartReader()
	if err != nil {
		return nil, invalid("expected PDFs")
	}
	dir, err := os.MkdirTemp(s.cfg.Loop.TempDir, "batch-")
	if err != nil {
		return nil, err
	}
	b := &importBatch{ID: workspace.ID(), owner: requestOwner(r.Context()), dir: dir, files: map[string]workspace.Source{}}
	defer func() {
		if s.profile.batch != b {
			os.RemoveAll(dir)
		}
	}()
	rows, files, err := s.readUploads(r.Context(), mr, b.owner, dir)
	if err != nil {
		return nil, err
	}
	b.Rows, b.files = rows, files
	s.profile.batch = b
	return b, nil
}

// readUploads stores every "file" part in dir and returns its rows. Rows get
// the same checks whether the batch opens or grows. On error it removes the
// PDFs it wrote, so the caller can keep its batch unchanged.
func (s *Server) readUploads(ctx context.Context, mr *multipart.Reader, owner, dir string) (rows []inputRow, files map[string]workspace.Source, err error) {
	files = map[string]workspace.Source{}
	var written []string
	defer func() {
		if err != nil {
			for _, p := range written {
				os.Remove(p)
			}
		}
	}()
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, nil, err
		}
		name := filepath.Base(part.FileName())
		if part.FormName() != "file" || name == "." {
			return nil, nil, invalid("expected a named PDF")
		}
		id := workspace.ID()
		path := filepath.Join(dir, id+".pdf")
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return nil, nil, err
		}
		written = append(written, path)
		_, err = io.Copy(f, part)
		err = errors.Join(err, f.Close(), part.Close())
		if err != nil {
			return nil, nil, err
		}
		rec, err := importer.ImportUpload(ctx, dir, path, name)
		if err != nil {
			return nil, nil, invalid("Could not read PDF: " + name)
		}
		title, journal := readBibliography(ctx, path)
		files[id] = workspace.Source{Digest: rec.Digest, Filename: name, Pages: len(rec.Pages), Title: title, Journal: journal}
		known := title
		if known == "" {
			known = strings.TrimSuffix(name, filepath.Ext(name))
		}
		similar, err := s.cfg.Workspace.Similar(ctx, owner, "", rec.Digest, readFirstDOI(ctx, path), known)
		if err != nil {
			return nil, nil, err
		}
		rows = append(rows, inputRow{id, name, rec.Digest, title, journal, similar})
	}
	if len(rows) == 0 {
		return nil, nil, invalid("select at least one PDF")
	}
	return rows, files, nil
}

// appendBatch adds PDFs to the open batch. The batch id is the query
// parameter ?batch=<id>, so the body holds only "file" parts. Existing rows,
// their ids and the user's decisions stay. A row follows the same duplicate
// rules as in openBatch: it is a new row, and Similar finds library papers.
func (s *Server) appendBatch(_ http.ResponseWriter, r *http.Request) (any, error) {
	s.profile.batchMu.Lock()
	defer s.profile.batchMu.Unlock()
	b := s.profile.batch
	if b == nil || b.ID != r.URL.Query().Get("batch") || b.owner != requestOwner(r.Context()) {
		return nil, stale("")
	}
	mr, err := r.MultipartReader()
	if err != nil {
		return nil, invalid("expected PDFs")
	}
	rows, files, err := s.readUploads(r.Context(), mr, b.owner, b.dir)
	if err != nil {
		return nil, err
	}
	b.Rows = append(b.Rows, rows...)
	for id, f := range files {
		b.files[id] = f
	}
	return b, nil
}
func (s *Server) discardBatch(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in struct {
		Batch string `json:"batch"`
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	s.profile.batchMu.Lock()
	defer s.profile.batchMu.Unlock()
	b := s.profile.batch
	if b == nil {
		return struct{}{}, nil
	}
	if b.ID != in.Batch || b.owner != requestOwner(r.Context()) {
		return nil, stale("")
	}
	if err := s.cfg.Workspace.DiscardStaging(r.Context(), b.dir, s.cfg.Root); err != nil {
		return nil, err
	}
	s.profile.batch = nil
	s.Publish("batch-discarded", json.RawMessage("{}"))
	return struct{}{}, nil
}
func (s *Server) commitBatch(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in workspace.Registration
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	s.profile.batchMu.Lock()
	defer s.profile.batchMu.Unlock()
	profile := requestOwner(r.Context())
	store := s.cfg.Workspace
	if prev, ok, err := store.Prior(r.Context(), profile, in); err != nil || ok {
		return prev, err
	}
	b := s.profile.batch
	if b == nil || b.ID != in.Batch || b.owner != profile {
		return nil, stale("")
	}
	for _, d := range in.Decisions {
		f, ok := b.files[d.Row]
		if !ok {
			return nil, stale("")
		}
		if d.Action == "exclude" {
			continue
		}
		if err := workspace.MarkPublication(b.dir, s.cfg.Root, f.Digest); err != nil {
			return nil, err
		}
		rec, err := importer.ImportUpload(r.Context(), s.cfg.Root, filepath.Join(b.dir, d.Row+".pdf"), f.Filename)
		if err != nil {
			return nil, err
		}
		if rec.Digest != f.Digest {
			return nil, stale("")
		}
	}
	out, err := store.Register(r.Context(), profile, in, b.files)
	if err != nil {
		return nil, err
	}
	s.profile.batch = nil
	if err := store.DiscardStaging(context.Background(), b.dir, s.cfg.Root); err != nil {
		log.Printf("deferred batch cleanup: %v", err)
	}
	s.notify("paper", "", "")
	if len(out.Entries) > 0 {
		s.announceImport(context.Background(), in.Batch)
	}
	return out, nil
}
func (s *Server) linkCatalog(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in struct {
		Paper   string `json:"paper"`
		Role    string `json:"role"`
		Request string `json:"request"`
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	store := s.cfg.Workspace
	var f workspace.Source
	err := store.DB.Reader().QueryRowContext(r.Context(), "SELECT s.digest,s.filename,s.pages FROM catalog c JOIN sources s ON s.digest=c.source WHERE c.id=?", in.Paper).Scan(&f.Digest, &f.Filename, &f.Pages)
	if err != nil {
		return nil, os.ErrNotExist
	}
	req := workspace.Registration{Request: in.Request, Batch: "catalog", Decisions: []workspace.Decision{{Row: "selected", Action: "link", Role: in.Role, Target: in.Paper}}}
	out, err := store.Register(r.Context(), requestOwner(r.Context()), req, map[string]workspace.Source{"selected": f})
	if err == nil {
		s.notify("paper", "", "")
	}
	return out, err
}
func (s *Server) unlinkEntry(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in struct {
		Entry string `json:"entry"`
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	err := s.cfg.Workspace.Unlink(r.Context(), requestOwner(r.Context()), in.Entry)
	if err == nil {
		s.notify("paper", "", "")
	}
	return struct{}{}, err
}
func (s *Server) correctMetadata(_ http.ResponseWriter, r *http.Request) (any, error) {
	var in workspace.Correction
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	s.metadataMu.Lock()
	defer s.metadataMu.Unlock()
	err := s.cfg.Workspace.Correct(r.Context(), requestOwner(r.Context()), in)
	if err == nil {
		s.invalidateSummary("") // metadata feeds the title of any linked entry
		s.Publish("paper", json.RawMessage("{}"))
	}
	return struct{}{}, err
}
