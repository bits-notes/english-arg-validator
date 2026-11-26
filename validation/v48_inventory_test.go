package validation

import (
	"os"
	"strings"
	"testing"
)

func TestV48InventoryCoverage(t *testing.T) {
	raw, err := os.ReadFile("../workspace/v48-precert-families.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for id := range docsRuleIDs(t) {
		if strings.HasPrefix(id, "input.") || id == "scope" || id == "decl.token" {
			continue
		}
		if !strings.Contains(text, "| "+id+" |") {
			t.Errorf("missing refusal %q", id)
		}
	}
	for _, note := range strictNotes {
		if !strings.Contains(text, "| "+note.ID+" | "+note.Since+" |") {
			t.Errorf("missing catalog since: %s", note.ID)
		}
	}
}
