package api

import (
	"context"
	"testing"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

// pageIDHook records the page ID that the app draws first, so that a test
// request can act as the Dashboard page.
var pageIDHook = chromedp.Func(func(ctx context.Context, tg *chromedp.Target) error {
	_, err := cdp.Call(ctx, tg, page.AddScriptToEvaluateOnNewDocument, page.AddScriptToEvaluateOnNewDocumentParams{Source: `(() => {
  const make = crypto.randomUUID.bind(crypto);
  let first = true;
  crypto.randomUUID = () => { const id = make(); if (first) { first = false; window.__pageId = id; } return id; };
})()`})
	return err
})

func TestDuplicateDashboardTab(t *testing.T) {
	root, done := browser(t)
	defer done()
	if err := chromedp.Do(root, chromedp.Navigate("about:blank")); err != nil {
		t.Fatal(err)
	}
	s := lifecycleServer(t)
	first, cancelFirst := chromedp.NewContext(root)
	defer cancelFirst()
	// The Quit guard asks before the page unloads. The test leaves.
	chromedp.Listen(first, func(ev any) {
		if _, ok := ev.(*page.EventJavascriptDialogOpening); ok {
			go chromedp.Do(first, chromedp.Func(func(ctx context.Context, tg *chromedp.Target) error {
				_, err := cdp.Call(ctx, tg, page.HandleJavaScriptDialog, page.HandleJavaScriptDialogParams{Accept: true})
				return err
			}))
		}
	})
	if err := chromedp.Do(first, pageIDHook); err != nil {
		t.Fatal(err)
	}
	open(t, first, s.URL())
	// A reload is not a duplicate.
	if err := chromedp.Do(first, chromedp.Reload(), chromedp.WaitVisible(`[data-testid="quit"]`)); err != nil {
		t.Fatal(err)
	}
	if _, err := chromedp.Run(first, chromedp.Poll[bool](`!document.querySelector('[data-testid="quit"]').disabled`)); err != nil {
		t.Fatal(err)
	}

	second, cancelSecond := chromedp.NewContext(root)
	defer cancelSecond()
	if err := chromedp.Do(second, chromedp.Navigate(s.URL()), chromedp.WaitVisible(`[data-testid="duplicate-tab"]`)); err != nil {
		t.Fatal(err)
	}
	if eval[bool](t, second, `!!document.querySelector('[data-testid="quit"]')`) {
		t.Fatal("the duplicate shows the Dashboard")
	}
	// Even a request that reaches the backend changes nothing.
	if st := eval[float64](t, second, `fetch("/api/closing", {method: "POST", keepalive: true, headers: {"X-App-Token": sessionStorage.getItem("token"), "X-Page": "other", "Content-Type": "application/json"}, body: "{}"}).then(r => r.status)`); st != 403 {
		t.Fatalf("duplicate request: %v", st)
	}
	if n := s.cfg.Lifecycle.Snapshot().Tabs; n != 1 {
		t.Fatalf("tabs %d", n)
	}
	// Try again fails while the first tab is open.
	if err := chromedp.Do(second, chromedp.Click(`button`), chromedp.WaitVisible(`[role="status"]:not([data-testid])`)); err != nil {
		t.Fatal(err)
	}
	// After the first tab left, Try again gives the second tab the Dashboard.
	if err := chromedp.Do(first, chromedp.Navigate("about:blank")); err != nil {
		t.Fatal(err)
	}
	if err := chromedp.Do(second, chromedp.Click(`button`), chromedp.WaitVisible(`[data-testid="quit"]`)); err != nil {
		t.Fatal(err)
	}
}
