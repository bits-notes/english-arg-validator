package validation

import "testing"

func TestV4721CInstanceLexicalHeads(t *testing.T) {
	// The independent collective-ambiguity gate can refuse this subject in
	// other contexts. Here test only the instance-value classifier responsible
	// for preserving the existing c7_15 mismatch diagnostic.
	if !allStrictRules().admissibleInstanceTerm("the Marine Corps") {
		t.Fatal("singular definite corps rejected as an instance value")
	}
	for _, term := range []string{"Atlas", "Socrates", "the red atlas", "the owner of the dog", "Alice's dog", "a", "b"} {
		t.Run(term, func(t *testing.T) {
			_, result := CheckEntailmentGate("1. Every object is red.\n2. " + term + " is an object.\n3. Therefore, " + term + " is red. [1,2]")
			if !result.Passed {
				t.Fatal(result.Message)
			}
		})
	}
	for _, term := range []string{"Whales", "water", "half", "lots", "the majority", "a dog", "some dogs", "six mice"} {
		t.Run("refused/"+term, func(t *testing.T) {
			_, result := CheckEntailmentGate("1. Every object is red.\n2. " + term + " is an object.\n3. Therefore, " + term + " is red. [1,2]")
			if result.Passed {
				t.Fatal("non-individual instance certified")
			}
		})
	}
}

func TestV4721CNotationDoesNotInstantiate(t *testing.T) {
	for _, surface := range []string{
		"Every student admires $slot0",
		"(Plato is just) if and only if (Socrates is wise)",
		"If the rain falls, then the rain falls",
		"Exactly two dogs are red",
		"At least two dogs are red",
	} {
		t.Run(surface, func(t *testing.T) {
			fs, why := legacyFOLReadings(surface)
			if why != "" || len(fs) != 1 {
				t.Fatal(why, len(fs))
			}
			rendered, why := legacyFOLRender(fs[0])
			if why != "" {
				t.Fatal(why)
			}
			v25Conversion(t, surface, rendered)
		})
	}
}
