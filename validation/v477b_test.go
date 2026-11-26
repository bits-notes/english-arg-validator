package validation

import (
	"strings"
	"testing"
)

// v47.7 follow-ups (design-review, 2026-11-22): non-confusable scripts are
// allowed as single-script tokens, and "just/only/exactly + numeral" is a
// predicate-internal determiner under the every-first convention.

func TestV477NonConfusableScripts(t *testing.T) {
	valid := []string{
		"1. Every city is large.\n2. 東京 is a city.\n3. Therefore, 東京 is large. [1,2]",
		"1. Every city is large.\n2. 東京タワー is a city.\n3. Therefore, 東京タワー is large. [1,2]",
		"1. Every city is large.\n2. 서울 is a city.\n3. Therefore, 서울 is large. [1,2]",
		"1. Every city is large.\n2. José is a city.\n3. Therefore, José is large. [1,2]",
	}
	for _, text := range valid {
		if _, result := CheckEntailmentGate(text); !result.Passed {
			t.Errorf("expected VALID: %q: %s", text, result.Message)
		}
	}
	refused := []string{
		// Cyrillic whole token.
		"1. Every city is large.\n2. Москва is a city.\n3. Therefore, Москва is large. [1,2]",
		// Greek whole token.
		"1. Every city is large.\n2. Αθήνα is a city.\n3. Therefore, Αθήνα is large. [1,2]",
		// Latin + Greek omicron, Latin + Cyrillic о.
		"1. Every student does nοt sleep.\n2. Alice is a student.\n3. Therefore, Alice does nοt sleep. [1,2]",
		"1. Every student does nоt sleep.\n2. Alice is a student.\n3. Therefore, Alice does nоt sleep. [1,2]",
		// Latin + Han in one token.
		"1. Every city is large.\n2. Tok東京 is a city.\n3. Therefore, Tok東京 is large. [1,2]",
		// Latin letter outside the Latin-1/Extended-A allowlist (IPA alpha).
		"1. Every student is tall.\n2. ɑlice is a student.\n3. Therefore, ɑlice is tall. [1,2]",
	}
	for _, text := range refused {
		report, result := CheckEntailmentGate(text)
		if result.Passed || !strings.Contains(strings.Join(docRules(report), " "), "input.non_ascii_letter") {
			t.Errorf("expected input.non_ascii_letter: %q: %s", text, result.Message)
		}
	}
}

func TestV477NumeralFocusDeterminer(t *testing.T) {
	valid := []string{
		"1. Every student read just one book.\n2. Alice is a student.\n3. Therefore, Alice read just one book. [1,2]",
		"1. Every student read only one book.\n2. Alice is a student.\n3. Therefore, Alice read only one book. [1,2]",
		"1. Every student read exactly one book.\n2. Alice is a student.\n3. Therefore, Alice read exactly one book. [1,2]",
	}
	for _, text := range valid {
		if _, result := CheckEntailmentGate(text); !result.Passed {
			t.Errorf("expected VALID: %q: %s", text, result.Message)
		}
	}
	refused := []string{
		"1. Every student is present only occasionally.\n2. Alice is a student.\n3. Therefore, Alice is present only occasionally. [1,2]",
		"1. Every student just sleeps.\n2. Alice is a student.\n3. Therefore, Alice just sleeps. [1,2]",
	}
	for _, text := range refused {
		report, result := CheckEntailmentGate(text)
		if result.Passed || !strings.Contains(strings.Join(docRules(report), " "), "amb.every_trailing_modifier") {
			t.Errorf("expected amb.every_trailing_modifier: %q: %s", text, result.Message)
		}
	}
}
