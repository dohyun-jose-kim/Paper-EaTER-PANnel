// Package api is the loopback HTTP boundary between the local backend and
// the browser UI. It implements the LLM-Confirmed browser primitives:
//
//   - bind 127.0.0.1 on an ephemeral port;
//   - a per-launch token delivered in the URL fragment (never sent in a
//     request line) and returned by the page in the X-App-Token header;
//   - exact Host and Origin checks on every API request (DNS rebinding and
//     cross-origin defence);
//   - rooted path resolution with os.Root (no "..", absolute or escaping
//     symlink access);
//   - untrusted file bytes served as text/plain with nosniff and a strict CSP
//     on the UI document;
//   - an event stream with epoch:seq ids that resumes or asks for a snapshot
//     resync;
//   - versioned review commands that return 409 with the latest snapshot.
//
// EV-05 evidence is recorded in docs/evidence/ev-05.md.
package api

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/appsettings"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/lifecycle"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/benchmark"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

// Config configures a Server.
type Config struct {
	Workspace      *workspace.Store
	Trash          *workspace.Trash // optional; enables deletion, the trash and the consistency report
	Reference      benchmark.Reference
	AckWarning     func(string) error
	PendingWarning func() (*FileVaultNotice, error)
	Loop           *Loop
	Benchmark      func(context.Context) ([]benchmark.Record, error)
	Lifecycle      *lifecycle.Lifecycle
	Settings       *appsettings.Store // app-wide settings; nil disables the routes
	Root           string             // paper root served read-only through /api/file
	Retain         int                // events retained for resume; default 256
}

// Server is a running loopback server.
type Server struct {
	profile       profileState
	dashboard     *dashboardRole
	alerts        alertState
	omitted       omissionCache
	sums          summaryCache
	metadataMu    sync.RWMutex
	noticeMu      sync.Mutex
	noticeVersion int64
	cfg           Config
	root          *os.Root
	token         string
	addr          string
	origin        string
	srv           *http.Server
	ln            net.Listener

	mu      sync.Mutex
	epoch   string
	seq     int64
	events  []Event
	waiters map[chan struct{}]struct{}
	done    chan struct{}
}

// Event is one stream event.
type Event struct {
	ID   string          `json:"id"` // epoch:seq
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// Start listens on 127.0.0.1 with an ephemeral port and serves.
func Start(cfg Config) (*Server, error) {
	if cfg.Retain <= 0 {
		cfg.Retain = 256
	}
	// Plan drafts show benchmark records; default to this workspace's.
	if cfg.Loop != nil && cfg.Benchmark == nil {
		sched := cfg.Loop.Scheduler
		cfg.Benchmark = func(ctx context.Context) ([]benchmark.Record, error) { return benchmark.Read(ctx, sched, nil) }
	}
	root, err := os.OpenRoot(cfg.Root)
	if err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		root.Close()
		return nil, err
	}
	s := &Server{cfg: cfg, root: root, token: randHex(32), ln: ln, addr: ln.Addr().String(),
		epoch: randHex(4), waiters: map[chan struct{}]struct{}{}, done: make(chan struct{}), dashboard: newDashboardRole()}
	s.origin = "http://" + s.addr
	mux := http.NewServeMux()
	// The product UI lives under /ui/. Browsers keep the #t= fragment across
	// this same-origin redirect.
	mux.Handle("GET /{$}", http.RedirectHandler("/ui/", http.StatusFound))
	s.mountUI(mux)
	mux.Handle("GET /api/benchmark", s.guard(http.HandlerFunc(s.benchmark)))
	s.noticeRoutes(mux)
	s.dashboardRoutes(mux)
	s.alertRoutes(mux)
	s.appSettingsRoutes(mux)
	s.profileRoutes(mux)
	if cfg.Workspace != nil {
		s.batchRoutes(mux)
		s.profileActivity(mux)
		s.trashRoutes(mux)
	}
	if cfg.Loop != nil {
		s.loopRoutes(mux)
		cfg.Loop.Scheduler.SetResultPublisher(s.resultCommitted)
		go s.refreshAllWaiting()
	}
	mux.Handle("GET /api/file", s.guard(http.HandlerFunc(s.file)))
	mux.Handle("GET /api/events", s.guard(http.HandlerFunc(s.stream)))
	if lc := cfg.Lifecycle; lc != nil {
		lc.SetPublisher(func(kind string, value any) {
			data, _ := json.Marshal(value)
			s.Publish(kind, data)
		})
		mux.Handle("GET /api/lifecycle", s.guard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, http.StatusOK, s.projected(r.Context(), lc.Snapshot()))
		})))
		for _, route := range []string{"quit", "ask", "answer", "closing", "cancel-call"} {
			mux.Handle("POST /api/"+route, s.guard(http.HandlerFunc(s.lifecycleCommand)))
		}
		go func() {
			day := time.Now().Format(time.DateOnly)
			ticker := time.NewTicker(time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-ticker.C:
					if today := time.Now().Format(time.DateOnly); cfg.Workspace != nil && today != day {
						day = today
						if err := cfg.Loop.Scheduler.WakePending(context.Background()); err != nil {
							log.Print(err)
						}
					}
					lc.Refresh()
					s.refreshAlerts()
				case <-s.done:
					return
				}
			}
		}()
	}
	s.srv = &http.Server{Handler: s.hostCheck(mux), ReadHeaderTimeout: 10 * time.Second}
	go s.srv.Serve(ln)
	return s, nil
}

