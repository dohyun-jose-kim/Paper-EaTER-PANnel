// Package protocol builds the LLM-feed protocol prompt of a whole-paper
// Markdown call. The embedded prompt files are copies of the development loop's
// tracked files; a test keeps them identical.
package protocol

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
)

const (
	PromptVersion = "p011"
	DPI           = 130 // the Codex input section states this page image resolution
	PDFName       = "paper.pdf"
)

//go:embed p011-base.md
var base string

//go:embed input-codex.md
var inputCodex string

//go:embed input-agy.md
var inputAgy string

// python reads the runner's text layer with universal newlines.
var newlines = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// Prompt returns the prompt that PROMPT-LOOP/loop/run_worker.sh sends. pages
// holds the plain pdftotext output of every page in order. Only Codex receives
// it; the other CLIs read PDFName from the call directory. The loop ran that
// PDF input with agy only. Claude was never run this way.
func Prompt(c cli.Name, pages []string) string {
	if c != cli.Codex {
		return strings.TrimRight(fill(inputAgy), "\n")
	}
	var layer strings.Builder
	for i, text := range pages {
		fmt.Fprintf(&layer, "<!-- page %d -->\n%s", i+1, newlines.Replace(text))
	}
	return fill(inputCodex) + "\n\nBEGIN TEXT LAYER\n" + layer.String() + "\nEND TEXT LAYER\n\n"
}

func fill(input string) string {
	return strings.ReplaceAll(base, "{{INPUT_SECTION}}", strings.ReplaceAll(input, "{{PDF_NAME}}", PDFName))
}
