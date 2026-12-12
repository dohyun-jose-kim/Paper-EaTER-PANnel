package align

import (
	"strings"
	"testing"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/result"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/review/vote"
)

func TestStructureBeforeContent(t *testing.T) {
	a := strings.Repeat("x", 500)
	input := []Observation{}
	for i, kind := range []string{"paragraph", "paragraph", "paragraph", "heading", "paragraph"} {
		text := a
		if i == 2 || i == 3 {
			text += "!"
		}
		id := string(rune('a' + i))
		input = append(input, Observation{CallID: id, Status: vote.StatusUsable, Candidates: []result.Candidate{{Kind: kind, Text: text, ID: id}}})
	}
	s := Page("run", input)[0]
	tally, err := vote.Assess(s.Cohort, vote.ExactProjection{})
	if err != nil || len(tally.Groups) != 3 || tally.Top.Votes != 3 || len(s.Near) != 1 || s.Near[0].A != "a" || s.Near[0].B != "c" {
		t.Fatalf("groups %+v, pairs %+v, error %v", tally, s.Near, err)
	}
}
