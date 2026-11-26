package validation

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ambReuse(s string) string {
	// v47.1: test unambiguous reuse without detaching a conditional antecedent.
	if condHas(s) {
		return fmt.Sprintf("1. %s.\n2. Therefore, %s. [1]", s, s)
	}
	return fmt.Sprintf("1. If %s, then the alarm sounds.\n2. %s.\n3. Therefore, the alarm sounds. [1,2]", s, s)
}
func TestV47Catalog(t *testing.T) {
	data, err := os.ReadFile("testdata/v47_rewrite_conflicts.json")
	if err != nil {
		t.Fatal(err)
	}
	conflicts := map[string]string{}
	if err := json.Unmarshal(data, &conflicts); err != nil {
		t.Fatal(err)
	}
	if len(conflicts) != 0 {
		t.Fatal("rewrite conflict exceptions are forbidden")
	}
	for _, f := range ambFamilies {
		t.Run(f.ID, func(t *testing.T) {
			for _, s := range []string{f.Example, f.Also} {
				if !ambHas(s, f.ID) {
					t.Errorf("missing detector amb.%s: %s", f.ID, s)
				}
				r, res := CheckEntailmentGate(ambReuse(s))
				if res.Passed || r.Passed {
					t.Errorf("accepted %s", s)
				}
				// Legacy syntax refusals retain priority, but the family itself must
				// always produce its structured refusal on an otherwise valid report.
				arg := NumberedArgument{Steps: []NumberedArgumentStep{{Number: 1, Statement: s}}}
				r, _ = ambApply(arg, EntailmentGateReport{Passed: true}, Result{Passed: true})
				found := false
				for _, step := range r.Steps {
					if step.Refusal != nil && step.Refusal.Rule == "amb."+f.ID {
						found = true
						wantHint := strings.Join(f.Rewrites, " / ")
						if f.ID == "conjunction-modifier" {
							wantHint += " / If (A) and (B) and (C), then D"
						}
						if step.Refusal.Why != f.Why || len(step.Refusal.AlsoRefuses) != 1 || step.Refusal.Hint != wantHint || step.Refusal.Span.Text == "" {
							t.Errorf("incomplete refusal: %+v", step.Refusal)
						}
					}
				}
				if !found {
					t.Error("missing structured family refusal")
				}
			}
			for _, s := range f.Rewrites {
				if ambHas(s, f.ID) {
					t.Errorf("rewrite retains own family: %s", s)
				}
				_, res := CheckEntailmentGate(ambReuse(s))
				if !res.Passed {
					t.Errorf("rewrite rejected: %s: %s", s, res.Message)
				}
			}
		})
	}
}

func TestV47Attempts(t *testing.T) {
	root := filepath.Join(corporaRoot(t), "bar-rounds")
	for set, teams := range map[string]map[string]string{
		"r1":  {"codexA": "018 019 020 028 029 030 038 040 041 042 043 058 060", "codexB": "056 059"},
		"r1b": {"codexA": "014 021 023 050 027 028 029 030 041 042 043 044 045 047 048", "claude": "001 005 006 007 031 013 030 038 010"},
	} {
		t.Run(set, func(t *testing.T) {
			if _, err := os.Stat(filepath.Join(root, set)); os.IsNotExist(err) {
				t.Skip("external attempt directory absent")
			}
			for team, ids := range teams {
				for _, id := range strings.Fields(ids) {
					p := filepath.Join(root, set, team, "attempts", id+".txt")
					b, err := os.ReadFile(p)
					if err != nil {
						t.Fatal(err)
					}
					// pb 11/21: literal quantifiers include the subject.
					wantValid := set == "r1b" && team == "claude" && (id == "013" || id == "030" || id == "038")
					// v47.5: every student greets some teacher uses the for-each convention.
					wantValid = wantValid || set == "r1" && team == "codexA" && id == "018"
					if _, res := CheckEntailmentGate(string(b)); res.Passed != wantValid {
						t.Errorf("%s: want valid=%v: %s", p, wantValid, res.Message)
					}
				}
			}
		})
	}
}

