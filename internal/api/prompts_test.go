package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/protocol"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/resultfs"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

// promptServer is a server with a workspace and two profiles; only the
// prompt routes are mounted.
func promptServer(t *testing.T) (s *Server, h http.Handler, a, b workspace.Profile) {
	t.Helper()
	ctx := t.Context()
	root := t.TempDir()
	db, err := sqlite.Open(ctx, filepath.Join(root, "app.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	store, err := workspace.Open(ctx, db, root)
	if err != nil {
		t.Fatal(err)
	}
	a, _ = store.Create(ctx, "a", "")
	b, _ = store.Create(ctx, "b", "")
	s = &Server{origin: "http://127.0.0.1:9999", addr: "127.0.0.1:9999", token: "secret", cfg: Config{Workspace: store}}
	s.profile.active, s.profile.scope = a.ID, "scope"
	mux := http.NewServeMux()
	s.promptRoutes(mux)
	return s, s.hostCheck(mux), a, b
}

func withOwner(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, scopeKey{}, id)
}

func promptCall(t *testing.T, h http.Handler, s *Server, method, path string, in any, code int, out any) {
	t.Helper()
	var body io.Reader
	if method != "GET" {
		b, _ := json.Marshal(in)
		body = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, s.origin+path, body)
	req.Header.Set("X-App-Token", "secret")
	req.Header.Set("X-Profile-Scope", "scope")
	req.Header.Set("Origin", s.origin)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != code {
		t.Fatalf("%s got %d want %d: %s", path, w.Code, code, w.Body.String())
	}
	if out != nil {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPromptRoutesAndResolve(t *testing.T) {
	s, h, _, b := promptServer(t)
	var list PromptList
	promptCall(t, h, s, "GET", "/api/prompts", nil, 200, &list)
	if list.Base.Version != protocol.PromptVersion || list.Base.Text != protocol.Base() || len(list.Prompts) != 0 {
		t.Fatalf("%+v", list)
	}
	var p workspace.NamedPrompt
	promptCall(t, h, s, "POST", "/api/prompts", map[string]string{"name": "Brief", "mode": "add", "text": "Be brief."}, 200, &p)
	promptCall(t, h, s, "POST", "/api/prompts", map[string]string{"name": "brief", "mode": "add", "text": "x"}, 409, nil)
	promptCall(t, h, s, "POST", "/api/prompts", map[string]string{"name": "E", "mode": "add", "text": " "}, 400, nil)
	promptCall(t, h, s, "POST", "/api/prompts/rename", map[string]string{"id": p.ID, "name": "Short"}, 200, &p)
	if p.Name != "Short" || p.Text != "Be brief." {
		t.Fatalf("%+v", p)
	}
	ctx := t.Context()
	c, err := s.resolvePrompt(ctx, &PromptChoice{Saved: p.ID})
	if err == nil {
		t.Fatal("scope missing from the context should not match")
	}
	_ = c
	ctx = withOwner(ctx, s.profile.active)
	if c, err = s.resolvePrompt(ctx, &PromptChoice{Saved: p.ID}); err != nil || c.Name != "Short" || c.Mode != "add" || c.Text != "Be brief." {
		t.Fatalf("%+v %v", c, err)
	}
	if _, err = s.resolvePrompt(ctx, &PromptChoice{Saved: p.ID, Text: "x"}); err == nil {
		t.Error("saved with text accepted")
	}
	if _, err = s.resolvePrompt(withOwner(ctx, b.ID), &PromptChoice{Saved: p.ID}); err == nil {
		t.Error("foreign prompt accepted")
	}
	promptCall(t, h, s, "POST", "/api/prompts/hide", map[string]any{"id": p.ID, "hidden": true}, 200, &p)
	if _, err = s.resolvePrompt(ctx, &PromptChoice{Saved: p.ID}); err == nil {
		t.Error("hidden prompt accepted")
	}
	promptCall(t, h, s, "GET", "/api/prompts", nil, 200, &list)
	if len(list.Prompts) != 0 {
		t.Fatalf("hidden prompt listed: %+v", list.Prompts)
	}
	promptCall(t, h, s, "GET", "/api/prompts?hidden=1", nil, 200, &list)
	if len(list.Prompts) != 1 {
		t.Fatalf("hidden=1: %+v", list.Prompts)
	}
}

func TestPromptPlanProvenance(t *testing.T) {
	pdf, err := os.ReadFile("../../testdata/fixtures/arxiv-2612.17337v1.pdf")
	if os.IsNotExist(err) {
		t.Skip("fixture missing")
	}
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "fakecli")
	if b, err := exec.Command("go", "build", "-o", bin, "../../cmd/fakecli").CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, b)
	}
	if err := os.Symlink(bin, filepath.Join(filepath.Dir(bin), "claude")); err != nil {
		t.Fatal(err)
	}
	routes, err := InstalledRoutes(filepath.Dir(bin))
	if err != nil {
		t.Fatal(err)
	}
	h := testLoop(t, routes)
	p := h.file("paper.pdf", pdf, 200)
	route := []RouteChoice{{cli.DefaultProfiles[cli.Claude]}}
	plan := func(c *PromptChoice, code int) DraftResponse {
		var d DraftResponse
		h.command("/api/plans", PlanRequest{Paper: p.Digest, Routes: route, Prompt: c}, code, &d)
		return d
	}
	frozen := func(d DraftResponse) scheduler.Call {
		b, err := os.ReadFile(filepath.Join(h.s.cfg.Root, p.Digest, "runs", d.RunID, "plan.json"))
		if err != nil {
			t.Fatal(err)
		}
		var pl scheduler.Plan
		if err := json.Unmarshal(b, &pl); err != nil {
			t.Fatal(err)
		}
		return pl.Calls[0]
	}
	if d := plan(nil, 200); d.Prompt != nil || frozen(d).PromptMode != "" {
		t.Fatalf("standard plan carries a prompt: %+v", d.Prompt)
	}
	plan(&PromptChoice{Mode: "add", Text: " "}, 400)
	plan(&PromptChoice{Mode: "other", Text: "x"}, 400)
	plan(&PromptChoice{Saved: "x"}, 400) // no workspace
	d := plan(&PromptChoice{Mode: "replace", Text: "My prompt\n{{INPUT_SECTION}}"}, 200)
	if d.Prompt == nil || d.Prompt.Mode != "replace" || d.Prompt.Warning == "" || d.Prompt.BaseVersion != protocol.PromptVersion {
		t.Fatalf("%+v", d.Prompt)
	}
	if c := frozen(d); c.PromptMode != "replace" || !strings.HasPrefix(c.Prompt, "My prompt\n") || c.PromptVersion != protocol.PromptVersion {
		t.Fatalf("%+v", c)
	}
	d = plan(&PromptChoice{Mode: "add", Text: "Be brief."}, 200)
	if d.Prompt == nil || d.Prompt.Mode != "add" || d.Prompt.Warning != "" {
		t.Fatalf("%+v", d.Prompt)
	}
	c := frozen(d)
	if c.PromptMode != "add" || c.PromptText != "Be brief." || !strings.Contains(c.Prompt, "# Additional instructions\n\nBe brief.") {
		t.Fatalf("%+v", c)
	}
	h.command("/api/plans/"+d.RunID+"/approve", ApproveRequest{d.Digest}, 200, nil)
	until := time.Now().Add(60 * time.Second)
	for h.s.cfg.Loop.Scheduler.Snapshot().Done < 1 {
		if time.Now().After(until) {
			t.Fatal(h.s.cfg.Loop.Scheduler.Snapshot())
		}
		time.Sleep(10 * time.Millisecond)
	}
	m := &markdownRun{h, p.Digest, d.RunID, filepath.Join(h.s.cfg.Root, p.Digest)}
	if got := m.approve("yes"); got.ApplyError != "" {
		t.Fatal(got.ApplyError)
	}
	b, err := os.ReadFile(filepath.Join(resultfs.Dir(m.dir), "0001", "provenance.json"))
	if err != nil {
		t.Fatal(err)
	}
	var prov resultfs.Provenance
	if err := json.Unmarshal(b, &prov); err != nil {
		t.Fatal(err)
	}
	if r := prov.Route; r.PromptMode != "add" || r.PromptText != "Be brief." || r.PromptVersion != protocol.PromptVersion {
		t.Fatalf("%+v", r)
	}
}
