package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeCLI installs a shell script named claude first on PATH.
func fakeCLI(t *testing.T, body string) string {
	t.Helper()
	bin := t.TempDir()
	os.WriteFile(filepath.Join(bin, "claude"), []byte("#!/bin/sh\n"+body+"\n"), 0o755)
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
