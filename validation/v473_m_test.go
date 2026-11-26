package validation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestV473MAttempts(t *testing.T) {
	for _, id := range strings.Fields("042 043 044 045 047 048 062 063") {
		t.Run(id, func(t *testing.T) {
			b, err := os.ReadFile(filepath.Join("testdata", "v473_m", id+".txt"))
			if err != nil {
				t.Fatal(err)
			}
			v473MRefused(t, string(b))
		})
	}
}

func v473MRefused(t *testing.T, text string) {
	t.Helper()
	report, res := CheckEntailmentGate(text)
	found := false
	for _, s := range report.Steps {
		if s.Refusal != nil && s.Refusal.Rule == "amb.conjunction-modifier" {
			found = true
			if s.Refusal.Span.Text == "" || s.Refusal.Why == "" || s.Refusal.Hint == "" || s.Refusal.RuleSource == "" || len(s.Refusal.AlsoRefuses) == 0 {
				t.Errorf("incomplete refusal: %+v", s.Refusal)
			}
		}
	}
	if res.Passed || !found {
		t.Fatalf("want structured amb.conjunction-modifier refusal: %s", res.Message)
	}
}

func TestV473MControls(t *testing.T) {
	for _, s := range []string{
		"1. Alice is happy and Bob is rich.\n2. Therefore, Alice is happy. [1]",
		"1. Both Alice greets Bob and Carol greets Dan.\n2. Therefore, Carol greets Dan. [1]",
		"1. Both Alice is happy and (Bob is rich on paper).\n2. Therefore, Alice is happy. [1]",
		"1. Both Alice is happy and (Bob is rich allegedly).\n2. Therefore, Alice is happy. [1]",
	} {
		if _, r := CheckEntailmentGate(s); !r.Passed {
			t.Fatal(r.Message)
		}
	}
	for _, tail := range []string{"rich mysteriously", "rich near Carol", "rich provided that Carol sleeps", "rich supposedly"} {
		v473MRefused(t, "1. Alice is happy and Bob is "+tail+".\n2. Therefore, Alice is happy. [1]")
	}
}

// Recognizing logical scaffolding and existing object frames must not hide
// a modifier following the embedded predicate or its object.
func TestV473MCompatibilityFramesKeepAdjunctBoundary(t *testing.T) {
	for _, clause := range []string{
		"it is the case that Bob is rich on paper",
		"it is not the case that Bob is rich on paper",
		"John helps his wife on paper",
		"Carol greets Dan allegedly",
		"the teacher lifted the piano supposedly",
		"either the door is open or the alarm sounds apparently",
	} {
		t.Run(clause, func(t *testing.T) {
			v473MRefused(t, "1. Both Alice is happy and "+clause+".\n2. Therefore, Alice is happy. [1]")
		})
	}
}
