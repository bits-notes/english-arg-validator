package validation

import (
	"fmt"
	"regexp"
	"strings"
)

// v48.6 (design review l6 codexA/044, Q2): port the v48.4 strict rule (an object followed by a PP is not a term for
// identity or EG) to loose, keyed to the printed reading. When an identity term is followed by a PP in a cited line or
// the conclusion, and the step's printed reading attaches that PP to the noun ("Alice greets (the teacher in the
// garden)"), the substitution changes the PP's host and is refused. A reading that puts the PP on the VP ("(Alice
// greets the teacher) in the garden") keeps it.
// Loose-only (legacy-mode docs fences cannot run it): fenced in validation/v486_test.go, listed in
// workspace/v48-precert-families.md.
const loosePPHostRule = "loose.pp_host"

func looseRefusePPHostIdentity(report *EntailmentGateReport, result *Result, byNumber map[int]NumberedArgumentStep) {
	changed := false
	for i := range report.Steps {
		s := &report.Steps[i]
		if !s.Passed || !strings.Contains(strings.ToLower(s.Form), "identity") {
			continue
		}
		var terms, texts []string
		for _, id := range append(append([]int{}, s.Citations...), s.Step) {
			st := byNumber[id].Statement
			if m := looseIdentityPremise.FindStringSubmatch(st); m != nil {
				terms = append(terms, strings.ToLower(m[1]), strings.ToLower(m[2]))
				continue
			}
			texts = append(texts, strings.ToLower(st))
		}
		reading := strings.ToLower(s.Reading)
		hit := ""
		for _, t := range terms {
			// Only descriptions: a PP can restrict "the teacher (in the garden)", but cannot change what a proper name
			// refers to ("Carol uses Alice as a password" keeps literal identity: pb's ruling, l4 codexA/051, 052, 061).
			if f := strings.Fields(t); len(f) < 2 || !wordSet("the a an this that these those")[f[0]] && !strings.HasSuffix(f[0], "'s") {
				continue
			}
			re := regexp.MustCompile(`\b` + regexp.QuoteMeta(t) + `\s+([a-z]+)\b`)
			for _, text := range texts {
				for _, m := range re.FindAllStringSubmatch(text, -1) {
					if !strictPPWord(m[1]) || strings.Contains(reading, t+") "+m[1]) {
						continue
					}
					hit = t + " " + m[1]
				}
			}
		}
		if hit == "" {
			continue
		}
		why := fmt.Sprintf("%q: the printed reading attaches the phrase to the noun, so substituting the noun changes the phrase's host; identity reaches an object followed by a PP only when the PP modifies the verb.", hit)
		s.Passed = false
		s.NearestForm = s.Form
		s.Mismatch = loosePPHostRule + ": " + why
		s.Refusal = &StepRefusal{Rule: loosePPHostRule, RuleSource: "loose", Why: why,
			Hint: "Group the verb phrase explicitly, e.g. \"(Alice greets the teacher) in the garden\", or state the substituted claim as a premise.",
			Span: wholeRefusalSpan(byNumber[s.Step])}
		changed = true
	}
	if changed {
		looseFailMessage(report, result)
	}
}

// v48.7 (design review l7 codexA/046, 066, 061): loose.pp_host extends to instantiation into a QUANTIFIED object followed by
// a PP. When the step's printed reading (or one of its warning readings) attaches the PP to the quantified NP, "(every
// teacher in the garden)", the quantifier ranges over teachers in the garden and instantiating to Bob does not
// follow; a step that reuses the quantified phrase verbatim is untouched. This also refuses a step whose lines print
// one PP with two attachments (codexA/061: instrumental in the premise, NP-attached in the conclusion), since its
// warning readings show the NP attachment.
var loosePPQuantifiedNP = regexp.MustCompile(`\((every|each|all|any) ([a-z-]+) ([a-z]+) `)

