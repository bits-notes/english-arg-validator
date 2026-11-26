package validation

import (
	"strings"
	"testing"
)

func TestDocsRulesParser(t *testing.T) {
	for _, info := range []string{"argcheck-reject", "argcheck-accept", "argcheck-refused", "argcheck-refused x | hint", "argcheck-refused x |  | self-entailment", "argcheck-maybe self-entailment"} {
		_, err := readRulesDocBlocks("docs/coverage.md", "heading\n```"+info+"\nbody\n```\n")
		if err == nil || !strings.Contains(err.Error(), "docs/coverage.md:2:") {
			t.Errorf("%q: %v", info, err)
		}
	}
	text := "```text\n```argcheck-reject missing\n```\n```argcheck-refused scope.clause_start | operator | self-entailment\n1. Example.\n```\n"
	blocks, err := readRulesDocBlocks("docs/rules.md", text)
	if err != nil || len(blocks) != 1 {
		t.Fatalf("blocks=%v err=%v", blocks, err)
	}
	if b := blocks[0]; b.rule != "scope.clause_start" || b.hint != "operator" || b.form != "self-entailment" || b.startLine != 4 || b.body != "1. Example." {
		t.Fatalf("%+v", b)
	}
	if _, err := readRulesDocBlocks("docs/rules.md", "```argcheck-accept self-entailment\nbody"); err == nil {
		t.Fatal("accepted unclosed fence")
	}
}

func TestDocsRulesStructuredRules(t *testing.T) {
	report := EntailmentGateReport{Steps: []EntailmentGateStepReport{
		{Refusal: &StepRefusal{Rule: "primary", AlsoRefuses: []string{"secondary"}}},
		{Passed: true, Refusal: &StepRefusal{Rule: "ignored"}},
		{Mismatch: "unstructured secondary"},
	}}
	if got := strings.Join(docRules(report), ","); got != "primary,secondary" {
		t.Fatal(got)
	}
	// A diagnostic mentioning a rule is insufficient: only structured IDs count.
	report.Steps = report.Steps[2:]
	if got := docRules(report); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestDocsRulesVerdictRegression(t *testing.T) {
	report := EntailmentGateReport{Steps: []EntailmentGateStepReport{{Refusal: &StepRefusal{Rule: "scope.clause_start", AlsoRefuses: []string{"scope.mixed_andor"}}}}}
	for _, tc := range []struct {
		name, rule, hint string
		valid, want      bool
	}{
		{"primary", "scope.clause_start", "rewrite", false, true},
		{"also refuses", "scope.mixed_andor", "REWRITE", false, true},
		{"stale rule with unchanged hint", "slot.value_singular", "rewrite", false, false},
		{"now accepted", "scope.clause_start", "rewrite", true, false},
		{"stale hint", "scope.clause_start", "old hint", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := docRefusalMatches(tc.valid, report, tc.rule, tc.hint, "rewrite the statement"); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
	if docRefusalMatches(false, EntailmentGateReport{}, "scope.clause_start", "rewrite", "rewrite: scope.clause_start") {
		t.Fatal("unstructured text counted as a structured refusal")
	}
	valid, r, msg := checkRulesDocArgument("1. Alice may leave.\n2. The lamp is lit.\n3. Therefore, the lamp is lit. [2]")
	if valid || len(docRules(r)) != 0 || !strings.HasPrefix(msg, "syntax:") {
		t.Fatalf("unused premise bypassed syntax check: %v %+v %s", valid, r, msg)
	}
}
