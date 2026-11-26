package validation

import "testing"

// v47.9.9 by-hand (design review, r16 claude/007): the cited-disjunct exemption covers only upward-monotone place/time tails.
func TestV4799BCitedTailExemption(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		valid      bool
	}{
		{"r16_claude_007_because", "1. Bob dances because Carol sings.\n2. Therefore, Alice sleeps or Bob dances because Carol sings. [1]", false},
		{"cited_time_pp", "1. Bob dances in the morning.\n2. Therefore, Alice sleeps or Bob dances in the morning. [1]", true},
		{"cited_place_pp", "1. Bob dances in Paris.\n2. Therefore, Alice sleeps or Bob dances in Paris. [1]", true},
		{"conj_because", "1. Alice sleeps.\n2. Bob dances because Carol sings.\n3. Therefore, Alice sleeps and Bob dances because Carol sings. [1,2]", false},
		// Writer-bench regression (neon/multiple-independent-01): possessive definite subjects are allowed; quantified
		// possessors are not; "both" is not the subject.
		{"possessive_definite", "1. The library's extension sleeps.\n2. Bob dances.\n3. Therefore, both the library's extension sleeps and (Bob dances). [1,2]", true},
		{"possessive_quantified", "1. Every student's dog sleeps.\n2. Bob dances.\n3. Therefore, both every student's dog sleeps and (Bob dances). [1,2]", false},
		{"grouped_because", "1. Bob dances because Carol sings.\n2. Therefore, Alice sleeps or (Bob dances because Carol sings). [1]", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, v := CheckEntailmentGate(tc.text)
			if v.Passed != tc.valid {
				t.Fatalf("want valid=%v: %s", tc.valid, v.Message)
			}
		})
	}
}
