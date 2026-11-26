package validation

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func assertV48UserReading(t *testing.T, s string, words ...string) {
	t.Helper()
	if s == "" || strings.Contains(s, "SEMI-FORMAL") || strings.ContainsAny(s, "{}∀∃∧∨¬→↔⇒⊢⊥□◇") {
		t.Fatalf("not user English: %q", s)
	}
	for _, word := range words {
		if !strings.Contains(s, word) {
			t.Errorf("missing %q in %q", word, s)
		}
	}
}

func TestV48Loose3UniversalAllModes(t *testing.T) {
	text := "1. Every student sleeps.\n2. Alice is a student.\n3. Therefore, Alice sleeps. [1,2]"
	for _, mode := range []string{"", "legacy", "strict", "loose"} {
		t.Run(mode, func(t *testing.T) {
			r, v := CheckEntailmentGate(text, EntailmentGateOptions{Mode: mode})
			if !r.Passed || !v.Passed || len(r.Warnings) != 0 {
				t.Fatal(r, v)
			}
			s := r.Steps[0]
			raw, _ := json.Marshal(v.Details["steps"])
			// The legacy gate stays byte-identical to v47.9.10: no readings in unset/legacy mode.
			if mode == "" || mode == "legacy" {
				if s.Reading != "" || strings.Contains(string(raw), `"reading":`) {
					t.Fatal("legacy mode must not carry readings:", string(raw))
				}
				return
			}
			assertV48UserReading(t, s.Reading, "Every student is such that that student sleeps", "Alice is a student", "so Alice sleeps")
			if mode != "strict" && !strings.Contains(s.Paraphrase, "SEMI-FORMAL") {
				t.Fatal("historical paraphrase changed", s)
			}
			if !strings.Contains(string(raw), `"reading":`) {
				t.Fatal(string(raw))
			}
		})
	}
	r, _ := CheckStrictGate(text, EntailmentGateOptions{})
	assertV48UserReading(t, r.Steps[0].Reading, "student", "Alice", "sleeps")
}

func TestV48Loose3Families(t *testing.T) {
	cases := []struct{ form, source, want string }{
		{"non-copular universal instantiation", "Every student sleeps", "Every student is such that that student sleeps"},
		{"universal instantiation", "Every student is happy", "Every student is such that that student is happy"},
		{"modus ponens", "If Alice sleeps, then Bob dances", "if (Alice sleeps), then (Bob dances)"},
		{"conjunction elimination", "Alice sleeps and Bob dances", "both (Alice sleeps) and (Bob dances)"},
		{"disjunction introduction", "Alice sleeps or Bob dances in the garden", "either (Alice sleeps) or (Bob dances in the garden)"},
		{"double negation", "It is not the case that Alice sleeps", "it is not the case that (Alice sleeps)"},
		{"notation equivalence", "every x is such that x is happy", "every x is such that (x is happy)"},
		{"FOL conjunction elimination", `atom{"dances", "Alice"} and Bob sleeps`, `both (the predicate (dances) holds of (Alice)) and (Bob sleeps)`},
		{"identity substitution", "Alice is identical to Bob", "Alice is identical to Bob"},
		{"counting introduction", "At least two students sleep", "At least two students sleep"},
		{"description introduction", "The king is happy", "The king is happy"},
		{"property generalization", "Alice is happy", "Alice is happy"},
		{"necessity elimination", "Necessarily Alice sleeps", "Necessarily Alice sleeps"},
		{"relative clause inference", "Alice who dances sleeps", "Alice who dances sleeps"},
		{"schematic instantiation of a premise", "Alice sleeps", "Alice sleeps"},
		{"conditional proof", "If Alice sleeps, then Bob dances", "if (Alice sleeps), then (Bob dances)"},
	}
	for _, tc := range cases {
		t.Run(tc.form, func(t *testing.T) {
			arg := NumberedArgument{Steps: []NumberedArgumentStep{{Number: 1, Statement: tc.source}, {Number: 2, Statement: "Alice sleeps"}}}
			r := EntailmentGateReport{Steps: []EntailmentGateStepReport{{Step: 2, Passed: true, Form: tc.form, Citations: []int{1}}}}
			populateStepReadings(&r, arg, nil)
			assertV48UserReading(t, r.Steps[0].Reading, "Alice")
			if r.Steps[0].Reading != tc.want+"; so Alice sleeps" {
				t.Fatal(r.Steps[0].Reading)
			}
		})
	}
}

