package api

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/exportfs"
)

// TestUINameAndExport edits the proposed name, approves it with the Markdown
// and exports the result.
func TestUINameAndExport(t *testing.T) {
	e := newProfileE2E(t, true)
	paper := profileDraft(t, e)
	e.click("button", "Approve and run")
	e.settled(1)
	e.goTo("#/paper/" + paper + "/confirm")
	e.wait("confirm", `[...document.querySelectorAll("button")].some(b => b.textContent === "Prepare change set" && !b.disabled)`)
	e.click("button", "Prepare change set")
	e.wait("question", `document.body.innerText.includes("Approve the Markdown result and this name?")`)
	js[bool](e, `(() => {
  const input = [...document.querySelectorAll("label")].find(l => l.textContent === "Short name").control;
  Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value").set.call(input, "Colony");
  input.dispatchEvent(new Event("input", {bubbles: true}));
  return true;
})()`)
	const yes = `[...document.querySelectorAll("button")].find(b => b.textContent === "Yes, approve")`
	e.wait("Yes waits for the check", yes+`.disabled`)
	e.click("button", "Check name")
	e.wait("checked name", `document.body.innerText.includes("__Colony__") && !`+yes+`.disabled`)
	e.click("button", "Yes, approve")
	e.wait("approved", `document.body.innerText.includes("The whole Markdown result is approved and recorded")`)

	e.goTo("#/paper/" + paper + "/result")
	e.wait("export offered", `document.body.innerText.includes("Approved name:") && [...document.querySelectorAll("button")].some(b => b.textContent === "Export" && !b.disabled)`)
	e.click("button", "Export")
	e.wait("exported", `document.body.innerText.includes("Exported to ")`)
	files, err := filepath.Glob(filepath.Join(exportfs.Dir(e.s.cfg.Workspace.Root), "*__Colony__*", "*.md"))
	if err != nil || len(files) != 1 {
		t.Fatalf("exported files %v: %v", files, err)
	}
	if b, err := os.ReadFile(files[0]); err != nil || !strings.Contains(string(b), "## 08. References") {
		t.Fatalf("exported Markdown: %v", err)
	}
	// The approval records the DOI, so a later PDF of this paper gets a hint.
	if got, err := e.s.cfg.Workspace.Similar(t.Context(), "", "", "", "10.0000/example.0001", ""); err != nil || len(got) != 1 || got[0].Reason != "doi" {
		t.Fatalf("similar papers %v: %v", got, err)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.problems) > 0 {
		t.Fatal(e.problems)
	}
}
