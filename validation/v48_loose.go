package validation

import (
	"fmt"
	"regexp"
	"strings"
)

func gateParseOptions(opts EntailmentGateOptions) numberedArgumentOptions {
	return numberedArgumentOptions{Declarations: opts.Declarations, AllowBlankLines: opts.AllowBlankLines, AllowSingleFencedBlock: opts.AllowSingleFencedBlock}
}

func checkLooseGate(text string, opts EntailmentGateOptions) (EntailmentGateReport, Result) {
	policy := allStrictRules().withLiteralIdentity()
	policy.notes = opts.StrictNotes
	report, result := policy.checkEntailmentGate(text, gateParseOptions(opts))
	if len(looseWarningFamilies) > 0 {
		for _, s := range report.Steps {
			if s.Refusal != nil && s.Refusal.RuleSource == "syntax" && looseWarningFamilies[s.Refusal.Rule] {
				_, _, retryPolicy, warnings := looseSyntax(text, gateParseOptions(opts))
				policy = retryPolicy.withLiteralIdentity()
				policy.notes = opts.StrictNotes
				report, result = policy.checkEntailmentGate(text, gateParseOptions(opts))
				report.Warnings = append(report.Warnings, warnings...)
				break
			}
		}
		looseRetrySteps(text, opts, policy, &report, &result)
	}
	return finishLooseGate(text, policy, opts, report, result)
}

func finishLooseGate(text string, policy strictRules, opts EntailmentGateOptions, report EntailmentGateReport, result Result) (EntailmentGateReport, Result) {
	argument, _ := policy.ParseNumberedArgument(text, gateParseOptions(opts))
	if expanded, _, err := ExpandNumberedArgumentBridges(argument); err == nil {
		argument = expanded
	}
	byNumber := map[int]NumberedArgumentStep{}
	for _, s := range argument.Steps {
		byNumber[s.Number] = s
	}
	kept := make([]EntailmentGateStepReport, 0, len(report.Steps))
	changed := false
	for _, step := range report.Steps {
		if postCertificateRefusal(step.Refusal) {
			texts := []string{byNumber[step.Step].Statement}
			for _, id := range step.Citations {
				texts = append(texts, byNumber[id].Statement)
			}
			for _, span := range step.Ranges {
				for id := span[0]; id <= span[1]; id++ {
					texts = append(texts, byNumber[id].Statement)
				}
			}
			if loosePostCertWarns(step.Refusal, texts) {
				r := step.Refusal
				report.Warnings = append(report.Warnings, GateWarning{Step: step.Step, Rule: r.Rule, Why: r.Why, Hint: r.Hint})
				changed = true
				continue
			}
		}
		kept = append(kept, step)
	}
	report.Steps = kept
	passed := 0
	for i := range report.Steps {
		s := &report.Steps[i]
		s.fired = nil
		if !s.Passed {
			continue
		}
		passed++
		if s.Paraphrase == "" {
			parts := []string{s.Form}
			for _, id := range s.Citations {
				parts = append(parts, fmt.Sprintf("[%d] %s", id, byNumber[id].Statement))
			}
			for _, span := range s.Ranges {
				for id := span[0]; id <= span[1]; id++ {
					parts = append(parts, fmt.Sprintf("[%d] %s", id, byNumber[id].Statement))
				}
			}
			parts = append(parts, fmt.Sprintf("therefore [%d] %s", s.Step, byNumber[s.Step].Statement))
			s.Paraphrase = strings.Join(parts, "; ")
			s.ParaphraseForm = s.Form
		}
	}
	if changed {
		report.Passed = passed == len(report.Steps)
		result.Passed = report.Passed
		if result.Passed {
			result.Message = "output passes entailment_gate"
		}
	}
	if result.Details == nil {
		result.Details = map[string]any{}
	}
	if _, ok := result.Details["steps"]; ok || len(report.Steps) > 0 {
		result.Details["steps"] = report.Steps
		result.Details["gated_steps"] = len(report.Steps)
		result.Details["passed_steps"] = passed
	}
	report.Warnings = attributeLooseWarnings(report.Warnings, byNumber, report.Steps)
	populateStepReadings(&report, argument, report.Warnings)
	looseRefuseSubordinateSplits(&report, &result, byNumber)
	looseRefuseMentionIdentity(&report, &result, byNumber)
	looseRefuseExceptives(&report, &result, byNumber)
	looseRefuseMixedReadings(&report, &result, byNumber)
	looseRefuseCounterfactualToMaterial(&report, &result, byNumber)
	looseRefusePPHostIdentity(&report, &result, byNumber)
	looseRefusePPQuantifiedObject(&report, &result, byNumber)
	looseWarnTrailingAdverb(&report, byNumber)
	looseCheckReadings(&report, &result, argument, byNumber)
	return observeGateReport(report), result
}

