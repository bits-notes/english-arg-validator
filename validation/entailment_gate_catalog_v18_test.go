package validation

import "testing"

// Catalog v18 makes parentheses alone the biconditional-side scaffold. A
// leading "it is the case that" is the ordinary wrapper and may precede it;
// "it holds that" is ordinary text with no special meaning.

func TestCatalogV18ParenthesizedBiconditionalSides(t *testing.T) {
	refused := map[string]strictRefusal{
		"TestCatalogV18ParenthesizedBiconditionalSides/bare_parentheses":                  {"cond.biconditional_modus_ponens", "cond.biconditional_modus_ponens"},
		"TestCatalogV18ParenthesizedBiconditionalSides/wrapped_in_it_is_the_case_that":    {"cond.biconditional_modus_ponens", "cond.biconditional_modus_ponens"},
		"TestCatalogV18ParenthesizedBiconditionalSides/unparenthesized_reading_unchanged": {"cond.modus_ponens", "cond.modus_ponens"},
	}
	tests := []struct {
		name, argument, wantForm string
	}{
		{"factual bare parentheses", `1. (The street is wet) if and only if (the city is prepared).
2. The street is wet.
3. Therefore, the city is prepared. [1,2]`, "biconditional modus ponens"},
		{"factual wrapped parentheses", `1. It is the case that (the street is wet) if and only if (the city is prepared).
2. The street is wet.
3. Therefore, the city is prepared. [1,2]`, "biconditional modus ponens"},
		{"factual unparenthesized sides", `1. The street is wet if and only if the city is prepared.
2. The street is wet.
3. Therefore, the city is prepared. [1,2]`, "biconditional modus ponens"},
		{"bare parentheses", `1. (If the rain falls, then the street is wet) if and only if (the city is prepared).
2. If the rain falls, then the street is wet.
3. Therefore, the city is prepared. [1,2]`, "biconditional modus ponens"},
		{"wrapped in it is the case that", `1. It is the case that (if the rain falls, then the street is wet) if and only if (the city is prepared).
2. If the rain falls, then the street is wet.
3. Therefore, the city is prepared. [1,2]`, "biconditional modus ponens"},
		{"wrapper and bare spellings are the same clause", `1. It is the case that (if the rain falls, then the street is wet) if and only if (the city is prepared).
2. Therefore, (if the rain falls, then the street is wet) if and only if (the city is prepared). [1]`, "self-entailment"},
		{"unparenthesized reading unchanged", `1. If the rain falls, then the street is wet if and only if the city is prepared.
2. The rain falls.
3. Therefore, the street is wet if and only if the city is prepared. [1,2]`, "modus ponens"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if listedStrictRefusal(t, tc.argument, refused) {
				return
			}
			report, result := CheckEntailmentGate(tc.argument)
			if !report.Passed || !result.Passed {
				t.Fatalf("rejected: %s\n%s", result.Message, tc.argument)
			}
			if got := report.Steps[len(report.Steps)-1].Form; got != tc.wantForm {
				t.Fatalf("form = %q, want %q", got, tc.wantForm)
			}
		})
	}
}

func TestCatalogV18ItHoldsThatIsOrdinaryText(t *testing.T) {
	for _, argument := range []string{
		`1. It holds that the rain falls.
2. Therefore, the rain falls. [1]`,
		`1. It holds that (if the rain falls, then the street is wet) if and only if (the city is prepared).
2. If the rain falls, then the street is wet.
3. Therefore, the city is prepared. [1,2]`,
	} {
		if report, _ := CheckEntailmentGate(argument); report.Passed {
			t.Errorf("\"it holds that\" treated as special:\n%s", argument)
		}
	}
}
