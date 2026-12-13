package api

import (
	"bytes"
	"encoding/json"
	"flag"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/benchmark"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
)

var updateContract = flag.Bool("update", false, "regenerate Phase A JSON contract examples")

type example struct {
	Method   string `json:"method"`
	Path     string `json:"path"`
	Request  any    `json:"request,omitempty"`
	Status   int    `json:"status"`
	Response any    `json:"response"`
}

func TestContract(t *testing.T) {
	dir := "testdata/contract"
	if *updateContract {
		if e := os.MkdirAll(dir, 0755); e != nil {
			t.Fatal(e)
		}
	}
	paper := strings.Repeat("a", 64)
	run := paper + "-" + strings.Repeat("b", 32)
	digest := strings.Repeat("c", 64)
	preview := PreviewRef{paper + "-" + strings.Repeat("d", 32), strings.Repeat("e", 64)}
	choices := MethodChoice{[]RouteChoice{{cli.DefaultProfiles[cli.Claude]}}, 3}
	plan := PlanRequest{paper, map[string]MethodChoice{"page": choices}, []int{1}}
	state := RunState{run, "finished", digest}
	record := PaperRecord{Digest: paper, Filename: "paper.pdf", Title: "paper", Pages: 3, LatestRun: &state, ReviewCounts: map[string]int{"resolved": 1, "unresolved": 0}}
	result := scheduler.RunResults{Plan: scheduler.Plan{Method: "page", RunID: run, PaperDigest: paper, PageCount: 3}}
	for i, v := range []string{"Alpha", "Beta", "Gamma"} {
		result.Plan.Calls = append(result.Plan.Calls, scheduler.Call{ID: run + []string{"-000001", "-000002", "-000003"}[i], TaskKind: "page", TaskRef: "1", Evidence: []scheduler.PageInput{{Page: 1}}})
		result.Calls = append(result.Calls, scheduler.CallResult{Outcome: "usable", State: "usable", Payload: `{"elements":[{"type":"paragraph","text":"` + v + `"}]}`})
	}
	cohort, e := pipeline.ProjectRun(result)
	if e != nil {
		t.Fatal(e)
	}
	item := cohort.Pages[0].Items[0].ID
	base := Versions{0, 4}
	selectReq := ResponseRequest{RequestID: "choice-1", Paper: paper, Run: run, Item: item, Kind: "select", Candidate: cohort.Pages[0].Observations[0].Candidates[0].ID, BaseResponseVersion: &base.ResponseVersion, BaseEligibilityVersion: &base.EligibilityVersion}
	saved := SavedResponse{"choice-1", Versions{1, 4}}
	review := ReviewSnapshot{pipeline.Snapshot{Paper: paper, Runs: []pipeline.Run{cohort}}, saved.Versions, map[string]ResponseRequest{item: selectReq}, map[string]string{item: "resolved"}}
	draft := DraftResponse{run, digest, 3, []RouteCount{{"page", cli.DefaultProfiles[cli.Claude], 3, "claude fakecli/v1"}}, []PlanBenchmark{}}
	sample := benchmark.Record{Key: benchmark.Key{Kind: "page", CLI: cli.Claude, Model: cli.DefaultProfiles[cli.Claude].Model}, Calls: 3, Outcomes: map[string]float64{"usable": 1}, P50: 30, P90: 42, Max: 42, UsageSource: "none", Cohorts: 1}
	draft.Benchmark = []PlanBenchmark{{Kind: sample.Kind, CLI: sample.CLI, Model: sample.Model, CallCount: 3, OutcomeRates: sample.Outcomes, WallMSP50: 30, WallMSP90: 42, WallMSMax: 42, UsageSource: "none", CompletedPageCohorts: 1}}
	rerun := draft
	rerun.RunID = paper + "-" + strings.Repeat("f", 32)
	rerun.Digest = strings.Repeat("f", 64)
	imported := record
	imported.LatestRun = nil
	imported.ReviewCounts = map[string]int{"resolved": 0, "unresolved": 0}
	stale := Conflict{Error: "version_conflict", Latest: reviewRef(paper)}
	approve := "/api/plans/" + run + "/approve"
	v := frozenPreview{PreviewRequest: PreviewRequest{Paper: paper, Run: run}, PreviewContent: PreviewContent{Changes: []Change{}, Unresolved: []Unresolved{}, Warnings: []string{}}}
	v.describePage(cohort.Pages[0], review.Responses, nil)
	data, _ := json.Marshal(v.PreviewContent)
	preview.Digest = paperfs.Digest(data)
	notice := FileVaultNotice{"filevault-example", true, "FileVault is off. Paper data is stored without FileVault protection."}
	pause := ChangePause{ID: 1, Paper: paper, Run: run, CLI: cli.Codex, Reasons: []string{"executable changed", "version changed codex-cli 0.177.3 -> codex-cli 0.178.0"}, DetectedAt: "2026-12-13T00:00:00Z", Calls: 2}
	cases := map[string]any{
		"routes":           example{"GET", "/api/routes", nil, 200, []AvailableRoute{{cli.Agy, cli.DefaultProfiles[cli.Agy].Model, "", false, "route not configured"}, {cli.Claude, cli.DefaultProfiles[cli.Claude].Model, "medium", true, ""}, {cli.Codex, cli.DefaultProfiles[cli.Codex].Model, "medium", true, ""}}},
		"notices":          example{"GET", "/api/notices", nil, 200, []FileVaultNotice{notice}},
		"notice-ack":       example{"POST", "/api/notices/ack", NoticeAck{notice.ID}, 200, NoticeAck{notice.ID}},
		"list-papers":      example{"GET", "/api/papers", nil, 200, []PaperRecord{record}},
		"upload":           example{"POST", "/api/papers", map[string]string{"contentType": "multipart/form-data", "file": "paper.pdf"}, 200, imported},
		"paper":            example{"GET", "/api/papers/" + paper, nil, 200, PaperDetail{record, []RunState{state}, reviewRef(paper)}},
		"plan":             example{"POST", "/api/plans", plan, 200, draft},
		"approve":          example{"POST", approve, ApproveRequest{digest}, 200, RunState{run, "queued", digest}},
		"approve-conflict": example{"POST", approve, ApproveRequest{"stale"}, 409, Conflict{Error: "digest mismatch", Digest: digest}},
		"review":           example{"GET", reviewRef(paper), nil, 200, review},
		"benchmark":        example{"GET", "/api/benchmark", nil, 200, []benchmark.Record{sample}},
		"response":         example{"POST", "/api/review/responses", selectReq, 200, saved},
		"rerun":            example{"POST", "/api/review/rerun", RerunRequest{paper, run, []string{item}, plan.Kinds}, 200, rerun},
		"preview":          example{"POST", "/api/changeset/preview", v.PreviewRequest, 200, PreviewResponse{preview, v.PreviewContent}},
		"confirm-conflict": example{"POST", "/api/changeset/confirm", ConfirmRequest{preview, "yes"}, 409, stale},
		"pauses":           example{"GET", "/api/pauses", nil, 200, []ChangePause{pause}},
		"pause-resolve":    example{"POST", "/api/pauses/resolve", PauseResolveRequest{pause.ID, "continue"}, 200, []ChangePause{}},
		"pause-conflict":   example{"POST", "/api/pauses/resolve", PauseResolveRequest{pause.ID, "continue"}, 409, Conflict{Error: "cli_changed_again"}},
	}
	cases["event-resync"] = Event{ID: "epoch:8", Type: "resync", Data: json.RawMessage(`{"epoch":"epoch","seq":8}`)}
	old := selectReq
	old.RequestID = "stale-choice"
	cases["response-conflict"] = example{"POST", "/api/review/responses", old, 409, stale}
	for _, decision := range []string{"yes", "no"} {
		c := ConfirmRequest{preview, decision}
		cases["confirm-"+decision] = example{"POST", "/api/changeset/confirm", c, 200, c}
	}
	pending := frozenPreview{PreviewRequest: v.PreviewRequest, PreviewContent: PreviewContent{Changes: []Change{}, Unresolved: []Unresolved{}, Warnings: []string{}}}
	pending.describePage(cohort.Pages[0], nil, nil)
	for _, name := range []string{"preview-pending", "preview-override"} {
		content, _ := json.Marshal(pending.PreviewContent)
		ref := PreviewRef{preview.PreviewID, paperfs.Digest(content)}
		cases[name] = example{"POST", "/api/changeset/preview", pending.PreviewRequest, 200, PreviewResponse{ref, pending.PreviewContent}}
		c := ConfirmRequest{ref, "yes"}
		if pending.Override {
			cases["confirm-override"] = example{"POST", "/api/changeset/confirm", c, 200, c}
		} else {
			cases["confirm-incomplete"] = example{"POST", "/api/changeset/confirm", c, 409, Conflict{Error: "review incomplete", Latest: reviewRef(paper)}}
			pending.Override = true
			pending.PreviewContent = PreviewContent{Changes: []Change{}, Unresolved: []Unresolved{}, Warnings: []string{}}
			pending.describePage(cohort.Pages[0], nil, nil)
		}
	}
	s := Server{epoch: "epoch", cfg: Config{Retain: 10}}
	for _, kind := range []string{"paper", "plan", "run", "review", "changeset"} {
		id := run
		if kind == "paper" {
			id = ""
		}
		s.notify(kind, paper, id)
		cases["event-"+kind] = s.events[len(s.events)-1]
	}
	warning, _ := json.Marshal(notice)
	cases["event-warning"] = s.Publish("warning", warning)
	for name, v := range cases {
		t.Run(name, func(t *testing.T) {
			b, e := json.MarshalIndent(v, "", "  ")
			if e != nil {
				t.Fatal(e)
			}
			b = append(b, '\n')
			path := filepath.Join(dir, name+".json")
			if *updateContract {
				if e = os.WriteFile(path, b, 0644); e != nil {
					t.Fatal(e)
				}
			}
			old, e := os.ReadFile(path)
			if e != nil || !bytes.Equal(old, b) {
				t.Fatalf("contract drift in %s; regenerate with -update", path)
			}
		})
	}
}
