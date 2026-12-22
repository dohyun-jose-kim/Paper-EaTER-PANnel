package paperfs

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
)

// ---- unit behavior ----

func TestAppendReplayAndConcurrency(t *testing.T) {
	p := filepath.Join(t.TempDir(), "events.jsonl")
	l, prior, err := OpenLog(p)
	if err != nil || len(prior) != 0 {
		t.Fatal(err, prior)
	}
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				if _, err := l.Append("t", map[string]int{"g": g, "i": i}); err != nil {
					t.Error(err)
				}
			}
		}(g)
	}
	wg.Wait()
	l.Close()
	res, err := Replay(p)
	if err != nil || len(res.Events) != 400 {
		t.Fatalf("events=%d err=%v", len(res.Events), err)
	}
	l2, prior, err := OpenLog(p)
	if err != nil || len(prior) != 400 {
		t.Fatal(err)
	}
	if seq, err := l2.Append("next", nil); err != nil || seq != 401 {
		t.Fatalf("seq=%d err=%v", seq, err)
	}
	l2.Close()
}

func TestTornTailAndCorruption(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "events.jsonl")
	good := `{"seq":1,"type":"a"}` + "\n" + `{"seq":2,"type":"b"}` + "\n"
	cases := []struct {
		name, body string
		want       error
	}{
		{"clean", good, nil},
		{"no newline", good + `{"seq":3,"ty`, ErrTornTail},
		{"bad last line", good + `{"seq":3,"ty` + "\n", ErrTornTail},
		{"bad middle line", `{"seq":1,"type":"a"}` + "\n" + "garbage\n" + `{"seq":2,"type":"b"}` + "\n", ErrCorruptLog},
		{"duplicate seq", good + `{"seq":2,"type":"b"}` + "\n", ErrSeqViolation},
		{"gap", good + `{"seq":4,"type":"d"}` + "\n", ErrSeqViolation},
	}
	for _, c := range cases {
		os.WriteFile(p, []byte(c.body), 0o600)
		_, err := Replay(p)
		if !errors.Is(err, c.want) {
			t.Errorf("%s: got %v want %v", c.name, err, c.want)
		}
		if c.want != nil {
			if _, _, err := OpenLog(p); err == nil {
				t.Errorf("%s: OpenLog accepted a damaged log", c.name)
			}
		}
	}
	os.WriteFile(p, []byte(good+`{"seq":3,"ty`), 0o600)
	q, err := QuarantineTail(p)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(q); string(b) != `{"seq":3,"ty` {
		t.Fatalf("quarantined %q", b)
	}
	if b, _ := os.ReadFile(p); string(b) != good {
		t.Fatalf("log after quarantine %q", b)
	}
}

func TestWriteAtomicAndExternalEdit(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "manifest.json")
	if err := WriteAtomic(p, []byte("v1"), 0o644); err != nil {
		t.Fatal(err)
	}
	fp, _ := FingerprintFile(p)
	if err := PublishIfUnchanged(p, fp, []byte("v2"), 0o644); err != nil {
		t.Fatal(err)
	}
	fp2, _ := FingerprintFile(p)
	os.WriteFile(p, []byte("edited outside"), 0o644) // external editor
	err := PublishIfUnchanged(p, fp2, []byte("v3"), 0o644)
	if !errors.Is(err, ErrExternalEdit) {
		t.Fatalf("got %v", err)
	}
	if b, _ := os.ReadFile(p); string(b) != "edited outside" {
		t.Fatalf("external edit overwritten: %q", b)
	}
	// Same size, different bytes is still detected.
	os.WriteFile(p, []byte("edited OUTSIDE"), 0o644)
	if err := PublishIfUnchanged(p, fp2, []byte("v3"), 0o644); !errors.Is(err, ErrExternalEdit) {
		t.Fatal("same-size edit not detected")
	}
	ents, _ := os.ReadDir(dir)
	if len(ents) != 1 {
		t.Fatalf("leftover files: %d", len(ents))
	}
}

