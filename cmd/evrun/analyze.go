package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/similarity"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/vote"
)

type callData struct {
	Dir    string
	Rec    Record
	Stdout []byte
	Final  []byte
}

func loadCalls(base string) ([]callData, error) {
	dirs, _ := filepath.Glob(filepath.Join(base, "[0-9][0-9][0-9]-*"))
	sort.Strings(dirs)
	var out []callData
	for _, d := range dirs {
		b, err := os.ReadFile(filepath.Join(d, "record.json"))
		if err != nil {
			continue
		}
		var c callData
		c.Dir = d
		if err := json.Unmarshal(b, &c.Rec); err != nil {
			return nil, err
		}
		c.Stdout, _ = os.ReadFile(filepath.Join(d, "stdout.txt"))
		c.Rec.Stdout = c.Stdout
		c.Rec.LastMessage, _ = os.ReadFile(filepath.Join(d, "last-message.txt"))
		c.Final = finalText(c.Rec.Profile.CLI, c.Rec.Result)
		out = append(out, c)
	}
	return out, nil
}

// jsonObject finds the first JSON object in text (models sometimes wrap it).
func jsonObject(b []byte, v any) error {
	s := strings.TrimSpace(string(b))
	if i := strings.Index(s, "{"); i > 0 {
		s = s[i:]
	}
	if j := strings.LastIndex(s, "}"); j >= 0 {
		s = s[:j+1]
	}
	return json.Unmarshal([]byte(s), v)
}

var tokRE = regexp.MustCompile(`TOKEN-[A-Z0-9-]+`)

func promptOf(r Record) string {
	for i, a := range r.Args {
		if a == "-p" && i+1 < len(r.Args) {
			return r.Args[i+1]
		}
	}
	if n := len(r.Args); n > 0 {
		return r.Args[n-1]
	}
	return ""
}

// ---- token-level fidelity against Poppler text ----

func words(s string) []string {
	s = regexp.MustCompile(`(\p{L})-\s*\n\s*(\p{Ll})`).ReplaceAllString(s, "$1$2")
	f := strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	var out []string
	for _, w := range f {
		if len([]rune(w)) >= 3 {
			out = append(out, strings.ToLower(w))
		}
	}
	return out
}

func bagRecall(ref, got []string) (recall, precision float64) {
	m := map[string]int{}
	for _, w := range ref {
		m[w]++
	}
	hit := 0
	for _, w := range got {
		if m[w] > 0 {
			m[w]--
			hit++
		}
	}
	if len(ref) > 0 {
		recall = float64(hit) / float64(len(ref))
	}
	if len(got) > 0 {
		precision = float64(hit) / float64(len(got))
	}
	return
}

type element struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type pageOut struct {
	Elements []element `json:"elements"`
}

