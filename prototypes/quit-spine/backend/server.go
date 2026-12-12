package main

import (
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"sync"
	"time"
)

// This is a decision prototype, not product code. It fakes a processing run
// so the quit and close paths can be tried. It keeps the loopback rules of
// internal/api (exact Host, Origin, header token) but adds its own routes.

//go:embed web
var webFS embed.FS

// State is the snapshot that the Chrome tab and the spine both read.
type State struct {
	Phase          string  `json:"phase"` // processing | waiting | idle | stopping | stopped
	Done           int     `json:"done"`
	Planned        int     `json:"planned"`
	Current        string  `json:"current"`
	CallElapsedS   float64 `json:"callElapsedS"`
	ElapsedS       float64 `json:"elapsedS"`
	ReviewsWaiting int     `json:"reviewsWaiting"`
	LongCall       bool    `json:"longCall"`
	Tabs           int     `json:"tabs"`
	Spines         int     `json:"spines"`
	Background     bool    `json:"background"`
}

type event struct{ typ, data string }

// Config sets the fake run.
type Config struct {
	Planned   int
	CallTime  func(i int) time.Duration
	LongAfter time.Duration
	Grace     time.Duration // wait for a tab to reconnect before "tab-closed"
	StopDelay time.Duration // simulated orderly stop
	Log       func(kind string, fields map[string]any)
	Exit      func()
}

// Server is the fake backend.
type Server struct {
	cfg    Config
	token  string
	addr   string
	origin string
	ln     net.Listener
	srv    *http.Server

	mu        sync.Mutex
	start     time.Time
	callStart time.Time
	st        State
	clients   map[chan event]string // channel → "tab" | "spine"
	asks      map[string]chan string
	closing   time.Time // last pagehide beacon
	graceGen  int
}

func randHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// Start listens on 127.0.0.1 with an ephemeral port.
func Start(cfg Config) (*Server, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	now := time.Now()
	s := &Server{cfg: cfg, token: randHex(32), ln: ln, addr: ln.Addr().String(), start: now, callStart: now,
		clients: map[chan event]string{}, asks: map[string]chan string{}}
	s.origin = "http://" + s.addr
	s.st = State{Phase: "processing", Planned: cfg.Planned, Current: item(0)}
	web, _ := fs.Sub(webFS, "web")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		b, _ := fs.ReadFile(web, "index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
		w.Write(b)
	})
	mux.Handle("GET /app/", http.StripPrefix("/app/", http.FileServerFS(web)))
	mux.Handle("GET /api/events", s.guard(http.HandlerFunc(s.events)))
	mux.Handle("GET /api/state", s.guard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { writeJSON(w, s.snapshot()) })))
	mux.Handle("POST /api/quit", s.guard(http.HandlerFunc(s.quit)))
	mux.Handle("POST /api/ask", s.guard(http.HandlerFunc(s.ask)))
	mux.Handle("POST /api/answer", s.guard(http.HandlerFunc(s.answer)))
	mux.Handle("POST /api/closing", s.guard(http.HandlerFunc(s.closingBeacon)))
	mux.Handle("POST /api/cancel-call", s.guard(http.HandlerFunc(s.cancelCall)))
	s.srv = &http.Server{Handler: s.hostCheck(mux), ReadHeaderTimeout: 10 * time.Second}
	go s.srv.Serve(ln)
	go s.run()
	return s, nil
}

func item(i int) string {
	pages := []string{"2612.13658v1 p3", "2612.13658v1 p5", "2612.17307v1 p2", "2612.17307v1 p6", "2612.17337v1 p3", "2612.17337v1 p8"}
	return pages[i%len(pages)]
}

func (s *Server) log(kind string, f map[string]any) {
	if s.cfg.Log != nil {
		s.cfg.Log(kind, f)
	}
}

