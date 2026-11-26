package validation

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestV48LooseReadingFamilies(t *testing.T) {
	cases := []struct{ rule, sentence, words string }{
		{"scope.mixed_andor", "Ann sings and Bob dances or Cal reads", "Ann sings|Bob dances|Cal reads"},
		{"amb.connective-grouping", "Ann sings and Bob dances or Cal reads", "Ann sings|Bob dances|Cal reads"},
		{"cond.coordination_grouping", "Alice sleeps or Bob dances wildly in the garden", "Alice sleeps|Bob dances|wildly|garden"},
		{"coordination.clause", "The observer saw Ann and Bob left", "observer|saw|Ann|Bob|left"},
		{"comma.exact", "Ann sings, Bob dances", "Ann sings|Bob dances"},
		{"syntax", "Ann sings and Bob dances or Cal reads", "Ann sings|Bob dances|Cal reads"},
		{"amb.every_trailing_modifier", "Every student is happy in the story", "student|happy|story"},
		{"amb.scaffold_trailing_hedge", "Every student is such that that student is happy in the story", "student|happy|story"},
		{"amb.restrictor_pp", "Every student in the story is happy", "student|story|happy"},
		{"amb.coordination_pp", "Ann sings and Bob dances in the garden", "Ann|sings|Bob|dances|garden"},
		{"amb.conjunction-modifier", "Ann sings and Bob dances if Cal reads", "Ann|sings|Bob|dances|Cal|reads"},
		{"amb.pp-attachment", "Alice sees the student with the telescope", "Alice|sees|student|telescope"},
		{"amb.collective-coordination", "Ann and Bob lift the box", "Ann|Bob|lift|box"},
		{"amb.collective-plural", "The students lift the box", "students|lift|box"},
		{"amb.quantifier-negation", "Every student is not ready", "student|ready"},
		{"amb.quantifier-order", "Some teacher greets every student", "teacher|greets|student"},
		{"amb.negative-coordination", "Ann is not happy and Bob is ready", "Ann|happy|Bob|ready"},
		{"amb.negative-indefinite", "Alice does not insert a card", "Alice|insert|card"},
		{"amb.negative-adjunct", "Alice does not enter the card manually", "Alice|enter|card|manually"},
		{"scope.description_negation", "The present king of France is not bald", "present king|France|bald"},
		{"amb.bare-plural", "Dogs are dangerous", "Dogs|dangerous"},
		{"term.indefinite_singular", "A dog is friendly", "dog|friendly"},
		{"amb.bare-cardinality", "Two students are happy", "Two|students|happy"},
		{"amb.modal-flavour", "The guard may leave", "guard|leave"},
		{"cond.modus_tollens", "Bob will be home", "Bob|home"},
		{"cond.universal_modus_tollens", "Every student will be home", "student|home"},
		{"cond.disjunctive_syllogism", "Bob will be home or Ann sings", "Bob|home|Ann|sings"},
		{"opener.frame", "In the story, Ann sings and Bob dances", "story|Ann|sings|Bob|dances"},
		{"opener.adverb", "Arguably, Ann sings and Bob dances", "Arguably|Ann|sings|Bob|dances"},
		{"opener.ing_frame", "Following the script, Ann sings and Bob dances", "Following|script|Ann|sings|Bob|dances"},
		{"opener.ly_exception", "Daily the lamp is lit", "Daily|lamp|lit"},
		{"conditional.postposed_if", "Ann sings and Bob dances if Cal reads", "Ann|sings|Bob|dances|Cal|reads"},
		{"unless.anaphor", "The alarm sounds unless it is dead", "alarm|sounds|dead"},
		{"scope.elided_copula", "Either the men are quiet or fish", "men|quiet|fish"},
		{"amb.relative-head", "The mother of the student who sings is happy", "mother|student|sings|happy"},
		{"term.pronoun_cross_statement", "He greets Alice", "He|greets|Alice"},
		{"term.possessive_cross_statement", "His dog greets Alice", "His|dog|greets|Alice"},
	}
	seen := map[string]bool{}
	for _, tc := range cases {
		t.Run(tc.rule, func(t *testing.T) {
			seen[tc.rule] = true
			warnings := []GateWarning{{Step: 1, Rule: tc.rule, Hint: "CATALOG FALLBACK"}}
			populateLooseReadings(warnings, map[int]NumberedArgumentStep{1: {Number: 1, Statement: tc.sentence}}, nil)
			w := warnings[0]
			if looseReadingRenderers[tc.rule] == nil || w.Alternative == "CATALOG FALLBACK" {
				t.Fatal("required family used fallback")
			}
			if w.Reading == w.Alternative || w.Reading == "" || w.Alternative == "" {
				t.Fatalf("missing distinct readings: %+v", w)
			}
			for _, word := range strings.Split(tc.words, "|") {
				if !strings.Contains(w.Reading, word) || !strings.Contains(w.Alternative, word) {
					t.Errorf("lost %q: %+v", word, w)
				}
			}
		})
	}
	for rule := range looseReadingRenderers {
		if !seen[rule] {
			t.Errorf("renderer has no family test: %s", rule)
		}
	}
}

