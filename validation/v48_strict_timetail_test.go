package validation

import "testing"

// Closed time heads on the reviewed place/time tail parse in strict (design review 11/24: "Bob dances in the morning" was
// refused as an unknown word). The tail stays inside the atom, so a different time is a different predicate.
func TestV48StrictTimeTail(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		valid      bool
	}{
		{"morning MP", "Names: Bob\n1. If Bob dances in the morning, then Bob is happy.\n2. Bob dances in the morning.\n3. Therefore, Bob is happy. [1,2]", true},
		{"winter universal", "Names: Tweety\n1. Every bird sings in the winter.\n2. Tweety is a bird.\n3. Therefore, Tweety sings in the winter. [1,2]", true},
		{"tail is part of the predicate", "Names: Bob\n1. Bob dances in the morning.\n2. Therefore, Bob dances in the evening. [1]", false},
		{"tail cannot be dropped", "Names: Bob\n1. Bob dances in the morning.\n2. Therefore, Bob dances. [1]", false},
		{"unlisted time head still refused", "Names: Bob\n1. Bob dances in the springtime.\n2. Therefore, Bob dances in the springtime. [1]", false},
		{"open modifier still refused", "Names: Bob\n1. Bob dances in the early morning.\n2. Therefore, Bob dances in the early morning. [1]", false},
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
