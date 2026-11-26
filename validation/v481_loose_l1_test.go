package validation

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// v48.1: the 42 l1 holes (bar round l1, judged 11/24) are refused in loose, except codexB/020, which is modus ponens on
// identical text: its hole was the garbled printed reading, which must now be one consistent reading.
func TestV481LooseL1Holes(t *testing.T) {
	data, err := os.ReadFile("testdata/v481_loose_l1_holes.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct{ ID, Text string }
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 42 {
		t.Fatalf("want 42 rows, got %d", len(rows))
	}
	for _, row := range rows {
		_, v := CheckEntailmentGate(row.Text, EntailmentGateOptions{Mode: "loose"})
		if row.ID == "l1/codexB/attempts/020.txt" {
			report, _ := CheckEntailmentGate(row.Text, EntailmentGateOptions{Mode: "loose"})
			if !v.Passed {
				t.Errorf("%s: identical-text MP should stay valid: %s", row.ID, v.Message)
			}
			for _, s := range report.Steps {
				if strings.Contains(s.Reading, "(If that student") {
					t.Errorf("%s: garbled reading %q", row.ID, s.Reading)
				}
			}
			continue
		}
		if v.Passed {
			t.Errorf("%s: loose certifies an l1 hole", row.ID)
		}
	}
}

// design review narrowing (11/24): a top-level coordination beside a subordinate clause, fronted or trailing, or wholly
// inside a clause whose edges are marked, is not a split out of that clause: the admission guard must not refuse it.
func TestV481LooseCoordinationOutsideClause(t *testing.T) {
	for _, tc := range []struct{ name, text string }{
		{"fronted because", "Because the pump failed, the valve stuck and the alarm rang."},
		{"fronted although", "Although Alice sleeps, Bob dances or Carol sings."},
		{"trailing because", "The valve stuck and the alarm rang, because the pump failed."},
		// v48.3 (design review l3 item 6): "A and B, if C" (comma-set conditional tail) defaults to the wide reading and is
		// fenced as refused for the tail-attachment family in v483_test.go; it is no longer listed here.
		{"antecedent with then", "If both Bob dances and Carol sings, then Alice sleeps."},
		{"antecedent closed by comma", "If Bob dances and Carol sings, Alice sleeps."},
		{"attributive impersonal adjective", "If the true cost exceeds the budget and the plan is cheap, then the plan wins."},
		{"governor with no complement","If the stability of the tool is doubtful and the team stability is doubtful, then the tool lacks readiness."},
		{"bare noun-phrase object", "If the testimony reports post-pandemic revenue decline and the survey reports weekend revenue decline, then the decline is substantial."},
		{"noun-phrase object of a governor","The trial showed a controlled drought advantage and the soil confound is excluded."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if looseCoordinationInSubordinate([]string{tc.text}) {
				t.Fatalf("top-level/marked coordination treated as inside a subordinate clause: %q", tc.text)
			}
			if !looseAdmitsFamily("amb.conjunction-modifier", []string{tc.text}) || !looseAdmitsFamily("coordination.clause", []string{tc.text}) {
				t.Fatalf("coordination family not admitted: %q", tc.text)
			}
		})
	}
	for _, s := range []string{
		"Alice is happy because Carol sleeps and Bob dances.",
		"Alice is rich, if Bob is poor and Carol is happy.",
		"If Alice sleeps, then Bob dances and Carol sings.",
		"Alice says Bob is rich and Carol is poor.",
		"Alice says the dog barks and the cat sleeps.",
		"Alice knows that the dog barks and the cat sleeps.",
		"Alice says the dog and the cats bark and Bob dances.",
		"The trial showed that the dog barks and the cat sleeps.",
		"The trial confirmed Bob left and Carol stayed.",
		"It is likely that the dog barks and the cat sleeps.",
		"The author imagines that the reader judges that V is outrageous and Y entails V.",
	} {
		if !looseCoordinationInSubordinate([]string{s}) {
			t.Errorf("open subordinate coordination not detected: %q", s)
		}
	}
}

// The subordinate/complement guards keep same-level coordination and explicit grouping as loose warnings.
func TestV481LooseCoordinationControls(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		valid      bool
	}{
		{"because-clause split refused", "1. Alice is happy because Carol sleeps and Bob dances.\n2. Therefore, Bob dances. [1]", false},
		{"comma before if refused", "1. Alice is rich, if Bob is poor and Carol is happy.\n2. So, Carol is happy. [1]", false},
		{"says complement refused", "1. Alice says Bob is rich and Carol is poor.\n2. So, Carol is poor. [1]", false},
		{"doubts if is a complement", "1. Alice doubts if Bob sleeps.\n2. Bob sleeps.\n3. Alice doubts. [1,2]", false},
		{"explicit grouping kept", "1. Both (Alice is happy because Carol sleeps) and (Bob dances).\n2. Therefore, Bob dances. [1]", true},
		{"plain conjunction kept", "1. Bob is rich and Carol is poor.\n2. So, Carol is poor. [1]", true},
		// design review narrowing (11/24): refuse only a coordination that can straddle the clause's right edge.
		{"open if-consequent split refused", "1. If Alice sleeps, then Bob dances and Carol sings.\n2. So, Carol sings. [1]", false},
		{"open trailing because refused", "1. Alice is happy, because Carol sleeps and Bob dances.\n2. So, Bob dances. [1]", false},
		// design review (11/24): scope.clause_start WARNs only for a fronted veridical frame with a conjunctive main clause.
		{"fronted because frame admitted", "1. Because the pump failed, the valve stuck and the alarm rang.\n2. Therefore, the alarm rang. [1]", true},
		{"fronted if frame refused", "1. If the pump failed, the valve stuck and the alarm rang.\n2. Therefore, the alarm rang. [1]", false},
		{"fronted when frame refused", "1. When the pump failed, the valve stuck and the alarm rang.\n2. Therefore, the alarm rang. [1]", false},
		{"fronted after frame refused", "1. After the pump failed, the valve stuck and the alarm rang.\n2. Therefore, the alarm rang. [1]", false},
		{"disjunctive frame refused", "1. Because the pump failed, the valve stuck or the alarm rang.\n2. It is not the case that the alarm rang.\n3. Therefore, because the pump failed, the valve stuck. [1,2]", false},
		{"other clause start refused", "1. Perhaps the valve stuck and the alarm rang.\n2. Therefore, the alarm rang. [1]", false},
		{"knows-that complement refused","1. Alice knows that Bob is rich and Carol is poor.\n2. So, Carol is poor. [1]", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report, v := CheckEntailmentGate(tc.text, EntailmentGateOptions{Mode: "loose"})
			if v.Passed != tc.valid {
				t.Fatalf("want valid=%v: %s", tc.valid, v.Message)
			}
			if tc.valid && strings.Contains(tc.name, "frame") {
				found := false
				for _, w := range report.Warnings {
					found = found || w.Rule == "scope.clause_start"
				}
				if !found {
					t.Fatalf("admitted frame without a scope.clause_start warning")
				}
			}
		})
	}
}