func TestV48Loose3AttributionAndDedupe(t *testing.T) {
	text := "1. Ann sings and Bob dances or Cal reads.\n2. Therefore, Ann sings. [1]\n3. Therefore, Ann sings. [1]"
	r, v := CheckEntailmentGate(text, EntailmentGateOptions{Mode: "loose"})
	if !v.Passed || len(r.Warnings) != 2 {
		t.Fatal(r, v)
	}
	for i, w := range r.Warnings {
		if w.Step != i+2 || w.Line != 1 || w.Rule != "scope.mixed_andor" || !reflect.DeepEqual(w.Rules, []string{"scope.mixed_andor", "amb.connective-grouping"}) {
			t.Fatal(w)
		}
		assertV48UserReading(t, r.Steps[i].Reading, "Ann sings", "Bob dances", "Cal reads")
		if !strings.HasPrefix(r.Steps[i].Reading, w.Reading+"; so ") {
			t.Fatal(r.Steps[i])
		}
	}
	// A source used to establish two different groupings must be rendered per certificate.
	lines := map[int]NumberedArgumentStep{1: {Number: 1, Statement: "Ann sings and Bob dances or Cal reads"}}
	cs := []EntailmentGateStepReport{{Step: 2, Passed: true, Citations: []int{1}, Paraphrase: `"Bob dances or Cal reads"`}, {Step: 3, Passed: true, Citations: []int{1}, Paraphrase: `"Ann sings and Bob dances"`}}
	ws := attributeLooseWarnings([]GateWarning{{Step: 1, Rule: "scope.mixed_andor", Why: "first", Hint: "first hint"}, {Step: 1, Rule: "amb.connective-grouping", Why: "second"}}, lines, cs)
	if len(ws) != 2 || ws[0].Reading == ws[1].Reading || ws[0].Why != "first" || ws[0].Hint != "first hint" {
		t.Fatal(ws)
	}
}

func TestV48Loose3CatalogAndFailedSteps(t *testing.T) {
	for _, form := range EntailmentGateForms() {
		arg := NumberedArgument{Steps: []NumberedArgumentStep{{Number: 1, Statement: "Alice sleeps"}, {Number: 2, Statement: "Bob dances"}}}
		r := EntailmentGateReport{Steps: []EntailmentGateStepReport{{Step: 2, Passed: true, Form: form, Citations: []int{1}}, {Step: 3}}}
		populateStepReadings(&r, arg, nil)
		assertV48UserReading(t, r.Steps[0].Reading, "Alice sleeps", "so Bob dances")
		if r.Steps[1].Reading != "" {
			t.Fatal("failed step got a reading")
		}
		if stepReadingFamily(form) == "" {
			t.Log("fallback:", form)
		}
	}
}

func TestV48Loose3NotationAndRanges(t *testing.T) {
	for i, text := range []string{
		"1. Alice is happy.\n2. Therefore, atom{\"is/happy\", \"alice\"}. [1]",
		"1. Every student is happy.\n2. Therefore, every x is such that if x is a student then x is happy. [1]",
	} {
		r, v := CheckEntailmentGate(text, EntailmentGateOptions{Mode: "loose"})
		// The material/ordinary conditional guard still refuses the second
		// argument; its passed certificate nevertheless needs a reading.
		if v.Passed != (i == 0) || !r.Steps[0].Passed {
			t.Fatal(v)
		}
		assertV48UserReading(t, r.Steps[0].Reading, "happy")
	}
	arg := NumberedArgument{Steps: []NumberedArgumentStep{{Number: 1, Statement: "Alice sleeps"}, {Number: 2, Statement: "Bob dances"}, {Number: 3, Statement: "If Alice sleeps, then Bob dances"}}}
	r := EntailmentGateReport{Steps: []EntailmentGateStepReport{{Step: 3, Passed: true, Form: "conditional proof", Ranges: [][2]int{{1, 2}}}}}
	populateStepReadings(&r, arg, nil)
	if r.Steps[0].Reading != "assuming (Alice sleeps; so Bob dances); so if (Alice sleeps), then (Bob dances)" {
		t.Fatal(r.Steps[0])
	}
	assertV48UserReading(t, stepReadingClause(`every x is such that atom{"greets", x, "Alice"}`, ""), "x greets Alice")
	assertV48UserReading(t, stepReadingClause(`name{"Alice"} is identical to name{"Alice"}`, ""), "Alice is identical to Alice")
}

func TestV48Loose3RetryPremiseAttribution(t *testing.T) {
	text := "1. If he sleeps, then Bob dances.\n2. He sleeps.\n3. Therefore, Bob dances. [1,2]\n4. Therefore, Bob dances. [1,2]"
	r, v := CheckEntailmentGate(text, EntailmentGateOptions{Mode: "loose"})
	if !v.Passed || len(r.Warnings) != 2 {
		t.Fatal(r, v)
	}
	for i, w := range r.Warnings {
		if w.Step != i+3 || w.Line != 1 || w.Rule != "term.pronoun_cross_statement" {
			t.Fatal(w)
		}
		if !strings.Contains(w.Reading, "he sleeps") {
			t.Fatal("lost the ambiguous source", w)
		}
	}
}
