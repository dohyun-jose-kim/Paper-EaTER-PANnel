// Package exportfs writes immutable export packages for approved paper results:
//
//	<workspace>/exports/<name>/<name>.md
//	<workspace>/exports/<name>/figures/<id>.png
//	<workspace>/exports/<name>/provenance.json
//
// An export is staged in exports/.staging-<random>, synced, checked against
// the source revision's digest, and published with one rename. It never
// overwrites or deletes an existing export.
package exportfs

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/naming"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/result"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/resultfs"
)

// exportMu serializes the target existence check and rename into exports/.
var exportMu sync.Mutex

var (
	// ErrExists reports that an export folder with the target name already exists.
	ErrExists = errors.New("export folder already exists")
	// ErrExportsSymlink reports that the exports folder itself is a symbolic link.
	ErrExportsSymlink = errors.New("exports folder cannot be a symbolic link")
	// ErrStaleRevision reports that current.json changed from the expected revision.
	ErrStaleRevision = errors.New("current revision changed")
)

// Route records the model call route without local paths or account data.
type Route struct {
	CLI           string `json:"cli,omitempty"`
	Model         string `json:"model,omitempty"`
	Effort        string `json:"effort,omitempty"`
	PromptVersion string `json:"promptVersion,omitempty"`
	SchemaVersion string `json:"schemaVersion,omitempty"`
	PromptDigest  string `json:"promptDigest,omitempty"`
}

// Provenance is the content of <export>/provenance.json. It carries no local
// path, account, or profile name.
type Provenance struct {
	Schema       int               `json:"schema"`
	Entry        string            `json:"entry"`
	Source       string            `json:"source"`
	Revision     string            `json:"revision"`
	Run          string            `json:"runId"`
	Call         string            `json:"callId"`
	Approval     resultfs.Approval `json:"approval"`
	Override     bool              `json:"override"`
	Markdown     string            `json:"markdown"`
	Name         string            `json:"name"`
	NameRevision string            `json:"nameRevision"`
	ExportedAt   time.Time         `json:"exportedAt"`
	Images       []result.Image    `json:"images"`
	Warnings     []string          `json:"warnings"`
	Route        Route             `json:"route"`
}

// Target describes the destination folder that Plan resolved for an export.
type Target struct {
	Name     string
	Folder   string
	Exported bool
}

// Request describes one export to build in exportsDir/<Name>.
type Request struct {
	ExportsDir       string
	EntryDir         string
	Name             string
	NameRevision     string
	ExpectedRevision string
}

// Dir returns the exports directory under a workspace root.
func Dir(workspaceRoot string) string { return filepath.Join(workspaceRoot, "exports") }

// ReadProvenance reads and validates <exportsDir>/<name>/provenance.json.
func ReadProvenance(exportsDir, name string) (Provenance, error) {
	var p Provenance
	if err := checkExportsDir(exportsDir, false); err != nil {
		return p, err
	}
	if err := checkName(name, exportsDir); err != nil {
		return p, err
	}
	b, err := os.ReadFile(filepath.Join(exportsDir, name, resultfs.ProvenanceFile))
	if err != nil {
		return p, err
	}
	if err := json.Unmarshal(b, &p); err != nil || p.Schema != 1 || p.Name != name {
		return Provenance{}, errors.New("invalid export provenance")
	}
	return p, nil
}

// Plan resolves the export folder for the approved name. When exports/<name>
// already holds this exact revision, Exported is true. When it holds another
// export, Plan proposes the next free name with naming.Available.
func Plan(exportsDir, entry, revision, markdown, approvedName string) (Target, error) {
	absDir, err := filepath.Abs(exportsDir)
	if err != nil {
		return Target{}, err
	}
	if err := checkExportsDir(absDir, false); err != nil {
		return Target{}, err
	}
	existing := map[string]string{}
	entries, err := os.ReadDir(absDir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return Target{}, err
	}
	for _, d := range entries {
		existing[naming.Key(d.Name())] = d.Name()
	}
	exported := false
	name, err := naming.Available(approvedName, func(cand string) bool {
		actual, ok := existing[naming.Key(cand)]
		if !ok {
			return false
		}
		if actual == cand {
			prov, err := ReadProvenance(absDir, actual)
			if err == nil && prov.Entry == entry && prov.Revision == revision && prov.Markdown == markdown && prov.Name == cand {
				if st, err := os.Stat(filepath.Join(absDir, actual, actual+".md")); err == nil && st.Mode().IsRegular() {
					exported = true
					return false
				}
			}
		}
		return true
	})
	if err != nil {
		return Target{}, err
	}
	if err := checkName(name, absDir); err != nil {
		return Target{}, err
	}
	return Target{Name: name, Folder: filepath.Join(absDir, name), Exported: exported}, nil
}

