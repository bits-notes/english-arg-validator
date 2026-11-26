package validation

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
	"golang.org/x/text/unicode/runenames"
)

// Closed punctuation/logic-symbol inventory, reviewed against the six sweep
// sets and repository tests/docs (docs/v47.8-validation.md). No Unicode category
// is admitted wholesale. ≤ is also explicitly required by the v47.8 contract.
// NBSP is absent from those corpora and is deliberately not admitted.
const v478Punctuation = "§¬·×–—‘’“”…′→↔⇒∀∃∆∈−∞∧∨∴∼≠≤≥≸≺≻≼≽≿⊢⊣⊥□⟨⟩"

func v478CharacterFailure(input string, offset int, r rune, id string) (EntailmentGateReport, Result, bool) {
	line := strings.Count(input[:offset], "\n") + 1
	start := strings.LastIndex(input[:offset], "\n") + 1
	column := utf8.RuneCountInString(input[start:offset])
	sourceLine := strings.SplitN(input[start:], "\n", 2)[0]
	prefix, _, _ := strings.Cut(strings.TrimSpace(sourceLine), ".")
	step, _ := strconv.Atoi(prefix)
	why := fmt.Sprintf("line %d: disallowed character U+%04X (%s)", line, r, runenames.Name(r))
	hint := fmt.Sprintf("Delete the invisible or unusual character U+%04X, or retype the word.", r)
	if id == "input.non_ascii_letter" {
		hint = v477LetterHint
	}
	refusal := &StepRefusal{Span: RefusalSpan{Step: step, Text: string(r), Start: column, End: column + 1}, Rule: id, Why: why, Hint: hint, RuleSource: "input"}
	steps := []EntailmentGateStepReport{{Step: step, Passed: false, NearestForm: id, Mismatch: id + ": " + why, Refusal: refusal}}
	return EntailmentGateReport{Passed: false, Steps: steps}, Result{Passed: false, Message: id + ": " + why, Details: map[string]any{"line": line, "steps": steps, "catalog": EntailmentGateCatalogVersion}}, true
}

// Scan every code point before any tokenisation, including declaration lines.
// Disallowed letters retain the established letter diagnostic.
func v478InputRefusal(input string) (EntailmentGateReport, Result, bool) {
	for offset, r := range input {
		if r == '\n' || r == '\t' || r == '\r' || r >= 0x20 && r <= 0x7e {
			continue
		}
		id := "input.disallowed_character"
		if unicode.IsLetter(r) {
			// Compatibility/full-width letters are excluded even when Unicode assigns
			// them to an otherwise safe script.
			if v477LetterScript(r) != "" && !(r >= 0xff00 && r <= 0xffef) {
				continue
			}
			id = "input.non_ascii_letter"
		} else if strings.ContainsRune(v478Punctuation, r) {
			continue
		}
		return v478CharacterFailure(input, offset, r, id)
	}
	// Only after the code-point gate, enforce v47.7's single-script token rule
	// on declarations as well as numbered lines. Digits/apostrophes do not reset
	// a token's script; CJK scripts deliberately share one group.
	for _, loc := range v477Words.FindAllStringIndex(input, -1) {
		script := ""
		for i, r := range input[loc[0]:loc[1]] {
			if !unicode.IsLetter(r) {
				continue
			}
			g := v477LetterScript(r)
			if script != "" && script != g {
				return v478CharacterFailure(input, loc[0]+i, r, "input.non_ascii_letter")
			}
			script = g
		}
	}
	return EntailmentGateReport{}, Result{}, false
}

func (policy strictRules) checkEntailmentGate(output string, options numberedArgumentOptions) (EntailmentGateReport, Result) {
	normalized := norm.NFC.String(output)
	if report, result, refused := v478InputRefusal(normalized); refused {
		return report, result
	}
	report, result := policy.checkEntailmentGateV478Core(normalized, options)
	// NFC must never turn a formerly unprovable argument into a proof (e.g.
	// different composed/decomposed names on the two sides of self-entailment).
	if result.Passed && normalized != output {
		oldReport, oldResult := policy.checkEntailmentGateV478Core(output, options)
		if !oldResult.Passed {
			return oldReport, oldResult
		}
	}
	return policy.v4797FrameHints(normalized, options, report, result)
}
