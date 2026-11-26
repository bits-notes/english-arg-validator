package validation

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed testdata/v47_families.json
var ambCatalogFS embed.FS

type ambFamily struct {
	ID               string   `json:"id"`
	Why              string   `json:"why"`
	Also             string   `json:"also"`
	Example          string   `json:"example"`
	Rewrites         []string `json:"rewrites"`
	NaturalInference string   `json:"natural_inference"`
}

var ambFamilies = func() []ambFamily {
	data, err := ambCatalogFS.ReadFile("testdata/v47_families.json")
	if err != nil {
		panic(err)
	}
	var families []ambFamily
	if err := json.Unmarshal(data, &families); err != nil {
		panic(err)
	}
	return families
}()

// The legacy gate (including its alternative reading) has priority. Only an
// otherwise passing argument reaches this guard. Inspect every original step,
// including unused premises and assumptions, without relying on citations.
func ambApply(arg NumberedArgument, report EntailmentGateReport, result Result) (EntailmentGateReport, Result) {
	if !result.Passed {
		return report, result
	}
	stepMap := map[int]NumberedArgumentStep{}
	for _, step := range arg.Steps {
		stepMap[step.Number] = step
	}
	names := schematicNameEvidence(stepMap)
	consumed := v479ConsumedSteps(arg, report)
	adverbialSteps := map[int]bool{}
	for _, checked := range report.Steps {
		form := strings.ToLower(checked.Form)
		if strings.Contains(form, "instantiation") || strings.Contains(form, "distribution") || form == "relational scope conversion" || form == "relative clause inference" {
			adverbialSteps[checked.Step] = true
			for _, id := range checked.Citations {
				adverbialSteps[id] = true
			}
		}
	}
	for _, step := range arg.Steps {
		policy := allStrictRules()
		policy.vocabulary = step.vocabulary
		policy.slotNames = names
		if policy.v4797PrenominalFrame(step.Statement) {
			id := "amb.prenominal_frame"
			refusal := &StepRefusal{Span: wholeRefusalSpan(step), Rule: "amb.prenominal_frame", Why: "A non-place name before a nominal head can introduce a work or setting frame.", Hint: v4797FictionHint, RuleSource: "ambiguity"}
			report.Steps = append(report.Steps, EntailmentGateStepReport{Step: step.Number, Depth: step.Depth, Passed: false, NearestForm: id, Mismatch: id + ": " + refusal.Why + " " + refusal.Hint, Refusal: refusal})
			report.Passed = false
		}
		if !ambTrailingConjunctionModifier(step.Statement) && policy.v4797CoordinationPPRefused(step.Statement) {
			id := "amb.coordination_pp"
			why := "A trailing PP over coordinated clauses must name a literal place or time with the closed place-NP shape."
			refusal := &StepRefusal{Span: wholeRefusalSpan(step), Rule: id, Why: why, Hint: "State the scope separately, or use an admitted literal place/time object.", RuleSource: "ambiguity"}
			report.Steps = append(report.Steps, EntailmentGateStepReport{Step: step.Number, Depth: step.Depth, Passed: false, NearestForm: id, Mismatch: id + ": " + why, Refusal: refusal})
			report.Passed = false
		}
		if id, hint := policy.v477InputRefusal(step.Statement); id != "" {
			report.Steps = append(report.Steps, EntailmentGateStepReport{Step: step.Number, Depth: step.Depth, Citations: step.Citations, Passed: false, NearestForm: id, Mismatch: id + ": " + hint, Refusal: &StepRefusal{Span: wholeRefusalSpan(step), Rule: id, Why: hint, Hint: hint, RuleSource: "input"}})
			report.Passed = false
		}
		hits := policy.ambDetectUncached(step.Statement)
		if policy.v4794ScaffoldRestrictorRefused(step.Statement) {
			hits = append(hits, "amb.scaffold_trailing_hedge")
		}
		if consumed[step.Number] && policy.v4793OpaqueUniversal(step.Statement) {
			id := "term.opaque_property"
			refusal := &StepRefusal{Span: wholeRefusalSpan(step), Rule: "term.opaque_property", Why: "An intensional passive under a universal does not license its de dicto instance.", Hint: v4792OpaquePropertyHint, RuleSource: "ambiguity"}
			report.Steps = append(report.Steps, EntailmentGateStepReport{Step: step.Number, Depth: step.Depth, Passed: false, NearestForm: id, Mismatch: id + ": " + refusal.Why + " " + refusal.Hint, Refusal: refusal})
			report.Passed = false
		}
		for _, hit := range hits {
			if hit == "amb.scaffold_trailing_hedge" {
				refusal := &StepRefusal{Span: wholeRefusalSpan(step), Rule: "amb.scaffold_trailing_hedge", Why: "Trailing scaffold material may hedge the universal itself.", Hint: v4792ScaffoldHint, RuleSource: "ambiguity"}
				report.Steps = append(report.Steps, EntailmentGateStepReport{Step: step.Number, Depth: step.Depth, Citations: step.Citations, Passed: false, NearestForm: hit, Mismatch: hit + ": " + refusal.Why + " " + refusal.Hint, Refusal: refusal})
				report.Passed = false
			}
		}
		bareRefused := consumed[step.Number] && !policy.v479BarePredicate(step.Statement)
		// Retain the subject-PP guard on every route, with only the r12
		// single-PP shape exempted. A passive agent cannot bypass this guard.
		words, subjectEnd, _ := policy.v477Subject(step.Statement)
		piedRelative := subjectEnd+1 < len(words) && (words[subjectEnd+1] == "which" || words[subjectEnd+1] == "whom")
		// For a pied-piped relative the legacy helper switches to scanning
		// the main predicate. Its result is not a subject-PP refusal.
		restrictorRefused := subjectEnd > 0 && subjectEnd < len(words) && framePrepositions[words[subjectEnd]] && !piedRelative && policy.v4794NarrowRestrictorEnd(step.Statement) == 0 && (policy.v4797LocativeRestrictor(words, subjectEnd) || policy.v477AdverbialRefused(step.Statement))
		// r14 claude/143: "No ghost in Hamlet is alive" drops a fiction restrictor just like "every". Apply ONLY the
		// locative-object check to a "no N in P" subject, by reading it as "every N in P"; other guards are unchanged.
		if !restrictorRefused {
			if trimmed := strings.TrimSpace(step.Statement); len(trimmed) > 3 && strings.EqualFold(trimmed[:3], "no ") {
				asEvery := "Every " + trimmed[3:]
				nw, nEnd, _ := policy.v477Subject(asEvery)
				restrictorRefused = nEnd > 0 && nEnd < len(nw) && framePrepositions[nw[nEnd]] && policy.v4794NarrowRestrictorEnd(asEvery) == 0 && policy.v4797LocativeRestrictor(nw, nEnd)
			}
		}
		if restrictorRefused {
			id := "amb.restrictor_pp"
			refusal := &StepRefusal{Span: wholeRefusalSpan(step), Rule: id, Why: "The subject PP restrictor has no certified single-scope shape.", Hint: v4794RestrictorHint, RuleSource: "ambiguity"}
			report.Steps = append(report.Steps, EntailmentGateStepReport{Step: step.Number, Depth: step.Depth, Citations: step.Citations, Passed: false, NearestForm: id, Mismatch: id + ": " + refusal.Why, Refusal: refusal})
			report.Passed = false
		}
		// Preserve the existing lexical guard. Only the approved passive
		// agent can bypass its old PP rejection; unregistered verbs cannot.
		adverbialRefused := policy.v479RelativeRestrictorIndefinite(step.Statement) || !restrictorRefused && adverbialSteps[step.Number] && !bareRefused && !policy.v479PassiveAgent(step.Statement) && policy.v477AdverbialRefused(step.Statement)
		if adverbialRefused {
			hits = append(hits, "amb.quantifier-negation")
		}
		if policy.vocabulary != nil {
			// Preserve the declaration contract: extensions only add refusals.
			hits = append(hits, allStrictRules().ambDetectUncached(policy.v4794MaskNames(step.Statement))...)
		}
		negative := false
		for _, hit := range hits {
			negative = negative || hit == "amb.quantifier-negation"
		}
		if bareRefused && !negative {
			id := "amb.every_trailing_modifier"
			refusal := &StepRefusal{Span: wholeRefusalSpan(step), Rule: "amb.every_trailing_modifier", Why: "An every-first predicate may contain only the verb and its arguments.", Hint: v479ModifierHint, RuleSource: "ambiguity"}
			report.Steps = append(report.Steps, EntailmentGateStepReport{Step: step.Number, Depth: step.Depth, Citations: step.Citations, Passed: false, NearestForm: id, Mismatch: id + ": " + refusal.Why + " " + refusal.Hint, Refusal: refusal})
			report.Passed = false
		}
		for _, family := range ambFamilies {
			id := "amb." + family.ID
			found := false
			for _, hit := range hits {
				if hit == id {
					found = true
				}
			}
			if !found {
				continue
			}
			span := ambSpan(step, id)
			hint := strings.Join(family.Rewrites, " / ")
			if id == "amb.conjunction-modifier" {
				hint += " / If (A) and (B) and (C), then D"
			}
			if id == "amb.quantifier-negation" && adverbialRefused {
				hint = v478AdverbialHint
			}
			refusal := &StepRefusal{Span: span, Rule: id, Why: family.Why, AlsoRefuses: []string{family.Also}, Hint: hint, RuleSource: "ambiguity"}
			failed := EntailmentGateStepReport{Step: step.Number, Depth: step.Depth, Citations: step.Citations, Passed: false, NearestForm: id, Mismatch: id + ": " + family.Why, Refusal: refusal}
			report.Steps = append(report.Steps, failed)
			report.Passed = false
		}
	}
	if report.Passed {
		return report, result
	}
	result.Passed = false
	for _, step := range report.Steps {
		if !step.Passed {
			result.Message = fmt.Sprintf("step %d failed entailment_gate: %s", step.Step, step.Mismatch)
			break
		}
	}
	if result.Details == nil {
		result.Details = map[string]any{}
	}
	result.Details["steps"] = report.Steps
	result.Details["gated_steps"] = len(report.Steps)
	result.Details["catalog"] = EntailmentGateCatalogVersion
	return report, result
}

// Keep offsets in the original numbered statement. Conditional decomposition
// identifies literal operand excerpts; synthesized scope placeholders are never
// presented as source text. A multiword construction spans its whole operand.
func ambSpan(step NumberedArgumentStep, family string) RefusalSpan {
	policy := allStrictRules()
	policy.vocabulary = step.vocabulary
	best := wholeRefusalSpan(step)
	for _, unit := range ambUnits(step.Statement, 0) {
		for _, id := range policy.ambDetect(unit) {
			if id != family {
				continue
			}
			if span, ok := refusalExcerpt(step, unit); ok && span.End-span.Start < best.End-best.Start {
				best = span
			}
		}
	}
	if family == "amb.modal-flavour" {
		for _, loc := range ambTokenRE.FindAllStringIndex(best.Text, -1) {
			word := best.Text[loc[0]:loc[1]]
			if ambModalFlavour(word) {
				if span, ok := refusalExcerpt(step, word); ok {
					return span
				}
			}
		}
	}
	return best
}
