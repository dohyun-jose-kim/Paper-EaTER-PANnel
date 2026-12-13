package main

import (
	"bufio"
	"context"
	"encoding/json"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Re-enter main in a child so stdout, flags and process exit use the normal path.
func TestLauncher(t *testing.T) {
	if mode := os.Getenv("PANNEL_TEST_LAUNCHER"); mode != "" {
		os.Args = []string{os.Args[0], "-launcher"}
		if mode == "fake" {
			os.Args = append(os.Args, "-dev-fake-run")
		}
		main()
		os.Exit(0)
	}
	for _, mode := range []string{"fake", "scheduler"} {
		t.Run(mode, func(t *testing.T) { checkLauncher(t, mode) })
	}
}

func checkLauncher(t *testing.T, mode string) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestLauncher$")
	cmd.Env = append(os.Environ(), "PANNEL_TEST_LAUNCHER="+mode)
	cmd.Stderr = os.Stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			cmd.Process.Kill()
			cmd.Wait()
		}
	}()
	lines := bufio.NewScanner(stdout)
	var creds struct{ Origin, Token string }
	if !lines.Scan() || json.Unmarshal(lines.Bytes(), &creds) != nil || creds.Token == "" {
		t.Fatal("missing launcher credentials")
	}
	req, err := http.NewRequestWithContext(ctx, "POST", creds.Origin+"/api/quit", strings.NewReader(`{"choice":"stop","source":"launcher"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-App-Token", creds.Token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 || lines.Scan() {
		t.Fatal("unexpected response or extra stdout")
	}
	if err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
	if mode == "scheduler" {
		cfg, err := os.UserConfigDir()
		if err != nil {
			t.Fatal(err)
		}
		db, err := sqlite.Open(ctx, filepath.Join(cfg, "Paper-EaTER-PANnel", "app.sqlite"))
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		var closed int
		if err := db.Reader().QueryRow("SELECT count(*) FROM app_sessions WHERE state='closed'").Scan(&closed); err != nil || closed != 1 {
			t.Fatalf("closed sessions %d, err %v", closed, err)
		}
	}
}

func TestFileVaultOffPeriods(t *testing.T) {
	root := t.TempDir()
	record := func(off bool) {
		t.Helper()
		if e := checkFileVault(root, func() (bool, error) { return off, nil }); e != nil {
			t.Fatal(e)
		}
	}
	pending := func() string {
		t.Helper()
		n, e := pendingWarning(root)
		if e != nil {
			t.Fatal(e)
		}
		if n == nil {
			return ""
		}
		return n.ID
	}
	record(true)
	id := pending()
	record(true)
	if id == "" || pending() != id || pending() != id {
		t.Fatal("lost pending notice")
	}
	if e := ackWarning(root, id); e != nil {
		t.Fatal(e)
	}
	record(true)
	if pending() != "" {
		t.Fatal("reissued warning")
	}
	record(false)
	record(true)
	if next := pending(); next == "" || next == id || ackWarning(root, id) == nil {
		t.Fatal("stale acknowledgement")
	}
}