// run advances the fake calls and broadcasts the state once per second.
func (s *Server) run() {
	t := time.NewTicker(250 * time.Millisecond)
	defer t.Stop()
	last := time.Time{}
	for range t.C {
		s.mu.Lock()
		if s.st.Phase == "processing" && time.Since(s.callStart) >= s.cfg.CallTime(s.st.Done) {
			s.st.Done++
			s.st.ReviewsWaiting++
			s.callStart = time.Now()
			if s.st.Done >= s.st.Planned {
				s.st.Phase, s.st.Current = "waiting", ""
			} else {
				s.st.Current = item(s.st.Done)
			}
			last = time.Time{}
		}
		stopped := s.st.Phase == "stopped"
		s.mu.Unlock()
		if time.Since(last) >= time.Second {
			s.broadcast("state", s.snapshot(), "")
			last = time.Now()
		}
		if stopped {
			return
		}
	}
}

func (s *Server) snapshot() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.st
	st.ElapsedS = time.Since(s.start).Round(time.Second).Seconds()
	if st.Phase == "processing" {
		ce := time.Since(s.callStart)
		st.CallElapsedS = ce.Round(time.Second).Seconds()
		st.LongCall = ce >= s.cfg.LongAfter
	}
	st.Tabs, st.Spines = 0, 0
	for _, k := range s.clients {
		if k == "tab" {
			st.Tabs++
		} else {
			st.Spines++
		}
	}
	return st
}

// broadcast sends to every client, or only to one kind when only != "".
func (s *Server) broadcast(typ string, v any, only string) {
	b, _ := json.Marshal(v)
	s.mu.Lock()
	defer s.mu.Unlock()
	for ch, k := range s.clients {
		if only != "" && k != only {
			continue
		}
		select {
		case ch <- event{typ, string(b)}:
		default: // slow reader: it resyncs from the next state event
		}
	}
}

func (s *Server) hostCheck(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != s.addr {
			http.Error(w, "host not allowed", http.StatusMisdirectedRequest)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if o := r.Header.Get("Origin"); o != "" && o != s.origin {
			http.Error(w, "origin not allowed", http.StatusForbidden)
			return
		}
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-App-Token")), []byte(s.token)) != 1 {
			http.Error(w, "token required", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func readJSON(r *http.Request, v any) error {
	return json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(v)
}

func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "no streaming", http.StatusInternalServerError)
		return
	}
	kind := "tab"
	if r.Header.Get("X-Client") == "spine" {
		kind = "spine"
	}
	ch := make(chan event, 16)
	s.mu.Lock()
	s.clients[ch] = kind
	s.graceGen++ // a reconnect cancels a pending tab-closed notice
	s.mu.Unlock()
	s.log("connect", map[string]any{"client": kind})
	w.Header().Set("Content-Type", "text/event-stream")
	w.WriteHeader(http.StatusOK)
	b, _ := json.Marshal(s.snapshot())
	fmt.Fprintf(w, "event: state\ndata: %s\n\n", b)
	fl.Flush()
	defer s.disconnect(ch, kind)
	for {
		select {
		case <-r.Context().Done():
			return
		case e := <-ch:
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", e.typ, e.data)
			fl.Flush()
		case <-time.After(15 * time.Second):
			fmt.Fprint(w, ": keepalive\n\n")
			fl.Flush()
		}
	}
}

// disconnect removes a client. When the last tab leaves during work, the
// spine gets "tab-closed" after the grace period unless a tab reconnects.
func (s *Server) disconnect(ch chan event, kind string) {
	s.mu.Lock()
	delete(s.clients, ch)
	tabs := 0
	for _, k := range s.clients {
		if k == "tab" {
			tabs++
		}
	}
	// After an explicit "Keep running in background" the user already knows; no notice.
	active := (s.st.Phase == "processing" || s.st.Phase == "waiting") && !s.st.Background
	s.graceGen++
	gen := s.graceGen
	beacon := !s.closing.IsZero() && time.Since(s.closing) < 3*time.Second
	s.mu.Unlock()
	s.log("disconnect", map[string]any{"client": kind, "tabsLeft": tabs, "closingBeacon": beacon})
	if kind != "tab" || tabs > 0 || !active {
		return
	}
	at := time.Now()
	time.AfterFunc(s.cfg.Grace, func() {
		s.mu.Lock()
		still := gen == s.graceGen
		s.mu.Unlock()
		if !still {
			return
		}
		st := s.snapshot()
		s.log("tab-closed", map[string]any{"afterMS": time.Since(at).Milliseconds(), "closingBeacon": beacon})
		s.broadcast("tab-closed", map[string]any{"state": st, "closingBeacon": beacon}, "spine")
	})
}

