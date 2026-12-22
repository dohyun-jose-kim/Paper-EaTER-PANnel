package api

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
)

func (m *markdownRun) paperRecord() PaperRecord {
	m.t.Helper()
	var v PaperRecord
	m.send(m.request("GET", "/api/papers/"+m.paper, "", nil), 200, &v)
	return v
}

func (m *markdownRun) listed() PaperRecord {
	m.t.Helper()
	var v []PaperRecord
	m.send(m.request("GET", "/api/papers", "", nil), 200, &v)
	for _, r := range v {
		if r.Digest == m.paper {
			return r
		}
	}
	m.t.Fatal("paper not listed")
	return PaperRecord{}
}

func TestStageDraftAndImport(t *testing.T) {
	m := finishedMarkdownRun(t)
	pdf, err := os.ReadFile("../../testdata/fixtures/arxiv-2612.17337v1.pdf")
	if err != nil {
		t.Skip("fixture missing")
	}
	// A second paper gets a draft run only.
	other := append(append([]byte{}, pdf...), []byte("\n%x\n")...)
	p2 := m.file("other.pdf", other, 200)
	if got := m.listedOne(p2.Digest); got.Stage != "import" || got.Status != "waiting" {
		t.Fatalf("%+v", got)
	}
	var draft DraftResponse
	m.command("/api/plans", PlanRequest{Paper: p2.Digest, Routes: []RouteChoice{{cli.DefaultProfiles[cli.Claude]}}}, 200, &draft)
	if got := m.listedOne(p2.Digest); got.Stage != "plan" || got.Status != "waiting" {
		t.Fatalf("%+v", got)
	}
}

func (m *markdownRun) listedOne(id string) PaperRecord {
	m.t.Helper()
	var v []PaperRecord
	m.send(m.request("GET", "/api/papers", "", nil), 200, &v)
	for _, r := range v {
		if r.Digest == id {
			return r
		}
	}
	m.t.Fatal("paper not listed")
	return PaperRecord{}
}

func TestStageFollowsReviewFinalizeAndDone(t *testing.T) {
	m := finishedMarkdownRun(t)
	if got := m.listed(); got.Stage != "review" || got.Status != "waiting" || got.Confirmed || got.Finalize != nil || got.Current != nil {
		t.Fatalf("%+v", got)
	}
	// A No decision keeps the paper in Review.
	if got := m.approve("no"); got.ApplyError != "" {
		t.Fatal(got.ApplyError)
	}
	if got := m.paperRecord(); got.Stage != "review" || got.Confirmed {
		t.Fatalf("%+v", got)
	}

	m.fail("document")
	if got := m.approve("yes"); got.ApplyError == "" {
		t.Fatal("the crash was not reported")
	}
	applyStep = nil
	got := m.listed()
	if got.Stage != "finalize" || got.Status != "error" || !got.Confirmed || got.Finalize == nil || got.Finalize.Error == "" || got.Finalize.Remaining == 0 {
		t.Fatalf("%+v %+v", got, got.Finalize)
	}
	st := m.state()
	if st.Pending == nil || st.Pending.Error != got.Finalize.Error {
		t.Fatalf("%+v", st.Pending)
	}
	steps := map[string]string{}
	for _, s := range st.Pending.Steps {
		steps[s.Step] = s.State
	}
	if steps["images"] != "done" || steps["document"] != "done" || steps["published"] != "stopped" {
		t.Fatalf("%+v", st.Pending.Steps)
	}
	stopped := 0
	for _, s := range st.Pending.Steps {
		if s.State == "stopped" {
			stopped++
		}
	}
	if stopped != 1 || steps["record"] != "waiting" {
		t.Fatalf("%+v", st.Pending.Steps)
	}
	raw, err := os.ReadFile(filepath.Join(m.dir, "review", "apply-errors", st.Pending.PreviewID+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var stored applyErrorFile
	if err := json.Unmarshal(raw, &stored); err != nil || stored.Error != st.Pending.Error || stored.Error == "" || stored.Time == "" {
		t.Fatalf("stored error %s, pending %q", raw, st.Pending.Error)
	}
	if stored.Step != "" {
		for _, s := range st.Pending.Steps {
			if s.State == "stopped" && s.Step != stored.Step {
				t.Fatalf("stored step %q, stopped step %q", stored.Step, s.Step)
			}
		}
	}

	m.command("/api/result/continue", ContinueRequest{m.paper, st.Pending.PreviewID, &st.Pending.Remaining}, 200, nil)
	got = m.listed()
	if got.Stage != "done" || got.Status != "done" || !got.Confirmed || got.Finalize != nil || got.Current == nil || got.Current.Revision != "0001" || got.Current.Run != m.run {
		t.Fatalf("%+v", got)
	}
	if d := m.paperRecord(); d.Stage != "done" {
		t.Fatalf("%+v", d)
	}
}

func TestStageDoneAfterSuccessfulApply(t *testing.T) {
	m := finishedMarkdownRun(t)
	if got := m.approve("yes"); got.ApplyError != "" {
		t.Fatal(got.ApplyError)
	}
	got := m.listed()
	if got.Stage != "done" || got.Status != "done" || got.Current == nil || got.Current.Revision != "0001" {
		t.Fatalf("%+v", got)
	}
}

func TestStageStoppedAtPointerShowsStepStates(t *testing.T) {
	m := finishedMarkdownRun(t)
	m.fail("published")
	m.approve("yes")
	applyStep = nil
	st := m.state()
	want := map[string]string{"images": "done", "document": "done", "published": "done", "pointer": "stopped", "record": "waiting"}
	for _, s := range st.Pending.Steps {
		if w, ok := want[s.Step]; ok && s.State != w {
			t.Fatalf("%s: %s, want %s (%+v)", s.Step, s.State, w, st.Pending.Steps)
		}
	}
}

// TestStageOfRunStates checks the mapping of run states that need no result.
func TestStageOfRunStates(t *testing.T) {
	for state, want := range map[string][2]string{
		"draft": {"plan", "waiting"}, "queued": {"run", "running"}, "dispatching": {"run", "running"}, "running": {"run", "running"},
		"paused": {"run", "waiting"}, "change_paused": {"run", "waiting"}, "hard_limit": {"run", "waiting"}, "provider_quota": {"run", "waiting"},
		"interrupted": {"run", "error"}, "something-new": {"run", "error"},
	} {
		rec := PaperRecord{LatestRun: &RunState{RunID: "r", State: state}}
		if err := (&Server{}).fillStage(context.Background(), &rec, ReviewSnapshot{}, history{}, t.TempDir()); err != nil {
			t.Fatal(err)
		}
		if rec.Stage != want[0] || rec.Status != want[1] {
			t.Errorf("%s: got %s/%s, want %s/%s", state, rec.Stage, rec.Status, want[0], want[1])
		}
	}
	rec := PaperRecord{}
	if err := (&Server{}).fillStage(context.Background(), &rec, ReviewSnapshot{}, history{}, t.TempDir()); err != nil || rec.Stage != "import" || rec.Status != "waiting" {
		t.Fatalf("no run: %+v %v", rec, err)
	}
}
