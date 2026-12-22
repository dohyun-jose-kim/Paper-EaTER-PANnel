package result

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// sections are the fixed `## ` headings of the LLM-feed protocol v0.1.6.
var sections = []string{
	"## 01. Bibliographic Metadata",
	"## 02. Abstract",
	"## 03. Figures & Tables",
	"## 04. Main Text",
	"## 05. Conclusion",
	"## 06. Resources",
	"## 07. Declarations",
	"## 08. References",
	"## 09. Supplementary Materials",
	"## 10. VERBATIM-NOISE",
}

// Markdown checks the document skeleton: one `# ` title, then the ten fixed
// sections in order, each once. The protocol reserves both heading levels, so
// any other such heading is a problem. The error names the first problem. The
// content of the sections is not checked.
func Markdown(text string) error {
	if strings.TrimSpace(text) == "" {
		return errors.New("the document is empty")
	}
	if fence, _ := fenceRun(strings.TrimSpace(text)); fence != "" {
		return errors.New("the whole document is inside a code fence")
	}
	type heading struct {
		line int
		text string
	}
	var found []heading
	open, opened := "", 0
	for i, line := range strings.Split(text, "\n") {
		// As in CommonMark, four spaces of indentation make neither a heading nor a fence.
		line = strings.TrimRight(line, " \t\r")
		body := strings.TrimLeft(line, " ")
		if len(line)-len(body) > 3 {
			continue
		}
		fence, info := fenceRun(body)
		switch {
		case open != "":
			if strings.HasPrefix(fence, open) && info == "" {
				open = ""
			}
		case fence != "":
			open, opened = fence, i+1
		case strings.HasPrefix(body, "# ") || strings.HasPrefix(body, "## "):
			found = append(found, heading{i + 1, body})
		}
	}
	title, next := false, 0
	for i, h := range found {
		if strings.HasPrefix(h.text, "# ") {
			if title {
				return fmt.Errorf("line %d has a second title %q", h.line, h.text)
			}
			title = true
			continue
		}
		if !title {
			return fmt.Errorf("the paper title is missing before %q", h.text)
		}
		switch at := slices.Index(sections, h.text); {
		case at < 0:
			return fmt.Errorf("line %d has the heading %q, which is not a section of the protocol", h.line, h.text)
		case at < next:
			return fmt.Errorf("the section %q appears more than once", h.text)
		case at > next:
			if slices.ContainsFunc(found[i:], func(h heading) bool { return h.text == sections[next] }) {
				return fmt.Errorf("the section %q is out of order", h.text)
			}
			return fmt.Errorf("the section %q is missing", sections[next])
		}
		next++
	}
	switch {
	case title && next == len(sections):
		return nil
	case open != "":
		return fmt.Errorf("the code fence opened on line %d is not closed", opened)
	case !title:
		return errors.New("the paper title is missing")
	}
	return fmt.Errorf("the section %q is missing", sections[next])
}

// fenceRun returns the run of fence characters that starts s and the text after
// it on the same line. The run is empty when s does not start with a code fence.
func fenceRun(s string) (fence, info string) {
	s, _, _ = strings.Cut(s, "\n")
	for _, c := range []string{"`", "~"} {
		info = strings.TrimLeft(s, c)
		if n := len(s) - len(info); n >= 3 && (c == "~" || !strings.Contains(info, c)) {
			return s[:n], strings.TrimSpace(info)
		}
	}
	return "", ""
}
