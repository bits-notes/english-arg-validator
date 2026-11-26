package validation

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// Bounded snapshot: all argcheck blocks in v47-9/workspace Markdown briefs,
// all testdata fence files, and the specified r16/r9 hits, gated on 08d8d62.
// Duplicate input texts share a row, retaining every original source identity.
func TestV4799Fences(t *testing.T) {
	raw, err := os.ReadFile("testdata/v4799_fences.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Sources          []string
		Text             string
		BaseValid, Valid bool
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		t.Run(strings.Join(row.Sources, ";"), func(t *testing.T) {
			r, v := CheckEntailmentGate(row.Text)
			if v.Passed != row.Valid {
				t.Fatalf("want valid=%v (08d8d62=%v): %s / %v", row.Valid, row.BaseValid, v.Message, docRules(r))
			}
		})
	}
}

func TestV4799FirstSubjectAllowlist(t *testing.T) {
	p := allStrictRules()
	for _, head := range []string{"every student", "each student", "all students", "some student", "a student", "an artist", "most students", "many students", "few students", "no student", "none", "nobody", "nothing", "no one", "someone", "everyone", "little", "two students", "17 students", "ever", "unrecognized"} {
		for _, op := range []string{"and", "or"} {
			for _, intro := range []bool{false, true} {
				s := head + " is happy " + op + " Bob is rich"
				if !p.v4798CoordinationRefused(s, intro) {
					t.Errorf("ungrouped accepted: %s intro=%v", s, intro)
				}
				s = "(" + head + " is happy) " + op + " (Bob is rich)"
				if p.v4798CoordinationRefused(s, intro) {
					t.Errorf("grouped refused: %s intro=%v", s, intro)
				}
			}
		}
	}
	for _, head := range []string{"Alice", "the dog", "the sequence of the deals", "I", "you", "he", "she", "we", "they", "it"} {
		for _, intro := range []bool{false, true} {
			if p.v4798CoordinationRefused(head+" sleeps and Bob dances", intro) {
				t.Errorf("allowed subject refused: %s", head)
			}
		}
	}
	for _, tc := range []struct {
		text  string
		valid bool
	}{
		{"Names: Zorvax\n1. Zorvax sleeps and Bob dances.\n2. Therefore, Bob dances. [1]", true},
		{"1. Bob admires Zorvax.\n2. Zorvax sleeps and Bob dances.\n3. Therefore, Bob dances. [2]", true},
		// The syntax gate independently requires grouping under a leading frame.
		{"1. It is true that Alice sleeps and Bob dances.\n2. Therefore, Bob dances. [1]", false},
	} {
		_, v := CheckEntailmentGate(tc.text)
		if v.Passed != tc.valid {
			t.Errorf("subject control: %s: %s", tc.text, v.Message)
		}
	}
	if !p.v4799FirstSubjectAllowed("It is true that Alice sleeps") {
		t.Fatal("transparent it-frame subject refused")
	}
}

func TestV4799LookalikeGrouping(t *testing.T) {
	for _, tc := range []struct {
		text    string
		refused bool
	}{
		{"(Alice sleeps) and Bob dances in the morning", true},
		{"Alice sleeps and (Bob dances in the morning)", false},
	} {
		text := "1. Alice sleeps.\n2. Bob dances in the morning.\n3. Therefore, " + tc.text + ". [1,2]"
		r, v := CheckEntailmentGate(text)
		if v.Passed == tc.refused {
			t.Fatalf("wrong verdict: %s: %s", text, v.Message)
		}
		if tc.refused && !strings.Contains(strings.Join(docRules(r), " "), "cond.coordination_grouping") {
			t.Fatalf("wrong refusal: %v", docRules(r))
		}
	}
}

func TestV4799ModalRoutes(t *testing.T) {
	for _, modal := range []string{"will", "would", "shall"} {
		t.Run(modal, func(t *testing.T) {
			clause := "Bob " + modal + " be home"
			if allStrictRules().v4798PlainPredicate(strings.Fields(modal + " be home")) {
				t.Fatal("modal predicate is plain")
			}
			for name, text := range map[string]string{
				"MT":             "1. If Alice is happy, then " + clause + ".\n2. It is not the case that " + clause + ".\n3. Therefore, it is not the case that Alice is happy. [1,2]",
				"contraposition": "1. If Alice is happy, then " + clause + ".\n2. Therefore, if it is not the case that " + clause + ", then it is not the case that Alice is happy. [1]",
				"DS":             "1. Alice sleeps or " + clause + ".\n2. It is not the case that Alice sleeps.\n3. Therefore, " + clause + ". [1,2]",
			} {
				t.Run(name, func(t *testing.T) {
					_, v := CheckEntailmentGate(text)
					if v.Passed {
						t.Fatal("modal inference accepted")
					}
				})
			}
		})
	}
	for _, text := range []string{
		"1. If Alice sleeps, then Bob will be home.\n2. Alice sleeps.\n3. Therefore, Bob will be home. [1,2]",
		"1. Every student will sleep.\n2. Alice is a student.\n3. Therefore, Alice will sleep. [1,2]",
	} {
		_, v := CheckEntailmentGate(text)
		if !v.Passed {
			t.Errorf("will control refused: %s", v.Message)
		}
	}
}

func TestV4799FutureAdjunctStillNeedsGrouping(t *testing.T) {
	p := allStrictRules()
	if !p.v4798CoordinationRefused("Alice sleeps and Bob will sleep quickly", true) {
		t.Fatal("will relaxed the introduction tail guard")
	}
}

func TestV4799DefiniteSubjectBoundary(t *testing.T) {
	p := allStrictRules()
	for _, s := range []string{"the majority of students sleeps", "the most students sleep"} {
		if !p.v4798CoordinationRefused(s+" and Bob dances", true) {
			t.Errorf("quantity disguised as definite: %s", s)
		}
	}
	for _, s := range []string{"my dog sleeps", "your dog sleeps", "Alice's dog sleeps", "A"} {
		if p.v4798CoordinationRefused(s+" and Bob dances", true) {
			t.Errorf("definite or propositional control refused: %s", s)
		}
	}
}
