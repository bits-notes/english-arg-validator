package validation

import (
	"encoding/json"
	"os"
	"testing"
)

func TestV479RouteClassification(t *testing.T) {
	for _, form := range []string{"universal syllogism", "universal negative syllogism", "universal modus tollens", "schematic conjunctive modus ponens", "FOL universal instantiation", "distribution", "counting subset", "description substitution", "new predicate route"} {
		if !v479ConsumesPredicate(form) {
			t.Errorf("consumer bypasses guard: %s", form)
		}
	}
	for _, form := range []string{"self-entailment", "modus ponens", "conjunction elimination", "FOL reiteration", "FOL modus ponens", "conditional proof", "FOL proof by cases", "modus ponens (necessitation)"} {
		if v479ConsumesPredicate(form) {
			t.Errorf("opaque reuse treated as predicate consumption: %s", form)
		}
	}
	if path := os.Getenv("V479_ROUTES_OUTPUT"); path != "" {
		rows := map[string]bool{}
		for _, form := range EntailmentGateForms() {
			rows[form] = v479ConsumesPredicate(form)
		}
		b, err := json.MarshalIndent(rows, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(path, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
}
