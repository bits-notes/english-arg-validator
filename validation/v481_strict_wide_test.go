package validation

import (
	"strings"
	"testing"
)

func TestV481StrictWideObjects(t *testing.T) {
	for _, tc := range []struct {
		name, text, rule string
		valid            bool
	}{
		{"wide negative", "Names: Alice\n1. Some mouse is such that Alice does not chase that mouse.\n2. Therefore, some mouse is such that Alice does not chase that mouse. [1]", "", true},
		{"instantiate", "Names: Alice, Jerry\n1. Every mouse is such that Alice chases that mouse.\n2. Jerry is a mouse.\n3. Therefore, Alice chases Jerry. [1,2]", "", true},
		{"unbound", "Names: Alice\n1. Alice does not chase that mouse.\n2. Therefore, Alice does not chase that mouse. [1]", "strict.unknown_word", false},
		{"wrong noun", "Names: Alice\n1. Some mouse is such that Alice does not chase that cat.\n2. Therefore, some mouse is such that Alice does not chase that cat. [1]", "strict.unknown_word", false},
		{"negative indefinite", "Names: Alice\n1. Alice does not chase a mouse.\n2. Therefore, it is not the case that Alice chases a mouse. [1]", "strict.negated_indefinite", false},
		{"governed PP", "Names: Alice, Jerry\n1. Every mouse is such that Alice listens to that mouse.\n2. Jerry is a mouse.\n3. Therefore, Alice listens to Jerry. [1,2]", "", true},
		{"past negative", "Names: Alice, Jerry\n1. Every mouse is such that Alice did not chase that mouse.\n2. Jerry is a mouse.\n3. Therefore, Alice did not chase Jerry. [1,2]", "", true},
		// v48.2 (design review, s2 codexA/046): two "mouse" binders in scope make "that mouse" ambiguous; refused, not innermost.
		{"same-noun binders refused", "Names: Alice\n1. Some mouse is such that every mouse is such that Alice chases that mouse.\n2. Therefore, some mouse is such that every mouse is such that Alice chases that mouse. [1]", "", false},
		{"outer matching", "Names: Alice\n1. Some mouse is such that every cat is such that Alice chases that mouse.\n2. Therefore, some mouse is such that every cat is such that Alice chases that mouse. [1]", "", true},
		{"no indefinite hint", "Names: Alice\n1. No student admires a teacher.\n2. Therefore, Alice sleeps. [1]", "strict.negated_indefinite", false},
		{"parenthesized body", "Names: Alice\n1. Some mouse is such that (Alice chases that mouse).\n2. Therefore, some mouse is such that (Alice chases that mouse). [1]", "strict.parse", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, syn := strictNumberedArgumentResult(tc.text)
			report, v := CheckEntailmentGate(tc.text, EntailmentGateOptions{Mode: "strict"})
			if (syn && v.Passed) != tc.valid {
				t.Fatalf("want valid=%v (syntax %v, gate %v): %s", tc.valid, syn, v.Passed, v.Message)
			}
			if tc.rule != "" {
				if len(report.Steps) == 0 || report.Steps[0].Refusal == nil {
					t.Fatal("missing refusal")
				}
				refusal := report.Steps[0].Refusal
				if refusal.Rule != tc.rule {
					t.Fatalf("want %s: %+v", tc.rule, refusal)
				}
				if tc.rule == "strict.negated_indefinite" && (!strings.Contains(refusal.Hint, "such that") || !strings.Contains(refusal.Hint, "it is not the case that")) {
					t.Fatalf("missing scope alternatives: %s", refusal.Hint)
				}
			}
		})
	}
}

func TestV481StrictObjectBinderSelection(t *testing.T) {
	g := strictGrammar{}
	scope := []strictBinder{{"mouse", "$s0"}, {"cat", "$s1"}, {"mouse", "$s2"}}
	// v48.2 (design review, s2 codexA/046): "that mouse" with two mouse binders in scope is refused, not bound innermost.
	for _, tc := range []struct{ vp, want string }{
		{"chases that mouse", ""},
		{"chases that cat", "$s1"},
		{"listens to that mouse", ""},
	} {
		r, err := g.vp("alice", tc.vp, scope)
		if tc.want == "" {
			if err == nil {
				t.Fatalf("%s: ambiguous same-noun binder accepted: %v", tc.vp, r.f.terms)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if len(r.f.terms) != 2 || r.f.terms[1] != tc.want {
			t.Fatalf("%s: want object %s, got %v", tc.vp, tc.want, r.f.terms)
		}
	}
}
