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
	return build(c, pages, nil)
}

// Custom is a user prompt. Mode "add" appends Text to the standard prompt.
// Mode "replace" uses Text instead of the standard prompt.
type Custom struct {
	Mode string // "add" | "replace"
	Text string
	Name string // empty for an unsaved prompt
}

// MaxCustomBytes limits a custom prompt text. LLM-Proposed.
const MaxCustomBytes = 64 << 10

// Base returns the standard prompt template for the advanced editor.
func Base() string { return base }

// Validate checks mode and text of a custom prompt.
func (c Custom) Validate() error {
	if c.Mode != "add" && c.Mode != "replace" {
		return fmt.Errorf("prompt mode must be add or replace")
	}
	if strings.TrimSpace(c.Text) == "" {
		return fmt.Errorf("prompt text is empty")
	}
	if len(c.Text) > MaxCustomBytes {
		return fmt.Errorf("prompt text exceeds %d bytes", MaxCustomBytes)
	}
	return nil
}

// PromptWith returns Prompt(c, pages) for a nil custom prompt. An invalid
// custom prompt falls back to the standard prompt; callers must Validate first.
func PromptWith(c cli.Name, pages []string, custom *Custom) string {
	return build(c, pages, custom)
}

func build(c cli.Name, pages []string, custom *Custom) string {
	input := inputAgy
	if c == cli.Codex {
		input = inputCodex
	}
	var head string
	switch {
	case custom != nil && custom.Validate() == nil && custom.Mode == "replace":
		section := fillInput(input)
		if strings.Contains(custom.Text, "{{INPUT_SECTION}}") {
			head = strings.ReplaceAll(custom.Text, "{{INPUT_SECTION}}", section)
		} else { // LLM-Proposed: keep the CLI input instructions
			head = custom.Text + "\n\n" + section
		}
	case custom != nil && custom.Validate() == nil:
		head = fill(input) + "\n\n# Additional instructions\n\n" + custom.Text
	default:
		head = fill(input)
	}
	if c != cli.Codex {
		return strings.TrimRight(head, "\n")
	}
	if custom != nil && custom.Validate() == nil {
		head = strings.TrimRight(head, "\n")
	}
	var layer strings.Builder
	for i, text := range pages {
		fmt.Fprintf(&layer, "<!-- page %d -->\n%s", i+1, newlines.Replace(text))
	}
	return head + "\n\nBEGIN TEXT LAYER\n" + layer.String() + "\nEND TEXT LAYER\n\n"
}

func fillInput(input string) string {
	return strings.ReplaceAll(input, "{{PDF_NAME}}", PDFName)
}

func fill(input string) string {
	return strings.ReplaceAll(base, "{{INPUT_SECTION}}", strings.ReplaceAll(input, "{{PDF_NAME}}", PDFName))
}
