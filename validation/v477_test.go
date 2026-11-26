package validation

import (
	_ "embed"
	"encoding/json"
	"strings"
	"testing"
)

//go:embed testdata/v477_fences.json
var v477Fences []byte

func TestV477Fences(t *testing.T) {
	var cases []struct{ Name, Text, Rule string }
	if err := json.Unmarshal(v477Fences, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			r, v := CheckEntailmentGate(tc.Text, notesOn)
			if tc.Rule == "" {
				if !v.Passed {
					t.Fatalf("must remain VALID: %s", v.Message)
				}
				return
			}
			if v.Passed {
				t.Fatal("must be refused")
			}
			if !strings.Contains(strings.Join(docRules(r), " "), tc.Rule) {
				t.Fatalf("want %s, got %v: %s", tc.Rule, docRules(r), v.Message)
			}
		})
	}
}

func TestV477LexicalBoundaries(t *testing.T) {
	p := allStrictRules()
	for _, s := range []string{"José", "Zoë", "Łukasz", "ø", "ç", "å", "curly ’ — ∴ ⊢"} {
		if id, _ := p.v477InputRefusal(s); id != "" {
			t.Errorf("unexpected %s: %s", s, id)
		}
	}
	// Non-confusable scripts are allowed as single-script tokens (design review, 2026-11-22).
	for _, s := range []string{"漢", "東京", "東京タワー", "서울", "日々"} {
		if id, _ := p.v477InputRefusal(s); id != "" {
			t.Errorf("unexpected %s: %s", s, id)
		}
	}
	for _, s := range []string{"nοt", "nоt", "αβ", "нет", "Москва", "Tok東京", "ɑlice"} {
		if id, _ := p.v477InputRefusal(s); id != "input.non_ascii_letter" {
			t.Errorf("missed %s", s)
		}
	}
	for _, s := range []string{"neever", "nevr", "nevar", "nveer", "n3ver", "néver"} {
		if !v477Near(s, "never") {
			t.Errorf("missed %s", s)
		}
	}
	p.vocabulary = &Vocabulary{Nouns: []string{"nevar"}}
	if id, _ := p.v477InputRefusal("nevar"); id != "" {
		t.Fatal("declaration ignored")
	}
	for _, w := range []string{"quickly", "carefully", "happily", "soundly"} {
		if !v477Manner(w) {
			t.Errorf("missing manner %s", w)
		}
	}
	for _, w := range []string{"infrequently", "occasionally", "rarely", "seldomly", "scarcely", "hardly", "barely", "uncommonly", "sporadically", "intermittently", "madeuply"} {
		if v477Manner(w) {
			t.Errorf("unsafe manner %s", w)
		}
	}
}

func TestV477RouteBoundaries(t *testing.T) {
	p := allStrictRules()
	for _, s := range []string{"All sheep shed wool", "All the deer shed antlers", "All fish individually read exactly one book", "All aircraft fly", "All sheep and deer shed wool", "Alice and Bob sleep", "Alice and Bob shed wool", "Alice and Bob frob"} {
		if !p.v477PluralSubject(s) {
			t.Errorf("plural subject missed: %s", s)
		}
		out, ok := p.universalAgreementRefusal(s)
		if !ok || !strings.HasPrefix(out.mismatch, "term.inflection_verbatim:") {
			t.Errorf("unguarded matcher: %s", s)
		}
	}
	for _, s := range []string{"Every sheep sheds wool", "Each deer shed antlers", "Alice reads books and papers", "If Alice sleeps and Bob sleeps then Carol sleeps", "Sam results in Ron and Ron is a bad or catastrophic outcome"} {
		if p.v477PluralSubject(s) {
			t.Errorf("false plural: %s", s)
		}
	}
	// The final guard protects routes that bypass the simple universal matcher,
	// including premise instances, n-place, copular and distribution certificates.
	for _, form := range []string{"universal instantiation", "non-copular universal instantiation", "relational universal instantiation", "n-place instantiation", "schematic instantiation", "distribution"} {
		steps := map[int]NumberedArgumentStep{1: {Number: 1, Statement: "All sheep shed wool"}}
		c := NumberedArgumentStep{Number: 2, Statement: "Alice shed wool", Citations: []int{1}}
		if s := p.round2TermFailure(c, steps, EntailmentGateStepReport{Passed: true, Form: form}); !strings.HasPrefix(s, "term.inflection_verbatim:") {
			t.Errorf("route %s: %s", form, s)
		}
	}
	if !p.v477AdverbialRefused("Every student little attends") {
		t.Fatal("pre-verbal quantity adverb escaped allowlist")
	}
	for _, adv := range strings.Fields("still ever yet anymore once again yesterday nevermore zorbly") {
		if !p.v477AdverbialRefused("Every student " + adv + " sleeps") {
			t.Errorf("unlisted adverb %s", adv)
		}
	}
	for _, s := range []string{"Alice nevermore sleeps", "Every student is such that that student nevermore sleeps", "Every student is friendly", "Every student reads little", "Every student read hardly any books", "Every student who infrequently sleeps is tired", "Every student who sleeps infrequently is tired"} {
		if p.v477AdverbialRefused(s) {
			t.Errorf("false adverb refusal: %s", s)
		}
	}
}

func TestV477UnusedPremisesAndHints(t *testing.T) {
	for _, tc := range []struct{ statement, rule, hint string }{
		{"Alice does nοt sleep", "input.non_ascii_letter", v477LetterHint},
		{"Alice neverr sleeps", "input.function_word_typo", `possible misspelling of "never"`},
	} {
		report, result := CheckEntailmentGate("1. Alice is tall.\n2. " + tc.statement + ".\n3. Therefore, Alice is tall. [1]")
		if result.Passed {
			t.Fatal("unused premise escaped input guard")
		}
		found := false
		for _, step := range report.Steps {
			if step.Refusal != nil && step.Refusal.Rule == tc.rule && step.Refusal.Hint == tc.hint && step.Refusal.Span.Step == 2 {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing located hint for %s: %+v", tc.rule, report)
		}
	}
	if _, r := CheckEntailmentGate("Nouns: nevar\n1. Every nevar is tall.\n2. Alice is a nevar.\n3. Therefore, Alice is tall. [1,2]"); r.Passed || r.Details["rule"] != "decl.function_word_lookalike" {
		t.Fatalf("nevar declaration escaped: %s", r.Message)
	}
	for _, text := range []string{
		"1. Alice ever sleeps.\n2. Therefore, Alice ever sleeps. [1]",
	} {
		if _, r := CheckEntailmentGate(text); !r.Passed {
			t.Fatalf("declaration/known adverb changed: %s", r.Message)
		}
	}
	report, _ := CheckEntailmentGate("1. All sheep shed wool.\n2. Alice is a sheep.\n3. Therefore, Alice shed wool. [1,2]")
	found := false
	for _, step := range report.Steps {
		if step.Refusal != nil && strings.Contains(step.Refusal.Hint, "Every sheep sheds wool") {
			found = true
		}
	}
	if !found {
		t.Fatal("missing structured every-sheep repair")
	}
}
