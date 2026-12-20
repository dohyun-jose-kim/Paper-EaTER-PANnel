package protocol

import (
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
