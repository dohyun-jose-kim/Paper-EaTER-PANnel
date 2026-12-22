package transcript

import (
	"encoding/json"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
)

const PageSchema = `{"type":"object","properties":{"elements":{"type":"array","items":{"type":"object","properties":{"type":{"type":"string","enum":["heading","paragraph","equation","caption","table","figure","footnote","header_footer","reference","other"]},"text":{"type":"string"}},"required":["type","text"],"additionalProperties":false}}},"required":["elements"],"additionalProperties":false}`

// OutlineSchema constrains a whole-paper outline.
const OutlineSchema = `{"type":"object","properties":{"title":{"type":"string"},"sections":{"type":"array","items":{"type":"string"}},"figure_count":{"type":"integer"},"table_count":{"type":"integer"},"numbered_equation_count":{"type":"integer"},"page_count":{"type":"integer"}},"required":["title","sections","figure_count","table_count","numbered_equation_count","page_count"],"additionalProperties":false}`

func PagePrompt(c cli.Name, text string) string {
	return "You are transcribing one page of a scientific paper for a review tool. Inputs: " + ImageRef(c) +
		" (the rendered page) and the text below, which Poppler extracted in its own reading order. " +
		"Poppler may order multi-column pages wrongly and splits tables column by column; use the image to fix order and structure. " +
		"Return every element of the page in reading order. Copy wording exactly; do not paraphrase, summarize or correct the authors. " +
		"Join words hyphenated across line breaks. Write equations in LaTeX. Write a table as rows separated by newlines with cells separated by \" | \". " +
		"For a figure, give its visible labels as text. Put running headers and page numbers in header_footer.\n\n--- Poppler text ---\n" + text
}

func ImageRef(c cli.Name) string {
	if c == cli.Codex {
		return "the attached image"
	}
	return "the image file page.png in the current working directory (read it with your file-reading tool)"
}

const OutlinePrompt = "The current working directory contains paper.pdf (a scientific paper) and paper.txt (its text extracted by Poppler, page by page). " +
	"Read them with your file tools and return the paper title, the numbered top-level section headings in order, the number of figures, the number of tables, " +
	"the number of numbered display equations, and the page count. Count only items the paper itself numbers."

// LLM-Proposed v2 retains the EV-02 outline and adds page-addressable output.
const WholePrompt = OutlinePrompt + " Also transcribe every page, keeping its one-based PDF page number. Return elements in reading order, using the same element types throughout. Copy wording exactly, join words hyphenated across line breaks, use LaTeX for equations, and separate table cells with | and rows with newlines. Use header_footer for running headers and page numbers."

var WholeSchema = wholeSchema()

func wholeSchema() string {
	type object struct {
		Type       string                     `json:"type"`
		Properties map[string]json.RawMessage `json:"properties"`
		Required   []string                   `json:"required"`
		Additional bool                       `json:"additionalProperties"`
	}
	var outline, page object
	for target, src := range map[*object]string{&outline: OutlineSchema, &page: PageSchema} {
		if err := json.Unmarshal([]byte(src), target); err != nil {
			panic(err)
		}
	}
	page.Properties["page"] = json.RawMessage(`{"type":"integer","minimum":1}`)
	page.Required = append(page.Required, "page")
	pages, err := json.Marshal(map[string]any{"type": "array", "items": page})
	if err != nil {
		panic(err)
	}
	outline.Properties["pages"] = pages
	outline.Required = append(outline.Required, "pages")
	b, err := json.Marshal(outline)
	if err != nil {
		panic(err)
	}
	return string(b)
}
