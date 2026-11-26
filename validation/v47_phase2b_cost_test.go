package validation

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// Opt-in audit of the existing v46.5 VALID lists, never a replacement baseline.
func TestV47Phase2bCost(t *testing.T) {
	dest := os.Getenv("V47_COST_OUTPUT")
	if dest == "" {
		t.Skip("set V47_COST_OUTPUT for corpus cost audit")
	}
	b, err := os.ReadFile("../workspace/inv/valid.original.list")
	if err != nil {
		t.Fatal(err)
	}
	type row struct {
		Path     string   `json:"path"`
		Valid    bool     `json:"valid"`
		Families []string `json:"families"`
	}
	out, err := os.Create(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	for _, path := range strings.Fields(string(b)) {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		report, res := CheckEntailmentGate(string(data))
		r := row{Path: path, Valid: res.Passed}
		seen := map[string]bool{}
		for _, s := range report.Steps {
			if s.Refusal != nil && strings.HasPrefix(s.Refusal.Rule, "amb.") && !seen[s.Refusal.Rule] {
				seen[s.Refusal.Rule] = true
				r.Families = append(r.Families, s.Refusal.Rule)
			}
		}
		if err := json.NewEncoder(out).Encode(r); err != nil {
			t.Fatal(err)
		}
	}
}
