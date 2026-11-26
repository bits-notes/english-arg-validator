package validation

import (
	"encoding/json"
	"os"
	"testing"
)

// Portable to ea5ce38: compare original subject-restrictor decisions, not
// just the new predicate-relative acceptance. No new helper is called here.
func TestV479Fix2SubjectAudit(t *testing.T) {
	output := os.Getenv("V479_FIX2_SUBJECT_OUTPUT")
	if output == "" {
		t.Skip("set V479_FIX2_SUBJECT_OUTPUT")
	}
	p := allStrictRules()
	type row struct {
		NP       string
		Consumed int
		Bare     bool
		Valid    bool
		Rules    []string
	}
	rows := []row{}
	for prep := range v479NominalPrepositions {
		for _, marker := range []string{"which", "whom"} {
			for _, body := range []string{"the mayor works", "the mayor works in the main", "the mayor probably works", "the mayor", "the inhibitor blocked the enzyme", "the inhibitor occupied the archive"} {
				np := "person " + prep + " " + marker + " " + body
				words := v477Words.FindAllString(np, -1)
				premise := "Every " + np + " is rich"
				text := "1. " + premise + ".\n2. Alice is a " + np + ".\n3. Therefore, Alice is rich. [1,2]"
				report, result := CheckEntailmentGate(text)
				rows = append(rows, row{np, p.v479NPMode(words, "", 0, true), p.v479BarePredicate(premise), result.Passed, docRules(report)})
			}
		}
	}
	b, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(output, b, 0600); err != nil {
		t.Fatal(err)
	}
}
