package vote

import (
	"errors"
	"sort"
)

// Group is a set of equivalent usable candidates under one Profile.
type Group struct {
	CandidateIDs []string `json:"candidateIds"` // in original call order
	CallIDs      []string `json:"callIds"`      // in original call order
	Orders       []int    `json:"orders"`
	Votes        int      `json:"votes"` // at most one vote per original call
}

// FirstOrder returns the earliest original call order in the group.
func (g Group) FirstOrder() int { return g.Orders[0] }

// Agreement is votes over the planned-call denominator, e.g. 2/5.
// Missing, invalid and non-terminal calls never reduce Planned.
type Agreement struct {
	Votes   int `json:"votes"`
	Planned int `json:"planned"`
}

// Tally is the assessment of one cohort for one review item.
type Tally struct {
	RunID       string `json:"runId"`
	ProfileID   string `json:"profileId"`
	Planned     int    `json:"planned"`
	Usable      int    `json:"usable"`
	Absent      int    `json:"absent"`
	Invalid     int    `json:"invalid"`
	NonTerminal int    `json:"nonTerminal"`
	// Groups are ordered by their first original call order.
	Groups []Group `json:"groups"`
	// Top is the largest group's agreement; zero votes when no candidate exists.
	Top Agreement `json:"top"`
	// MajorityGroup indexes Groups when a strict majority exists, else -1.
	// A strict majority means votes*2 > planned.
	MajorityGroup int `json:"majorityGroup"`
	// Disagreement is true when usable candidates form more than one group.
	// Normal review keeps such an item pending even with a majority (SR-04).
	Disagreement bool `json:"disagreement"`
	// Failed is the Confirmed overall failed outcome: usable candidates are at
	// most half of the planned calls, even if every non-terminal call later
	// produced a usable candidate.
	Failed bool `json:"failed"`
	// Undetermined is true when non-terminal calls can still change the
	// majority or failure outcome. Such calls are never relabeled as failed.
	// It does not cover a non-terminal query 1: ResolveOverride also returns
	// ReasonAwaitingCalls in that case, because the query-1 fallback cannot
	// be applied yet. Normal-review callers that read only the Tally must
	// check query 1's status themselves.
	Undetermined bool `json:"undetermined"`
}

// HasMajority reports whether a strict majority exists.
func (t Tally) HasMajority() bool { return t.MajorityGroup >= 0 }

// MissingOutputs counts terminal calls without a usable candidate.
func (t Tally) MissingOutputs() int { return t.Absent + t.Invalid }

// Assess validates the cohort and tallies it under the given profile.
// The order of c.Calls does not matter; only CallObservation.Order does.
func Assess(c Cohort, p Profile) (Tally, error) {
	if p == nil {
		return Tally{}, errors.New("vote: nil equivalence profile")
	}
	if err := c.Validate(); err != nil {
		return Tally{}, err
	}
	calls := sortedCalls(c)
	t := Tally{
		RunID:         c.RunID,
		ProfileID:     p.ID(),
		Planned:       c.PlannedCalls,
		Groups:        []Group{},
		Top:           Agreement{Planned: c.PlannedCalls},
		MajorityGroup: -1,
	}
	index := map[string]int{}
	for _, o := range calls {
		switch o.Status {
		case StatusUsable:
			t.Usable++
			k := p.Key(o)
			i, ok := index[k]
			if !ok {
				i = len(t.Groups)
				index[k] = i
				t.Groups = append(t.Groups, Group{})
			}
			g := &t.Groups[i]
			g.CandidateIDs = append(g.CandidateIDs, o.CandidateID)
			g.CallIDs = append(g.CallIDs, o.CallID)
			g.Orders = append(g.Orders, o.Order)
			g.Votes++
		case StatusAbsent:
			t.Absent++
		case StatusInvalid:
			t.Invalid++
		default:
			t.NonTerminal++
		}
	}
	for i, g := range t.Groups {
		if g.Votes > t.Top.Votes {
			t.Top.Votes = g.Votes
		}
		if g.Votes*2 > t.Planned {
			t.MajorityGroup = i
		}
	}
	t.Disagreement = len(t.Groups) > 1
	if !t.HasMajority() {
		t.Failed = (t.Usable+t.NonTerminal)*2 <= t.Planned
		t.Undetermined = !t.Failed && t.NonTerminal > 0 &&
			(t.Usable*2 <= t.Planned || (t.Top.Votes+t.NonTerminal)*2 > t.Planned)
	}
	return t, nil
}

func sortedCalls(c Cohort) []CallObservation {
	calls := make([]CallObservation, len(c.Calls))
	copy(calls, c.Calls)
	sort.Slice(calls, func(i, j int) bool { return calls[i].Order < calls[j].Order })
	return calls
}