func looseRefusePPQuantifiedObject(report *EntailmentGateReport, result *Result, byNumber map[int]NumberedArgumentStep) {
	changed := false
	for i := range report.Steps {
		s := &report.Steps[i]
		if !s.Passed {
			continue
		}
		readings := []string{s.Reading}
		for _, w := range report.Warnings {
			if w.Step == s.Step {
				readings = append(readings, w.Reading, w.Alternative)
			}
		}
		conclusion := strings.ToLower(byNumber[s.Step].Statement)
		hit := ""
		for _, r := range readings {
			for _, m := range loosePPQuantifiedNP.FindAllStringSubmatch(strings.ToLower(r), -1) {
				phrase := m[1] + " " + m[2] + " " + m[3]
				if !strictPPWord(m[3]) || strings.Contains(conclusion, phrase) {
					continue
				}
				// The restrictor is carried when another cited line states the instance under the same noun + PP ("Sample
				// B is a sample with a fluorescence ratio …"): NP-attached instantiation is then valid (writer
				// domain-scientific-02, domain-legal-02).
				restated := false
				for _, id := range s.Citations {
					st := strings.ToLower(byNumber[id].Statement)
					if !strings.Contains(st, phrase) && strings.Contains(st, " "+m[2]+" "+m[3]+" ") {
						restated = true
					}
				}
				if !restated {
					hit = phrase
				}
			}
		}
		if hit == "" {
			continue
		}
		why := fmt.Sprintf("%q: the printed reading attaches the phrase to the quantified noun, so the quantifier ranges only over those individuals and an instance outside them does not follow.", hit)
		s.Passed = false
		s.NearestForm = s.Form
		s.Mismatch = loosePPHostRule + ": " + why
		s.Refusal = &StepRefusal{Rule: loosePPHostRule, RuleSource: "loose", Why: why,
			Hint: "Group the verb phrase explicitly, e.g. \"(Alice greets every teacher) in the garden\", or state the instance as a premise.",
			Span: wholeRefusalSpan(byNumber[s.Step])}
		changed = true
	}
	if changed {
		looseFailMessage(report, result)
	}
}

func looseFailMessage(report *EntailmentGateReport, result *Result) {
	report.Passed = false
	result.Passed = false
	for _, s := range report.Steps {
		if !s.Passed {
			result.Message = fmt.Sprintf("step %d failed entailment_gate: %s", s.Step, s.Mismatch)
			break
		}
	}
}

// v48.6 (design review l6 claude/037, Q2 under pb's ruling "counterfactual-to-material stays refused"): the legacy catalog
// certifies "If the match had been struck, then the match would have lit ⊢ either it is not the case that the match was
// struck or the match lit" by the counterfactual-to-material schema (Lewis centering), and condCheck refuses that schema
// only when the conclusion is itself an indicative conditional. Loose refuses the schema outright, whatever the
// conclusion. Strict has no counterfactual grammar (would-have/had-been are unsupported), so it already refuses.
// Legacy is the frozen v47.9.10 baseline and is unchanged.
func looseRefuseCounterfactualToMaterial(report *EntailmentGateReport, result *Result, byNumber map[int]NumberedArgumentStep) {
	changed := false
	for i := range report.Steps {
		s := &report.Steps[i]
		if !s.Passed || s.Form != "counterfactual to material" {
			continue
		}
		why := "A counterfactual ('had … would have') does not license a material disjunction or an indicative conditional (pb's ruling: counterfactual-to-material stays refused)."
		s.Passed = false
		s.NearestForm = s.Form
		s.Mismatch = "cond.counterfactual_to_material: " + why
		s.Refusal = &StepRefusal{Rule: "cond.counterfactual_to_material", RuleSource: "conditional", Why: why,
			Hint: "State the material claim ('either not A or B') as its own premise, or keep the counterfactual verbatim.",
			Span: wholeRefusalSpan(byNumber[s.Step])}
		changed = true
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
