package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/cdproto/cdp"
	cdplog "github.com/chromedp/cdproto/log"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/lifecycle"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

// e2e drives the product UI in Chrome against the real backend with the
// fake claude CLI (three voters: a split on page 1, a near pair on page 2
// and a missing output on page 3).
type e2e struct {
	t     *testing.T
	ctx   context.Context
	s     *Server
	sched *scheduler.Scheduler
	bin   string // directory of the fake CLI and its change markers

	mu       sync.Mutex
	problems []string // CSP violations and uncaught exceptions
}

func newE2E(t *testing.T) *e2e { return newProfileE2E(t, false) }
func newProfileE2E(t *testing.T, enabled bool) *e2e {
	ctx, done := browser(t) // bounded at 90 s; the loop takes about 30 s
	t.Cleanup(done)
	dir := t.TempDir()
	bin := filepath.Join(dir, "fakecli")
	if b, err := exec.Command("go", "build", "-o", bin, "../../cmd/fakecli").CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, b)
	}
	if err := os.Symlink(bin, filepath.Join(dir, "claude")); err != nil {
		t.Fatal(err)
	}
	routes, err := InstalledRoutes(dir)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	db, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "app.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	var ws *workspace.Store
	if enabled {
		ws, err = workspace.Open(t.Context(), db, root)
		if err != nil {
			t.Fatal(err)
		}
		root = filepath.Join(root, "papers")
		if err = os.Mkdir(root, 0700); err != nil {
			t.Fatal(err)
		}
	}
	sched, err := scheduler.Open(db, scheduler.Config{Root: root, Routes: routes, Workspace: ws})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sched.Close() })
	s, err := Start(Config{Root: root, Workspace: ws, Loop: &Loop{Scheduler: sched, Routes: routes, TempDir: t.TempDir(), Voters: []int{1, 3}}, Lifecycle: lifecycle.New(sched, nil)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	e := &e2e{t: t, ctx: ctx, s: s, sched: sched, bin: dir}
	chromedp.Listen(ctx, func(ev any) {
		e.mu.Lock()
		defer e.mu.Unlock()
		switch v := ev.(type) {
		case *cdplog.EventEntryAdded:
			if strings.Contains(v.Entry.Text, "Content Security Policy") || v.Entry.Source == cdplog.EntrySourceSecurity {
				e.problems = append(e.problems, "csp: "+v.Entry.Text)
			}
		case *runtime.EventExceptionThrown:
			msg := v.ExceptionDetails.Text
			if x := v.ExceptionDetails.Exception; x != nil {
				msg += " " + x.Description
			}
			e.problems = append(e.problems, "exception: "+msg)
		case *page.EventJavascriptDialogOpening:
			// The pause strip asks before it cancels calls.
			go chromedp.Do(ctx, chromedp.Func(func(ctx context.Context, tg *chromedp.Target) error {
				_, err := cdp.Call(ctx, tg, page.HandleJavaScriptDialog, page.HandleJavaScriptDialogParams{Accept: true})
				return err
			}))
		}
	})
	enable := chromedp.Func(func(ctx context.Context, tg *chromedp.Target) error {
		_, err := cdp.Call(ctx, tg, cdplog.Enable, cdp.Empty{})
		return err
	})
	if err := chromedp.Do(ctx, chromedp.Navigate("about:blank"), enable, pageIDHook); err != nil {
		t.Fatal(err)
	}
	if enabled {
		if err := chromedp.Do(ctx, chromedp.Navigate(s.URL()), chromedp.WaitVisible("section.panel input"), chromedp.SendKeys("section.panel input", "Fixture one")); err != nil {
			t.Fatal(err)
		}
		e.click("section.panel button", "Create profile")
		e.wait("profile library", `document.body.innerText.includes("Paper library")`)
	} else {
		open(t, ctx, s.URL())
	}
	return e
}

// js runs an expression in the page.
func js[T any](e *e2e, expr string) T {
	e.t.Helper()
	return eval[T](e.t, e.ctx, expr)
}

// wait polls a page expression until it is true.
func (e *e2e) wait(what, expr string) {
	e.t.Helper()
	ctx, cancel := context.WithTimeout(e.ctx, 30*time.Second)
	defer cancel()
	if _, err := chromedp.Run(ctx, chromedp.Poll[bool](expr)); err != nil {
		body := js[string](e, `document.body.innerText.slice(0, 4000)`)
		e.t.Fatalf("waiting for %s: %v\npage: %s", what, err, body)
	}
}

// click presses the first enabled button (or link) whose text starts with
// label; scope is a CSS selector.
func (e *e2e) click(scope, label string) {
	e.t.Helper()
	ok := js[bool](e, fmt.Sprintf(`(() => {
  const el = [...document.querySelectorAll(%q)].find(b => !b.disabled && b.textContent.trim().startsWith(%q));
  if (!el) return false;
  el.click();
  return true;
})()`, scope, label))
	if !ok {
		e.t.Fatalf("no %q in %s; page: %s", label, scope, js[string](e, `document.body.innerText.slice(0, 1500)`))
	}
}

func (e *e2e) text() string { return js[string](e, `document.body.innerText`) }

func (e *e2e) goTo(hash string) {
	e.t.Helper()
	js[bool](e, fmt.Sprintf(`(location.hash = %q, true)`, hash))
}

// settled waits until the scheduler has no queued or running call.
func (e *e2e) settled(planned int) {
	e.t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for {
		p := e.sched.Snapshot()
		if p.Done == planned && p.Phase != "processing" {
			return
		}
		if time.Now().After(deadline) {
			e.t.Fatalf("run did not settle: %+v", p)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// plan chooses the claude route and builds the draft of one whole-paper call.
func (e *e2e) plan() int {
	e.t.Helper()
	e.wait("route table", `[...document.querySelectorAll("label")].some(l => l.textContent.trim() === "claude")`)
	js[bool](e, `(() => {
  const option = [...document.querySelectorAll("label")].find(l => l.textContent.trim() === "claude").querySelector("input");
  if (!option.checked) option.click();
  return true;
})()`)
	e.click("button", "Build plan")
	e.wait("draft", `[...document.querySelectorAll("button")].some(b => b.textContent.startsWith("Approve and run"))`)
	var n int
	if _, err := fmt.Sscanf(js[string](e, `[...document.querySelectorAll("button")].find(b => b.textContent.startsWith("Approve and run")).textContent`), "Approve and run %d call", &n); err != nil {
		e.t.Fatal(err)
	}
	return n
}

// voted runs three calls through the API. Users cannot choose them while 3 and 5
// votes are suspended, but the review code still has to handle such runs.
func (e *e2e) voted(paper string) {
	e.t.Helper()
	code := js[int](e, fmt.Sprintf(`(async () => {
  const headers = {"X-App-Token": sessionStorage.getItem("token"), "Content-Type": "application/json", "X-Page": window.__pageId};
  if (%t) headers["X-Profile-Scope"] = (await (await fetch("/api/profiles", {headers})).json()).scope;
  const post = (path, body) => fetch(path, {method:"POST", headers, body:JSON.stringify(body)});
  const built = await post("/api/plans", {paper:%q, routes:[{cli:"claude", model:%q, effort:"medium"}], repeats:3});
  if (!built.ok) return built.status;
  const draft = await built.json();
  return (await post("/api/plans/" + draft.runId + "/approve", {displayedDigest: draft.digest})).status;
})()`, e.s.cfg.Workspace != nil, paper, cli.DefaultProfiles[cli.Claude].Model))
	if code != 200 {
		e.t.Fatalf("three-vote run: %d", code)
	}
}

// answer responds to every open review item: Same for a near match (first),
// Select the first candidate for no majority, Acknowledge for a missing output.
func (e *e2e) answer() map[string]int {
	e.t.Helper()
	kinds := map[string]int{}
	// A missing whole-paper output leaves two items on every page.
	for range 100 {
		state := js[string](e, `(() => {
  const items = [...document.querySelectorAll(".queue-item")].filter(b => !b.dataset.resolved);
  // Near matches first, so a same judgment can form the page-2 majority.
  const open = items.find(b => b.textContent.includes("Near match")) ?? items[0];
  if (!open) return "done";
  open.click();
  return open.textContent;
})()`)
		if state == "done" {
			return kinds
		}
		e.wait("item panel", `!!document.querySelector(".queue-item.active")`)
		before := js[string](e, `document.querySelector(".review-controls p").textContent`)
		kind := js[string](e, `document.querySelectorAll(".review-grid > section.panel")[1].querySelector(".section-head h2").textContent`)
		kinds[kind]++
		panel := `.review-grid > section.panel:last-child button`
		switch kind {
		case "Near match":
			e.click(panel, "Same")
		case "Missing output":
			e.click(panel, "Acknowledge missing output")
		case "No majority":
			if js[bool](e, `[...document.querySelectorAll(".review-grid > section.panel:last-child button")].some(b=>b.textContent.trim().startsWith("Select"))`) {
				e.click(panel, "Select")
			} else {
				e.click(panel, "Acknowledge missing outputs")
			}
		default:
			e.t.Fatalf("unexpected item kind %q", kind)
		}
		e.wait("response saved", fmt.Sprintf(`document.querySelector(".review-controls p").textContent !== %q`, before))
	}
	e.t.Fatal("review did not finish")
	return nil
}

func (e *e2e) review(paper string) ReviewSnapshot {
	e.t.Helper()
	req, _ := http.NewRequest("GET", e.s.Origin()+reviewRef(paper), nil)
	req.Header.Set("X-App-Token", e.s.Token())
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	var snap ReviewSnapshot
	if err := json.NewDecoder(res.Body).Decode(&snap); err != nil {
		e.t.Fatal(err)
	}
	return snap
}

func (e *e2e) post(path string, in any) int {
	e.t.Helper()
	b, _ := json.Marshal(in)
	req, _ := http.NewRequest("POST", e.s.Origin()+path, bytes.NewReader(b))
	req.Header.Set("X-App-Token", e.s.Token())
	req.Header.Set("Origin", e.s.Origin())
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	res.Body.Close()
	return res.StatusCode
}

func (e *e2e) marker(version string) {
	e.t.Helper()
	if err := os.WriteFile(filepath.Join(e.bin, "fakecli.version"), []byte(version), 0600); err != nil {
		e.t.Fatal(err)
	}
}

// TestUILoop walks one paper through the whole loop in the product UI.
func TestUILoop(t *testing.T) {
	fixture, err := filepath.Abs("../../testdata/fixtures/arxiv-2612.17337v1.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(fixture); err != nil {
		t.Skip("fixture missing")
	}
	e := newE2E(t)

	// Import through the file input.
	e.goTo("#/import")
	if err := chromedp.Do(e.ctx, chromedp.SetUploadFiles(`input[type=file]`, []string{fixture})); err != nil {
		t.Fatal(err)
	}
	e.wait("plan tab", `location.hash.startsWith("#/paper/") && location.hash.endsWith("/plan")`)
	paper := strings.Split(js[string](e, `location.hash`), "/")[2]

	// 1. Nothing runs before approval.
	planned := e.plan()
	if p := e.sched.Snapshot(); p.Planned != 0 || p.Done != 0 {
		t.Fatalf("dispatch before approval: %+v", p)
	}

	// 2. A CLI change between plan and run pauses the calls; Continue runs them.
	e.marker("fakecli/v1 rev2")
	e.click("button", "Approve and run")
	e.wait("pause strip", `!!document.querySelector('[data-testid="pause-strip"]')`)
	if s := js[string](e, `document.querySelector('[data-testid="pause-strip"]').textContent`); !strings.Contains(s, "claude calls paused") || !strings.Contains(s, "rev2") {
		t.Fatalf("pause strip: %s", s)
	}
	if p := e.sched.Snapshot(); p.Done != 0 || p.CallsPaused != planned {
		t.Fatalf("calls ran before the decision: %+v", p)
	}
	e.click(`[data-testid="pause-strip"] button`, "Continue with current CLI")
	e.wait("strip gone", `!document.querySelector('[data-testid="pause-strip"]')`)
	e.settled(planned)

	// The plan offers no page calls, page selection or vote count.
	e.goTo("#/paper/" + paper + "/plan")
	e.wait("route table", `!!document.querySelector('input[type=radio][name=route]')`)
	for _, gone := range []string{"Page calls", "Pages to process", "Repeats per route", "voters"} {
		if strings.Contains(js[string](e, `document.querySelector("main")?.innerHTML ?? document.body.innerHTML`), gone) {
			t.Fatalf("plan still shows %q", gone)
		}
	}

	// A route change during a delayed build drops the earlier draft (#31).
	js[bool](e, `(() => {
  const real = window.fetch;
  window.fetch = async (input, init) => {
    const r = await real(input, init);
    if (String(input).endsWith("/api/plans")) { await new Promise(done => { window.__release = done; }); window.fetch = real; }
    return r;
  };
  [...document.querySelectorAll("input[name=route]")].find(i => !i.disabled).click();
  return true;
})()`)
	e.click("button", "Build plan")
	e.wait("held build", `!!window.__release`)
	js[bool](e, `(([...document.querySelectorAll("input[name=route]")].filter(i => !i.disabled && !i.checked)[0]).click(), true)`)
	js[bool](e, `(window.__release(), true)`)
	e.wait("build finished", `[...document.querySelectorAll("button")].some(b => b.textContent === "Build plan" && !b.disabled)`)
	if js[bool](e, `[...document.querySelectorAll("button")].some(b => b.textContent.startsWith("Approve and run"))`) {
		t.Fatal("a draft of the earlier route can be approved")
	}
	if p := e.sched.Snapshot(); p.Planned != planned || p.Done != planned {
		t.Fatalf("building a plan started a call: %+v", p)
	}

	// 3. Review: a three-vote run gives the queue its three scenario items.
	e.voted(paper)
	e.settled(planned + 3)
	// The queue holds the three scenario items; the PDF page renders.
	e.goTo("#/paper/" + paper + "/review")
	e.wait("review queue", `document.querySelectorAll(".queue-item").length > 0`)
	e.wait("pdf page", `(() => { const c = document.querySelector(".sheet canvas"); return !!c && c.width > 0; })()`)
	ink := js[float64](e, `(() => {
  const c = document.querySelector(".sheet canvas");
  const d = c.getContext("2d").getImageData(0, 0, c.width, c.height).data;
  let n = 0;
  for (let i = 0; i < d.length; i += 4) if (d[i] < 200) n++;
  return n;
})()`)
	if ink < 1000 {
		t.Fatalf("PDF page not rendered: %v dark pixels", ink)
	}

	// 4. Override preview before answering: fallbacks carry warnings.
	e.goTo("#/paper/" + paper + "/confirm")
	e.wait("unresolved notice", `document.body.innerText.includes("review items are unresolved")`)
	js[bool](e, `(document.querySelector("section.panel label input[type=checkbox]").click(), true)`)
	e.click("button", "Prepare change set")
	e.wait("override preview", `document.body.innerText.includes("Approve this change set?")`)
	if txt := e.text(); !strings.Contains(txt, "Override: query 1 (arbitrary fallback)") || !strings.Contains(txt, "arbitrary fallback, not a verified result") {
		t.Fatalf("override preview: %s", txt)
	}
	e.click("button", "No, return to review")
	e.wait("review again", `location.hash.endsWith("/review")`)

	// 5. Respond to every item.
	e.wait("review queue", `document.querySelectorAll(".queue-item").length > 0`)
	kinds := e.answer()
	for _, k := range []string{"No majority", "Near match", "Missing output"} {
		if kinds[k] == 0 {
			t.Fatalf("no %s item answered: %v", k, kinds)
		}
	}
	answered := js[string](e, `document.querySelector(".review-controls p").textContent`)

	// 6. No keeps the selections.
	e.goTo("#/paper/" + paper + "/confirm")
	e.click("button", "Prepare change set")
	e.wait("preview", `document.body.innerText.includes("Approve this change set?")`)
	txt := e.text()
	for _, want := range []string{"Your selection", "Majority formed by your same judgment"} {
		if !strings.Contains(txt, want) {
			t.Fatalf("preview lacks %q: %s", want, txt)
		}
	}
	if strings.Contains(txt, "Override:") {
		t.Fatalf("fallback without override: %s", txt)
	}
	e.click("button", "No, return to review")
	e.wait("review again", `location.hash.endsWith("/review") && document.querySelectorAll(".queue-item").length > 0`)
	e.wait("answers kept", fmt.Sprintf(`document.querySelector(".review-controls p").textContent === %q`, answered))

	// 7. A response after the preview makes Yes stale.
	e.goTo("#/paper/" + paper + "/confirm")
	e.click("button", "Prepare change set")
	e.wait("preview", `document.body.innerText.includes("Approve this change set?")`)
	snap := e.review(paper)
	var split string
	voted := snap.Runs[1]
	for _, pg := range voted.Pages {
		for _, it := range pg.Items {
			if it.Kind == "no-majority" {
				split = it.ID
			}
		}
	}
	rv, ev := snap.ResponseVersion, snap.EligibilityVersion
	if code := e.post("/api/review/responses", ResponseRequest{RequestID: "e2e-late", Paper: paper, Run: voted.RunID, Item: split, Kind: "approve-current", BaseResponseVersion: &rv, BaseEligibilityVersion: &ev}); code != 200 {
		t.Fatalf("late response: %d", code)
	}
	e.click("button", "Yes, approve")
	e.wait("stale notice", `document.body.innerText.includes("The review changed after this change set was prepared")`)
	e.click("button", "Prepare change set")
	e.wait("preview", `document.body.innerText.includes("Approve this change set?")`)
	e.click("button", "Yes, approve")
	e.wait("approved", `document.body.innerText.includes("Approved and recorded")`)

	// 8. The review offers no rerun of selected pages.
	e.goTo("#/paper/" + paper + "/review")
	e.wait("review queue", `document.querySelectorAll(".queue-item").length > 0`)
	js[bool](e, `([...document.querySelectorAll(".queue-item")].find(b => b.textContent.includes("No majority")).click(), true)`)
	if strings.Contains(e.text(), "Rerun") {
		t.Fatal("review still offers a rerun")
	}

	// 9. Cancel after a CLI change records the call as a missing output, so
	// there is nothing to approve.
	e.goTo("#/paper/" + paper + "/plan")
	cancelled := e.plan()
	e.marker("fakecli/v1 rev3")
	e.click("button", "Approve and run")
	e.wait("pause strip", `!!document.querySelector('[data-testid="pause-strip"]')`)
	e.click(`[data-testid="pause-strip"] button`, "Cancel these calls")
	e.wait("strip gone", `!document.querySelector('[data-testid="pause-strip"]')`)
	e.settled(planned + 3 + cancelled)
	e.goTo("#/paper/" + paper + "/confirm")
	e.wait("no result to confirm", `document.body.innerText.includes("This run has no usable Markdown result")`)
	if js[bool](e, `[...document.querySelectorAll("button")].some(b => b.textContent.startsWith("Prepare change set"))`) {
		t.Fatal("a cancelled run can be approved")
	}

	// 10. No CSP violation or uncaught exception during the flow.
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.problems) > 0 {
		t.Fatalf("browser problems:\n%s", strings.Join(slices.Compact(e.problems), "\n"))
	}
}