// ---- crash harness ----

const envPoint, envDir = "PAPERFS_CRASH_POINT", "PAPERFS_CRASH_DIR"

// TestCrashChild runs only as a subprocess. It crashes with SIGKILL at the
// requested hit of a crash point and prints "ACK <seq>" after each
// acknowledged append.
func TestCrashChild(t *testing.T) {
	spec, dir := os.Getenv(envPoint), os.Getenv(envDir)
	if spec == "" {
		t.Skip("subprocess only")
	}
	name, nth, _ := strings.Cut(spec, "@")
	n, _ := strconv.Atoi(nth)
	count := 0
	crashPoint = func(p string) {
		if p == name {
			count++
			if count == n {
				syscall.Kill(os.Getpid(), syscall.SIGKILL)
				select {}
			}
		}
	}
	if strings.HasPrefix(name, "append:") {
		l, _, err := OpenLog(filepath.Join(dir, "events.jsonl"))
		if err != nil {
			fmt.Println("ERR", err)
			return
		}
		for i := 0; i < 5; i++ {
			seq, err := l.Append("e", map[string]int{"i": i})
			if err != nil {
				fmt.Println("ERR", err)
				return
			}
			fmt.Println("ACK", seq)
		}
		fmt.Println("DONE")
		return
	}
	if err := WriteAtomic(filepath.Join(dir, "doc.json"), bytes.Repeat([]byte("2"), 1<<16), 0o644); err != nil {
		fmt.Println("ERR", err)
	}
	fmt.Println("DONE")
}

func runCrashChild(t *testing.T, point, dir string) (acked []int64, killed bool, out string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestCrashChild$", "-test.count=1")
	cmd.Env = append(os.Environ(), envPoint+"="+point, envDir+"="+dir)
	b, err := cmd.Output()
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		if ws, ok := ee.Sys().(syscall.WaitStatus); ok && ws.Signaled() && ws.Signal() == syscall.SIGKILL {
			killed = true
		}
	}
	sc := bufio.NewScanner(bytes.NewReader(b))
	for sc.Scan() {
		if s, ok := strings.CutPrefix(sc.Text(), "ACK "); ok {
			v, _ := strconv.ParseInt(s, 10, 64)
			acked = append(acked, v)
		}
	}
	return acked, killed, string(b)
}

