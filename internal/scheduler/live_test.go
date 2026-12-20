package scheduler

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestConcurrencyChangesWithoutRestart(t *testing.T) {
	f := setup(t, "touch started; exec sleep 60", 3, 1, 3)
	f.enqueue(t)
	f.started(t, 0)
	running := func() string { return f.one(t, "SELECT count(*) FROM jobs WHERE state='running'") }
	if running() != "1" {
		t.Fatal(running())
	}
	if err := f.SetConcurrency(0); err == nil {
		t.Fatal("accepted 0")
	}
	// Raising the limit starts the next call at once.
	if err := f.SetConcurrency(2); err != nil {
		t.Fatal(err)
	}
	f.started(t, 1)
	// Lowering it cancels nothing.
	if err := f.SetConcurrency(1); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	if running() != "2" {
		t.Fatalf("running calls changed: %s", running())
	}
	// It only limits new calls: the third waits until both have ended.
	f.CancelCall("call-0")
	until(t, func() bool { return f.one(t, "SELECT state FROM jobs WHERE call_id='call-0'") != "running" })
	time.Sleep(100 * time.Millisecond)
	if _, err := os.Stat(filepath.Join(f.root, f.plan.Calls[2].Dir, "started")); err == nil {
		t.Fatal("third call started while one call still ran")
	}
	f.CancelCall("call-1")
	f.started(t, 2)
}

func TestRunSummariesCountPipelines(t *testing.T) {
	f := setup(t, "touch started; exec sleep 60", 2, 1, 2)
	f.enqueue(t)
	f.started(t, 0)
	runs, err := f.RunSummaries(t.Context())
	if err != nil || len(runs) != 1 || !runs[0].Active || runs[0].Finished() {
		t.Fatalf("%+v %v", runs, err)
	}
}
