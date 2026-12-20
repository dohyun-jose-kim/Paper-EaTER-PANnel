// Package completeness looks for omitted paper text in a converted Markdown
// document without a model. It compares the document with the PDF text layer.
// The findings are warnings for the user; they never reject a result
// (Confirmed 2026-12-20). The measures follow the completeness check in
// check_converted_markdown_against_pdf_without_llm.py, except that the text
// share ignores numbers: printed line numbers of preprints break up its
// word sequences.
package completeness

import (
	"fmt"
	"hash/maphash"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/source/poppler"
)

const (
	sequence = 8 // words per compared sequence
	// LLM-Proposed: on the stored runs of six papers, complete results have a
	// share of at least 0.70 and results with large omissions at most 0.32.
	minShare = 0.6
	// Figure and title pages of complete results can also have a low share, so
	// pages are named only when the whole document is below minShare.
	lowPage     = 0.3
	minPageText = 50 // sequences; pages with less text are not named
)

type Report struct {
	// TextShare is the share of the text layer's word sequences that the
	// Markdown contains. It is nil when the PDF has too little text to compare.
	TextShare         *float64
	LowPages          []int // only when TextShare is below the limit; empty when every page is low
	Placeholders      int   // notes that stand in for paper text
	References        int   // entries in section 08
	PrintedReferences int   // last reference number in the PDF; 0: not found
}

var (
	placeholder = regexp.MustCompile(`(?i)\[(?:[\w ]{0,20})?omitted[^\]]{0,40}\]|\[\s*(?:\.\.\.|…)\s*\]|omitted for brevity|^\s*(?:\.\.\.|…)\s*$`)
	section     = regexp.MustCompile(`^## (\d\d)\.`)
	inlineTag   = regexp.MustCompile(`(?i)</?(?:sup|sub|i|b|em|strong|br)\s*/?>`)
	entryNumber = regexp.MustCompile(`^(\d{1,3})\.$`)
	seed        = maphash.MakeSeed()
)

// Check compares the Markdown with the page layouts, given in page order.
func Check(pages []poppler.Layout, markdown string) Report {
	var r Report
	var body strings.Builder
	current, fenced := "", false
	for line := range strings.Lines(markdown) {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fenced = !fenced
			continue
		}
		if fenced {
			continue
		}
		body.WriteString(line)
		if m := section.FindStringSubmatch(line); m != nil {
			current = m[1]
			continue
		}
		if placeholder.MatchString(line) {
			r.Placeholders++
		}
		if current == "08" && strings.TrimSpace(line) != "" {
			r.References++
		}
	}
	have := sequences(words(inlineTag.ReplaceAllString(body.String(), "")))
	var all []string
	var low []int
	for i, p := range pages {
		w := words(p.Text())
		all = append(all, w...)
		if s := sequences(w); len(s) >= minPageText && share(s, have) < lowPage {
			low = append(low, i+1)
		}
	}
	if s := sequences(all); len(s) >= minPageText {
		v := share(s, have)
		r.TextShare = &v
		if v < minShare && len(low) < len(pages) {
			r.LowPages = low
		}
	}
	r.PrintedReferences = lastReference(pages)
	return r
}

// Warnings states each finding in one sentence for the user.
func (r Report) Warnings() []string {
	var out []string
	if r.TextShare == nil {
		out = append(out, "The PDF has too little readable text for a check of omitted text. Compare the result with the PDF yourself.")
	} else if *r.TextShare < minShare {
		s := fmt.Sprintf("Much of the paper text may be missing. Only %d%% of the PDF text was found in the result.", int(math.Floor(*r.TextShare*100)))
		if len(r.LowPages) > 0 {
			s += " Pages with little matching text: " + strings.Trim(strings.ReplaceAll(fmt.Sprint(r.LowPages), " ", ", "), "[]") + "."
		}
		out = append(out, s)
	}
	if r.References < r.PrintedReferences {
		out = append(out, fmt.Sprintf("References may be missing. The PDF numbers references up to %d; section 08 has %d.", r.PrintedReferences, r.References))
	}
	if r.Placeholders > 0 {
		out = append(out, fmt.Sprintf("The result may replace paper text with a note such as “[Text omitted.]” (%d found).", r.Placeholders))
	}
	return out
}

// PDF text layers print some letter pairs as one character.
var ligatures = strings.NewReplacer("ﬀ", "ff", "ﬁ", "fi", "ﬂ", "fl", "ﬃ", "ffi", "ﬄ", "ffl", "\u00ad", "", "*", "", "_", "", "`", "", `\`, "")

func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(ligatures.Replace(s)), func(r rune) bool { return !unicode.IsLetter(r) })
}

func sequences(w []string) map[uint64]bool {
	out := map[uint64]bool{}
	for i := 0; i+sequence <= len(w); i++ {
		out[maphash.String(seed, strings.Join(w[i:i+sequence], " "))] = true
	}
	return out
}

func share(want, have map[uint64]bool) float64 {
	n := 0
	for k := range want {
		if have[k] {
			n++
		}
	}
	return float64(n) / float64(len(want))
}

// lastReference returns the largest N such that at least 90% of 1..N occur as
// a word "N." after the first heading "References". Stray numbers, for example
// in tables, do not pass this rule.
func lastReference(pages []poppler.Layout) int {
	seen := map[int]bool{}
	started := false
	for _, p := range pages {
		for _, f := range p.Flows {
			for _, b := range f.Blocks {
				for _, l := range b.Lines {
					if !started {
						started = len(l.Words) == 1 && strings.EqualFold(l.Words[0].Text, "references")
						continue
					}
					for _, w := range l.Words {
						if m := entryNumber.FindStringSubmatch(w.Text); m != nil {
							n, _ := strconv.Atoi(m[1])
							seen[n] = true
						}
					}
				}
			}
		}
	}
	best, found := 0, 0
	for n := 1; n <= 999; n++ {
		if seen[n] {
			found++
			if float64(found) >= 0.9*float64(n) {
				best = n
			}
		}
	}
	return best
}
