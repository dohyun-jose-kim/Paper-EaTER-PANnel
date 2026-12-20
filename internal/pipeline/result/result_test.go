package result

import (
	"strings"
	"testing"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
)

func TestStrictPage(t *testing.T) {
	c := scheduler.Call{TaskKind: "page", TaskRef: "2"}
	for _, bad := range []string{`{}`, `{"Elements":[]}`, `{"elements":null}`, `{"elements":[],"elements":[]}`, `{"elements":[{"type":"invented","text":"x"}]}`, `{"elements":[{"type":"table"}]}`, `{"elements":[]} {}`} {
		if got, err := Parse(c, []byte(bad)); err == nil || got != nil {
			t.Errorf("admitted %s", bad)
		}
	}
}
func TestWholeAtomicValidation(t *testing.T) {
	c := scheduler.Call{ID: "x", TaskKind: "whole-paper", Evidence: []scheduler.PageInput{{Page: 1}, {Page: 2}}}
	prefix := `{"title":"a","sections":[],"page_count":2,"numbered_equation_count":0,"figure_count":0,"table_count":0,"pages":[{"page":2,"elements":[{"type":"heading","text":"b"}]},`
	for _, rest := range []string{`{"page":0,"elements":[]}`, `{"page":3,"elements":[]}`, `{"page":2,"elements":[]}`, `{"page":1,"elements":[{"type":"other","text":null}]}`} {
		if got, err := Parse(c, []byte(prefix+rest+"]}")); err == nil || got != nil {
			t.Errorf("partially admitted %s", rest)
		}
	}
	got, err := Parse(c, []byte(prefix+`{"page":1,"elements":[]}]}`))
	if err != nil || len(got[1]) != 0 || len(got[2]) != 1 || got[2][0].Page != 2 {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestMarkdownSkeleton(t *testing.T) {
	valid := "# Title\n\n" + strings.Join(sections, "\n\ntext\n\n") + "\n\ntext\n"
	in04 := func(s string) string { return strings.Replace(valid, "\n## 05.", "\n"+s+"\n\n## 05.", 1) }
	for _, tc := range []struct{ name, text, want string }{
		{"valid", valid, ""},
		{"line endings", strings.ReplaceAll(valid, "\n", "\r\n"), ""},
		{"original headings", in04("### Results\n\n#### Detail"), ""},
		{"headings in a code fence", in04("```sh\n# comment\n## 08. References\n```"), ""},
		{"headings in a longer fence", in04("~~~~\n~~~\n# comment\n~~~~"), ""},
		{"empty", " \n", "empty"},
		{"refusal", "I cannot do this.", "title is missing"},
		{"missing title", strings.TrimPrefix(valid, "# Title\n"), "title is missing"},
		{"second title", in04("# Other"), "second title"},
		{"missing section", strings.Replace(valid, sections[7]+"\n", "", 1), `"## 08. References" is missing`},
		{"missing last section", strings.Replace(valid, sections[9]+"\n", "", 1), `"## 10. VERBATIM-NOISE" is missing`},
		{"wrong order", strings.NewReplacer(sections[4], sections[5], sections[5], sections[4]).Replace(valid), `"## 06. Resources" is out of order`},
		{"repeated section", in04(sections[1]), "more than once"},
		{"unknown section", in04("## Results"), "not a section"},
		{"fenced document", "```markdown\n" + valid + "```\n", "whole document"},
		{"open fence", in04("```json"), "not closed"},
	} {
		err := Markdown(tc.text)
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%s: got %v, want %q", tc.name, err, tc.want)
		}
	}
}
