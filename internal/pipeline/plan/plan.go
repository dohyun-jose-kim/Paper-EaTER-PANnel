// Package plan freezes the execution inputs before the explicit scheduler approval.
package plan

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/importer"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/transcript"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/vote"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/source/evidence"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/source/poppler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
)

// Route carries the operator's selected profile and account evidence for RunID.
type Route struct {
	Profile    cli.Profile
	Executable string
	Account    cli.Snapshot
}

// Method and the repeats for each selected kind must be explicit.
type Config struct {
	PrivateRoot, EntryDirectory, LibraryEntry, OwnerProfile string
	ExpectedPaper                                           string
	Pages                                                   []int
	OriginRun                                               string
	OriginItems                                             []string
	Method                                                  string
	RunID                                                   string
	DPI                                                     int
	PageRoutes, WholeRoutes                                 []Route
	PageRepeats, WholeRepeats                               int
}
type Draft struct {
	Path, Digest string
	Plan         scheduler.Plan
}

func Build(ctx context.Context, root, source string, cfg Config) (Draft, error) {
	var draft Draft
	if cfg.RunID == "" {
		cfg.RunID = rand.Text()
	}
	if filepath.Base(cfg.RunID) != cfg.RunID || !filepath.IsLocal(cfg.RunID) || cfg.RunID == "." {
		return draft, fmt.Errorf("invalid run ID")
	}
	if err := cfg.validateMethod(); err != nil {
		return draft, err
	}
	for _, routes := range [][]Route{cfg.PageRoutes, cfg.WholeRoutes} {
		for _, route := range routes {
			if err := route.Profile.Validate(); err != nil {
				return draft, err
			}
		}
	}
	p, err := importer.Import(ctx, root, source)
	if err != nil {
		return draft, err
	}
	if cfg.ExpectedPaper != "" && cfg.ExpectedPaper != p.Digest {
		return draft, fmt.Errorf("paper digest changed")
	}
	version, err := poppler.ToolVersions(ctx)
	if err != nil {
		return draft, err
	}
	dir := filepath.Join(root, p.Digest)
	selected := map[int]bool{}
	for _, n := range cfg.Pages {
		if n < 1 || n > len(p.Pages) || selected[n] {
			return draft, fmt.Errorf("invalid or duplicate page")
		}
		selected[n] = true
	}
	if cfg.Pages != nil && len(selected) == 0 {
		return draft, fmt.Errorf("empty page scope")
	}
	plan := scheduler.Plan{OwnerProfile: cfg.OwnerProfile, LibraryEntry: cfg.LibraryEntry, OriginRun: cfg.OriginRun, OriginItems: cfg.OriginItems, Method: cfg.Method, RunID: cfg.RunID, PaperDigest: p.Digest, PageCount: len(p.Pages)}
	workRoot, entryDir := root, p.Digest
	if cfg.PrivateRoot != "" {
		workRoot, entryDir = cfg.PrivateRoot, cfg.EntryDirectory
	}
	run := filepath.Join(entryDir, "runs", cfg.RunID)
	// LLM-Proposed: stage a complete run privately and publish its directory
	// once, so failed or competing builders cannot modify a dispatchable plan.
	stage, err := os.MkdirTemp(dir, ".draft-*")
	if err != nil {
		return draft, err
	}
	defer os.RemoveAll(stage)
	var refs []scheduler.PageInput
	var all strings.Builder
	for _, page := range p.Pages {
		if len(selected) > 0 && !selected[page.Number] {
			continue
		}
		ev, err := evidence.Prepare(ctx, dir, page, version, cfg.DPI)
		if err != nil {
			return draft, err
		}
		files := map[string][]byte{}
		for name, want := range map[string]string{"page.png": ev.ImageDigest, "page.txt": ev.TextDigest} {
			b, err := os.ReadFile(filepath.Join(dir, ev.Directory, name))
			if err != nil {
				return draft, err
			}
			if paperfs.Digest(b) != want {
				return draft, fmt.Errorf("changed page evidence")
			}
			files[name] = b
		}
		ref := scheduler.PageInput{EvidenceDir: ev.Directory, Page: page.Number, ImageDigest: ev.ImageDigest, TextDigest: ev.TextDigest}
		refs = append(refs, ref)
		fmt.Fprintf(&all, "\n=== page %d ===\n%s", page.Number, files["page.txt"])
		err = addCalls(stage, run, &plan, cfg.PageRoutes, cfg.PageRepeats, "page", strconv.Itoa(page.Number), files, []scheduler.PageInput{ref})
		if err != nil {
			return draft, err
		}
	}
	if len(cfg.WholeRoutes) > 0 {
		pdf, err := os.ReadFile(filepath.Join(dir, "source.pdf"))
		if err != nil {
			return draft, err
		}
		if paperfs.Digest(pdf) != p.Digest {
			return draft, fmt.Errorf("source changed")
		}
		// LLM-Proposed: materialize only the selected PDF pages and retain their original numbering.
		if len(refs) < len(p.Pages) {
			var parts []string
			for _, ref := range refs {
				n := strconv.Itoa(ref.Page)
				pattern := filepath.Join(stage, "source-%d.pdf")
				if err := exec.CommandContext(ctx, "pdfseparate", "-f", n, "-l", n, filepath.Join(dir, "source.pdf"), pattern).Run(); err != nil {
					return draft, err
				}
				parts = append(parts, filepath.Join(stage, "source-"+n+".pdf"))
			}
			joined := filepath.Join(stage, "subset.pdf")
			if err := exec.CommandContext(ctx, "pdfunite", append(parts, joined)...).Run(); err != nil {
				return draft, err
			}
			pdf, err = os.ReadFile(joined)
			if err != nil {
				return draft, err
			}
		}
		err = addCalls(stage, run, &plan, cfg.WholeRoutes, cfg.WholeRepeats, "whole-paper", p.Digest, map[string][]byte{"paper.pdf": pdf, "paper.txt": []byte(all.String())}, refs)
		if err != nil {
			return draft, err
		}
	}
	b, err := json.Marshal(plan)
	if err != nil {
		return draft, err
	}
	path := filepath.Join(run, "plan.json")
	if err := paperfs.WriteImmutable(filepath.Join(stage, path), b); err != nil {
		return draft, err
	}
	target := filepath.Join(workRoot, run)
	if err = os.MkdirAll(filepath.Dir(target), 0700); err != nil {
		return draft, err
	}
	if err = os.Rename(filepath.Join(stage, run), target); err != nil {
		existing, readErr := paperfs.FingerprintFile(filepath.Join(workRoot, path))
		if readErr != nil || existing.SHA256 != paperfs.Digest(b) {
			return draft, fmt.Errorf("publish frozen run: %w", err)
		}
	}
	return Draft{path, paperfs.Digest(b), plan}, paperfs.SyncDir(filepath.Dir(target))
}
func (cfg Config) validateMethod() error {
	if cfg.Method != "both" && cfg.Method != "page" && cfg.Method != "whole-paper" {
		return fmt.Errorf("select page, whole-paper or both")
	}
	check := func(kind string, routes []Route, repeats int) bool {
		if cfg.Method != kind && cfg.Method != "both" {
			return len(routes) == 0 && repeats == 0
		}
		return len(routes) > 0 && len(routes) <= 5 && repeats >= 1 && repeats <= 5 && vote.ValidCount(len(routes)*repeats)
	}
	if !check("page", cfg.PageRoutes, cfg.PageRepeats) || !check("whole-paper", cfg.WholeRoutes, cfg.WholeRepeats) {
		return fmt.Errorf("select 1, 3 or 5 calls for each chosen method")
	}
	return nil
}
func addCalls(root, run string, p *scheduler.Plan, routes []Route, repeats int, kind, ref string, files map[string][]byte, evidence []scheduler.PageInput) error {
	for _, r := range routes {
		if r.Profile.Effort == "" {
			r.Profile.Effort = cli.DefaultProfiles[r.Profile.CLI].Effort
		}
		path, err := filepath.Abs(r.Executable)
		if err != nil {
			return err
		}
		path, err = filepath.EvalSymlinks(path)
		if err != nil {
			return err
		}
		fp, err := paperfs.FingerprintFile(path)
		if err != nil {
			return err
		}
		for range repeats {
			id := fmt.Sprintf("%s-%06d", p.RunID, len(p.Calls)+1)
			c := scheduler.Call{ID: id, Dir: filepath.Join(run, "calls", id, "work"), TaskKind: kind, TaskRef: ref, Profile: r.Profile, Account: r.Account, Executable: path, ExecutableSHA256: fp.SHA256, Inputs: map[string]string{}, Evidence: evidence}
			if kind == "page" {
				c.Prompt = transcript.PagePrompt(r.Profile.CLI, string(files["page.txt"]))
				c.Schema = json.RawMessage(transcript.PageSchema)
				c.Images = []string{"page.png"}
				c.SchemaVersion = "ev02-page/v1"
			} else {
				c.Prompt = transcript.WholePrompt
				if len(evidence) < p.PageCount {
					c.Prompt += " Use the original page numbers in paper.txt for the corresponding PDF pages, in order."
				}
				c.Schema = json.RawMessage(transcript.WholeSchema)
				c.SchemaVersion = "ev02-page-transcriptions/v2"
			}
			c.PromptVersion = c.SchemaVersion
			for name, b := range files {
				if err := paperfs.WriteImmutable(filepath.Join(root, c.Dir, name), b); err != nil {
					return err
				}
				c.Inputs[name] = paperfs.Digest(b)
			}
			p.Calls = append(p.Calls, c)
		}
	}
	return nil
}

// Approve records an explicit decision bound to the digest displayed to the user.
// The caller separately enqueues these paths through scheduler.Enqueue.
func Approve(root string, d Draft, displayedDigest string) (string, error) {
	if !filepath.IsLocal(d.Path) || filepath.Base(d.Path) != "plan.json" {
		return "", fmt.Errorf("invalid plan path")
	}
	b, err := os.ReadFile(filepath.Join(root, d.Path))
	if err != nil {
		return "", err
	}
	if paperfs.Digest(b) != displayedDigest || displayedDigest != d.Digest {
		return "", fmt.Errorf("stale plan approval")
	}
	var p scheduler.Plan
	if err := json.Unmarshal(b, &p); err != nil {
		return "", err
	}
	path := filepath.Join(filepath.Dir(d.Path), "approval.json")
	return path, paperfs.WriteRecord(filepath.Join(root, path), scheduler.Approval{RunID: p.RunID, PlanSHA256: d.Digest, Approved: true})
}
