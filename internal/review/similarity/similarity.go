// Package similarity computes the H-01 near-match measure between two exact
// value projections: 1 - editDistance/maxLength over Unicode code points,
// with no whitespace, Unicode or notation normalization (LLM-Confirmed,
// design-status 2026-12-12). It also classifies the differing code points.
// A near-match never merges votes by itself; only a user "same" judgment
// does.
package similarity

import (
	"sort"
	"unicode"
)

// Metric is the versioned metric identifier stored with each judgment.
const Metric = "codepoint-levenshtein/v1"

// InitialReviewThreshold is the Confirmed initial lower bound for asking the
// user (99.80%).
const InitialReviewThreshold = 0.998

// Result describes one comparison.
type Result struct {
	Similarity   float64  `json:"similarity"`
	EditDistance int      `json:"editDistance"`
	LenA         int      `json:"lenA"`
	LenB         int      `json:"lenB"`
	DiffClasses  []string `json:"diffClasses"`
}

// Band is the H-01 decision band of a comparison.
type Band string

const (
	Exact     Band = "exact"      // same vote automatically
	NearMatch Band = "near-match" // ask the user each time
	Different Band = "different"
)

// Classify returns the band for a similarity and threshold.
func Classify(r Result, threshold float64) Band {
	switch {
	case r.EditDistance == 0:
		return Exact
	case r.Similarity >= threshold:
		return NearMatch
	default:
		return Different
	}
}

// Compare computes the measure for a and b.
func Compare(a, b string) Result {
	ra, rb := []rune(a), []rune(b)
	d, ops := levenshtein(ra, rb)
	n := max(len(ra), len(rb))
	r := Result{EditDistance: d, LenA: len(ra), LenB: len(rb), Similarity: 1}
	if n > 0 {
		r.Similarity = 1 - float64(d)/float64(n)
	}
	set := map[string]bool{}
	for _, c := range ops {
		set[class(c)] = true
	}
	for k := range set {
		r.DiffClasses = append(r.DiffClasses, k)
	}
	sort.Strings(r.DiffClasses)
	return r
}

// class names the category of a differing code point.
func class(r rune) string {
	switch {
	case unicode.IsSpace(r):
		return "whitespace"
	case unicode.IsDigit(r):
		return "digit"
	case unicode.Is(unicode.Sm, r) || unicode.In(r, unicode.Greek):
		return "math-symbol"
	case unicode.IsPunct(r) || unicode.IsSymbol(r):
		return "punctuation"
	case unicode.IsLetter(r):
		return "letter"
	default:
		return "other"
	}
}

// levenshtein returns the distance and the code points involved in a
// minimal edit script (both sides of substitutions, inserted and deleted
// code points). Memory is O(len(a)*len(b)) for the traceback; inputs here
// are single review elements.
func levenshtein(a, b []rune) (int, []rune) {
	n, m := len(a), len(b)
	dp := make([][]int32, n+1)
	for i := range dp {
		dp[i] = make([]int32, m+1)
		dp[i][0] = int32(i)
	}
	for j := 0; j <= m; j++ {
		dp[0][j] = int32(j)
	}
	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			c := dp[i-1][j-1]
			if a[i-1] != b[j-1] {
				c++
			}
			dp[i][j] = min(c, dp[i-1][j]+1, dp[i][j-1]+1)
		}
	}
	var ops []rune
	i, j := n, m
	for i > 0 || j > 0 {
		switch {
		case i > 0 && j > 0 && a[i-1] == b[j-1] && dp[i][j] == dp[i-1][j-1]:
			i, j = i-1, j-1
		case i > 0 && j > 0 && dp[i][j] == dp[i-1][j-1]+1:
			ops = append(ops, a[i-1], b[j-1])
			i, j = i-1, j-1
		case i > 0 && dp[i][j] == dp[i-1][j]+1:
			ops = append(ops, a[i-1])
			i--
		default:
			ops = append(ops, b[j-1])
			j--
		}
	}
	return int(dp[n][m]), ops
}
