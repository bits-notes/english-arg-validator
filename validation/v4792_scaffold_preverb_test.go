package validation

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestV4792ScaffoldPreverbFences(t *testing.T) {
	raw, err := os.ReadFile("testdata/v4792_scaffold_preverb_fences.json")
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
		if v.Passed != tc.Valid || tc.Rule != "" && !strings.Contains(strings.Join(docRules(r), " "), tc.Rule) {
			t.Errorf("fence %d: %s / %v", tc.Number, v.Message, docRules(r))
		}
	}
}

func TestV4792ScaffoldPreverbPosition(t *testing.T) {
	p := allStrictRules()
	// Occasionally is registered, but deliberately not a positive manner
	// adverb. That distinction must apply to trailing use only.
	if !v477OtherAdverbs["occasionally"] || v477Manner("occasionally") {
		t.Fatal("occasionally register assumption changed")
	}
	for adverb := range v477OtherAdverbs {
		for _, prefix := range []string{"", "only "} {
			for _, tail := range []string{"", " in the garden", " mostly", " usually", " in the main"} {
				pred := prefix + adverb + " sleeps" + tail
				want := tail == "" || tail == " in the garden"
				if p.v4792ScaffoldPredicate(strings.Fields(pred)) != want {
					t.Errorf("predicate %q: want %v", pred, want)
				}
			}
		}
		if p.v4792ScaffoldPredicate(strings.Fields("sleeps " + adverb)) {
			t.Errorf("trailing adverb %q was widened", adverb)
		}
	}
}
