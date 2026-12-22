// Package plan freezes the execution inputs before the explicit scheduler approval.
package plan

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/importer"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/protocol"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/transcript"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/vote"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/source/evidence"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/source/poppler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
)

// wholePaper is the only call kind of a new plan. Earlier runs may hold page calls.
const wholePaper = "whole-paper"

// Route carries the operator's selected profile and account evidence for RunID.
type Route struct {
	Profile    cli.Profile
	Executable string
	Account    cli.Snapshot
}

// Every call covers the whole paper (Confirmed 2026-12-20). Routes and repeats
// must be explicit; the API limits them while 3 and 5 votes are suspended.
type Config struct {
	PrivateRoot, EntryDirectory, LibraryEntry, OwnerProfile string
	ExpectedPaper                                           string
	RunID                                                   string
	DPI                                                     int // JSON calls only; the protocol prompt fixes the DPI of a Markdown call
	Routes                                                  []Route
	Repeats                                                 int
	Custom                                                  *protocol.Custom // Markdown call only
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
	if err := cfg.validateCounts(); err != nil {
		return draft, err
	}
	for _, route := range cfg.Routes {
		if err := route.Profile.Validate(); err != nil {
			return draft, err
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
	plan := scheduler.Plan{OwnerProfile: cfg.OwnerProfile, LibraryEntry: cfg.LibraryEntry, Method: wholePaper, RunID: cfg.RunID, PaperDigest: p.Digest, PageCount: len(p.Pages)}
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
	// One call answers in the protocol's Markdown. The suspended 3 and 5 votes
	// keep the JSON contract, because the vote code compares JSON candidates.
	markdown := len(cfg.Routes)*cfg.Repeats == 1
	if cfg.Custom != nil {
		if !markdown {
			return draft, fmt.Errorf("a custom prompt needs a single whole-paper call")
		}
		if err := cfg.Custom.Validate(); err != nil {
			return draft, err
		}
	}
	attach := markdown && cfg.Routes[0].Profile.CLI == cli.Codex
	if markdown {
		cfg.DPI = protocol.DPI
	}
	var task scheduler.Call // the fields that all calls share
	inputs := map[string][]byte{}
	var pages []string
	var all strings.Builder
	for _, page := range p.Pages {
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
		task.Evidence = append(task.Evidence, ref)
		if attach {
			name := fmt.Sprintf("page-%03d.png", page.Number)
			inputs[name] = files["page.png"]
			task.Images = append(task.Images, name)
			// The runner's text layer is plain pdftotext output, not page.txt.
			text, err := poppler.PlainText(ctx, filepath.Join(dir, "source.pdf"), page.Number)
			if err != nil {
				return draft, err
			}
			pages = append(pages, text)
		}
		fmt.Fprintf(&all, "\n=== page %d ===\n%s", page.Number, files["page.txt"])
	}
	pdf, err := os.ReadFile(filepath.Join(dir, "source.pdf"))
	if err != nil {
		return draft, err
	}
	if paperfs.Digest(pdf) != p.Digest {
		return draft, fmt.Errorf("source changed")
	}
	if markdown {
		task.Prompt = protocol.PromptWith(cfg.Routes[0].Profile.CLI, pages, cfg.Custom)
		task.PromptVersion, task.SchemaVersion = protocol.PromptVersion, scheduler.MarkdownSchema
		if cfg.Custom != nil {
			task.PromptMode, task.PromptName, task.PromptText = cfg.Custom.Mode, cfg.Custom.Name, cfg.Custom.Text
		}
		if !attach {
			inputs[protocol.PDFName] = pdf
		}
	} else {
		task.Prompt, task.Schema = transcript.WholePrompt, json.RawMessage(transcript.WholeSchema)
		task.SchemaVersion = "ev02-page-transcriptions/v2"
		task.PromptVersion = task.SchemaVersion
		inputs["paper.pdf"], inputs["paper.txt"] = pdf, []byte(all.String())
	}
	if err := addCalls(stage, run, &plan, cfg, task, inputs); err != nil {
		return draft, err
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
func (cfg Config) validateCounts() error {
	if len(cfg.Routes) == 0 || len(cfg.Routes) > 5 || cfg.Repeats < 1 || cfg.Repeats > 5 || !vote.ValidCount(len(cfg.Routes)*cfg.Repeats) {
		return fmt.Errorf("select 1, 3 or 5 whole-paper calls")
	}
	return nil
}
func addCalls(root, run string, p *scheduler.Plan, cfg Config, task scheduler.Call, files map[string][]byte) error {
	for _, r := range cfg.Routes {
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
		for range cfg.Repeats {
			id := fmt.Sprintf("%s-%06d", p.RunID, len(p.Calls)+1)
			c := task
			c.ID, c.Dir, c.TaskKind, c.TaskRef = id, filepath.Join(run, "calls", id, "work"), wholePaper, p.PaperDigest
			c.Profile, c.Account, c.Executable, c.ExecutableSHA256 = r.Profile, r.Account, path, fp.SHA256
			c.Inputs = map[string]string{}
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