func TestV48LooseReadingGatedExamples(t *testing.T) {
	cases := []struct{ text, rule, reading, alternative string }{
		{v48Mixed, "scope.mixed_andor", "Ann sings and (Bob dances or Cal reads)", "(Ann sings and Bob dances) or Cal reads"},
		{v48Conditional, "cond.coordination_grouping", "(Alice sleeps) or (Bob dances wildly in the garden)", "in the garden, (Alice sleeps or Bob dances wildly) (the phrase frames the whole coordination)"},
		{"1. Every student is happy in the story.\n2. Alice is a student.\n3. Therefore, Alice is happy in the story. [1,2]", "amb.every_trailing_modifier", "Every student is such that that student is happy in the story", "in the story, (Every student is happy) (the phrase frames the whole claim)"},
		{"1. If Alice is home, then Bob will be home.\n2. It is not the case that Bob will be home.\n3. Therefore, it is not the case that Alice is home. [1,2]", "cond.modus_tollens", "'will'/'would'/'shall' as a plain future fact: Bob will be home", "presumptive future: Bob is presumably home"},
	}
	for _, tc := range cases {
		t.Run(tc.rule, func(t *testing.T) {
			report, result := CheckEntailmentGate(tc.text, EntailmentGateOptions{Mode: "loose"})
			if !report.Passed || !result.Passed {
				t.Fatalf("verdict changed: %+v", result)
			}
			found := false
			for _, w := range report.Warnings {
				if w.Rule == tc.rule {
					found = true
					if w.Reading != tc.reading || w.Alternative != tc.alternative {
						t.Errorf("got %+v", w)
					}
				}
			}
			if !found {
				t.Fatalf("missing warning: %+v", report.Warnings)
			}
			raw, err := json.Marshal(report)
			if err != nil {
				t.Fatal(err)
			}
			var wire struct {
				Warnings []map[string]any `json:"warnings"`
			}
			if err = json.Unmarshal(raw, &wire); err != nil {
				t.Fatal(err)
			}
			for _, w := range wire.Warnings {
				for _, key := range []string{"step", "rule", "why", "hint", "reading", "alternative"} {
					if _, ok := w[key]; !ok {
						t.Errorf("missing JSON field %s", key)
					}
				}
				if len(w) != 8 {
					t.Errorf("unexpected JSON fields: %v", w)
				}
			}
		})
	}
}

func TestV48LooseReadingFallback(t *testing.T) {
	warnings := []GateWarning{{Step: 1, Rule: "amb.some_future_family", Hint: "catalog hint"}}
	steps := map[int]NumberedArgumentStep{1: {Number: 1, Statement: "Bob dances"}}
	certificates := []EntailmentGateStepReport{{Step: 2, Citations: []int{1}, Passed: true, Paraphrase: "certified paraphrase"}}
	populateLooseReadings(warnings, steps, certificates)
	// design review (11/24, v48.1 install gate): the alternative renders the user's clause, never the catalog hint.
	// design review (11/24, v48.1 install gate): the reading is the line's own clause, not the step's certificate paraphrase.
	if warnings[0].Reading != "Bob dances" || warnings[0].Alternative != "Bob dances (read another way: some future family)" {
		t.Fatal(warnings)
	}
	if warnings[0].Hint != `Rewrite "Bob dances" so that it states the intended reading explicitly.` {
		t.Fatal(warnings)
	}
}