// looseConclusionCutFromScope (v48.3 measurement: probes opener-3, v36 q7): the split refusal must not depend on the
// printed reading. The conclusion is a proper part of a cited line whose ungrouped coordination lies inside a
// subordinate/complement clause or under a fronted opener, and the conclusion is not that whole line.
func looseConclusionCutFromScope(conclusion string, cited []string) bool {
	nc := looseNormalize(conclusion)
	if nc == "" {
		return false
	}
	for _, src := range cited {
		ns := strings.ReplaceAll(looseNormalize(src), "if and only if", "iff")
		if ns == nc || !strings.Contains(ns, nc) {
			continue
		}
		// The conclusion must be an operand right next to an and/or (biconditional MP and counterfactual consequent
		// elimination take parts of a line without cutting a coordination: corpus rules-af334c8d1f, rules-b53f9cd8a6).
		adjacent := false
		for _, op := range []string{" and ", " or "} {
			if strings.Contains(ns, nc+op) || strings.Contains(ns, op+nc) {
				adjacent = true
			}
		}
		// "If C, then A and B ⊢ if C, then A" keeps the conditional frame: both groupings entail it (corpus
		// rules-b53f9cd8a6), so a prefix conclusion that runs through "then" is not a cut.
		if strings.HasPrefix(ns, nc) && strings.Contains(" "+nc+" ", " then ") {
			continue
		}
		// An explicit both…and / either…or is the user's own grouping (writer structure-disjunctive-02).
		if !adjacent || strings.HasPrefix(ns, "either ") || strings.HasPrefix(ns, "both ") || strings.Contains(ns, " either "+nc) || strings.Contains(ns, " both "+nc) {
			continue
		}
		if looseCoordinationInSubordinate([]string{src}) || looseOpenerOverCoordination([]string{src}) {
			return true
		}
	}
	return false
}

const looseExceptiveRule = "loose.exceptive"

// Exceptive "but" only after a universal and before a capitalized name ("every student but Alice"); contrastive "tall
// but not rich" and "knows each premise but fails …" are conjunctions.
var looseExceptivePhrase = regexp.MustCompile(`\b(?i:except(?:ing)?(?:\s+for)?|other than|apart from|aside from|save for|excluding|with the exception of)\b|\b(?:[Ee]veryone|[Ee]verybody|[Ee]verything|[Aa]ll|[Nn]obody|[Nn]o one|[Nn]one|[Ee]very \w+|[Ee]ach \w+|[Nn]o \w+) but [A-Z]`)