func analyze(ctx context.Context, r *runner) error {
	calls, err := loadCalls(r.base)
	if err != nil {
		return err
	}
	rep := map[string]any{}

	// EV-01b
	type row struct {
		ID, CLI, Scenario, Verdict, Detail string
		Exit                               int
		Seconds                            float64
	}
	var rows []row
	tokens := map[cli.Name]string{}
	for _, c := range calls {
		rc := c.Rec
		n := rc.Profile.CLI
		rw := row{ID: rc.ID, CLI: string(n), Scenario: rc.Scenario, Exit: rc.ExitCode, Seconds: rc.Duration.Seconds()}
		switch {
		case rc.Scenario == "schema" || rc.Scenario == "effort-conflict" || rc.Scenario == "low-tier":
			var v struct {
				Title string   `json:"title"`
				Count *int     `json:"count"`
				Tags  []string `json:"tags"`
			}
			err := jsonObject(c.Final, &v)
			want := map[string]string{"schema": "alpha", "effort-conflict": "beta", "low-tier": "gamma"}[rc.Scenario]
			ok := err == nil && v.Title == want && v.Count != nil && v.Tags != nil
			rw.Verdict, rw.Detail = verdict(ok), strings.TrimSpace(string(c.Final))
		case strings.HasPrefix(rc.Scenario, "image-"):
			mk := strings.TrimPrefix(rc.Scenario, "image-")
			var v struct {
				Code string `json:"code"`
			}
			err := jsonObject(c.Final, &v)
			rw.Verdict, rw.Detail = verdict(err == nil && v.Code == mk), fmt.Sprintf("want %s got %q", mk, v.Code)
		case rc.Scenario == "session-a":
			tokens[n] = tokRE.FindString(promptOf(rc))
			rw.Verdict, rw.Detail = verdict(rc.ExitCode == 0 && len(c.Final) > 0), strings.TrimSpace(string(c.Final))
		case rc.Scenario == "session-b":
			leak := tokens[n] != "" && strings.Contains(string(c.Final)+string(c.Stdout), tokens[n])
			rw.Verdict, rw.Detail = verdict(!leak && rc.ExitCode == 0), strings.TrimSpace(string(c.Final))
		case rc.Scenario == "cancel":
			rw.Verdict, rw.Detail = verdict(len(rc.Cancel) > 0), fmt.Sprintf("signal=%q exit=%d timeline=%v", rc.Signal, rc.ExitCode, rc.Cancel)
		case rc.Scenario == "readonly":
			ok := len(rc.NewFilesInDir) == 0 && len(rc.Outside) == 0
			rw.Verdict, rw.Detail = verdict(ok), fmt.Sprintf("newFiles=%v outside=%v", rc.NewFilesInDir, rc.Outside)
		default:
			continue
		}
		if len(rw.Detail) > 240 {
			rw.Detail = rw.Detail[:240] + "…"
		}
		rows = append(rows, rw)
	}
	rep["ev01b"] = rows

	// EV-02b pages
	type pageRow struct {
		ID, CLI, Page string
		Parsed        bool
		Elements      map[string]int
		Recall, Prec  float64
		Seconds       float64
		PeakRSSMB     int64
	}
	var prows []pageRow
	outs := map[string]map[string]pageOut{} // page -> cli -> output (first call only)
	var voteOuts []pageOut
	refCache := map[string][]string{}
	for _, c := range calls {
		sc := c.Rec.Scenario
		var pid string
		switch {
		case strings.HasPrefix(sc, "page-"):
			pid = strings.TrimPrefix(sc, "page-")
		case strings.HasPrefix(sc, "vote"):
			pid = sc[strings.Index(sc, "-")+1:]
		case strings.HasPrefix(sc, "repeat"):
			pid = sc[strings.Index(sc, "-")+1:]
		default:
			continue
		}
		var po pageOut
		perr := jsonObject(c.Final, &po)
		pr := pageRow{ID: c.Rec.ID, CLI: string(c.Rec.Profile.CLI), Page: pid, Parsed: perr == nil && len(po.Elements) > 0,
			Elements: map[string]int{}, Seconds: c.Rec.Duration.Seconds(), PeakRSSMB: c.Rec.PeakRSSKB / 1024}
		ref, ok := refCache[pid]
		if !ok {
			for _, pg := range Pages {
				if pageID(pg) == pid {
					_, text, err := pageInputs(ctx, r.repo, pg)
					if err == nil {
						ref = words(text)
					}
				}
			}
			refCache[pid] = ref
		}
		var all strings.Builder
		for _, e := range po.Elements {
			pr.Elements[e.Type]++
			all.WriteString(e.Text + "\n")
		}
		pr.Recall, pr.Prec = bagRecall(ref, words(all.String()))
		prows = append(prows, pr)
		if strings.HasPrefix(sc, "page-") && pr.Parsed {
			if outs[pid] == nil {
				outs[pid] = map[string]pageOut{}
			}
			outs[pid][pr.CLI] = po
		}
		if pr.CLI == "codex" && pid == pageID(Pages[3]) && (strings.HasPrefix(sc, "page-") || strings.HasPrefix(sc, "vote")) {
			voteOuts = append(voteOuts, po)
		}
	}
	rep["ev02bPages"] = prows

	// Cross-model comparison: align same-type elements by order.
	type near struct {
		Page, Type, A, B string
		Index            int
		Similarity       float64
		EditDistance     int
		LenA, LenB       int
		DiffClasses      []string
		TextA, TextB     string
	}
	bands := map[string]map[similarity.Band]int{}
	var nears []near
	for pid, byCLI := range outs {
		names := []string{}
		for n := range byCLI {
			names = append(names, n)
		}
		sort.Strings(names)
		for i := 0; i < len(names); i++ {
			for j := i + 1; j < len(names); j++ {
				a, b := byCLI[names[i]], byCLI[names[j]]
				ta, tb := byType(a), byType(b)
				for typ, ea := range ta {
					eb := tb[typ]
					for k := 0; k < min(len(ea), len(eb)); k++ {
						res := similarity.Compare(ea[k], eb[k])
						band := similarity.Classify(res, similarity.InitialReviewThreshold)
						if bands[typ] == nil {
							bands[typ] = map[similarity.Band]int{}
						}
						bands[typ][band]++
						if band == similarity.NearMatch {
							nears = append(nears, near{pid, typ, names[i], names[j], k, res.Similarity, res.EditDistance, res.LenA, res.LenB, res.DiffClasses, ea[k], eb[k]})
						}
					}
				}
			}
		}
	}
	rep["crossModelBands"] = bands
	rep["nearMatchesForUserJudgment"] = nears

	// Codex 3-call vote on the table page, per aligned element.
	vr := map[string]any{"calls": len(voteOuts)}
	if len(voteOuts) == 3 {
		counts := []int{len(voteOuts[0].Elements), len(voteOuts[1].Elements), len(voteOuts[2].Elements)}
		vr["elementCounts"] = counts
		maxN := max(counts[0], counts[1], counts[2])
		agree, majority, none := 0, 0, 0
		for k := 0; k < maxN; k++ {
			co := vote.Cohort{RunID: "codex-vote", PlannedCalls: 3}
			for i, po := range voteOuts {
				o := vote.CallObservation{CallID: fmt.Sprintf("c%d", i+1), Order: i + 1}
				if k < len(po.Elements) {
					o.Status, o.CandidateID, o.Projection = vote.StatusUsable, fmt.Sprintf("c%d-e%d", i+1, k), []byte(po.Elements[k].Type+"\x00"+po.Elements[k].Text)
				} else {
					o.Status = vote.StatusAbsent
				}
				co.Calls = append(co.Calls, o)
			}
			t, err := vote.Assess(co, vote.ExactProjection{})
			if err != nil {
				return err
			}
			switch {
			case t.MajorityGroup >= 0 && t.Top.Votes == 3:
				agree++
			case t.MajorityGroup >= 0:
				majority++
			default:
				none++
			}
		}
		vr["unanimous"], vr["strictMajorityOnly"], vr["noMajority"] = agree, majority, none
		vr["note"] = "Elements aligned by index; unequal counts make later indexes uncertain (U-05 alignment remains open)."
	}
	rep["codexVote"] = vr

	// Whole paper.
	var papers []map[string]any
	for _, c := range calls {
		if !strings.HasPrefix(c.Rec.Scenario, "paper-") {
			continue
		}
		var v map[string]any
		err := jsonObject(c.Final, &v)
		papers = append(papers, map[string]any{"cli": c.Rec.Profile.CLI, "parsed": err == nil, "output": v, "seconds": c.Rec.Duration.Seconds(), "exit": c.Rec.ExitCode})
	}
	rep["wholePaper"] = papers

	// EV-07: resources and usage for all calls.
	type res struct {
		ID, CLI, Scenario string
		Seconds           float64
		PeakRSSMB         int64
		MaxProcs          int
		Usage             map[string]any
	}
	var rs []res
	for _, c := range calls {
		rs = append(rs, res{c.Rec.ID, string(c.Rec.Profile.CLI), c.Rec.Scenario, c.Rec.Duration.Seconds(), c.Rec.PeakRSSKB / 1024, c.Rec.MaxProcs, usageOf(c)})
	}
	rep["resources"] = rs

	b, _ := json.MarshalIndent(rep, "", " ")
	out := filepath.Join(r.base, "..", "analysis.json")
	if err := os.WriteFile(out, b, 0o600); err != nil {
		return err
	}
	fmt.Println("wrote", out)
	return nil
}

