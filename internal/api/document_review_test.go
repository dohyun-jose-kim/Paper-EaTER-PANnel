package api

import (
	"encoding/json"
	"maps"
	"strings"
	"testing"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/vote"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
)

// TestDocumentReview: a Markdown result waits for one Yes on exactly its call
// and text. A newer run replaces it, and an invalid result has no review item.
func TestDocumentReview(t *testing.T) {
	h := testLoop(t, nil)
	paper := strings.Repeat("a", 64)
	run := func(id, text string) pipeline.Run {
		d := pipeline.Document{CallID: id + "-call", Status: vote.StatusInvalid, Reason: "missing section"}
		if text != "" {
			d = pipeline.Document{CallID: id + "-call", Status: vote.StatusUsable, Text: text, Digest: paperfs.Digest([]byte(text))}
		}
		return pipeline.Run{RunID: id, Documents: []pipeline.Document{d}}
	}
	check := func(runs []pipeline.Run, states map[string]string, waiting map[string]bool) {
		t.Helper()
		saved, err := h.s.history(paper)
		if err != nil {
			t.Fatal(err)
		}
		snap := applyHistory(pipeline.Snapshot{Paper: paper, Runs: runs}, saved, nil)
		if !maps.Equal(snap.ItemStates, states) || !maps.Equal(waitingCalls(snap), waiting) {
			t.Fatal(snap.ItemStates, waitingCalls(snap))
		}
	}
	decide := func(r pipeline.Run, decision string) {
		t.Helper()
		v := frozenPreview{PreviewRequest: PreviewRequest{Paper: paper, Run: r.RunID}, Scope: r}
		if err := v.describeDocument(r.Documents, true); err != nil {
			t.Fatal(err)
		}
		if b, _ := json.Marshal(v); strings.Contains(string(b), r.Documents[0].Text) || r.Documents[0].Text == "" {
			t.Fatal("stored preview repeats the Markdown text")
		}
		if err := h.s.appendRecord(paper, "changeset", ChangeDecision{ConfirmRequest: ConfirmRequest{PreviewRef{PreviewID: r.RunID + decision}, decision}, PreviewContent: &v.PreviewContent}); err != nil {
			t.Fatal(err)
		}
	}

	first, second, broken := run("first", "# First"), run("second", "# Second"), run("broken", "")
	check([]pipeline.Run{first}, map[string]string{"first-call": "unresolved"}, map[string]bool{"first-call": true})
	check([]pipeline.Run{first, second}, map[string]string{"second-call": "unresolved"}, map[string]bool{"first-call": false, "second-call": true})
	decide(first, "no")
	check([]pipeline.Run{first}, map[string]string{"first-call": "unresolved"}, map[string]bool{"first-call": true})
	decide(first, "yes")
	check([]pipeline.Run{first}, map[string]string{"first-call": "resolved"}, map[string]bool{"first-call": false})
	check([]pipeline.Run{run("first", "# Other text")}, map[string]string{"first-call": "unresolved"}, map[string]bool{"first-call": true})
	check([]pipeline.Run{first, second}, map[string]string{"first-call": "resolved", "second-call": "unresolved"}, map[string]bool{"first-call": false, "second-call": true})
	check([]pipeline.Run{first, broken}, map[string]string{"first-call": "resolved"}, map[string]bool{"first-call": false, "broken-call": false})

	for name, tc := range map[string]struct {
		run      pipeline.Run
		override bool
		latest   bool
	}{"no usable result": {broken, false, true}, "replaced": {second, false, false}, "override": {second, true, true}} {
		v := frozenPreview{PreviewRequest: PreviewRequest{Paper: paper, Override: tc.override}}
		if err := v.describeDocument(tc.run.Documents, tc.latest); err == nil || v.Document != nil {
			t.Fatal(name, "accepted")
		}
	}
}
