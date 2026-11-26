package validation

import (
	"strings"
	"testing"
)

func TestV479Fix2RestrictorBoundary(t *testing.T) {
	p := allStrictRules()
	names := map[string]bool{"r's": true}
	p.slotNames = &names
	possessive := []string{"r's", "active", "site"}
	if p.v479NP(possessive, "", 0) != 3 || p.v479NPMode(possessive, "", 0, true) != 1 {
		t.Fatal("predicate possessive must keep its head; restrictor behavior must stay unchanged")
	}
	p.slotNames = nil
	// These are the existing opaque subject-restrictor results, including
	// bodies that the new predicate-relative grammar must reject.
	for _, body := range []string{"the mayor works", "the mayor works in the main", "the mayor probably works", "the mayor"} {
		words := v477Words.FindAllString("a person with whom "+body, -1)
		if n := p.v479NPMode(words, "", 0, true); n != len(words) {
			t.Fatalf("subject restrictor changed: %s (%d/%d)", body, n, len(words))
		}
		want := body == "the mayor works"
		if got := p.v479NP(words, "", 0) == len(words); got != want {
			t.Errorf("predicate relative %q: got %v want %v", body, got, want)
		}
	}
	// The v47.9.1 STOP ruling restores the old subject-PP lexical guard.
	// The hedged case also retains its independent PP-attachment refusal.
	for _, tc := range []struct {
		text  string
		valid bool
	}{
		{"1. Every person with whom the mayor works is rich.\n2. Alice is a person with whom the mayor works.\n3. Therefore, Alice is rich. [1,2]", false},
		{"1. Every person with whom the mayor works in the main is rich.\n2. Alice is a person with whom the mayor works in the main.\n3. Therefore, Alice is rich. [1,2]", false},
	} {
		r, v := CheckEntailmentGate(tc.text)
		if v.Passed != tc.valid || !tc.valid && !strings.Contains(strings.Join(docRules(r), " "), "amb.quantifier-negation") && !strings.Contains(strings.Join(docRules(r), " "), "amb.pp-attachment") {
			t.Fatalf("subject restrictor regression: %s", v.Message)
		}
	}
	for _, predicate := range []string{
		"is a person with whom the mayor works", "is a sample in which the inhibitor blocked the enzyme",
	} {
		if !p.v479BarePredicate("Every student " + predicate) {
			t.Error(predicate)
		}
	}
	for _, predicate := range []string{
		"is a person with whom", "is a person with whom the mayor", "is a person with who the mayor works",
		"is a person with whom the mayor works in the main", "is a person with whom the mayor probably works",
		"is a sample in which the inhibitor blocked the enzyme in the main",
		"is a person who reads books in the main",
	} {
		if p.v479BarePredicate("Every student " + predicate) {
			t.Errorf("accepted incomplete/non-bare relative: %s", predicate)
		}
	}
}
