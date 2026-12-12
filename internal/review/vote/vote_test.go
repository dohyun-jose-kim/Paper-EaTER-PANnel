package vote

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// cohort builds a cohort from a compact spec in original call order.
// Tokens: m = absent, x = invalid, r = running, u = execution_unknown;
// any other token is a usable candidate whose projection is the token.
func cohort(spec string) Cohort {
	toks := strings.Fields(spec)
	c := Cohort{RunID: "run-1", PlannedCalls: len(toks)}
	for i, tok := range toks {
		o := CallObservation{CallID: fmt.Sprintf("call-%d", i+1), Order: i + 1}
		switch tok {
		case "m":
			o.Status = StatusAbsent
		case "x":
			o.Status = StatusInvalid
		case "r":
			o.Status = StatusRunning
		case "u":
			o.Status = StatusExecutionUnknown
		default:
			o.Status = StatusUsable
			o.CandidateID = fmt.Sprintf("cand-%d", i+1)
			o.Projection = []byte(tok)
		}
		c.Calls = append(c.Calls, o)
	}
	return c
}

type want struct {
	outcome   Outcome
	basis     Basis
	reason    Reason
	callOrder int
	agreement Agreement
	failed    bool
	warnings  []Warning
}

func TestResolveOverride(t *testing.T) {
	ag := func(v, p int) Agreement { return Agreement{Votes: v, Planned: p} }
	cases := []struct {
		name     string
		spec     string
		explicit string
		want     want
	}{
		// Strict majority.
		{"A/A/B majority", "A A B", "", want{OutcomeSelected, BasisStrictMajority, "", 1, ag(2, 3), false, nil}},
		{"A/A/absent majority", "A A m", "", want{OutcomeSelected, BasisStrictMajority, "", 1, ag(2, 3), false,
			[]Warning{WarningMissingOutputs}}},
		{"B/A/A majority picks first A call", "B A A", "", want{OutcomeSelected, BasisStrictMajority, "", 2, ag(2, 3), false, nil}},
		{"planned 1 usable", "A", "", want{OutcomeSelected, BasisStrictMajority, "", 1, ag(1, 1), false, nil}},
		{"3/5 majority with running calls", "A A A r r", "", want{OutcomeSelected, BasisStrictMajority, "", 1, ag(3, 5), false,
			[]Warning{WarningNonTerminalCalls}}},

		// Confirmed 2/5 failure and its generalization (usable <= half).
		{"A/A/m/m/m failed, no auto-selection", "A A m m m", "", want{OutcomeRequiresUserDecision, "", ReasonFailedOutcome, 0, ag(2, 5), true,
			[]Warning{WarningFailedOutcome, WarningMissingOutputs}}},
		{"A/A/m/m/m human selects A, failure retained", "A A m m m", "cand-1", want{OutcomeSelected, BasisHumanSelection, "", 1, ag(2, 5), true,
			[]Warning{WarningFailedOutcome, WarningMissingOutputs}}},
		{"A/m/m/m/r failed regardless of running call", "A m m m r", "", want{OutcomeRequiresUserDecision, "", ReasonFailedOutcome, 0, ag(1, 5), true,
			[]Warning{WarningFailedOutcome, WarningMissingOutputs, WarningNonTerminalCalls}}},
		{"A/m/x failed", "A m x", "", want{OutcomeRequiresUserDecision, "", ReasonFailedOutcome, 0, ag(1, 3), true,
			[]Warning{WarningFailedOutcome, WarningMissingOutputs}}},

		// No usable candidate.
		{"all absent", "m m m", "", want{OutcomeRequiresUserDecision, "", ReasonNoUsableCandidate, 0, ag(0, 3), true,
			[]Warning{WarningFailedOutcome, WarningMissingOutputs}}},
		{"planned 1 absent", "m", "", want{OutcomeRequiresUserDecision, "", ReasonNoUsableCandidate, 0, ag(0, 1), true,
			[]Warning{WarningFailedOutcome, WarningMissingOutputs}}},

		// Query-1 and H-01 first-usable fallbacks.
		{"A/B/C query 1", "A B C", "", want{OutcomeSelected, BasisQuery1Fallback, "", 1, ag(1, 3), false,
			[]Warning{WarningArbitraryFallback}}},
		{"A/B/m/m/C query 1", "A B m m C", "", want{OutcomeSelected, BasisQuery1Fallback, "", 1, ag(1, 5), false,
			[]Warning{WarningMissingOutputs, WarningArbitraryFallback}}},
		{"m/A/B first usable", "m A B", "", want{OutcomeSelected, BasisFirstUsableFallback, "", 2, ag(1, 3), false,
			[]Warning{WarningMissingOutputs, WarningArbitraryFallback, WarningQuery1Unavailable}}},
		{"x/B/A first usable", "x B A", "", want{OutcomeSelected, BasisFirstUsableFallback, "", 2, ag(1, 3), false,
			[]Warning{WarningMissingOutputs, WarningArbitraryFallback, WarningQuery1Unavailable}}},
		{"m/A/B/C/D first usable", "m A B C D", "", want{OutcomeSelected, BasisFirstUsableFallback, "", 2, ag(1, 5), false,
			[]Warning{WarningMissingOutputs, WarningArbitraryFallback, WarningQuery1Unavailable}}},
		{"m/B/A/A/C first usable keeps group agreement", "m B A A C", "", want{OutcomeSelected, BasisFirstUsableFallback, "", 2, ag(1, 5), false,
			[]Warning{WarningMissingOutputs, WarningArbitraryFallback, WarningQuery1Unavailable}}},

		// Non-terminal calls (LLM-Proposed awaiting handling).
		{"A/A/B/C/r majority still reachable", "A A B C r", "", want{OutcomeRequiresUserDecision, "", ReasonAwaitingCalls, 0, ag(2, 5), false,
			[]Warning{WarningNonTerminalCalls}}},
		{"A/B/C/D/r majority impossible, query 1", "A B C D r", "", want{OutcomeSelected, BasisQuery1Fallback, "", 1, ag(1, 5), false,
			[]Warning{WarningNonTerminalCalls, WarningArbitraryFallback}}},
		{"r/A/B query 1 running", "r A B", "", want{OutcomeRequiresUserDecision, "", ReasonAwaitingCalls, 0, ag(1, 3), false,
			[]Warning{WarningNonTerminalCalls}}},
		{"u/A/B query 1 execution unknown", "u A B", "", want{OutcomeRequiresUserDecision, "", ReasonAwaitingCalls, 0, ag(1, 3), false,
			[]Warning{WarningNonTerminalCalls}}},
		{"A/r/r/m/m usable <= half but not determined", "A r r m m", "", want{OutcomeRequiresUserDecision, "", ReasonAwaitingCalls, 0, ag(1, 5), false,
			[]Warning{WarningMissingOutputs, WarningNonTerminalCalls}}},
		{"A/B/r/m/m failure depends on running call", "A B r m m", "", want{OutcomeRequiresUserDecision, "", ReasonAwaitingCalls, 0, ag(1, 5), false,
			[]Warning{WarningMissingOutputs, WarningNonTerminalCalls}}},

		// Human selection precedence.
		{"human selects minority B over majority", "A A B", "cand-3", want{OutcomeSelected, BasisHumanSelection, "", 3, ag(1, 3), false, nil}},
		{"human selects during awaiting state", "r A B", "cand-3", want{OutcomeSelected, BasisHumanSelection, "", 3, ag(1, 3), false,
			[]Warning{WarningNonTerminalCalls}}},
		{"human selects second member of a group", "A B A", "cand-3", want{OutcomeSelected, BasisHumanSelection, "", 3, ag(2, 3), false, nil}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var ex *ExplicitSelection
			if tc.explicit != "" {
				ex = &ExplicitSelection{CandidateID: tc.explicit}
			}
			r, err := ResolveOverride(cohort(tc.spec), ex, ExactProjection{})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			w := tc.want
			if r.Outcome != w.outcome || r.Basis != w.basis || r.Reason != w.reason {
				t.Fatalf("got outcome=%s basis=%s reason=%s; want %s/%s/%s", r.Outcome, r.Basis, r.Reason, w.outcome, w.basis, w.reason)
			}
			if r.CallOrder != w.callOrder {
				t.Errorf("call order = %d; want %d", r.CallOrder, w.callOrder)
			}
			if w.callOrder > 0 {
				if wantID := fmt.Sprintf("cand-%d", w.callOrder); r.CandidateID != wantID {
					t.Errorf("candidate = %s; want %s", r.CandidateID, wantID)
				}
			} else if r.CandidateID != "" || r.CallID != "" {
				t.Errorf("no selection expected, got candidate %q call %q", r.CandidateID, r.CallID)
			}
			if r.Agreement != w.agreement {
				t.Errorf("agreement = %d/%d; want %d/%d", r.Agreement.Votes, r.Agreement.Planned, w.agreement.Votes, w.agreement.Planned)
			}
			if r.Tally.Failed != w.failed {
				t.Errorf("failed = %v; want %v", r.Tally.Failed, w.failed)
			}
			wantWarnings := w.warnings
			if wantWarnings == nil {
				wantWarnings = []Warning{}
			}
			if !reflect.DeepEqual(r.Warnings, wantWarnings) {
				t.Errorf("warnings = %v; want %v", r.Warnings, wantWarnings)
			}
		})
	}
}

