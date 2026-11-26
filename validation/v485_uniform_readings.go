package validation

import (
	"fmt"
	"regexp"
	"strings"
)

// v48.5 (design review audit ruling): a warned family may WARN only if the certificate reads it uniformly across every
// occurrence in the step; it is REFUSED when the step needs different readings at different occurrences in the
// certified direction (the description-negation pattern: wide in the premise, narrow in the conclusion).
//
// The certificate does not record per-occurrence readings, so uniformity is tested structurally per clause unit:
// an occurrence is a clause unit (ambUnits) of a step line that contains the family's key noun phrase. The step is
// uniform when there is at most one distinct occurrence unit, or when every occurrence unit recurs verbatim in
// another line of the step (atomic reuse: one reading per clause). Otherwise the certificate relates different
// occurrences of the noun phrase, which may need different readings: refused.
//
// Families tested (the key NP is family-specific): amb.indefinite-generic and term.indefinite_singular (an
// indefinite "a/an/some N" that is not a predicate nominal) and amb.collective-plural / amb.collective-coordination
// (a plural subject head).

const looseMixedReadingRule = "loose.mixed_reading"

var looseUniformFamilies = map[string]func(string) []string{
	"amb.indefinite-generic":      looseIndefiniteNouns,
	"term.indefinite_singular":    looseIndefiniteNouns,
	"amb.collective-plural":       loosePluralSubjects,
	"amb.collective-coordination": loosePluralSubjects,
}

func looseUnitWords(s string) []string {
	return strings.Fields(strings.NewReplacer(",", " ", ".", " ", "(", " ", ")", " ", ";", " ", ":", " ").Replace(strings.ToLower(s)))
}

// looseIndefiniteNouns: nouns after a/an/some that are not predicate nominals (right after a copula).
func looseIndefiniteNouns(s string) []string {
	w := looseUnitWords(s)
	var out []string
	// Subject position only (the unit starts with the indefinite): amb.indefinite-generic is a subject family, and an
	// object indefinite changes nothing across an identity step ("Alice owns a dog ⊢ Bob owns a dog").
	if len(w) >= 2 && wordSet("a an some")[w[0]] {
		out = append(out, strings.TrimSuffix(w[1], "s"))
	}
	return out
}

// loosePluralSubjects: the subject head (the word before the first finite verb), singularized.
func loosePluralSubjects(s string) []string {
	subject, pred := looseSubject(s)
	if pred == "" {
		return nil
	}
	w := looseUnitWords(subject)
	if len(w) == 0 {
		return nil
	}
	head := w[len(w)-1]
	// The head must follow a determiner (or be a bare one-word subject) and be a plural of a lexicon noun:
	// "Alice sounds like a bell" has no plural subject.
	if len(w) >= 2 && !wordSet("the these those all some many most several both my your his her its our their")[w[len(w)-2]] {
		return nil
	}
	for _, singular := range []string{strings.TrimSuffix(head, "ies") + "y", strings.TrimSuffix(head, "es"), strings.TrimSuffix(head, "s")} {
		if singular != head && (strictGrammar{}).noun(singular) {
			return []string{singular}
		}
	}
	return nil
}

func looseUnitHasNoun(unit, noun string) bool {
	for _, w := range looseUnitWords(unit) {
		if w == noun || w == noun+"s" || w == noun+"es" || strings.TrimSuffix(noun, "y")+"ies" == w {
			return true
		}
	}
	return false
}

// looseTemplateMatch: template (a normalized unit containing a schematic letter x/y/z/w as a whole word) matches
// somewhere inside text, each letter standing for a non-empty phrase.
func looseTemplateMatch(template, text string) bool {
	words := strings.Fields(template)
	has := false
	for i, w := range words {
		if w == "x" || w == "y" || w == "z" || w == "w" {
			words[i] = `.+?`
			has = true
		} else {
			words[i] = regexp.QuoteMeta(w)
		}
	}
	if !has {
		return false
	}
	re, err := regexp.Compile(` ` + strings.Join(words, ` `) + ` `)
	return err == nil && re.MatchString(text)
}

// looseSplitAndOr splits a clause at " and " / " or " and strips grouping words and parentheses.
func looseSplitAndOr(u string) []string {
	s := " " + strings.ToLower(u) + " "
	s = strings.NewReplacer("(", " ", ")", " ", " both ", " ", " either ", " ").Replace(s)
	var out []string
	for _, a := range strings.Split(s, " and ") {
		for _, b := range strings.Split(a, " or ") {
			if strings.TrimSpace(b) != "" {
				out = append(out, b)
			}
		}
	}
	return out
}

