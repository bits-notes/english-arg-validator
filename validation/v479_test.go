package validation

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

//go:embed testdata/v479_fences.json
var v479Fences []byte

func TestV479Fences(t *testing.T) {
	var cases []struct {
		Name, Text, Hash, Rule string
		Baseline, Valid        bool
	}
	if err := json.Unmarshal(v479Fences, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			if tc.Hash != "" && fmt.Sprintf("%x", sha256.Sum256([]byte(tc.Text))) != tc.Hash {
				t.Fatal("fixture bytes changed")
			}
			r, v := CheckEntailmentGate(tc.Text, notesOn)
			if v.Passed != tc.Valid || tc.Rule != "" && !strings.Contains(strings.Join(docRules(r), " "), tc.Rule) {
				t.Fatalf("baseline=%v target=%v; rules=%v: %s", tc.Baseline, tc.Valid, docRules(r), v.Message)
			}
			if tc.Rule != "" {
				if tc.Rule == "amb.scaffold_trailing_hedge" {
					return // v47.9.2 withdraws the hedged scaffold itself.
				}
				for _, s := range r.Steps {
					if s.Refusal != nil && s.Refusal.Rule == "amb.every_trailing_modifier" && s.Refusal.Hint != v479ModifierHint {
						t.Errorf("hint %q", s.Refusal.Hint)
					}
				}
				if strings.HasPrefix(tc.Name, "fix-") || strings.HasPrefix(tc.Name, "fix2-") || strings.HasPrefix(tc.Name, "fix3-") {
					// Fix-pass fences 10/13 also have independent PP-attachment
					// refusals. Their target is the bare-predicate decision;
					// fix-19 separately checks the supported scoped control.
					return
				}
				rewrite := strings.Replace(tc.Text, "Every student ", "Every student is such that that student ", 1)
				// The addendum explicitly leaves conditional scaffolds and
				// scaffold syllogisms outside coverage. Exercise its supplied
				// conditional repair, or instantiate the scoped predicate.
				if tc.Name == "brief-4" {
					rewrite = "1. If Bob is rich, then every student is happy.\n2. Bob is rich.\n3. Therefore, every student is happy. [1,2]\n4. Alice is a student.\n5. Therefore, Alice is happy. [3,4]"
				} else if tc.Name == "claude/048" {
					rewrite = "1. If Alice is rich, then every student is happy.\n2. Alice is rich.\n3. Therefore, every student is happy. [1,2]\n4. Bob is a student.\n5. Therefore, Bob is happy. [3,4]"
				} else if tc.Name == "addendum-3" {
					rewrite = "1. Every student is such that that student is a person who is happy in the garden.\n2. Alice is a student.\n3. Therefore, Alice is a person who is happy in the garden. [1,2]"
				} else if tc.Name == "addendum-1" {
					rewrite = "1. Every person is such that that person is happy in the main.\n2. Alice is a person.\n3. Therefore, Alice is happy in the main. [1,2]"
				}
				if tc.Name == "codexA/015" || tc.Name == "codexB/013" || tc.Name == "codexB/056" || tc.Name == "codexA/011" || tc.Name == "codexA/061" || tc.Name == "codexB/014" || tc.Name == "codexB/055" || tc.Name == "codexB/016" || tc.Name == "addendum-1" {
					r, v := CheckEntailmentGate(rewrite)
					if v.Passed || !strings.Contains(strings.Join(docRules(r), " "), "amb.scaffold_trailing_hedge") {
						t.Fatalf("hedged scaffold must refuse: %s", v.Message)
					}
					return
				}
				if _, v := CheckEntailmentGate(rewrite); !v.Passed {
					t.Fatalf("suggested scaffold: %s", v.Message)
				}
			}
		})
	}
}

func TestV479ArgumentShapes(t *testing.T) {
	p := allStrictRules()
	for _, predicate := range []string{
		"is unlikely to pass", "fails to sleep", "is unable to sleep",
		"read the same book", "read exactly half of the books", "is a friend of fewer than three teachers",
		"is a person who admires the mayor",
		"was praised by the mayor", "is retracted", "was praised", "greets every teacher who admires the mayor",
	} {
		if !p.v479BarePredicate("Every student " + predicate) {
			t.Errorf("argument rejected: %s", predicate)
		}
	}
	for _, predicate := range []string{
		"is a person who is happy in the garden",
		"fails to sleep in the garden", "is unable to sleep on Monday", "is unlikely to pass often", "is retracted on Monday",
		"is happy because Bob is rich", "is happy unless Bob is rich", "is happy when Bob is rich",
		"is happy perhaps", "often sleeps", "sleeps in the garden", "sleeps on Monday", "is ready without exception",
	} {
		if p.v479BarePredicate("Every student " + predicate) {
			t.Errorf("adjunct accepted: %s", predicate)
		}
	}
}

func TestV479EveryConsumingRoute(t *testing.T) {
	// Exercise the common post-certificate guard for every catalog consumer,
	// including routes whose earlier strict rules currently prevent a certificate.
	arg, err := ParseNumberedArgumentAllowingNoConclusions("1. Every student is happy in the main.\n2. Therefore, Alice is happy in the main. [1]")
	if !err.Passed {
		t.Fatal(err)
	}
	forms := EntailmentGateForms()
	forms = append(forms, "FOL universal instantiation", "counting universal instantiation", "description universal instantiation", "notation equivalence", "n-place instantiation")
	for _, form := range forms {
		t.Run(form, func(t *testing.T) {
			report := EntailmentGateReport{Passed: true, Steps: []EntailmentGateStepReport{{Step: 2, Citations: []int{1}, Passed: true, Form: form}}}
			r, v := ambApply(arg, report, Result{Passed: true})
			want := !v479ConsumesPredicate(form)
			if v.Passed != want {
				t.Fatalf("want valid=%v got %v: %v", want, v.Passed, docRules(r))
			}
			if !want && !strings.Contains(strings.Join(docRules(r), " "), "amb.every_trailing_modifier") {
				t.Fatal(docRules(r))
			}
		})
	}
}

func TestV479NameSubjectAndOpaqueReuse(t *testing.T) {
	for _, text := range []string{
		"1. Alice sleeps in the garden.\n2. Therefore, Alice sleeps in the garden. [1]",
		"1. Every student sleeps in the garden.\n2. Therefore, every student sleeps in the garden. [1]",
	} {
		if _, v := CheckEntailmentGate(text); !v.Passed {
			t.Fatal(v.Message)
		}
	}
}
