package benchmark

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
)

func TestAggregate(t *testing.T) {
	run := scheduler.RunResults{Plan: scheduler.Plan{RunID: "r", PaperDigest: "paper", PageCount: 2}}
	add := func(kind, model, outcome, payload string, pages []int, wall int64) {
		c := scheduler.Call{ID: fmt.Sprint(len(run.Calls)), TaskKind: kind, TaskRef: fmt.Sprint(pages[0]), Profile: cli.Profile{CLI: cli.Claude, Model: model}}
		for _, p := range pages {
			c.Evidence = append(c.Evidence, scheduler.PageInput{Page: p})
		}
		run.Plan.Calls = append(run.Plan.Calls, c)
		run.Calls = append(run.Calls, scheduler.CallResult{Outcome: outcome, Payload: payload, Timing: &cli.CallTiming{Outcome: outcome, WallMS: wall}})
	}
	good := `{"elements":[{"type":"paragraph","text":"a"}]}`
	for i, outcome := range []string{"usable", "usable", "invalid"} {
		add("page", "a", outcome, good, []int{1}, int64(i+1)*10)
	}
	run.Calls[0].Timing.UsageSource = "reported"
	run.Calls[0].Timing.UsageRaw = json.RawMessage(`{"input_tokens":4,"output_tokens":0,"cost":3}`)
	add("page", "b", "usable", good, []int{2}, 5)
	add("whole-paper", "a", "absent", "", []int{1, 2}, 300)
	ref := Reference{"paper": {1: {{Kind: "paragraph", Text: "a"}}}}
	rows, err := Aggregate([]scheduler.RunResults{run}, ref)
	if err != nil || len(rows) != 3 {
		t.Fatalf("rows %v, %v", rows, err)
	}
	a, b, w := rows[0], rows[1], rows[2]
	if a.Calls != 3 || a.Outcomes["invalid"] != 1.0/3 || a.P50 != 20 || a.P90 != 30 || a.Max != 30 || a.UsageCalls != 1 || len(a.Tokens) != 2 || a.Tokens["input_tokens"] != 4 || a.UsageSource != "reported" || *a.Agreement != 0 || *a.Accuracy != 2.0/3 {
		t.Fatal(a)
	}
	if b.Tokens != nil || b.UsageSource != "none" || b.Accuracy != nil || *b.Agreement != 1 {
		t.Fatal(b)
	}
	if w.Kind != "whole-paper" || w.Calls != 1 || w.Cohorts != 2 || *w.Agreement != 0 || w.Scored != 1 || *w.Accuracy != 0 {
		t.Fatal(w)
	}
	run.Calls[2] = scheduler.CallResult{State: "interrupted"}
	rows, err = Aggregate([]scheduler.RunResults{run}, nil)
	if err != nil || rows[0].Calls != 2 || rows[0].Agreement != nil || rows[0].Accuracy != nil {
		t.Fatal(rows, err)
	}
}

// A Markdown call has timings but no page cohorts, so its rates stay null.
func TestAggregateMarkdown(t *testing.T) {
	call := scheduler.Call{ID: "0", TaskKind: "whole-paper", SchemaVersion: scheduler.MarkdownSchema, Profile: cli.Profile{CLI: cli.Codex, Model: "a"}, Evidence: []scheduler.PageInput{{Page: 1}}}
	run := scheduler.RunResults{
		Plan:  scheduler.Plan{RunID: "r", PaperDigest: "paper", PageCount: 1, Calls: []scheduler.Call{call}},
		Calls: []scheduler.CallResult{{Outcome: "invalid", Payload: "# T", Timing: &cli.CallTiming{Outcome: "invalid", WallMS: 7, UsageSource: "reported", UsageRaw: json.RawMessage(`{"input_tokens":4}`)}}},
	}
	rows, err := Aggregate([]scheduler.RunResults{run}, Reference{"paper": {1: {{Kind: "paragraph", Text: "a"}}}})
	if err != nil || len(rows) != 1 {
		t.Fatal(rows, err)
	}
	if r := rows[0]; r.Calls != 1 || r.Outcomes["invalid"] != 1 || r.P50 != 7 || r.Tokens["input_tokens"] != 4 || r.Cohorts != 0 || r.Scored != 0 || r.Agreement != nil || r.Accuracy != nil {
		t.Fatalf("%+v", r)
	}
}
