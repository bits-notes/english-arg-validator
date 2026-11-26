package validation

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestV4798BFences(t *testing.T) {
	raw, err := os.ReadFile("testdata/v4798b_fences.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Source, Text     string
		Number           int
		BaseValid, Valid bool
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		t.Run(fmt.Sprintf("%s/%d", row.Source, row.Number), func(t *testing.T) {
			report, result := CheckEntailmentGate(row.Text)
			if result.Passed != row.Valid {
				t.Fatalf("want %v: %s / %v", row.Valid, result.Message, docRules(report))
			}
		})
	}
}

func TestV4798BEpistemicPredicates(t *testing.T) {
	for _, governor := range []string{"likely", "unlikely", "liable", "apt", "bound", "sure", "certain", "set", "due", "expected"} {
		t.Run(governor, func(t *testing.T) {
			clause := "Bob is " + governor + " to win"
			if v4797ETPlain(clause, 0) {
				t.Fatalf("plain: %s", clause)
			}
			for name, text := range map[string]string{
				"MT":             "1. If Alice is happy, then " + clause + ".\n2. It is not the case that " + clause + ".\n3. It is not the case that Alice is happy. [1,2]",
				"contraposition": "1. If Alice is happy, then " + clause + ".\n2. If it is not the case that " + clause + ", then it is not the case that Alice is happy. [1]",
				"DS":             "1. Alice sleeps or " + clause + ".\n2. It is not the case that Alice sleeps.\n3. " + clause + ". [1,2]",
			} {
				t.Run(name, func(t *testing.T) {
					_, r := CheckEntailmentGate(text)
					if r.Passed {
						t.Fatal("epistemic inference accepted")
					}
				})
			}
		})
	}
	for _, noun := range []string{"chance", "chances", "bet", "odds", "probability", "likelihood", "possibility", "prospect", "shot"} {
		if v4797ETPlain("Bob has a "+noun, 0) {
			t.Errorf("plain probability noun: %s", noun)
		}
	}
	for _, text := range []string{
		"1. Every student is unlikely to pass.\n2. Alice is a student.\n3. Alice is unlikely to pass. [1,2]",
		"1. If Alice is happy, then Bob is a potential winner.\n2. It is not the case that Bob is a potential winner.\n3. It is not the case that Alice is happy. [1,2]",
	} {
		_, r := CheckEntailmentGate(text)
		if !r.Passed {
			t.Fatal(r.Message)
		}
	}
}

func TestV4798BCitedAdjunct(t *testing.T) {
	for _, tail := range []string{"in the morning", "in the garden", "in Paris", "on Broadway", "quickly", "yesterday"} {
		t.Run(tail, func(t *testing.T) {
			pp := "Bob dances " + tail
			for _, tc := range []struct {
				name, text string
				valid      bool
			}{
				// design review (v47.9.9, r16 claude/007): the cited exemption covers only place/time tails; a manner adverb
				// ("quickly") needs grouping.
				{"cited-right", "1. " + pp + ".\n2. Therefore, Alice sleeps or " + pp + ". [1]", tail != "quickly"},
				// The older clause-coordination grammar independently refuses this order.
				{"cited-left", "1. " + pp + ".\n2. Therefore, " + pp + " or Alice sleeps. [1]", false},
				{"new-right", "1. Alice sleeps.\n2. Therefore, Alice sleeps or " + pp + ". [1]", false},
				{"new-left", "1. Alice sleeps.\n2. Therefore, " + pp + " or Alice sleeps. [1]", false},
				{"and", "1. Alice sleeps.\n2. " + pp + ".\n3. Therefore, Alice sleeps and " + pp + ". [1,2]", false},
				{"downward", "1. " + pp + ".\n2. Therefore, no student sleeps or " + pp + ". [1]", false},
				{"grouped-new", "1. Alice sleeps.\n2. Therefore, Alice sleeps or (" + pp + "). [1]", true},
			} {
				t.Run(tc.name, func(t *testing.T) {
					_, r := CheckEntailmentGate("Places: Broadway\n" + tc.text)
					if r.Passed != tc.valid {
						t.Fatalf("want %v: %s", tc.valid, r.Message)
					}
				})
			}
		})
	}
	// Matching one arm cannot exempt a different, new arm with an adjunct.
	_, r := CheckEntailmentGate("1. Bob dances in the morning.\n2. Therefore, Alice sleeps in the garden or Bob dances in the morning. [1]")
	if r.Passed {
		t.Fatal("new adjunct-bearing arm was exempted")
	}
}
