package api

import (
	"encoding/json"
	"net/http"
	"regexp"
	"sync"
	"time"
)

// One browser page at a time holds the Dashboard role (issue 40). The
// holder may change state. A duplicate page may not, even when its request
// reaches the backend.
const (
	// dashboardGrace keeps the role for the holder after its last stream
	// closed. A reload or a short disconnect fits inside. A crash does not
	// block recovery for longer.
	dashboardGrace = 10 * time.Second
	// dashboardStale ends the role of a holder whose stream stays open but
	// silent. The stream writes at least every 15 s.
	dashboardStale = 45 * time.Second
	// pageHeader carries the random ID of one page load.
	pageHeader = "X-Page"
)

type dashboardRole struct {
	mu      sync.Mutex
	now     func() time.Time
	holder  string
	streams int
	seen    time.Time // last claim, stream activity, or the close of the last stream
}

func newDashboardRole() *dashboardRole { return &dashboardRole{now: time.Now} }

// live reports whether the holder still counts as present. Caller holds mu.
func (d *dashboardRole) live() bool {
	if d.holder == "" {
		return false
	}
	age := d.now().Sub(d.seen)
	if d.streams > 0 {
		return age <= dashboardStale
	}
	return age <= dashboardGrace
}

// claim grants the role to id when it is free, expired, or already id's.
// A stale page that returns while another page holds the role gets false.
func (d *dashboardRole) claim(id string) bool {
	if id == "" {
		return false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.holder == id {
		d.seen = d.now()
		return true
	}
	if d.live() {
		return false
	}
	d.holder, d.streams, d.seen = id, 0, d.now()
	return true
}

func (d *dashboardRole) holds(id string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return id != "" && d.holder == id
}

// attach claims the role and counts one open stream. The caller calls detach
// when the stream ends.
func (d *dashboardRole) attach(id string) (detach func(), ok bool) {
	if !d.claim(id) {
		return nil, false
	}
	d.mu.Lock()
	d.streams++
	d.seen = d.now()
	d.mu.Unlock()
	return func() {
		d.mu.Lock()
		defer d.mu.Unlock()
		if d.holder == id && d.streams > 0 {
			d.streams--
			d.seen = d.now()
		}
	}, true
}

func (d *dashboardRole) touch(id string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.holder == id {
		d.seen = d.now()
	}
}

// release frees the role at once. The page sends its closing beacon when it
// unloads, so a reload then claims the role without waiting for the grace.
func (d *dashboardRole) release(id string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if id != "" && d.holder == id {
		d.holder, d.streams = "", 0
	}
}

// isBrowserPage tells browser pages from other clients. A browser sets
// Sec-Fetch-Site on every request to 127.0.0.1 and page script cannot remove
// or forge it. The launcher and Go tests do not send it. Origin cannot decide
// this, because command routes require it from every client. The token stays
// the security boundary. This check only keeps duplicate pages from acting.
func isBrowserPage(r *http.Request) bool { return r.Header.Get("Sec-Fetch-Site") != "" }

func rejectDuplicate(w http.ResponseWriter) {
	w.Header().Set("X-Dashboard", "duplicate")
	writeJSON(w, http.StatusForbidden, Conflict{Error: "This page is not the working Dashboard."})
}

func (s *Server) dashboardRoutes(mux *http.ServeMux) {
	mux.Handle("POST /api/dashboard/claim", s.guard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role := "duplicate"
		if s.dashboard.claim(r.Header.Get(pageHeader)) {
			role = "active"
		}
		writeJSON(w, http.StatusOK, map[string]string{"role": role})
	})))
	// The launcher asks the working Dashboard to show a view, so it does not
	// open a second tab.
	mux.Handle("POST /api/dashboard/navigate", s.guard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in struct{ View string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&in) != nil || !ValidView(in.View) {
			http.Error(w, "bad view", http.StatusBadRequest)
			return
		}
		// Without a Dashboard tab the caller opens one instead.
		if s.cfg.Lifecycle == nil || s.cfg.Lifecycle.Snapshot().Tabs == 0 {
			writeJSON(w, http.StatusConflict, Conflict{Error: "No Dashboard tab is open."})
			return
		}
		data, _ := json.Marshal(map[string]string{"view": in.View})
		s.Publish("navigate", data)
		writeJSON(w, http.StatusOK, struct{}{})
	})))
	// The working Dashboard asks the launcher to show its native window or
	// its menu bar panel (issue 38). Showing a view changes no state.
	mux.Handle("POST /api/launcher/show", s.guard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in struct{ View string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&in) != nil || in.View != "window" && in.View != "panel" {
			http.Error(w, "bad view", http.StatusBadRequest)
			return
		}
		if s.cfg.Lifecycle == nil || s.cfg.Lifecycle.Snapshot().Spines == 0 {
			writeJSON(w, http.StatusConflict, Conflict{Error: "The app is not connected."})
			return
		}
		data, _ := json.Marshal(map[string]string{"view": in.View})
		s.Publish("show", data)
		writeJSON(w, http.StatusOK, struct{}{})
	})))
}

var viewPattern = regexp.MustCompile(`^(reviews|pauses|paper/[0-9a-f]{64}/(plan|run|review|finalize|done|confirm|result))$`)

// ValidView accepts the views that a launcher link can request.
func ValidView(v string) bool { return viewPattern.MatchString(v) }
