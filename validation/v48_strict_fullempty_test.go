package validation

import "testing"

// "full" and "empty" are excluded from the adjective lexicon for their quantity uses; strict accepts them only as a bare
// copular predicate (design review 11/24 adjective review).
func TestV48StrictFullEmptyPredicative(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		valid      bool
	}{
		{"full MP", "Nouns: tank, pump\n1. If the tank is full, then the pump is off.\n2. The tank is full.\n3. Therefore, the pump is off. [1,2]", true},
		{"empty universal", "Nouns: jar\n1. Every jar is empty.\n2. Therefore, every jar is empty. [1]", true},
		{"full is not empty", "Nouns: tank\n1. The tank is full.\n2. Therefore, the tank is empty. [1]", false},
		{"attributive refused", "Nouns: tank\n1. Every full tank is heavy.\n2. Therefore, every full tank is heavy. [1]", false},
		{"measure refused", "Nouns: tank\n1. The tank is half full.\n2. Therefore, the tank is half full. [1]", false},
		{"full of refused", "Nouns: tank\n1. The tank is full of water.\n2. Therefore, the tank is full of water. [1]", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, syn := strictNumberedArgumentResult(tc.text)
			_, v := CheckEntailmentGate(tc.text, EntailmentGateOptions{Mode: "strict"})
			if (syn && v.Passed) != tc.valid {
				t.Fatalf("want valid=%v (syntax %v, gate %v): %s", tc.valid, syn, v.Passed, v.Message)
			}
		})
	}
}
