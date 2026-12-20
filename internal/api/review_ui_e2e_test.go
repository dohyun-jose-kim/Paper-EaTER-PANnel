package api

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/chromedp/chromedp"
)

// faultJS wraps fetch in the page. fault.load fails GET /api/review with 503,
// fault.save fails a response with that HTTP status, and fault.posts counts
// the response requests that the UI sent.
const faultJS = `(() => {
  const real = window.fetch;
  window.fault = {load: false, save: 0, posts: 0};
  const fail = (status) => Promise.resolve(new Response(JSON.stringify({error: "simulated failure"}), {status}));
  window.fetch = (path, init) => {
    if (String(path).startsWith("/api/review?") && fault.load) return fail(503);
    if (path === "/api/review/responses") {
      fault.posts++;
      if (fault.save) return fail(fault.save);
    }
    return real(path, init);
  };
  return true;
})()`

const reviewPanel = `.review-grid > section.panel:last-child`

// button is a page expression: the first button in scope that starts with label.
func button(scope, label string) string {
	return fmt.Sprintf(`[...document.querySelectorAll(%q)].find(b => b.textContent.trim().startsWith(%q))`, scope+" button", label)
}

func (e *e2e) has(text string) bool { return strings.Contains(e.text(), text) }

func (e *e2e) typeText(text string) {
	e.t.Helper()
	js[bool](e, fmt.Sprintf(`(() => {
  const a = document.querySelector("#edit-text");
  Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, "value").set.call(a, %q);
  a.dispatchEvent(new Event("input", {bubbles: true}));
  return true;
})()`, text))
	e.wait("typed text", fmt.Sprintf(`document.querySelector("#edit-text").value === %q`, text))
}

// edit opens the editor and returns the text it starts from.
func (e *e2e) edit() string {
	e.t.Helper()
	e.wait("Edit text enabled", `(() => { const b = `+button(reviewPanel, "Edit text")+`; return !!b && !b.disabled; })()`)
	e.click(reviewPanel+" button", "Edit text")
	e.wait("editor", `!!document.querySelector("#edit-text")`)
	return js[string](e, `document.querySelector("#edit-text").value`)
}

func (e *e2e) cancelEdit() {
	e.t.Helper()
	e.click(reviewPanel+" button", "Cancel")
	e.wait("editor closed", `!document.querySelector("#edit-text")`)
}

func reviewFixture(t *testing.T) string {
	t.Helper()
	fixture, err := filepath.Abs("../../testdata/fixtures/arxiv-2612.17337v1.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(fixture); err != nil {
		t.Skip("fixture missing")
	}
	return fixture
}