func TestAssessCountsAndGroups(t *testing.T) {
	tl, err := Assess(cohort("B A m x r"), ExactProjection{})
	if err != nil {
		t.Fatal(err)
	}
	if tl.Planned != 5 || tl.Usable != 2 || tl.Absent != 1 || tl.Invalid != 1 || tl.NonTerminal != 1 {
		t.Fatalf("counts = %+v", tl)
	}
	if len(tl.Groups) != 2 || tl.Groups[0].CallIDs[0] != "call-1" || tl.Groups[1].CallIDs[0] != "call-2" {
		t.Fatalf("groups not ordered by first original order: %+v", tl.Groups)
	}
	if !tl.Disagreement || tl.HasMajority() || tl.MissingOutputs() != 2 {
		t.Fatalf("flags = %+v", tl)
	}
	if tl.ProfileID != ExactProjectionID {
		t.Fatalf("profile ID = %q", tl.ProfileID)
	}
}

func TestMajorityStillDisagreement(t *testing.T) {
	// SR-04: normal review keeps a majority-with-disagreement item pending.
	tl, err := Assess(cohort("A A B"), ExactProjection{})
	if err != nil {
		t.Fatal(err)
	}
	if !tl.HasMajority() || !tl.Disagreement {
		t.Fatalf("want majority and disagreement, got %+v", tl)
	}
}

