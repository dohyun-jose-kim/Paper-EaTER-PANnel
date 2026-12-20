package naming

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

// ShortenedMarker ends the other details of a shortened name. The spelling is
// intended; do not correct it.
const ShortenedMarker = "shortend-file"

const (
	fieldCount  = 5
	maxName     = 255  // bytes of one path component, with its extension
	maxPath     = 1023 // bytes of the whole path
	exportExt   = ".md"
	figuresDir  = "figures"
	idFileBytes = 64 // reserved for the name of a figure image file
	versionRoom = 6  // bytes that Shorten leaves for a later -v<n>
)

// Validate checks the stem for the export path <dir>/<stem>/<stem>.md and the
// figure path <dir>/<stem>/figures/<id>.png. It returns every problem found.
func Validate(stem, dir string) error {
	if stem == "" {
		return errors.New("the name is empty")
	}
	var errs []error
	if strings.ContainsAny(stem, "/\x00") {
		errs = append(errs, errors.New("the name contains / or a NUL character"))
	}
	if strings.HasPrefix(stem, ".") {
		errs = append(errs, errors.New("the name starts with a dot"))
	}
	if strings.HasSuffix(stem, ".") || strings.HasSuffix(stem, " ") {
		errs = append(errs, errors.New("the name ends with a dot or a space"))
	}
	if base, _, _ := strings.Cut(stem, "."); reservedName(base) {
		errs = append(errs, fmt.Errorf("%q is a reserved Windows device name", base))
	}
	if n := len(strings.Split(stem, FieldSeparator)); n != fieldCount {
		errs = append(errs, fmt.Errorf("the name has %d fields, not %d", n, fieldCount))
	}
	errs = append(errs, lengthProblems(stem, dir)...)
	return errors.Join(errs...)
}

// lengthProblems checks the byte limits of the folder, the files and the paths.
func lengthProblems(stem, dir string) []error {
	var errs []error
	if len(stem) > maxName {
		errs = append(errs, fmt.Errorf("the folder name has %d bytes; the limit is %d", len(stem), maxName))
	}
	if n := len(stem + exportExt); n > maxName {
		errs = append(errs, fmt.Errorf("the file name has %d bytes; the limit is %d", n, maxName))
	}
	for _, part := range strings.Split(filepath.ToSlash(dir), "/") {
		if len(part) > maxName {
			errs = append(errs, fmt.Errorf("a folder of the export path has %d bytes; the limit is %d", len(part), maxName))
		}
	}
	markdown := filepath.Join(dir, stem, stem+exportExt)
	figure := filepath.Join(dir, stem, figuresDir, strings.Repeat("x", idFileBytes))
	if n := max(len(markdown), len(figure)); n > maxPath {
		errs = append(errs, fmt.Errorf("the longest path has %d bytes; the limit is %d", n, maxPath))
	}
	return errs
}

// reservedName reports a Windows device name, which Windows also refuses
// with an extension.
func reservedName(base string) bool {
	name := strings.ToUpper(strings.TrimRight(base, " "))
	switch name {
	case "CON", "PRN", "AUX", "NUL":
		return true
	}
	return len(name) == 4 && (name[:3] == "COM" || name[:3] == "LPT") && name[3] >= '1' && name[3] <= '9'
}

// Key is the name to compare when looking for a collision: it ignores case.
// It does not normalise Unicode, so canonically equivalent names differ.
func Key(name string) string {
	return strings.Map(func(r rune) rune {
		least := r
		for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
			least = min(least, f)
		}
		return least
	}, name)
}

