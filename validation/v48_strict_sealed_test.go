package validation

import (
	"strings"
	"testing"
)

func TestV48StrictSealedInference(t *testing.T) {
	cases := []struct {
		name, text, rule string
		valid            bool
	}{
		{"sealed UI", "1. every dragon [is sought by alice].\n2. Rex is a dragon.\n3. Therefore, Rex [is sought by alice]. [1,2]", "", true},
		{"sealed identity", "1. Rex [is sought by alice].\n2. Rex is identical to Max.\n3. Therefore, Max [is sought by alice]. [1,2]", "strict.sealed_substitution", false},
		{"sealed description", "1. Rex [is sought by alice].\n2. Rex is identical to the student.\n3. Therefore, the student [is sought by alice]. [1,2]", "strict.sealed_substitution", false},
		{"sealed MP", "1. if Rex [is sought by Alice], then Max [is sought by Alice].\n2. Rex [is sought by Alice].\n3. Therefore, Max [is sought by Alice]. [1,2]", "", true},
		{"sealed syllogism", "1. every dragon is a student.\n2. every student [is sought by Alice].\n3. Therefore, every dragon [is sought by Alice]. [1,2]", "", true},
		{"sealed and", "1. Rex [is sought by Alice].\n2. Max [is sought by Alice].\n3. Therefore, both (Rex [is sought by Alice]) and (Max [is sought by Alice]). [1,2]", "", true},
		{"sealed or", "1. Rex [is sought by Alice].\n2. Therefore, either (Alice sleeps) or (Rex [is sought by Alice]). [1]", "", true},
		{"sealed case", "1. Rex [is sought by Alice].\n2. Therefore, Rex [is sought by alice]. [1]", "", false},
		{"sealed whitespace", "1. Rex [is  sought by Alice].\n2. Therefore, Rex [is sought by Alice]. [1]", "", false},
		{"sealed payload contains syntax", "1. Rex [is happy and (rich), or if not].\n2. Therefore, Rex [is happy and (rich), or if not]. [1]", "", true},
		{"quoted reuse", "1. \"Bob will be rich and Alice won't\".\n2. Therefore, \"Bob will be rich and Alice won't\". [1]", "", true},
		{"quoted MP", "1. if \"Bob will be rich\", then \"Alice will dance\".\n2. \"Bob will be rich\".\n3. Therefore, \"Alice will dance\". [1,2]", "", true},
		{"quoted syntax", "1. \"[1] If ( only then ) and OR\".\n2. Therefore, either (\"[1] If ( only then ) and OR\") or (Alice sleeps). [1]", "", true},
		{"quoted case", "1. \"Bob is HAPPY\".\n2. Therefore, \"Bob is happy\". [1]", "", false},
		{"quoted not internal conjunction", "1. \"Alice sleeps and Bob dances\".\n2. Therefore, Alice sleeps. [1]", "", false},
		{"quoted quantification", "1. every student is such that \"The sky is blue\".\n2. Bob is a student.\n3. Therefore, \"The sky is blue\". [1,2]", "strict.sealed_substitution", false},
		{"sealed not plain", "1. Rex [is/happy].\n2. Therefore, Rex is happy. [1]", "", false},
		{"plain not sealed", "1. Rex is happy.\n2. Therefore, Rex [is/happy]. [1]", "", false},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			report, r := CheckStrictGate(tt.text, strictTestOptions())
			if r.Passed != tt.valid {
				t.Fatalf("want %v, %s: %+v", tt.valid, r.Message, report.Steps)
			}
			if tt.rule != "" {
				found := false
				for _, s := range report.Steps {
					if s.Refusal != nil && s.Refusal.Rule == tt.rule {
						found = true
						if s.Refusal.RuleSource != "strict" || s.Refusal.Hint == "" {
							t.Fatal("bad refusal")
						}
					}
				}
				if !found {
					t.Fatalf("missing %s: %+v", tt.rule, report.Steps)
				}
			}
		})
	}
}
func TestV48StrictSealRendering(t *testing.T) {
	g := strictGrammar{vocabulary: Vocabulary{Names: []string{"Bob"}}}
	for _, s := range []string{"Bob [Verbatim  MiXeD]", "\"Verbatim  MiXeD\""} {
		r, e := g.parse(s)
		if e != nil {
			t.Fatal(e)
		}
		if !strings.Contains((strictRules{}).renderFOL(r.f), `Verbatim \u0020MiXeD`) {
			t.Fatalf("render lost payload: %q from symbol %q", (strictRules{}).renderFOL(r.f), r.f.symbol)
		}
		rr, e := g.parse(r.canonical)
		if e != nil || !folSame(r.f, rr.f) {
			t.Fatal("round trip", e)
		}
	}
}