// Export writes one immutable export package into req.ExportsDir/<req.Name>.
func Export(req Request) (Provenance, error) {
	exportsDir, err := filepath.Abs(req.ExportsDir)
	if err != nil {
		return Provenance{}, err
	}
	if err := checkExportsDir(exportsDir, true); err != nil {
		return Provenance{}, err
	}
	if err := checkName(req.Name, exportsDir); err != nil {
		return Provenance{}, err
	}
	ptr, cur, err := resultfs.Current(req.EntryDir)
	if err != nil {
		return Provenance{}, err
	}
	if req.ExpectedRevision != "" && ptr.Revision != req.ExpectedRevision {
		return Provenance{}, ErrStaleRevision
	}
	staging, err := makeStaging(exportsDir)
	if err != nil {
		return Provenance{}, err
	}
	succeeded := false
	defer func() {
		if !succeeded {
			_ = os.RemoveAll(staging)
		}
	}()
	revDir := filepath.Join(resultfs.Dir(req.EntryDir), ptr.Revision)
	revRoot, err := os.OpenRoot(revDir)
	if err != nil {
		return Provenance{}, err
	}
	defer revRoot.Close()

	mdDst := filepath.Join(staging, req.Name+".md")
	if err := copyFromRoot(revRoot, resultfs.Markdown, mdDst, 0600); err != nil {
		return Provenance{}, err
	}
	figuresDst := filepath.Join(staging, resultfs.Figures)
	if err := os.Mkdir(figuresDst, 0700); err != nil {
		return Provenance{}, err
	}
	for _, img := range cur.Images {
		if img.File == "" {
			continue
		}
		if !result.SafeImageID(img.ID) || img.File != resultfs.Figures+"/"+img.ID+".png" {
			return Provenance{}, fmt.Errorf("invalid image reference %q", img.ID)
		}
		rel := filepath.Join(resultfs.Figures, img.ID+".png")
		if err := copyFromRoot(revRoot, rel, filepath.Join(staging, rel), 0600); err != nil {
			return Provenance{}, err
		}
	}
	images := slices.Clone(cur.Images)
	if images == nil {
		images = []result.Image{}
	}
	warnings := slices.Clone(cur.Warnings)
	if warnings == nil {
		warnings = []string{}
	}
	prov := Provenance{
		Schema:       1,
		Entry:        cur.Entry,
		Source:       cur.Source,
		Revision:     ptr.Revision,
		Run:          cur.Run,
		Call:         cur.Call,
		Approval:     cur.Approval,
		Override:     cur.Override,
		Markdown:     cur.Markdown,
		Name:         req.Name,
		NameRevision: req.NameRevision,
		ExportedAt:   time.Now().UTC(),
		Images:       images,
		Warnings:     warnings,
		Route: Route{
			CLI:           cur.Route.CLI,
			Model:         cur.Route.Model,
			Effort:        cur.Route.Effort,
			PromptVersion: cur.Route.PromptVersion,
			SchemaVersion: cur.Route.SchemaVersion,
			PromptDigest:  cur.Route.PromptDigest,
		},
	}
	b, err := json.MarshalIndent(prov, "", "  ")
	if err != nil {
		return Provenance{}, err
	}
	if err := writeFileSynced(filepath.Join(staging, resultfs.ProvenanceFile), append(b, '\n'), 0600); err != nil {
		return Provenance{}, err
	}
	if err := paperfs.SyncDir(figuresDst); err != nil {
		return Provenance{}, err
	}
	if err := paperfs.SyncDir(staging); err != nil {
		return Provenance{}, err
	}
	fp, err := paperfs.FingerprintFile(mdDst)
	if err != nil {
		return Provenance{}, err
	}
	if fp.SHA256 != cur.Markdown {
		return Provenance{}, fmt.Errorf("revision %s: copied Markdown changed before rename", ptr.Revision)
	}

	exportMu.Lock()
	defer exportMu.Unlock()
	if err := checkExportsDir(exportsDir, false); err != nil {
		return Provenance{}, err
	}
	target := filepath.Join(exportsDir, req.Name)
	if _, err := os.Lstat(target); err == nil {
		return Provenance{}, ErrExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return Provenance{}, err
	}
	existing, err := os.ReadDir(exportsDir)
	if err != nil {
		return Provenance{}, err
	}
	wantKey := naming.Key(req.Name)
	for _, d := range existing {
		if naming.Key(d.Name()) == wantKey {
			return Provenance{}, ErrExists
		}
	}
	if err := os.Rename(staging, target); err != nil {
		return Provenance{}, err
	}
	succeeded = true
	if err := paperfs.SyncDir(exportsDir); err != nil {
		return Provenance{}, err
	}
	return prov, nil
}

// checkExportsDir refuses a symbolic link at exportsDir itself and ensures it
// is a real directory (creating it with 0700 when create is true).
func checkExportsDir(exportsDir string, create bool) error {
	st, err := os.Lstat(exportsDir)
	if errors.Is(err, os.ErrNotExist) {
		if !create {
			return nil
		}
		if err := os.MkdirAll(exportsDir, 0700); err != nil {
			return err
		}
		st, err = os.Lstat(exportsDir)
		if err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	if st.Mode()&os.ModeSymlink != 0 {
		return ErrExportsSymlink
	}
	if !st.IsDir() {
		return errors.New("exports path is not a directory")
	}
	return nil
}

// checkName validates name with naming.Validate and ensures it cannot escape
// exportsDir.
func checkName(name, exportsDir string) error {
	if err := naming.Validate(name, exportsDir); err != nil {
		return err
	}
	if strings.ContainsRune(name, '\\') || filepath.Base(name) != name {
		return errors.New("the name is not a plain folder name")
	}
	if filepath.Dir(filepath.Join(exportsDir, name)) != filepath.Clean(exportsDir) {
		return errors.New("the name escapes the exports folder")
	}
	return nil
}

func makeStaging(exportsDir string) (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	p := filepath.Join(exportsDir, ".staging-"+hex.EncodeToString(b[:]))
	if err := os.Mkdir(p, 0700); err != nil {
		return "", err
	}
	return p, nil
}

func copyFromRoot(root *os.Root, rel, dst string, perm os.FileMode) error {
	src, err := root.Open(rel)
	if err != nil {
		return err
	}
	defer src.Close()
	st, err := src.Stat()
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", rel)
	}
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, src)
	return errors.Join(err, out.Sync(), out.Close())
}

func writeFileSynced(path string, data []byte, perm os.FileMode) error {
	out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	_, err = out.Write(data)
	return errors.Join(err, out.Sync(), out.Close())
}
