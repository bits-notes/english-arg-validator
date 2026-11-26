package validation

import (
	"strings"
	"testing"
)

func TestV47CountedSubjectBoundary(t *testing.T) {
	for _, s := range []string{"At least one student is happy", "Exactly two students are happy", "At least two students are happy", "Alice carries exactly two kilograms of apples", "Alice carries at least two kilograms of apples", "At least three labs individually carried the piano", "At most two labs individually carried the piano"} {
		if _, r := CheckEntailmentGate(ambReuse(s)); !r.Passed {
			t.Errorf("%s: %s", s, r.Message)
		}
	}
	for _, adj := range strings.Fields("heavy light numerous many few similar different alike equal compatible identical separate together related connected adjacent parallel opposite mutual unanimous large small tall short happyish unfamiliar") {
		// "together" explicitly chooses collective predication; it is not an
		// adjective exemption, and must never enter the distributive allowlist.
		if ambDistributiveAdjectives[adj] {
			t.Errorf("unsafe adjective: %s", adj)
		}
		if adj == "together" {
			continue
		}
		for _, prefix := range []string{"Exactly two boxes are ", "At least two boxes are "} {
			s := prefix + adj
			if !ambHas(s, "collective-plural") {
				t.Errorf("missing collective refusal: %s", s)
			}
		}
	}
	if !ambHas("Two boxes are heavy", "collective-plural") {
		t.Error("bare count heavy boxes lost collective refusal")
	}
	for adj := range ambDistributiveAdjectives {
		if _, r := CheckEntailmentGate(ambReuse("Exactly two students are " + adj)); !r.Passed {
			t.Errorf("%s: %s", adj, r.Message)
		}
	}
}

func TestV47ContentComplements(t *testing.T) {
	for noun := range ambContentNouns {
		s := "The " + noun + " that Leah is happy is alleged"
		if ambHas(s, "relative-restriction") {
			t.Errorf("complement refused: %s", s)
		}
	}
	for _, s := range []string{"The student that is happy is present", "The claim which is false is retracted", "The student who is ready left", "The claim that the student who is ready left is alleged"} {
		if !ambHas(s, "relative-restriction") {
			t.Errorf("relative exempted: %s", s)
		}
	}
}

func TestV47CompleteClauseBoundaries(t *testing.T) {
	for _, s := range []string{"The rain falls and the park is closed", "A and B", "a is mortal", "If it is the case that A, and it is the case that B, then C", "Either the meeting is on Tuesday or the meeting is on Wednesday", "It is not the case that the rain falls if and only if the snow falls", "If every cat is mortal, then (if the rain falls, then the snow falls) if and only if (the street is wet)"} {
		if hits := ambDetect(s); len(hits) > 0 {
			t.Errorf("%s: %v", s, hits)
		}
	}
	for _, s := range []string{"Alice and Bob lifted the piano", "Alice saw the dog and the cat", "Alice is not happy or Bob is rich", "The rain falls and the park is closed if the lamp is lit"} {
		if hits := ambDetect(s); len(hits) == 0 {
			t.Errorf("ambiguity escaped: %s", s)
		}
	}
	// Explicit biconditional scope must not suppress ambiguity in either side.
	if !ambHas("(Alice may leave) if and only if (the lamp is lit)", "modal-flavour") {
		t.Error("biconditional hid modal")
	}
}

func TestV47PredicateAndPrepositionBoundaries(t *testing.T) {
	for _, s := range []string{"No poet is a sailor", "The claim that the store is nearby is not a retracted item", "Alice is not a physical thing", "Alice gives Bob the cat"} {
		if hits := ambDetect(s); len(hits) > 0 {
			t.Errorf("%s: %v", s, hits)
		}
	}
	for _, s := range []string{"No robot is watching something", "No robot is afraid of a dog", "Alice is not a friend of some student"} {
		if !ambHas(s, "negative-indefinite") {
			t.Errorf("indefinite object lost: %s", s)
		}
	}
	if !ambHas("The detective saw the man with the telescope", "pp-attachment") {
		t.Error("surface PP lost")
	}
}
