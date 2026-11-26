package validation

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

type rulesDocBlock struct {
	kind      string
	form      string
	rule      string
	hint      string
	startLine int
	body      string
}

func parseRulesDocBlocks(t *testing.T, text string, paths ...string) []rulesDocBlock {
	t.Helper()
	path := "docs/rules.md"
	if len(paths) > 0 {
		path = paths[0]
	}
	blocks, err := readRulesDocBlocks(path, text)
	if err != nil {
		t.Fatal(err)
	}
	return blocks
}

func readRulesDocBlocks(path, text string) ([]rulesDocBlock, error) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var blocks []rulesDocBlock
	var block *rulesDocBlock
	var body []string
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if block == nil {
			if !strings.HasPrefix(trimmed, "```") {
				continue
			}
			info := strings.TrimSpace(strings.TrimPrefix(trimmed, "```"))
			block = &rulesDocBlock{kind: "other", startLine: i + 1}
			fields := strings.SplitN(info, " ", 2)
			switch fields[0] {
			case "argcheck-refused":
				if len(fields) != 2 {
					return nil, fmt.Errorf("%s:%d: refused fence needs RULE | HINT | FORM", path, i+1)
				}
				parts := strings.Split(fields[1], " | ")
				if len(parts) != 3 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" || strings.TrimSpace(parts[2]) == "" {
					return nil, fmt.Errorf("%s:%d: refused fence needs RULE | HINT | FORM", path, i+1)
				}
				block.kind, block.rule, block.hint, block.form = "refused", parts[0], parts[1], parts[2]
			case "argcheck-accept", "argcheck-reject":
				if len(fields) != 2 || strings.TrimSpace(fields[1]) == "" {
					return nil, fmt.Errorf("%s:%d: %s fence missing form name", path, i+1, fields[0])
				}
				block.kind, block.form = strings.TrimPrefix(fields[0], "argcheck-"), strings.TrimSpace(fields[1])
			default:
				if strings.HasPrefix(info, "argcheck") {
					return nil, fmt.Errorf("%s:%d: unrecognized argcheck fence %q", path, i+1, info)
				}
			}
			continue
		}
		if trimmed == "```" {
			if block.kind != "other" {
				block.body = strings.Join(body, "\n")
				blocks = append(blocks, *block)
			}
			block = nil
			body = nil
		} else {
			body = append(body, line)
		}
	}
	if block != nil {
		return nil, fmt.Errorf("%s:%d: unclosed code fence", path, block.startLine)
	}
	return blocks, nil
}

// checkRulesDocArgument runs the exact local check sequence used by cmd/english-arg-validator.
func checkRulesDocArgument(argument string) (bool, EntailmentGateReport, string) {
	argument = strings.TrimSpace(argument)
	syntax := Validate(context.Background(), BuiltinSpec(BuiltinNumberedArgumentSyntax), argument)
	if !syntax.Passed {
		// Preserve parser-owned structured refusals, but do not run entailment
		// after a graph/syntax error that would stop the CLI before the gate.
		steps, _ := syntax.Details["steps"].([]EntailmentGateStepReport)
		report := EntailmentGateReport{Steps: steps}
		// Declaration errors fail before numbered steps exist, but still carry a
		// structured rule ID (details.rule, e.g. decl.closed_word). Record it as a
		// synthetic refusal so argcheck-refused fences can name decl.* rules.
		if rule, ok := syntax.Details["rule"].(string); ok && rule != "" {
			report.Steps = append(report.Steps, EntailmentGateStepReport{Refusal: &StepRefusal{Rule: rule}})
		}
		return false, report, "syntax: " + syntax.Message
	}
	report, entailment := CheckEntailmentGate(argument)
	return entailment.Passed, report, entailment.Message
}

var updateDocsExamples = flag.Bool("update-docs-examples", false, "rewrite stale refused rule IDs in docs/rules.md and docs/coverage.md")

