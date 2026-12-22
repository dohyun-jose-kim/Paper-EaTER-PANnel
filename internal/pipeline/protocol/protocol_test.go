package protocol

import (
	"strings"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"os"
	"path/filepath"
	"testing"
)

func TestEmbeddedPromptsMatchTrackedFiles(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "00_Bechmarking-History--putative", "000_2-PUTATIVE--standard-protocol-for-LLM-Feeding", "PROMPT-LOOP", "prompts")
	for name, embedded := range map[string]string{PromptVersion + "-base.md": base, "input-codex.md": inputCodex, "input-agy.md": inputAgy} {
		tracked, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if string(tracked) != embedded {
			t.Errorf("%s differs from the tracked prompt file", name)
		}
	}
}

func TestPromptWith(t *testing.T) {
	pages := []string{"a\r\nb", "c"}
	for _, c := range []cli.Name{cli.Codex, cli.Agy} {
		if Prompt(c, pages) != PromptWith(c, pages, nil) {
			t.Errorf("%s: nil custom differs from Prompt", c)
		}
		add := PromptWith(c, pages, &Custom{Mode: "add", Text: "Be brief."})
		if !strings.Contains(add, fill(map[bool]string{true: inputCodex, false: inputAgy}[c == cli.Codex])) || !strings.Contains(add, "\n\n# Additional instructions\n\nBe brief.") {
			t.Errorf("%s: add output wrong", c)
		}
		if c == cli.Codex != strings.Contains(add, "BEGIN TEXT LAYER") {
			t.Errorf("%s: text layer", c)
		}
		rep := PromptWith(c, pages, &Custom{Mode: "replace", Text: "HEAD\n{{INPUT_SECTION}}\nTAIL"})
		if !strings.HasPrefix(rep, "HEAD\n") || strings.Contains(rep, "{{") || strings.Contains(rep, "Additional instructions") {
			t.Errorf("%s: replace output wrong: %q", c, rep)
		}
		noPH := PromptWith(c, pages, &Custom{Mode: "replace", Text: "ONLY"})
		if !strings.HasPrefix(noPH, "ONLY\n\n") || strings.Contains(noPH, "{{") || len(noPH) <= len("ONLY\n\n") {
			t.Errorf("%s: replace without placeholder wrong", c)
		}
	}
	for _, bad := range []Custom{{Mode: "add", Text: " \n"}, {Mode: "x", Text: "a"}, {Mode: "add", Text: strings.Repeat("a", MaxCustomBytes+1)}} {
		if bad.Validate() == nil {
			t.Errorf("accepted %q", bad.Mode)
		}
	}
	if Base() != base || !strings.Contains(Base(), "{{INPUT_SECTION}}") {
		t.Error("Base")
	}
}
