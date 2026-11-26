package validation

import (
	"testing"
)

func ambHas(s, family string) bool {
	for _, f := range ambDetect(s) {
		if f == "amb."+family {
			return true
		}
	}
	return false
}
func TestV47R1bBoundaries(t *testing.T) {
	tests := []struct {
		s, f string
		want bool
	}{
		{"Every student does not greet Patel", "quantifier-negation", true},
		{"Every student is not necessarily awake", "quantifier-negation", true},
		{"Not every student is awake", "quantifier-negation", false},
		{"Every student is such that it is not the case that that student is awake", "quantifier-negation", false},
		{"Both Leah is happy and Patel is rich if the lamp is lit", "conjunction-modifier", true},
		{"If the room is warm, then Leah is happy and Patel is rich, perhaps", "conjunction-modifier", true},
		{"Leah is happy and Patel is rich according to Patel", "conjunction-modifier", true},
		{"Leah is happy and Patel is rich, allegedly", "conjunction-modifier", true},
		{"If the lamp is lit, then both Leah is happy and Patel is rich", "conjunction-modifier", false},
		{"Both Leah is happy and (Patel is rich if the lamp is lit)", "conjunction-modifier", false},
		{"Both (Leah is happy when the lamp is lit) and (Patel is rich when the lamp is lit)", "conjunction-modifier", false},
		{"When the lamp is lit, Leah is happy and Patel is rich", "conjunction-modifier", false},
		{"(Leah is happy and Patel is rich if the lamp is lit)", "conjunction-modifier", true},
		{"No robot is watching something", "negative-indefinite", true},
		{"No robot is taller than someone", "negative-indefinite", true},
		{"No robot is afraid of a dog", "negative-indefinite", true},
		{"Ada doesn’t watch something", "negative-indefinite", true},
		{"Ada cannot watch somebody", "negative-indefinite", true},
		{"No robot sleeps", "negative-indefinite", false},
		{"Some thing is such that no robot is watching that thing", "negative-indefinite", false},
		{"At least 3 labs carried the piano", "collective-plural", true},
		{"At most two unfamiliar entities exist", "collective-plural", true},
		{"Exactly 3 labs individually carried the piano", "collective-plural", false},
		{"Each lab carried the piano", "collective-plural", false},
	}
	for _, tt := range tests {
		if got := ambHas(tt.s, tt.f); got != tt.want {
			t.Errorf("%s: %q got %v want %v", tt.f, tt.s, got, tt.want)
		}
	}
}
