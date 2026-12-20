package api

import (
	"fmt"
	"github.com/chromedp/chromedp"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func profileDraft(t *testing.T, e *e2e) string {
	t.Helper()
	fixture, err := filepath.Abs("../../testdata/fixtures/arxiv-2612.17337v1.pdf")
	if err != nil {
		t.Fatal(err)
	}
	upload := func() {
		t.Helper()
		e.goTo("#/import")
		if err := chromedp.Do(e.ctx, chromedp.SetUploadFiles("input[type=file]", []string{fixture})); err != nil {
			t.Fatal(err)
		}
		e.wait("batch review", `document.querySelector("h1")?.textContent==="Batch Review"`)
	}
	upload()
	e.click("button", "Discard batch")
	e.wait("discarded", `document.querySelector("h1")?.textContent==="Import PDFs"`)
	upload()
	js[bool](e, `(()=>{const s=document.querySelector("fieldset select");s.value="register";s.dispatchEvent(new Event("change",{bubbles:true}));return true})()`)
	e.wait("complete decisions", `[...document.querySelectorAll("button")].some(b=>b.textContent==="Register batch" && !b.disabled)`)
	e.click("button", "Register batch")
	e.wait("private paper", `location.hash.includes("/paper/") && !!document.querySelector("h1")`)
	id := strings.Split(js[string](e, `location.hash`), "/")[2]
	if n := e.plan(); n != 1 {
		t.Fatal(n)
	}
	return id
}
func TestProfileBatchAndRunInChrome(t *testing.T) {
	e := newProfileE2E(t, true)
	id := profileDraft(t, e)
	oldScope := js[string](e, `fetch("/api/profiles",{headers:{"X-App-Token":sessionStorage.getItem("token")}}).then(r=>r.json()).then(p=>p.scope)`)
	e.voted(id)
	e.click("button", "New profile")
	if err := chromedp.Do(e.ctx, chromedp.SendKeys("section.panel input", "Fixture two")); err != nil {
		t.Fatal(err)
	}
	e.click("section.panel button", "Create profile")
	e.wait("second library", `document.body.innerText.includes("No papers yet")`)
	e.settled(3)
	status := js[int](e, fmt.Sprintf(`fetch("/api/papers/%s/approvals",{headers:{"X-App-Token":sessionStorage.getItem("token"),"X-Profile-Scope":%q}}).then(r=>r.status)`, id, oldScope))
	if status != 409 {
		t.Fatalf("stale scope status %d", status)
	}
	e.goTo("#/paper/" + id + "/review")
	e.wait("private history blocked", `document.body.innerText.includes("not found")`)
	e.goTo("#/")
	e.wait("find shared paper", `document.querySelector("details li button")!==null`)
	js[bool](e, `(document.querySelector("details summary").click(),document.querySelector("details li button").click(),true)`)
	e.click("button", "Link to this profile")
	e.wait("independent paper", fmt.Sprintf(`location.hash.includes("/paper/") && !location.hash.includes(%q) && document.body.innerText.includes("Imported")`, id))
	e.goTo("#/attention/reviews")
	e.wait("other profile has no reviews", `document.body.innerText.includes("No pending targets")`)
	js[bool](e, `(()=>{const s=document.querySelector(".profile-nav select");s.value=[...s.options].find(x=>x.text==="Fixture one").value;s.dispatchEvent(new Event("change",{bubbles:true}));return true})()`)
	e.wait("owner library", `document.body.innerText.includes("Review waiting")`)
	e.goTo("#/attention/reviews")
	e.wait("owner review", `location.hash.endsWith("/review") && document.querySelector(".queue-item")!==null`)
	// A second approved run pauses while the first run still has review items.
	e.goTo("#/paper/" + id + "/plan")
	e.plan()
	if err := os.WriteFile(filepath.Join(e.bin, "fakecli.version"), []byte("fakecli/v1 rev2"), 0600); err != nil {
		t.Fatal(err)
	}
	e.click("button", "Approve and run")
	e.wait("two clickable notices", `!!document.querySelector('a[href="#/attention/pauses"]') && !!document.querySelector('a[href="#/attention/reviews"]')`)
	e.click("a", "1 call paused")
	e.wait("pause destination", `location.hash.endsWith("/plan") && !!document.querySelector('[data-testid="pause-strip"]')`)
	js[bool](e, `(document.querySelector('a[href="#/attention/reviews"]').click(),true)`)
	// The newest run has no Markdown yet; the items of the earlier run stay reachable.
	e.wait("review destination", `location.hash.endsWith("/review") && document.body.innerText.includes("No result yet")`)
	e.click("button", "Open the review items of earlier runs")
	e.wait("earlier items", `!!document.querySelector(".queue-item")`)
	e.click(`[data-testid="pause-strip"] button`, "Cancel these calls")
	e.wait("pause dismissed", `!document.querySelector('[data-testid="pause-strip"]')`)
	// A response that is based on the state before the cancellation is refused.
	e.settled(4)
	e.goTo("#/")
	e.wait("cancelled run", `document.body.innerText.includes("No usable result")`)
	e.goTo("#/paper/" + id + "/review")
	e.wait("other results", `[...document.querySelectorAll("button")].some(b => b.textContent === "Open the review items of earlier runs")`)
	e.click("button", "Open the review items of earlier runs")
	e.wait("earlier items", `!!document.querySelector(".queue-item")`)
	e.answer()
	js[bool](e, `(()=>{const s=document.querySelector(".profile-nav select");s.value=[...s.options].find(x=>x.text==="Fixture two").value;s.dispatchEvent(new Event("change",{bubbles:true}));return true})()`)
	e.wait("private responses stay with owner", `location.hash==="#/" && !![...document.querySelectorAll(".status")].find(x=>x.textContent==="Imported")`)
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.problems) > 0 {
		t.Fatal(e.problems)
	}
}
