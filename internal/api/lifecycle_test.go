package api

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/lifecycle"
)

func lifecycleServer(t *testing.T) *Server {
	t.Helper()
	s, err := Start(Config{Root: t.TempDir(), Lifecycle: lifecycle.New(lifecycle.NewFakeRun(nil), nil)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

// clientEvents reads the authenticated wire stream until the test closes it.
func clientEvents(t *testing.T, s *Server, kind string) (chan sse, func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	req, _ := http.NewRequestWithContext(ctx, "GET", s.Origin()+"/api/events", nil)
	req.Header.Set("X-App-Token", s.Token())
	req.Header.Set("X-Client", kind)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	events := make(chan sse, 16)
	go func() {
		defer close(events)
		defer resp.Body.Close()
		sc := bufio.NewScanner(resp.Body)
		var e sse
		for sc.Scan() {
			line := sc.Text()
			switch {
			case strings.HasPrefix(line, "event: "):
				e.typ = line[7:]
			case strings.HasPrefix(line, "data: "):
				e.data = line[6:]
			case line == "" && e.typ != "":
				select {
				case events <- e:
				case <-ctx.Done():
					return
				}
				e = sse{}
			}
		}
	}()
	t.Cleanup(cancel)
	return events, cancel
}
func nextEvent(t *testing.T, events <-chan sse, kind string) sse {
	t.Helper()
	timeout := time.After(8 * time.Second)
	for {
		select {
		case e, ok := <-events:
			if !ok {
				t.Fatal("stream closed")
			}
			if e.typ == kind {
				return e
			}
		case <-timeout:
			t.Fatalf("timeout waiting for %s", kind)
		}
	}
}
func command(s *Server, path, body string) (*http.Response, error) {
	req, _ := http.NewRequest("POST", s.Origin()+"/api/"+path, strings.NewReader(body))
	req.Header.Set("X-App-Token", s.Token())
	return http.DefaultClient.Do(req)
}
func TestLifecycleRoutes(t *testing.T) {
	s := lifecycleServer(t)
	for _, path := range []string{"lifecycle", "ask", "answer", "closing", "quit"} {
		method := "POST"
		if path == "lifecycle" {
			method = "GET"
		}
		for _, tc := range []struct {
			headers map[string]string
			want    int
		}{{nil, 401}, {map[string]string{"X-App-Token": s.Token(), "Origin": "null"}, 403}, {map[string]string{"Host": "localhost"}, 421}} {
			if got := do(t, s, method, "/api/"+path, tc.headers).StatusCode; got != tc.want {
				t.Errorf("%s: %d", path, got)
			}
		}
	}
	resp := do(t, s, "GET", "/api/lifecycle", map[string]string{"X-App-Token": s.Token()})
	var state lifecycle.State
	if err := json.NewDecoder(resp.Body).Decode(&state); err != nil || state.Phase != "processing" {
		t.Fatal(err, state)
	}
	post := func(path, body string, want int) *http.Response {
		t.Helper()
		r, err := command(s, path, body)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { r.Body.Close() })
		if r.StatusCode != want {
			t.Fatalf("%s: %d", path, r.StatusCode)
		}
		return r
	}
	var result lifecycle.Result
	if err := json.NewDecoder(post("ask", "{}", 200).Body).Decode(&result); err != nil || result.Via != "none" {
		t.Fatal(err, result)
	}
	spine, _ := clientEvents(t, s, "spine")
	tab, disconnect := clientEvents(t, s, "tab")
	reply := make(chan lifecycle.Result, 1)
	go func() {
		var result lifecycle.Result
		r, err := command(s, "ask", `{"source":"dock"}`)
		if err == nil {
			defer r.Body.Close()
			json.NewDecoder(r.Body).Decode(&result)
		}
		reply <- result
	}()
	var q lifecycle.Question
	if err := json.Unmarshal([]byte(nextEvent(t, tab, "ask").data), &q); err != nil || q.Source != "dock" {
		t.Fatal(err, q)
	}
	post("answer", `{"id":"`+q.ID+`","choice":"cancel"}`, 204)
	nextEvent(t, tab, "asked")
	select {
	case got := <-reply:
		if got != (lifecycle.Result{Via: "tab", Choice: "cancel"}) {
			t.Fatal(got)
		}
	case <-time.After(time.Second):
		t.Fatal("ask hung")
	}
	post("quit", `{"choice":"force"}`, 400)
	post("quit", `{"choice":"cancel"}`, 200)
	post("closing", "{}", 204)
	start := time.Now()
	disconnect()
	e := nextEvent(t, spine, "tab-closed")
	if time.Since(start) < lifecycle.TabGrace || !strings.Contains(e.data, `"closingBeacon":true`) {
		t.Fatal(e)
	}
}