// Available returns the stem, or on a collision the stem with -v2, -v3, … at
// the end of the other details, before shortend-file if that is present. taken
// reports whether a name exists; compare with Key.
func Available(stem string, taken func(string) bool) (string, error) {
	if !taken(stem) {
		return stem, nil
	}
	cut := strings.LastIndex(stem, FieldSeparator)
	if cut < 0 {
		return "", errors.New("the name has no other details field")
	}
	head, details := stem[:cut+len(FieldSeparator)], stem[cut+len(FieldSeparator):]
	marker := ""
	if details == ShortenedMarker || strings.HasSuffix(details, "-"+ShortenedMarker) {
		details, marker = strings.TrimSuffix(strings.TrimSuffix(details, ShortenedMarker), "-"), ShortenedMarker
	}
	for n := 2; n < 10000; n++ {
		candidate := head + joinWords(details, fmt.Sprintf("v%d", n), marker)
		if !taken(candidate) {
			return candidate, nil
		}
	}
	return "", errors.New("no free version of the name was found")
}

// joinWords joins the non-empty words with hyphens.
func joinWords(words ...string) string {
	return strings.Join(slices.DeleteFunc(words, func(w string) bool { return w == "" }), "-")
}

// Shortened is the result of Shorten.
type Shortened struct {
	Fields        Fields
	OriginalTitle string
	Title         string
	Changed       bool
}

// Shorten cuts the title until the name fits the limits for dir, and puts
// shortend-file last in the other details, after any -v<n> already there. A
// name that fits is returned as it is. The cut is at a word boundary; inside
// one long word it is at a character boundary, never inside a [token] and
// never between a character and its combining mark. A few bytes stay free for
// a later -v<n>. The other fields are never cut.
func Shorten(f Fields, dir string) (Shortened, error) { return shorten(f, dir, 0) }

// ShortenVersioned is Shorten for a name that also needs a -v<n>: it cuts the
// title when the name leaves no room for the version.
func ShortenVersioned(f Fields, dir string) (Shortened, error) { return shorten(f, dir, versionRoom) }

func shorten(f Fields, dir string, room int) (Shortened, error) {
	out := Shortened{Fields: f, OriginalTitle: f.Title.Value, Title: f.Title.Value}
	if stem, _ := Build(f); len(lengthProblems(stem+strings.Repeat("-", room), dir)) == 0 {
		return out, nil
	}
	full := f.Title.Original
	if full == "" {
		full = f.Title.Value
	}
	g := f
	g.OtherDetails = Field{Value: joinWords(f.OtherDetails.Value, ShortenedMarker), Origin: OriginProposal, Original: f.OtherDetails.Value}
	fits := func(title string) bool {
		g.Title.Value = title
		stem, _ := Build(g)
		return len(lengthProblems(stem+strings.Repeat("-", versionRoom), dir)) == 0
	}
	title, ok := cutTitle(f.Title.Value, fits)
	if !ok {
		return out, errors.New("the name stays too long however short the title is; shorten the other fields or choose a shorter folder")
	}
	g.Title = Field{Value: title, Origin: f.Title.Origin, Original: full}
	return Shortened{Fields: g, OriginalTitle: full, Title: title, Changed: true}, nil
}

// cutTitle returns the longest prefix of the title that fits, trying the word
// boundaries first.
func cutTitle(title string, fits func(string) bool) (string, bool) {
	runes := []rune(title)
	try := func(n int) (string, bool) {
		if n < 1 || inToken(runes, n) {
			return "", false
		}
		t := strings.TrimRight(string(runes[:n]), " ")
		return t, t != "" && fits(t)
	}
	for n := len(runes) - 1; n >= 1; n-- {
		if runes[n] != ' ' {
			continue
		}
		if t, ok := try(n); ok {
			return t, true
		}
	}
	first := slices.Index(runes, ' ')
	if first < 0 {
		first = len(runes)
	}
	for n := first - 1; n >= 1; n-- {
		if unicode.IsMark(runes[n]) {
			continue
		}
		if t, ok := try(n); ok {
			return t, true
		}
	}
	return "", false
}

// inToken reports whether a cut before runes[n] would fall inside a [token].
func inToken(runes []rune, n int) bool {
	for i := n - 1; i >= 0; i-- {
		switch runes[i] {
		case ']':
			return false
		case '[':
			return slices.Contains(runes[n:], ']')
		}
	}
	return false
}
