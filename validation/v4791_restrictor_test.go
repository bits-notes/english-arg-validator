package validation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestV4791RestrictorFences(t *testing.T) {
	raw, err := os.ReadFile("testdata/v4791_restrictor_fences.json")
	if err != nil {
		t.Fatal(err)
	}
	var fences []struct {
		Name, Path, Text, Rule string
		Valid                  bool
	}
	if err := json.Unmarshal(raw, &fences); err != nil {
		t.Fatal(err)
	}
	check := func(t *testing.T, text string, valid bool, rule string) {
		t.Helper()
		report, result := CheckEntailmentGate(text)
		if result.Passed != valid {
			t.Fatalf("want valid=%v: %s", valid, result.Message)
		}
		if rule != "" {
			found := false
			for _, s := range report.Steps {
				if s.Step == 1 && s.Refusal != nil && s.Refusal.Rule == rule {
					found = true
				}
			}
			if !found {
				t.Errorf("missing step-1 %s; rules=%v", rule, docRules(report))
			}
		}
	}
	for _, f := range fences {
		t.Run(f.Name+"/embedded", func(t *testing.T) { check(t, f.Text, f.Valid, f.Rule) })
		if f.Path != "" {
			t.Run(f.Name+"/external", func(t *testing.T) {
				b, err := os.ReadFile(filepath.Join("testdata", "corpus", f.Path))
				if os.IsNotExist(err) {
					t.Skip("external bar-round fixture absent")
				}
				if err != nil {
					t.Fatal(err)
				}
				if string(b) != f.Text {
					t.Fatal("external fixture differs from embedded text")
				}
				check(t, string(b), f.Valid, f.Rule)
			})
		}
	}
}

func TestV4791RestrictorRoutes(t *testing.T) {
	// All routes go through ambApply; exercise even an otherwise certified
	// report to pin the guard independently of a particular matcher.
	for _, form := range []string{"universal instantiation", "universal syllogism", "contraposition", "universal distribution", "schematic instantiation", "reiteration"} {
		for _, s := range []string{"Every friend of a teacher is happy", "Each friend of the mayor is happy", "All friends of Bob are happy", "Every friend of a teacher was praised by Bob"} {
			arg := NumberedArgument{Steps: []NumberedArgumentStep{{Number: 1, Statement: s}}}
			report := EntailmentGateReport{Passed: true, Steps: []EntailmentGateStepReport{{Step: 2, Passed: true, Form: form, Citations: []int{1}}}}
			r, v := ambApply(arg, report, Result{Passed: true})
			want := strings.HasPrefix(s, "Each ") || strings.HasPrefix(s, "All ")
			if v.Passed != want || !want && !strings.Contains(strings.Join(docRules(r), " "), "amb.restrictor_pp") {
				t.Errorf("%s: %s: %s", form, s, v.Message)
			}
		}
	}
}
