// Package resultfs reads and writes the approved results of one library entry.
//
//	<entry>/result/<revision>/paper.md
//	<entry>/result/<revision>/figures/<id>.png
//	<entry>/result/<revision>/provenance.json
//	<entry>/current.json
//
// A revision is a zero-padded number in creation order. A published revision is
// never changed or deleted. current.json names the active revision.
package resultfs

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/result"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
)

const (
	Folder         = "result"
	PointerFile    = "current.json"
	Markdown       = "paper.md"
	ProvenanceFile = "provenance.json"
	Figures        = "figures"
)

var revisionName = regexp.MustCompile(`^[0-9]{4,}$`)

// ValidRevision reports whether name is a revision name.
func ValidRevision(name string) bool { return revisionName.MatchString(name) }

// Pointer is the content of current.json.
type Pointer struct {
	Schema   int    `json:"schema"`
	Revision string `json:"revision"`
	Digest   string `json:"digest"` // SHA-256 of the revision's provenance.json
}

// Approval names the approved preview of a revision.
type Approval struct {
	PreviewID string `json:"previewId"`
	Digest    string `json:"digest"`
}

// Route is what the call record knows about the model call.
type Route struct {
	CLI           string `json:"cli,omitempty"`
	Model         string `json:"model,omitempty"`
	Effort        string `json:"effort,omitempty"`
	PromptVersion string `json:"promptVersion,omitempty"`
	SchemaVersion string `json:"schemaVersion,omitempty"`
	PromptDigest  string `json:"promptDigest,omitempty"`
	PromptMode    string `json:"promptMode,omitempty"` // custom prompt; PromptVersion stays the base version
	PromptName    string `json:"promptName,omitempty"`
	PromptText    string `json:"promptText,omitempty"`
}

// Provenance is the content of provenance.json.
type Provenance struct {
	Schema   int            `json:"schema"`
	Revision string         `json:"revision"`
	Entry    string         `json:"entry"`
	Source   string         `json:"source"`
	Run      string         `json:"runId"`
	Call     string         `json:"callId"`
	Markdown string         `json:"markdown"` // SHA-256 of paper.md
	Approval Approval       `json:"approval"`
	Base     string         `json:"base"`
	Route    Route          `json:"route"`
	Warnings []string       `json:"warnings"`
	Override bool           `json:"override"`
	Created  time.Time      `json:"created"`
	Images   []result.Image `json:"images"`
}

// Dir is the folder of all revisions of the entry at dir.
func Dir(entry string) string { return filepath.Join(entry, Folder) }

// Staging is the build folder of one approval. It is not a revision.
func Staging(entry, previewID string) string {
	return filepath.Join(Dir(entry), ".staging-"+previewID)
}

// Revisions lists the revision names in creation order.
func Revisions(entry string) ([]string, error) {
	files, err := os.ReadDir(Dir(entry))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, f := range files {
		if f.IsDir() && ValidRevision(f.Name()) {
			out = append(out, f.Name())
		}
	}
	slices.SortFunc(out, func(a, b string) int {
		x, _ := strconv.Atoi(a)
		y, _ := strconv.Atoi(b)
		return x - y
	})
	return out, nil
}

// Next is the name of the revision after the newest one. A name in used is
// never given again, even when its folder is in the trash.
func Next(entry string, used []string) (string, error) {
	all, err := Revisions(entry)
	if err != nil {
		return "", err
	}
	n := 0
	for _, rev := range slices.Concat(all, used) {
		v, _ := strconv.Atoi(rev)
		n = max(n, v)
	}
	return fmt.Sprintf("%04d", n+1), nil
}

// ReadPointer returns current.json and its raw bytes. The error is
// os.ErrNotExist when no result is applied.
func ReadPointer(entry string) (Pointer, []byte, error) {
	b, err := os.ReadFile(filepath.Join(entry, PointerFile))
	if err != nil {
		return Pointer{}, nil, err
	}
	var p Pointer
	if err = json.Unmarshal(b, &p); err != nil || p.Schema != 1 || !ValidRevision(p.Revision) {
		return Pointer{}, b, errors.New("invalid current.json")
	}
	return p, b, nil
}

// WritePointer moves current.json to revision. It reads the revision first and
// refuses one that is not complete.
func WritePointer(entry, revision string) error {
	_, digest, err := ReadProvenance(entry, revision)
	if err != nil {
		return err
	}
	b, err := json.Marshal(Pointer{1, revision, digest})
	if err != nil {
		return err
	}
	return paperfs.WriteAtomic(filepath.Join(entry, PointerFile), append(b, '\n'), 0600)
}

// ReadProvenance reads one revision and checks that its files are there.
// It returns the SHA-256 of provenance.json.
func ReadProvenance(entry, revision string) (Provenance, string, error) {
	var p Provenance
	if !ValidRevision(revision) {
		return p, "", os.ErrNotExist
	}
	dir := filepath.Join(Dir(entry), revision)
	b, err := os.ReadFile(filepath.Join(dir, ProvenanceFile))
	if err != nil {
		return p, "", err
	}
	if err = json.Unmarshal(b, &p); err != nil || p.Schema != 1 || p.Revision != revision {
		return p, "", fmt.Errorf("revision %s: invalid provenance", revision)
	}
	md, err := os.ReadFile(filepath.Join(dir, Markdown))
	if err != nil {
		return p, "", err
	}
	if paperfs.Digest(md) != p.Markdown {
		return p, "", fmt.Errorf("revision %s: paper.md changed", revision)
	}
	return p, paperfs.Digest(b), nil
}

// Current returns the active revision. The digest in current.json must match.
func Current(entry string) (Pointer, Provenance, error) {
	ptr, _, err := ReadPointer(entry)
	if err != nil {
		return ptr, Provenance{}, err
	}
	p, digest, err := ReadProvenance(entry, ptr.Revision)
	if err == nil && digest != ptr.Digest {
		err = fmt.Errorf("revision %s: provenance changed", ptr.Revision)
	}
	return ptr, p, err
}

// Publish writes provenance.json into the staging folder and renames the folder
// to the next revision. The rename is the single step that makes the revision
// visible. The staging folder must hold paper.md and the figures.
func Publish(entry, staging string, used []string, p Provenance) (Provenance, error) {
	rev, err := Next(entry, used)
	if err != nil {
		return p, err
	}
	p.Schema, p.Revision = 1, rev
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return p, err
	}
	if err = paperfs.WriteAtomic(filepath.Join(staging, ProvenanceFile), append(b, '\n'), 0600); err != nil {
		return p, err
	}
	for _, d := range []string{filepath.Join(staging, Figures), staging} {
		if err = paperfs.SyncDir(d); err != nil && !errors.Is(err, os.ErrNotExist) {
			return p, err
		}
	}
	if err = os.Rename(staging, filepath.Join(Dir(entry), rev)); err != nil {
		return p, err
	}
	return p, paperfs.SyncDir(Dir(entry))
}
