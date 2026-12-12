// Package pipeline assembles a read-only paper review snapshot.
package pipeline

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/result"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/align"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/items"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/vote"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
)

type Snapshot struct {
	Paper string
	Runs  []Run
}
type Run struct {
	RunID    string
	Pages    []items.Page
	Unscored []UnscoredPage `json:",omitempty"`
}

// UnscoredPage preserves observations from legacy plans with an unsupported per-kind count.
type UnscoredPage struct {
	Number       int
	CallKind     string
	Observations []align.Observation
	Reason       string
}

var ErrPaper = errors.New("invalid paper digest")

func Review(ctx context.Context, s *scheduler.Scheduler, paper string) (Snapshot, error) {
	digest, err := hex.DecodeString(paper)
	if err != nil || len(digest) != 32 {
		return Snapshot{}, ErrPaper
	}
	runs, err := s.Results(ctx, paper)
	if err != nil {
		return Snapshot{}, err
	}

	snap := Snapshot{Paper: paper, Runs: []Run{}}
	for _, r := range runs {
		run, err := ProjectRun(r)
		if err != nil {
			return Snapshot{}, err
		}
		snap.Runs = append(snap.Runs, run)
	}
	return snap, nil
}

// ProjectRun derives independent page cohorts in frozen call order.
func ProjectRun(r scheduler.RunResults) (Run, error) {
	run := Run{RunID: r.Plan.RunID}
	if r.Plan.PageCount <= 0 || len(r.Plan.Calls) != len(r.Calls) {
		return Run{}, fmt.Errorf("invalid run dimensions")
	}
	var err error
	pages := make([]map[string][]align.Observation, r.Plan.PageCount)
	for i, c := range r.Plan.Calls {
		cr := r.Calls[i]
		o := align.Observation{CallID: c.ID, CallKind: c.TaskKind, Outcome: cr.Outcome, Status: vote.StatusRunning}
		var parsed map[int][]result.Candidate
		switch cr.Outcome {
		case cli.OutcomeUsable:
			parsed, err = result.Parse(c, []byte(cr.Payload))
			o.Status = vote.StatusUsable
			if err != nil {
				o.Status = vote.StatusInvalid
			}
		case cli.OutcomeInvalid:
			o.Status = vote.StatusInvalid
		case cli.OutcomeAbsent, cli.OutcomeCancelled, cli.OutcomeSpawnFailed:
			o.Status = vote.StatusAbsent
		}
		if cr.State == "interrupted" {
			o.Status = vote.StatusExecutionUnknown
		}
		for _, ref := range c.Evidence {
			n := ref.Page
			if n < 1 || n > len(pages) {
				return Run{}, fmt.Errorf("invalid approved page number")
			}
			obs := o
			if obs.Status == vote.StatusUsable {
				obs.Candidates = parsed[n]
				if len(obs.Candidates) == 0 {
					obs.Status = vote.StatusAbsent
				}
			}
			if pages[n-1] == nil {
				pages[n-1] = map[string][]align.Observation{}
			}
			pages[n-1][c.TaskKind] = append(pages[n-1][c.TaskKind], obs)
		}
	}
	for i, byKind := range pages {
		var cohorts []items.Page
		for _, kind := range []string{"page", "whole-paper"} {
			if obs := byKind[kind]; len(obs) > 0 {
				if r.Plan.Method == "" && !vote.ValidCount(len(obs)) {
					run.Unscored = append(run.Unscored, UnscoredPage{Number: i + 1, CallKind: kind, Observations: obs, Reason: "legacy count outside 1/3/5"})
					continue
				}
				p, err := items.Generate(run.RunID, i+1, obs)
				if err != nil {
					return Run{}, err
				}
				cohorts = append(cohorts, p)
			}
		}
		if len(cohorts) == 2 {
			for j := range cohorts {
				other := cohorts[1-j]
				cohorts[j].Comparison = &items.Comparison{CallKind: other.CallKind, Status: "LLM-Proposed", Groups: other.Groups}
			}
		}
		run.Pages = append(run.Pages, cohorts...)
	}
	return run, nil
}
