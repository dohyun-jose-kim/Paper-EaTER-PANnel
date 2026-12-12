package api

import (
	"bufio"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newServer(t *testing.T) (*Server, string) {
	t.Helper()
	dir := t.TempDir()
	root := filepath.Join(dir, "paper")
	os.MkdirAll(filepath.Join(root, "review"), 0o755)
	os.WriteFile(filepath.Join(root, "review", "note.txt"), []byte("hello"), 0o644)
	os.WriteFile(filepath.Join(dir, "secret.txt"), []byte("outside"), 0o644)
	os.Symlink(filepath.Join(dir, "secret.txt"), filepath.Join(root, "escape.txt"))
	os.Symlink("review/note.txt", filepath.Join(root, "inside-link.txt"))
	s, err := Start(Config{Root: root, Retain: 4})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s, dir
}

func do(t *testing.T, s *Server, method, path string, hdr map[string]string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(method, s.Origin()+path, nil)
	for k, v := range hdr {
		if k == "Host" {
			req.Host = v
			continue
		}
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func TestBoundaryChecks(t *testing.T) {
	s, _ := newServer(t)
	tok := s.Token()
	if !strings.HasPrefix(s.Origin(), "http://127.0.0.1:") || !strings.Contains(s.URL(), "/#t=") {
		t.Fatalf("origin %s url %s", s.Origin(), s.URL())
	}
	cases := []struct {
		name string
		path string
		hdr  map[string]string
		want int
	}{
		{"no token", "/api/doc", nil, 401},
		{"wrong token", "/api/doc", map[string]string{"X-App-Token": strings.Repeat("0", 64)}, 401},
		{"token in query ignored", "/api/doc?t=" + tok, nil, 401},
		{"ok", "/api/doc", map[string]string{"X-App-Token": tok}, 200},
		{"foreign origin", "/api/doc", map[string]string{"X-App-Token": tok, "Origin": "http://evil.test"}, 403},
		{"null origin", "/api/doc", map[string]string{"X-App-Token": tok, "Origin": "null"}, 403},
		{"cross-site fetch", "/api/doc", map[string]string{"X-App-Token": tok, "Sec-Fetch-Site": "cross-site"}, 403},
		{"rebinding host", "/api/doc", map[string]string{"X-App-Token": tok, "Host": "evil.test:80"}, 421},
		{"localhost host", "/api/doc", map[string]string{"X-App-Token": tok, "Host": "localhost" + s.addr[strings.LastIndex(s.addr, ":"):]}, 421},
		{"shell needs no token", "/", nil, 200},
		{"file ok", "/api/file?path=review/note.txt", map[string]string{"X-App-Token": tok}, 200},
		{"dotdot", "/api/file?path=../secret.txt", map[string]string{"X-App-Token": tok}, 400},
		{"dotdot inner", "/api/file?path=review/../../secret.txt", map[string]string{"X-App-Token": tok}, 400},
		{"absolute", "/api/file?path=/etc/hosts", map[string]string{"X-App-Token": tok}, 400},
		{"escaping symlink", "/api/file?path=escape.txt", map[string]string{"X-App-Token": tok}, 403},
		{"inside symlink", "/api/file?path=inside-link.txt", map[string]string{"X-App-Token": tok}, 200},
		{"directory", "/api/file?path=review", map[string]string{"X-App-Token": tok}, 403},
		{"missing", "/api/file?path=nope.txt", map[string]string{"X-App-Token": tok}, 403},
	}
	for _, c := range cases {
		if got := do(t, s, "GET", c.path, c.hdr).StatusCode; got != c.want {
			t.Errorf("%s: got %d want %d", c.name, got, c.want)
		}
	}
	r := do(t, s, "GET", "/", nil)
	if csp := r.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'self'") {
		t.Errorf("csp %q", csp)
	}
	r = do(t, s, "GET", "/api/file?path=review/note.txt", map[string]string{"X-App-Token": tok})
	if r.Header.Get("Content-Type") != "text/plain; charset=utf-8" || r.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("file headers %v", r.Header)
	}
}

func put(t *testing.T, s *Server, version, body string) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest("PUT", s.Origin()+"/api/doc", strings.NewReader(`{"body":"`+body+`"}`))
	req.Header.Set("X-App-Token", s.Token())
	if version != "" {
		req.Header.Set("If-Match", version)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var m map[string]any
	json.NewDecoder(resp.Body).Decode(&m)
	return resp.StatusCode, m
}

func TestCAS(t *testing.T) {
	s, _ := newServer(t)
	if c, _ := put(t, s, "", "x"); c != 428 {
		t.Fatalf("missing If-Match: %d", c)
	}
	if c, m := put(t, s, "1", "a"); c != 200 || m["version"].(float64) != 2 {
		t.Fatalf("first write %d %v", c, m)
	}
	c, m := put(t, s, "1", "b")
	if c != 409 {
		t.Fatalf("stale write %d", c)
	}
	latest := m["latest"].(map[string]any)
	if latest["body"] != "a" || latest["version"].(float64) != 2 {
		t.Fatalf("conflict snapshot %v", latest)
	}
}

type sse struct{ id, typ, data string }

func readEvents(t *testing.T, s *Server, last string, n int) []sse {
	t.Helper()
	req, _ := http.NewRequest("GET", s.Origin()+"/api/events", nil)
	req.Header.Set("X-App-Token", s.Token())
	if last != "" {
		req.Header.Set("Last-Event-ID", last)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	out := make(chan sse)
	go func() {
		sc := bufio.NewScanner(resp.Body)
		var e sse
		for sc.Scan() {
			l := sc.Text()
			switch {
			case strings.HasPrefix(l, "id: "):
				e.id = l[4:]
			case strings.HasPrefix(l, "event: "):
				e.typ = l[7:]
			case strings.HasPrefix(l, "data: "):
				e.data = l[6:]
			case l == "" && e.id != "":
				out <- e
				e = sse{}
			}
		}
		close(out)
	}()
	var evs []sse
	timeout := time.After(3 * time.Second)
	for len(evs) < n {
		select {
		case e, ok := <-out:
			if !ok {
				return evs
			}
			evs = append(evs, e)
		case <-timeout:
			return evs
		}
	}
	return evs
}

func TestStreamResumeAndResync(t *testing.T) {
	s, _ := newServer(t)
	for i := 0; i < 3; i++ {
		s.Publish("tick", json.RawMessage(`{}`))
	}
	evs := readEvents(t, s, "", 3)
	if len(evs) != 3 {
		t.Fatalf("initial %v", evs)
	}
	last := evs[2].id
	s.Publish("tick", json.RawMessage(`{"n":4}`))
	s.Publish("tick", json.RawMessage(`{"n":5}`))
	evs = readEvents(t, s, last, 2)
	if len(evs) != 2 || !strings.HasSuffix(evs[0].id, ":4") || !strings.HasSuffix(evs[1].id, ":5") {
		t.Fatalf("resume %v", evs)
	}
	// Retain is 4: after 10 more events, seq 5 is outside the window.
	for i := 0; i < 10; i++ {
		s.Publish("tick", json.RawMessage(`{}`))
	}
	if evs = readEvents(t, s, evs[1].id, 1); len(evs) != 1 || evs[0].typ != "resync" {
		t.Fatalf("expired window %v", evs)
	}
	s.Restart()
	if evs = readEvents(t, s, "deadbeef:3", 1); len(evs) != 1 || evs[0].typ != "resync" {
		t.Fatalf("other epoch %v", evs)
	}
	// Live delivery to a waiting reader.
	go func() { time.Sleep(200 * time.Millisecond); s.Publish("live", json.RawMessage(`{}`)) }()
	if evs = readEvents(t, s, evs[0].id, 1); len(evs) != 1 || evs[0].typ != "live" {
		t.Fatalf("live %v", evs)
	}
}
