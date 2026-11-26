package validation

import (
	"strings"
	"testing"
)

func TestV4797CFictionHints(t *testing.T) {
	// Includes r14/claude/129 with its original input unchanged.
	for _, text := range []string{
		"1. If Alice is a king, then Bob is a duke in Hamlet.\n2. It is not the case that Bob is a duke in Hamlet.\n3. Therefore, it is not the case that Alice is a king. [1,2]",
		"1. Every ghost in Hamlet is a king.\n2. Every king is rich.\n3. Therefore, every ghost in Hamlet is rich. [1,2]",
		"1. Every Hamlet ghost is a king.\n2. Alice is a Hamlet ghost.\n3. Therefore, Alice is a king. [1,2]",
		"1. Every student is such that that student is happy in Hamlet.\n2. Alice is a student.\n3. Therefore, Alice is happy in Hamlet. [1,2]",
		"1. Alice is a king or Bob is a duke in Hamlet.\n2. It is not the case that Alice is a king.\n3. Therefore, Bob is a duke in Hamlet. [1,2]",
	} {
		r, v := CheckEntailmentGate(text)
		if v.Passed {
			t.Fatal("admitted fiction frame")
		}
		found := false
		for _, s := range r.Steps {
			if s.Refusal != nil {
				found = true
				if s.Refusal.Hint != v4797FictionHint {
					t.Errorf("%s: hint %q", text, s.Refusal.Hint)
				}
				if strings.Contains(s.Refusal.Hint, "Places:") || strings.Contains(s.Refusal.Hint, "of form") {
					t.Fatal(s.Refusal.Hint)
				}
			}
		}
		if !found {
			t.Fatal("missing structured refusal")
		}
	}
}
