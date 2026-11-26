package validation

import (
	"fmt"
	"strings"
	"testing"
)

func TestV479FixClosedShapes(t *testing.T) {
	p := allStrictRules()
	for _, predicate := range []string{
		"is a mere muddy person", "greets a mere muddy person", "is a distant deprivation rescue",
		"is very happy and extremely tired", "is happy and quite tired", "is permitted to enter the archive",
		"is a person whom Alice admires", "is a book which the teacher reads", "is a person that Alice relies on", "is a person in whom Alice trusts",
		"is a person who reads books", "is a person who is very happy", "is a person who is in the garden",
	} {
		if !p.v479BarePredicate("Every student " + predicate) {
			t.Errorf("refused allowed shape: %s", predicate)
		}
	}
	for _, predicate := range []string{
		"very is happy", "is happy very", "is very happy usually", "is generally happy", "is mostly happy", "is morally happy",
		"is happy to sleep", "is probably happy", "is possibly happy", "is supposedly happy",
		"is a person who reads books in the main", "is a person whom Alice admires in the main",
		"is a person whom Alice often admires", "is a person whom Alice sleeps", "is a person who",
		"is a person that Alice relies on in the main",
		"is in the garden in the main", "is in theory", "is in general happy", "is permitted to enter the archive in the main",
	} {
		if p.v479BarePredicate("Every student " + predicate) {
			t.Errorf("accepted leftover/unlisted shape: %s", predicate)
		}
	}
	for degree := range v479DegreeAdverbs {
		text := fmt.Sprintf("1. Every student is %s happy.\n2. Alice is a student.\n3. Therefore, Alice is %s happy. [1,2]", degree, degree)
		if _, v := CheckEntailmentGate(text); !v.Passed {
			t.Errorf("degree %s: %s", degree, v.Message)
		}
	}
	for prep := range v479CopularPrepositions {
		if !p.v479BarePredicate("Every student is " + prep + " the garden") {
			t.Errorf("closed copular preposition refused: %s", prep)
		}
	}
	for _, text := range []string{
		"Adjectives: zorbish, muddish\n1. Every student is a zorbish muddish person.\n2. Alice is a student.\n3. Therefore, Alice is a zorbish muddish person. [1,2]",
		"1. Every person who is happy in the garden is rich.\n2. Alice is a person who is happy in the garden.\n3. Therefore, Alice is rich. [1,2]",
	} {
		if _, v := CheckEntailmentGate(text); !v.Passed {
			t.Error(v.Message)
		}
	}
}

func TestV479FixRoutes(t *testing.T) {
	for _, tc := range []struct {
		predicate string
		valid     bool
	}{
		{"is very happy", true}, {"is in the garden", true}, {"is permitted to enter the archive", true}, {"is a mere muddy person", true},
		{"is a person who reads books in the main", false},
		{"is a sample in which the inhibitor blocked the enzyme", true},
		{"is a sample in which the inhibitor blocked the enzyme in the main", false},
	} {
		t.Run(tc.predicate, func(t *testing.T) {
			text := "1. Every student is a person.\n2. Every person " + tc.predicate + ".\n3. Therefore, every student " + tc.predicate + ". [1,2]"
			r, v := CheckEntailmentGate(text)
			if v.Passed != tc.valid {
				t.Fatalf("syllogism target %v: %s", tc.valid, v.Message)
			}
			found := false
			for _, s := range r.Steps {
				found = found || s.Passed && s.Form == "universal syllogism"
			}
			if !found {
				t.Fatal("did not exercise syllogism")
			}
			// Independently exercise the post-certificate guard on the other paths;
			// earlier strict matchers may reject surfaces before reaching this guard.
			arg, syntax := ParseNumberedArgumentAllowingNoConclusions("1. Every student " + tc.predicate + ".\n2. Therefore, Alice " + tc.predicate + ". [1]")
			if !syntax.Passed {
				t.Fatal(syntax.Message)
			}
			for _, form := range []string{"contraposition", "distribution", "schematic instantiation", "schematic conjunctive modus ponens"} {
				report := EntailmentGateReport{Passed: true, Steps: []EntailmentGateStepReport{{Step: 2, Passed: true, Form: form, Citations: []int{1}}}}
				checked, result := ambApply(arg, report, Result{Passed: true})
				if result.Passed != tc.valid {
					t.Errorf("%s: want %v: %s", form, tc.valid, result.Message)
				}
				if !tc.valid && !strings.Contains(strings.Join(docRules(checked), " "), "amb.every_trailing_modifier") {
					t.Errorf("%s missing rule", form)
				}
			}
		})
	}
}
