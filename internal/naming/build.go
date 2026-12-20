package naming

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/config"
)

// FieldSeparator divides the five fields of a stem.
const FieldSeparator = "__"

// Change is one conversion that Build made, for the approval view. Offset is
// the byte position in the original value of the field.
type Change struct {
	Field       string `json:"field"`
	Offset      int    `json:"offset"`
	Original    string `json:"original"`
	Replacement string `json:"replacement"`
	Reason      string `json:"reason"`
}

type charMapping struct {
	Source      string `json:"source"`
	Replacement string `json:"replacement"`
}

// charTokens maps a source character to its replacement. It holds the space
// rule and the character-name tokens of config/filename-title-mapping.json.
var charTokens = loadTokens(config.FilenameTitleMapping)

// loadTokens panics on a bad embedded file; the tests keep that from shipping.
func loadTokens(data []byte) map[rune]string {
	var file struct {
		Rules      []charMapping `json:"rules"`
		Characters []charMapping `json:"candidate_character_mappings"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		panic("naming: filename-title-mapping.json: " + err.Error())
	}
	out := map[rune]string{}
	for _, m := range append(file.Rules, file.Characters...) {
		r, size := utf8.DecodeRuneInString(m.Source)
		if size == 0 || size != len(m.Source) || r == utf8.RuneError || m.Replacement == "" {
			panic(fmt.Sprintf("naming: filename-title-mapping.json: bad entry %q", m.Source))
		}
		out[r] = m.Replacement
	}
	return out
}

// Build converts the fields and joins them into the stem. Every conversion is
// listed, including each space. The result is not normalised.
func Build(f Fields) (string, []Change) {
	var changes []Change
	unknown := 0
	parts := make([]string, 0, 5)
	for _, nf := range f.named() {
		parts = append(parts, convert(nf.name, nf.field.Value, &unknown, &changes))
	}
	return strings.Join(parts, FieldSeparator), changes
}

// convert replaces the characters of one field. unknown counts the
// unknown-symbol placeholders over the whole stem.
func convert(field, value string, unknown *int, changes *[]Change) string {
	var b strings.Builder
	for i := 0; i < len(value); {
		r, size := utf8.DecodeRuneInString(value[i:])
		original := value[i : i+size]
		if replacement, reason := replace(r, unknown); reason != "" {
			b.WriteString(replacement)
			*changes = append(*changes, Change{field, i, original, replacement, reason})
		} else {
			b.WriteString(original)
		}
		i += size
	}
	return b.String()
}

// replace returns the replacement of r and the reason, or an empty reason when
// r stays as it is. A bad UTF-8 byte arrives as U+FFFD.
func replace(r rune, unknown *int) (string, string) {
	if token, ok := charTokens[r]; ok {
		if r == ' ' {
			return token, "space"
		}
		return token, "reserved character"
	}
	switch {
	case r == utf8.RuneError:
		*unknown++
		return fmt.Sprintf("[unknown-symbol-%02d]", *unknown), "replacement character or invalid byte"
	case unicode.IsControl(r):
		return codePoint(r), "control character"
	case isInvisible(r):
		return codePoint(r), "zero-width or directional character"
	case unicode.IsSpace(r):
		return codePoint(r), "non-ASCII space"
	case unicode.Is(unicode.Co, r):
		return codePoint(r), "private-use character"
	}
	return "", ""
}

func codePoint(r rune) string { return fmt.Sprintf("[U+%04X]", r) }

// isInvisible reports zero-width and directional format characters.
func isInvisible(r rune) bool {
	switch {
	case r >= 0x200B && r <= 0x200F, r >= 0x202A && r <= 0x202E, r >= 0x2060 && r <= 0x2064, r >= 0x2066 && r <= 0x2069:
		return true
	}
	return r == 0x061C || r == 0xFEFF
}
