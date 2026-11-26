package validation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestV472PremiseInstance(t *testing.T) {
	const premise = "Every situation in which X is bad is a situation in which we ought to prevent X"
	const target = "Every situation in which the death of the child is bad is a situation in which we ought to prevent the death of the child"
	for _, tc := range []struct {
		name, premise, target string
		valid                 bool
	}{
		{"Singer situation", premise, target, true},
		{"atomic premise", "X sleeps", "Alice sleeps", true},
		{"schematic intensional object", "Alice admires X", "Alice admires Bob", true},
		{"real quantifier preserved", "X admires every hero", "Alice admires every hero", true},
		{"partial", premise, strings.Replace(target, "prevent the death of the child", "prevent X", 1), false},
		{"mixed", premise, strings.Replace(target, "prevent the death of the child", "prevent the boy", 1), false},
		{"changed frame", premise, strings.Replace(target, "Every situation in which", "Some situation in which", 1), false},
		{"changed quantifier", "Every hero admires X", "Some hero admires Alice", false},
		{"changed connective", "X sleeps and X rests", "Alice sleeps or Alice rests", false},
		{"quantified object smuggling", "X admires every hero", "Alice admires Bob", false},
		{"quantified object within frame", "Every situation in which X admires every hero is a situation in which X rests", "Every situation in which Alice admires Bob is a situation in which Alice rests", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report, result := CheckEntailmentGate("1. " + tc.premise + ".\n2. Therefore, " + tc.target + ". [1]")
			if result.Passed != tc.valid {
				t.Fatalf("passed=%v: %s", result.Passed, result.Message)
			}
			if tc.valid && report.Steps[0].Form != "schematic instantiation of a premise" {
				t.Fatalf("wrong form: %+v", report.Steps)
			}
		})
	}
	_, result := CheckEntailmentGate("1. " + premise + ".\n2. The lamp is lit.\n3. Therefore, " + target + ". [1,2]")
	if result.Passed {
		t.Fatal("accepted two cited premises")
	}
	// A legitimate schematic subject instance cannot license subsequent quantified
	// object instantiation through the existing v38 relation matcher.
	_, result = CheckEntailmentGate("1. X admires every hero.\n2. Alice admires every hero. [1]\n3. Bob is a hero.\n4. Therefore, Alice admires Bob. [2,3]")
	if result.Passed || !strings.Contains(result.Message, "object position") {
		t.Fatalf("missing v38 refusal: %s", result.Message)
	}
}

func TestV472PremiseInstanceSingerWhole(t *testing.T) {
	path := filepath.Join("testdata", "corpus", "pages-v47", "scratch-r2", "singer-lead1.txt")
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		t.Skip("external Singer fixture absent")
	}
	if err != nil {
		t.Fatal(err)
	}
	if _, result := CheckEntailmentGate(string(raw)); !result.Passed {
		t.Fatal(result.Message)
	}
}
