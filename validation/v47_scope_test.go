package validation

import "testing"

func TestV47ScopeDoesNotChooseAmbiguousReading(t *testing.T) {
	for _, tt := range []struct {
		s, f string
		want bool
	}{
		{"Alice is not happy or Bob is rich", "negative-coordination", true},
		{"Alice sees the dog that runs and sleeps", "relative-coordination", true},
		{"Alice is happy or Bob is rich such that the lamp is lit", "such-that-disjunction", true},
		{"(Alice is happy or Bob is rich) such that the lamp is lit", "such-that-disjunction", false},
		{"Alice is happy or (Bob is rich such that the lamp is lit)", "such-that-disjunction", false},
		{"Alice sees the dog that (runs and sleeps)", "relative-coordination", false},
		{"Alice sees (the dog that runs) and sleeps", "relative-coordination", false},
		{"(Alice sees the dog that runs and sleeps)", "relative-coordination", true},
		{"Alice and Bob lifted the piano", "collective-coordination", true},
		{"If Alice is not happy, then Bob is rich or Carol is sad", "negative-coordination", false},
		{"Every student greets every teacher and some dog sleeps", "quantifier-order", false},
	} {
		if got := ambHas(tt.s, tt.f); got != tt.want {
			t.Errorf("%s %q got %v want %v", tt.f, tt.s, got, tt.want)
		}
	}
}

func TestV47OuterDenialNeedsBoundaryForCompoundOperand(t *testing.T) {
	for _, tt := range []struct {
		s, f string
		want bool
	}{
		{"It is not the case that the lamp is lit, and the door is open", "negative-coordination", true},
		{"It is not the case that (the lamp is lit and the door is open)", "negative-coordination", false},
		{"It is not the case that Alice left because the bell rang", "not-because", true},
		{"It is not the case that (Alice left because the bell rang)", "not-because", false},
	} {
		if got := ambHas(tt.s, tt.f); got != tt.want {
			t.Errorf("%s %q got %v want %v", tt.f, tt.s, got, tt.want)
		}
	}
}

func TestV47ParenthesesDoNotDecideLexicalForce(t *testing.T) {
	for _, tt := range []struct {
		s, f string
		want bool
	}{
		{"Some (dogs) are happy", "some-plural", true},
		{"Three (dogs) are happy", "bare-cardinality", true},
		{"A (dog) is friendly", "indefinite-generic", true},
		{"Alice sees (the dog) with the telescope", "pp-attachment", false},
	} {
		if got := ambHas(tt.s, tt.f); got != tt.want {
			t.Errorf("%s %q got %v want %v", tt.f, tt.s, got, tt.want)
		}
	}
}

func TestV47RelativeRestrictionExemptionsAreLocal(t *testing.T) {
	for _, tt := range []struct {
		s    string
		want bool
	}{
		{"The student who reads meets Bob", true},
		{"The student, who reads, meets Bob", false},
		{"The student who reads meets Bob, who sings", true},
	} {
		if got := ambHas(tt.s, "relative-restriction"); got != tt.want {
			t.Errorf("%q got %v want %v", tt.s, got, tt.want)
		}
	}
}
