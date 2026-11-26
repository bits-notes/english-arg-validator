package validation

import (
	"fmt"
	"strings"
)

// checkInferenceGate keeps historical inference/schema fixtures testing the
// inference they were written to exercise. Public CheckEntailmentGate runs
// first: legacy failures (including their exact diagnostics) are returned
// unchanged. Only a post-certificate refusal (postCertificateRefusal: the
// ambiguity and conditional guards, in any rule namespace) permits this helper
// to inspect the underlying inference result. v47 integration tests always use
// the public entry point. This is test-only, not a production policy escape hatch.
func checkInferenceGate(text string, options ...EntailmentGateOptions) (EntailmentGateReport, Result) {
	report, result := CheckEntailmentGate(text, options...)
	return legacyInferenceView(report, result)
}

// legacyInferenceView strips post-certificate refusals from a public-gate report.
// It panics, naming the rule, if a legacy refusal sits beside one (a contract violation).
func legacyInferenceView(report EntailmentGateReport, result Result) (EntailmentGateReport, Result) {
	// v47.7 input refusals are independent post-inference checks. Preserve
	// them even when an ambiguity refusal is also appended.
	for _, step := range report.Steps {
		if step.Refusal != nil && strings.HasPrefix(step.Refusal.Rule, "input.") {
			return report, result
		}
	}
	ambiguity := false
	for _, step := range report.Steps {
		if postCertificateRefusal(step.Refusal) {
			ambiguity = true
		}
	}
	if !ambiguity {
		return report, result
	}
	// The policy guards append refusals only after all legacy inference reports pass.
	// Reuse those untouched reports instead of running the expensive oracle's
	// inference work a second time. Any mixed legacy failure violates priority.
	kept := make([]EntailmentGateStepReport, 0, len(report.Steps))
	for _, step := range report.Steps {
		if postCertificateRefusal(step.Refusal) {
			continue
		}
		if !step.Passed {
			rule, source := step.NearestForm, ""
			if step.Refusal != nil {
				rule, source = step.Refusal.Rule, step.Refusal.RuleSource
			}
			panic(fmt.Sprintf("checkInferenceGate: step %d failed with %q (rule_source %q) alongside a post-certificate refusal. "+
				"A post-certificate guard must not replace a legacy refusal; if %q is a new post-certificate family, "+
				"give its refusals a RuleSource listed in postCertificateRuleSources (v471_conditional.go)", step.Step, rule, source, rule))
		}
		kept = append(kept, step)
	}
	report.Steps = kept
	report.Passed = true
	result.Passed = true
	result.Message = "output passes entailment_gate"
	result.Details["steps"] = kept
	result.Details["gated_steps"] = len(kept)
	result.Details["passed_steps"] = len(kept)
	return report, result
}
