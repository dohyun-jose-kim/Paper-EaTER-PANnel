package items

import (
	"testing"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/result"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/align"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/vote"
)

func TestReviewObligations(t *testing.T) {
	for _, tc := range []struct {
		values         string
		want, minority int
	}{
		{"AAA", 0, 0}, {"AAB", 0, 1}, {"ABC", 1, 0}, {"AA?", 1, 0}, {"A?X", 3, 0}, {"A..", 0, 0},
	} {
		calls := []align.Observation{}
		for i, ch := range tc.values {
			id := string(rune('a' + i))
			obs := align.Observation{CallID: id, CallKind: "page", Status: vote.StatusUsable}
			switch ch {
			case '?':
				obs.Status = vote.StatusAbsent
			case 'X':
				obs.Status = vote.StatusInvalid
			case '.':
				obs.Status = vote.StatusRunning
			default:
				obs.Candidates = []result.Candidate{{ID: id, Kind: "heading", Text: string(ch)}}
			}
			calls = append(calls, obs)
		}
		p, err := Generate("run", 1, calls)
		if err != nil || len(p.Items) != tc.want || len(p.Groups[0].Minority) != tc.minority {
			t.Errorf("%s: %+v, %v", tc.values, p, err)
		}
	}
}
