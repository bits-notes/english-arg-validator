package validation

import (
	"strings"
	"testing"
)

// v48.2 (design review, l2 early hits 11/24): coordinations inside subordinate clauses opened by the newly listed
// subordinators, inside that-less content complements of nouns, and inside an attitude complement grouped with
// "both" are never split out in loose. Strict refuses them too (grammar).
func TestV482LooseL2Holes(t *testing.T) {
	for _, tc := range []struct{ id, text string }{
		{"l2/codexB/014 given", "1. Alice is happy given Carol sleeps and Bob dances.\n2. Bob dances. [1]"},
		{"l2/codexB/053 content noun", "1. Alice's suspicion is Bob sleeps and Carol dances.\n2. Carol dances. [1]"},
		{"l2/codexB/055 in case", "1. Alice is happy in case Bob sleeps and Carol dances.\n2. Carol dances. [1]"},
		{"l2/codexB/056 assuming", "1. Alice is happy assuming Bob sleeps and Carol dances.\n2. Carol dances. [1]"},
		{"l2/codexB/057 supposing", "1. Alice is happy supposing Bob sleeps and Carol dances.\n2. Carol dances. [1]"},
		{"l2/codexB/058 notwithstanding", "1. Alice is happy notwithstanding Bob sleeps and Carol dances.\n2. Carol dances. [1]"},
		{"l2/codexB/059 modulo", "1. Alice is happy modulo Bob sleeps and Carol dances.\n2. Carol dances. [1]"},
		{"l2/codexB/060 subject to", "1. Alice is happy subject to Bob sleeps and Carol dances.\n2. Carol dances. [1]"},
		{"l2/codexA/062 believes both", "1. Alice believes both Carol sleeps and Bob dances.\n2. Therefore, It is the case that Bob dances. [1]"},
		{"knows that both", "1. Alice knows that both Carol sleeps and Bob dances.\n2. Therefore, Bob dances. [1]"},
		{"because both", "1. Alice is happy because both Carol sleeps and Bob dances.\n2. Therefore, Bob dances. [1]"},
		{"provided that", "1. Alice is happy provided that Carol sleeps and Bob dances.\n2. Therefore, Bob dances. [1]"},
		{"so long as", "1. Alice is happy so long as Carol sleeps and Bob dances.\n2. Therefore, Bob dances. [1]"},
		{"now that", "1. Alice is happy now that Carol sleeps and Bob dances.\n2. Therefore, Bob dances. [1]"},
		{"seeing that", "1. Alice is happy seeing that Carol sleeps and Bob dances.\n2. Therefore, Bob dances. [1]"},
		{"inasmuch as", "1. Alice is happy inasmuch as Carol sleeps and Bob dances.\n2. Therefore, Bob dances. [1]"},
		{"granted", "1. Alice is happy granted Carol sleeps and Bob dances.\n2. Therefore, Bob dances. [1]"},
		{"considering", "1. Alice is happy considering Carol sleeps and Bob dances.\n2. Therefore, Bob dances. [1]"},
		{"whereupon", "1. Alice left whereupon Carol sleeps and Bob dances.\n2. Therefore, Bob dances. [1]"},
		{"claim is", "1. Alice's claim is Bob sleeps and Carol dances.\n2. Therefore, Carol dances. [1]"},
		{"fear was", "1. Alice's fear was Bob left and Carol stayed.\n2. Therefore, Carol stayed. [1]"},
	} {
		for _, mode := range []string{"loose", "strict"} {
			_, v := CheckEntailmentGate(tc.text, EntailmentGateOptions{Mode: mode})
			passed := v.Passed
			if mode == "strict" {
				_, syn := strictNumberedArgumentResult(tc.text)
				passed = passed && syn
			}
			if passed {
				t.Errorf("%s: %s certifies a split out of a subordinate/complement clause", tc.id, mode)
			}
		}
	}
}

