package validation

import (
	"strings"
	"testing"
)

func TestV472ConditionalInstance(t *testing.T) {
	const singer = "If X is bad and X is cheaply preventable, then we ought to prevent X"
	const instance = "if the death of the child is bad and the death of the child is cheaply preventable, then we ought to prevent the death of the child"
	tests := []struct {
		name, header, premise, conclusion string
		valid                             bool
	}{
		{"Singer", "", singer, instance, true},
		{"extended alphabet", "", "If U admires V, then V trusts U", "If Alice admires Bob, then Bob trusts Alice", true},
		{"consequent variable", "", "If the lamp is lit, then X rests", "If the lamp is lit, then Alice rests", true},
		{"preserved disjunction", "", "If X is red or X is blue, then X is wet", "If Alice is red or Alice is blue, then Alice is wet", true},
		{"preserved negation", "", "If X does not sleep, then X rests", "If Alice does not sleep, then Alice rests", true},
		{"preserved grouping", "", "If (X is red or X is blue) and X is warm, then X is wet", "If (Alice is red or Alice is blue) and Alice is warm, then Alice is wet", true},
		{"removed grouping", "", "If (X sleeps), then X rests", "If Alice sleeps, then Alice rests", false},
		{"predicate slot indefinite", "", "If Alice is X, then Bob is X", "If Alice is a child, then Bob is a child", false},
		{"nested antecedent", "", "If (if X sleeps, then X eats), then X rests", "If (if Alice sleeps, then Alice eats), then Alice rests", false},
		{"two variables", "", "If X admires Y, then Y trusts X", "If Alice admires Bob, then Bob trusts Alice", true},
		{"declared name", "Names: Schmingus\n", "If X sleeps, then X rests", "If Schmingus sleeps, then Schmingus rests", true},
		{"partial", "", singer, strings.Replace(instance, "prevent the death of the child", "prevent X", 1), false},
		{"mixed", "", "If X sleeps, then X rests", "If the child sleeps, then the boy rests", false},
		{"connective", "", singer, strings.Replace(instance, " and ", " or ", 1), false},
		{"dropped", "", singer, "If the death of the child is bad, then we ought to prevent the death of the child", false},
		{"swap", "", "If X sleeps, then X rests", "If Alice rests, then Alice sleeps", false},
		{"negation", "", "If X sleeps, then X rests", "If Alice sleeps, then Alice does not rest", false},
		{"indefinite", "", "If X sleeps, then X rests", "If a child sleeps, then a child rests", false},
		{"plural", "", "If X sleeps, then X rests", "If children sleeps, then children rests", false},
		{"pronoun", "", "If X sleeps, then X rests", "If it sleeps, then it rests", false},
		{"nested", "", "If X sleeps, then if X eats, then X rests", "If Alice sleeps, then if Alice eats, then Alice rests", false},
		{"order", "", singer, "If the death of the child is cheaply preventable and the death of the child is bad, then we ought to prevent the death of the child", false},
		{"added", "", "If X sleeps, then X rests", "If Alice sleeps and Alice eats, then Alice rests", false},
		{"grouping", "", "If (X sleeps or X eats) and X sings, then X rests", "If Alice sleeps or (Alice eats and Alice sings), then Alice rests", false},
		// design-review term-slot boundary probes: descriptions embedding an indefinite or a quantifier.
		{"description with indefinite", "", singer, "if the death of a child is bad and the death of a child is cheaply preventable, then we ought to prevent the death of a child", false},
		{"description with quantifier", "", "If X is wise, then X is respected", "If the author of every rule is wise, then the author of every rule is respected", false},
		{"indefinite object", "", "If Alice wants X, then Alice buys X", "If Alice wants a car, then Alice buys a car", false},
		// A schematic X is a scheme (every instance is asserted), so substitution into an intensional verb's slot
		// matches existing v47.1 schematic MP; the extensional-verb allowlist governs quantified "every N" objects.
		{"intensional seeks, singular term", "", "If Alice seeks X, then Alice finds X", "If Alice seeks the unicorn, then Alice finds the unicorn", true},
		{"intensional believes, singular term", "", "If Alice believes X, then Alice repeats X", "If Alice believes the rumour, then Alice repeats the rumour", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			report, r := CheckEntailmentGate(tc.header + "1. " + tc.premise + ".\n2. Therefore, " + tc.conclusion + ". [1]")
			if r.Passed != tc.valid {
				t.Fatalf("passed=%v: %s", r.Passed, r.Message)
			}
			if tc.valid && report.Steps[0].Form != "schematic instantiation of a premise" {
				t.Fatalf("wrong form: %+v", report.Steps)
			}
			if tc.name == "nested" && !strings.Contains(r.Message, "cond.") {
				t.Fatalf("missing nested conditional refusal: %s", r.Message)
			}
		})
	}
}

// B ⊢ if A then B is a material-conditional paradox, not ordinary-if proof.
func TestV472ConditionalProofContingentLimit(t *testing.T) {
	_, r := CheckEntailmentGate("1. The street is wet.\n| 2. Suppose the sun shines.\n| 3. The street is wet. [1]\n4. Therefore, if the sun shines, then the street is wet. [2-3]")
	if r.Passed || !strings.Contains(r.Message, "cond.conditional_proof") {
		t.Fatalf("%+v", r)
	}
}

func TestV472ConditionalInstanceLimits(t *testing.T) {
	for name, argument := range map[string]string{
		"extra citation":              "1. If X sleeps, then X rests.\n2. Alice sleeps.\n3. If Alice sleeps, then Alice rests. [1,2]",
		"chaining":                    "1. If X sleeps, then X rests.\n2. If Alice sleeps, then Alice rests. [1]\n3. If Alice rests, then Alice is warm.\n4. If Alice sleeps, then Alice is warm. [2,3]",
		"CP contingent with instance": "1. If X sleeps, then X rests.\n2. If Alice sleeps, then Alice rests. [1]\n3. Alice sleeps.\n| 4. Suppose the lamp is lit.\n| 5. Alice rests. [2,3]\n6. If the lamp is lit, then Alice rests. [4-5]",
	} {
		t.Run(name, func(t *testing.T) {
			_, r := CheckEntailmentGate(argument)
			if r.Passed {
				t.Fatalf("accepted: %s", argument)
			}
			if name == "chaining" && !strings.Contains(r.Message, "cond.hypothetical_syllogism") {
				t.Fatal(r.Message)
			}
			if name == "CP contingent with instance" && !strings.Contains(r.Message, "cond.conditional_proof") {
				t.Fatal(r.Message)
			}
		})
	}
}