// looseMixedReading reports the key noun when the step's occurrences of it are not uniformly reused.
func looseMixedReading(keys []string, lines []string) string {
	norm := func(s string) string { return strings.Join(looseUnitWords(s), " ") }
	for _, noun := range keys {
		if noun == "" {
			continue
		}
		normLines := make([]string, len(lines))
		for i, l := range lines {
			normLines[i] = " " + norm(l) + " "
		}
		// Occurrence units, split at top-level and/or as well as at conditional and scope boundaries.
		type occurrence struct {
			text string
			line int
		}
		var occ []occurrence
		distinct := map[string]bool{}
		for li, line := range lines {
			for _, u := range ambUnits(line, 0) {
				for _, part := range looseSplitAndOr(u) {
					if looseUnitHasNoun(part, noun) {
						occ = append(occ, occurrence{norm(part), li})
						distinct[norm(part)] = true
					}
				}
			}
		}
		if len(distinct) <= 1 {
			continue
		}
		// Uniform: every occurrence recurs verbatim inside another line of the step, or is a schematic instance of a
		// template occurrence there (X/Y/Z/W standing for any phrase: design review corpus F01-A20, P03-A4).
		for _, o := range occ {
			reused := false
			for lj, nl := range normLines {
				if lj == o.line {
					continue
				}
				if strings.Contains(nl, " "+o.text+" ") || looseTemplateMatch(o.text, nl) {
					reused = true
				}
				for _, p := range occ {
					if p.line == lj && looseTemplateMatch(p.text, " "+o.text+" ") {
						reused = true
					}
				}
			}
			if !reused {
				return noun
			}
		}
	}
	return ""
}

// looseRefuseMixedReadings refuses a passed step whose warning family needs different readings at different
// occurrences.
func looseRefuseMixedReadings(report *EntailmentGateReport, result *Result, byNumber map[int]NumberedArgumentStep) {
	changed := false
	for _, w := range report.Warnings {
		keyFn := looseUniformFamilies[w.Rule]
		if keyFn == nil {
			continue
		}
		for i := range report.Steps {
			s := &report.Steps[i]
			if s.Step != w.Step || !s.Passed {
				continue
			}
			var lines []string
			var swaps [][2]string
			for _, id := range append(append([]int{}, s.Citations...), s.Step) {
				st := byNumber[id].Statement
				// An identity premise rewrites one term as the other: compare lines modulo it ("A dog barks at
				// Alice; Alice is identical to Bob ⊢ a dog barks at Bob" reads the indefinite once).
				if m := looseIdentityPremise.FindStringSubmatch(st); m != nil {
					swaps = append(swaps, [2]string{strings.ToLower(m[2]), strings.ToLower(m[1])})
					continue
				}
				lines = append(lines, st)
			}
			for i := range lines {
				for _, sw := range swaps {
					lines[i] = regexp.MustCompile(`(?i)\b`+regexp.QuoteMeta(sw[0])+`\b`).ReplaceAllString(lines[i], sw[1])
				}
			}
			src := byNumber[w.Line].Statement
			if w.Line == 0 {
				src = byNumber[s.Step].Statement
			}
			var keys []string
			for _, u := range ambUnits(src, 0) {
				keys = append(keys, keyFn(u)...)
			}
			noun := looseMixedReading(keys, lines)
			if noun == "" {
				continue
			}
			s.Passed = false
			s.NearestForm = s.Form
			s.Mismatch = fmt.Sprintf("%s: the step relates different occurrences of %q, which may need different readings", w.Rule, noun)
			s.Refusal = &StepRefusal{Rule: looseMixedReadingRule, RuleSource: "loose",
				Why:  fmt.Sprintf("%s: a warned reading choice is admitted only when every occurrence is read the same way; here occurrences of %q differ, so the step may read one generically/collectively and another existentially/distributively.", w.Rule, noun),
				Hint: "State the intended reading explicitly in every line (e.g. 'every N …' or 'some N …', 'each of the N …' or 'the N together …').",
				Span: wholeRefusalSpan(byNumber[s.Step])}
			changed = true
		}
	}
	if !changed {
		return
	}
	report.Passed = false
	result.Passed = false
	for _, s := range report.Steps {
		if !s.Passed {
			result.Message = fmt.Sprintf("step %d failed entailment_gate: %s", s.Step, s.Mismatch)
			break
		}
	}
}
