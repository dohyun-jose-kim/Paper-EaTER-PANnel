package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/source/poppler"
)

// schemaPage constrains a page transcription.
const schemaPage = `{"type":"object","properties":{"elements":{"type":"array","items":{"type":"object","properties":{"type":{"type":"string","enum":["heading","paragraph","equation","caption","table","figure","footnote","header_footer","reference","other"]},"text":{"type":"string"}},"required":["type","text"],"additionalProperties":false}}},"required":["elements"],"additionalProperties":false}`

// schemaPaper constrains a whole-paper outline.
const schemaPaper = `{"type":"object","properties":{"title":{"type":"string"},"sections":{"type":"array","items":{"type":"string"}},"figure_count":{"type":"integer"},"table_count":{"type":"integer"},"numbered_equation_count":{"type":"integer"},"page_count":{"type":"integer"}},"required":["title","sections","figure_count","table_count","numbered_equation_count","page_count"],"additionalProperties":false}`

// Page names one EV-02b page.
type Page struct {
	File string
	Num  int
	Kind string // text or structured
}

// Pages are the six EV-02b pages chosen from the EV-02a survey and a visual
// check of the renders.
var Pages = []Page{
	{"arxiv-2612.13658v1.pdf", 3, "text"}, {"arxiv-2612.13658v1.pdf", 5, "structured"},
	{"arxiv-2612.17307v1.pdf", 2, "text"}, {"arxiv-2612.17307v1.pdf", 6, "structured"},
	{"arxiv-2612.17337v1.pdf", 3, "text"}, {"arxiv-2612.17337v1.pdf", 8, "structured"},
}

func pageInputs(ctx context.Context, repo string, pg Page) (png []byte, text string, err error) {
	pdf := filepath.Join(repo, "testdata", "fixtures", pg.File)
	pages, err := poppler.Info(ctx, pdf)
	if err != nil {
		return nil, "", err
	}
	l, err := poppler.Extract(ctx, pdf, pages[pg.Num-1])
	if err != nil {
		return nil, "", err
	}
	dir, err := os.MkdirTemp("", "evrun-page-*")
	if err != nil {
		return nil, "", err
	}
	defer os.RemoveAll(dir)
	path, err := poppler.Render(ctx, pdf, pg.Num, 150, dir)
	if err != nil {
		return nil, "", err
	}
	png, err = os.ReadFile(path)
	return png, l.Text(), err
}

func pagePrompt(c cli.Name, text string) string {
	return "You are transcribing one page of a scientific paper for a review tool. Inputs: " + imageRef(c) +
		" (the rendered page) and the text below, which Poppler extracted in its own reading order. " +
		"Poppler may order multi-column pages wrongly and splits tables column by column; use the image to fix order and structure. " +
		"Return every element of the page in reading order. Copy wording exactly; do not paraphrase, summarize or correct the authors. " +
		"Join words hyphenated across line breaks. Write equations in LaTeX. Write a table as rows separated by newlines with cells separated by \" | \". " +
		"For a figure, give its visible labels as text. Put running headers and page numbers in header_footer.\n\n--- Poppler text ---\n" + text
}

func pageCall(ctx context.Context, r *runner, c cli.Name, pg Page, scenario string) error {
	png, text, err := pageInputs(ctx, r.repo, pg)
	if err != nil {
		return err
	}
	call := Call{Scenario: scenario, Profile: cli.DefaultProfiles[c], Schema: schemaPage,
		Files: map[string][]byte{"page.png": png}, Images: []string{"page.png"}, Prompt: pagePrompt(c, text)}
	_, err = r.do(ctx, call)
	return err
}

func pageID(pg Page) string {
	return fmt.Sprintf("%s-p%d", strings.TrimSuffix(strings.TrimPrefix(pg.File, "arxiv-"), ".pdf"), pg.Num)
}

func ev02b(ctx context.Context, r *runner, clis []cli.Name) error {
	for _, pg := range Pages {
		for _, c := range clis {
			if err := pageCall(ctx, r, c, pg, "page-"+pageID(pg)); err != nil {
				return fmt.Errorf("%s %s: %w", c, pageID(pg), err)
			}
		}
	}
	// Two more codex calls on the table page form a 3-call cohort for voting.
	if containsCLI(clis, cli.Codex) {
		for i := 2; i <= 3; i++ {
			if err := pageCall(ctx, r, cli.Codex, Pages[3], fmt.Sprintf("vote%d-%s", i, pageID(Pages[3]))); err != nil {
				return err
			}
		}
	}
	// One whole-paper call per CLI on the 16-page fixture.
	pdfPath := filepath.Join(r.repo, "testdata", "fixtures", "arxiv-2612.17307v1.pdf")
	pdf, err := os.ReadFile(pdfPath)
	if err != nil {
		return err
	}
	pages, err := poppler.Info(ctx, pdfPath)
	if err != nil {
		return err
	}
	var all strings.Builder
	for _, p := range pages {
		l, err := poppler.Extract(ctx, pdfPath, p)
		if err != nil {
			return err
		}
		fmt.Fprintf(&all, "\n=== page %d ===\n%s", p.Number, l.Text())
	}
	for _, c := range clis {
		call := Call{Scenario: "paper-2612.17307v1", Profile: cli.DefaultProfiles[c], Schema: schemaPaper,
			Files: map[string][]byte{"paper.pdf": pdf, "paper.txt": []byte(all.String())},
			Prompt: "The current working directory contains paper.pdf (a scientific paper) and paper.txt (its text extracted by Poppler, page by page). " +
				"Read them with your file tools and return the paper title, the numbered top-level section headings in order, the number of figures, the number of tables, " +
				"the number of numbered display equations, and the page count. Count only items the paper itself numbers."}
		if _, err := r.do(ctx, call); err != nil {
			return fmt.Errorf("%s whole paper: %w", c, err)
		}
	}
	return nil
}

func containsCLI(cs []cli.Name, c cli.Name) bool {
	for _, x := range cs {
		if x == c {
			return true
		}
	}
	return false
}

// ev07 repeats the 17307 p2 text page three times per CLI for latency and
// resource distributions.
func ev07(ctx context.Context, r *runner, clis []cli.Name) error {
	for i := 1; i <= 3; i++ {
		for _, c := range clis {
			if err := pageCall(ctx, r, c, Pages[2], fmt.Sprintf("repeat%d-%s", i, pageID(Pages[2]))); err != nil {
				return fmt.Errorf("%s repeat %d: %w", c, i, err)
			}
		}
	}
	return nil
}
