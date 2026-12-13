package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/lifecycle"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
)

const chromePath = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"

func browser(t *testing.T) (context.Context, func()) {
	t.Helper()
	if testing.Short() {
		t.Skip("browser test")
	}
	if _, err := os.Stat(chromePath); err != nil {
		t.Skip("Chrome not installed")
	}
	if uiStatus() != http.StatusOK {
		t.Skip("UI not built (run npm run build in web/)")
	}
	opts := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.ExecPath(chromePath), chromedp.Flag("headless", "new"))
	actx, acancel := chromedp.NewExecAllocator(context.Background(), opts...)
	ctx, cancel := chromedp.NewContext(actx)
	ctx, tcancel := context.WithTimeout(ctx, 90*time.Second)
	return ctx, func() { tcancel(); cancel(); acancel() }
}

func eval[T any](t *testing.T, ctx context.Context, js string) T {
	t.Helper()
	v, err := chromedp.Run(ctx, chromedp.Evaluate[T](js, chromedp.EvalAwaitPromise))
	if err != nil {
		t.Fatalf("eval %q: %v", js, err)
	}
	return v
}

// open loads the product UI and waits until it holds the token and the top
// bar has its first lifecycle snapshot (the Quit button is enabled).
func open(t *testing.T, ctx context.Context, url string) {
	t.Helper()
	if err := chromedp.Do(ctx, chromedp.Navigate(url), chromedp.WaitVisible(`[data-testid="quit"]`)); err != nil {
		t.Fatal(err)
	}
	if _, err := chromedp.Run(ctx, chromedp.Poll[bool](`!!sessionStorage.getItem("token") && !document.querySelector('[data-testid="quit"]').disabled`)); err != nil {
		t.Fatal(err)
	}
}

