// Package align projects one approved run's page observations onto reading-order slots.
package align

import (
	"encoding/json"
	"slices"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/result"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/similarity"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/vote"
)

type Observation struct {
	CallID, CallKind, Outcome string
	Status                    vote.CallStatus
	Candidates                []result.Candidate
}
type Pair struct {
	A, B       string
	Metric     string
	Threshold  float64
	Comparison similarity.Result
}
type Slot struct {
	Order  int
	Cohort vote.Cohort
	Near   []Pair
}

// LLM-Proposed: align equal ordinals, partition by kind, compare one representative
// per distinct text. H-01 preserves every code point in the projection.
func Page(run string, calls []Observation) []Slot {
	size := 1 // Retain a coverage tally even when every call has no elements.
	for _, c := range calls {
		size = max(size, len(c.Candidates))
	}
	slots := make([]Slot, size)
	for i := range slots {
		s := &slots[i]
		s.Order = i + 1
		s.Cohort = vote.Cohort{RunID: run, PlannedCalls: len(calls)}
		var representatives []result.Candidate
		for j, c := range calls {
			o := vote.CallObservation{CallID: c.CallID, CallKind: c.CallKind, Order: j + 1, Status: c.Status}
			if o.Status == vote.StatusUsable && i >= len(c.Candidates) {
				o.Status = vote.StatusAbsent
			}
			if o.Status == vote.StatusUsable {
				e := c.Candidates[i]
				o.CandidateID = e.ID
				o.Projection, _ = json.Marshal([2]string{e.Kind, e.Text})
				if !slices.ContainsFunc(representatives, func(r result.Candidate) bool { return r.Kind == e.Kind && r.Text == e.Text }) {
					s.Near = append(s.Near, nearPairs(representatives, e)...)
					representatives = append(representatives, e)
				}
			}
			s.Cohort.Calls = append(s.Cohort.Calls, o)
		}
	}
	return slots
}

func nearPairs(representatives []result.Candidate, e result.Candidate) []Pair {
	var pairs []Pair
	for _, r := range representatives {
		if r.Kind != e.Kind {
			continue
		}
		score := similarity.Compare(r.Text, e.Text)
		if similarity.Classify(score, similarity.InitialReviewThreshold) == similarity.NearMatch {
			pairs = append(pairs, Pair{r.ID, e.ID, similarity.Metric, similarity.InitialReviewThreshold, score})
		}
	}
	return pairs
}