func TestV47EveryStatement(t *testing.T) {
	for _, text := range []string{
		"1. Alice may leave.\n2. The lamp is lit.\n3. Therefore, the lamp is lit. [2]",
		"1. The lamp is lit.\n2. If the lamp is lit, then Alice may leave.\n3. Therefore, Alice may leave. [1,2]",
		"1. It is not the case that (Alice may leave).\n2. Therefore, it is not the case that (Alice may leave). [1]",
		"1. The lamp is lit.\n| 2. Suppose Alice may leave.\n| 3. Therefore, the lamp is lit. [1]\n4. Therefore, if Alice may leave, then the lamp is lit. [2-3]",
	} {
		if _, res := CheckEntailmentGate(text); res.Passed {
			t.Errorf("accepted %s", text)
		}
	}
}

func TestV47RemainingAllowlistedFrames(t *testing.T) {
	for family, sentences := range map[string][]string{
		"quantifier-order":        {"If every student sleeps, then some teacher sleeps", "(Every student sleeps) and (some teacher sleeps)"},
		"quantifier-negation":     {"Not all students are ready", "It is not the case that some student is ready"},
		"negative-indefinite":     {"Alice is not a guard", "Every card is such that Alice does not insert that card"},
		"negative-adjunct":        {"(Alice does not enter the card) manually"},
		"relative-head":           {"The professor who sleeps is present", "(The assistant of the professor) who sleeps is present"},
		"relative-restriction":    {"Every student who reads sleeps", "The (student who reads) sleeps"},
		"relative-coordination":   {"Alice sees the dog that runs and that sleeps"},
		"adverb-attachment":       {"(Alice said yesterday) that (Bob left)", "Alice's statement occurred yesterday"},
		"connective-grouping":     {"Both Alice is happy and either Bob is rich or Carol is sad", "(Alice is happy and Bob is rich) or Carol is sad"},
		"negative-coordination":   {"Either Alice is not happy or Bob is rich", "Both Alice is not happy and Bob is rich"},
		"collective-plural":       {"Every student sleeps", "Each student sleeps", "The students individually sleep", "The students together lifted the piano"},
		"collective-coordination": {"Alice sees the dog, and the dog sleeps", "(Alice lifted the piano) and (Bob lifted the piano)", "The team lifted the piano"},
		"indefinite-generic":      {"Every dog sleeps", "Some dog sleeps", "The typical dog sleeps"},
		"bare-plural":             {"The dogs sleep", "Some dogs sleep", "The typical dog sleeps", "Every dog sleeps"},
		"bare-cardinality":        {"Exactly two students are happy", "At least two students are happy", "At most two students are happy", "More than two students are happy"},
		"some-plural":             {"Some dog sleeps", "Some water is cold", "At least one dog sleeps", "At least two dogs sleep"},
	} {
		for _, s := range sentences {
			if ambHas(s, family) {
				t.Errorf("%s refused allowlisted %s", family, s)
			}
		}
	}
}

func TestV47NaturalRewriteInferences(t *testing.T) {
	for _, f := range ambFamilies {
		t.Run(f.ID, func(t *testing.T) {
			if len(f.Rewrites) == 0 || !strings.Contains(strings.ToLower(f.NaturalInference), strings.ToLower(f.Rewrites[0])) {
				t.Fatal("natural inference must use the first rewrite")
			}
			if _, res := CheckEntailmentGate(f.NaturalInference); !res.Passed {
				t.Fatalf("%s: %s", f.NaturalInference, res.Message)
			}
		})
	}
	for _, text := range []string{
		"1. No student is ready.\n2. Rex is ready.\n3. Therefore, Rex is not a student. [1,2]",
		"1. Every student is ready.\n2. Rex is a student.\n3. Therefore, Rex is ready. [1,2]",
		"1. Some student is a guard.\n2. Every guard is awake.\n3. Therefore, some student is awake. [1,2]",
		"1. Necessarily the lamp is lit.\n2. Therefore, the lamp is lit. [1]",
		"1. Both the guard lifted the piano and the teacher lifted the piano.\n2. Therefore, the guard lifted the piano. [1]",
	} {
		if _, res := CheckEntailmentGate(text); !res.Passed {
			t.Errorf("%s: %s", text, res.Message)
		}
	}
}
