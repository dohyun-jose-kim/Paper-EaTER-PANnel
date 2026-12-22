package api

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
)

func fixturePDF(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("../../testdata/fixtures/" + name)
	if os.IsNotExist(err) {
		t.Skip("fixture missing")
	}
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// summaryEvents returns the paper-summary events published so far.
func summaryEvents(s *Server) []PaperRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []PaperRecord
	for _, e := range s.events {
		if e.Type == "paper-summary" {
			var r PaperRecord
			if json.Unmarshal(e.Data, &r) == nil {
				out = append(out, r)
			}
		}
	}
	return out
}

// waitSummaries waits until at least n paper-summary events exist.
func waitSummaries(t *testing.T, s *Server, n int) []PaperRecord {
	t.Helper()
	until := time.Now().Add(5 * time.Second)
	for {
		if got := summaryEvents(s); len(got) >= n {
			return got
		}
		if time.Now().After(until) {
			t.Fatalf("want %d paper-summary events, got %d", n, len(summaryEvents(s)))
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func fakeRoutes(t *testing.T) *loopTest {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "fakecli")
	if b, e := exec.Command("go", "build", "-o", bin, "../../cmd/fakecli").CombinedOutput(); e != nil {
		t.Fatalf("build: %v %s", e, b)
	}
	for _, n := range []string{"claude", "codex"} {
		if e := os.Symlink(bin, filepath.Join(filepath.Dir(bin), n)); e != nil {
			t.Fatal(e)
		}
	}
	routes, e := InstalledRoutes(filepath.Dir(bin))
	if e != nil {
		t.Fatal(e)
	}
	return testLoop(t, routes)
}

func TestSummaryCacheHitAndInvalidation(t *testing.T) {
	h := fakeRoutes(t)
	p := h.file("one.pdf", fixturePDF(t, "arxiv-2612.17337v1.pdf"), 200)
	h.s.sums.wg.Wait()
	h.s.invalidateSummary("")
	var list []PaperRecord
	h.send(h.request("GET", "/api/papers", "", nil), 200, &list)
	first := h.s.sums.misses.Load()
	h.send(h.request("GET", "/api/papers", "", nil), 200, &list)
	if got := h.s.sums.misses.Load(); got != first || first == 0 {
		t.Fatalf("second list recomputed: misses %d then %d", first, got)
	}
	if len(list) != 1 || list[0].Stage != "import" {
		t.Fatalf("%+v", list)
	}
	before := len(summaryEvents(h.s))
	var draft DraftResponse
	h.command("/api/plans", PlanRequest{Paper: p.Digest, Routes: []RouteChoice{{cli.DefaultProfiles[cli.Claude]}}}, 200, &draft)
	h.send(h.request("GET", "/api/papers", "", nil), 200, &list)
	if len(list) != 1 || list[0].Stage != "plan" {
		t.Fatalf("list after build: %+v", list)
	}
	got := waitSummaries(t, h.s, before+1)
	if last := got[len(got)-1]; last.Digest != p.Digest || last.Stage != "plan" {
		t.Fatalf("summary event %+v", last)
	}
}

func TestListPaging(t *testing.T) {
	h := testLoop(t, nil)
	for i, f := range []string{"arxiv-2612.17337v1.pdf", "arxiv-2612.13658v1.pdf", "arxiv-2612.17307v1.pdf"} {
		h.file([]string{"alpha.pdf", "beta.pdf", "gamma.pdf"}[i], fixturePDF(t, f), 200)
	}
	var plain []PaperRecord
	h.send(h.request("GET", "/api/papers", "", nil), 200, &plain)
	if len(plain) != 3 {
		t.Fatalf("plain array: %d", len(plain))
	}
	page := func(query string) PaperPage {
		var pg PaperPage
		h.send(h.request("GET", "/api/papers?"+query, "", nil), 200, &pg)
		return pg
	}
	if pg := page("limit=2"); len(pg.Items) != 2 || pg.Total != 3 || pg.Items[0].Digest != plain[0].Digest {
		t.Fatalf("%+v", pg)
	}
	if pg := page("limit=2&offset=2"); len(pg.Items) != 1 || pg.Total != 3 || pg.Items[0].Digest != plain[2].Digest {
		t.Fatalf("%+v", pg)
	}
	if pg := page("limit=2&offset=9"); len(pg.Items) != 0 || pg.Total != 3 {
		t.Fatalf("%+v", pg)
	}
	if pg := page("limit=5&q=BETA"); len(pg.Items) != 1 || pg.Total != 1 || pg.Items[0].Filename != "beta.pdf" {
		t.Fatalf("%+v", pg)
	}
	var filtered []PaperRecord
	h.send(h.request("GET", "/api/papers?q=gamma", "", nil), 200, &filtered)
	if len(filtered) != 1 {
		t.Fatalf("q without limit: %d", len(filtered))
	}
	for _, bad := range []string{"limit=0", "limit=abc", "limit=501", "limit=1&offset=-1", "limit=1&offset=x"} {
		h.send(h.request("GET", "/api/papers?"+bad, "", nil), 400, nil)
	}
}

func TestSummaryEventProfileScope(t *testing.T) {
	w := finishedWorkspaceMarkdownRun(t)
	w.s.sums.wg.Wait()
	base := len(summaryEvents(w.s))
	w.s.notify("review", w.entry, w.run)
	waitSummaries(t, w.s, base+1)
	w.s.sums.wg.Wait()
	base = len(summaryEvents(w.s))
	w.s.profile.mu.Lock()
	w.s.profile.active = w.p2.ID
	w.s.profile.mu.Unlock()
	w.s.notify("review", w.entry, w.run)
	w.s.sums.wg.Wait()
	time.Sleep(500 * time.Millisecond)
	if got := len(summaryEvents(w.s)); got != base {
		t.Fatalf("summary of another profile's paper was published: %d -> %d", base, got)
	}
}
