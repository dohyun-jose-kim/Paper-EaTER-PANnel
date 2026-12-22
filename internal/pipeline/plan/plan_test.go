package plan

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/protocol"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/transcript"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
)

func TestExplicitCounts(t *testing.T) {
	for _, tc := range []struct {
		routes, repeats int
		ok              bool
	}{{0, 1, false}, {1, 0, false}, {1, 1, true}, {1, 3, true}, {3, 1, true}, {1, 5, true}, {2, 1, false}, {3, 3, false}, {1, -1, false}} {
		c := Config{Routes: make([]Route, tc.routes), Repeats: tc.repeats}
		if err := c.validateCounts(); (err == nil) != tc.ok {
			t.Errorf("%+v: %v", tc, err)
		}
	}
}

func TestBuildRejectsInvalidProfileBeforeImport(t *testing.T) {
	cfg := Config{Repeats: 1, Routes: []Route{{Profile: cli.Profile{CLI: cli.Codex, Model: "-option"}}}}
	if _, err := Build(t.Context(), t.TempDir(), "missing.pdf", cfg); err == nil || err.Error() != "invalid model" {
		t.Fatal(err)
	}
}

func TestCallContract(t *testing.T) {
	for _, name := range []string{"pdfinfo", "pdftotext", "pdftoppm"} {
		if _, err := exec.LookPath(name); err != nil {
			t.Skip("poppler not installed")
		}
	}
	// A synthetic PDF of the protocol scripts (D23).
	pdf := filepath.Join("..", "..", "..", "00_Bechmarking-History--putative", "000_2-PUTATIVE--standard-protocol-for-LLM-Feeding", "SCRIPTS-without-LLM", "fixtures", "cropbox-offset-and-rotate-90.pdf")
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name    string
		cli     cli.Name
		repeats int
		schema  string
		inputs  []string
	}{
		{"codex", cli.Codex, 1, scheduler.MarkdownSchema, []string{"page-001.png"}},
		{"claude", cli.Claude, 1, scheduler.MarkdownSchema, []string{"paper.pdf"}},
		{"votes", cli.Codex, 3, "ev02-page-transcriptions/v2", []string{"paper.pdf", "paper.txt"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			d, err := Build(t.Context(), root, pdf, Config{RunID: "run", Repeats: tc.repeats, Routes: []Route{{Profile: cli.DefaultProfiles[tc.cli], Executable: executable}}})
			if err != nil {
				t.Fatal(err)
			}
			if len(d.Plan.Calls) != tc.repeats {
				t.Fatalf("%d calls", len(d.Plan.Calls))
			}
			for _, c := range d.Plan.Calls {
				// The scheduler gate requires the staged files to equal the manifest.
				staged, err := os.ReadDir(filepath.Join(root, c.Dir))
				if err != nil {
					t.Fatal(err)
				}
				var names []string
				for _, f := range staged {
					fp, err := paperfs.FingerprintFile(filepath.Join(root, c.Dir, f.Name()))
					if err != nil || fp.SHA256 != c.Inputs[f.Name()] {
						t.Fatalf("%s: %v", f.Name(), err)
					}
					names = append(names, f.Name())
				}
				if !slices.Equal(names, tc.inputs) || len(c.Inputs) != len(names) || c.SchemaVersion != tc.schema || len(c.Evidence) != d.Plan.PageCount {
					t.Fatalf("inputs %v, schema %s", names, c.SchemaVersion)
				}
				if !c.Markdown() {
					if c.Prompt != transcript.WholePrompt || string(c.Schema) != transcript.WholeSchema || c.PromptVersion != c.SchemaVersion || len(c.Images) != 0 {
						t.Fatal("the JSON contract changed")
					}
					continue
				}
				if c.PromptVersion != "p011" || len(c.Schema) != 0 || strings.Contains(c.Prompt, "{{") {
					t.Fatalf("prompt %s, schema %s", c.PromptVersion, c.Schema)
				}
				if tc.cli == cli.Codex {
					if !slices.Equal(c.Images, names) || c.Evidence[0].ImageDigest != c.Inputs[names[0]] || !strings.Contains(c.Prompt, "\n\nBEGIN TEXT LAYER\n<!-- page 1 -->\n") || !strings.HasSuffix(c.Prompt, "\nEND TEXT LAYER\n\n") {
						t.Fatal("codex needs the page images and the text layer")
					}
				} else if len(c.Images) != 0 || strings.Contains(c.Prompt, "\nBEGIN TEXT LAYER\n") || !strings.Contains(c.Prompt, "`paper.pdf`") {
					t.Fatal("claude reads paper.pdf")
				}
			}
		})
	}
}

func TestCustomPrompt(t *testing.T) {
	for _, name := range []string{"pdfinfo", "pdftotext", "pdftoppm"} {
		if _, err := exec.LookPath(name); err != nil {
			t.Skip("poppler not installed")
		}
	}
	pdf := filepath.Join("..", "..", "..", "00_Bechmarking-History--putative", "000_2-PUTATIVE--standard-protocol-for-LLM-Feeding", "SCRIPTS-without-LLM", "fixtures", "cropbox-offset-and-rotate-90.pdf")
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	route := []Route{{Profile: cli.DefaultProfiles[cli.Claude], Executable: executable}}
	custom := &protocol.Custom{Mode: "add", Text: "Be brief.", Name: "Brief"}
	d, err := Build(t.Context(), t.TempDir(), pdf, Config{RunID: "run", Repeats: 1, Routes: route, Custom: custom})
	if err != nil {
		t.Fatal(err)
	}
	c := d.Plan.Calls[0]
	if c.PromptMode != "add" || c.PromptName != "Brief" || c.PromptText != "Be brief." || c.PromptVersion != protocol.PromptVersion || !strings.Contains(c.Prompt, "# Additional instructions") {
		t.Fatalf("%+v", c)
	}
	if _, err := Build(t.Context(), t.TempDir(), pdf, Config{RunID: "run", Repeats: 3, Routes: []Route{route[0]}, Custom: custom}); err == nil {
		t.Error("a custom prompt on the JSON path was accepted")
	}
	if _, err := Build(t.Context(), t.TempDir(), pdf, Config{RunID: "run", Repeats: 1, Routes: route, Custom: &protocol.Custom{Mode: "add", Text: " "}}); err == nil {
		t.Error("an empty prompt was accepted")
	}
}