// uiServer starts the product backend with a scheduler (no CLI routes) and
// the lifecycle, so the UI loads its real data.
func uiServer(t *testing.T) *Server {
	t.Helper()
	root := t.TempDir()
	db, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "app.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	sched, err := scheduler.Open(db, scheduler.Config{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sched.Close() })
	s, err := Start(Config{Root: root, Loop: &Loop{Scheduler: sched, TempDir: t.TempDir()}, Lifecycle: lifecycle.New(sched, nil)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

// streamJS reads /api/events with fetch(), as the UI does, and returns the
// first n test ("tick") or resync events, or what arrived before the timeout.
const streamJS = `(async (last, n, ms) => {
  const headers = {"X-App-Token": sessionStorage.getItem("token")};
  if (last) headers["Last-Event-ID"] = last;
  const ctl = new AbortController();
  setTimeout(() => ctl.abort(), ms);
  const out = [];
  try {
    const r = await fetch("/api/events", {headers, signal: ctl.signal});
    const reader = r.body.pipeThrough(new TextDecoderStream()).getReader();
    let buf = "";
    while (out.length < n) {
      const {value, done} = await reader.read();
      if (done) break;
      buf += value;
      let i;
      while ((i = buf.indexOf("\n\n")) >= 0 && out.length < n) {
        const e = {};
        for (const line of buf.slice(0, i).split("\n")) {
          const k = line.indexOf(": ");
          if (k > 0) e[line.slice(0, k)] = line.slice(k + 2);
        }
        buf = buf.slice(i + 2);
        if (e.event === "tick" || e.event === "resync") out.push(e);
      }
    }
    ctl.abort();
  } catch (e) {}
  return out;
})`

func TestBrowserPrimitives(t *testing.T) {
	ctx, done := browser(t)
	defer done()
	s := uiServer(t)
	report := map[string]any{}
	defer func() {
		if out := os.Getenv("EV05_OUT"); out != "" {
			b, _ := json.MarshalIndent(report, "", " ")
			os.WriteFile(filepath.Join(out, "browser.json"), b, 0o644)
		}
	}()
	report["userAgent"] = eval[string](t, ctx, `navigator.userAgent`)

	// 1. Token bootstrap through the root redirect: the fragment survives
	// the redirect, moves to sessionStorage and leaves the address.
	open(t, ctx, s.Origin()+"/#t="+s.Token())
	href, _ := chromedp.Run(ctx, chromedp.Location())
	if strings.Contains(href, s.Token()) || !strings.Contains(href, "/ui/") {
		t.Fatalf("token bootstrap: href=%s", href)
	}
	report["tokenRemovedFromURL"] = true
	if st := eval[float64](t, ctx, `fetch("/api/papers", {headers: {"X-App-Token": sessionStorage.getItem("token")}}).then(r => r.status)`); st != 200 {
		t.Fatalf("same-origin api %v", st)
	}
	// Top-level navigation cannot carry the header, so direct API URLs fail.
	if st := eval[float64](t, ctx, `fetch("/api/papers").then(r => r.status)`); st != 401 {
		t.Fatalf("tokenless fetch %v", st)
	}

	// 2. Untrusted text (an uploaded file name) is displayed as text.
	pdf, err := os.ReadFile("../../testdata/fixtures/arxiv-2612.17337v1.pdf")
	if err == nil {
		evil := `<img src=x onerror="window.__pwned=1">`
		var body bytes.Buffer
		m := multipart.NewWriter(&body)
		part, _ := m.CreateFormFile("file", evil+".pdf")
		part.Write(pdf)
		m.Close()
		req, _ := http.NewRequest("POST", s.Origin()+"/api/papers", &body)
		req.Header.Set("X-App-Token", s.Token())
		req.Header.Set("Origin", s.Origin())
		req.Header.Set("Content-Type", m.FormDataContentType())
		res, err := http.DefaultClient.Do(req)
		if err != nil || res.StatusCode != 200 {
			t.Fatalf("upload: %v %v", res, err)
		}
		res.Body.Close()
		if err := chromedp.Do(ctx, chromedp.Reload(), chromedp.WaitVisible(`table a[href^="#/paper/"]`)); err != nil {
			t.Fatal(err)
		}
		text := eval[string](t, ctx, `document.querySelector('table a[href^="#/paper/"]').textContent`)
		if eval[bool](t, ctx, `window.__pwned !== undefined || !!document.querySelector("main img")`) || text != evil {
			t.Fatalf("untrusted markup rendered: %q", text)
		}
		report["untrustedMarkupInert"] = true
	} else {
		t.Log("fixture missing: untrusted-text check skipped")
	}
	// Inline script injected into the UI document is blocked by CSP.
	blocked := eval[bool](t, ctx, `new Promise(res => { const s = document.createElement("script"); s.textContent = "window.__inline=1"; document.body.appendChild(s); setTimeout(() => res(window.__inline === undefined), 100); })`)
	if !blocked {
		t.Fatal("CSP allowed an inline script")
	}
	report["cspBlocksInlineScript"] = true

	// 3. A page on another origin cannot read the API, even with a leaked token.
	attacker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `<!DOCTYPE html><script>
window.result = fetch(%q, {headers: {"X-App-Token": %q}}).then(r => "status " + r.status).catch(e => "blocked: " + e.name);
</script>`, s.Origin()+"/api/papers", s.Token())
	}))
	defer attacker.Close()
	actx, acancel := chromedp.NewContext(ctx)
	defer acancel()
	if err := chromedp.Do(actx, chromedp.Navigate(attacker.URL)); err != nil {
		t.Fatal(err)
	}
	cross := eval[string](t, actx, `window.result`)
	if strings.HasPrefix(cross, "status 200") {
		t.Fatalf("cross-origin read succeeded: %s", cross)
	}
	report["crossOriginWithLeakedToken"] = cross

	// 4. Stream through fetch: live events, resume by id, resync after restart.
	go func() {
		time.Sleep(300 * time.Millisecond)
		for i := 0; i < 3; i++ {
			s.Publish("tick", json.RawMessage(fmt.Sprintf(`{"n":%d}`, i)))
		}
	}()
	evs := eval[[]map[string]string](t, ctx, streamJS+`("", 3, 4000)`)
	if len(evs) < 3 {
		t.Fatalf("stream %v", evs)
	}
	last := evs[len(evs)-1]["id"]
	s.Publish("tick", json.RawMessage(`{"n":"after-disconnect"}`))
	res := eval[[]map[string]string](t, ctx, fmt.Sprintf(streamJS+`(%q, 1, 3000)`, last))
	if len(res) != 1 || !strings.Contains(res[0]["data"], "after-disconnect") {
		t.Fatalf("resume %v", res)
	}
	s.Restart()
	rs := eval[[]map[string]string](t, ctx, fmt.Sprintf(streamJS+`(%q, 1, 3000)`, res[0]["id"]))
	if len(rs) != 1 || rs[0]["event"] != "resync" {
		t.Fatalf("resync %v", rs)
	}
	report["streamResumeResync"] = true
	t.Logf("report %v", report)
}

