// Package items derives unanswered review records from aligned observations.
package items

import (
	"fmt"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/align"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/vote"
)

type Item struct {
	ID, Kind string
	Order    int
	CallID   string      `json:",omitempty"`
	Pair     *align.Pair `json:",omitempty"`
}
type Group struct {
	Order    int
	Tally    vote.Tally
	Minority []vote.Group `json:",omitempty"`
	// Cohort is the aligned input of Tally, kept for vote.ResolveOverride.
	Cohort vote.Cohort `json:"-"`
}
type Page struct {
	CallKind     string
	Comparison   *Comparison `json:",omitempty"`
	Number       int
	Observations []align.Observation
	Groups       []Group
	Items        []Item
}

// Comparison discloses the other method’s independently calculated groups.
type Comparison struct {
	CallKind, Status string
	Groups           []Group
}

// LLM-Proposed: one coverage item per affected call/page; one disagreement
// per terminal ordinal lacking a majority and one item per distinct near pair.
func Generate(run string, n int, calls []align.Observation) (Page, error) {
	p := Page{Number: n, Observations: calls, Items: []Item{}}
	if len(calls) == 0 {
		return Page{}, fmt.Errorf("empty page cohort")
	}
	p.CallKind = calls[0].CallKind
	prefix := fmt.Sprintf("%s:p%d:%s", run, n, p.CallKind)
	missing := map[string]bool{}
	for _, s := range align.Page(run, calls) {
		t, err := vote.Assess(s.Cohort, vote.ExactProjection{})
		if err != nil {
			return Page{}, err
		}
		g := Group{Order: s.Order, Tally: t, Cohort: s.Cohort}
		if t.HasMajority() {
			for i, group := range t.Groups {
				if i != t.MajorityGroup {
					g.Minority = append(g.Minority, group)
				}
			}
		} else if t.NonTerminal == 0 {
			p.Items = append(p.Items, Item{ID: fmt.Sprintf("%s:e%d:no-majority", prefix, s.Order), Kind: "no-majority", Order: s.Order})
		}
		p.Groups = append(p.Groups, g)
		for _, pair := range s.Near {
			p.Items = append(p.Items, Item{ID: fmt.Sprintf("%s:near:%s:%s", prefix, pair.A, pair.B), Kind: "near-match", Order: s.Order, Pair: &pair})
		}
		for _, o := range s.Cohort.Calls {
			if (o.Status == vote.StatusAbsent || o.Status == vote.StatusInvalid) && !missing[o.CallID] {
				missing[o.CallID] = true
				p.Items = append(p.Items, Item{ID: prefix + ":coverage:" + o.CallID, Kind: "coverage", Order: s.Order, CallID: o.CallID})
			}
		}
	}
	return p, nil
}
