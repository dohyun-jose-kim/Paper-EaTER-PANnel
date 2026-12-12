package result

import (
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
