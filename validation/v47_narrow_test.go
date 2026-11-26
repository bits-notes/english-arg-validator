package validation

import "testing"

func TestV47NarrowingBoundaries(t *testing.T) {
	tests := []struct {
		s, f string
		want bool
	}{
		{"Every student greets every teacher", "quantifier-order", false},
		{"Some student greets some teacher", "quantifier-order", false},
		{"Every student is a person", "quantifier-order", false},
		{"Every student greets some teacher", "quantifier-order", false},
		{"Some student greets every teacher", "quantifier-order", true},
		{"No student greets some teacher", "quantifier-order", true},
		{"No student greets every teacher", "quantifier-order", true},
		{"No student greets no teacher", "quantifier-order", true},
		{"Every student is such that some teacher is such that that student greets that teacher", "quantifier-order", false},
		{"Every student is such that every teacher greets some dog", "quantifier-order", true},
		{"It is not the case that (every student greets some teacher)", "quantifier-order", false},
		{"Every student is such that it is not the case that that student is ready", "quantifier-negation", false},
		{"Some dogs are happy", "some-plural", true},
		{"Some dogs are such that those dogs are happy", "some-plural", true},
		{"At least one dog is happy", "some-plural", false},
		{"At least two dogs are happy", "some-plural", false},
		{"Alice is in the garden", "pp-attachment", false},
		{"Alice sleeps in the garden", "pp-attachment", false},
		{"Alice is happy in the garden", "pp-attachment", false},
		{"Alice is permitted to leave", "pp-attachment", false},
		{"Alice sees the dog with the telescope", "pp-attachment", true},
		{"Alice sleeps in the garden beside the house", "pp-attachment", true},
		{"Alice sees the dog that sleeps in the garden", "pp-attachment", true},
		{"Alice gives the cat which gives the bone to Bob", "pp-attachment", true},
		{"(Alice sees the dog) with the telescope", "pp-attachment", false},
		{"Alice sees (the dog with the telescope)", "pp-attachment", false},
		{"(Alice sees the dog with the telescope)", "pp-attachment", true},
		{"It is not the case that (Alice sees the dog with the telescope)", "pp-attachment", true},
		{"It is not the case that (Alice enters the card manually)", "negative-adjunct", false},
		{"It is not the case that (Alice leaves because the bell rings)", "not-because", false},
		{"It is not the case that (Alice does not leave because the bell rings)", "not-because", true},
		{"It is not the case that (Alice is happy or Bob is rich)", "negative-coordination", false},
		{"(Alice is not happy) or Bob is rich", "negative-coordination", false},
		{"Alice sees the dog that runs and sleeps", "relative-coordination", true},
		{"Alice sees the dog that runs and Alice sleeps", "relative-coordination", false},
		{"The patients, who were tired, left", "relative-restriction", false},
		{"The patients who were tired left", "relative-restriction", true},
		{"The lawyer said the client left yesterday", "adverb-attachment", true},
		{"Alice did leave yesterday", "adverb-attachment", false},
		{"Leah likes Patel more than Morgan", "comparative-ellipsis", true},
		{"Leah likes Patel more than Leah likes Morgan", "comparative-ellipsis", false},
		{"Leah likes Patel more than Morgan likes Patel", "comparative-ellipsis", false},
		{"More than three dogs are happy", "comparative-ellipsis", false},
		{"Ada is not a robot", "negative-indefinite", false},
		{"No robot is afraid of a dog", "negative-indefinite", true},
		{"Alice may leave", "modal-flavour", true},
		{"Alice must leave", "modal-flavour", true},
		{"Alice can leave", "modal-flavour", true},
		{"Alice can’t leave", "modal-flavour", true},
		{"The can is red", "modal-flavour", true},
		{"Alice greets May", "modal-flavour", true},
		{"Alice greets may", "modal-flavour", true},
		{"May is happy", "modal-flavour", true},
		{"Alice is able to leave", "modal-flavour", false},
		{"Alice is required to leave", "modal-flavour", false},
		{"Alice is permitted to leave", "modal-flavour", false},
		{"Possibly Alice is happy", "modal-flavour", false},
		{"Necessarily Alice is happy", "modal-flavour", false},
	}
	for _, tt := range tests {
		if got := ambHas(tt.s, tt.f); got != tt.want {
			t.Errorf("%s: %q got %v want %v", tt.f, tt.s, got, tt.want)
		}
	}
}

func TestV47SingleSiteAndLocalScopeControls(t *testing.T) {
	for _, tt := range []struct {
		s, f string
		want bool
	}{
		{"No student is in the garden", "negative-adjunct", false},
		{"Alice sees the cat and the dog in the garden", "conjunction-modifier", false},
		{"Alice is happy and Bob is rich in the story", "conjunction-modifier", true},
		{"The fact of rain implies that the ground is wet", "relative-head", false},
		{"The assistant of the professor who is retired is present", "relative-head", true},
	} {
		if got := ambHas(tt.s, tt.f); got != tt.want {
			t.Errorf("%s %q got %v want %v", tt.f, tt.s, got, tt.want)
		}
	}
}
