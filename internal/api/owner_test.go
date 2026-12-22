package api

import (
	"strings"
	"testing"
)

// The file system ignores case, so an ID in capitals would open the same file.
func TestOwnerRefusesCapitals(t *testing.T) {
	paper, suffix := strings.Repeat("a1", 32), strings.Repeat("b2", 16)
	if got, err := owner(paper + "-" + suffix); err != nil || got != paper {
		t.Fatal(got, err)
	}
	for _, id := range []string{paper + "-" + strings.ToUpper(suffix), strings.ToUpper(paper) + "-" + suffix} {
		if _, err := owner(id); err == nil {
			t.Errorf("accepted %s", id)
		}
	}
}
