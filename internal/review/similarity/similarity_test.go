package similarity

import (
	"reflect"
	"strings"
	"testing"
)

func TestCompare(t *testing.T) {
	cases := []struct {
		a, b    string
		dist    int
		classes []string
	}{
		{"", "", 0, nil},
		{"abc", "abc", 0, nil},
		{"kitten", "sitting", 3, []string{"letter"}},
		{"x = 1", "x=1", 2, []string{"whitespace"}},
		{"α+β", "a+β", 1, []string{"letter", "math-symbol"}},
		{"e.g.", "e.g", 1, []string{"punctuation"}},
		{"10", "11", 1, []string{"digit"}},
		{"ﬁ", "fi", 2, []string{"letter"}}, // no normalization: the ligature differs
	}
	for _, c := range cases {
		r := Compare(c.a, c.b)
		if r.EditDistance != c.dist || !reflect.DeepEqual(r.DiffClasses, c.classes) {
			t.Errorf("%q vs %q: %+v", c.a, c.b, r)
		}
	}
}

func TestBandsAndShortElements(t *testing.T) {
	long := strings.Repeat("a", 999)
	if b := Classify(Compare(long+"b", long+"c"), InitialReviewThreshold); b != Different {
		// 1 edit in 1000 code points is 99.90%, above 99.80%.
		if b != NearMatch {
			t.Fatalf("band %s", b)
		}
	}
	if b := Classify(Compare(long+"b", long+"c"), InitialReviewThreshold); b != NearMatch {
		t.Fatalf("1/1000 should be near-match, got %s", b)
	}
	// A 20-character caption with one change is 95%: different.
	r := Compare("Figure 1: a caption.", "Figure 1: a caption,")
	if r.Similarity != 0.95 || Classify(r, InitialReviewThreshold) != Different {
		t.Fatalf("%+v", r)
	}
	if Classify(Compare("same", "same"), InitialReviewThreshold) != Exact {
		t.Fatal("exact")
	}
}