// looseRefuseExceptives (v48.3, design review l3 item 10, codexA/040): "Every student is happy except Alice" restricts the
// quantifier; no certificate route reads the restriction ("Alice is happy except Alice"). A step that cites a line
// with an exceptive phrase is refused unless it repeats that line verbatim.
func looseRefuseExceptives(report *EntailmentGateReport, result *Result, byNumber map[int]NumberedArgumentStep) {
	changed := false
	for i := range report.Steps {
		s := &report.Steps[i]
		if !s.Passed {
			continue
		}
		// Only cited lines: an exceptive in the conclusion alone is produced by a route that reads it (counting
		// uniqueness: "Exactly one person wrote Waverley ⊢ no person other than Scott wrote Waverley").
		hit := false
		for _, id := range s.Citations {
			st := byNumber[id].Statement
			if looseExceptivePhrase.MatchString(st) && normalizeClause(st) != normalizeClause(byNumber[s.Step].Statement) {
				hit = true
			}
		}
		if !hit {
			continue
		}
		s.Passed = false
		s.NearestForm = s.Form
		s.Mismatch = "an exceptive restriction (except/other than/apart from …) is not read by any certificate route"
		s.Refusal = &StepRefusal{Rule: looseExceptiveRule, RuleSource: "loose",
			Why:  "\"Every student is happy except Alice\" restricts the quantifier to the other students; the gate cannot certify inferences through it.",
			Hint: "State the restriction explicitly: \"Every student other than Alice is happy\" as \"Every student is such that if that student is not Alice, then that student is happy\".",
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

const looseMentionIdentityRule = "loose.mention_identity"

var looseIdentityPremise = regexp.MustCompile(`(?i)^\s*(.+?)\s+is identical to\s+(.+?)\s*\.?\s*$`)

// looseRefuseMentionIdentity (v48.2; narrowed in v48.5 by pb's mention ruling): a step certified by identity
// substitution whose identity terms are explicitly mentioned ("the word/name/term/string/label/nickname NAME") in a
// cited line or the conclusion is refused, whichever identity route certified it. Unmarked positions ("is called
// Alice", "Alice has five letters") use the name and are no longer refused.
func looseRefuseMentionIdentity(report *EntailmentGateReport, result *Result, byNumber map[int]NumberedArgumentStep) {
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
				terms = append(terms, m[1], m[2])
				continue
			}
			texts = append(texts, st)
		}
		if len(terms) == 0 || !identityMentionPosition(strings.Join(texts, " . "), terms...) {
			continue
		}
		s.Passed = false
		s.NearestForm = s.Form
		s.Mismatch = "the name is mentioned there, not used; identity does not substitute into a mention position"
		s.Refusal = &StepRefusal{Rule: looseMentionIdentityRule, RuleSource: "loose",
			Why:  "In 'the word/name/term … X' the name is mentioned, not used; co-referring names cannot be exchanged there.",
			Hint: "State the claim about the other name as its own premise.",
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

// looseRefuseSubordinateSplits refuses a certified step whose reading cuts a coordination out of a subordinate or
// complement clause the user did not group (design review l1 ruling, v48.1). Explicit "(…)" grouping in the source is the
// user's own reading and is kept.
func looseRefuseSubordinateSplits(report *EntailmentGateReport, result *Result, byNumber map[int]NumberedArgumentStep) {
	changed := false
	for i := range report.Steps {
		s := &report.Steps[i]
		if !s.Passed {
			continue
		}
		grouped := false
		var sources []string
		for _, id := range append(append([]int{}, s.Citations...), s.Step) {
			if strings.Contains(byNumber[id].Statement, "(") {
				grouped = true
			}
			sources = append(sources, byNumber[id].Statement)
		}
		if grouped || !(looseSplitAcrossSubordinate(s.Reading, sources) || looseSplitAcrossSubordinate(s.Paraphrase, sources) ||
			looseConclusionCutFromScope(byNumber[s.Step].Statement, sources[:len(sources)-1])) {
			continue
		}
		s.Passed = false
		s.NearestForm = s.Form
		s.Mismatch = "the certified reading cuts a coordination out of a subordinate or complement clause"
		s.Refusal = &StepRefusal{Rule: looseSubordinateSplitRule, RuleSource: "loose",
			Why:  "An ungrouped 'and'/'or' inside a because/if/while/that/says/thinks… clause is part of that clause; loose will not split it off.",
			Hint: "Group it explicitly: \"both (Alice is happy because Carol sleeps) and (Bob dances)\" or \"Alice is happy because (Carol sleeps and Bob dances)\".",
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
