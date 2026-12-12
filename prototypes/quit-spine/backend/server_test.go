package main

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

type logRec struct {
	at   time.Time
	kind string
	f    map[string]any
}

type recorder struct {
	mu   sync.Mutex
	recs []logRec
}

func (r *recorder) log(kind string, f map[string]any) {
	r.mu.Lock()
	r.recs = append(r.recs, logRec{time.Now(), kind, f})
	r.mu.Unlock()
}

func (r *recorder) find(kind string) (logRec, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, x := range r.recs {
		if x.kind == kind {
			return x, true
		}
	}
	return logRec{}, false
}

func newTestServer(t *testing.T, grace time.Duration) (*Server, *recorder) {
	t.Helper()
	rec := &recorder{}
	s, err := Start(Config{Planned: 3, CallTime: func(int) time.Duration { return time.Hour }, LongAfter: time.Hour,
		Grace: grace, StopDelay: 50 * time.Millisecond, Log: rec.log})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s, rec
}

func req(t *testing.T, s *Server, method, path, body string, hdr map[string]string) *http.Response {
	t.Helper()
	r, _ := http.NewRequest(method, s.origin+path, strings.NewReader(body))
	r.Header.Set("X-App-Token", s.token)
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

// sse opens a stream and returns a channel of "type data" lines and a closer.
func sse(t *testing.T, s *Server, client string) (<-chan [2]string, func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	r, _ := http.NewRequestWithContext(ctx, "GET", s.origin+"/api/events", nil)
	r.Header.Set("X-App-Token", s.token)
	r.Header.Set("X-Client", client)
	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	out := make(chan [2]string, 64)
	go func() {
		defer resp.Body.Close()
		sc := bufio.NewScanner(resp.Body)
		var typ string
		for sc.Scan() {
			l := sc.Text()
			if v, ok := strings.CutPrefix(l, "event: "); ok {
				typ = v
			} else if v, ok := strings.CutPrefix(l, "data: "); ok {
				out <- [2]string{typ, v}
			}
		}
		close(out)
	}()
	return out, cancel
}

func waitType(t *testing.T, ch <-chan [2]string, typ string, d time.Duration) string {
	t.Helper()
	tm := time.After(d)
	for {
		select {
		case e, ok := <-ch:
			if !ok {
				t.Fatalf("stream ended before %q", typ)
			}
			if e[0] == typ {
				return e[1]
			}
		case <-tm:
			t.Fatalf("no %q within %v", typ, d)
		}
	}
}

func TestBoundary(t *testing.T) {
	s, _ := newTestServer(t, time.Second)
	r := req(t, s, "GET", "/api/state", "", map[string]string{"X-App-Token": "bad"})
	if r.StatusCode != http.StatusUnauthorized {
		t.Fatalf("bad token: %d", r.StatusCode)
	}
	r = req(t, s, "GET", "/api/state", "", map[string]string{"Origin": "http://evil.example"})
	if r.StatusCode != http.StatusForbidden {
		t.Fatalf("cross origin: %d", r.StatusCode)
	}
	hr, _ := http.NewRequest("GET", s.origin+"/api/state", nil)
	hr.Host = "localhost"
	hr.Header.Set("X-App-Token", s.token)
	if resp, _ := http.DefaultClient.Do(hr); resp.StatusCode != http.StatusMisdirectedRequest {
		t.Fatalf("host: %d", resp.StatusCode)
	}
}

// A closed tab reaches the spine as "tab-closed" after the grace period;
// a reconnect within the grace period suppresses it.
func TestTabClosedAfterGrace(t *testing.T) {
	grace := 400 * time.Millisecond
	s, rec := newTestServer(t, grace)
	spine, stopSpine := sse(t, s, "spine")
	defer stopSpine()
	waitType(t, spine, "state", time.Second)

	_, closeTab := sse(t, s, "tab")
	time.Sleep(100 * time.Millisecond)
	closeTab()
	time.Sleep(grace / 2)
	_, closeTab2 := sse(t, s, "tab") // reload: reconnect inside the grace period
	time.Sleep(grace)
	if _, ok := rec.find("tab-closed"); ok {
		t.Fatal("tab-closed after a reconnect inside the grace period")
	}
	start := time.Now()
	closeTab2()
	waitType(t, spine, "tab-closed", 3*grace)
	if el := time.Since(start); el < grace {
		t.Fatalf("tab-closed after %v, before grace %v", el, grace)
	}
}

func TestAskViaTabAndNone(t *testing.T) {
	s, _ := newTestServer(t, time.Hour)
	var none map[string]string
	json.NewDecoder(req(t, s, "POST", "/api/ask", `{"source":"Dock"}`, nil).Body).Decode(&none)
	if none["via"] != "none" {
		t.Fatalf("no tab: %v", none)
	}
	tab, closeTab := sse(t, s, "tab")
	defer closeTab()
	waitType(t, tab, "state", time.Second)
	res := make(chan map[string]string, 1)
	go func() {
		var v map[string]string
		json.NewDecoder(req(t, s, "POST", "/api/ask", `{"source":"Dock"}`, nil).Body).Decode(&v)
		res <- v
	}()
	var ask struct{ ID, Source string }
	json.Unmarshal([]byte(waitType(t, tab, "ask", 2*time.Second)), &ask)
	if ask.Source != "Dock" {
		t.Fatalf("ask: %+v", ask)
	}
	req(t, s, "POST", "/api/answer", `{"id":"`+ask.ID+`","choice":"background"}`, nil)
	if v := <-res; v["via"] != "tab" || v["choice"] != "background" {
		t.Fatalf("answer: %v", v)
	}
}

func TestStopExits(t *testing.T) {
	exited := make(chan struct{})
	s, err := Start(Config{Planned: 1, CallTime: func(int) time.Duration { return time.Hour }, LongAfter: time.Hour,
		Grace: time.Hour, StopDelay: 50 * time.Millisecond, Exit: func() { close(exited) }})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	req(t, s, "POST", "/api/quit", `{"choice":"stop","source":"test"}`, nil)
	select {
	case <-exited:
	case <-time.After(3 * time.Second):
		t.Fatal("stop did not exit")
	}
	if s.snapshot().Phase != "stopped" {
		t.Fatalf("phase %q", s.snapshot().Phase)
	}
}
