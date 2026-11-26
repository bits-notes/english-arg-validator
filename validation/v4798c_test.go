package validation

import "testing"

// v47.9.8 part 3 (design review): only the last operand's trailing adjunct needs grouping; by-agents and governed
// complements are exempt; bare locative adverbs are plain place tails.
func TestV4798CNarrowing(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		valid      bool
	}{
		{"first_by_agent", "1. The lease is signed by Mira.\n2. The inspection passes.\n3. Therefore, the lease is signed by Mira and the inspection passes. [1,2]", true},
		{"first_governed", "1. Nadia is eligible for the fellowship.\n2. Bob sleeps.\n3. Therefore, both Nadia is eligible for the fellowship and (Bob sleeps). [1,2]", true},
		{"last_pp_still_refused", "1. Alice sleeps.\n2. Bob dances in the morning.\n3. Therefore, Alice sleeps and Bob dances in the morning. [1,2]", false},
		{"locative_adverb_mt", "1. If the permit was denied, then Bob sleeps indoors.\n2. It is not the case that Bob sleeps indoors.\n3. Therefore, it is not the case that the permit was denied. [1,2]", true},
		{"certainty_noun_r15_codexA_012", "1. If Alice is rich, then Bob is a certainty.\n2. It is not the case that Bob is a certainty.\n3. Therefore, it is not the case that Alice is rich. [1,2]", false},
		{"outside_the_law_pp", "1. If Alice is happy, then Bob sleeps outside the law.\n2. It is not the case that Bob sleeps outside the law.\n3. Therefore, it is not the case that Alice is happy. [1,2]", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, v := CheckEntailmentGate(tc.text)
			if v.Passed != tc.valid {
				t.Fatalf("want valid=%v: %s", tc.valid, v.Message)
			}
		})
	}
}
