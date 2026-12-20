package naming

import (
	"regexp"
	"strings"
)

var doiPattern = regexp.MustCompile(`(?i)\b10\.[0-9]{4,9}/[^\s"'<>]+`)

// FindDOI returns the first DOI in the text in lower case, without a link
// prefix, or "". DOIs do not distinguish case.
func FindDOI(text string) string {
	return strings.ToLower(strings.TrimRight(doiPattern.FindString(text), ".,;:)]}"))
}

// DOI returns the DOI of the bibliographic metadata block of a paper, or "".
func DOI(markdown string) string { return FindDOI(text(metadataBlock(markdown), "doi")) }
