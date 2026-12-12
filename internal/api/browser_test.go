package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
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

func open(t *testing.T, ctx context.Context, url string) {
	t.Helper()
	if err := chromedp.Do(ctx, chromedp.Navigate(url), chromedp.WaitVisible("#status")); err != nil {
		t.Fatal(err)
	}
	if _, err := chromedp.Run(ctx, chromedp.Poll[bool](`document.getElementById("status").textContent === "ready"`)); err != nil {
		t.Fatal(err)
	}
}

func TestBrowserPrimitives(t *testing.T) {
	ctx, done := browser(t)
	defer done()
	s, _ := newServer(t)
	report := map[string]any{}
	defer func() {
		if out := os.Getenv("EV05_OUT"); out != "" {
			b, _ := json.MarshalIndent(report, "", " ")
			os.WriteFile(filepath.Join(out, "browser.json"), b, 0o644)
		}
	}()
	report["userAgent"] = eval[string](t, ctx, `navigator.userAgent`)

	// 1. Token bootstrap: fragment consumed and removed from the address.
	open(t, ctx, s.URL())
	href, _ := chromedp.Run(ctx, chromedp.Location())
	if strings.Contains(href, s.Token()) || eval[string](t, ctx, `app.hash()`) != "" || !eval[bool](t, ctx, `app.hasToken()`) {
		t.Fatalf("token bootstrap: href=%s", href)
	}
	report["tokenRemovedFromURL"] = true
	if st := eval[float64](t, ctx, `app.api("/api/doc").then(r => r.status)`); st != 200 {
		t.Fatalf("same-origin api %v", st)
	}
	// Top-level navigation cannot carry the header, so direct API URLs fail.
	if st := eval[float64](t, ctx, `fetch("/api/doc").then(r => r.status)`); st != 401 {
		t.Fatalf("tokenless fetch %v", st)
	}

	// 2. Untrusted markup is displayed as text and does not execute.
	evil := `<img src=x onerror="window.__pwned=1"><script>window.__pwned=2</script><a href="javascript:window.__pwned=3">x</a>`
	os.WriteFile(filepath.Join(s.cfg.Root, "review", "evil.txt"), []byte(evil), 0o644)
	if st := eval[float64](t, ctx, `app.showFile("review/evil.txt")`); st != 200 {
		t.Fatalf("showFile %v", st)
	}
	time.Sleep(300 * time.Millisecond)
	pwned := eval[bool](t, ctx, `window.__pwned !== undefined`)
	children := eval[float64](t, ctx, `document.querySelectorAll("#file *").length`)
	text := eval[string](t, ctx, `document.getElementById("file").textContent`)
	if pwned || children != 0 || text != evil {
		t.Fatalf("untrusted markup: pwned=%v children=%v", pwned, children)
	}
	report["untrustedMarkupInert"] = true
	// Inline script injected into the shell is blocked by CSP.
	blocked := eval[bool](t, ctx, `new Promise(res => { const s = document.createElement("script"); s.textContent = "window.__inline=1"; document.body.appendChild(s); setTimeout(() => res(window.__inline === undefined), 100); })`)
	if !blocked {
		t.Fatal("CSP allowed an inline script")
	}
	report["cspBlocksInlineScript"] = true

	// 3. A page on another origin cannot read the API, even with a leaked token.
	attacker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `<!DOCTYPE html><script>
window.result = fetch(%q, {headers: {"X-App-Token": %q}}).then(r => "status " + r.status).catch(e => "blocked: " + e.name);
</script>`, s.Origin()+"/api/doc", s.Token())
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

	// 4. Two tabs: the second stale write gets 409 and the latest snapshot.
	tab2, cancel2 := chromedp.NewContext(ctx)
	defer cancel2()
	open(t, tab2, s.URL())
	v1 := eval[float64](t, ctx, `app.api("/api/doc").then(r => r.json()).then(d => d.version)`)
	v2 := eval[float64](t, tab2, `app.api("/api/doc").then(r => r.json()).then(d => d.version)`)
	a := eval[map[string]any](t, ctx, fmt.Sprintf(`app.saveDoc(%v, "from tab 1")`, v1))
	b := eval[map[string]any](t, tab2, fmt.Sprintf(`app.saveDoc(%v, "from tab 2")`, v2))
	if a["status"].(float64) != 200 || b["status"].(float64) != 409 {
		t.Fatalf("two tabs: %v %v", a, b)
	}
	latest := b["json"].(map[string]any)["latest"].(map[string]any)
	if latest["body"] != "from tab 1" {
		t.Fatalf("conflict snapshot %v", latest)
	}
	report["twoTabConflict"] = "409 with latest snapshot"

	// 5. Stream through fetch: live events, resume by id, resync after restart.
	go func() {
		time.Sleep(300 * time.Millisecond)
		for i := 0; i < 3; i++ {
			s.Publish("tick", json.RawMessage(fmt.Sprintf(`{"n":%d}`, i)))
		}
	}()
	evs := eval[[]map[string]string](t, ctx, `app.stream("", 4, 4000)`)
	if len(evs) < 3 {
		t.Fatalf("stream %v", evs)
	}
	last := evs[len(evs)-1]["id"]
	s.Publish("tick", json.RawMessage(`{"n":"after-disconnect"}`))
	res := eval[[]map[string]string](t, ctx, fmt.Sprintf(`app.stream(%q, 1, 3000)`, last))
	if len(res) != 1 || !strings.Contains(res[0]["data"], "after-disconnect") {
		t.Fatalf("resume %v", res)
	}
	s.Restart()
	rs := eval[[]map[string]string](t, ctx, fmt.Sprintf(`app.stream(%q, 1, 3000)`, res[0]["id"]))
	if len(rs) != 1 || rs[0]["event"] != "resync" {
		t.Fatalf("resync %v", rs)
	}
	report["streamResumeResync"] = true

	// 6. PDF.js renders a fixture page fetched through the token-guarded API.
	fixtures, _ := filepath.Glob("../../testdata/fixtures/*.pdf")
	vendor, _ := filepath.Abs("../../testdata/vendor")
	if len(fixtures) == 0 {
		t.Log("no fixtures: PDF.js check skipped")
		return
	}
	s2, err := Start(Config{Root: filepath.Dir(fixtures[0]), VendorDir: vendor})
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()
	ptab, pcancel := chromedp.NewContext(ctx)
	defer pcancel()
	open(t, ptab, s2.URL())
	pdf := eval[map[string]any](t, ptab, fmt.Sprintf(`app.renderPDF(%q, 1)`, filepath.Base(fixtures[0])))
	if pdf["ink"].(float64) < 1000 {
		t.Fatalf("pdf render %v", pdf)
	}
	report["pdfjs"] = pdf
	t.Logf("report %v", report)
}