func TestBrowserQuit(t *testing.T) {
	root, done := browser(t)
	defer done()
	if err := chromedp.Do(root, chromedp.Navigate("about:blank")); err != nil {
		t.Fatal(err)
	}
	s := lifecycleServer(t)
	spine, _ := clientEvents(t, s, "spine")
	for _, background := range []bool{false, true} {
		ctx, cancel := chromedp.NewContext(root)
		defer cancel()
		dialogs := make(chan *page.EventJavascriptDialogOpening, 4)
		chromedp.Listen(ctx, func(ev any) {
			if e, ok := ev.(*page.EventJavascriptDialogOpening); ok {
				dialogs <- e
			}
		})
		open(t, ctx, s.URL())
		if err := chromedp.Do(ctx, chromedp.Click(`[data-testid="quit"]`)); err != nil {
			t.Fatal(err)
		}
		if _, err := chromedp.Run(ctx, chromedp.Poll[bool](`document.querySelector("dialog").open`)); err != nil {
			t.Fatal(err)
		}
		// No choice is preselected, and force quit is not offered yet.
		if !eval[bool](t, ctx, `document.activeElement.id === "quit-title" && !document.querySelector('[data-choice="force"]')`) {
			t.Fatal("a choice has focus or force is visible")
		}
		choice := "cancel"
		if background {
			choice = "background"
		}
		if err := chromedp.Do(ctx, chromedp.Click(fmt.Sprintf("[data-choice=%q]", choice))); err != nil {
			t.Fatal(err)
		}
		if _, err := chromedp.Run(ctx, chromedp.Poll[bool](`!document.querySelector("dialog").open`)); err != nil {
			t.Fatal(err)
		}
		if background {
			// The tab learns the background choice before it closes.
			if _, err := chromedp.Run(ctx, chromedp.Poll[bool](`document.body.textContent.includes("Processing continues in the background")`)); err != nil {
				t.Fatal(err)
			}
		}
		detached, err := chromedp.Detached(ctx)
		if err != nil {
			t.Fatal(err)
		}
		closePage := func() {
			go chromedp.Do(ctx, chromedp.Func(func(ctx context.Context, tg *chromedp.Target) error {
				_, err := cdp.Call(ctx, tg, page.Close, cdp.Empty{})
				return err
			}))
		}
		handle := func(accept bool) {
			select {
			case e := <-dialogs:
				if e.Type != "beforeunload" {
					t.Fatal(e.Type)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("beforeunload missing")
			}
			if err := chromedp.Do(ctx, chromedp.Func(func(ctx context.Context, tg *chromedp.Target) error {
				_, err := cdp.Call(ctx, tg, page.HandleJavaScriptDialog, page.HandleJavaScriptDialogParams{Accept: accept})
				return err
			})); err != nil {
				t.Fatal(err)
			}
		}
		closePage()
		start := time.Now()
		if !background {
			handle(false)
			if !eval[bool](t, ctx, `!!sessionStorage.getItem("token") && !!document.querySelector('[data-testid="quit"]')`) {
				t.Fatal("Cancel lost the dashboard")
			}
			closePage()
			start = time.Now()
			handle(true)
		}
		select {
		case <-detached:
		case e := <-dialogs:
			t.Fatalf("unexpected dialog %s", e.Type)
		case <-time.After(3 * time.Second):
			t.Fatal("tab stayed open")
		}
		if !background {
			e := nextEvent(t, spine, "tab-closed")
			if time.Since(start) < lifecycle.TabGrace || !strings.Contains(e.data, `"closingBeacon":true`) {
				t.Fatal(e)
			}
		}
	}
}
