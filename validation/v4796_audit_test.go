package validation

import (
	"encoding/json"
	"os"
	"testing"
)

// Explicit opt-in snapshot of the bounded brief/testdata fences, never a corpus sweep.
func TestV4796Audit(t *testing.T) {
	out := os.Getenv("V4796_AUDIT")
	if out == "" {
		t.Skip("bounded release audit")
	}
	raw, err := os.ReadFile("../workspace/v4796-input.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Source string
		Number int
		Text   string
		Valid  bool
		Rules  []string
	}
	if err = json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	for i := range rows {
		r, v := CheckEntailmentGate(rows[i].Text)
		rows[i].Valid = v.Passed
		rows[i].Rules = docRules(r)
	}
	raw, err = json.MarshalIndent(rows, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(out, raw, 0644); err != nil {
		t.Fatal(err)
	}
}
