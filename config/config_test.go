package config

import (
	"encoding/json"
	"testing"
)

func TestEmbeddedTables(t *testing.T) {
	var journals map[string]string
	if err := json.Unmarshal(JournalAbbreviations, &journals); err != nil {
		t.Fatalf("journal table: %v", err)
	}
	var mapping struct {
		Candidates []struct {
			Source      string `json:"source"`
			Replacement string `json:"replacement"`
		} `json:"candidate_character_mappings"`
	}
	if err := json.Unmarshal(FilenameTitleMapping, &mapping); err != nil {
		t.Fatalf("character table: %v", err)
	}
	for _, c := range mapping.Candidates {
		if c.Source == "/" && c.Replacement == "[solidus]" {
			return
		}
	}
	t.Error("the character table has no entry that maps / to [solidus]")
}
