package validation

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// Frozen dcaa213 verdicts for every workspace brief and testdata fence,
// plus the exact (unmodified) bytes of all thirty specified r17 hits.
func TestV47910Fences(t *testing.T) {
	b, e := os.ReadFile("testdata/v47910_fences.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Sources   []string
		Text      string
		BaseValid bool
		Valid     bool
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	for _, row := range rows {
		t.Run(strings.Join(row.Sources, ";"), func(t *testing.T) {
			r, v := CheckEntailmentGate(row.Text)
			if v.Passed != row.Valid {
				t.Fatalf("want %v baseline %v: %s / %v", row.Valid, row.BaseValid, v.Message, docRules(r))
			}
			if !row.BaseValid && v.Passed {
				t.Fatal("refusal became VALID")
			}
			if row.BaseValid && !row.Valid {
				want := "cond.coordination_grouping"
				if strings.Contains(row.Text, "then Bob") {
					want = "cond.modus_tollens"
				}
				if !strings.Contains(strings.Join(docRules(r), " "), want) {
					t.Fatalf("want refusal %s: %v", want, docRules(r))
				}
			}
		})
	}
}
