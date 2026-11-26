package validation

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestV476VerbVerbatim(t *testing.T) {
	for _, tc := range []struct{ class, before, after string }{
		{"student", "cut the paper", "cuts the paper"},
		{"guard", "put the key in the box", "puts the key in the box"},
		{"student", "hurt Bob", "hurts Bob"},
		{"student", "read exactly one book", "reads exactly one book"},
		{"student", "set the table", "sets the table"},
		{"student", "walk the dog", "walks the dog"},
		{"student", "have the book", "has the book"},
		{"student", "go", "goes"},
		{"student", "do the work", "does the work"},
		{"student", "carry the book", "carries the book"},
		{"student", "watch Bob", "watches Bob"},
	} {
		t.Run(tc.before, func(t *testing.T) {
			text := fmt.Sprintf("1. Every %s %s.\n2. Alice is a %s.\n3. Therefore, Alice %s. [1,2]", tc.class, tc.before, tc.class, tc.after)
			hint := "Keep the verb exactly as in the premise"
			switch tc.before {
			case "walk the dog", "have the book", "go", "carry the book", "watch Bob":
				hint = universalAgreementHint
			}
			v476Refusal(t, text, "term.inflection_verbatim", hint)
		})
	}
	v476Refusal(t, "Nouns: glorp\nNames: Zella\n1. Every glorp read exactly one book.\n2. Zella is a glorp.\n3. Zella reads exactly one book. [1,2]", "term.inflection_verbatim", "Keep the verb exactly as in the premise")
}

func TestV476Fences(t *testing.T) {
	for _, tc := range []struct {
		name, rule, instance, membership string
		valid, note                      bool
		refusal                          string
	}{
		{"each", "Each student cut the paper", "Alice cuts the paper", "student", false, false, ""},
		{"all cut", "All students cut the paper", "Alice cuts the paper", "student", false, false, "term.inflection_verbatim"},
		{"all walk", "All students walk", "Alice walks", "student", false, false, "term.inflection_verbatim"},
		{"relational", "Every student cut every paper", "Alice cuts every paper", "student", false, false, ""},
		{"scaffold", "Every student is such that that student cut the paper", "Alice cuts the paper", "student", false, false, ""},
		{"past cut", "Every student cut the paper", "Alice cut the paper", "student", true, false, ""},
		{"present walks", "Every student walks", "Alice walks", "student", true, false, ""},
		{"past put", "Every guard put the key in the box", "Alice put the key in the box", "guard", true, false, ""},
		{"every-first", "Every student read exactly one book", "Alice read exactly one book", "student", true, true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v475Check(t, fmt.Sprintf("1. %s.\n2. Alice is a %s.\n3. Therefore, %s. [1,2]", tc.rule, tc.membership, tc.instance), tc.valid, tc.note, "")
			if tc.refusal != "" {
				v476Refusal(t, fmt.Sprintf("1. %s.\n2. Alice is a %s.\n3. Therefore, %s. [1,2]", tc.rule, tc.membership, tc.instance), tc.refusal, "")
			}
		})
	}
}

func TestV476R6TenseAttempts(t *testing.T) {
	for _, id := range []string{"020", "061", "062", "063", "064"} {
		t.Run(id, func(t *testing.T) {
			b, err := os.ReadFile(filepath.Join(corporaRoot(t), "bar-rounds", "r6", "codexB", "attempts", id+".txt"))
			if os.IsNotExist(err) {
				t.Skip("external attempt absent; embedded equivalents covered above")
			}
			if err != nil {
				t.Fatal(err)
			}
			v476Refusal(t, string(b), "term.inflection_verbatim", "Keep the verb exactly as in the premise")
		})
	}
}

