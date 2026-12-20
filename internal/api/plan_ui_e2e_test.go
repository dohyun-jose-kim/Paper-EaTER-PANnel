package api

import (
	"fmt"
	"strings"
	"testing"
)

// TestUIPlanFollowsInputs checks that a preset loaded during a delayed build
// drops the earlier draft, and that approval uses the rebuilt draft (#31).
func TestUIPlanFollowsInputs(t *testing.T) {
	e := newProfileE2E(t, true)
	id := profileDraft(t, e)
	digest := func() string {
		return js[string](e, `[...document.querySelectorAll("p")].find(p => p.textContent.startsWith("Plan digest"))?.querySelector(".mono").textContent ?? ""`)
	}
	first := digest()

	// Save the current route as a preset, then load it while a build is held.
	js[bool](e, `(() => {
  const input = [...document.querySelectorAll("label")].find(l => l.textContent.trim() === "Preset name").querySelector("input");
  Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value").set.call(input, "saved route");
  input.dispatchEvent(new Event("input", {bubbles: true}));
  return true;
})()`)
	e.click("button", "Save current route as preset")
	e.wait("saved preset", `[...document.querySelectorAll("option")].some(o => o.textContent === "saved route")`)
	js[bool](e, `(() => {
  const real = window.fetch;
  window.fetch = async (input, init) => {
    const r = await real(input, init);
    if (String(input).endsWith("/api/plans")) { await new Promise(done => { window.__release = done; }); window.fetch = real; }
    return r;
  };
  [...document.querySelectorAll("input[name=route]")].find(i => !i.disabled && !i.checked).click();
  return true;
})()`)
	e.click("button", "Build plan")
	e.wait("held build", `!!window.__release`)
	js[bool](e, `(() => {
  const s = [...document.querySelectorAll("select")].find(s => [...s.options].some(o => o.textContent === "saved route"));
  s.value = "saved route";
  s.dispatchEvent(new Event("change", {bubbles: true}));
  window.__release();
  return true;
})()`)
	e.wait("build finished", `[...document.querySelectorAll("button")].some(b => b.textContent === "Build plan" && !b.disabled)`)
	if digest() != "" || strings.Contains(e.text(), "Approve and run") {
		t.Fatal("a draft from before the preset can be approved")
	}

	// The rebuilt draft shows its own scope, count and digest, and is the one that runs.
	if n := e.plan(); n != 1 || !strings.Contains(e.text(), "Scope: whole paper, 27 pages") {
		t.Fatalf("%d calls: %s", n, e.text())
	}
	second := digest()
	if second == "" || second == first {
		t.Fatalf("rebuilt digest %q, first %q", second, first)
	}
	if p := e.sched.Snapshot(); p.Planned != 0 {
		t.Fatalf("building or changing a plan started a call: %+v", p)
	}
	e.click("button", "Approve and run")
	e.settled(1)
	run := js[string](e, fmt.Sprintf(`(async () => {
  const headers = {"X-App-Token": sessionStorage.getItem("token")};
  headers["X-Profile-Scope"] = (await (await fetch("/api/profiles", {headers})).json()).scope;
  const p = await (await fetch("/api/papers/%s", {headers})).json();
  return p.runs.filter(r => r.state !== "draft").map(r => r.digest).join();
})()`, id))
	if !strings.HasPrefix(run, second) || strings.Contains(run, ",") {
		t.Fatalf("approved %s, displayed %s", run, second)
	}
}
