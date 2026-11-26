package validation

import (
	"strings"
	"testing"
)

func TestV48StrictS3Compounds(t *testing.T) {
	for _, s := range []string{
		"the alarm battery is hot", "every badge holder is happy", "Alice is a badge holder",
		"Alice passes the load test", "Alice holds the alarm battery", "the backup generator starts",
		"the transfer switch works", "the alarm battery load test is hot", "the alarm-battery is hot",
		"every badge holder is such that that badge holder is happy",
	} {
		t.Run(s, func(t *testing.T) {
			g := strictGrammar{vocabulary: Vocabulary{Nouns: []string{"load"}}}
			r, e := g.parse(s)
			if e != nil {
				t.Fatal(e)
			}
			rr, e := g.parse(r.canonical)
			if e != nil || !folSame(r.f, rr.f) {
				t.Fatalf("roundtrip %s: %v", r.canonical, e)
			}
		})
	}
	for _, text := range []string{
		"Nouns: glorp flirp\n1. The glorp flirp is hot.\n2. Therefore, the glorp flirp is hot. [1]",
		"Nouns: glorp flirp\n1. Every glorp flirp is happy.\n2. Alice is a glorp flirp.\n3. Therefore, Alice is happy. [1,2]",
		"Nouns: glorp flirp\n1. Alice passes the glorp flirp.\n2. Therefore, Alice passes the glorp flirp. [1]",
	} {
		_, r := CheckStrictGate(text, EntailmentGateOptions{})
		if !r.Passed {
			t.Fatal(text, r.Message)
		}
	}
	_, r := CheckStrictGate("1. Alice is a badge holder.\n2. Therefore, Alice is a holder. [1]", EntailmentGateOptions{})
	if r.Passed {
		t.Fatal("compound entailed head")
	}
}

func TestV48StrictS3CompoundAmbiguity(t *testing.T) {
	g := strictGrammar{vocabulary: Vocabulary{Verbs: []string{"test:test", "battery:battery"}}}
	_, e := g.parse("the alarm test battery")
	if e == nil || !strings.Contains(e.Error(), "strict.ambiguous") {
		t.Fatalf("two complete noun/verb readings: %v", e)
	}
}

func TestV48StrictS3Possessives(t *testing.T) {
	for _, text := range []string{
		"Names: Bob\n1. Bob's student dances.\n2. Therefore, Bob's student dances. [1]",
		"1. If X's bicycle is locked outside the apartment, then X is at home.\n2. Leah's bicycle is locked outside the apartment.\n3. Therefore, Leah is at home. [1,2]",
		"1. The bakery's oven is hot.\n2. Therefore, the bakery's oven is hot. [1]",
		"1. Alice is identical to Leah.\n2. Alice's bicycle is hot.\n3. Therefore, Leah's bicycle is hot. [1,2]",
		"1. X's bicycle is hot.\n2. Therefore, Leah's bicycle is hot. [1]",
	} {
		_, r := CheckStrictGate(text, EntailmentGateOptions{})
		if !r.Passed {
			t.Fatal(text, r.Message)
		}
	}
	// v48.3 (design review s3 item 16): moving negation across a possessive description is refused in strict, both ways.
	if _, r := CheckStrictGate("1. Leah's bicycle is not hot.\n2. Therefore, it is not the case that Leah's bicycle is hot. [1]", EntailmentGateOptions{}); r.Passed {
		t.Fatal("negation moved across a possessive description")
	}
	for _, s := range []string{"Leah's bicycle is hot", "the bakery’s oven is hot", "X's alarm battery is hot"} {
		g := strictGrammar{}
		r, e := g.parse(s)
		if e != nil {
			t.Fatal(e)
		}
		rr, e := g.parse(r.canonical)
		if e != nil || !folSame(r.f, rr.f) {
			t.Fatalf("roundtrip %s: %v", r.canonical, e)
		}
	}
	for _, s := range []string{"every student's dog is hot", "nobody's bike is hot", "some student's dog is hot", "that student's dog is hot", "Leah's bicycle is happy in the story"} {
		if _, e := (strictGrammar{}).parse(s); e == nil {
			t.Fatal("accepted", s)
		}
	}
	for _, pred := range []string{"is famous", "is a legend", "is anonymous"} {
		report, r := CheckStrictGate("Adjectives: anonymous\n1. Alice is identical to Leah.\n2. Alice's bicycle "+pred+".\n3. Therefore, Leah's bicycle "+pred+". [1,2]", EntailmentGateOptions{})
		// v48.1 pb literal-identity ruling (2026-11-24): identity reaches the possessor of any predicate.
		_ = report
		if !r.Passed {
			t.Fatal(r.Message)
		}
	}
}

