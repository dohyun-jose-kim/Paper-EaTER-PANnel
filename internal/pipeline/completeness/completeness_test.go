package completeness

import (
	"fmt"
	"strings"
	"testing"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/source/poppler"
)

// page gives one layout line per text line.
func page(text string) poppler.Layout {
	var b poppler.Block
	for line := range strings.Lines(text) {
		var l poppler.Line
		for _, w := range strings.Fields(line) {
			l.Words = append(l.Words, poppler.Word{Text: w})
		}
		b.Lines = append(b.Lines, l)
	}
	return poppler.Layout{Flows: []poppler.Flow{{Blocks: []poppler.Block{b}}}}
}

// prose returns n distinct words.
func prose(name string, n int) string {
	var w []string
	for i := range n {
		w = append(w, name+string(rune('a'+i/26%26))+string(rune('a'+i%26)))
	}
	return strings.Join(w, " ")
}

func TestCheck(t *testing.T) {
	first, second := prose("one", 300), prose("two", 300)
	var refs strings.Builder
	for i := range 10 {
		fmt.Fprintf(&refs, "%d. Author %d\n", i+1, i+1)
	}
	// A printed line number between the words must not lower the share.
	numbered := strings.Replace(first, " onebc", " 34 onebc", 1)
	pages := []poppler.Layout{page(numbered), page(second + "\nReferences\n" + refs.String())}
	doc := func(body, references string) string {
		return "# T\n\n## 04. Main Text\n\n" + body + "\n\n## 08. References\n\n" + references + "\n## 09. Supplementary Materials\n\nNot a reference.\n"
	}
	tests := []struct {
		name, markdown string
		want           []string
	}{
		{"complete", doc(first+"\n\n"+second, refs.String()), nil},
		{"missing page", doc(second, refs.String()), []string{"Much of the paper text", "Pages with little matching text: 1."}},
		{"missing references", doc(first+"\n\n"+second, "1. Author 1\n"), []string{"up to 10; section 08 has 1."}},
		{"placeholder", doc(first+"\n\n"+second+"\n\n[Text omitted.]", refs.String()), []string{"(1 found)"}},
	}
	for _, tt := range tests {
		got := strings.Join(Check(pages, tt.markdown).Warnings(), "\n")
		if (got == "") != (tt.want == nil) {
			t.Errorf("%s: warnings %q", tt.name, got)
		}
		for _, w := range tt.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: %q not in %q", tt.name, w, got)
			}
		}
	}
	if w := Check([]poppler.Layout{{}}, "# T").Warnings(); len(w) != 1 || !strings.Contains(w[0], "too little readable text") {
		t.Errorf("no text layer: %q", w)
	}
}