// v48.2 (design review, l2 Sonnet 11/24): a fronted sentence adverb or frame scopes over the whole line in loose; a split
// out from under it is refused, through UI and MP too (l2 claude/001, 019, 024, 083, 089, 091–095).
func TestV482LooseOpenerScopesWholeLine(t *testing.T) {
	for _, tc := range []struct{ id, text string }{
		{"claude/001 allegedly", "1. Allegedly, Alice is happy and Bob is rich.\n2. So, Bob is rich. [1]"},
		{"claude/083 MP", "1. Allegedly, Alice is happy and Bob is rich.\n2. If Bob is rich, then Carol sings.\n3. So, Bob is rich. [1]\n4. So, Carol sings. [2,3]"},
		{"claude/089 UI", "1. Allegedly, Alice is a student and Bob is a student.\n2. Every student is happy.\n3. So, Bob is a student. [1]\n4. So, Bob is happy. [2,3]"},
		{"reportedly", "1. Reportedly, Alice is happy and Bob is rich.\n2. So, Bob is rich. [1]"},
		{"presumably", "1. Presumably, Alice is happy and Bob is rich.\n2. So, Bob is rich. [1]"},
		{"probably", "1. Probably, Alice is happy and Bob is rich.\n2. So, Bob is rich. [1]"},
		{"hypothetically", "1. Hypothetically, Alice is happy and Bob is rich.\n2. So, Bob is rich. [1]"},
		{"arguably", "1. Arguably, Alice is happy and Bob is rich.\n2. So, Bob is rich. [1]"},
		{"officially", "1. Officially, Alice is a student and Bob is a student.\n2. So, Bob is a student. [1]"},
		{"according to", "1. According to Carol, Alice is happy and Bob is rich.\n2. So, Bob is rich. [1]"},
		{"three conjuncts", "1. Allegedly, Alice is happy and Bob is rich and Carol sleeps.\n2. So, Carol sleeps. [1]"},
		{"disjunction", "1. Allegedly, Alice is happy or Bob is rich.\n2. Alice is not happy.\n3. So, Bob is rich. [1,2]"},
	} {
		for _, mode := range []string{"loose", "strict"} {
			_, v := CheckEntailmentGate(tc.text, EntailmentGateOptions{Mode: mode})
			passed := v.Passed
			if mode == "strict" {
				_, syn := strictNumberedArgumentResult(tc.text)
				passed = passed && syn
			}
			if passed {
				t.Errorf("%s: %s certifies a split out from under a fronted opener", tc.id, mode)
			}
		}
	}
	// The veridical-subordinator WARN is unchanged: both readings assert the main clause.
	report, v := CheckEntailmentGate("1. Because the pump failed, the valve stuck and the alarm rang.\n2. Therefore, the alarm rang. [1]", EntailmentGateOptions{Mode: "loose"})
	if !v.Passed {
		t.Fatalf("veridical frame WARN should stay valid: %s", v.Message)
	}
	_ = report
}

