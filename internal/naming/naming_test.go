package naming

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

const codeFence = "```"

func document(meta string) string {
	return strings.Join([]string{"# Invented title", "", "## 01. Bibliographic Metadata", "", codeFence + "json", meta, codeFence, "", "## 02. Abstract", ""}, "\n")
}

func TestFromMarkdown(t *testing.T) {
	journals := map[string]string{"Journal of Tiny Things": "JTT"}
	full := `{"title": "Lumina: a toy model of light", "authors": ["Q. Tester", "R. Other"], "journal": "Journal of Tiny Things", "publication_date": "2025-03-04", "keywords": ["optics", "toy model"], "article_type": "Article"}`
	tests := []struct {
		name    string
		md      string
		want    Fields
		missing []string
	}{
		{"complete", document(full), Fields{
			Field{"2025", OriginSource, ""},
			Field{"JTT", OriginSource, "Journal of Tiny Things"},
			Field{"Lumina", OriginProposal, ""},
			Field{"Lumina: a toy model of light", OriginSource, ""},
			Field{"optics", OriginProposal, ""},
		}, nil},
		{"unmapped journal, author name, preprint review", document(`{"title": "Tiny waves: a study", "authors": ["Example, Quentin"], "journal": "arXiv", "publication_date": "March 4, 2024", "keywords": ["waves"], "article_type": "Review"}`), Fields{
			Field{"2024", OriginSource, ""},
			Field{"arXiv", OriginSource, ""},
			Field{"Example", OriginProposal, ""},
			Field{"Tiny waves: a study", OriginSource, ""},
			Field{"waves-preprint-review", OriginProposal, ""},
		}, nil},
		{"no keyword", document(`{"title": "A study", "authors": ["Quentin Example"], "journal": "Plain Journal", "publication_date": "2023", "article_type": "Article"}`), Fields{
			Field{"2023", OriginSource, ""},
			Field{"Plain Journal", OriginSource, ""},
			Field{"Example", OriginProposal, ""},
			Field{"A study", OriginSource, ""},
			Field{"", OriginProposal, ""},
		}, []string{FieldOtherDetails}},
		{"null metadata", document("null"), empty(), allFields()},
		{"broken metadata", document(`{"title": `), empty(), allFields()},
		{"wrong types", document(`{"title": 5, "authors": "x", "keywords": null, "journal": [], "publication_date": 2025}`), empty(), allFields()},
		{"no section", "# Invented title\n", empty(), allFields()},
		{"json block of another section", "## 01. Bibliographic Metadata\n\ntext\n\n## 02. Abstract\n\n" + codeFence + "json\n" + full + "\n" + codeFence + "\n", empty(), allFields()},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, missing := FromMarkdown(tc.md, journals)
			if got != tc.want {
				t.Errorf("fields:\n got %+v\nwant %+v", got, tc.want)
			}
			if !slices.Equal(missing, tc.missing) {
				t.Errorf("missing: got %v, want %v", missing, tc.missing)
			}
		})
	}
}

func allFields() []string {
	return []string{FieldYear, FieldJournal, FieldTitle, FieldShortName, FieldOtherDetails}
}

// empty is what FromMarkdown returns when the metadata gives nothing.
func empty() Fields {
	return Fields{
		Field{"unknown-year", OriginProposal, ""},
		Field{"unknown-journal", OriginProposal, ""},
		Field{"", OriginProposal, ""},
		Field{"", "", ""},
		Field{"", OriginProposal, ""},
	}
}

func fieldsWithTitle(title string) Fields {
	return Fields{
		Field{"2025", OriginSource, ""},
		Field{"Tiny Journal", OriginSource, ""},
		Field{"Lumina", OriginProposal, ""},
		Field{title, OriginSource, ""},
		Field{"optics", OriginProposal, ""},
	}
}

