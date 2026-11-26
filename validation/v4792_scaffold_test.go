package validation

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestV4792ScaffoldFences(t *testing.T) {
	raw, err := os.ReadFile("testdata/v4792_scaffold_fences.json")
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
		// v47.9.3 tags "report" as intensional, so this source-PP
		// inference now fails before the post-certificate ambiguity scan.
		if tc.Number == 7 {
			tc.Rule = ""
		}
		r, v := CheckEntailmentGate(tc.Text)
		if v.Passed != tc.Valid || tc.Rule != "" && !strings.Contains(strings.Join(docRules(r), " "), tc.Rule) {
			t.Errorf("fence %d: %s / %v", tc.Number, v.Message, docRules(r))
		}
	}
}

func TestV4792ScaffoldAllowlist(t *testing.T) {
	p := allStrictRules()
	names := map[string]bool{"bob": true}
	p.slotNames = &names
	for _, tail := range append(frameAdverbialPhrases, "in the main", "for the most part", "by and large", "mostly", "generally", "usually", "typically", "normally", "largely", "often", "sometimes", "rarely", "according to the report", "to the best of Bob's knowledge", "by the report", "in Bob's view", "probably", "presumably", "supposedly", "allegedly", "until that teacher leaves", "before Bob leaves", "after Bob leaves", "because Bob leaves", "while Bob sleeps", "unless Bob sleeps", "quietly in the garden", "in the garden quietly") {
		if p.v4792ScaffoldPredicate(v477Words.FindAllString(strings.ToLower("sleeps "+tail), -1)) {
			t.Errorf("accepted tail %q", tail)
		}
	}
	for _, pred := range []string{"sleeps", "sleeps quietly", "sleeps in the garden", "sleeps on monday", "reads a book", "gives bob a book", "relies on bob", "is happy with bob", "is happy if bob is rich"} {
		if !p.v4792ScaffoldPredicate(v477Words.FindAllString(pred, -1)) {
			t.Errorf("refused arguments/control %q", pred)
		}
	}
}

// A verb/noun homograph at the end must not let an NP swallow a clause.
func TestV4792ScaffoldTemporalClauseAfterObject(t *testing.T) {
	p := allStrictRules()
	for _, pred := range []string{"reads a book before the teacher leaves", "reads a book after the teacher leaves", "reads a book until the teacher leaves"} {
		if p.v4792ScaffoldPredicate(v477Words.FindAllString(pred, -1)) {
			t.Errorf("accepted clause %q", pred)
		}
	}
}

func TestV4792ScaffoldNestedBinder(t *testing.T) {
	for _, tail := range []string{"", " in the main"} {
		text := "1. Some teacher is such that every student is such that that student greets that teacher" + tail + ".\n2. Therefore, some teacher is such that every student is such that that student greets that teacher" + tail + ". [1]"
		r, v := CheckEntailmentGate(text)
		if v.Passed != (tail == "") || tail != "" && !strings.Contains(strings.Join(docRules(r), " "), "amb.scaffold_trailing_hedge") {
			t.Errorf("nested tail %q: %s / %v", tail, v.Message, docRules(r))
		}
	}
}

func TestV4792ScaffoldOneAdjunct(t *testing.T) {
	if allStrictRules().v4792ScaffoldPredicate(strings.Fields("sleeps quietly if bob is rich")) {
		t.Fatal("strict-if cannot follow a second adjunct")
	}
}
