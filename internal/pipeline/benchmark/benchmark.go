// Package benchmark summarizes already observed PDF calls for the plan screen.
package benchmark

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/result"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/vote"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/source/poppler"
)

type Key struct {
	Kind  string   `json:"call_kind"`
	CLI   cli.Name `json:"cli"`
	Model string   `json:"model"`
}
type Record struct {
	Key
	Calls       int                `json:"call_count"`
	Outcomes    map[string]float64 `json:"outcome_rates"`
	P50         float64            `json:"wall_ms_p50"`
	P90         float64            `json:"wall_ms_p90"`
	Max         float64            `json:"wall_ms_max"`
	Tokens      map[string]int64   `json:"token_usage"`
	UsageSource string             `json:"usage_source"`
	UsageCalls  int                `json:"calls_with_token_usage"`
	Cohorts     int                `json:"completed_page_cohorts"`
	Agreement   *float64           `json:"agreement"`
	Scored      int                `json:"referenced_call_pages"`
	Accuracy    *float64           `json:"accuracy"`
}

type Element struct {
	Kind string `json:"type"`
	Text string `json:"text"`
}

// Reference maps paper digest and 1-based page to ordered transcript elements.
type Reference map[string]map[int][]Element

type bucket struct {
	Record
	times              []float64
	unanimous, correct int
}

func Read(ctx context.Context, s *scheduler.Scheduler, reference Reference) ([]Record, error) {
	runs, err := s.BenchmarkResults(ctx)
	if err != nil {
		return nil, err
	}
	return Aggregate(runs, reference)
}

func Aggregate(runs []scheduler.RunResults, reference Reference) ([]Record, error) {
	groups := map[Key]*bucket{}
	for _, r := range runs {
		run, err := pipeline.ProjectRun(r)
		if err != nil {
			return nil, err
		}
		keys := map[string]Key{}
		for i, c := range r.Plan.Calls {
			k := Key{c.TaskKind, c.Profile.CLI, c.Profile.Model}
			keys[c.ID] = k
			t := r.Calls[i].Timing
			if t == nil {
				continue
			}
			b := groups[k]
			if b == nil {
				b = &bucket{Record: Record{Key: k, Outcomes: map[string]float64{}, UsageSource: "none"}}
				groups[k] = b
			}
			b.Calls++
			b.Outcomes[t.Outcome]++
			b.times = append(b.times, float64(t.WallMS))
			b.addUsage(t)
		}
		for _, p := range run.Pages {
			complete := true
			members := map[Key]bool{}
			ref, hasRef := reference[r.Plan.PaperDigest][p.Number]
			for _, o := range p.Observations {
				k := keys[o.CallID]
				members[k] = true
				if !o.Status.Terminal() {
					complete = false
					continue
				}
				if b := groups[k]; hasRef && b != nil {
					b.Scored++
					if o.Status == vote.StatusUsable && slices.EqualFunc(o.Candidates, ref, func(c result.Candidate, e Element) bool { return c.Kind == e.Kind && c.Text == e.Text }) {
						b.correct++
					}
				}
			}
			if !complete {
				continue
			}
			unanimous := true
			for _, g := range p.Groups {
				if g.Tally.Top.Votes != g.Tally.Planned {
					unanimous = false
					break
				}
			}
			// Each participating profile sees the real cohort's result once.
			for k := range members {
				if b := groups[k]; b != nil {
					b.Cohorts++
					if unanimous {
						b.unanimous++
					}
				}
			}
		}
	}
	records := make([]Record, 0, len(groups))
	for _, b := range groups {
		for outcome, n := range b.Outcomes {
			b.Outcomes[outcome] = n / float64(b.Calls)
		}
		b.P50 = poppler.Quantile(b.times, .5)
		b.P90 = poppler.Quantile(b.times, .9)
		b.Max = slices.Max(b.times)
		b.Agreement = rate(b.unanimous, b.Cohorts)
		b.Accuracy = rate(b.correct, b.Scored)
		records = append(records, b.Record)
	}
	slices.SortFunc(records, func(a, b Record) int {
		if v := strings.Compare(a.Kind, b.Kind); v != 0 {
			return v
		}
		if v := strings.Compare(string(a.CLI), string(b.CLI)); v != 0 {
			return v
		}
		return strings.Compare(a.Model, b.Model)
	})
	return records, nil
}

func rate(n, total int) *float64 {
	if total == 0 {
		return nil
	}
	v := float64(n) / float64(total)
	return &v
}

func (b *bucket) addUsage(t *cli.CallTiming) {
	if t.UsageSource != "reported" {
		return
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(t.UsageRaw, &fields) != nil {
		return
	}
	found := false
	for name, raw := range fields {
		key := strings.ToLower(name)
		if key != "tokens" && !strings.HasSuffix(key, "_tokens") && !strings.HasSuffix(key, "tokencount") {
			continue
		}
		var count *int64
		if json.Unmarshal(raw, &count) != nil || count == nil || *count < 0 {
			continue
		}
		if b.Tokens == nil {
			b.Tokens = map[string]int64{}
		}
		b.Tokens[name] += *count
		found = true
	}
	if found {
		b.UsageCalls++
		b.UsageSource = "reported"
	}
}