func TestV48StrictS3Passives(t *testing.T) {
	for _, s := range []string{"the permit was denied", "the permit was not denied", "the lease is signed by Mira", "Alice [is permitted to enter the archive]", "the bicycle is locked outside the apartment", "the permit was signed yesterday", "the letter is written", "the letter is written by the mayor"} {
		t.Run(s, func(t *testing.T) {
			_, r := CheckStrictGate("1. "+s+".\n2. Therefore, "+s+". [1]", EntailmentGateOptions{})
			if !r.Passed {
				t.Fatal(r.Message)
			}
		})
	}
	for _, s := range []string{"the permit was denied in the story", "the lease is signed by the law", "Alice denies the permit", "Alice is believed", "Alice is assumed", "Alice is sought", "Alice is dances", "Alice is went", "Alice is expected to dance", "the permit was denied that Alice sleeps"} {
		if _, e := (strictGrammar{}).parse(s); e == nil {
			t.Fatal("accepted", s)
		}
	}
	text := "Names: Imani\n1. Every badge holder [is permitted to enter the archive].\n2. If X holds a badge, then X is a badge holder.\n3. Imani holds a badge.\n4. Therefore, Imani is a badge holder. [2,3]\n5. Therefore, Imani [is permitted to enter the archive]. [1,4]"
	_, r := CheckStrictGate(text, EntailmentGateOptions{})
	if !r.Passed {
		t.Fatal(r.Message)
	}
	_, e := (strictGrammar{}).parse("The backup generator starts and the transfer switch works")
	if e == nil || e.(*strictError).rule != "strict.ungrouped" || !strings.Contains(e.(*strictError).hint, "(the backup generator starts) and (the transfer switch works)") {
		t.Fatal(e)
	}
}

func TestV48StrictS3Hints(t *testing.T) {
	for _, tc := range []struct{ s, word, reason string }{
		{"Alice holds 3 badges", "3", "numeral"},
		{"Alice holds two badges", "two", "numeral"},
		{"Alice is happy that Leah sleeps", "that", "that-clause"},
		{"every student's dog is hot", "every", "possessive of a quantifier"},
		{"nobody's bike is hot", "nobody", "possessive of a quantifier"},
		{"Alice is splendidacious", "splendidacious", "not licensed"},
		{"Alice holds a blorplet", "blorplet", "not licensed"},
		{"the blorplet is happy", "blorplet", "Nouns: blorplet"},
		{"every blorplet is happy", "blorplet", "Nouns: blorplet"},
		{"every badge blorplet is happy", "blorplet", "Nouns: badge blorplet"},
		{"the badge blorplet is happy", "blorplet", "Nouns: badge blorplet"},
	} {
		t.Run(tc.s, func(t *testing.T) {
			_, e := (strictGrammar{}).parse(tc.s)
			if e == nil {
				t.Fatal("accepted")
			}
			hint := e.(*strictError).hint
			if !strings.Contains(hint, tc.word) || !strings.Contains(hint, tc.reason) || strings.Contains(hint, "Seal the intended statement") {
				t.Fatal(hint)
			}
			if strings.Contains(tc.reason, "Nouns:") && strings.Contains(hint, "Verbs:") {
				t.Fatal(hint)
			}
		})
	}
}

func TestV48StrictS3CompoundLimits(t *testing.T) {
	for _, s := range []string{
		"the alarm battery badge holder test is hot",
		"every alarm battery badge holder test is hot",
		"Alice is an alarm battery badge holder test",
		"Alice passes the alarm battery badge holder test",
	} {
		if _, e := (strictGrammar{}).parse(s); e == nil {
			t.Fatal("accepted five-part compound", s)
		}
	}
}

func TestV48StrictS3DeclarationsCannotHideScope(t *testing.T) {
	for _, noun := range []string{"badge only", "two badges", "badge 3", "badge holder only", "badge not holder"} {
		text := "Nouns: " + noun + "\n1. The " + noun + " is happy.\n2. Therefore, the " + noun + " is happy. [1]"
		_, r := CheckStrictGate(text, EntailmentGateOptions{})
		if r.Passed {
			t.Fatal("declaration hid scope", text)
		}
	}
}

func TestV48StrictS3GateRetainsActualProblemHint(t *testing.T) {
	// Bob in the user's source must not be mistaken for an old placeholder hint.
	report, r := CheckStrictGate("1. Bob is happy.\n2. Therefore, Bob is happy. [1]", EntailmentGateOptions{})
	if r.Passed || len(report.Steps) == 0 || report.Steps[0].Refusal == nil {
		t.Fatal(r.Message)
	}
	hint := report.Steps[0].Refusal.Hint
	if !strings.Contains(hint, "“Bob”") || !strings.Contains(hint, "not licensed") {
		t.Fatal(hint)
	}
}
