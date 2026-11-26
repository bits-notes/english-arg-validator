package validation

import "testing"

func TestV48StrictMixedExplicit(t *testing.T) {
	g := strictGrammar{}
	for _, s := range []string{
		`every student is such that atom{"predicate", "alice"}`,
		`if Alice sleeps, then atom{"predicate", "alice"}`,
		`(Alice sleeps) and (atom{"predicate", "alice"})`,
		`every student is such that every x is such that (x is happy)`,
	} {
		t.Run(s, func(t *testing.T) {
			r, e := g.parse(s)
			if e != nil {
				t.Fatal(e)
			}
			round, e := g.parse(r.canonical)
			if e != nil || !folSame(r.f, round.f) {
				t.Fatalf("roundtrip %s: %v", r.canonical, e)
			}
		})
	}
}
func TestV48StrictFitchEdges(t *testing.T) {
	cases := []struct {
		name, text string
		valid      bool
	}{
		{"categorical UG", "| 1. Let w be arbitrary.\n| | 2. Suppose w is a student.\n| | 3. Therefore, either (w is a student) or (w is happy). [2]\n| 4. Therefore, if w is a student, then (either (w is a student) or (w is happy)). [2-3]\n5. Therefore, every student is such that either (that student is a student) or (that student is happy). [1-4]", false},
		{"UG nonfresh", "1. W is happy.\n| 2. Let w be arbitrary.\n| 3. Therefore, w is happy. [1]\n4. Therefore, every x is such that (x is happy). [2-3]", false},
		{"EE escaping witness", "1. some student is happy.\n| 2. Suppose both (W is a student) and (W is happy).\n| 3. Therefore, W is happy. [2]\n4. Therefore, W is happy. [1,2-3]", false},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			opts := EntailmentGateOptions{Declarations: Vocabulary{Names: []string{"W"}}}
			report, r := CheckStrictGate(tt.text, opts)
			if r.Passed != tt.valid {
				t.Fatalf("expected %v: %s %+v", tt.valid, r.Message, report.Steps)
			}
			if r.Passed {
				for _, line := range r.Details["lines"].([]strictLineReport) {
					if _, e := (strictGrammar{vocabulary: opts.Declarations, arbitrary: map[string]bool{"w": true}}).parse(line.Canonical); e != nil {
						t.Fatalf("line %d canonical %s: %v", line.Line, line.Canonical, e)
					}
				}
			}
		})
	}
}
func TestV48StrictTailQuantifier(t *testing.T) {
	_, e := (strictGrammar{}).parse("Alice dances in every garden")
	if se, ok := e.(*strictError); !ok || se.rule != "strict.quantifier_position" {
		t.Fatal(e)
	}
}
