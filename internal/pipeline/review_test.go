package pipeline_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/api"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/benchmark"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/plan"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/result"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/vote"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
)

func requirePoppler(t *testing.T) {
	t.Helper()
	for _, name := range []string{"pdfinfo", "pdftotext", "pdftoppm"} {
		if _, err := exec.LookPath(name); err != nil {
			if testing.Short() {
				t.Skip(err)
			}
			t.Fatal(err)
		}
	}
}

func TestFixturePipeline(t *testing.T) {
	requirePoppler(t)
	for name, modes := range map[string][]string{"arxiv-2612.13658v1.pdf": {"exact", "minority"}, "arxiv-2612.17307v1.pdf": {"near", "one-empty"}, "arxiv-2612.17337v1.pdf": {"single-empty", "single"}} {
		t.Run(name, func(t *testing.T) {
			pdf := filepath.Join("..", "..", "testdata", "fixtures", name)
			if _, err := os.Stat(pdf); err != nil {
				t.Skipf("fixture PDF not present (local-only, see testdata/fixtures/manifest.json): %v", err)
			}
			exercise(t, pdf, modes)
		})
	}
}

func TestFakePipeline(t *testing.T) {
	requirePoppler(t)
	// LLM-Proposed: a two-page deterministic PDF also exercises the cohorts
	// and coverage behavior independently of the large offline fixture set.
	pdf := filepath.Join(t.TempDir(), "sample.pdf")
	var b strings.Builder
	b.WriteString("%PDF-1.4\n")
	objects := []string{"<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>", "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 80 80] /Resources << >> >>", "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 80 80] /Resources << >> >>"}
	var offsets []int
	for i, obj := range objects {
		offsets = append(offsets, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, obj)
	}
	x := b.Len()
	fmt.Fprintf(&b, "xref\n0 5\n0000000000 65535 f \n")
	for _, o := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size 5 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", x)
	if err := os.WriteFile(pdf, []byte(b.String()), 0600); err != nil {
		t.Fatal(err)
	}
	exercise(t, pdf, []string{"exact", "minority", "near", "one-empty", "single-empty", "single", "invalid"})
}
func exercise(t *testing.T, pdf string, modes []string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(root, "fake")
	if err := os.WriteFile(bin, []byte(`#!/bin/sh
case "$1" in
 --version) echo v1;;
 auth) echo '{"loggedIn":true,"authMethod":"test"}';;
 *) cat "$(dirname "$0")/$(basename "$(dirname "$PWD")").response";;
esac
`), 0700); err != nil {
		t.Fatal(err)
	}
	db, err := sqlite.Open(t.Context(), filepath.Join(root, "app.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s, err := scheduler.Open(db, scheduler.Config{Root: root, Concurrency: 3, Routes: map[cli.Name]scheduler.Route{cli.Claude: {Executable: bin, Verify: func(context.Context, scheduler.Call) error { return nil }, Validate: result.Validate}}})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	route := plan.Route{Profile: cli.DefaultProfiles[cli.Claude], Executable: bin, Account: cli.Snapshot{CLI: cli.Claude, Version: "v1", LoggedIn: true, AuthMethod: "test"}}
	total := 0
	for ix, mode := range modes {
		cfg := plan.Config{RunID: mode, DPI: 20, Routes: []plan.Route{route}, Repeats: 3}
		if mode == "single-empty" || mode == "single" {
			cfg.Repeats = 1
		}

		d, err := plan.Build(t.Context(), root, pdf, cfg)
		if err != nil {
			t.Fatal(err)
		}
		for i, c := range d.Plan.Calls {
			text := strings.Repeat("a", 501)
			if mode == "near" {
				switch i % 3 {
				case 1:
					text += "!"
				case 2:
					text = "another reading"
				}
			}
			if mode == "minority" && i%3 == 2 {
				text = "B"
			}
			if c.TaskKind != "whole-paper" || len(c.Evidence) != d.Plan.PageCount {
				t.Fatal("call does not cover the whole paper")
			}
			var pages []map[string]any
			for _, ref := range c.Evidence {
				pages = append(pages, map[string]any{"page": ref.Page, "elements": []any{map[string]string{"type": "paragraph", "text": text}}})
			}
			payload := map[string]any{"title": "Test", "sections": []string{}, "page_count": len(pages), "figure_count": 0, "table_count": 0, "numbered_equation_count": 0, "pages": pages}
			if mode == "invalid" && i%3 == 2 {
				payload["unknown"] = true
			}
			env := map[string]any{"structured_output": payload}
			if mode == "one-empty" && i%3 == 2 || mode == "single-empty" {
				env = map[string]any{"result": ""}
			}
			if c.Markdown() {
				env = map[string]any{"result": ""}
				if mode == "single" {
					env["result"] = markdownDocument
				}
			}
			b, err := json.Marshal(env)
			if err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(filepath.Join(root, c.ID+".response"), b, 0600); err != nil {
				t.Fatal(err)
			}
		}
		approval := filepath.Join(filepath.Dir(d.Path), "approval.json")
		if err = s.Enqueue(t.Context(), d.Path, approval); err == nil {
			t.Fatal("enqueued without approval")
		}
		if _, err = plan.Approve(root, d, "stale"); err == nil {
			t.Fatal("accepted stale approval")
		}
		approval, err = plan.Approve(root, d, d.Digest)
		if err != nil {
			t.Fatal(err)
		}
		if err = s.Enqueue(t.Context(), d.Path, approval); err != nil {
			t.Fatal(err)
		}
		total += len(d.Plan.Calls)
		deadline := time.Now().Add(time.Minute)
		for s.Snapshot().Done < total {
			if time.Now().After(deadline) || s.Snapshot().Phase == "error" {
				t.Fatal(s.Snapshot())
			}
			time.Sleep(20 * time.Millisecond)
		}
		snap, err := pipeline.Review(t.Context(), s, d.Plan.PaperDigest)
		if err != nil || len(snap.Runs) != ix+1 {
			t.Fatalf("snapshot: %v, %d runs", err, len(snap.Runs))
		}
		if d.Plan.Calls[0].Markdown() {
			want := vote.StatusUsable
			if mode == "single-empty" {
				want = vote.StatusAbsent
			}
			if run := snap.Runs[ix]; len(run.Pages) != 0 || len(run.Documents) != 1 || run.Documents[0].Status != want {
				t.Fatalf("%s: %+v", mode, run)
			}
			continue
		}
		pages := snap.Runs[ix].Pages
		if len(pages) != d.Plan.PageCount {
			t.Fatal("missing pages")
		}
		for _, p := range pages {
			planned := cfg.Repeats
			want := map[string]int{}
			switch mode {
			case "single-empty":
				want["coverage"] = 1
				want["no-majority"] = 1
			case "one-empty", "invalid":
				want["coverage"] = 1
			case "near":
				want["near-match"] = 1
				want["no-majority"] = 1
			}
			got := map[string]int{}
			for _, item := range p.Items {
				got[item.Kind]++
			}
			if !reflect.DeepEqual(got, want) || p.Groups[0].Tally.Planned != planned {
				t.Fatalf("%s page %d: got %v, want %v", mode, p.Number, got, want)
			}
			if mode == "single" && (p.Groups[0].Tally.Top.Votes != planned || p.Observations[planned-1].CallKind != p.CallKind) {
				t.Fatal("missing whole-paper vote")
			}
			if mode == "minority" && len(p.Groups[0].Minority) != 1 {
				t.Fatal("missing minority disclosure")
			}
		}
		if ix == 0 {
			checkAPI(t, s, root, d.Plan.PaperDigest)
		}
	}
}

// Runs approved before 2026-12-20 may hold page calls. They stay readable.
func TestEarlierPageRunsStayReadable(t *testing.T) {
	r := scheduler.RunResults{Plan: scheduler.Plan{RunID: "old", Method: "both", PageCount: 1}}
	for i, c := range []struct{ kind, payload string }{
		{"page", `{"elements":[{"type":"paragraph","text":"A"}]}`},
		{"whole-paper", `{"title":"T","sections":[],"page_count":1,"figure_count":0,"table_count":0,"numbered_equation_count":0,"pages":[{"page":1,"elements":[{"type":"paragraph","text":"B"}]}]}`},
	} {
		r.Plan.Calls = append(r.Plan.Calls, scheduler.Call{ID: fmt.Sprint(i), TaskKind: c.kind, TaskRef: "1", Evidence: []scheduler.PageInput{{Page: 1}}})
		r.Calls = append(r.Calls, scheduler.CallResult{Outcome: "usable", State: "usable", Payload: c.payload})
	}
	run, err := pipeline.ProjectRun(r)
	if err != nil || len(run.Pages) != 2 {
		t.Fatal(run, err)
	}
	for i, want := range []string{"A", "B"} {
		p := run.Pages[i]
		if p.Observations[0].Candidates[0].Text != want || p.Comparison == nil || p.Comparison.CallKind == p.CallKind {
			t.Fatalf("%+v", p)
		}
	}
}

const markdownDocument = `# Title
## 01. Bibliographic Metadata
## 02. Abstract
## 03. Figures & Tables
## 04. Main Text
## 05. Conclusion
## 06. Resources
## 07. Declarations
## 08. References
## 09. Supplementary Materials
## 10. VERBATIM-NOISE`

func TestProjectMarkdownRun(t *testing.T) {
	missing := strings.Replace(markdownDocument, "## 08. References\n", "", 1)
	for _, tc := range []struct {
		state, outcome, payload string
		status                  vote.CallStatus
		reason                  string
	}{
		{"usable", "usable", markdownDocument, vote.StatusUsable, ""},
		{"invalid", "invalid", missing, vote.StatusInvalid, `the section "## 08. References" is missing`},
		{"absent", "absent", "", vote.StatusAbsent, ""},
		{"running", "", "", vote.StatusRunning, ""},
		{"interrupted", "usable", "", vote.StatusExecutionUnknown, ""},
	} {
		run, err := pipeline.ProjectRun(scheduler.RunResults{
			Plan:  scheduler.Plan{RunID: "r", Method: "whole-paper", PageCount: 1, Calls: []scheduler.Call{{ID: "c", TaskKind: "whole-paper", SchemaVersion: scheduler.MarkdownSchema, Evidence: []scheduler.PageInput{{Page: 1}}}}},
			Calls: []scheduler.CallResult{{State: tc.state, Outcome: tc.outcome, Payload: tc.payload}},
		})
		if err != nil || run.Pages == nil || len(run.Pages) != 0 || len(run.Documents) != 1 {
			t.Fatalf("%s: %+v %v", tc.state, run, err)
		}
		want := pipeline.Document{CallID: "c", Status: tc.status, Reason: tc.reason, Evidence: []scheduler.PageInput{{Page: 1}}}
		if tc.status == vote.StatusUsable {
			want.Text, want.Digest = tc.payload, fmt.Sprintf("%x", sha256.Sum256([]byte(tc.payload)))
		}
		if !reflect.DeepEqual(run.Documents[0], want) {
			t.Fatalf("%s: %+v", tc.state, run.Documents[0])
		}
	}
}
func checkAPI(t *testing.T, s *scheduler.Scheduler, root, paper string) {
	srv, err := api.Start(api.Config{Root: root, Loop: &api.Loop{Scheduler: s, TempDir: t.TempDir()}, Benchmark: func(ctx context.Context) ([]benchmark.Record, error) { return benchmark.Read(ctx, s, nil) }})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	for _, token := range []string{"", srv.Token()} {
		req, err := http.NewRequest("GET", srv.Origin()+"/api/review?paper="+paper, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-App-Token", token)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		if token == "" && res.StatusCode != 401 {
			t.Fatal(res.Status)
		}
		if token != "" {
			var snap pipeline.Snapshot
			if err = errors.Join(json.NewDecoder(res.Body).Decode(&snap), res.Body.Close()); err != nil || snap.Paper != paper {
				t.Fatal(err, res.Status)
			}
		}
		res.Body.Close()
	}
	for _, tc := range []struct {
		method, token string
		status        int
	}{{"GET", "", 401}, {"POST", srv.Token(), 405}, {"GET", srv.Token(), 200}} {
		req, err := http.NewRequest(tc.method, srv.Origin()+"/api/benchmark", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-App-Token", tc.token)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != tc.status {
			res.Body.Close()
			t.Fatalf("benchmark %s: %s", tc.method, res.Status)
		}
		if tc.status == 200 {
			var records []benchmark.Record
			err = json.NewDecoder(res.Body).Decode(&records)
			if err != nil || len(records) == 0 || records[0].Calls == 0 || records[0].Agreement == nil {
				t.Fatalf("benchmark records %+v, %v", records, err)
			}
		}
		res.Body.Close()
	}

}
