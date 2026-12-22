package api

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/result"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/align"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/items"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/vote"
)

func TestPreviewElementDecisions(t *testing.T) {
	a := strings.Repeat("a", 500)
	const other = "independent reading"
	for _, tc := range []struct {
		name                        string
		values                      []string
		decisions                   map[string]ResponseRequest // keyed by item kind
		override                    bool
		basis, source, text, reason string
	}{
		{"selection wins over merged majority", []string{other, a, a + "b"}, map[string]ResponseRequest{"no-majority": {Kind: "select", Candidate: "0"}, "near-match": {Kind: "judgment", Judgment: "same"}}, false, "selected", "no-majority", other, ""},
		{"conflict survives override", []string{other, a, ""}, map[string]ResponseRequest{"no-majority": {Kind: "select", Candidate: "0"}, "coverage": {Kind: "acknowledge-absence"}}, true, "", "", "", "conflicting responses"},
		{"two of three", []string{other, a, a + "b"}, map[string]ResponseRequest{"near-match": {Kind: "judgment", Judgment: "same"}}, false, "majority-after-judgment", "near-match", a, ""},
		{"two of five", []string{other, a, a + "b", "fourth", "fifth"}, map[string]ResponseRequest{"near-match": {Kind: "judgment", Judgment: "same"}}, false, "", "", "", "awaiting user response"},
		{"two of five with override", []string{other, a, a + "b", "fourth", "fifth"}, map[string]ResponseRequest{"near-match": {Kind: "judgment", Judgment: "same"}}, true, "query1-fallback", "no-majority", other, ""},
		{"coverage and no majority", []string{other, a, ""}, nil, true, "query1-fallback", "no-majority", other, ""},
		{"coverage pending after merge", []string{a, a + "b", ""}, map[string]ResponseRequest{"near-match": {Kind: "judgment", Judgment: "same"}}, false, "", "", "", "awaiting user response"},
		{"coverage determines fallback", []string{a, a + "b", ""}, map[string]ResponseRequest{"near-match": {Kind: "judgment", Judgment: "same"}}, true, "majority-fallback", "coverage", a, ""},
		{"matching edit and selection", []string{other, a, ""}, map[string]ResponseRequest{"no-majority": {Kind: "select", Candidate: "0"}, "coverage": {Kind: "edit", Text: new(other)}}, true, "selected", "no-majority", other, ""},
		{"failed two of five under override", []string{a, a, "", "", ""}, nil, true, "", "", "", overrideReasons[vote.ReasonFailedOutcome]},
		{"no usable candidate under override", []string{"", "", ""}, nil, true, "", "", "", overrideReasons[vote.ReasonNoUsableCandidate]},
		{"missing query one under override", []string{"", a, other}, nil, true, "first-usable-fallback", "no-majority", a, ""},
		{"keep current wins over fallback", []string{other, a, ""}, map[string]ResponseRequest{"no-majority": {Kind: "approve-current"}}, true, "", "", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls []align.Observation
			for i, value := range tc.values {
				id := strconv.Itoa(i)
				call := align.Observation{CallID: id, CallKind: "page", Status: vote.StatusAbsent}
				if value != "" {
					call.Status = vote.StatusUsable
					call.Candidates = []result.Candidate{{ID: id, Order: 1, Kind: "paragraph", Text: value}}
				}
				calls = append(calls, call)
			}
			page, err := items.Generate("run", 1, calls)
			if err != nil {
				t.Fatal(err)
			}
			h := history{responses: map[string]ResponseRequest{}, requests: map[string]responseRecord{}}
			var ids []string
			var sourceID string
			for _, it := range page.Items {
				ids = append(ids, it.ID)
				if it.Kind == tc.source {
					sourceID = it.ID
				}
				if r, ok := tc.decisions[it.Kind]; ok {
					r.Item, r.RequestID, r.Run = it.ID, it.ID, "run"
					h.responses[it.ID] = r
					h.requests[it.ID] = responseRecord{Command: r, Pair: it.Pair}
				}
			}
			majoritySources := map[string]bool{}
			applyJudgments(&page, h, majoritySources)
			v := frozenPreview{PreviewRequest: PreviewRequest{Run: "run", Override: tc.override}}
			v.describePage(page, h.responses, majoritySources)
			if tc.reason == "" {
				if len(v.Unresolved) != 0 {
					t.Fatal(v.Unresolved)
				}
			} else if len(v.Unresolved) != 1 || v.Unresolved[0].Reason != tc.reason {
				t.Fatal(v.Unresolved)
			}
			if tc.basis == "" {
				if len(v.Changes) != 0 {
					t.Fatal(v.Changes)
				}
				return
			}
			if len(v.Changes) != 1 {
				t.Fatal(v.Changes)
			}
			c := v.Changes[0]
			if c.Basis != tc.basis || c.Item != sourceID || !slices.Equal(c.Items, ids) || c.Proposed == nil || *c.Proposed != tc.text {
				t.Fatal(c)
			}
			if c.Basis == "majority-after-judgment" && !slices.Contains(c.Warnings, "majority formed by your same judgment") {
				t.Fatal(c.Warnings)
			}
		})
	}
}

