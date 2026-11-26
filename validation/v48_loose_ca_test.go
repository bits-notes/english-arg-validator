package validation

import (
	"os"
	"path/filepath"
	"testing"
)

// design review (11/24, loose harness dry run): coordination after an embedded clause (the v47.9.10 CA rule) is REFUSED in
// loose. The split reading moves a clause boundary out of a that-clause/complement. Same-level grouping still warns.
func TestV48LooseEmbeddedClauseRefused(t *testing.T) {
	for _, n := range []string{"006", "036", "037", "038", "058", "059"} {
		data, err := os.ReadFile(filepath.Join(corporaRoot(t), "bar-rounds", "r17", "codexA", "attempts", n+".txt"))
		if err != nil {
			t.Skip("bar-round attempts not available")
		}
		if _, v := CheckEntailmentGate(string(data), EntailmentGateOptions{Mode: "loose"}); v.Passed {
			t.Errorf("r17/codexA/%s certified in loose; CA must be refused", n)
		}
	}
	for _, tc := range []struct {
		text string
		pass bool
	}{
		{"1. Alice's claim is that Carol sleeps and Bob dances.\n2. Therefore, Bob dances. [1]", false},
		{"1. The rumor is that Carol sleeps and Bob dances.\n2. Therefore, Bob dances. [1]", false},
		// Explicit grouping removes the issue.
		{"1. (Alice's claim is that Carol sleeps) and (Bob dances).\n2. Therefore, Bob dances. [1]", true},
		// Same-level grouping still warns.
		{"1. Bob dances wildly in the garden.\n2. Therefore, Alice sleeps or Bob dances wildly in the garden. [1]", true},
	} {
		if _, v := CheckEntailmentGate(tc.text, EntailmentGateOptions{Mode: "loose"}); v.Passed != tc.pass {
			t.Errorf("%q: loose passed=%v, want %v", tc.text, v.Passed, tc.pass)
		}
	}
}
