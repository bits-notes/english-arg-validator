package validation

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestV4792ScaffoldFixFences(t *testing.T) {
	raw, err := os.ReadFile("testdata/v4792_scaffold_fix_fences.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Number     int
		Text, Rule string
		Valid      bool
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	for _, tc := range rows {
		r, v := CheckEntailmentGate(tc.Text)
		rules := strings.Join(docRules(r), " ")
		if v.Passed != tc.Valid || tc.Rule != "" && !strings.Contains(rules, tc.Rule) {
			t.Errorf("fence %d: %s / %s", tc.Number, v.Message, rules)
		}
		if tc.Number == 3 {
			for _, step := range r.Steps {
				if step.Refusal != nil && step.Refusal.Rule != "amb.negative-adjunct" {
					t.Errorf("fence 3: unexpected rule %s", step.Refusal.Rule)
				}
			}
		}
	}
}

func TestV4792ScaffoldNegationAndComplements(t *testing.T) {
	p := allStrictRules()
	for _, predicate := range []string{"is not happy", "does not sleep", "do not sleep", "did not sleep", "never sleeps", "is not happy with that teacher", "is not fond of that teacher", "is not different from that teacher", "does not read a book"} {
		for _, tail := range []string{"", " in the garden", " in the main", " for the most part", " mostly"} {
			w := strings.Fields(predicate + tail)
			original := strings.Join(w, " ")
			want := tail == "" || tail == " in the garden"
			if got := p.v4792ScaffoldPredicate(w); got != want {
				t.Errorf("%s: got %v want %v", original, got, want)
			}
			if strings.Join(w, " ") != original {
				t.Errorf("mutated original predicate %q", original)
			}
		}
	}
	// The current grammar has no happy:about complement frame. Preserve the
	// lead's fallback rather than treating arbitrary adjective PPs as arguments.
	if p.v4792ScaffoldPredicate(strings.Fields("is happy about that teacher")) {
		t.Fatal("unregistered happy:about complement accepted")
	}
}