func (s *Server) closingBeacon(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.closing = time.Now()
	s.mu.Unlock()
	s.log("closing-beacon", nil)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) cancelCall(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	if s.st.Phase == "processing" {
		s.callStart = time.Now().Add(-s.cfg.CallTime(s.st.Done)) // ends now; recorded as cancelled, not failed
	}
	s.mu.Unlock()
	s.log("cancel-call", nil)
	writeJSON(w, s.snapshot())
}

// quit applies a choice: stop (orderly stop, then exit), background, cancel.
func (s *Server) quit(w http.ResponseWriter, r *http.Request) {
	var in struct{ Choice, Source string }
	if readJSON(r, &in) != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	s.log("quit", map[string]any{"choice": in.Choice, "source": in.Source})
	switch in.Choice {
	case "stop":
		s.mu.Lock()
		s.st.Phase = "stopping"
		s.mu.Unlock()
		s.broadcast("state", s.snapshot(), "")
		go func() {
			time.Sleep(s.cfg.StopDelay)
			s.mu.Lock()
			s.st.Phase, s.st.Current = "stopped", ""
			s.mu.Unlock()
			s.broadcast("state", s.snapshot(), "")
			time.Sleep(300 * time.Millisecond)
			if s.cfg.Exit != nil {
				s.cfg.Exit()
			}
		}()
	case "background":
		s.mu.Lock()
		s.st.Background = true
		s.mu.Unlock()
		s.broadcast("state", s.snapshot(), "")
	case "cancel":
	default:
		http.Error(w, "unknown choice", http.StatusBadRequest)
		return
	}
	writeJSON(w, s.snapshot())
}

// ask forwards a quit question to open tabs and waits for the answer.
// With no tab it answers {"via":"none"} at once so the launcher asks natively.
func (s *Server) ask(w http.ResponseWriter, r *http.Request) {
	var in struct{ Source string }
	readJSON(r, &in)
	if s.snapshot().Tabs == 0 {
		writeJSON(w, map[string]string{"via": "none"})
		return
	}
	id := randHex(8)
	ch := make(chan string, 1)
	s.mu.Lock()
	s.asks[id] = ch
	s.mu.Unlock()
	defer func() { s.mu.Lock(); delete(s.asks, id); s.mu.Unlock() }()
	s.log("ask", map[string]any{"via": "tab", "source": in.Source})
	s.broadcast("ask", map[string]string{"id": id, "source": in.Source}, "tab")
	select {
	case c := <-ch:
		writeJSON(w, map[string]string{"via": "tab", "choice": c})
	case <-time.After(2 * time.Minute):
		writeJSON(w, map[string]string{"via": "tab", "choice": "timeout"})
	case <-r.Context().Done():
	}
}

func (s *Server) answer(w http.ResponseWriter, r *http.Request) {
	var in struct{ ID, Choice string }
	if readJSON(r, &in) != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	ch := s.asks[in.ID]
	s.mu.Unlock()
	if ch == nil {
		http.Error(w, "no such question", http.StatusNotFound)
		return
	}
	ch <- in.Choice
	s.broadcast("asked", map[string]string{"id": in.ID}, "tab") // close the dialog in other tabs
	w.WriteHeader(http.StatusNoContent)
}

// URL is the launch URL; the token travels in the fragment only.
func (s *Server) URL() string { return s.origin + "/#t=" + s.token }

// Close stops serving.
func (s *Server) Close() error { return s.srv.Close() }
