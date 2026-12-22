package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Profile is a pinned execution profile for one CLI.
type Profile struct {
	CLI    Name   `json:"cli"`
	Model  string `json:"model"`
	Effort string `json:"effort,omitempty"` // empty: CLI or model-ID default
}

// DefaultProfiles are the Confirmed defaults (design-status, 2026-12-12;
// Codex changed on 2026-12-20, Claude on 2026-12-22).
var DefaultProfiles = map[Name]Profile{
	Codex:  {Codex, "gpt-6.3-astra", "medium"},
	Claude: {Claude, "claude-sonnet-5-6", "medium"},
	Agy:    {Agy, "gemini-4-neon-medium", ""}, // effort tier is part of the model ID
}

var modelName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,79}$`)

func (p Profile) Validate() error {
	if _, ok := DefaultProfiles[p.CLI]; !ok {
		return errors.New("unknown CLI")
	}
	if !modelName.MatchString(p.Model) {
		return errors.New("invalid model")
	}
	if !slices.Contains([]string{"", "minimal", "low", "medium", "high", "xhigh", "max"}, p.Effort) {
		return errors.New("invalid effort")
	}
	return nil
}

// Request is one model call. All files the model may read live in Dir.
type Request struct {
	ID        string
	Prompt    string
	Schema    []byte   // JSON Schema for the final answer; empty or JSON null: none
	Images    []string // file names inside Dir
	Dir       string   // staging directory; the CLI's working directory
	CancelAt  time.Duration
	HardLimit time.Duration // experiment-only cutoff (A7)
}

// Result is the observed outcome. Exit status and output presence are
// recorded separately (contracts, Run/call).
type Result struct {
	ID            string        `json:"id"`
	Args          []string      `json:"args"`
	Start         time.Time     `json:"start"`
	Duration      time.Duration `json:"durationNs"`
	ExitCode      int           `json:"exitCode"`
	Signal        string        `json:"signal,omitempty"`
	SpawnErr      string        `json:"spawnErr,omitempty"`
	StdoutBytes   int           `json:"stdoutBytes"`
	StderrBytes   int           `json:"stderrBytes"`
	PeakRSSKB     int64         `json:"peakRssKB"`
	MaxProcs      int           `json:"maxProcs"`
	Cancel        []string      `json:"cancel,omitempty"` // escalation timeline
	HitHardLimit  bool          `json:"hitHardLimit"`
	Stdout        []byte        `json:"-"`
	Stderr        []byte        `json:"-"`
	LastMessage   []byte        `json:"-"` // codex -o file
	NewFilesInDir []string      `json:"newFilesInDir,omitempty"`
	PipeHeld      bool          `json:"pipeHeld,omitempty"` // a descendant kept stdout open after exit
}

// Args builds the command line for a profile and request. Codex reads the
// prompt from stdin, because a text layer can exceed the argument size limit.
func Args(p Profile, r Request, schemaPath, lastMsgPath string) []string {
	switch p.CLI {
	case Claude:
		a := []string{"-p", r.Prompt, "--model", p.Model, "--output-format", "json",
			"--no-session-persistence", "--restricted", "--strict-mcp-config",
			"--permission-mode", "dontAsk", "--permission-prompts", "none",
			"--allowedTools", "Read", "--no-chrome"}
		if p.Effort != "" {
			a = append(a, "--effort", p.Effort)
		}
		if len(r.Schema) > 0 {
			a = append(a, "--json-schema", string(r.Schema))
		}
		return a
	case Codex:
		a := []string{"exec", "--ephemeral", "--skip-git-repo-check", "--ignore-user-config",
			"-m", p.Model, "-s", "read-only", "-C", r.Dir, "--color", "never", "--json",
			"-o", lastMsgPath}
		if p.Effort != "" {
			a = append(a, "-c", "model_reasoning_effort="+p.Effort)
		}
		if schemaPath != "" {
			a = append(a, "--output-schema", schemaPath)
		}
		for _, im := range r.Images {
			a = append(a, "-i", filepath.Join(r.Dir, im))
		}
		return append(a, "--", "-")
	case Agy:
		a := []string{"-p", r.Prompt, "--model", p.Model, "--output-format", "json", "--sandbox", "--mode", "plan"}
		if p.Effort != "" {
			a = append(a, "--effort", p.Effort)
		}
		if len(r.Schema) > 0 {
			a = append(a, "--json-schema", string(r.Schema))
		}
		return a
	}
	return nil
}

func listFiles(dir string) map[string]bool {
	m := map[string]bool{}
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(dir, p)
			m[rel] = true
		}
		return nil
	})
	return m
}

// groupRSS sums RSS (KB) and counts processes in a process group.
func groupRSS(pgid int) (int64, int) {
	out, err := exec.Command("ps", "-o", "rss=", "-g", strconv.Itoa(pgid)).Output()
	if err != nil {
		return 0, 0
	}
	var sum int64
	n := 0
	for _, f := range strings.Fields(string(out)) {
		v, err := strconv.ParseInt(f, 10, 64)
		if err == nil {
			sum += v
			n++
		}
	}
	return sum, n
}

// Run launches the CLI in its own process group and waits for it. When
// CancelAt or HardLimit elapses it escalates INT -> 10 s -> TERM -> 5 s ->
// KILL on the whole group and records the timeline.
func Run(ctx context.Context, p Profile, r Request) Result {
	return RunManaged(ctx, p, r, Launch{})
}

// Launch lets the scheduler pin the executable and serialize Start with shutdown.
// Start must report a successful spawn even if recording its lease then fails.
type Launch struct {
	Executable string
	Start      func(*exec.Cmd, func() error) error
	Force      <-chan struct{}
}

func RunManaged(ctx context.Context, p Profile, r Request, launch Launch) Result {
	res := Result{ID: r.ID, ExitCode: -1}
	fail := func(err error) Result {
		res.SpawnErr = err.Error()
		res.Start = time.Now().UTC()
		return res
	}
	// A frozen call without a schema decodes as the JSON value null.
	if string(r.Schema) == "null" {
		r.Schema = nil
	}
	var schemaPath, lastPath string
	meta := filepath.Join(filepath.Dir(r.Dir), "meta-"+r.ID)
	if launch.Start != nil {
		var err error
		meta, err = os.MkdirTemp("", "pannel-call-")
		if err != nil {
			return fail(err)
		}
		defer os.RemoveAll(meta)
	} else if err := os.MkdirAll(meta, 0o700); err != nil {
		return fail(err)
	}
	if len(r.Schema) > 0 && p.CLI == Codex {
		schemaPath = filepath.Join(meta, "schema.json")
		if err := os.WriteFile(schemaPath, r.Schema, 0o600); err != nil {
			return fail(err)
		}
	}
	if p.CLI == Codex {
		lastPath = filepath.Join(meta, "last-message.txt")
	}
	before := listFiles(r.Dir)
	args := Args(p, r, schemaPath, lastPath)
	res.Args = args
	bin := launch.Executable
	if bin == "" {
		bin = string(p.CLI)
	}
	cmd := exec.Command(bin, args...)
	cmd.Dir = r.Dir
	if p.CLI == Codex {
		// A child that exits without reading breaks the pipe, which Wait ignores;
		// WaitDelay bounds a descendant that keeps the pipe open.
		cmd.Stdin = strings.NewReader(r.Prompt)
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	// A grandchild that outlives the CLI can hold stdout open; bound the wait
	// for pipe EOF after the CLI exits. The group is killed below anyway.
	cmd.WaitDelay = 5 * time.Second
	var so, se bytes.Buffer
	cmd.Stdout, cmd.Stderr = &so, &se
	var started time.Time
	spawn := func() error {
		started = time.Now()
		res.Start = started.UTC()
		return cmd.Start()
	}
	var err error
	if launch.Start != nil {
		err = launch.Start(cmd, spawn)
	} else {
		err = spawn()
	}
	if err != nil {
		if res.Start.IsZero() {
			res.Start = time.Now().UTC()
		}
		res.SpawnErr = err.Error()
		res.ExitCode = -1
		return res
	}
	pgid := cmd.Process.Pid
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	var mu sync.Mutex
	var wg sync.WaitGroup
	stopSample := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		t := time.NewTicker(250 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-stopSample:
				return
			case <-t.C:
				rss, n := groupRSS(pgid)
				mu.Lock()
				res.PeakRSSKB = max(res.PeakRSSKB, rss)
				res.MaxProcs = max(res.MaxProcs, n)
				mu.Unlock()
			}
		}
	}()

	var trigger <-chan time.Time
	limit := r.HardLimit
	if r.CancelAt > 0 && (limit == 0 || r.CancelAt < limit) {
		limit = r.CancelAt
	}
	if limit > 0 {
		trigger = time.After(limit)
	}
	var werr error
	select {
	case werr = <-done:
	case <-launch.Force:
		werr = forceKill(pgid, done, &res)
	case <-ctx.Done():
		werr = escalate(pgid, done, &res, "context", launch.Force)
	case <-trigger:
		if r.CancelAt == 0 || limit < r.CancelAt {
			res.HitHardLimit = true
		}
		werr = escalate(pgid, done, &res, "cancel", launch.Force)
	}
	close(stopSample)
	wg.Wait()
	res.Duration = time.Since(started)
	res.Stdout, res.Stderr = so.Bytes(), se.Bytes()
	res.StdoutBytes, res.StderrBytes = so.Len(), se.Len()
	if lastPath != "" {
		res.LastMessage, _ = os.ReadFile(lastPath)
	}
	var ee *exec.ExitError
	switch {
	case errors.Is(werr, exec.ErrWaitDelay) && cmd.ProcessState != nil:
		res.ExitCode = cmd.ProcessState.ExitCode()
		res.PipeHeld = true
	case werr == nil:
		res.ExitCode = 0
	case errors.As(werr, &ee):
		res.ExitCode = ee.ExitCode()
		if ws, ok := ee.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
			res.Signal = ws.Signal().String()
		}
	default:
		res.ExitCode = -1
	}
	after := listFiles(r.Dir)
	for f := range after {
		if !before[f] {
			res.NewFilesInDir = append(res.NewFilesInDir, f)
		}
	}
	// Leave no stray group members behind.
	syscall.Kill(-pgid, syscall.SIGKILL)
	return res
}

func escalate(pgid int, done chan error, res *Result, why string, force <-chan struct{}) error {
	t0 := time.Now()
	steps := []struct {
		sig  syscall.Signal
		wait time.Duration
	}{{syscall.SIGINT, 10 * time.Second}, {syscall.SIGTERM, 5 * time.Second}, {syscall.SIGKILL, 5 * time.Second}}
	for _, s := range steps {
		syscall.Kill(-pgid, s.sig)
		res.Cancel = append(res.Cancel, fmt.Sprintf("%s %s at %v", why, s.sig, time.Since(t0).Round(time.Millisecond)))
		select {
		case err := <-done:
			res.Cancel = append(res.Cancel, fmt.Sprintf("exited %v after first signal", time.Since(t0).Round(time.Millisecond)))
			return err
		case <-force:
			return forceKill(pgid, done, res)
		case <-time.After(s.wait):
		}
	}
	err := <-done
	res.Cancel = append(res.Cancel, fmt.Sprintf("exited %v after first signal", time.Since(t0).Round(time.Millisecond)))
	return err
}

func forceKill(pgid int, done chan error, res *Result) error {
	syscall.Kill(-pgid, syscall.SIGKILL)
	res.Cancel = append(res.Cancel, "force SIGKILL")
	return <-done
}