// TestCrashMatrix kills a subprocess at each crash point and checks recovery.
// SIGKILL keeps the kernel page cache; it does not model power loss.
func TestCrashMatrix(t *testing.T) {
	if testing.Short() {
		t.Skip("subprocess crash matrix")
	}
	appendPoints := []string{"append:before-write", "append:mid-write", "append:before-sync", "append:after-sync"}
	for _, pt := range appendPoints {
		for _, nth := range []int{1, 3} {
			point := fmt.Sprintf("%s@%d", pt, nth)
			t.Run(point, func(t *testing.T) {
				dir := t.TempDir()
				// Seed two acknowledged events from an earlier session.
				l, _, _ := OpenLog(filepath.Join(dir, "events.jsonl"))
				l.Append("seed", nil)
				l.Append("seed", nil)
				l.Close()
				acked, killed, out := runCrashChild(t, point, dir)
				if !killed {
					t.Fatalf("child not killed: %s", out)
				}
				p := filepath.Join(dir, "events.jsonl")
				res, err := Replay(p)
				torn := errors.Is(err, ErrTornTail)
				if err != nil && !torn {
					t.Fatalf("replay: %v", err)
				}
				if pt == "append:mid-write" && !torn {
					t.Fatal("mid-write crash left no torn tail")
				}
				if torn {
					if _, err := QuarantineTail(p); err != nil {
						t.Fatal(err)
					}
					res, err = Replay(p)
					if err != nil {
						t.Fatal(err)
					}
				}
				have := int64(len(res.Events))
				var maxAck int64 = 2
				for _, a := range acked {
					maxAck = max(maxAck, a)
				}
				if have < maxAck {
					t.Fatalf("acknowledged seq %d lost; replay has %d", maxAck, have)
				}
				if have > maxAck+1 {
					t.Fatalf("replay has %d events, more than acknowledged+1 (%d)", have, maxAck+1)
				}
				// Reopen and continue without duplicates.
				l2, _, err := OpenLog(p)
				if err != nil {
					t.Fatal(err)
				}
				seq, err := l2.Append("after-recovery", nil)
				l2.Close()
				if err != nil || seq != have+1 {
					t.Fatalf("post-recovery seq=%d err=%v", seq, err)
				}
				t.Logf("acked=%d durable=%d torn=%v", maxAck, have, torn)
			})
		}
	}
	for _, pt := range []string{"atomic:before-sync", "atomic:before-rename", "atomic:before-dirsync"} {
		t.Run(pt, func(t *testing.T) {
			dir := t.TempDir()
			target := filepath.Join(dir, "doc.json")
			old := bytes.Repeat([]byte("1"), 1<<16)
			WriteAtomic(target, old, 0o644)
			_, killed, out := runCrashChild(t, pt+"@1", dir)
			if !killed {
				t.Fatalf("child not killed: %s", out)
			}
			b, _ := os.ReadFile(target)
			isOld, isNew := bytes.Equal(b, old), bytes.Equal(b, bytes.Repeat([]byte("2"), 1<<16))
			if !isOld && !isNew {
				t.Fatalf("target is neither old nor new (%d bytes)", len(b))
			}
			ents, _ := os.ReadDir(dir)
			t.Logf("target=%s leftover_temp=%d", map[bool]string{true: "old", false: "new"}[isOld], len(ents)-1)
		})
	}
}

// TestDiskFull needs PAPERFS_SMALLFS pointing at a small mounted volume.
func TestDiskFull(t *testing.T) {
	dir := os.Getenv("PAPERFS_SMALLFS")
	if dir == "" {
		t.Skip("set PAPERFS_SMALLFS to a small mounted volume")
	}
	dir, _ = os.MkdirTemp(dir, "full-*")
	p := filepath.Join(dir, "events.jsonl")
	l, _, err := OpenLog(p)
	if err != nil {
		t.Fatal(err)
	}
	payload := map[string]string{"pad": strings.Repeat("x", 64<<10)}
	var lastAck int64
	var appendErr error
	for i := 0; i < 10000; i++ {
		seq, err := l.Append("fill", payload)
		if err != nil {
			appendErr = err
			break
		}
		lastAck = seq
	}
	if appendErr == nil {
		t.Fatal("volume never filled")
	}
	t.Logf("append error after seq %d: %v (ENOSPC=%v)", lastAck, appendErr, errors.Is(appendErr, syscall.ENOSPC))
	if _, err := l.Append("again", nil); err == nil {
		t.Fatal("log accepted an append after a failed append")
	}
	res, err := Replay(p)
	if err != nil {
		t.Fatalf("replay after failed append: %v", err)
	}
	if int64(len(res.Events)) != lastAck {
		t.Fatalf("acknowledged %d, replay has %d (unacknowledged record visible)", lastAck, len(res.Events))
	}
	t.Logf("replay events=%d torn=%v tail=%d bytes", len(res.Events), err != nil, res.TailSize)
	// Atomic replacement on a full volume leaves the target and no temp file.
	target := filepath.Join(dir, "doc.json")
	werr := WriteAtomic(target, bytes.Repeat([]byte("z"), 8<<20), 0o644)
	if werr == nil {
		t.Fatal("8 MiB atomic write succeeded on a full volume")
	}
	if _, err := os.Stat(target); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("failed atomic write created the target")
	}
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if strings.Contains(e.Name(), ".tmp-") {
			t.Fatalf("temp file left: %s", e.Name())
		}
	}
	t.Logf("atomic write error: %v", werr)
}
