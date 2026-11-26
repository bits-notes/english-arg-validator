package validation

import (
	"encoding/json"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
)

type v47V16Refusal struct {
	Rules  []string `json:"rules"`
	Reason string   `json:"reason"`
}

func loadV47V16Refusals(t *testing.T) map[int]v47V16Refusal {
	t.Helper()
	b, err := os.ReadFile("testdata/v47_v16_refusals.json")
	if err != nil {
		t.Fatal(err)
	}
	var entries map[int]v47V16Refusal
	if err = json.Unmarshal(b, &entries); err != nil {
		t.Fatal(err)
	}
	if len(entries) != 28 {
		t.Fatalf("expected 28 audited refusals, got %d", len(entries))
	}
	for id, e := range entries {
		if id < 0 || id >= 999 || e.Reason == "" || len(e.Rules) == 0 {
			t.Fatalf("incomplete expectation %d", id)
		}
	}
	return entries
}

// These exact reviewed cases have a changed public verdict, not a blanket
// legacy adapter. Also retain checks on every original inferred step's form.
func assertV47V16Refusal(t *testing.T, arg NumberedArgument, forms []string, expected v47V16Refusal) {
	t.Helper()
	report := GateNumberedArgument(arg)
	if report.Passed {
		t.Fatalf("expected refusal: %s", expected.Reason)
	}
	seen := map[string]bool{}
	var inference []EntailmentGateStepReport
	for _, s := range report.Steps {
		if !s.Passed {
			if s.Refusal == nil || !strings.HasPrefix(s.Refusal.Rule, "amb.") {
				t.Fatalf("unexpected legacy failure: %+v", s)
			}
			seen[s.Refusal.Rule] = true
		} else {
			inference = append(inference, s)
		}
	}
	got := []string{}
	for id := range seen {
		got = append(got, id)
	}
	sort.Strings(got)
	want := append([]string(nil), expected.Rules...)
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("rules %v, want %v: %s", got, want, expected.Reason)
	}
	if len(inference) != len(forms) {
		t.Fatalf("%d inference steps, want %d", len(inference), len(forms))
	}
	for i, s := range inference {
		if forms[i] != "" && s.Form != forms[i] {
			t.Errorf("step %d form %q, want %q", s.Step, s.Form, forms[i])
		}
	}
}
