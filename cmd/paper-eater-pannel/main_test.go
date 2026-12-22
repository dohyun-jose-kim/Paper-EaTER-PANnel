package main

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
)

// Re-enter main in a child so stdout, flags and process exit use the normal path.
func TestLauncher(t *testing.T) {
	if mode := os.Getenv("PANNEL_TEST_LAUNCHER"); mode != "" {
		os.Args = []string{os.Args[0], "-launcher"}
		if mode == "dev" {
			os.Args = append(os.Args, "-dev-fake-cli", os.Getenv("PANNEL_TEST_FAKE_DIR"))
		}
		main()
		os.Exit(0)
	}
	for _, mode := range []string{"dev", "scheduler"} {
		t.Run(mode, func(t *testing.T) { checkLauncher(t, mode) })
	}
}

func checkLauncher(t *testing.T, mode string) {
	t.Setenv("PANNEL_TEST_LAUNCHER", mode)
	if mode == "dev" {
		fake := t.TempDir()
		if b, err := exec.Command("go", "build", "-o", filepath.Join(fake, "fakecli"), "../fakecli").CombinedOutput(); err != nil {
			t.Fatalf("build fakecli: %v %s", err, b)
		}
		t.Setenv("PANNEL_TEST_FAKE_DIR", fake)
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestLauncher$")
	cmd.Env = append(os.Environ(), "PATH="+home)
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
	cfg, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	used, other := "Paper-EaTER-PANnel", "Paper-EaTER-PANnel-dev"
	if mode == "dev" {
		used, other = other, used
	}
	if _, err := os.Stat(filepath.Join(cfg, other)); !os.IsNotExist(err) {
		t.Fatalf("%s mode created %s", mode, other)
	}
	db, err := sqlite.Open(ctx, filepath.Join(cfg, used, "profile-workspace-v1", "app.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var closed int
	if err := db.Reader().QueryRow("SELECT count(*) FROM app_sessions WHERE state='closed'").Scan(&closed); err != nil || closed != 1 {
		t.Fatalf("closed sessions %d, err %v", closed, err)
	}
}

func TestSeparateDevRoot(t *testing.T) {
	base := t.TempDir()
	product := filepath.Join(base, "product")
	alias := filepath.Join(base, "alias")
	if err := os.Symlink(base, alias); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{product, filepath.Join(alias, "product", "nested"), base} {
		if separateDevRoot(product, path) == nil {
			t.Fatalf("accepted overlapping root %s", path)
		}
	}
	dev := filepath.Join(base, "dev")
	if err := separateDevRoot(product, dev); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{product, dev} {
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	papers := filepath.Join(dev, "papers")
	if err := os.Symlink(product, papers); err != nil {
		t.Fatal(err)
	}
	if separateDevRoot(product, dev) == nil {
		t.Fatal("accepted papers symlink into product root")
	}
	if err := os.Remove(papers); err != nil {
		t.Fatal(err)
	}
	db := filepath.Join(product, "app.sqlite")
	if err := os.WriteFile(db, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(db, filepath.Join(dev, "app.sqlite")); err != nil {
		t.Fatal(err)
	}
	if separateDevRoot(product, dev) == nil {
		t.Fatal("accepted shared database")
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

func TestToolPathKeepsOrderAndAddsMissingFolders(t *testing.T) {
	got := toolPath("/usr/bin:/usr/local/bin:/bin", "/home/u")
	if want := "/usr/bin:/usr/local/bin:/bin:/opt/homebrew/bin:/home/u/.local/bin"; got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}
