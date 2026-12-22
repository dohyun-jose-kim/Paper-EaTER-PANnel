package api

import (
	"cmp"
	"slices"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/items"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/vote"
)

// Merge only exact groups connected by explicit same judgments in this cohort.
func applyJudgments(pg *items.Page, h history, majoritySources map[string]bool) {
	// Replay in response order so the preview can name the judgment that
	// first crossed the majority threshold, even for transitive merges.
	var judgments []responseRecord
	for _, response := range h.responses {
		if response.Judgment == "same" {
			judgments = append(judgments, h.requests[response.RequestID])
		}
	}
	slices.SortFunc(judgments, func(a, b responseRecord) int {
		return cmp.Compare(a.Ack.ResponseVersion, b.Ack.ResponseVersion)
	})
	for i := range pg.Groups {
		g := &pg.Groups[i]
		t := &g.Tally
		// Candidate IDs include their call, page and ordinal. A prior judgment
		// still binds the pair if a late exact majority removes its prompt.
		for _, rec := range judgments {
			if rec.Command.Run != t.RunID {
				continue
			}
			pair := rec.Pair
			if pair == nil {
				continue
			}
			a := slices.IndexFunc(t.Groups, func(g vote.Group) bool { return slices.Contains(g.CandidateIDs, pair.A) })
			b := slices.IndexFunc(t.Groups, func(g vote.Group) bool { return slices.Contains(g.CandidateIDs, pair.B) })
			if a < 0 || b < 0 || a == b {
				continue
			}
			if a > b {
				a, b = b, a
			}
			left, right := t.Groups[a], t.Groups[b]
			merged := vote.Group{Votes: left.Votes + right.Votes}
			if majoritySources != nil && left.Votes*2 <= t.Planned && right.Votes*2 <= t.Planned && merged.Votes*2 > t.Planned {
				majoritySources[rec.Command.Item] = true
			}
			for order := 1; order <= t.Planned; order++ {
				for _, v := range []vote.Group{left, right} {
					if j := slices.Index(v.Orders, order); j >= 0 {
						merged.Orders = append(merged.Orders, order)
						merged.CandidateIDs = append(merged.CandidateIDs, v.CandidateIDs[j])
						merged.CallIDs = append(merged.CallIDs, v.CallIDs[j])
					}
				}
			}
			t.Groups[a] = merged
			t.Groups = slices.Delete(t.Groups, b, b+1)
			t.ProfileID = "human-same/v1"
		}
		if t.ProfileID != "human-same/v1" {
			continue
		}
		t.MajorityGroup = -1
		t.Disagreement = len(t.Groups) > 1
		t.Top.Votes = 0
		g.Minority = nil
		for j, v := range t.Groups {
			t.Top.Votes = max(t.Top.Votes, v.Votes)
			if v.Votes*2 > t.Planned {
				t.MajorityGroup = j
			}
		}
		if t.HasMajority() {
			t.Undetermined = false
			for j, v := range t.Groups {
				if j != t.MajorityGroup {
					g.Minority = append(g.Minority, v)
				}
			}
			if majoritySources == nil {
				pg.Items = slices.DeleteFunc(pg.Items, func(it items.Item) bool { return it.Order == g.Order && it.Kind == "no-majority" })
			}
		}
	}
}