// TestUIReviewFailures covers failed review loads (initial and refresh) and
// the life of an unsaved edit: cancelled, saved and failed to save.
func TestUIReviewFailures(t *testing.T) {
	fixture := reviewFixture(t)
	e := newE2E(t)
	js[bool](e, faultJS)
	e.goTo("#/import")
	if err := chromedp.Do(e.ctx, chromedp.SetUploadFiles(`input[type=file]`, []string{fixture})); err != nil {
		t.Fatal(err)
	}
	e.wait("plan tab", `location.hash.startsWith("#/paper/") && location.hash.endsWith("/plan")`)
	base := "#/paper/" + strings.Split(js[string](e, `location.hash`), "/")[2]

	// An empty successful response is not an error.
	e.goTo(base + "/review")
	e.wait("empty review", `document.body.innerText.includes("No review items")`)

	// Three votes give the queue its items.
	e.voted(strings.Split(base, "/")[2])
	e.settled(3)

	// A failed initial load replaces the loading message; Retry restores the queue.
	e.goTo("#/")
	e.wait("library", `document.body.innerText.includes("Paper library") || !!document.querySelector('a[href^="#/paper/"]')`)
	js[bool](e, `(fault.load = true)`)
	e.goTo(base + "/review")
	e.wait("initial load error", `document.body.innerText.includes("Could not load the review: simulated failure")`)
	if e.has("Loading review") || e.has("No review items") || !e.has("(unknown)") {
		t.Fatalf("failed initial load: %s", e.text())
	}
	e.goTo(base + "/confirm")
	e.wait("unknown count", `document.body.innerText.includes("The number of unresolved items is unknown")`)
	if !js[bool](e, button("section.panel", "Prepare change set")+`.disabled`) {
		t.Fatal("a change set can be prepared without a review snapshot")
	}
	e.goTo(base + "/review")
	js[bool](e, `(fault.load = false, true)`)
	e.click(".notice.error button", "Retry")
	e.wait("queue after Retry", `document.querySelectorAll(".queue-item").length > 0 && !document.querySelector(".notice.error button")`)

	// A failed refresh keeps the queue, marks it as stale and blocks responses.
	js[bool](e, `(fault.load = true)`)
	e.s.Publish("review", []byte(`{}`))
	e.wait("stale notice", `document.body.innerText.includes("Could not refresh the review: simulated failure")`)
	if !js[bool](e, `document.querySelectorAll(".queue-item").length > 0 && `+button(reviewPanel, "Reject all")+`.disabled`) {
		t.Fatalf("stale review: %s", e.text())
	}
	e.goTo(base + "/confirm")
	e.wait("unknown count when stale", `document.body.innerText.includes("The number of unresolved items is unknown")`)
	if !js[bool](e, button("section.panel", "Prepare change set")+`.disabled`) {
		t.Fatal("a change set can be prepared from a stale snapshot")
	}
	js[bool](e, `(fault.load = false, true)`)
	e.click(".notice.error button", "Retry")
	e.wait("count after Retry", `document.body.innerText.includes("review items are unresolved") && !`+button("section.panel", "Prepare change set")+`.disabled`)

	// Cancel discards the draft of an item without a response; nothing is sent.
	e.goTo(base + "/review")
	e.wait("queue", `document.querySelectorAll(".queue-item").length > 0`)
	js[bool](e, `([...document.querySelectorAll(".queue-item")].find(b => b.textContent.includes("No majority")).click(), true)`)
	e.wait("no-majority item", `document.querySelector("`+reviewPanel+` h2").textContent === "No majority"`)
	original := e.edit()
	e.typeText("cancelled draft")
	e.cancelEdit()
	if got := e.edit(); got != original {
		t.Fatalf("reopened editor holds %q, want %q", got, original)
	}
	if n := js[int](e, `fault.posts`); n != 0 {
		t.Fatalf("Cancel sent %d responses", n)
	}

	// A failed save keeps the draft, for an error and for a version conflict.
	e.typeText("saved text")
	for _, f := range []struct {
		status int
		notice string
	}{{503, "simulated failure"}, {409, "This item changed after it was loaded"}} {
		js[bool](e, fmt.Sprintf(`(fault.save = %d, true)`, f.status))
		e.click(reviewPanel+" button", "Save edited text")
		e.wait("failed save", fmt.Sprintf(`document.body.innerText.includes(%q) && !%s.disabled`, f.notice, button(reviewPanel, "Save edited text")))
		if got := js[string](e, `document.querySelector("#edit-text").value`); got != "saved text" {
			t.Fatalf("draft after HTTP %d: %q", f.status, got)
		}
	}
	js[bool](e, `(fault.save = 0, true)`)
	e.click(reviewPanel+" button", "Save edited text")
	e.wait("saved", `!document.querySelector("#edit-text") && document.body.innerText.includes("Current response: Edited")`)

	// Cancel on a saved edit returns to the saved text and keeps the response.
	posts := js[int](e, `fault.posts`)
	if got := e.edit(); got != "saved text" {
		t.Fatalf("editor of a saved edit holds %q", got)
	}
	e.typeText("second cancelled draft")
	e.cancelEdit()
	if got := e.edit(); got != "saved text" {
		t.Fatalf("editor after Cancel holds %q", got)
	}
	if n := js[int](e, `fault.posts`); n != posts || !e.has("Current response: Edited") {
		t.Fatalf("Cancel changed the saved response: %d requests, want %d", n, posts)
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.problems) > 0 {
		t.Fatalf("browser problems:\n%s", strings.Join(slices.Compact(e.problems), "\n"))
	}
}
