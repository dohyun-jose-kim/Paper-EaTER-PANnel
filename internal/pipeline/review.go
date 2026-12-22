// Package pipeline assembles a read-only paper review snapshot.
package pipeline

import (
	"context"
	"crypto/sha256"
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
	// Documents holds one entry per Markdown call. Such calls have no Pages.
	Documents []Document `json:",omitempty"`
}

// Document is the result of one Markdown call. Text is set only when Status is
// usable; Reason explains an invalid document.
type Document struct {
	CallID string
	Status vote.CallStatus
	Text   string `json:",omitempty"`
	Digest string `json:",omitempty"` // SHA-256 of Text
	Reason string `json:",omitempty"`
	// Warnings are possible omissions found without a model. They never
	// change Status or block an approval.
	Warnings []string `json:",omitempty"`
	// Evidence locates the page layouts that the check for omissions reads.
	Evidence []scheduler.PageInput `json:"-"`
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
	return ReviewResults(paper, runs)
}

// ReviewResults projects results that the caller has already read.
func ReviewResults(paper string, runs []scheduler.RunResults) (Snapshot, error) {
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
			if c.Markdown() {
				o.Status = vote.StatusUsable
				break
			}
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
		if c.Markdown() {
			run.Pages = []items.Page{} // an empty list, not null, for JSON readers
			d := document(c.ID, o.Status, cr.Payload)
			d.Evidence = c.Evidence
			run.Documents = append(run.Documents, d)
			continue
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

// document checks the retained Markdown again, so its text is shown only when
// it follows the protocol and an invalid answer names its first problem.
func document(id string, status vote.CallStatus, text string) Document {
	d := Document{CallID: id, Status: status}
	if status != vote.StatusUsable && status != vote.StatusInvalid {
		return d
	}
	if err := result.Markdown(text); err != nil {
		d.Status, d.Reason = vote.StatusInvalid, err.Error()
	} else if status == vote.StatusInvalid {
		d.Reason = "the answer was recorded as invalid when the call finished"
	} else {
		d.Text, d.Digest = text, fmt.Sprintf("%x", sha256.Sum256([]byte(text)))
	}
	return d
}
