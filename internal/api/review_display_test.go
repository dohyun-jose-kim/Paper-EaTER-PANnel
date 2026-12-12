package api

import (
	"context"
	"strings"
	"testing"

	"github.com/chromedp/chromedp"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"strconv"
)

func TestReviewComparisonDisplay(t *testing.T) {
	r := scheduler.RunResults{Plan: scheduler.Plan{RunID: "run", PageCount: 1}}
	for _, kind := range []string{"page", "whole-paper"} {
		c := scheduler.Call{ID: kind, TaskKind: kind, TaskRef: "1", Evidence: []scheduler.PageInput{{Page: 1}}}
		r.Plan.Calls = append(r.Plan.Calls, c)
		payload := `{"elements":[{"type":"heading","text":"Page reading"}]}`
		if kind == "whole-paper" {
			payload = `{"title":"","sections":[],"figure_count":0,"table_count":0,"numbered_equation_count":0,"page_count":1,"pages":[{"page":1,"elements":[{"type":"heading","text":"Whole reading"}]}]}`
		}
		r.Calls = append(r.Calls, scheduler.CallResult{Outcome: "usable", Payload: payload})
	}
	run, err := pipeline.ProjectRun(r)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Start(Config{Root: t.TempDir(), Review: func(_ context.Context, paper string) (pipeline.Snapshot, error) {
		return pipeline.Snapshot{Paper: paper, Runs: []pipeline.Run{run}}, nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx, done := browser(t)
	defer done()
	open(t, ctx, strings.Replace(s.URL(), "#", "?paper=selected#", 1))
	if err := chromedp.Do(ctx, chromedp.WaitVisible("#paper-review details summary")); err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"Whole reading", "Page reading"} {
		text := eval[string](t, ctx, `document.querySelectorAll("#paper-review details")[`+strconv.Itoa(i)+`].textContent`)
		if !strings.Contains(text, "LLM-Proposed") || !strings.Contains(text, "1/1") || !strings.Contains(text, want) {
			t.Fatalf("comparison %d: %s", i, text)
		}
	}
}
