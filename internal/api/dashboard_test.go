package api

import (
	"testing"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
)

func TestDashboardRole(t *testing.T) {
	now := time.Now()
	d := newDashboardRole()
	d.now = func() time.Time { return now }

	if !d.claim("a") || d.claim("b") || !d.holds("a") || d.holds("b") || d.claim("") {
		t.Fatal("one page holds the role")
	}
	// A reload: the page sends its closing beacon, and the next page loads at once.
	d.release("b") // a duplicate cannot release it
	if !d.holds("a") {
		t.Fatal("a duplicate released the role")
	}
	d.release("a")
	if !d.claim("b") {
		t.Fatal("reload could not claim the role")
	}

	// A short disconnect keeps the role for the holder.
	detach, ok := d.attach("b")
	if !ok {
		t.Fatal("holder could not attach")
	}
	detach()
	now = now.Add(dashboardGrace - time.Second)
	if d.claim("c") {
		t.Fatal("role taken inside the grace")
	}
	if !d.claim("b") {
		t.Fatal("holder could not return inside the grace")
	}

	// A crash gives no beacon. After the grace the role is free. The stale page returns too late.
	detach, _ = d.attach("b")
	detach()
	now = now.Add(dashboardGrace + time.Second)
	if !d.claim("c") {
		t.Fatal("a stale holder blocked recovery")
	}
	if d.claim("b") || d.holds("b") {
		t.Fatal("a stale page took the role back")
	}

	// A silent open stream also expires. Its late detach changes nothing.
	detach, _ = d.attach("c")
	now = now.Add(dashboardStale - time.Second)
	if d.claim("d") {
		t.Fatal("a live stream lost the role")
	}
	d.touch("c")
	now = now.Add(dashboardStale + time.Second)
	if !d.claim("d") {
		t.Fatal("a silent stream blocked recovery")
	}
	detach()
	if !d.holds("d") {
		t.Fatal("a stale detach changed the holder")
	}
}

func TestDuplicatePageCannotChangeState(t *testing.T) {
	s := lifecycleServer(t)
	call := func(method, path, page string, browser bool) int {
		hdr := map[string]string{"X-App-Token": s.Token(), "Origin": s.Origin()}
		if page != "" {
			hdr["X-Page"] = page
		}
		if browser {
			hdr["Sec-Fetch-Site"] = "same-origin"
		}
		return do(t, s, method, path, hdr).StatusCode
	}
	if got := call("POST", "/api/dashboard/claim", "a", true); got != 200 {
		t.Fatal(got)
	}
	if !s.dashboard.holds("a") || s.dashboard.holds("b") {
		t.Fatal("wrong holder")
	}
	// The duplicate's request reaches the backend and is refused.
	if got := call("POST", "/api/closing", "b", true); got != 403 {
		t.Fatalf("duplicate closing: %d", got)
	}
	if got := call("POST", "/api/answer", "b", true); got != 403 {
		t.Fatalf("duplicate answer: %d", got)
	}
	// A duplicate gets no event stream and is not counted as a tab.
	hdr := map[string]string{"X-App-Token": s.Token(), "X-Client": "tab", "X-Page": "b", "Sec-Fetch-Site": "same-origin"}
	if got := do(t, s, "GET", "/api/events", hdr).StatusCode; got != 403 {
		t.Fatalf("duplicate stream: %d", got)
	}
	if n := s.cfg.Lifecycle.Snapshot().Tabs; n != 0 {
		t.Fatalf("tabs %d", n)
	}
	// The holder acts. Its closing beacon frees the role for the next page load.
	if got := call("POST", "/api/closing", "a", true); got != 204 {
		t.Fatalf("holder closing: %d", got)
	}
	if got := call("POST", "/api/dashboard/claim", "b", true); got != 200 || !s.dashboard.holds("b") {
		t.Fatal("reload could not claim")
	}
	// The launcher is not a browser page. It sends no page ID.
	if got := call("POST", "/api/closing", "", false); got != 204 {
		t.Fatalf("launcher closing: %d", got)
	}
}

func TestAlertsPerRunWithoutDuplicates(t *testing.T) {
	reviewed := map[string]bool{}
	run := func(r scheduler.RunSummary, open int) string { return classifyRun(r, open, reviewed) }
	base := scheduler.RunSummary{Run: "r1", Paper: "p", ThisSession: true}

	r := base
	r.Active = true // one call is done, another still runs
	r.Usable = 1
	if run(r, 0) != "" {
		t.Fatal("a single finished call announced the pipeline")
	}
	r.Active, r.ReviewWaiting = false, 1
	if run(r, 0) != "" {
		t.Fatal("an unsettled result announced")
	}
	// Complete and action required: one alert, the review one. Repeated checks give the same alert.
	for range 3 {
		if run(r, 2) != AlertReview {
			t.Fatal("want review")
		}
	}
	// The review is resolved: the reason ends and no completion alert follows.
	r.ReviewWaiting = 0
	if run(r, 0) != "" {
		t.Fatal("a resolved review turned into a completion alert")
	}

	done := scheduler.RunSummary{Run: "r2", Paper: "p", ThisSession: true, Usable: 1}
	if run(done, 0) != AlertComplete {
		t.Fatal("want complete")
	}
	failed := scheduler.RunSummary{Run: "r3", Paper: "p", ThisSession: true, Failed: 1}
	if run(failed, 0) != AlertFailed {
		t.Fatal("want failed")
	}
	failed.Cancelled = 1
	if run(failed, 0) != "" {
		t.Fatal("a user cancel announced a failure")
	}
	old := scheduler.RunSummary{Run: "r4", Paper: "p", Usable: 1}
	if run(old, 0) != "" {
		t.Fatal("an old run announced completion")
	}
	old.ReviewWaiting = 1
	if run(old, 1) != AlertReview {
		t.Fatal("an old run that waits for review still needs the user")
	}
	held := scheduler.RunSummary{Run: "r5", Paper: "p", ThisSession: true, Waiting: true}
	if run(held, 0) != "" {
		t.Fatal("a run held by a limit announced")
	}
}

func TestAlertEventPublishedOnlyOnChange(t *testing.T) {
	s := lifecycleServer(t)
	s.refreshAlerts()
	n := len(s.events)
	s.refreshAlerts()
	s.refreshAlerts()
	if len(s.events) != n {
		t.Fatal("an unchanged set was published again")
	}
}
