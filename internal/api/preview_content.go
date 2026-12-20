package api

import (
	"fmt"
	"slices"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/items"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/vote"
)

// describeDocument proposes the whole Markdown result of the paper's latest run.
// The stored scope keeps the text digest only.
func (v *frozenPreview) describeDocument(documents []pipeline.Document, latest bool) error {
	v.Scope.Documents = slices.Clone(documents)
	for i := range v.Scope.Documents {
		v.Scope.Documents[i].Text = ""
	}
	if v.Override {
		return invalid("override does not apply to a Markdown result")
	}
	if !latest {
		return commandError{409, Conflict{Error: "a newer run replaced this Markdown result", Latest: reviewRef(v.Paper)}}
	}
	i := slices.IndexFunc(documents, func(d pipeline.Document) bool { return d.Status == vote.StatusUsable })
	if i < 0 {
		return invalid("this run has no usable Markdown result")
	}
	v.Document = &DocumentChange{documents[i].CallID, documents[i].Digest}
	return nil
}

func (v *frozenPreview) describePage(pg items.Page, responses map[string]ResponseRequest, majoritySources map[string]bool) {
	textByID := map[string]*string{}
	for _, o := range pg.Observations {
		for _, candidate := range o.Candidates {
			textByID[candidate.ID] = &candidate.Text
		}
		if !o.Status.Terminal() {
			v.Unresolved = append(v.Unresolved, Unresolved{o.CallID, pg.Number, "awaiting call result"})
		}
	}
	byOrder := map[int][]items.Item{}
	for _, it := range pg.Items {
		byOrder[it.Order] = append(byOrder[it.Order], it)
	}
	for _, g := range pg.Groups {
		obligations := byOrder[g.Order]
		// A late call may retire a prompt after the user answered it.
		id := fmt.Sprintf("%s:p%d:%s:e%d:no-majority", v.Run, pg.Number, pg.CallKind, g.Order)
		if _, answered := responses[id]; answered && !slices.ContainsFunc(obligations, func(it items.Item) bool { return it.ID == id }) {
			obligations = append(obligations, items.Item{ID: id, Kind: "no-majority", Order: g.Order})
		}
		if len(obligations) > 0 {
			v.describeElement(pg, g, obligations, responses, textByID, majoritySources)
		}
	}
}