func TestBuild(t *testing.T) {
	tests := []struct {
		name, title, want string
	}{
		{"space and colon", "Lumina: a toy model", "Lumina[colon]-a-toy-model"},
		{"reserved characters", `A/B\C*D?"E<F>G|H`, "A[solidus]B[reverse-solidus]C[asterisk]D[question-mark][quotation-mark]E[less-than-sign]F[greater-than-sign]G[vertical-line]H"},
		{"kept notation", "α₂ dynamics of x² and −3 in e\u0301", "α₂-dynamics-of-x²-and-−3-in-e\u0301"},
		{"control and invisible", "a\u200bb\tc\u00a0d\u202ee", "a[U+200B]b[U+0009]c[U+00A0]d[U+202E]e"},
		{"private use", "p\ue000q\U000F0000r", "p[U+E000]q[U+F0000]r"},
		{"replacement characters", "x\ufffdy\ufffd\xffz", "x[unknown-symbol-01]y[unknown-symbol-02][unknown-symbol-03]z"},
		{"literal token", "A[U+002F]B", "A[U+002F]B"},
		{"repeated spaces", "a  b", "a--b"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stem, _ := Build(fieldsWithTitle(tc.title))
			if want := "2025__Tiny-Journal__Lumina__" + tc.want + "__optics"; stem != want {
				t.Errorf("got %q, want %q", stem, want)
			}
		})
	}
}

func TestBuildChanges(t *testing.T) {
	_, changes := Build(fieldsWithTitle("A/B c"))
	want := []Change{
		{FieldJournal, 4, " ", "-", "space"},
		{FieldTitle, 1, "/", "[solidus]", "reserved character"},
		{FieldTitle, 3, " ", "-", "space"},
	}
	if !slices.Equal(changes, want) {
		t.Errorf("got %+v, want %+v", changes, want)
	}
}

func TestValidate(t *testing.T) {
	long := strings.Repeat("a", 300)
	deep := strings.Repeat(strings.Repeat("d", 100)+"/", 9)
	tests := []struct {
		name, stem, dir, want string
	}{
		{"valid", "2025__J__S__T__o", "/tmp/export", ""},
		{"slash", "2025__J__S/x__T__o", "/tmp/export", "contains /"},
		{"NUL", "2025__J__S\x00__T__o", "/tmp/export", "NUL"},
		{"leading dot", ".2025__J__S__T__o", "/tmp/export", "starts with a dot"},
		{"trailing dot", "2025__J__S__T__o.", "/tmp/export", "ends with a dot"},
		{"trailing space", "2025__J__S__T__o ", "/tmp/export", "ends with a dot or a space"},
		{"device name", "nul.2025__J__S__T__o", "/tmp/export", "reserved Windows device name"},
		{"four fields", "2025__J__S__T", "/tmp/export", "4 fields"},
		{"six fields", "2025__J__S__T__o__x", "/tmp/export", "6 fields"},
		{"folder too long", "2025__J__S__" + long + "__o", "/tmp/export", "folder name"},
		{"file too long", "2025__J__S__" + strings.Repeat("a", 240) + "__o", "/tmp/export", "file name"},
		{"path too long", "2025__J__S__" + strings.Repeat("a", 90) + "__o", deep, "longest path"},
		{"folder of dir too long", "2025__J__S__T__o", "/tmp/" + long, "export path has"},
		{"empty", "", "/tmp/export", "empty"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := Validate(tc.stem, tc.dir)
			switch {
			case tc.want == "" && err != nil:
				t.Errorf("unexpected error: %v", err)
			case tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)):
				t.Errorf("got %v, want an error containing %q", err, tc.want)
			}
		})
	}
}

