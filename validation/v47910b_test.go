package validation

import "testing"

// v47.9.10 by-hand (design review, r17 OD): the cited place/time exemption needs a BARE tail. Only the head verb, or a plain
// predicate with no adverb, may come before the place/time phrase. claude/064 ("merely") is hole 31.
func TestV47910BBareCitedTail(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		valid      bool
	}{
		{"r17_claude_064_merely", "1. Bob dances merely.\n2. Therefore, Alice sleeps or Bob dances merely. [1]", false},
		{"simply", "1. Bob dances simply in the garden.\n2. Therefore, Alice sleeps or Bob dances simply in the garden. [1]", false},
		{"purely", "1. Bob dances purely in the morning.\n2. Therefore, Alice sleeps or Bob dances purely in the morning. [1]", false},
		// An adverb on no list is still not bare: the positive check refuses it.
		{"unlisted_adverb", "1. Bob dances wildly in the garden.\n2. Therefore, Alice sleeps or Bob dances wildly in the garden. [1]", false},
		{"bare_pp", "1. Bob dances in the garden.\n2. Therefore, Alice sleeps or Bob dances in the garden. [1]", true},
		{"bare_adverb", "1. Bob dances upstairs.\n2. Therefore, Alice sleeps or Bob dances upstairs. [1]", true},
		{"copular_bare", "1. Bob is happy in the garden.\n2. Therefore, Alice sleeps or Bob is happy in the garden. [1]", true},
		{"grouped_merely", "1. Bob dances merely.\n2. Therefore, Alice sleeps or (Bob dances merely). [1]", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, v := CheckEntailmentGate(tc.text)
			if v.Passed != tc.valid {
				t.Fatalf("want valid=%v: %s", tc.valid, v.Message)
			}
		})
	}
}