func mustSub(f fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(f, dir)
	if err != nil {
		panic(err)
	}
	return sub
}

// URL returns the launch URL; the token is in the fragment only.
func (s *Server) URL() string { return s.origin + "/ui/#t=" + s.token }

// Origin returns the only accepted Origin.
func (s *Server) Origin() string { return s.origin }

// Token returns the launch token (tests and the launcher only).
func (s *Server) Token() string { return s.token }

// Close stops the server.
func (s *Server) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	close(s.done)
	if s.cfg.Loop != nil {
		s.cfg.Loop.Scheduler.SetResultPublisher(nil)
	}
	if lc := s.cfg.Lifecycle; lc != nil {
		lc.SetPublisher(nil)
	}
	err := s.srv.Shutdown(ctx)
	s.closeSummaries()
	s.profile.batchMu.Lock()
	defer s.profile.batchMu.Unlock()
	if b := s.profile.batch; b != nil {
		err = errors.Join(err, s.cfg.Workspace.DiscardStaging(ctx, b.dir, s.cfg.Root))
		s.profile.batch = nil
	}
	return errors.Join(err, s.root.Close())
}

// hostCheck rejects any Host other than the exact listen address.
func (s *Server) hostCheck(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != s.addr {
			http.Error(w, "host not allowed", http.StatusMisdirectedRequest)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

// guard enforces Origin and token on API routes. A browser always sends
// Origin on cross-origin fetches; a same-origin GET may omit it.
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if o := r.Header.Get("Origin"); o != "" && o != s.origin {
			http.Error(w, "origin not allowed", http.StatusForbidden)
			return
		}
		if sf := r.Header.Get("Sec-Fetch-Site"); sf != "" && sf != "same-origin" {
			http.Error(w, "cross-site request", http.StatusForbidden)
			return
		}
		t := r.Header.Get("X-App-Token")
		if subtle.ConstantTimeCompare([]byte(t), []byte(s.token)) != 1 {
			http.Error(w, "token required", http.StatusUnauthorized)
			return
		}
		// A browser page that does not hold the Dashboard role may not change
		// state. Claiming the role is the one exception.
		if r.Method != http.MethodGet && r.Method != http.MethodHead && isBrowserPage(r) &&
			r.URL.Path != "/api/dashboard/claim" && !s.dashboard.holds(r.Header.Get(pageHeader)) {
			rejectDuplicate(w)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// ErrBadPath is returned for paths that are not plain relative paths.
var ErrBadPath = errors.New("api: path must be relative and stay under the paper root")

// cleanRel validates a client path before os.Root resolves it.
func cleanRel(p string) (string, error) {
	if p == "" || strings.ContainsRune(p, 0) || strings.HasPrefix(p, "/") || strings.Contains(p, `\`) {
		return "", ErrBadPath
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == ".." {
			return "", ErrBadPath
		}
	}
	return path.Clean(p), nil
}

func (s *Server) file(w http.ResponseWriter, r *http.Request) {
	rel, err := cleanRel(r.URL.Query().Get("path"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var f *os.File
	if s.cfg.Workspace != nil {
		f, err = s.privateFile(r, rel)
	} else {
		f, err = s.root.Open(rel)
	}
	if err != nil {
		http.Error(w, "not available", http.StatusForbidden)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		http.Error(w, "not a regular file", http.StatusForbidden)
		return
	}
	ct := "text/plain; charset=utf-8"
	if strings.HasSuffix(rel, ".pdf") {
		ct = "application/pdf"
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Content-Disposition", "inline")
	w.Header().Set("Content-Length", strconv.FormatInt(st.Size(), 10))
	io.Copy(w, f)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func (s *Server) lifecycleCommand(w http.ResponseWriter, r *http.Request) {
	lc := s.cfg.Lifecycle
	if r.URL.Path == "/api/closing" {
		// A page that closes frees the role at once. A duplicate never reaches
		// this point: guard rejects it, so it cannot count as the Dashboard closing.
		if isBrowserPage(r) {
			s.dashboard.release(r.Header.Get(pageHeader))
		}
		lc.Closing()
		w.WriteHeader(http.StatusNoContent)
		return
	}
	var in struct{ ID, Choice, Source, Current, Batch string }
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&in); err != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	if b := s.currentBatch(); b != "" {
		if r.URL.Path == "/api/ask" && in.Batch != b {
			writeJSON(w, 200, map[string]string{"via": "batch", "batch": b})
			return
		}
		if r.URL.Path == "/api/quit" && (in.Choice == "stop" || in.Choice == "force") || r.URL.Path == "/api/ask" && in.Batch != "" {
			if e := s.discardForQuit(in.Batch); e != nil {
				writeJSON(w, 409, Conflict{Error: "Discard the open batch before quitting."})
				return
			}
		}
	}
	switch r.URL.Path {
	case "/api/cancel-call":
		if s.cfg.Workspace != nil && (in.Current == "" || s.projected(r.Context(), lc.Snapshot()).Current != in.Current) {
			http.Error(w, "call outside current profile", 409)
			return
		}
		if !lc.CancelCall(in.Current) {
			http.Error(w, "call is no longer cancellable", http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, s.projected(r.Context(), lc.Snapshot()))
	case "/api/ask":
		writeJSON(w, http.StatusOK, lc.Ask(r.Context(), in.Source))
	case "/api/answer":
		if err := lc.Answer(in.ID, in.Choice); err != nil {
			code := http.StatusBadRequest
			if errors.Is(err, lifecycle.ErrQuestion) {
				code = http.StatusNotFound
			}
			http.Error(w, err.Error(), code)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	case "/api/quit":
		if err := lc.Quit(in.Choice, in.Source); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, http.StatusOK, s.projected(r.Context(), lc.Snapshot()))
	}
}

// Publish appends an event and wakes stream readers.
func (s *Server) Publish(typ string, data json.RawMessage) Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	e := Event{ID: fmt.Sprintf("%s:%d", s.epoch, s.seq), Type: typ, Data: data}
	s.events = append(s.events, e)
	if len(s.events) > s.cfg.Retain {
		s.events = s.events[len(s.events)-s.cfg.Retain:]
	}
	for w := range s.waiters {
		close(w)
		delete(s.waiters, w)
	}
	return e
}

// Restart simulates a backend restart: a new epoch and no retained events.
func (s *Server) Restart() {
	s.mu.Lock()
	s.epoch, s.seq, s.events = randHex(4), 0, nil
	s.mu.Unlock()
}

// since returns events after lastID, or resync=true when lastID cannot be
// resumed (other epoch or older than the retained window).
func (s *Server) since(lastID string) (evs []Event, resync bool, wait chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var after int64
	if lastID != "" {
		ep, sq, ok := strings.Cut(lastID, ":")
		n, err := strconv.ParseInt(sq, 10, 64)
		if !ok || err != nil || ep != s.epoch || n > s.seq {
			return nil, true, nil
		}
		after = n
		if len(s.events) > 0 {
			first, _ := strconv.ParseInt(strings.SplitN(s.events[0].ID, ":", 2)[1], 10, 64)
			if after < first-1 {
				return nil, true, nil
			}
		}
	}
	for _, e := range s.events {
		n, _ := strconv.ParseInt(strings.SplitN(e.ID, ":", 2)[1], 10, 64)
		if n > after {
			evs = append(evs, e)
		}
	}
	if len(evs) == 0 {
		wait = make(chan struct{})
		s.waiters[wait] = struct{}{}
	}
	return evs, false, wait
}

// stream serves text/event-stream to a fetch() reader (EventSource cannot
// send the token header). Resume uses Last-Event-ID.
func (s *Server) stream(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "no streaming", http.StatusInternalServerError)
		return
	}
	last := r.Header.Get("Last-Event-ID")
	kind := r.Header.Get("X-Client")
	lc := s.cfg.Lifecycle
	page := r.Header.Get(pageHeader)
	if kind == "tab" && isBrowserPage(r) {
		// A duplicate page gets no stream and is not counted as a tab.
		detach, ok := s.dashboard.attach(page)
		if !ok {
			rejectDuplicate(w)
			return
		}
		defer detach()
	}
	if lc != nil && (kind == "tab" || kind == "spine") {
		if last == "" {
			s.mu.Lock()
			last = fmt.Sprintf("%s:%d", s.epoch, s.seq)
			s.mu.Unlock()
		}
		lc.Connect(kind)
		defer lc.Disconnect(kind)
	}
	warningID := ""
	if kind != "spine" && s.cfg.PendingWarning != nil {
		warning, err := s.cfg.PendingWarning()
		if err != nil {
			http.Error(w, "warning record unavailable", 500)
			return
		}
		if warning != nil {
			b, _ := json.Marshal(warning)
			warningID = s.Publish("warning", b).ID
		}
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.WriteHeader(http.StatusOK)
	fl.Flush()
	for {
		s.dashboard.touch(page)
		evs, resync, wait := s.since(last)
		if resync {
			s.mu.Lock()
			snap, _ := json.Marshal(map[string]any{"epoch": s.epoch, "seq": s.seq})
			id := fmt.Sprintf("%s:%d", s.epoch, s.seq)
			s.mu.Unlock()
			fmt.Fprintf(w, "id: %s\nevent: resync\ndata: %s\n\n", id, snap)
			fl.Flush()
			last = id
			if lc != nil {
				lc.PublishSnapshot()
			}
			continue
		}
		for _, e := range evs {
			if e.Type == "warning" && e.ID != warningID {
				last = e.ID
				continue
			}
			if s.cfg.Workspace != nil && lc != nil {
				if e.Type == "lifecycle" {
					e.Data, _ = json.Marshal(s.projected(r.Context(), lc.Snapshot()))
				}
				if e.Type == "tab-closed" {
					var data map[string]any
					if json.Unmarshal(e.Data, &data) == nil {
						data["state"] = s.projected(r.Context(), lc.Snapshot())
						e.Data, _ = json.Marshal(data)
					}
				}
			}
			fmt.Fprintf(w, "id: %s\nevent: %s\ndata: %s\n\n", e.ID, e.Type, e.Data)
			last = e.ID
		}
		fl.Flush()
		if wait == nil {
			continue
		}
		select {
		case <-s.done:
			return
		case <-r.Context().Done():
			s.mu.Lock()
			delete(s.waiters, wait)
			s.mu.Unlock()
			return
		case <-wait:
		case <-time.After(15 * time.Second):
			fmt.Fprint(w, ": keepalive\n\n")
			fl.Flush()
			s.mu.Lock()
			delete(s.waiters, wait)
			s.mu.Unlock()
		}
	}
}

func (s *Server) benchmark(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Benchmark == nil {
		http.NotFound(w, r)
		return
	}
	ctx := r.Context()
	if s.cfg.Workspace != nil {
		s.profile.mu.RLock()
		defer s.profile.mu.RUnlock()
		if s.profile.active == "" || r.Header.Get("X-Profile-Scope") != s.profile.scope {
			http.Error(w, "profile changed", 409)
			return
		}
		ctx = context.WithValue(ctx, scopeKey{}, s.profile.active)
	}
	rows, err := s.workspaceBenchmarks(ctx)
	if err != nil {
		http.Error(w, "benchmark unavailable", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, rows)
}

// refreshAllWaiting counts open review items of every paper at startup, so
// progress reports items before any new result arrives.
func (s *Server) refreshAllWaiting() {
	if s.cfg.Workspace != nil {
		es, err := s.cfg.Workspace.Entries(context.Background(), "", true)
		if err != nil {
			log.Printf("refresh waiting: %v", err)
			return
		}
		for _, e := range es {
			unlock := s.cfg.Loop.Scheduler.LockPaper(e.ID)
			s.refreshWaiting(e.ID)
			unlock()
		}
		return
	}
	dirs, err := os.ReadDir(s.cfg.Root)
	if err != nil {
		log.Printf("refresh review waiting: %v", err)
		return
	}
	for _, dir := range dirs {
		if dir.IsDir() && digestID(dir.Name()) {
			unlock := s.cfg.Loop.Scheduler.LockPaper(dir.Name())
			s.refreshWaiting(dir.Name())
			unlock()
		}
	}
}

func (s *Server) resultCommitted(p, run string) {
	s.notify("run", p, run)
	s.notify("review", p, run)
	s.refreshWaiting(p)
	s.refreshAlerts()
}
