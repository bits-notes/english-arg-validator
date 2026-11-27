package validation

import (
	"strings"
	"testing"
)

func TestV4881MultiClause(t *testing.T) {
	for _, p := range []string{"is happy; Alice smiles", "is happy: Alice smiles", "is happy?", "is happy!", "is happy. Alice smiles", "is happy.", "is happy — Alice smiles", "is happy – Alice smiles", "is happy - Alice smiles", "is happy--Alice smiles", "Alice runs, Carol walks", "Alice sings Carol dances", "The mechanic cleaned the chain, the driver tested the brakes"} {
		if !sealMultiClause(p) {
			t.Errorf("missed %q", p)
		}
	}
	for _, p := range []string{"believes that Alice left", "believes that Alice read", "The claim that Alice sings is true", "wants to be happy", "U.S. policy", "e.g. Alice", "2.5", "is happy " + strings.Repeat("very ", 100) + "happy"} {
		if sealMultiClause(p) {
			t.Errorf("exempt payload %q", p)
		}
	}
	for _, p := range []string{"Proposition (e) is true", "Rate risk is temporary and correctable after the fact", "The inhibitor blocked enzyme Q in these samples", "The trail crosses a shallow creek on flat stones", "the council has already ruled out traffic restriction", "Any action on this breach had to be commenced no later than March 4, 2023", "traffic restriction is off the table", "Low grasses and gray boulders dominate the exposed slope"} {
		if sealMultiClause(p) {
			t.Errorf("single finite clause %q", p)
		}
	}
	for _, p := range []string{"costs 2.5 dollars", "is from the U.S. embassy", "is e.g. happy", "believes that Alice sings and Carol dances", "wants to sing", "has been registered", "was carefully registered", "will leave", "is a further nonphysical component with a very long descriptive opaque predicate and no length cap", "has a permit", "is a record", "is happy and rich"} {
		if sealMultiClause(p) {
			t.Errorf("false positive %q", p)
		}
	}
	for _, p := range []string{"is proud of own work", "admires Bob", "is happy on paper", "Bob is happy", "has an entry pass", "leaves upon request", "likes own work", "reads three books", "Freezing rain will fall overnight", "has a proposal with many pages", "is registered and approved", "will sing and dance", "wants to sing and dance"} {
		if sealMultiClause(p) {
			t.Errorf("nominal/name false positive %q", p)
		}
	}
	for _, mode := range []string{"strict", "loose"} {
		for _, statement := range []string{`Alice [sings; Carol dances]`, `"Alice sings, Carol dances"`} {
			text := "1. " + statement + ".\n2. Therefore, " + statement + ". [1]"
			r, result := CheckEntailmentGate(text, EntailmentGateOptions{Mode: mode})
			if result.Passed || !v4881Rule(r, sealMultiClauseRule, 1) {
				t.Errorf("%s %q: %+v %s", mode, text, r, result.Message)
			}
		}
		for _, statement := range []string{`Alice [costs 2.5 dollars]`, `Alice [is from the U.S. embassy]`, `Alice [believes that Carol sings]`, `Alice [wants to sing]`, `"Alice wants to sing"`, `"Alice believes that Carol left"`, `"Alice has 2.5 dollars"`, `"Alice is from the U.S. embassy"`} {
			_, result := CheckEntailmentGate("1. "+statement+".\n2. Therefore, "+statement+". [1]", EntailmentGateOptions{Mode: mode})
			if !result.Passed {
				t.Errorf("%s control %s: %s", mode, statement, result.Message)
			}
		}
	}
}
func v4881Rule(r EntailmentGateReport, rule string, step int) bool {
	for _, s := range r.Steps {
		if s.Step == step && s.Refusal != nil && s.Refusal.Rule == rule {
			return true
		}
	}
	return false
}
func TestV4881Noop(t *testing.T) {
	for _, mode := range []string{"strict", "loose"} {
		for _, body := range []string{
			"1. (\"Alice smiles\") and (Alice is happy).\n2. Therefore, Alice is happy. [1]",
			"1. \"Alice smiles\".\n2. Alice is happy.\n3. Therefore, (\"Alice smiles\") and (Alice is happy). [1,2]\n4. Therefore, Alice is happy. [3]",
		} {
			r, result := CheckEntailmentGate(body, EntailmentGateOptions{Mode: mode})
			step := 1
			if strings.Contains(body, "4.") {
				step = 3
			}
			if result.Passed || !v4881Rule(r, sealNoopConjunctRule, step) {
				t.Errorf("%s: %+v %s", mode, r, result.Message)
			}
		}
		for _, body := range []string{
			"1. (\"Alice smiles\") and (Alice is happy).\n2. Therefore, \"Alice smiles\". [1]",
			"1. (\"Alice smiles\") and (Alice is happy).\n2. Therefore, Alice is happy. [1]\n3. Therefore, \"Alice smiles\". [1]",
			"1. \"Alice smiles\".\n2. Alice is happy.\n3. Therefore, (\"Alice smiles\") and (Alice is happy). [1,2]",
		} {
			r, result := CheckEntailmentGate(body, EntailmentGateOptions{Mode: mode})
			if mode == "strict" && !result.Passed || v4881Rule(r, sealNoopConjunctRule, 1) || v4881Rule(r, sealNoopConjunctRule, 3) {
				t.Errorf("%s control: %s", mode, result.Message)
			}
		}
	}
}
