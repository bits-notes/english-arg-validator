package validation

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func strictTestOptions() EntailmentGateOptions {
	return EntailmentGateOptions{Declarations: Vocabulary{Names: []string{"Bob", "Rex", "Max", "Carol"}}}
}
func TestV48StrictInference(t *testing.T) {
	cases := []struct {
		name, text string
		valid      bool
	}{
		{"MP", "1. if Alice is happy, then Bob is rich.\n2. Alice is happy.\n3. Therefore, Bob is rich. [1,2]", true},
		{"MT", "1. if Alice is happy, then Bob is rich.\n2. Bob is not rich.\n3. Therefore, Alice is not happy. [1,2]", true},
		{"DS", "1. either (Alice sleeps) or (Bob dances).\n2. Alice does not sleep.\n3. Therefore, Bob dances. [1,2]", true},
		{"and intro", "1. Alice sleeps.\n2. Bob dances.\n3. Therefore, both (Alice sleeps) and (Bob dances). [1,2]", true},
		{"and elim", "1. (every student is happy) and (Bob is rich).\n2. Therefore, Bob is rich. [1]", true},
		{"or intro tail", "1. Bob dances in the garden.\n2. Therefore, either (Alice sleeps) or (Bob dances in the garden). [1]", true},
		{"tail opaque", "1. Bob dances in the garden.\n2. Therefore, Bob dances. [1]", false},
		{"QN UI", "1. every student is happy.\n2. Bob is a student.\n3. Therefore, Bob is happy. [1,2]", true},
		{"QN EG", "1. Bob is a student.\n2. Bob is happy.\n3. Therefore, some student is happy. [1,2]", true},
		{"such that UI", "1. every student is such that some teacher likes that student.\n2. Bob is a student.\n3. Therefore, some teacher likes Bob. [1,2]", true},
		{"such that EG", "1. Bob is a student.\n2. some teacher likes Bob.\n3. Therefore, some student is such that some teacher likes that student. [1,2]", true},
		{"identity", "1. Rex is happy.\n2. Rex is identical to Max.\n3. Therefore, Max is happy. [1,2]", true},
		{"identity description", "1. Rex is happy.\n2. Rex is identical to the student.\n3. Therefore, the student is happy. [1,2]", true},
		{"conditional proof", "| 1. Suppose Alice sleeps.\n| 2. Therefore, either (Alice sleeps) or (Bob dances). [1]\n3. Therefore, if Alice sleeps, then (either (Alice sleeps) or (Bob dances)). [1-2]", true},
		{"UG", "| 1. Let w be arbitrary.\n| 2. Therefore, w is identical to w. [1]\n3. Therefore, every x is such that (x is identical to x). [1-2]", true},
		{"EE", "1. some student is happy.\n| 2. Suppose both (w is a student) and (w is happy).\n| 3. Therefore, w is happy. [2]\n| 4. Therefore, some student is happy. [2]\n5. Therefore, some student is happy. [1,2-4]", true},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			opts := strictTestOptions()
			if tt.name == "EE" {
				opts.Declarations.Names = append(opts.Declarations.Names, "W")
			}
			report, r := CheckStrictGate(tt.text, opts)
			if r.Passed != tt.valid {
				b, _ := json.Marshal(report)
				t.Fatalf("want %v: %s %s", tt.valid, r.Message, b)
			}
			if r.Passed {
				for _, step := range report.Steps {
					if step.Paraphrase == "" {
						t.Fatal("missing certified paraphrase")
					}
				}
				if len(r.Details["lines"].([]strictLineReport)) != strings.Count(tt.text, "\n")+1 {
					t.Fatal("missing lines")
				}
			}
		})
	}
}
func TestV48StrictExplicitInference(t *testing.T) {
	p := strictRules{}
	f, e := p.parseFOLScopeMode("every x is such that every y is such that every z is such that if x outranks y and y outranks z then x outranks z", map[string]bool{}, true, false)
	if e != nil {
		t.Fatal(e)
	}
	instance := folSub(f.children[0], f.symbol, "alice")
	text := fmt.Sprintf("1. %s.\n2. Therefore, %s. [1]", p.renderFOL(f), p.renderFOL(instance))
	_, r := CheckStrictGate(text, EntailmentGateOptions{})
	if !r.Passed {
		t.Fatal(r.Message)
	}
}
