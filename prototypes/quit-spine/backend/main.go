// Command quitspine-backend is the fake backend of the quit-spine decision
// prototype. The launcher starts it and reads one JSON line from stdout.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	logPath := flag.String("log", "", "append observations as JSON lines")
	openChrome := flag.Bool("open", false, "open the dashboard in Chrome (standalone use)")
	planned := flag.Int("calls", 5, "planned fake calls")
	flag.Parse()

	var mu sync.Mutex
	var logf *os.File
	if *logPath != "" {
		logf, _ = os.OpenFile(*logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	}
	logFn := func(kind string, f map[string]any) {
		if logf == nil {
			return
		}
		rec := map[string]any{"at": time.Now().UTC().Format(time.RFC3339Nano), "src": "backend", "kind": kind}
		for k, v := range f {
			rec[k] = v
		}
		b, _ := json.Marshal(rec)
		mu.Lock()
		logf.Write(append(b, '\n'))
		mu.Unlock()
	}
	done := make(chan struct{})
	s, err := Start(Config{
		Planned: *planned,
		CallTime: func(i int) time.Duration {
			if i == 2 {
				return 35 * time.Second // one long call shows the long-call notice
			}
			return 15 * time.Second
		},
		LongAfter: 20 * time.Second,
		Grace:     5 * time.Second,
		StopDelay: 2 * time.Second,
		Log:       logFn,
		Exit:      func() { close(done) },
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	b, _ := json.Marshal(map[string]string{"origin": s.origin, "token": s.token})
	fmt.Println(string(b))
	logFn("start", map[string]any{"origin": s.origin})
	if *openChrome {
		exec.Command("open", "-a", "Google Chrome", s.URL()).Run()
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	select {
	case <-done:
		logFn("exit", map[string]any{"reason": "stop choice"})
	case v := <-sig:
		logFn("exit", map[string]any{"reason": v.String()})
	}
	s.Close()
}
