package validation

import (
	"context"
	"encoding/json"
	"os"
	"testing"
)

// pb's 11/21 ruling: literal quantifiers include the subject. Only cases
// refused solely by amb.object-domain in the v47.2.1 CLI become VALID.
func TestV473ObjectDomainLiteralControls(t *testing.T) {
	data, err := os.ReadFile("testdata/v473_object_domain.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, Text string
		Rules      []string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			syntax := (numberedArgumentSyntaxValidator{}).Validate(context.Background(), tc.Text)
			if len(tc.Rules) == 0 {
				// These old gate-only fixtures had unused premises; never call them VALID.
				if syntax.Passed {
					t.Fatal("unused-premise syntax refusal lost")
				}
				return
			}
			if !syntax.Passed {
				t.Fatal(syntax.Message)
			}
			report, res := CheckEntailmentGate(tc.Text)
			want := len(tc.Rules) == 1 && tc.Rules[0] == "amb.object-domain"
			if res.Passed != want {
				t.Fatalf("want valid=%v: %s", want, res.Message)
			}
			if !want {
				found := false
				for _, step := range report.Steps {
					if step.Refusal != nil && step.Refusal.Rule == "amb.quantifier-order" {
						found = true
					}
				}
				if !found {
					t.Fatal("quantifier-order refusal lost")
				}
			}
		})
	}
}