func docRules(report EntailmentGateReport) []string {
	ids := map[string]bool{}
	for _, step := range report.Steps {
		if step.Passed || step.Refusal == nil {
			continue
		}
		ids[step.Refusal.Rule] = true
		for _, id := range step.Refusal.AlsoRefuses {
			ids[id] = true
		}
	}
	var out []string
	for id := range ids {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

func docRefusalMatches(valid bool, report EntailmentGateReport, rule, hint, msg string) bool {
	if valid || !strings.Contains(strings.ToLower(msg), strings.ToLower(hint)) {
		return false
	}
	for _, id := range docRules(report) {
		if id == rule {
			return true
		}
	}
	return false
}

func TestDocsRulesExamples(t *testing.T) {
	for _, name := range []string{"rules.md", "coverage.md"} {
		t.Run(name, func(t *testing.T) { checkDocsExamples(t, name) })
	}
}

func checkDocsExamples(t *testing.T, name string) {
	raw, err := os.ReadFile(filepath.Join("..", "docs", name))
	if err != nil {
		t.Fatalf("read docs/%s: %v", name, err)
	}
	blocks := parseRulesDocBlocks(t, string(raw), "docs/"+name)
	lines := strings.Split(string(raw), "\n")
	knownRules := docsRuleIDs(t)
	coveredRules := map[string]bool{}
	if len(blocks) == 0 && name == "rules.md" {
		t.Fatal("docs/rules.md contains no argcheck-accept or argcheck-reject blocks")
	}

	catalogForms := EntailmentGateForms()
	knownForms := make(map[string]bool, len(catalogForms))
	for _, form := range catalogForms {
		knownForms[form] = true
	}

	acceptedCount := make(map[string]int, len(catalogForms))
	rejectedCount := make(map[string]int, len(catalogForms))
	refusedCount := make(map[string]int, len(catalogForms))

	for _, block := range blocks {
		if !knownForms[block.form] {
			t.Fatalf("docs/%s:%d: unknown catalog form %q", name, block.startLine, block.form)
		}
		valid, report, msg := checkRulesDocArgument(block.body)
		switch block.kind {
		case "refused":
			refusedCount[block.form]++
			actual := docRules(report)
			matched := false
			for _, id := range actual {
				if id == block.rule {
					matched = true
				}
			}
			verdict := "refused"
			if valid {
				verdict = "accept"
			} else if len(actual) == 0 {
				verdict = "reject (no structured refusal)"
			}
			diagnostic := fmt.Sprintf("docs/%s:%d: recorded refused rule=%q; actual %s rules=%q: %s", name, block.startLine, block.rule, verdict, actual, msg)
			if !knownRules[block.rule] {
				t.Errorf("%s; unknown rule ID", diagnostic)
			}
			if !valid && !matched && *updateDocsExamples {
				for _, step := range report.Steps {
					if step.Refusal != nil && knownRules[step.Refusal.Rule] {
						lines[block.startLine-1] = strings.Replace(lines[block.startLine-1], "argcheck-refused "+block.rule+" |", "argcheck-refused "+step.Refusal.Rule+" |", 1)
						t.Log(diagnostic + "; updated RULE (review hint and explanation)")
						block.rule = step.Refusal.Rule
						matched = true
						break
					}
				}
			}
			if !docRefusalMatches(valid, report, block.rule, block.hint, msg) {
				t.Errorf("%s; required hint substring %q", diagnostic, block.hint)
			}

			if !valid && matched {
				coveredRules[block.rule] = true
			}

		case "accept":
			acceptedCount[block.form]++
			if !valid {
				t.Errorf("docs/%s:%d: recorded accept rule=<none> form=%q; actual reject/refused rules=%q: %s\n%s", name, block.startLine, block.form, docRules(report), msg, block.body)
				continue
			}
			used := false
			for _, step := range report.Steps {
				if step.Passed && step.Form == block.form {
					used = true
					break
				}
			}
			if !used {
				t.Errorf("docs/%s:%d: recorded accept rule=<none> form=%q; actual accept rule=<none> without using form; steps=%+v\n%s", name, block.startLine, block.form, report.Steps, block.body)
			}
		case "reject":
			rejectedCount[block.form]++
			if valid {
				t.Errorf("docs/%s:%d: recorded reject rule=<none> form=%q; actual accept rule=<none>; steps=%+v\n%s", name, block.startLine, block.form, report.Steps, block.body)
			}
		}
	}

	if *updateDocsExamples && strings.Join(lines, "\n") != string(raw) {
		if err := os.WriteFile(filepath.Join("..", "docs", name), []byte(strings.Join(lines, "\n")), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if name != "rules.md" {
		return
	} // coverage.md fences are checked; coverage is owned by rules.md.
	for id, reason := range docsRuleExceptions {
		if !knownRules[id] || reason == "" {
			t.Errorf("stale or unexplained docs rule exception %q", id)
		}
		if coveredRules[id] {
			t.Errorf("remove obsolete docs rule exception %q: an executable fence covers it", id)
		}
	}
	for id := range knownRules {
		if !coveredRules[id] && docsRuleExceptions[id] == "" {
			t.Errorf("docs/rules.md: missing argcheck-refused fence for %s", id)
		}
	}

	for _, form := range catalogForms {
		if acceptedCount[form]+refusedCount[form] == 0 {
			t.Errorf("docs/rules.md: missing argcheck-accept block for %q", form)
		}
		if rejectedCount[form] == 0 {
			t.Errorf("docs/rules.md: missing argcheck-reject block for %q", form)
		}
	}
}