// Inventory prevents silently overlooking an existing admitted family. New
// default-admitted amb/scope families still get the documented fallback.
func TestV48LooseReadingFallbackInventory(t *testing.T) {
	data, err := os.ReadFile("testdata/v47_families.json")
	if err != nil {
		t.Fatal(err)
	}
	var families []struct {
		ID string `json:"id"`
	}
	if err = json.Unmarshal(data, &families); err != nil {
		t.Fatal(err)
	}
	fallback := map[string]bool{
		"amb.not-because": true, "amb.such-that-disjunction": true, "amb.comparative-ellipsis": true,
		"amb.relative-restriction": true, "amb.relative-coordination": true, "amb.adverb-attachment": true,
		"amb.indefinite-generic": true, "amb.some-plural": true,
	}
	for _, family := range families {
		rule := "amb." + family.ID
		if looseReadingRenderers[rule] == nil && !loosePostCertificateRefusals[rule] && !fallback[rule] {
			t.Errorf("undocumented fallback: %s", rule)
		}
	}
	for rule := range looseWarningFamilies {
		if looseReadingRenderers[rule] == nil {
			t.Errorf("syntax/retry family uses fallback: %s", rule)
		}
	}
}

func TestV48LooseReadingUsesCertifiedGrouping(t *testing.T) {
	// Same ambiguous sentence, opposite certified grouping. A renderer with a
	// fixed and/or precedence would describe a proof the gate never obtained.
	text := "1. Cal reads.\n2. Therefore, Ann sings and Bob dances or Cal reads. [1]"
	report, result := CheckEntailmentGate(text, EntailmentGateOptions{Mode: "loose"})
	if !result.Passed {
		t.Fatal(result)
	}
	for _, w := range report.Warnings {
		if w.Rule == "scope.mixed_andor" || w.Rule == "amb.connective-grouping" {
			if w.Reading != "(Ann sings and Bob dances) or Cal reads" || w.Alternative != "Ann sings and (Bob dances or Cal reads)" {
				t.Errorf("ignored certificate: %+v", w)
			}
		}
	}
}

func TestV48LooseReadingScopeEdges(t *testing.T) {
	r, a := looseCoordinationReading("Every student is happy or Bob dances")
	if r != "(Every student is happy) or (Bob dances)" || a != "Every student is such that (that student is happy or Bob dances)" {
		t.Fatalf("quantified subject scope: %s / %s", r, a)
	}
	r, a = looseFutureReading("Bob'll be home")
	if !strings.Contains(r, "Bob'll be home") || !strings.Contains(a, "Bob is presumably home") {
		t.Fatalf("contracted future: %s / %s", r, a)
	}
	r, a = looseQuantifierNegationReading("Leah did not read every book")
	if !strings.HasPrefix(r, "it is not the case that (every book") || !strings.HasPrefix(a, "every book is such that it is not") {
		t.Fatalf("object quantifier: %s / %s", r, a)
	}
	r, a = looseDescriptionReading("It is not the case that the present king of France is bald")
	if strings.Contains(r, "exists") || !strings.Contains(a, "exists") {
		t.Fatalf("wide description negation: %s / %s", r, a)
	}
}

func TestV48LooseReadingSourceRangeAndSyntax(t *testing.T) {
	steps := map[int]NumberedArgumentStep{
		1: {Number: 1, Statement: "If Alice is home, then Bob will be home"},
		3: {Number: 3, Statement: "It is not the case that Alice is home", Ranges: [][2]int{{1, 2}}},
	}
	w := []GateWarning{{Step: 3, Rule: "cond.modus_tollens"}}
	populateLooseReadings(w, steps, nil)
	if !strings.Contains(w[0].Reading, "Bob will be home") || strings.Contains(w[0].Reading, "Alice") {
		t.Fatal(w)
	}
	_, result, _, warnings := looseSyntax(v48Mixed, numberedArgumentOptions{})
	if !result.Passed || len(warnings) == 0 || warnings[0].Reading == "" || warnings[0].Alternative == "" {
		t.Fatalf("syntax-only fields: %+v %+v", result, warnings)
	}
}
