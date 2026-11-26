package validation

import "fmt"

// Change only diagnostics after all verdict decisions. Conditional ET owns
// its frame hint at the refusal site. Keep the original rule and source span.
func (p strictRules) v4797FrameHints(input string, options numberedArgumentOptions, report EntailmentGateReport, result Result) (EntailmentGateReport, Result) {
	if result.Passed {
		return report, result
	}
	arg, parsed := ParseNumberedArgument(input, options)
	if !parsed.Passed {
		return report, result
	}
	frames := map[int]bool{}
	for _, step := range arg.Steps {
		policy := p
		policy.vocabulary = step.vocabulary
		frames[step.Number] = policy.v4797PrenominalFrame(step.Statement) || policy.v4797FictionPlaceFrame(step.Statement)
	}
	changed := false
	for i := range report.Steps {
		step := &report.Steps[i]
		if step.Passed || step.Refusal == nil || !frames[step.Step] {
			continue
		}
		// Only scope/frame diagnostics are attributable to the fiction frame.
		switch step.Refusal.Rule {
		case "amb.prenominal_frame", "amb.restrictor_pp", "amb.coordination_pp", "amb.scaffold_trailing_hedge", "amb.every_trailing_modifier", "amb.quantifier-negation":
			step.Refusal.Hint = v4797FictionHint
			step.Mismatch = step.Refusal.Rule + ": " + step.Refusal.Why + " " + v4797FictionHint
			changed = true
		}
	}
	if changed {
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
	}
	return report, result
}