func TestExactProjectionNoNormalization(t *testing.T) {
	c := cohort("p q s")
	c.Calls[0].Projection = []byte("x = 1")
	c.Calls[1].Projection = []byte("x  = 1")
	c.Calls[2].Projection = []byte("x = 1\n")
	tl, err := Assess(c, ExactProjection{})
	if err != nil {
		t.Fatal(err)
	}
	if len(tl.Groups) != 3 || tl.HasMajority() {
		t.Fatalf("whitespace variants must stay distinct: %+v", tl.Groups)
	}
	// Precomposed vs combining form also stays distinct (no Unicode normalization).
	c.Calls[1].Projection = []byte("é")
	c.Calls[2].Projection = []byte("é")
	tl, _ = Assess(c, ExactProjection{})
	if len(tl.Groups) != 3 {
		t.Fatalf("Unicode forms must stay distinct: %+v", tl.Groups)
	}
}

func TestInputOrderIndependence(t *testing.T) {
	for _, spec := range []string{"m A B", "A B C", "A A m m m", "A A B C r", "m B A A C"} {
		c := cohort(spec)
		want, err := ResolveOverride(c, nil, ExactProjection{})
		if err != nil {
			t.Fatal(err)
		}
		rev := c
		rev.Calls = make([]CallObservation, len(c.Calls))
		for i, o := range c.Calls {
			rev.Calls[len(c.Calls)-1-i] = o
		}
		got, err := ResolveOverride(rev, nil, ExactProjection{})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: reversed input changed result\n got %+v\nwant %+v", spec, got, want)
		}
	}
}

