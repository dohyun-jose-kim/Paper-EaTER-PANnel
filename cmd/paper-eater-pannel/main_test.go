package main

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Re-enter main in a child so stdout, flags and process exit use the normal path.
func TestLauncher(t *testing.T) {
	if os.Getenv("PANNEL_TEST_LAUNCHER") == "1" {
		os.Args = []string{os.Args[0], "-launcher", "-dev-fake-run", "-root", "."}
		main()
		os.Exit(0)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestLauncher$")
	cmd.Env = append(os.Environ(), "PANNEL_TEST_LAUNCHER=1")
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
}
