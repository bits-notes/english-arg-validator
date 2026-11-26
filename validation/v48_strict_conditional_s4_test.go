package validation

import "testing"

func TestV48StrictS4ConditionalGuard(t *testing.T) {
	for _, tc := range []struct {
		text string
		want bool
	}{
		{"1. The street is wet.\n| 2. Suppose the rain falls.\n| 3. Therefore, the street is wet. [1]\n4. Therefore, if the rain falls, then the street is wet. [2-3]", false},
		{"1. If Alice sleeps, then Leah sleeps.\n2. Alice sleeps.\n3. Therefore, Leah sleeps. [1,2]", true},
		{"1. If Alice sleeps, then Leah sleeps.\n2. Leah does not sleep.\n3. Therefore, Alice does not sleep. [1,2]", true},
	} {
		report, r := CheckStrictGate(tc.text, EntailmentGateOptions{})
		if r.Passed != tc.want {
			t.Fatalf("%s: %s", tc.text, r.Message)
		}
		if !tc.want && report.Steps[len(report.Steps)-1].Refusal.Rule != "cond.fol_conditional_proof" {
			t.Fatal(report)
		}
	}
}
