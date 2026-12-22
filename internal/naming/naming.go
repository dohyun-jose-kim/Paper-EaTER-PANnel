// Package naming proposes, converts and checks the human-readable name of a
// paper: <year>__<journal>__<short name>__<title>__<other details>. It does no
// I/O. Its tables come from the embedded files in config/.
package naming

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/config"
)

// Origin tells who supplied a field value.
type Origin string

const (
	OriginSource   Origin = "source"
	OriginUser     Origin = "user"
	OriginProposal Origin = "app_proposal"
)

// Field names, as they appear in Change.Field and in the missing list.
const (
	FieldYear         = "year"
	FieldJournal      = "journal"
	FieldShortName    = "short_name"
	FieldTitle        = "title"
	FieldOtherDetails = "other_details"
)

const (
	unknownYear    = "unknown-year"
	unknownJournal = "unknown-journal"
)

// Field is one part of the name before any conversion. Original holds the
// text of the paper when Value differs from it, for example the full journal
// name behind a mapped abbreviation.
type Field struct {
	Value    string `json:"value"`
	Origin   Origin `json:"origin"`
	Original string `json:"original,omitempty"`
}

// Fields are the five parts of a name, in stem order.
type Fields struct {
	Year         Field `json:"year"`
	Journal      Field `json:"journal"`
	ShortName    Field `json:"short_name"`
	Title        Field `json:"title"`
	OtherDetails Field `json:"other_details"`
}

type namedField struct {
	name  string
	field Field
}

func (f Fields) named() []namedField {
	return []namedField{{FieldYear, f.Year}, {FieldJournal, f.Journal}, {FieldShortName, f.ShortName}, {FieldTitle, f.Title}, {FieldOtherDetails, f.OtherDetails}}
}

// Journals returns the journal table of config/journal-abbreviations.json.
func Journals() (map[string]string, error) {
	m := map[string]string{}
	err := json.Unmarshal(config.JournalAbbreviations, &m)
	return m, err
}

const metadataHeading = "## 01. Bibliographic Metadata"

var yearPattern = regexp.MustCompile(`(?:^|\D)(\d{4})(?:\D|$)`)

// FromMarkdown proposes the fields from the first json block of section 01.
// Metadata that is absent, null or broken gives the placeholders and empty
// values below, never a panic. The second result names the fields that the
// metadata could not supply, so that the UI can ask the user.
func FromMarkdown(markdown string, journals map[string]string) (Fields, []string) {
	meta := metadataBlock(markdown)
	var f Fields
	var missing []string

	f.Year = Field{Value: unknownYear, Origin: OriginProposal}
	if m := yearPattern.FindStringSubmatch(text(meta, "publication_date")); m != nil {
		f.Year = Field{Value: m[1], Origin: OriginSource}
	} else {
		missing = append(missing, FieldYear)
	}

	journal := text(meta, "journal")
	switch abbr, ok := journals[journal]; {
	case journal == "":
		f.Journal = Field{Value: unknownJournal, Origin: OriginProposal}
		missing = append(missing, FieldJournal)
	case ok && abbr != "":
		f.Journal = Field{Value: abbr, Origin: OriginSource, Original: journal}
	default:
		f.Journal = Field{Value: journal, Origin: OriginSource}
	}

	title := text(meta, "title")
	if title == "" {
		missing = append(missing, FieldTitle)
	} else {
		f.Title = Field{Value: title, Origin: OriginSource}
	}

	f.ShortName = Field{Value: shortName(title, list(meta, "authors")), Origin: OriginProposal}
	if f.ShortName.Value == "" {
		missing = append(missing, FieldShortName)
	}

	f.OtherDetails = Field{Value: otherDetails(list(meta, "keywords"), journal, text(meta, "article_type")), Origin: OriginProposal}
	if f.OtherDetails.Value == "" {
		missing = append(missing, FieldOtherDetails)
	}
	return f, missing
}

// metadataBlock decodes the first json block inside section 01. It returns nil
// when there is no such block or its JSON is not an object.
func metadataBlock(markdown string) map[string]any {
	inSection, fence := false, ""
	var body []string
	for _, line := range strings.Split(markdown, "\n") {
		line = strings.TrimLeft(strings.TrimRight(line, " \t\r"), " ")
		switch {
		case fence != "":
			if strings.HasPrefix(line, fence) && strings.Trim(line, fence[:1]) == "" {
				return decodeObject(body)
			}
			body = append(body, line)
		case !inSection:
			inSection = line == metadataHeading
		case strings.HasPrefix(line, "## "):
			return nil
		default:
			fence = jsonFence(line)
		}
	}
	if fence != "" {
		return decodeObject(body)
	}
	return nil
}

// jsonFence returns the fence run of a line that opens a json code block.
func jsonFence(line string) string {
	for _, c := range []string{"`", "~"} {
		run := line[:len(line)-len(strings.TrimLeft(line, c))]
		if len(run) >= 3 && strings.EqualFold(strings.TrimSpace(line[len(run):]), "json") {
			return run
		}
	}
	return ""
}

func decodeObject(lines []string) map[string]any {
	var v any
	if json.Unmarshal([]byte(strings.Join(lines, "\n")), &v) != nil {
		return nil
	}
	m, _ := v.(map[string]any)
	return m
}

// text returns a trimmed string value, or "" for a missing or other value.
func text(m map[string]any, key string) string {
	s, _ := m[key].(string)
	return strings.TrimSpace(s)
}

// list returns the non-empty strings of an array value.
func list(m map[string]any, key string) []string {
	items, _ := m[key].([]any)
	var out []string
	for _, v := range items {
		if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
			out = append(out, strings.TrimSpace(s))
		}
	}
	return out
}

// shortName is the one-word text before the first colon of the title, else
// the family name of the first author.
func shortName(title string, authors []string) string {
	if before, _, found := strings.Cut(title, ":"); found {
		if words := strings.Fields(before); len(words) == 1 {
			return words[0]
		}
	}
	if len(authors) > 0 {
		return familyName(authors[0])
	}
	return ""
}

// familyName takes the text before a comma ("Family, Given"), else the last word.
func familyName(author string) string {
	if before, _, found := strings.Cut(author, ","); found {
		author = before
	}
	words := strings.Fields(author)
	if len(words) == 0 {
		return ""
	}
	return words[len(words)-1]
}

// otherDetails joins the first keyword, preprint and review with hyphens.
func otherDetails(keywords []string, journal, articleType string) string {
	var parts []string
	if len(keywords) > 0 {
		parts = append(parts, keywords[0])
	}
	kind := strings.ToLower(articleType)
	if preprintServer(journal) || strings.Contains(kind, "preprint") {
		parts = append(parts, "preprint")
	}
	if strings.Contains(kind, "review") {
		parts = append(parts, "review")
	}
	return strings.Join(parts, "-")
}

func preprintServer(journal string) bool {
	for _, name := range []string{"bioRxiv", "medRxiv", "arXiv"} {
		if strings.EqualFold(journal, name) {
			return true
		}
	}
	return false
}