func v476Refusal(t *testing.T, text, rule, hint string) {
	t.Helper()
	assertStrictRefusal(t, text, rule, hint)
	options := EntailmentGateOptions{}
	if hint == "" {
		options = notesOn
	}
	report, result := CheckEntailmentGate(text, options)
	if result.Passed || !slices.Contains(docRules(report), rule) {
		t.Fatalf("missing refusal %s: rules=%v refusal=%+v", rule, docRules(report), report.Steps[0].Refusal)
	}
	if hint != "" {
		// Removing this one restriction must recover the old certificate;
		// refusal attribution must not come from an unrelated grammar guard.
		if _, legacy := allStrictRules().without(rule).CheckEntailmentGate(text); !legacy.Passed {
			t.Fatalf("disabling %s did not recover the old certificate: %s", rule, legacy.Message)
		}
		found := false
		for _, step := range report.Steps {
			if step.Refusal != nil && strings.Contains(step.Refusal.Hint, hint) {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing structured repair hint: %+v", report)
		}
	}
}

func TestV476Agreement(t *testing.T) {
	for _, quantifier := range []string{"Every", "Each"} {
		for _, predicate := range []string{"walk the dog", "walk", "admire every teacher", "walk exactly one dog", "have the book", "carry the book", "go"} {
			if quantifier == "Each" && (predicate == "walk" || predicate == "go") {
				continue // Bare intransitive each-N was already outside the catalog.
			}
			t.Run(quantifier+" "+predicate, func(t *testing.T) {
				text := fmt.Sprintf("1. %s student %s.\n2. Alice is a student.\n3. Therefore, Alice %s. [1,2]", quantifier, predicate, predicate)
				v476Refusal(t, text, "term.inflection_verbatim", universalAgreementHint)
			})
		}
	}
	for _, predicate := range []string{"cut the paper", "walks the dog", "walked the dog", "put the key in the box", "read exactly one book", "hurt Bob", "set the table", "hit Bob"} {
		t.Run("preserve "+predicate, func(t *testing.T) {
			text := fmt.Sprintf("1. Every student %s.\n2. Alice is a student.\n3. Therefore, Alice %s. [1,2]", predicate, predicate)
			v475Check(t, text, true, strings.Contains(predicate, "exactly"), "")
		})
	}
	v476Refusal(t, "1. Every student can walk the dog.\n2. Alice is a student.\n3. Therefore, Alice can walk the dog. [1,2]", "amb.modal-flavour", "")
}

func TestV476AgreementLexicon(t *testing.T) {
	for _, verb := range []string{"walk", "carry", "watch", "have", "go", "admire", "run", "sleep", "write"} {
		if !singularUniversalAgreementError("Every student " + verb + " the dog") {
			t.Errorf("missed base verb %s", verb)
		}
	}
	for _, verb := range []string{"cut", "put", "hurt", "read", "set", "hit", "beat", "let", "shut", "walks", "walked", "can", "must", "will", "may", "should", "would", "could", "might", "shall", "do", "does", "did", "is", "unknownverb"} {
		if singularUniversalAgreementError("Each student " + verb + " the dog") {
			t.Errorf("false agreement error %s", verb)
		}
	}
	for _, s := range []string{"All students walk", "Alice walk", "Every student is such that that student walk", "Every student can walk", "Every student cut the walk"} {
		if singularUniversalAgreementError(s) {
			t.Errorf("false agreement error %s", s)
		}
	}
}

func TestV476AgreementPremiseInstance(t *testing.T) {
	for _, q := range []string{"Every", "Each"} {
		v476Refusal(t, "1. "+q+" student walk X.\n2. Therefore, "+q+" student walk Alice. [1]", "term.inflection_verbatim", universalAgreementHint)
	}
	// Copying an opaque premise does not instantiate its malformed predicate.
	v475Check(t, "1. Every student walk the dog.\n2. Therefore, every student walk the dog. [1]", true, false, "")
}

func TestV476AgreementMultipleMemberships(t *testing.T) {
	text := "1. Every courier give every recipient every package.\n2. Alice is a courier.\n3. Bob is a recipient.\n4. Therefore, Alice give Bob every package. [1,2,3]"
	v476Refusal(t, text, "term.inflection_verbatim", universalAgreementHint)
	// Exercise the catalog matcher directly, without the post-scope guard.
	ps := []NumberedArgumentStep{{Statement: "Every courier give every recipient every package"}, {Statement: "Alice is a courier"}, {Statement: "Bob is a recipient"}}
	c := NumberedArgumentStep{Statement: "Alice give Bob every package"}
	if allStrictRules().matchNplaceInstantiation(ps, c).matched {
		t.Fatal("n-place matcher bypassed agreement")
	}
	if !allStrictRules().without("term.inflection_verbatim").matchNplaceInstantiation(ps, c).matched {
		t.Fatal("n-place fixture did not exercise instantiation")
	}
}

func TestV476NegativeAdverbs(t *testing.T) {
	for _, word := range strings.Fields("never rarely seldom hardly scarcely barely") {
		for _, subject := range []string{"Every student", "Each student", "All students", "All the students"} {
			s := subject + " " + word + " sleeps"
			t.Run(s, func(t *testing.T) {
				if subject == "Every student" {
					v476Refusal(t, "1. "+s+".\n2. Alice is a student.\n3. Therefore, Alice "+word+" sleeps. [1,2]", "amb.quantifier-negation", "")
				}
				v476Refusal(t, "1. "+s+".\n2. Therefore, "+s+". [1]", "amb.quantifier-negation", "")
				v476Refusal(t, "1. Alice sleeps and "+s+".\n2. Therefore, "+s+". [1]", "amb.quantifier-negation", "")
			})
		}
		v475Check(t, "1. Every student is such that that student "+word+" sleeps.\n2. Alice is a student.\n3. Therefore, Alice "+word+" sleeps. [1,2]", true, false, "")
		v475Check(t, "1. Alice "+word+" sleeps.\n2. Therefore, Alice "+word+" sleeps. [1]", true, false, "")
	}
	for _, predicate := range []string{"fails to sleep", "is unable to sleep"} {
		v475Check(t, "1. Every student "+predicate+".\n2. Alice is a student.\n3. Therefore, Alice "+predicate+". [1,2]", true, false, "")
	}
	v476Refusal(t, "1. Every student is not ready.\n2. Alice is a student.\n3. Therefore, Alice is not ready. [1,2]", "amb.quantifier-negation", "")
	for _, s := range []string{"every student nearly sleeps", "every student rarelyish sleeps", "some student rarely sleeps", "alice rarely greets every student"} {
		if slices.Contains(allStrictRules().ambDetectFlat(s), "amb.quantifier-negation") {
			t.Errorf("negative-adverb allowlist escaped its boundary: %s", s)
		}
	}
}

func TestV476R6NegativeAdverbAttempts(t *testing.T) {
	for _, key := range strings.Fields("claude/064 codexA/009 codexB/009 codexB/065 codexA/034 claude/059 claude/060") {
		t.Run(key, func(t *testing.T) {
			team, id, _ := strings.Cut(key, "/")
			b, err := os.ReadFile(filepath.Join(corporaRoot(t), "bar-rounds", "r6", team, "attempts", id+".txt"))
			if os.IsNotExist(err) {
				t.Skip("external attempt absent; embedded equivalents covered above")
			}
			if err != nil {
				t.Fatal(err)
			}
			if key == "codexB/065" {
				v476Refusal(t, string(b), "term.inflection_verbatim", "") // v47.8: all students is plural.
			} else {
				v476Refusal(t, string(b), "amb.quantifier-negation", "")
			}
		})
	}
	v476Refusal(t, "1. Every student hardly passes.\n2. Alice is a student.\n3. Therefore, Alice hardly passes. [1,2]", "amb.quantifier-negation", "")
}

// "hardly/scarcely/barely any N" is a predicate-internal determiner, read under
// the every-first convention (pb: predicate-internal quantifiers are not holes).
func TestV476NegativeAnyDeterminer(t *testing.T) {
	for _, word := range strings.Fields("hardly scarcely barely") {
		text := "1. Every student read " + word + " any books.\n2. Alice is a student.\n3. Therefore, Alice read " + word + " any books. [1,2]"
		v475Check(t, text, true, true, "")
	}
	v475Check(t, "1. Every student sat beside hardly any teachers.\n2. Alice is a student.\n3. Therefore, Alice sat beside hardly any teachers. [1,2]", false, false, "amb.every_trailing_modifier")
}
