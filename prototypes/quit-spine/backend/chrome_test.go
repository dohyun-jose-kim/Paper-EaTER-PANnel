package main

import (
	"context"
	"encoding/json"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

// TestChromeCloseSignals observes what Chrome gives the app when a tab
// closes. Opt-in: QUITSPINE_CHROME=1 (QUITSPINE_OUT=file writes the report).
func TestChromeCloseSignals(t *testing.T) {
	if os.Getenv("QUITSPINE_CHROME") == "" {
		t.Skip("set QUITSPINE_CHROME=1")
	}
	const chromePath = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
	opts := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.ExecPath(chromePath), chromedp.Flag("headless", "new"))
	actx, acancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer acancel()
	root, rcancel := chromedp.NewContext(actx)
	defer rcancel()
	if err := chromedp.Do(root, chromedp.Navigate("about:blank")); err != nil {
		t.Fatal(err)
	}
	grace := 2 * time.Second
	s, rec := newTestServer(t, grace)
	spine, stopSpine := sse(t, s, "spine")
	defer stopSpine()
	report := map[string]any{}

	// tab opens a new tab on the dashboard and records JavaScript dialogs.
	type tabT struct {
		ctx     context.Context
		cancel  context.CancelFunc
		dialogs chan *page.EventJavascriptDialogOpening
	}
	openTab := func() tabT {
		ctx, cancel := chromedp.NewContext(root)
		d := make(chan *page.EventJavascriptDialogOpening, 4)
		chromedp.Listen(ctx, func(ev any) {
			if e, ok := ev.(*page.EventJavascriptDialogOpening); ok {
				d <- e
			}
		})
		if err := chromedp.Do(ctx, chromedp.Navigate(s.URL())); err != nil {
			t.Fatal(err)
		}
		if _, err := chromedp.Run(ctx, chromedp.Poll[bool](`!!(window.proto && window.proto.state())`)); err != nil {
			t.Fatal(err)
		}
		return tabT{ctx, cancel, d}
	}
	closePage := func(tb tabT) { // Page.close runs beforeunload handlers
		go chromedp.Do(tb.ctx, chromedp.Func(func(ctx context.Context, tg *chromedp.Target) error {
			_, err := cdp.Call(ctx, tg, page.Close, cdp.Empty{})
			return err
		}))
	}
	handle := func(tb tabT, accept bool) {
		chromedp.Do(tb.ctx, chromedp.Func(func(ctx context.Context, tg *chromedp.Target) error {
			_, err := cdp.Call(ctx, tg, page.HandleJavaScriptDialog, page.HandleJavaScriptDialogParams{Accept: accept})
			return err
		}))
	}
	dialog := func(tb tabT, d time.Duration) *page.EventJavascriptDialogOpening {
		select {
		case e := <-tb.dialogs:
			return e
		case <-time.After(d):
			return nil
		}
	}
	gone := func(tb tabT) bool {
		ch, err := chromedp.Detached(tb.ctx)
		if err != nil {
			return false
		}
		select {
		case <-ch:
			return true
		case <-time.After(3 * time.Second):
			return false
		}
	}

	drain := func() {
		for {
			select {
			case <-spine:
			default:
				return
			}
		}
	}
	// 1. No user activation. Page.close is a DevTools close and may not apply
	// the activation rule, so navigation-triggered beforeunload is checked too.
	a := openTab()
	go chromedp.Do(a.ctx, chromedp.Navigate("about:blank"))
	e := dialog(a, 2*time.Second)
	r1 := map[string]any{"navigateDialog": e != nil}
	if e != nil {
		handle(a, false)
	}
	closePage(a)
	e = dialog(a, 2*time.Second)
	r1["devtoolsCloseDialog"] = e != nil
	if e != nil {
		handle(a, true)
	}
	r1["closed"] = gone(a)
	report["noActivation"] = r1
	time.Sleep(grace + time.Second)
	drain()

	// 1b. After a click, a navigation away triggers the dialog.
	n := openTab()
	chromedp.Do(n.ctx, chromedp.MouseClickXY(20, 20))
	go chromedp.Do(n.ctx, chromedp.Navigate("about:blank"))
	e = dialog(n, 2*time.Second)
	report["navigateAfterClick"] = map[string]any{"dialog": e != nil}
	if e != nil {
		handle(n, false)
	}
	closePage(n)
	if dialog(n, 2*time.Second) != nil {
		handle(n, true)
	}
	gone(n)
	time.Sleep(grace + time.Second)
	drain()

	// 2. After a click: dialog appears; Cancel keeps the tab, Leave closes it.
	b := openTab()
	chromedp.Do(b.ctx, chromedp.MouseClickXY(20, 20))
	closePage(b)
	e = dialog(b, 3*time.Second)
	r2 := map[string]any{"dialog": e != nil}
	if e != nil {
		r2["type"], r2["message"], r2["browserHandler"] = e.Type, e.Message, e.HasBrowserHandler
		handle(b, false)
		alive, err := chromedp.Run(b.ctx, chromedp.Evaluate[bool](`window.proto.guarded()`))
		r2["cancelKeepsTab"] = err == nil && alive
		closePage(b)
		if e2 := dialog(b, 3*time.Second); e2 != nil {
			closedAt := time.Now()
			handle(b, true)
			r2["leaveClosed"] = gone(b)
			waitType(t, spine, "tab-closed", grace+3*time.Second)
			r2["tabClosedAfterMS"] = time.Since(closedAt).Milliseconds()
			_, beacon := rec.find("closing-beacon")
			r2["pagehideBeacon"] = beacon
		}
	}
	report["afterClick"] = r2

	// 3. After "Keep running in background" the guard is off: no dialog.
	c := openTab()
	chromedp.Do(c.ctx, chromedp.MouseClickXY(20, 20))
	chromedp.Run(c.ctx, chromedp.Evaluate[bool](`fetch("/api/quit",{method:"POST",headers:{"X-App-Token":sessionStorage.getItem("token")},body:JSON.stringify({choice:"background",source:"test"})}).then(()=>new Promise(r=>setTimeout(r,1500))).then(()=>true)`, chromedp.EvalAwaitPromise))
	closePage(c)
	e = dialog(c, 2*time.Second)
	report["afterBackground"] = map[string]any{"dialog": e != nil, "closed": gone(c)}
	if e != nil {
		handle(c, true)
	}

	var once sync.Once
	once.Do(func() {
		b, _ := json.MarshalIndent(report, "", "  ")
		t.Logf("%s", b)
		if out := os.Getenv("QUITSPINE_OUT"); out != "" {
			os.WriteFile(out, b, 0o600)
		}
	})
	if v := report["afterClick"].(map[string]any); v["dialog"] != true {
		t.Errorf("no beforeunload dialog after a click")
	}
}
