package scheduler

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
)

type fixture struct {
	*Scheduler
	root, bin string
	plan      Plan
}

func write(t *testing.T, path string, data []byte, perm os.FileMode) string {
	t.Helper()
	if err := os.WriteFile(path, data, perm); err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func setup(t *testing.T, body string, count, global, per int) *fixture {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(root, "fake-provider")
	hash := write(t, bin, []byte(`#!/bin/sh
case "$1" in
 --version) echo v1; exit 0;;
 auth) echo '{"loggedIn":true,"authMethod":"test"}'; exit 0;;
esac
`+body+"\n"), 0700)
	db, err := sqlite.Open(t.Context(), filepath.Join(root, "app.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	cfg := Config{Root: root, Concurrency: global, PerCLI: map[cli.Name]int{cli.Claude: per}, Routes: map[cli.Name]Route{cli.Claude: {
		Executable: bin, Verify: func(context.Context, Call) error { return nil }, Validate: func(_ Call, b json.RawMessage) bool {
			var v struct{ OK bool }
			return json.Unmarshal(b, &v) == nil && v.OK
		}}}}
	s, err := Open(db, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		s.ForceStop()
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	f := &fixture{Scheduler: s, root: root, bin: bin, plan: Plan{RunID: "run"}}
	for i := range count {
		id := fmt.Sprintf("call-%d", i)
		dir := filepath.Join("runs", "run", "calls", id, "work")
		if err := os.MkdirAll(filepath.Join(root, dir), 0700); err != nil {
			t.Fatal(err)
		}
		input := write(t, filepath.Join(root, dir, "input"), []byte("document"), 0600)
		f.plan.Calls = append(f.plan.Calls, Call{ID: id, Dir: dir, Profile: cli.DefaultProfiles[cli.Claude], Executable: bin, ExecutableSHA256: hash, Account: cli.Snapshot{CLI: cli.Claude, Version: "v1", LoggedIn: true, AuthMethod: "test"}, Inputs: map[string]string{"input": input}, TaskKind: "page"})
	}
	f.record(t, true)
	return f
}
func (f *fixture) record(t *testing.T, approved bool) {
	t.Helper()
	b, err := json.Marshal(f.plan)
	if err != nil {
		t.Fatal(err)
	}
	digest := write(t, filepath.Join(f.root, "plan.json"), b, 0600)
	b, err = json.Marshal(Approval{f.plan.RunID, digest, approved})
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(f.root, "approval.json"), b, 0600)
}
func (f *fixture) enqueue(t *testing.T) {
	t.Helper()
	if err := f.Enqueue(t.Context(), "plan.json", "approval.json"); err != nil {
		t.Fatal(err)
	}
}
func (f *fixture) one(t *testing.T, q string) string {
	t.Helper()
	var val string
	if err := f.db.Reader().QueryRow(q).Scan(&val); err != nil {
		t.Fatal(err)
	}
	return val
}
func until(t *testing.T, fn func() bool) {
	t.Helper()
	deadline := time.Now().Add(18 * time.Second)
	for !fn() {
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for scheduler")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
func (f *fixture) done(t *testing.T, n int) {
	t.Helper()
	until(t, func() bool {
		p := f.Snapshot()
		if p.Phase == "error" {
			t.Fatal(p)
		}
		return p.Done == n
	})
}
func (f *fixture) started(t *testing.T, i int) {
	t.Helper()
	until(t, func() bool {
		_, err := os.Stat(filepath.Join(f.root, f.plan.Calls[i].Dir, "started"))
		return err == nil
	})
}

func TestApproval(t *testing.T) {
	for _, mode := range []string{"missing", "denied", "stale"} {
		t.Run(mode, func(t *testing.T) {
			f := setup(t, "touch started", 1, 1, 1)
			switch mode {
			case "missing":
				if err := os.Remove(filepath.Join(f.root, "approval.json")); err != nil {
					t.Fatal(err)
				}
			case "denied":
				f.record(t, false)
			case "stale":
				f.plan.Calls[0].Prompt = "changed"
				b, _ := json.Marshal(f.plan)
				write(t, filepath.Join(f.root, "plan.json"), b, 0600)
			}
			if err := f.Enqueue(t.Context(), "plan.json", "approval.json"); err == nil {
				t.Fatal("unapproved plan accepted")
			}
			if f.one(t, "SELECT count(*) FROM jobs") != "0" || f.Snapshot().Phase != "idle" {
				t.Fatal("unapproved queue entry")
			}
		})
	}
}
func TestGate(t *testing.T) {
	for _, mode := range []string{"executable", "version", "input", "symlink", "approval"} {
		t.Run(mode, func(t *testing.T) {
			f := setup(t, `touch started; exec sleep 60`, 2, 1, 1)
			if mode == "version" {
				f.plan.Calls[1].Account.Version = "obsolete"
				f.record(t, true)
			}
			f.enqueue(t)
			f.started(t, 0)
			dir := filepath.Join(f.root, f.plan.Calls[1].Dir)
			switch mode {
			case "executable":
				write(t, f.bin, []byte(probe("v2", true)+"touch started\n"), 0700)
			case "input":
				write(t, filepath.Join(dir, "input"), []byte("changed"), 0600)
			case "symlink":
				if err := os.Rename(dir, dir+".moved"); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(dir+".moved", dir); err != nil {
					t.Fatal(err)
				}
			case "approval":
				f.record(t, false)
			}
			if !f.CancelCall("call-0") {
				t.Fatal("cancel failed")
			}
			// A CLI change pauses the call for the user's decision (decision A);
			// an integrity failure holds it.
			if mode == "executable" || mode == "version" {
				until(t, func() bool { p := f.Snapshot(); return p.Done == 1 && p.CallsPaused == 1 })
				if state := f.one(t, "SELECT state FROM jobs WHERE call_id='call-1'"); state != "change_paused" {
					t.Fatal(state)
				}
				if f.one(t, "SELECT count(*) FROM process_leases WHERE call_id='call-1'") != "0" {
					t.Fatal("paused call kept a lease")
				}
				pauses, err := f.Pauses(t.Context())
				if err != nil || len(pauses) != 1 || pauses[0].Calls != 1 || !strings.Contains(strings.Join(pauses[0].Reasons, ","), "version changed") {
					t.Fatal(pauses, err)
				}
			} else {
				f.done(t, 2)
				if state := f.one(t, "SELECT state FROM jobs WHERE call_id='call-1'"); state != "held" {
					t.Fatal(state)
				}
				if f.one(t, "SELECT pid IS NULL FROM process_leases WHERE call_id='call-1'") != "1" {
					t.Fatal("unexpected spawn")
				}
			}
			if _, err := os.Stat(filepath.Join(dir, "started")); !os.IsNotExist(err) {
				t.Fatal("fake entered")
			}
		})
	}
}
func TestTiming(t *testing.T) {
	for _, tc := range []struct{ name, body, outcome string }{
		{"usable", `echo '{"structured_output":{"ok":true}}'; exit 3`, "usable"},
		{"invalid", `echo '{"result":"{}"}'`, "invalid"},
		{"malformed", `echo '{broken'`, "invalid"},
		{"empty", "exit 0", "absent"}, {"envelope", `echo '{"result":""}'`, "absent"},
		{"spawn", "exit 0", "spawn_failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := setup(t, tc.body, 1, 1, 1)
			if tc.name == "spawn" {
				f.plan.Calls[0].Prompt = strings.Repeat("p", 2<<20)
				f.record(t, true)
			}
			f.enqueue(t)
			f.done(t, 1)
			if got := f.one(t, "SELECT schema||'/'||outcome FROM call_timings"); got != "call-timing/v1/"+tc.outcome {
				t.Fatal(got)
			}
			if tc.outcome == "usable" && (f.Snapshot().CallsWaiting != 1 || f.one(t, "SELECT exit_code FROM call_timings") != "3") {
				t.Fatal(f.Snapshot())
			}
			// The run clock stops at the last finished call (defect F5).
			if tc.outcome == "usable" {
				first := f.Snapshot().ElapsedS
				time.Sleep(30 * time.Millisecond)
				if p := f.Snapshot(); p.Phase != "waiting" || p.ElapsedS != first || first <= 0 {
					t.Fatal(p, first)
				}
			}
		})
	}
}

// The answer of a Markdown call is text: it needs no JSON check, but the
// route's validator still decides, and an invalid answer stays readable.
func TestMarkdownOutcome(t *testing.T) {
	for _, tc := range []struct{ name, body, outcome, payload string }{
		{"usable", `echo '{"result":"# Title\\n","structured_output":{"ok":true}}'`, "usable", "# Title"},
		{"invalid", `echo '{"result":"no title"}'`, "invalid", "no title"},
		{"not JSON", `echo 'Error: overloaded'`, "invalid", "Error: overloaded"},
		{"empty", `echo '{"result":""}'`, "absent", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := setup(t, tc.body, 1, 1, 1)
			route := f.cfg.Routes[cli.Claude]
			route.Validate = func(_ Call, b json.RawMessage) bool { return strings.HasPrefix(string(b), "# ") }
			f.cfg.Routes[cli.Claude] = route
			f.plan.PaperDigest, f.plan.PageCount = "paper", 1
			f.plan.Calls[0].SchemaVersion = MarkdownSchema
			f.record(t, true)
			f.enqueue(t)
			f.done(t, 1)
			runs, err := f.BenchmarkResults(t.Context())
			if err != nil || len(runs) != 1 {
				t.Fatal(runs, err)
			}
			if c := runs[0].Calls[0]; c.Outcome != tc.outcome || c.Payload != tc.payload {
				t.Fatalf("%+v", c)
			}
		})
	}
}
func TestLimitsAndShutdown(t *testing.T) {
	for _, tc := range []struct {
		name              string
		global, per, want int
		force             bool
	}{{"global", 1, 3, 1, false}, {"per-cli", 3, 2, 2, true}} {
		t.Run(tc.name, func(t *testing.T) {
			body := "touch started; exec sleep 60"
			if tc.force {
				body = "trap '' INT TERM; " + body
			}
			f := setup(t, body, 3, tc.global, tc.per)
			f.enqueue(t)
			for i := range tc.want {
				f.started(t, i)
			}
			p := f.Snapshot()
			if p.Phase != "processing" || p.CallElapsedS <= 0 || p.Current == "" || p.Planned != 3 {
				t.Fatal(p)
			}
			if got := f.one(t, "SELECT count(*) FROM jobs WHERE state='running'"); got != fmt.Sprint(tc.want) {
				t.Fatal(got)
			}
			start := time.Now()
			if tc.force {
				f.ForceStop()
			}
			f.StopOrderly(t.Context())
			if time.Since(start) > 4*time.Second {
				t.Fatal("shutdown stalled")
			}
			if got := f.one(t, "SELECT count(*) FROM jobs WHERE state='paused'"); got != fmt.Sprint(3-tc.want) {
				t.Fatal(got)
			}
			if got := f.one(t, "SELECT count(*) FROM call_timings WHERE outcome='cancelled'"); got != fmt.Sprint(tc.want) {
				t.Fatal(got)
			}
			if f.Snapshot().Phase != "stopped" {
				t.Fatal(f.Snapshot())
			}
		})
	}
}
func TestCancelEscalates(t *testing.T) {
	f := setup(t, `trap '' INT; touch started; exec sleep 60`, 1, 1, 1)
	f.enqueue(t)
	f.started(t, 0)
	start := time.Now()
	if f.CancelCall("other") || !f.CancelCall("call-0") {
		t.Fatal("cancel targeting")
	}
	f.done(t, 1)
	if time.Since(start) < 10*time.Second || f.one(t, "SELECT outcome FROM call_timings") != "cancelled" || !strings.Contains(f.one(t, "SELECT observation FROM jobs"), "terminated") {
		t.Fatal("missing TERM escalation")
	}
}