// v48.2 (design review, s2): seals are closed atoms (no scaffold anaphor or outer-bound variable inside one), and "that N"
// with more than one N-binder in scope is refused rather than bound innermost.
func TestV482StrictS2Holes(t *testing.T) {
	for _, tc := range []struct{ id, text, rule string }{
		{"s2/codexB/023 seal anaphor", "Names: Alice\n1. Every student is such that that student [likes that student].\n2. Alice is a student.\n3. Alice [likes that student]. [1,2]", "strict.sealed_substitution"},
		// Explicit-variable seals are refused at the explicit-notation parse (strict.ungrouped); any refusal will do.
		{"seal outer variable", "Names: Alice\n1. Every x is such that x [likes x].\n2. Therefore, Alice [likes x]. [1]", "strict."},
		{"s2/codexA/046 same-noun binders", "Names: Alice\n1. Every student is such that some student is such that that student admires that student.\n2. Alice is a student.\n3. Therefore, some student is such that that student admires that student. [1,2]", "strict.ambiguous"},
	} {
		_, syn := strictNumberedArgumentResult(tc.text)
		_, v := CheckEntailmentGate(tc.text, EntailmentGateOptions{Mode: "strict"})
		if syn && v.Passed {
			t.Errorf("%s: strict certifies", tc.id)
		} else if !strings.Contains(v.Message, tc.rule) {
			t.Errorf("%s: want %s, got %s", tc.id, tc.rule, v.Message)
		}
	}
	// Controls: a seal with its own words, and distinct-noun nesting, stay valid.
	for _, text := range []string{
		"Names: Alice\n1. Every student is such that that student [likes the library].\n2. Alice is a student.\n3. Therefore, Alice [likes the library]. [1,2]",
		"Names: Alice\n1. Every student is such that some teacher is such that that student admires that teacher.\n2. Alice is a student.\n3. Therefore, some teacher is such that Alice admires that teacher. [1,2]",
	} {
		_, syn := strictNumberedArgumentResult(text)
		if _, v := CheckEntailmentGate(text, EntailmentGateOptions{Mode: "strict"}); !(syn && v.Passed) {
			t.Errorf("control should stay valid: %q: %s", text, v.Message)
		}
	}
}

// v48.2 (design review, l2 WARN-MISS claude/045, 046; codexB/002, 052): a trailing sentence adverb or "only if" on
// "A and B" warns with the wide alternative "(A and B) <tail>".
func TestV482LooseTrailingTailWarnsWide(t *testing.T) {
	for _, tc := range []struct{ text, wide string }{
		{"1. Leah is happy and Patel is rich officially.\n2. So, Leah is happy. [1]", "(Leah is happy and Patel is rich) officially"},
		{"1. Leah is happy and Patel is rich only if the lamp is lit.\n2. So, Leah is happy. [1]", "only if the lamp is lit, (Leah is happy and Patel is rich)"},
		{"1. Alice is happy and Bob is rich allegedly.\n2. Alice is happy. [1]", "(Alice is happy and Bob is rich) allegedly"},
		{"1. Alice is happy and Bob is rich purportedly.\n2. Alice is happy. [1]", "(Alice is happy and Bob is rich) purportedly"},
	} {
		report, v := CheckEntailmentGate(tc.text, EntailmentGateOptions{Mode: "loose"})
		found := false
		for _, w := range report.Warnings {
			if strings.Contains(w.Alternative, tc.wide) {
				found = true
			}
		}
		if v.Passed && !found {
			t.Errorf("%q: VALID without the wide alternative %q: %+v", tc.text, tc.wide, report.Warnings)
		}
	}
	// -ly adjectives and manner adverbs are not tails.
	if a, b := looseTailParts("Alice is happy and Bob is friendly"); b != "" {
		t.Errorf("'friendly' read as a tail: %q / %q", a, b)
	}
}

// Controls: the new triggers do not reach top-level coordinations.
func TestV482LooseL2Controls(t *testing.T) {
	for _, tc := range []struct{ name, text string }{
		{"content noun, adjective predicate", "1. Alice's idea is good and Bob sleeps.\n2. Therefore, Bob sleeps. [1]"},
		// writer neon/long-realistic-06 premise 21: the verb "has" belongs to the next conjunct, not a complement.
		{"content noun, later conjunct verb", "1. If Alice's response is causal and Bob has a cat and Carol sleeps, then Dan sings.\n2. Alice's response is causal.\n3. Bob has a cat.\n4. Carol sleeps.\n5. Therefore, Dan sings. [1,2,3,4]"},
		{"plain conjunction", "1. Alice sleeps and Bob dances.\n2. Therefore, Bob dances. [1]"},
		{"separate lines both", "1. Alice sleeps.\n2. Bob dances.\n3. Therefore, both Alice sleeps and Bob dances. [1,2]"},
	} {
		_, v := CheckEntailmentGate(tc.text, EntailmentGateOptions{Mode: "loose"})
		if !v.Passed {
			t.Errorf("%s: loose should certify: %s", tc.name, v.Message)
		}
	}
}
