package vote

// Outcome states whether the override route selected a candidate.
type Outcome string

const (
	OutcomeSelected             Outcome = "selected"
	OutcomeRequiresUserDecision Outcome = "requires_user_decision"
)

// Basis is the selection basis recorded with a selected candidate.
type Basis string

const (
	BasisHumanSelection      Basis = "human_selection"
	BasisStrictMajority      Basis = "strict_majority"
	BasisQuery1Fallback      Basis = "query1_fallback"
	BasisFirstUsableFallback Basis = "first_usable_fallback"
)

// Reason explains why the override route did not select automatically.
type Reason string

const (
	// ReasonFailedOutcome: usable candidates are at most half of the planned
	// calls (Confirmed failure boundary). The user chooses.
	ReasonFailedOutcome Reason = "failed_outcome"
	// ReasonNoUsableCandidate: a failed outcome with no usable candidate.
	// The user decides how to handle the absence (SR-06).
	ReasonNoUsableCandidate Reason = "no_usable_candidate"
	// ReasonAwaitingCalls: non-terminal calls leave the outcome undetermined.
	// LLM-Proposed conservative handling.
	ReasonAwaitingCalls Reason = "awaiting_calls"
)

// Warning is a disclosure attached to a resolution.
type Warning string

const (
	// WarningArbitraryFallback: no strict majority; the choice is arbitrary,
	// not the best or a verified result.
	WarningArbitraryFallback Warning = "arbitrary_fallback"
	// WarningQuery1Unavailable: query 1 had no usable candidate (H-01).
	WarningQuery1Unavailable Warning = "query1_unavailable"
	// WarningMissingOutputs: terminal calls without a usable candidate exist.
	WarningMissingOutputs Warning = "missing_outputs"
	// WarningFailedOutcome: the cohort has an overall failed outcome. It stays
	// disclosed after an explicit human selection.
	WarningFailedOutcome Warning = "failed_outcome"
	// WarningNonTerminalCalls: some planned calls were not terminal.
	WarningNonTerminalCalls Warning = "non_terminal_calls"
)

// ExplicitSelection is the user's explicit choice of a usable candidate.
type ExplicitSelection struct {
	CandidateID string `json:"candidateId"`
}

// Resolution is the override-route result for one unselected or explicitly
// selected review item. It is a value; the caller records it as provenance.
type Resolution struct {
	Outcome     Outcome `json:"outcome"`
	Basis       Basis   `json:"basis,omitempty"`
	Reason      Reason  `json:"reason,omitempty"`
	CandidateID string  `json:"candidateId,omitempty"`
	CallID      string  `json:"callId,omitempty"`
	CallOrder   int     `json:"callOrder,omitempty"`
	// Agreement is the selected candidate's group agreement; for a required
	// user decision it is the top agreement.
	Agreement Agreement `json:"agreement"`
	Warnings  []Warning `json:"warnings"`
	Tally     Tally     `json:"tally"`
}

// ResolveOverride applies the accepted override order to one item:
// explicit human selection; strict majority; failure or undetermined state
// requires a user decision; query 1; first usable call in original order.
func ResolveOverride(c Cohort, explicit *ExplicitSelection, p Profile) (Resolution, error) {
	t, err := Assess(c, p)
	if err != nil {
		return Resolution{}, err
	}
	r := Resolution{Tally: t, Agreement: t.Top, Warnings: []Warning{}}
	if t.Failed {
		r.Warnings = append(r.Warnings, WarningFailedOutcome)
	}
	if t.MissingOutputs() > 0 {
		r.Warnings = append(r.Warnings, WarningMissingOutputs)
	}
	if t.NonTerminal > 0 {
		r.Warnings = append(r.Warnings, WarningNonTerminalCalls)
	}

	if explicit != nil {
		gi, pos, ok := findCandidate(t, explicit.CandidateID)
		if !ok {
			return Resolution{}, invalidf("explicit selection %q is not a usable candidate", explicit.CandidateID)
		}
		return r.selectFrom(BasisHumanSelection, t.Groups[gi], pos), nil
	}

	if t.HasMajority() {
		return r.selectFrom(BasisStrictMajority, t.Groups[t.MajorityGroup], 0), nil
	}

	if t.Failed {
		r.Outcome = OutcomeRequiresUserDecision
		r.Reason = ReasonFailedOutcome
		if t.Usable == 0 {
			r.Reason = ReasonNoUsableCandidate
		}
		return r, nil
	}

	query1 := sortedCalls(c)[0]
	if t.Undetermined || !query1.Status.Terminal() {
		r.Outcome = OutcomeRequiresUserDecision
		r.Reason = ReasonAwaitingCalls
		return r, nil
	}

	r.Warnings = append(r.Warnings, WarningArbitraryFallback)
	if query1.Status == StatusUsable {
		gi, pos, _ := findCandidate(t, query1.CandidateID)
		return r.selectFrom(BasisQuery1Fallback, t.Groups[gi], pos), nil
	}
	// H-01: Groups are ordered by first original call order, so the first
	// member of Groups[0] is the first usable call. Usable >= 1 here because
	// the cohort is neither failed nor undetermined.
	r.Warnings = append(r.Warnings, WarningQuery1Unavailable)
	return r.selectFrom(BasisFirstUsableFallback, t.Groups[0], 0), nil
}

func (r Resolution) selectFrom(b Basis, g Group, pos int) Resolution {
	r.Outcome = OutcomeSelected
	r.Basis = b
	r.CandidateID = g.CandidateIDs[pos]
	r.CallID = g.CallIDs[pos]
	r.CallOrder = g.Orders[pos]
	r.Agreement = Agreement{Votes: g.Votes, Planned: r.Tally.Planned}
	return r
}

func findCandidate(t Tally, candidateID string) (group, pos int, ok bool) {
	for gi, g := range t.Groups {
		for i, id := range g.CandidateIDs {
			if id == candidateID {
				return gi, i, true
			}
		}
	}
	return 0, 0, false
}
