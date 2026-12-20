package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeCLI installs a shell script named claude and codex first on PATH.
func fakeCLI(t *testing.T, body string) string {
	t.Helper()
	bin := t.TempDir()
	for _, name := range []Name{Claude, Codex} {
		os.WriteFile(filepath.Join(bin, string(name)), []byte("#!/bin/sh\n"+body+"\n"), 0o755)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	work := filepath.Join(t.TempDir(), "work")
	os.MkdirAll(work, 0o755)
	return work
}

func TestRunCapturesExitAndFiles(t *testing.T) {
	work := fakeCLI(t, `echo '{"ok":true}'; echo warn >&2; echo x > made.txt; exit 3`)
	r := Run(context.Background(), DefaultProfiles[Claude], Request{ID: "a", Prompt: "p", Dir: work})
	if r.ExitCode != 3 || r.StdoutBytes == 0 || r.StderrBytes == 0 || len(r.NewFilesInDir) != 1 {
		t.Fatalf("%+v", r)
	}
	if !strings.Contains(strings.Join(r.Args, " "), "--model claude-sonnet-5-5") {
		t.Fatalf("args %v", r.Args)
	}
}

func TestCodexPromptOnStdin(t *testing.T) {
	prompt := strings.Repeat("text layer ", 200_000) // above the macOS argument limit
	work := fakeCLI(t, `cat > prompt.txt`)
	r := Run(context.Background(), DefaultProfiles[Codex], Request{ID: "a", Prompt: prompt, Schema: []byte("null"), Dir: work})
	got, err := os.ReadFile(filepath.Join(work, "prompt.txt"))
	if err != nil || string(got) != prompt || r.ExitCode != 0 || r.SpawnErr != "" {
		t.Fatalf("%v, %d of %d bytes, %+v", err, len(got), len(prompt), r)
	}
	if args := strings.Join(r.Args, " "); !strings.HasSuffix(args, " -- -") || strings.Contains(args, "--output-schema") {
		t.Fatalf("args %v", r.Args)
	}
	// A child that never reads stdin must neither hang nor fail the call.
	work = fakeCLI(t, `exit 0`)
	r = Run(context.Background(), DefaultProfiles[Codex], Request{ID: "b", Prompt: prompt, Dir: work})
	if r.ExitCode != 0 || r.PipeHeld || r.Duration > 2*time.Second {
		t.Fatalf("unread stdin: %+v", r)
	}
	work = fakeCLI(t, `exec sleep 60`)
	r = Run(context.Background(), DefaultProfiles[Codex], Request{ID: "c", Prompt: prompt, Dir: work, CancelAt: 300 * time.Millisecond})
	if r.Signal == "" || r.Duration > 2*time.Second {
		t.Fatalf("cancel with unread stdin: %+v", r)
	}
}

func TestCancelEscalation(t *testing.T) {
	if testing.Short() {
		t.Skip("10 s escalation")
	}
	work := fakeCLI(t, `trap '' INT; sleep 60 & wait`)
	start := time.Now()
	r := Run(context.Background(), DefaultProfiles[Claude], Request{ID: "b", Prompt: "p", Dir: work, CancelAt: 300 * time.Millisecond})
	el := time.Since(start)
	if r.Signal == "" || el < 10*time.Second || el > 14*time.Second {
		t.Fatalf("elapsed %v result %+v", el, r)
	}
	t.Logf("timeline %v signal=%s", r.Cancel, r.Signal)
	work = fakeCLI(t, `sleep 60`)
	start = time.Now()
	r = Run(context.Background(), DefaultProfiles[Claude], Request{ID: "c", Prompt: "p", Dir: work, CancelAt: 300 * time.Millisecond})
	if el := time.Since(start); el > 2*time.Second {
		t.Fatalf("INT not honored quickly: %v %v", el, r.Cancel)
	}
	t.Logf("timeline %v signal=%s", r.Cancel, r.Signal)
	// An orphaned grandchild that ignores INT must not block Wait for long.
	work = fakeCLI(t, `sleep 60 & exit 0`)
	start = time.Now()
	r = Run(context.Background(), DefaultProfiles[Claude], Request{ID: "d", Prompt: "p", Dir: work})
	if el := time.Since(start); el > 7*time.Second || r.ExitCode != 0 || !r.PipeHeld {
		t.Fatalf("orphan held the pipe: %v %+v", el, r)
	}
	t.Logf("orphan case returned in %v", time.Since(start).Round(time.Millisecond))
}