// probe returns a fake provider header that answers the account probes.
func probe(version string, loggedIn bool) string {
	return fmt.Sprintf(`#!/bin/sh
case "$1" in
 --version) echo %s; exit 0;;
 auth) echo '{"loggedIn":%t,"authMethod":"test"}'; exit 0;;
esac
`, version, loggedIn)
}

// pausedRun approves three calls whose planned CLI version is v0 while the
// installed CLI reports v1, so the first claim pauses all three.
func pausedRun(t *testing.T) (*fixture, Pause) {
	t.Helper()
	f := setup(t, `echo '{"structured_output":{"ok":true}}'`, 3, 1, 1)
	for i := range f.plan.Calls {
		f.plan.Calls[i].Account.Version = "v0"
	}
	f.record(t, true)
	f.enqueue(t)
	until(t, func() bool { return f.Snapshot().CallsPaused == 3 })
	if p := f.Snapshot(); p.Phase != "waiting" || p.Done != 0 || p.Planned != 3 {
		t.Fatal(p)
	}
	pauses, err := f.Pauses(t.Context())
	if err != nil || len(pauses) != 1 || pauses[0].Calls != 3 || pauses[0].CLI != cli.Claude || pauses[0].Reasons[0] != "version changed v0 -> v1" {
		t.Fatal(pauses, err)
	}
	return f, pauses[0]
}