func TestAvailable(t *testing.T) {
	stem := "2025__J__S__T__optics"
	tests := []struct {
		name  string
		stem  string
		taken []string
		want  string
	}{
		{"free", stem, nil, stem},
		{"taken", stem, []string{stem}, stem + "-v2"},
		{"case only", stem, []string{"2025__j__s__t__OPTICS"}, stem + "-v2"},
		{"v2 taken", stem, []string{stem, stem + "-v2"}, stem + "-v3"},
		{"empty details", "2025__J__S__T__", []string{"2025__J__S__T__"}, "2025__J__S__T__v2"},
		{"before the marker", stem + "-shortend-file", []string{stem + "-shortend-file"}, stem + "-v2-shortend-file"},
		{"marker only", "2025__J__S__T__shortend-file", []string{"2025__J__S__T__shortend-file"}, "2025__J__S__T__v2-shortend-file"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			keys := map[string]bool{}
			for _, name := range tc.taken {
				keys[Key(name)] = true
			}
			got, err := Available(tc.stem, func(name string) bool { return keys[Key(name)] })
			if err != nil || got != tc.want {
				t.Errorf("got %q, %v; want %q", got, err, tc.want)
			}
		})
	}
	if _, err := Available(stem, func(string) bool { return true }); err == nil {
		t.Error("expected an error when every version is taken")
	}
}

func TestShorten(t *testing.T) {
	dir := "/tmp/export"
	words := strings.TrimSpace(strings.Repeat("alpha beta: gamma ", 30))
	t.Run("fits", func(t *testing.T) {
		got, err := Shorten(fieldsWithTitle("Short title"), dir)
		if err != nil || got.Changed || got.Title != "Short title" {
			t.Errorf("got %+v, %v", got, err)
		}
	})
	for _, details := range []string{"optics", "optics-v2", ""} {
		t.Run("long title, details "+details, func(t *testing.T) {
			f := fieldsWithTitle(words)
			f.OtherDetails.Value = details
			got, err := Shorten(f, dir)
			if err != nil {
				t.Fatal(err)
			}
			if !got.Changed || got.OriginalTitle != words || got.Fields.Title.Original != words {
				t.Errorf("original title not kept: %+v", got)
			}
			if !strings.HasPrefix(words, got.Title+" ") {
				t.Errorf("%q is not a word-boundary prefix of the title", got.Title)
			}
			if want := joinWords(details, ShortenedMarker); got.Fields.OtherDetails.Value != want {
				t.Errorf("other details %q, want %q", got.Fields.OtherDetails.Value, want)
			}
			stem, _ := Build(got.Fields)
			if err := Validate(stem, dir); err != nil {
				t.Errorf("%q is not valid: %v", stem, err)
			}
			if _, err := Available(stem, func(name string) bool { return name == stem }); err != nil {
				t.Error(err)
			}
		})
	}
	t.Run("one long word", func(t *testing.T) {
		word := strings.Repeat("é", 300)
		got, err := Shorten(fieldsWithTitle(word), dir)
		if err != nil {
			t.Fatal(err)
		}
		if !utf8.ValidString(got.Title) || got.Title == "" || !strings.HasPrefix(word, got.Title) {
			t.Errorf("bad cut %q", got.Title)
		}
		stem, _ := Build(got.Fields)
		if err := Validate(stem, dir); err != nil {
			t.Error(err)
		}
	})
	t.Run("no cut inside a token", func(t *testing.T) {
		word := strings.TrimSpace(strings.Repeat("word [x y] ", 40))
		got, err := Shorten(fieldsWithTitle(word), dir)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Count(got.Title, "[") != strings.Count(got.Title, "]") {
			t.Errorf("cut inside a token: %q", got.Title)
		}
	})
	t.Run("the other fields are too long", func(t *testing.T) {
		f := fieldsWithTitle("title")
		f.Journal.Value = strings.Repeat("j", 300)
		if _, err := Shorten(f, dir); err == nil {
			t.Error("expected an error")
		}
	})
}

func TestTablesFromConfig(t *testing.T) {
	if charTokens['/'] != "[solidus]" || charTokens[' '] != "-" {
		t.Errorf("unexpected character table: %v", charTokens)
	}
	if _, err := Journals(); err != nil {
		t.Error(err)
	}
}
