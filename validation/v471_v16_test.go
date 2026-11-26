package validation

import (
	"encoding/json"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// Explicit reviewed v16 changes; all other cases keep their existing verdict
// and per-step forms. This is not a blanket conditional-refusal exemption.
func loadV471V16Refusals(t *testing.T) map[int][]string {
	t.Helper()
	b, err := os.ReadFile("testdata/v471_v16_refusals.json")
	if err != nil {
		t.Fatal(err)
	}
	var out map[int][]string
	if err = json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}
func assertV471V16Refusal(t *testing.T, a NumberedArgument, forms, expected []string) {
	t.Helper()
	r := GateNumberedArgument(a)
	if r.Passed {
		t.Fatal("expected v47.1 refusal")
	}
	seen := map[string]bool{}
	var gotForms []string
	for _, s := range r.Steps {
		if s.Passed {
			gotForms = append(gotForms, s.Form)
			continue
		}
		if s.Refusal == nil || !strings.HasPrefix(s.Refusal.Rule, "cond.") {
			t.Fatalf("unexpected refusal: %+v", s)
		}
		seen[s.Refusal.Rule] = true
	}
	var ids []string
	for id := range seen {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	if !reflect.DeepEqual(ids, expected) {
		t.Fatalf("rules %v want %v", ids, expected)
	}
	if !reflect.DeepEqual(gotForms, forms) {
		t.Fatalf("legacy certificates %v want %v", gotForms, forms)
	}
}
