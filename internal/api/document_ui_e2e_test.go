package api

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/chromedp/chromedp"
)

// TestUIMarkdownResult walks one paper through the standard pipeline: one
// whole-paper call, the PDF beside its Markdown, and one approval.
func TestUIMarkdownResult(t *testing.T) {
	fixture := reviewFixture(t)
	e := newE2E(t)
	e.goTo("#/import")
	if err := chromedp.Do(e.ctx, chromedp.SetUploadFiles(`input[type=file]`, []string{fixture})); err != nil {
		t.Fatal(err)
	}
	e.wait("plan tab", `location.hash.startsWith("#/paper/") && location.hash.endsWith("/plan")`)
	paper := strings.Split(js[string](e, `location.hash`), "/")[2]
	base := "#/paper/" + paper
	planned := e.plan()
	e.click("button", "Approve and run")
	e.settled(planned)

	// The PDF is on the left of the Markdown preview.
	e.goTo(base + "/review")
	e.wait("pdf page", `(() => { const c = document.querySelector(".doc-pdf canvas"); return !!c && c.width > 0; })()`)
	e.wait("preview", `!!document.querySelector(".doc-markdown .markdown h2")`)
	if !js[bool](e, `document.querySelector(".doc-pdf").getBoundingClientRect().right <= document.querySelector(".doc-markdown").getBoundingClientRect().left`) {
		t.Fatal("the PDF is not on the left of the Markdown")
	}
	if strings.Contains(js[string](e, `document.querySelector(".doc-markdown").innerText`), "## 08. References") {
		t.Fatal("the preview shows raw Markdown")
	}
	// The fake document holds none of the paper text, which the app must report.
	e.wait("warning for omitted text", `document.body.innerText.includes("Much of the paper text may be missing")`)

	// The raw view shows the stored text unchanged.
	e.click("button", "Raw Markdown")
	e.wait("raw text", `document.querySelector(".doc-markdown").textContent.includes("## 08. References")`)
	doc := e.review(paper).Runs[0].Documents[0]
	if !strings.Contains(js[string](e, `document.querySelector(".doc-markdown").textContent`), doc.Text) {
		t.Fatal("the raw view changes the Markdown")
	}

	// The warning does not block the approval of the whole result.
	e.goTo(base + "/confirm")
	e.wait("confirm", `document.body.innerText.includes("This approval covers the whole Markdown result")`)
	e.click("button", "Prepare change set")
	e.wait("question", `document.body.innerText.includes("Approve the whole Markdown result?")`)
	e.click("button", "Yes, approve")
	e.wait("approved", `document.body.innerText.includes("The whole Markdown result is approved and recorded")`)

	// Yes also wrote the result: its images load through the token guard.
	e.goTo(base + "/result")
	e.wait("revision", `document.body.innerText.includes("Revision 0001")`)
	e.wait("images", `document.querySelectorAll(".markdown img.result-image").length === 3 && [...document.querySelectorAll(".markdown img.result-image")].every((i) => i.naturalWidth > 0)`)
	e.goTo("#/")
	e.wait("approved in the library", `document.body.innerText.includes("Review complete")`)

	// A result without the ten sections is kept but cannot be approved.
	if err := os.WriteFile(filepath.Join(e.bin, "fakecli.badmarkdown"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	e.goTo(base + "/plan")
	planned += e.plan()
	e.click("button", "Approve and run")
	e.settled(planned)
	e.goTo(base + "/review")
	e.wait("invalid result", `document.body.innerText.includes('the section "## 08. References" is missing')`)
	e.goTo("#/")
	e.wait("failed in the library", `document.body.innerText.includes("No usable result")`)

	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.problems) > 0 {
		t.Fatalf("browser problems:\n%s", strings.Join(slices.Compact(e.problems), "\n"))
	}
}
