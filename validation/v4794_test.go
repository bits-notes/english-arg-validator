package validation

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestV4794Fences(t *testing.T) {
	for _, file := range []string{"v4794_fences.json", "v4794_historical_fences.json"} {
		raw, err := os.ReadFile("testdata/" + file)
		if err != nil {
			t.Fatal(err)
		}
		var rows []struct {
			Source, Text string
			Number       int
			Valid        bool
		}
		if err := json.Unmarshal(raw, &rows); err != nil {
			t.Fatal(err)
		}
		for _, tc := range rows {
			t.Run(fmt.Sprintf("%s/%s/%d", file, tc.Source, tc.Number), func(t *testing.T) {
				r, v := CheckEntailmentGate(tc.Text)
				if v.Passed != tc.Valid {
					t.Fatalf("want valid=%v: %s / %v", tc.Valid, v.Message, docRules(r))
				}
			})
		}
	}
}

func TestV4794Repro(t *testing.T) {
	// P/Q/R are not schematic letters; the supported alphabet is U through Z.
	// Whole-clause X/Y also fail without parentheses, so this does not isolate
	// the reported normalization bug. Pin both observations without fixing it.
	for _, rule := range []string{"If P and Q, then R", "If (P) and (Q), then R", "If X and Y, then Bob sleeps", "If (X) and (Y), then Bob sleeps"} {
		text := "1. " + rule + ".\n2. Rex sleeps.\n3. Fido sleeps.\n4. Therefore, Bob sleeps. [1,2,3]"
		_, v := CheckEntailmentGate(text)
		want := "does not match conclusion"
		if strings.Contains(rule, "X") {
			want = "an indefinite (a/an/some/someone ...)"
		}
		if v.Passed || !strings.Contains(v.Message, want) {
			t.Fatalf("%s: %s", rule, v.Message)
		}
	}
}

func TestV4794CompoundNameRoutes(t *testing.T) {
	for _, name := range []string{"Local Expectations", "Equal-and-Risky", "Action B", "C3", "EWL1", "Flerb2", "A1"} {
		for _, body := range []string{
			"1. If X is red, then X is warm.\n2. %s is red.\n3. Therefore, %s is warm. [1,2]",
			"1. %s is identical to Alice.\n2. Alice is red.\n3. Therefore, %s is red. [1,2]",
			"1. Alice is taller than %s.\n2. Therefore, Alice has the property of being taller than %s. [1]",
		} {
			text := "Names: " + name + "\n" + fmt.Sprintf(body, name, name)
			report, r := CheckEntailmentGate(text)
			// v47.9.6: declared names do not waive the shared identity
			// predicate grammar; comparative property abstraction is refused.
			if strings.Contains(body, "property of being taller") {
				if r.Passed || !strings.Contains(strings.Join(docRules(report), " "), "identity.extensional_context") {
					t.Fatalf("expected comparative-property refusal: %s", r.Message)
				}
			} else if !r.Passed {
				t.Fatalf("%s: %s", text, r.Message)
			}
			if report.Declarations == nil || len(report.Declarations.Names) != 1 || len(report.Declarations.Unused) != 0 {
				t.Fatalf("missing whole-name usage report: %+v", report.Declarations)
			}
		}
	}
}

func TestV4794DescriptionBoundaries(t *testing.T) {
	for _, tc := range []struct {
		term  string
		valid bool
	}{
		{"the sequence of the devil's deals", true},
		// design review: "with" can attach to a substituted frame's verb; only "of" is a value PP.
		{"the pilot with the badge", false},
		{"the man with the telescope", false},
		{"the six-month pilot of the four-day work week", true},
		{"the pilots with the badge", false},
		{"a pilot with the badge", false},
		{"the pilot of every city", false},
		{"the pilot of the city that is old", false},
		{"the sequence of the zorb's deals", false},
		{"the second way out", false},
		// Preserve the existing embedded-indefinite refusal, including this
		// supplemental request that conflicts with TestV472ConditionalInstance.
		{"the form of expected utility theory with a bounded utility function", false},
	} {
		text := "1. If X is a sequence, then X is finite.\n2. " + tc.term + " is a sequence.\n3. Therefore, " + tc.term + " is finite. [1,2]"
		_, r := CheckEntailmentGate(text)
		if r.Passed != tc.valid {
			t.Errorf("%s: %s", tc.term, r.Message)
		}
	}
	for _, term := range []string{"the second way out", "the form of expected utility theory with a bounded utility function"} {
		// These already pass UI on bbaff17; this task must not change that verdict.
		text := "1. Every sequence is finite.\n2. " + term + " is a sequence.\n3. Therefore, " + term + " is finite. [1,2]"
		if _, r := CheckEntailmentGate(text); !r.Passed {
			t.Errorf("UI %s: %s", term, r.Message)
		}
	}
	text := "1. HR recommends the City adopt the pilot.\n2. The pilot is identical to the six-month pilot of the four-day work week.\n3. Therefore, HR recommends the City adopt the six-month pilot of the four-day work week. [1,2]"
	if _, r := CheckEntailmentGate(text); r.Passed {
		t.Fatal("opaque direct identity substitution passed")
	}
}

func TestV4794NonCompounds(t *testing.T) {
	for _, word := range []string{"non-zero", "non-empty", "non-negative"} {
		text := "1. If the probability is " + word + ", then Alice wins.\n2. The probability is " + word + ".\n3. Therefore, Alice wins. [1,2]"
		if _, r := CheckEntailmentGate(text); !r.Passed {
			t.Errorf("%s: %s", word, r.Message)
		}
	}
	for _, text := range []string{"Alice is non happy", "Alice is non-zero and Bob is non happy", "Alice is non-", "Alice is non-3"} {
		id, _ := allStrictRules().v477InputRefusal(text)
		if id != "input.function_word_typo" {
			t.Errorf("missing bare non refusal: %s (%s)", text, id)
		}
	}
}