func (v *frozenPreview) describeElement(pg items.Page, g items.Group, obligations []items.Item, responses map[string]ResponseRequest, textByID map[string]*string, majoritySources map[string]bool) {
	t := g.Tally
	change := Change{Run: v.Run, Page: pg.Number, CallKind: pg.CallKind}
	var pending, pendingReview, leftOpen, same items.Item
	unresolved := func(it items.Item, reason string) {
		v.Unresolved = append(v.Unresolved, Unresolved{it.ID, pg.Number, reason})
		if t.Failed {
			v.Warnings = append(v.Warnings, it.ID+": failed cohort")
		}
	}
	warn := func(message string) {
		change.Warnings = append(change.Warnings, message)
		v.Warnings = append(v.Warnings, change.Item+": "+message)
	}
	for _, it := range obligations {
		change.Items = append(change.Items, it.ID)
		r, answered := responses[it.ID]
		if !answered {
			if it.Kind == "no-majority" && t.HasMajority() {
				continue
			}
			if it.Kind != "no-majority" && pendingReview.ID == "" {
				pendingReview = it
			}
			if pending.ID == "" {
				pending = it
			}
			continue
		}
		var proposed *string
		var basis string
		switch r.Kind {
		case "select":
			proposed = textByID[r.Candidate]
			if proposed == nil {
				unresolved(it, "selected candidate unavailable")
				return
			}
			basis = "selected"
		case "edit":
			proposed, basis = r.Text, "edited"
		case "acknowledge-absence":
			basis = "absence-acknowledged"
		case "approve-current":
			basis = "approve-current"
		case "judgment":
			if r.Judgment == "same" && (same.ID == "" || majoritySources[it.ID]) {
				same = it
			}
			if r.Judgment == "unsure" {
				leftOpen = it
			}
			continue
		default:
			leftOpen = it
			continue
		}
		if change.Item != "" {
			if !sameProposal(change, basis, proposed) {
				unresolved(it, "conflicting responses")
				return
			}
			continue
		}
		change.Item, change.Kind, change.Basis, change.Proposed = it.ID, it.Kind, basis, proposed
	}

	if change.Item != "" {
		pending = pendingReview
	} else if same.ID != "" && !t.HasMajority() && pending.ID == "" {
		pending = same
	}
	if leftOpen.ID != "" {
		unresolved(leftOpen, "user left item unresolved")
	} else if pending.ID != "" && !v.Override {
		unresolved(pending, "awaiting user response")
	}
	switch {
	case change.Item != "":
		// Keep the explicit content decision.
	case leftOpen.ID != "" && pending.ID == "", pending.ID != "" && !v.Override:
		return
	case same.ID != "" && pending.ID == "":
		change.Item, change.Kind = same.ID, same.Kind
		change.Basis = "majority-after-judgment"
		change.Proposed = textByID[t.Groups[t.MajorityGroup].CandidateIDs[0]]
		warn("majority formed by your same judgment")
	case pending.ID != "":
		change.Item, change.Kind = pending.ID, pending.Kind
		// The Confirmed override order lives in the vote package: strict
		// majority; failed or undetermined cohorts need a user decision;
		// query 1; first usable call. Same judgments enter as equivalence.
		r, err := vote.ResolveOverride(g.Cohort, nil, judgedProfile(t))
		if err != nil {
			unresolved(pending, "cannot resolve override: "+err.Error())
			return
		}
		if r.Outcome != vote.OutcomeSelected {
			unresolved(pending, overrideReasons[r.Reason])
			return
		}
		change.Basis = overrideBases[r.Basis]
		change.Proposed = textByID[r.CandidateID]
		if r.Basis == vote.BasisStrictMajority {
			warn("selected by majority agreement")
		}
		if slices.Contains(r.Warnings, vote.WarningQuery1Unavailable) {
			warn("query 1 unavailable; selected first usable candidate in original call order")
		}
		if slices.Contains(r.Warnings, vote.WarningArbitraryFallback) {
			warn("arbitrary fallback, not a verified result")
		}
	default:
		return
	}
	if t.Failed {
		warn("failed cohort")
	}
	if change.Basis != "approve-current" {
		v.Changes = append(v.Changes, change)
	}
}

var overrideBases = map[vote.Basis]string{
	vote.BasisStrictMajority:      "majority-fallback",
	vote.BasisQuery1Fallback:      "query1-fallback",
	vote.BasisFirstUsableFallback: "first-usable-fallback",
}

var overrideReasons = map[vote.Reason]string{
	vote.ReasonFailedOutcome:     "failed cohort: usable outputs are at most half of planned calls; choose a candidate, edit or acknowledge absence",
	vote.ReasonNoUsableCandidate: "no usable candidate",
	vote.ReasonAwaitingCalls:     "awaiting call results",
}

// judgedProfile keys each candidate by its group in the judged tally, so
// candidates the user judged the same share one vote. Exact groups that no
// judgment joined keep their own key.
type judgedProfile vote.Tally

func (p judgedProfile) ID() string {
	if p.ProfileID != "" {
		return p.ProfileID
	}
	return vote.ExactProjectionID
}

func (p judgedProfile) Key(o vote.CallObservation) string {
	for i, g := range p.Groups {
		if slices.Contains(g.CandidateIDs, o.CandidateID) {
			return fmt.Sprint("group-", i)
		}
	}
	return "exact:" + string(o.Projection)
}

// Text selections and edits agree when they propose identical content. Keeping
// the current value and acknowledging absence are distinct decisions.
func sameProposal(change Change, basis string, proposed *string) bool {
	if change.Proposed == nil || proposed == nil {
		return change.Proposed == proposed && change.Basis == basis
	}
	return *change.Proposed == *proposed
}
