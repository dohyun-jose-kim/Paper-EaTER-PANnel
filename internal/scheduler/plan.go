// Package scheduler owns approved call dispatch and process leases.
package scheduler

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
)

// LLM-Proposed: embed the ordered per-call input manifests in the paper-local plan.
// Plan and Approval are immutable paper-local files. The approval producer
// supplies their relative paths only after durably recording the user's decision.
type Plan struct {
	OriginRun   string   `json:",omitempty"`
	OriginItems []string `json:",omitempty"`
	Method      string   `json:",omitempty"`
	RunID       string
	PaperDigest string `json:",omitempty"`
	PageCount   int    `json:",omitempty"`
	Calls       []Call
}
type Approval struct {
	RunID, PlanSHA256 string
	Approved          bool
}
type Call struct {
	ID, Dir, Prompt, TaskKind, TaskRef string
	PromptVersion, SchemaVersion       string      `json:",omitempty"`
	Evidence                           []PageInput `json:",omitempty"`
	Profile                            cli.Profile
	Executable, ExecutableSHA256       string       // canonical absolute path and SHA-256
	Account                            cli.Snapshot // salt for non-secret identity comparisons is RunID
	AccountConfirmed                   bool
	Inputs                             map[string]string // complete manifest, keyed by staging-relative path
	Images                             []string
	Schema                             json.RawMessage
}

// PageInput identifies the source evidence used to prepare an input.
// LLM-Proposed: whole-paper manifests enumerate the contributing pages.
type PageInput struct {
	EvidenceDir             string
	Page                    int
	ImageDigest, TextDigest string
}

// Route binds the installed, supported profile to its effective policy check
// and its final JSON payload validator. Missing route evidence holds dispatch.
type Route struct {
	PinnedSHA256 string
	Executable   string
	Verify       func(context.Context, Call) error
	Validate     func(Call, json.RawMessage) bool
}
type Config struct {
	Root        string
	Concurrency int
	PerCLI      map[cli.Name]int
	Routes      map[cli.Name]Route
}

type records struct{ planPath, approvalPath, planDigest, approvalDigest string }

func resolve(root, name string) (string, error) {
	if !filepath.IsLocal(name) || filepath.Clean(name) != name {
		return "", errors.New("invalid relative path")
	}
	path := filepath.Join(root, name)
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	if real != path {
		return "", fmt.Errorf("path changed: %s", name)
	}
	return path, nil
}

func readRecord(root, path string, dst any) (string, error) {
	name, err := resolve(root, path)
	if err != nil {
		return "", err
	}
	st, err := os.Lstat(name)
	if err != nil || !st.Mode().IsRegular() {
		return "", errors.New("record must be a regular file")
	}
	b, err := os.ReadFile(name)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256(b)), json.Unmarshal(b, dst)
}

func (s *Scheduler) read(r records) (Plan, records, error) {
	var p Plan
	var a Approval
	pd, err := readRecord(s.cfg.Root, r.planPath, &p)
	if err != nil {
		return p, r, err
	}
	ad, err := readRecord(s.cfg.Root, r.approvalPath, &a)
	if err != nil {
		return p, r, err
	}
	if !a.Approved || a.RunID != p.RunID || a.PlanSHA256 != pd || p.RunID == "" || len(p.Calls) == 0 ||
		(r.planDigest != "" && (pd != r.planDigest || ad != r.approvalDigest)) {
		return p, r, errors.New("missing or stale execution approval")
	}
	r.planDigest, r.approvalDigest = pd, ad
	return p, r, nil
}

func (s *Scheduler) gate(ctx context.Context, j job) (int64, error) {
	if _, _, err := s.read(j.records); err != nil {
		return 0, err
	}
	c := j.call
	route := s.cfg.Routes[c.Profile.CLI]
	if route.Verify == nil || route.Validate == nil || route.Executable != c.Executable || !filepath.IsAbs(c.Executable) {
		return 0, errors.New("unverified route")
	}
	path, err := filepath.EvalSymlinks(route.Executable)
	if err != nil || path != c.Executable {
		return 0, errors.New("executable path changed")
	}
	identity, err := os.Lstat(path)
	if err != nil || !identity.Mode().IsRegular() {
		return 0, errors.New("invalid executable")
	}
	fp, err := paperfs.FingerprintFile(path)
	if err != nil || fp.SHA256 != c.ExecutableSHA256 || (route.PinnedSHA256 != "" && fp.SHA256 != route.PinnedSHA256) {
		return 0, errors.New("executable changed")
	}
	probe := func(ctx context.Context, _ string, args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, path, args...)
		cmd.WaitDelay = time.Second
		return cmd.CombinedOutput()
	}
	fresh, err := cli.Take(ctx, probe, j.run, c.Profile.CLI)
	if err != nil {
		return 0, errors.New("account or version probe failed")
	}
	if check := cli.Compare(c.Account, fresh, c.AccountConfirmed); check.Decision != cli.Dispatch {
		return 0, fmt.Errorf("profile held: %s", strings.Join(check.Reasons, ", "))
	}
	if err := route.Verify(ctx, c); err != nil {
		return 0, err
	}
	dir, err := resolve(s.cfg.Root, c.Dir)
	if err != nil {
		return 0, err
	}
	var bytes int64
	count := 0
	err = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() {
			return errors.New("non-regular input")
		}
		fp, err := paperfs.FingerprintFile(p)
		if err != nil || fp.SHA256 != c.Inputs[rel] {
			return fmt.Errorf("unapproved input: %s", rel)
		}
		count++
		bytes += fp.Size
		return nil
	})
	if err != nil {
		return 0, err
	}
	if count != len(c.Inputs) {
		return 0, errors.New("missing approved input")
	}
	for _, im := range c.Images {
		if c.Inputs[im] == "" {
			return 0, errors.New("image outside approved manifest")
		}
	}
	// A probe or profile verifier can itself change the installed binary.
	latest, err := os.Lstat(path)
	if err != nil || !os.SameFile(identity, latest) || latest.ModTime() != identity.ModTime() || latest.Size() != identity.Size() {
		return 0, errors.New("executable changed during preflight")
	}
	_, _, err = s.read(j.records)
	return bytes, err
}
