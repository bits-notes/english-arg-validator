package validation

import (
	"reflect"
	"strings"
	"testing"
)

func TestV48LooseRefusalSourcesAndMixedFailure(t *testing.T) {
	for _, source := range []string{"ambiguity", "conditional", "input", "fired"} {
		refusal := &StepRefusal{Rule: "scope.future_family", RuleSource: source, Why: "why", Hint: "hint"}
		steps := []EntailmentGateStepReport{{Step: 2, Passed: true, Form: "self-entailment", Citations: []int{1}}, {Step: 2, Refusal: refusal, Mismatch: "unchanged"}}
		r, v := finishLooseGate("1. Bob dances.\n2. Bob dances. [1]", allStrictRules(), EntailmentGateOptions{}, EntailmentGateReport{Steps: steps}, Result{Message: "unchanged"})
		want := source == "ambiguity" || source == "conditional"
		if v.Passed != want || r.Passed != want {
			t.Fatal(source, r, v)
		}
		if want && (len(r.Warnings) != 1 || r.Warnings[0].Rule != "scope.future_family") {
			t.Fatal(r)
		}
		if !want && (v.Message != "unchanged" || len(r.Warnings) != 0 || r.Steps[1].Refusal != refusal) {
			t.Fatal(r, v)
		}
	}
	// An independent input refusal retains its exact message beside a guard.
	input := &StepRefusal{Rule: "input.future", RuleSource: "input"}
	r, v := finishLooseGate("", allStrictRules(), EntailmentGateOptions{}, EntailmentGateReport{Steps: []EntailmentGateStepReport{
		{Step: 1, Refusal: input, Mismatch: "input mismatch"},
		// amb.*: a warning family under design review's post-cert ruling (term.* post-cert families stay refusals).
		{Step: 2, Refusal: &StepRefusal{Rule: "amb.future", RuleSource: "ambiguity", Why: "ambiguous"}},
	}}, Result{Message: "original input failure"})
	if r.Passed || v.Passed || v.Message != "original input failure" || len(r.Warnings) != 1 || len(r.Steps) != 1 {
		t.Fatal(r, v)
	}
}

func TestV48SyntaxWarningsAndFormatFence(t *testing.T) {
	old := looseWarningFamilies
	t.Cleanup(func() { looseWarningFamilies = old })
	looseWarningFamilies = map[string]bool{"scope.mixed_andor": true, "syntax": true}
	text := "1. Ann sings and Bob dances or Cal reads.\n2. Ann sings and Bob dances or Cal reads. [1]"
	r, v := CheckEntailmentGate(text, EntailmentGateOptions{Mode: "loose"})
	if !v.Passed || len(r.Warnings) != 1 || r.Warnings[0].Step != 2 || r.Warnings[0].Line != 1 || !reflect.DeepEqual(r.Warnings[0].Rules, []string{"scope.mixed_andor", "amb.connective-grouping"}) {
		t.Fatal(r, v)
	}
	malformed := strings.Replace(text, "Ann sings", "(Ann sings", 1)
	if _, v := CheckEntailmentGate(malformed, EntailmentGateOptions{Mode: "loose"}); v.Passed {
		t.Fatal("pure syntax was relaxed")
	}
	// The legacy generic syntax ID also covers leading-operator ambiguity.
	// Admit that semantic branch only, retaining parenthesis validation.
	operator := "1. Perhaps Ann sings, and Bob dances.\n2. Perhaps Ann sings, and Bob dances. [1]"
	_, parsed, _, warnings := looseSyntax(operator, numberedArgumentOptions{})
	if !parsed.Passed || len(warnings) != 2 || warnings[0].Rule != "syntax" {
		t.Fatal(parsed, warnings)
	}
	_, malformedResult, _, _ := looseSyntax(strings.Replace(operator, "Bob dances.", "Bob dances (.", 1), numberedArgumentOptions{})
	if malformedResult.Passed {
		t.Fatal("operator admission bypassed parentheses")
	}
}

func TestV48ImplicitStrictStubUnchanged(t *testing.T) {
	text := "1. Bob dances.\n2. Alice sleeps. [1]"
	r, v := CheckEntailmentGate(text)
	legacy, old := allStrictRules().CheckEntailmentGate(text)
	if !reflect.DeepEqual(r, legacy) || !reflect.DeepEqual(v, old) {
		t.Fatal("default stub changed legacy return")
	}
	explicit, result := CheckEntailmentGate(text, EntailmentGateOptions{Mode: "strict"})
	if explicit.Mode != "strict" || result.Details["mode"] != "strict" || explicit.Warnings == nil {
		t.Fatal(explicit, result)
	}
}