func TestChangePause(t *testing.T) {
	t.Run("continue", func(t *testing.T) {
		f, p := pausedRun(t)
		if err := f.ResolvePause(t.Context(), p.ID, true); err != nil {
			t.Fatal(err)
		}
		f.done(t, 3)
		if got := f.one(t, "SELECT group_concat(DISTINCT cli_version) FROM call_timings"); got != "v1" {
			t.Fatalf("calls must record the accepted version: %s", got)
		}
		if f.one(t, "SELECT state FROM change_pauses") != "continued" || f.Snapshot().CallsPaused != 0 {
			t.Fatal("pause not closed")
		}
		if err := f.ResolvePause(t.Context(), p.ID, true); err != ErrNoPause {
			t.Fatal(err)
		}
	})
	t.Run("cancel", func(t *testing.T) {
		f, p := pausedRun(t)
		if err := f.ResolvePause(t.Context(), p.ID, false); err != nil {
			t.Fatal(err)
		}
		if s := f.Snapshot(); s.Done != 3 || s.CallsPaused != 0 {
			t.Fatal(s)
		}
		if f.one(t, "SELECT count(*) FROM call_timings WHERE outcome='cancelled'") != "3" || f.one(t, "SELECT count(*) FROM jobs WHERE state='cancelled'") != "3" {
			t.Fatal("cancelled calls not recorded as missing")
		}
	})
	t.Run("changed again", func(t *testing.T) {
		f, p := pausedRun(t)
		write(t, f.bin, []byte(probe("v2", true)+`echo '{"structured_output":{"ok":true}}'`+"\n"), 0700)
		if err := f.ResolvePause(t.Context(), p.ID, true); !errors.Is(err, ErrPauseChanged) {
			t.Fatal(err)
		}
		pauses, _ := f.Pauses(t.Context())
		if len(pauses) != 1 || !strings.Contains(strings.Join(pauses[0].Reasons, ","), "v0 -> v2") || f.Snapshot().CallsPaused != 3 {
			t.Fatal(pauses)
		}
		if err := f.ResolvePause(t.Context(), p.ID, true); err != nil {
			t.Fatal(err)
		}
		f.done(t, 3)
		if got := f.one(t, "SELECT group_concat(DISTINCT cli_version) FROM call_timings"); got != "v2" {
			t.Fatal(got)
		}
	})
	t.Run("logged out", func(t *testing.T) {
		f, p := pausedRun(t)
		write(t, f.bin, []byte(probe("v1", false)), 0700)
		var blocked PauseBlocked
		if err := f.ResolvePause(t.Context(), p.ID, true); !errors.As(err, &blocked) || !strings.Contains(err.Error(), "not logged in") {
			t.Fatal(err)
		}
	})
	t.Run("unsupported version", func(t *testing.T) {
		f, p := pausedRun(t)
		route := f.cfg.Routes[cli.Claude]
		route.Verify = func(_ context.Context, c Call) error {
			if c.Account.Version != "v0" {
				return errors.New("unsupported route version")
			}
			return nil
		}
		f.cfg.Routes[cli.Claude] = route
		var blocked PauseBlocked
		if err := f.ResolvePause(t.Context(), p.ID, true); !errors.As(err, &blocked) || !strings.Contains(err.Error(), "does not support claude v1") {
			t.Fatal(err)
		}
	})
	t.Run("restart", func(t *testing.T) {
		f, p := pausedRun(t)
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		s, err := Open(f.db, f.cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		if snap := s.Snapshot(); snap.CallsPaused != 3 || snap.Planned != 3 || snap.Phase != "waiting" {
			t.Fatal(snap)
		}
		if err := s.ResolvePause(t.Context(), p.ID, true); err != nil {
			t.Fatal(err)
		}
		until(t, func() bool { return s.Snapshot().Done == 3 })
		if snap := s.Snapshot(); snap.Planned != 3 {
			t.Fatal(snap)
		}
	})
}

func TestRecovery(t *testing.T) {
	f := setup(t, "touch started", 1, 1, 1)
	if _, err := Open(f.db, f.cfg); err == nil {
		t.Fatal("live owner displaced")
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	err := f.db.Write(t.Context(), func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO app_sessions(id,state,started_at) VALUES('old','active','yesterday');
 INSERT INTO approved_plans VALUES('old-run','plan','digest','approval','digest');
 INSERT INTO jobs(call_id,run_id,owner,state) VALUES('before','old-run','old','dispatching'),('after','old-run','old','running'),('later','old-run','old','queued');
 INSERT INTO process_leases(call_id,session_id,claimed_at,state) VALUES('before','old','then','dispatching'),('after','old','then','running');`)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	s, err := Open(f.db, f.cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if s.Snapshot().Phase != "idle" || f.one(t, "SELECT count(*) FROM jobs WHERE observation='execution_unknown'") != "2" || f.one(t, "SELECT count(*) FROM process_leases WHERE state='interrupted'") != "2" || f.one(t, "SELECT state FROM jobs WHERE call_id='later'") != "paused" || f.one(t, "SELECT count(*) FROM call_timings") != "0" {
		t.Fatal("incorrect recovery")
	}
}

func TestExplicitContinuation(t *testing.T) {
	f := setup(t, `case "$PWD" in */call-0/work) touch started; exec sleep 60;; esac
 echo '{"structured_output":{"ok":true},"usage":{"tokens":3}}'`, 2, 1, 1)
	f.enqueue(t)
	f.started(t, 0)
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	s, err := Open(f.db, f.cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if s.Snapshot().Phase != "idle" {
		t.Fatal(s.Snapshot())
	}
	if err := s.Continue(t.Context(), "run"); err != nil {
		t.Fatal(err)
	}
	until(t, func() bool { return s.Snapshot().Done == 1 })
	if err := s.Continue(t.Context(), "run"); err == nil {
		t.Fatal("completed plan resumed")
	}
	if got := f.one(t, "SELECT usage_source FROM call_timings WHERE call_id='call-1'"); got != "reported" {
		t.Fatal(got)
	}
	b, err := os.ReadFile(filepath.Join(f.root, filepath.Dir(f.plan.Calls[1].Dir), "observation.json"))
	var record struct{ Payload string }
	if err != nil || json.Unmarshal(b, &record) != nil || record.Payload != `{"ok":true}` {
		t.Fatalf("missing saved payload: %s %v", b, err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(f.db, f.cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if reopened.Snapshot().CallsWaiting != 1 {
		t.Fatal("lost pending review")
	}
	if err := reopened.ReviewResolved(t.Context(), "call-1"); err != nil || reopened.Snapshot().CallsWaiting != 0 {
		t.Fatal("review projection", err)
	}
}