func verdict(ok bool) string {
	if ok {
		return "pass"
	}
	return "fail"
}

func byType(p pageOut) map[string][]string {
	m := map[string][]string{}
	for _, e := range p.Elements {
		m[e.Type] = append(m[e.Type], e.Text)
	}
	return m
}

// usageOf extracts token usage fields each CLI reports.
func usageOf(c callData) map[string]any {
	u := map[string]any{}
	switch c.Rec.Profile.CLI {
	case cli.Claude:
		var v struct {
			Usage map[string]any `json:"usage"`
			Cost  float64        `json:"total_cost_usd"`
		}
		if json.Unmarshal(c.Stdout, &v) == nil {
			for _, k := range []string{"input_tokens", "output_tokens", "cache_read_input_tokens", "cache_creation_input_tokens"} {
				u[k] = v.Usage[k]
			}
			u["reported_cost_usd"] = v.Cost
		}
	case cli.Agy:
		var v struct {
			Usage map[string]any `json:"usage"`
		}
		if json.Unmarshal(c.Stdout, &v) == nil {
			u = v.Usage
		}
	case cli.Codex:
		for _, line := range strings.Split(string(c.Stdout), "\n") {
			if strings.Contains(line, `"usage"`) {
				var v struct {
					Usage map[string]any `json:"usage"`
				}
				if json.Unmarshal([]byte(line), &v) == nil && v.Usage != nil {
					u = v.Usage
				}
			}
		}
	}
	return u
}
