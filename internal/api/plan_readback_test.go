package api

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
)

// TestPlanReadBack: GET /api/plans/{runId} returns what POST /api/plans returned.
func TestPlanReadBack(t *testing.T) {
	pdf, e := os.ReadFile("../../testdata/fixtures/arxiv-2612.17337v1.pdf")
	if os.IsNotExist(e) {
		t.Skip("fixture missing")
	}
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "fakecli")
	if b, e := exec.Command("go", "build", "-o", bin, "../../cmd/fakecli").CombinedOutput(); e != nil {
		t.Fatalf("build: %v %s", e, b)
	}
	if e := os.Symlink(bin, filepath.Join(dir, "claude")); e != nil {
		t.Fatal(e)
	}
	routes, e := InstalledRoutes(dir)
	if e != nil {
		t.Fatal(e)
	}
	h := testLoop(t, routes)
	p := h.file("paper.pdf", pdf, 200)
	choice := []RouteChoice{{cli.DefaultProfiles[cli.Claude]}}
	read := func(d DraftResponse) DraftResponse {
		t.Helper()
		var got DraftResponse
		h.send(h.request("GET", "/api/plans/"+d.RunID, "", nil), 200, &got)
		return got
	}
	same := func(want, got DraftResponse) {
		t.Helper()
		if got.RunID != want.RunID || got.Digest != want.Digest || got.CallCount != want.CallCount ||
			!reflect.DeepEqual(got.Calls, want.Calls) || !reflect.DeepEqual(got.Prompt, want.Prompt) {
			t.Fatalf("read-back differs:\nwant %+v\ngot  %+v", want, got)
		}
	}

	var std DraftResponse
	h.command("/api/plans", PlanRequest{Paper: p.Digest, Routes: choice}, 200, &std)
	if std.Prompt != nil || std.CallCount == 0 {
		t.Fatal(std)
	}
	same(std, read(std))
	h.command("/api/plans/"+std.RunID+"/approve", ApproveRequest{std.Digest}, 200, nil)
	same(std, read(std))

	var custom DraftResponse
	h.command("/api/plans", PlanRequest{Paper: p.Digest, Routes: choice, Prompt: &PromptChoice{Mode: "replace", Text: strings.Repeat("Convert the paper to Markdown. ", 5)}}, 200, &custom)
	if custom.Prompt == nil || custom.Prompt.Mode != "replace" || custom.Prompt.Warning == "" {
		t.Fatal(custom.Prompt)
	}
	got := read(custom)
	same(custom, got)
	if got.Prompt.BaseVersion != custom.Prompt.BaseVersion {
		t.Fatal(got.Prompt)
	}

	h.send(h.request("GET", "/api/plans/not-a-run", "", nil), 400, nil)
	h.send(h.request("GET", "/api/plans/"+p.Digest+"-"+strings.Repeat("0", 32), "", nil), 404, nil)
}

// A plan with a saved prompt reads back its name; another profile cannot read it.
func TestPlanReadBackWorkspace(t *testing.T) {
	w := finishedWorkspaceMarkdownRun(t)
	var saved struct {
		ID string `json:"id"`
	}
	w.call("POST", "/api/prompts", map[string]string{"name": "Short", "mode": "add", "text": "Be brief."}, 200, &saved)
	var built, got DraftResponse
	w.call("POST", "/api/plans", PlanRequest{Paper: w.entry, Routes: []RouteChoice{{cli.DefaultProfiles[cli.Claude]}}, Prompt: &PromptChoice{Saved: saved.ID}}, 200, &built)
	w.call("GET", "/api/plans/"+built.RunID, nil, 200, &got)
	if got.Prompt == nil || got.Prompt.Name != "Short" || got.Prompt.Mode != "add" || got.Digest != built.Digest {
		t.Fatalf("read back %+v, built %+v", got.Prompt, built.Prompt)
	}
	w.call("GET", "/api/plans/"+w.run, nil, 200, nil)
	w.s.profile.active = w.p2.ID
	w.call("GET", "/api/plans/"+built.RunID, nil, 404, nil)
}
