package naming

import (
	"strings"
	"testing"
)

func TestDOI(t *testing.T) {
	for in, want := range map[string]string{
		"https://doi.org/10.1038/S41588-024-02029-6.": "10.1038/s41588-024-02029-6",
		"(doi:10.1101/2024.01.02.573900)":             "10.1101/2024.01.02.573900",
		"version 10.2 of 2024/01":                     "",
	} {
		if got := FindDOI(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	md := "# T\n\n## 01. Bibliographic Metadata\n\n```json\n{\"doi\": \"10.1038/ABC\"}\n```\n\n## 02. Abstract\n\n10.1/other\n"
	if got := DOI(md); got != "10.1038/abc" {
		t.Errorf("DOI %q", got)
	}
}

func TestShortenVersionedLeavesRoom(t *testing.T) {
	f := Fields{Year: Field{Value: "2025"}, Journal: Field{Value: "J"}, ShortName: Field{Value: "S"}, OtherDetails: Field{Value: "review"}}
	// The file name has exactly 255 bytes, so -v2 does not fit.
	empty, _ := Build(f)
	f.Title = Field{Value: strings.Repeat("word-", 60)[:maxName-len(exportExt)-len(empty)]}
	if s, err := Shorten(f, "/x"); err != nil || s.Changed {
		t.Fatalf("Shorten changed a name that fits: %v", err)
	}
	s, err := ShortenVersioned(f, "/x")
	if err != nil || !s.Changed {
		t.Fatalf("not shortened: %v", err)
	}
	stem, _ := Build(s.Fields)
	got, err := Available(stem, func(c string) bool { return c == stem })
	if err != nil || Validate(got, "/x") != nil {
		t.Fatalf("%q: %v, %v", got, err, Validate(got, "/x"))
	}
}