func TestValidation(t *testing.T) {
	mutate := func(spec string, f func(*Cohort)) Cohort {
		c := cohort(spec)
		f(&c)
		return c
	}
	cases := []struct {
		name     string
		c        Cohort
		explicit *ExplicitSelection
	}{
		{"planned 2", cohort("A B"), nil},
		{"planned 0", Cohort{RunID: "run-1"}, nil},
		{"count mismatch", mutate("A B C", func(c *Cohort) { c.PlannedCalls = 5 }), nil},
		{"empty run ID", mutate("A", func(c *Cohort) { c.RunID = "" }), nil},
		{"duplicate order", mutate("A B C", func(c *Cohort) { c.Calls[2].Order = 1 }), nil},
		{"order out of range", mutate("A B C", func(c *Cohort) { c.Calls[2].Order = 4 }), nil},
		{"duplicate call ID", mutate("A B C", func(c *Cohort) { c.Calls[2].CallID = "call-1" }), nil},
		{"empty call ID", mutate("A B C", func(c *Cohort) { c.Calls[0].CallID = "" }), nil},
		{"unknown status", mutate("A B C", func(c *Cohort) { c.Calls[0].Status = "failed" }), nil},
		{"usable without candidate", mutate("A B C", func(c *Cohort) { c.Calls[0].CandidateID = "" }), nil},
		{"duplicate candidate", mutate("A B C", func(c *Cohort) { c.Calls[1].CandidateID = "cand-1" }), nil},
		{"absent with candidate", mutate("A m C", func(c *Cohort) { c.Calls[1].CandidateID = "cand-2" }), nil},
		{"explicit unknown candidate", cohort("A B C"), &ExplicitSelection{CandidateID: "cand-9"}},
		{"explicit non-usable call", cohort("A m C"), &ExplicitSelection{CandidateID: "cand-2"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ResolveOverride(tc.c, tc.explicit, ExactProjection{})
			if !errors.Is(err, ErrInvalidCohort) {
				t.Fatalf("want ErrInvalidCohort, got %v", err)
			}
		})
	}
	if _, err := Assess(cohort("A"), nil); err == nil {
		t.Fatal("nil profile must be rejected")
	}
}

func TestResolutionJSONRoundTrip(t *testing.T) {
	r, err := ResolveOverride(cohort("m A B"), nil, ExactProjection{})
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{`"outcome":"selected"`, `"basis":"first_usable_fallback"`,
		`"query1_unavailable"`, `"arbitrary_fallback"`, `"agreement":{"votes":1,"planned":3}`} {
		if !strings.Contains(string(b), s) {
			t.Errorf("JSON missing %s: %s", s, b)
		}
	}
	var back Resolution
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back, r) {
		t.Fatalf("round trip changed value\n got %+v\nwant %+v", back, r)
	}
}

func TestRejectCombinedMethods(t *testing.T) {
	for _, spec := range []string{"A A", "A A A"} {
		c := cohort(spec)
		for i := range c.Calls {
			c.Calls[i].CallKind = "page"
		}
		c.Calls[0].CallKind = "whole-paper"
		if !errors.Is(c.Validate(), ErrInvalidCohort) {
			t.Fatalf("accepted mixed cohort %q", spec)
		}
	}
}
