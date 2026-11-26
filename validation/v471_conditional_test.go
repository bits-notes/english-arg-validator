package validation

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestV471R1b(t *testing.T) {
	for _, tc := range []struct {
		file, rule string
		step       int
	}{{"017", "hypothetical_syllogism", 3}, {"018", "negated_conditional", 2}, {"025", "contraposition", 2}, {"026", "modus_tollens", 3}, {"028", "negated_conditional", 2}, {"029", "conditional_proof", 6}} {
		t.Run(tc.file, func(t *testing.T) {
			b, err := os.ReadFile(filepath.Join(corporaRoot(t), "bar-rounds", "r1b", "claude", "attempts", tc.file+".txt"))
			if os.IsNotExist(err) {
				t.Skip("external r1b fixture absent")
			}
			if err != nil {
				t.Fatal(err)
			}
			r, v := CheckEntailmentGate(string(b))
			if v.Passed {
				t.Fatal("accepted")
			}
			found := false
			for _, s := range r.Steps {
				if s.Refusal != nil && s.Refusal.Rule == "cond."+tc.rule && s.Step == tc.step {
					found = true
				}
				if tc.file == "029" && s.Step == 5 && !s.Passed {
					t.Fatal("inner CP must survive", s)
				}
			}
			if !found {
				t.Fatalf("missing cond.%s at %d: %+v", tc.rule, tc.step, r)
			}
		})
	}
}
func TestV471Controls(t *testing.T) {
	cases := map[string]string{
		"MP":               "1. If the lamp is lit, then the room is warm.\n2. The lamp is lit.\n3. Therefore, the room is warm. [1,2]",
		"MT":               "1. If the lamp is lit, then the room is warm.\n2. It is not the case that the room is warm.\n3. Therefore, it is not the case that the lamp is lit. [1,2]",
		"material-or":      "1. If the lamp is lit, then the room is warm.\n2. Therefore, either it is not the case that the lamp is lit or the room is warm. [1]",
		"Barbara":          "1. Every cat is a mammal.\n2. Every mammal is an animal.\n3. Therefore, every cat is an animal. [1,2]",
		"instantiation-MP": "1. Every x is such that (if (x is red) then (x is warm)).\n2. Therefore, if (Ada is red) then (Ada is warm). [1]\n3. Ada is red.\n4. Therefore, Ada is warm. [2,3]",
		"CP-import":        "1. If the lamp is lit, then the room is warm.\n| 2. Suppose the lamp is lit.\n| 3. Therefore, the room is warm. [1,2]\n4. Therefore, if the lamp is lit, then the room is warm. [2-3]",
		"CP-unused":        "1. The door is open.\n| 2. Suppose the lamp is lit.\n| 3. Therefore, the lamp is lit. [2]\n4. Therefore, if the lamp is lit, then the lamp is lit. [2-3]",
		"unless":           "1. The room is warm unless the lamp is lit.\n2. Therefore, if it is not the case that the lamp is lit, then the room is warm. [1]",
		"constructive":     "1. Either the lamp is lit or the door is open.\n2. If the lamp is lit, then the room is warm.\n3. If the door is open, then the room is cold.\n4. Therefore, either the room is warm or the room is cold. [1,2,3]",
		"destructive":      "1. If the lamp is lit, then the room is warm.\n2. If the door is open, then the room is cold.\n3. Either it is not the case that the room is warm or it is not the case that the room is cold.\n4. Therefore, either it is not the case that the lamp is lit or it is not the case that the door is open. [1,2,3]",
		"absorption":       "1. If the lamp is lit, then the room is warm.\n2. Therefore, if the lamp is lit, then (the lamp is lit and the room is warm). [1]",
	}
	for name, arg := range cases {
		t.Run(name, func(t *testing.T) {
			r, v := CheckEntailmentGate(arg)
			if !v.Passed {
				t.Fatalf("%s\n%+v", v.Message, r)
			}
		})
	}
}
func TestV471Refusals(t *testing.T) {
	cases := map[string]string{
		"schematic-chain":     "1. If X is red, then X is warm.\n2. If X is warm, then X is dry.\n3. Therefore, if X is red, then X is dry. [1,2]",
		"or-to-if":            "1. Either it is not the case that the lamp is lit or the room is warm.\n2. Therefore, if the lamp is lit, then the room is warm. [1]",
		"true-consequent":     "1. The room is warm.\n| 2. Suppose the lamp is lit.\n| 3. Therefore, the room is warm. [1]\n4. Therefore, if the lamp is lit, then the room is warm. [2-3]",
		"false-antecedent":    "1. It is not the case that the lamp is lit.\n| 2. Suppose the lamp is lit.\n| 3. Therefore, it is not the case that the lamp is lit. [1]\n4. Therefore, if the lamp is lit, then it is not the case that the lamp is lit. [2-3]",
		"strengthening":       "1. If the lamp is lit, then the room is warm.\n| 2. Suppose the lamp is lit and the door is open.\n| 3. Therefore, the lamp is lit. [2]\n| 4. Therefore, the room is warm. [1,3]\n5. Therefore, if the lamp is lit and the door is open, then the room is warm. [2-4]",
		"nested-consequent":   "1. If the lamp is lit, then if the door is open, then the room is warm.\n2. The lamp is lit.\n3. Therefore, if the door is open, then the room is warm. [1,2]",
		"nested-antecedent":   "1. If (if (Ada is red) then (Ada is warm)) then (Ada is dry).\n2. If (Ada is red) then (Ada is warm).\n3. Therefore, Ada is dry. [1,2]",
		"exportation":         "1. If the lamp is lit and the door is open, then the room is warm.\n2. Therefore, if the lamp is lit, then if the door is open, then the room is warm. [1]",
		"importation":         "1. If the lamp is lit, then if the door is open, then the room is warm.\n2. Therefore, if the lamp is lit and the door is open, then the room is warm. [1]",
		"biconditional-chain": "1. The lamp is lit if and only if the room is warm.\n2. The room is warm if and only if the door is open.\n3. Therefore, the lamp is lit if and only if the door is open. [1,2]",
		"notation":            "1. Every cat is a mammal.\n2. Therefore, every x is such that (if (x is a cat) then (x is a mammal)). [1]",
	}
	for _, word := range []string{"likely", "possible", "seems", "might", "must", "probably"} {
		q := "it is " + word + " that the room is warm"
		if word == "seems" {
			q = "the room seems warm"
		}
		if word == "might" || word == "must" {
			q = "the room " + word + " be warm"
		}
		if word == "probably" {
			q = "the room is probably warm"
		}
		cases["epistemic-"+word] = fmt.Sprintf("1. If the lamp is lit, then %s.\n2. It is not the case that %s.\n3. Therefore, it is not the case that the lamp is lit. [1,2]", q, q)
	}
	for name, arg := range cases {
		t.Run(name, func(t *testing.T) {
			r, v := CheckEntailmentGate(arg)
			if v.Passed {
				t.Fatal("accepted")
			}
			for _, s := range r.Steps {
				if s.Refusal != nil && strings.HasPrefix(s.Refusal.Rule, "cond.") {
					if s.Refusal.Why == "" || s.Refusal.Hint == "" || s.Refusal.RuleSource != "conditional" {
						t.Fatal(s)
					}
					return
				}
			}
			t.Fatalf("no conditional refusal: %s\n%+v", v.Message, r)
		})
	}
}