func TestTransitiveMajorityNamesDecidingJudgment(t *testing.T) {
	// Each adjacent pair differs by one character. The endpoints differ by two.
	base := strings.Repeat("a", 500)
	values := []string{base + "xx", base + "xy", base + "yy", "fourth", "fifth"}
	var calls []align.Observation
	for i, value := range values {
		id := strconv.Itoa(i)
		calls = append(calls, align.Observation{CallID: id, CallKind: "page", Status: vote.StatusUsable,
			Candidates: []result.Candidate{{ID: id, Order: 1, Kind: "paragraph", Text: value}}})
	}
	page, err := items.Generate("run", 1, calls)
	if err != nil {
		t.Fatal(err)
	}
	h := history{responses: map[string]ResponseRequest{}, requests: map[string]responseRecord{}}
	var deciding string
	for _, it := range page.Items {
		if it.Kind != "near-match" {
			continue
		}
		r := ResponseRequest{Item: it.ID, Run: "run", RequestID: it.ID, Kind: "judgment", Judgment: "same"}
		h.responses[it.ID] = r
		h.requests[it.ID] = responseRecord{Command: r, Pair: it.Pair, Ack: SavedResponse{Versions: Versions{ResponseVersion: len(h.responses)}}}
		deciding = it.ID
	}
	if len(h.responses) != 2 {
		t.Fatal(page.Items)
	}
	majoritySources := map[string]bool{}
	applyJudgments(&page, h, majoritySources)
	v := frozenPreview{PreviewRequest: PreviewRequest{Run: "run"}}
	v.describePage(page, h.responses, majoritySources)
	if len(v.Changes) != 1 {
		t.Fatal(v.PreviewContent)
	}
	c := v.Changes[0]
	if c.Item != deciding || c.Basis != "majority-after-judgment" || c.Proposed == nil || *c.Proposed != values[0] || len(c.Items) != 3 {
		t.Fatal(c)
	}
}

// Confirmed failure boundary and awaiting calls: no automatic fallback.
func TestOverrideNeedsUserDecision(t *testing.T) {
	a := strings.Repeat("a", 500)
	build := func(values []string) items.Page {
		var calls []align.Observation
		for i, value := range values {
			id := strconv.Itoa(i)
			call := align.Observation{CallID: id, CallKind: "page", Status: vote.StatusAbsent}
			switch value {
			case "?":
				call.Status = vote.StatusRunning
			case "":
			default:
				call.Status = vote.StatusUsable
				call.Candidates = []result.Candidate{{ID: id, Order: 1, Kind: "paragraph", Text: value}}
			}
			calls = append(calls, call)
		}
		page, err := items.Generate("run", 1, calls)
		if err != nil {
			t.Fatal(err)
		}
		return page
	}
	empty := history{responses: map[string]ResponseRequest{}, requests: map[string]responseRecord{}}

	// Query 1 is still running: the element waits, it does not fall back.
	page := build([]string{"?", a, ""})
	v := frozenPreview{PreviewRequest: PreviewRequest{Run: "run", Override: true}}
	applyJudgments(&page, empty, map[string]bool{})
	v.describePage(page, empty.responses, map[string]bool{})
	if len(v.Changes) != 0 || !slices.ContainsFunc(v.Unresolved, func(u Unresolved) bool { return u.Reason == overrideReasons[vote.ReasonAwaitingCalls] }) {
		t.Fatal(v.PreviewContent)
	}

	// An explicit selection in a failed cohort keeps the failure disclosure.
	page = build([]string{a, a, "", "", ""})
	h := history{responses: map[string]ResponseRequest{}, requests: map[string]responseRecord{}}
	for _, it := range page.Items {
		if it.Kind == "no-majority" {
			r := ResponseRequest{Item: it.ID, Run: "run", RequestID: it.ID, Kind: "select", Candidate: "0"}
			h.responses[it.ID], h.requests[it.ID] = r, responseRecord{Command: r}
		}
	}
	v = frozenPreview{PreviewRequest: PreviewRequest{Run: "run"}}
	v.describePage(page, h.responses, map[string]bool{})
	if len(v.Changes) != 1 || v.Changes[0].Basis != "selected" || !slices.Contains(v.Changes[0].Warnings, "failed cohort") {
		t.Fatal(v.PreviewContent)
	}
}
