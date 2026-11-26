package validation

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestV4798Fences(t *testing.T) {
	raw, err := os.ReadFile("testdata/v4798_fences.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Source, Text, Stage string
		Number              int
		BaseValid, Valid    bool
	}
	if err = json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		t.Run(fmt.Sprintf("%s/%d", r.Source, r.Number), func(t *testing.T) {
			report, v := CheckEntailmentGate(r.Text)
			if v.Passed != r.Valid {
				t.Fatalf("want valid=%v: %s / %v", r.Valid, v.Message, docRules(report))
			}
		})
	}
}

func TestV4798PlainGrammar(t *testing.T) {
	for _, s := range []string{"Bob is very rich", "Bob is nearly rich", "Bob will sleep", "Bob will not sleep", "Bob does not sleep", "Bob is not rich", "it rains", "Bob sleeps in the world", "Bob is a supposed thief", "Bob is ready to sleep"} {
		// v47.9.9: will is epistemic; retain the original inputs and reverse
		// only these two former plain-clause expectations.
		wantPlain := s != "Bob will sleep" && s != "Bob will not sleep"
		if v4797ETPlain(s, 0) != wantPlain {
			t.Errorf("refused plain: %s", s)
		}
	}
	for _, s := range []string{"Bob ought to sleep", "Bob has to sleep", "Bob is supposed to sleep", "Bob is a sure winner", "Bob is an obvious winner", "Bob is an apparent winner", "Bob is a certain winner", "Bob is an evident winner", "Bob sleeps merrily", "Bob is whimsically rich", "Bob is rich evidently", "Bob evidently sleeps"} {
		if v4797ETPlain(s, 0) {
			t.Errorf("admitted nonplain: %s", s)
		}
	}
}

func TestV4798Grouping(t *testing.T) {
	p := allStrictRules()
	for _, head := range []string{"no student", "none of the students", "few students", "at most two students", "not every student", "not all students", "never a student", "hardly any student"} {
		for _, op := range []string{"and", "or"} {
			for _, intro := range []bool{false, true} {
				s := head + " is happy " + op + " Bob is rich"
				if !p.v4798CoordinationRefused(s, intro) {
					t.Errorf("ungrouped accepted: %s", s)
				}
				s = "(" + head + " is happy) " + op + " (Bob is rich)"
				if p.v4798CoordinationRefused(s, intro) {
					t.Errorf("grouped refused: %s", s)
				}
			}
		}
	}
	for _, tail := range []string{"in the morning", "in Paris", "on Broadway", "after the meeting", "quickly", "yesterday", "here"} {
		for _, op := range []string{"and", "or"} {
			for i, s := range []string{"Alice sleeps " + op + " Bob dances " + tail, "Alice sleeps " + tail + " " + op + " Bob dances"} {
				// design review (v47.9.8 part 3): only the LAST operand's trailing adjunct can scope over the coordination,
				// so a tail on the first operand (i == 1) is accepted.
				if refused := p.v4798CoordinationRefused(s, true); refused != (i == 0) {
					t.Errorf("intro grouping wrong (want refused=%v): %s", i == 0, s)
				}
				if p.v4798CoordinationRefused(s, false) {
					t.Errorf("elimination changed: %s", s)
				}
			}
			s := "Alice sleeps " + op + " (Bob dances " + tail + ")"
			if p.v4798CoordinationRefused(s, true) {
				t.Errorf("grouped intro refused: %s", s)
			}
		}
	}
	for _, tc := range []struct {
		name, text string
		valid      bool
	}{
		{"no-elim", "1. No student is happy and Bob is rich.\n2. Therefore, Bob is rich. [1]", false},
		{"no-grouped-elim", "1. (No student is happy) and (Bob is rich).\n2. Therefore, Bob is rich. [1]", true},
		{"no-intro", "1. No student is happy.\n2. Bob is rich.\n3. Therefore, no student is happy and Bob is rich. [1,2]", false},
		{"no-grouped-intro", "1. No student is happy.\n2. Bob is rich.\n3. Therefore, (no student is happy) and (Bob is rich). [1,2]", true},
		{"no-or-intro", "1. Bob is rich.\n2. Therefore, no student is happy or Bob is rich. [1]", false},
		{"no-grouped-or-intro", "1. Bob is rich.\n2. Therefore, either (no student is happy) or (Bob is rich). [1]", true},
		{"locative-ds", "1. Alice sleeps or Bob dances in the garden.\n2. It is not the case that Alice sleeps.\n3. Therefore, Bob dances in the garden. [1,2]", true},
		{"locative-elim", "1. Alice sleeps and Bob dances in the garden.\n2. Therefore, Bob dances in the garden. [1]", true},
		{"grouped-or", "1. Alice sleeps.\n2. Therefore, Alice sleeps or (Bob dances in the morning). [1]", true},
		{"whole-group-insufficient", "1. Alice sleeps.\n2. Bob dances in the morning.\n3. Therefore, (Alice sleeps and Bob dances in the morning). [1,2]", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, r := CheckEntailmentGate(tc.text)
			if r.Passed != tc.valid {
				t.Fatalf("want %v: %s", tc.valid, r.Message)
			}
		})
	}
}
