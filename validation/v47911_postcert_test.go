package validation

import (
	"strings"
	"testing"
)

// The post-certificate contract keys on RuleSource, not on rule-name prefixes
// (papercuts 0de2d9e, 4893e9e): a new namespace from a post-certificate guard
// must not need a test-helper edit.
func TestV47911PostCertificateContract(t *testing.T) {
	for _, tc := range []struct {
		r    *StepRefusal
		want bool
	}{
		{&StepRefusal{Rule: "amb.coordination_pp", RuleSource: "ambiguity"}, true},
		{&StepRefusal{Rule: "cond.coordination_grouping", RuleSource: "conditional"}, true},
		{&StepRefusal{Rule: "scope.new_family", RuleSource: "ambiguity"}, true},
		{&StepRefusal{Rule: "term.opaque_property", RuleSource: "ambiguity"}, true},
		// Legacy refusals keep priority, whatever their namespace.
		{&StepRefusal{Rule: "amb.connective-grouping", RuleSource: "note"}, false},
		{&StepRefusal{Rule: "scope.mixed_andor", RuleSource: "fired"}, false},
		{&StepRefusal{Rule: "input.whatever", RuleSource: "input"}, false},
		{nil, false},
	} {
		if got := postCertificateRefusal(tc.r); got != tc.want {
			t.Errorf("postCertificateRefusal(%+v) = %v, want %v", tc.r, got, tc.want)
		}
	}
}

// A post-certificate refusal outside amb./cond. (here term.opaque_property from
// the ambiguity guard) lets the legacy helper see the certified inference.
func TestV47911LegacyHelperOtherNamespace(t *testing.T) {
	text := "1. Every dragon is sought by Alice.\n2. Rex is a dragon.\n3. Therefore, Rex is sought by Alice. [1,2]"
	report, _ := CheckEntailmentGate(text)
	found := false
	for _, s := range report.Steps {
		if s.Refusal != nil && s.Refusal.Rule == "term.opaque_property" && s.Refusal.RuleSource == "ambiguity" {
			found = true
		}
	}
	if report.Passed || !found {
		t.Fatalf("public gate: want a term.opaque_property ambiguity refusal, got passed=%v", report.Passed)
	}
	legacy, result := checkInferenceGate(text)
	if !legacy.Passed || !result.Passed {
		t.Fatalf("legacy helper should see past the post-certificate refusal: %s", result.Message)
	}
}

// A post-certificate refusal mixed with a legacy one fails loudly and names the rule.
func TestV47911LegacyHelperNamesUnexpectedRule(t *testing.T) {
	defer func() {
		msg, _ := recover().(string)
		if !strings.Contains(msg, `step 3 failed with "scope.unlisted_family"`) || !strings.Contains(msg, "postCertificateRuleSources") {
			t.Fatalf("want a named-rule panic, got %q", msg)
		}
	}()
	// Real input cannot mix these (the guards run only after every certificate
	// passes), so build the violating report directly.
	report := EntailmentGateReport{Steps: []EntailmentGateStepReport{
		{Step: 3, Passed: false, NearestForm: "x", Refusal: &StepRefusal{Rule: "scope.unlisted_family", RuleSource: "fired"}},
		{Step: 4, Passed: false, Refusal: &StepRefusal{Rule: "amb.coordination_pp", RuleSource: "ambiguity"}},
	}}
	legacyInferenceView(report, Result{Details: map[string]any{}})
	t.Fatal("expected a panic")
}
