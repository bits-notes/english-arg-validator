package validation

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestV4793SHFences(t *testing.T) {
	raw, err := os.ReadFile("testdata/v4793_sh_fences.json")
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

func TestV4793SHReviewBoundaries(t *testing.T) {
	p := allStrictRules()
	p.vocabulary = &Vocabulary{Names: []string{"Zorbo-Quimby"}, Nouns: []string{"zorp"}, Adjectives: []string{"glorped"}, PluralNouns: []string{"zorps"}}
	for _, predicate := range []string{"wise about Zorbo-Quimby", "taller", "tallest", "happier", "happiest", "larger", "largest", "bigger", "biggest", "better", "best", "worse", "worst"} {
		if why := p.v4793PredicateFailure(predicate); why != "" {
			t.Errorf("%s: %s", predicate, why)
		}
	}
	for _, predicate := range []string{"zorp", "glorped", "zorps", "zorpier", "zorpest"} {
		if why := p.v4793PredicateFailure(predicate); !strings.Contains(why, "term.identity_unreviewed_word") {
			t.Errorf("%s: %s", predicate, why)
		}
	}
	for _, predicate := range []string{"doubt", "doubts", "doubted", "doubting", "doubtable", "indubitable", "undoubted", "more famous", "most famous"} {
		if why := p.v4793PredicateFailure(predicate); !strings.Contains(why, "term.opaque_property") {
			t.Errorf("%s: %s", predicate, why)
		}
	}
	for _, word := range []string{"doubtabler", "doubtablest", "famouser", "famousest"} {
		if v4793ReviewedComparison(word) {
			t.Errorf("opaque comparison accepted: %s", word)
		}
	}
}
