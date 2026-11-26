package validation

import (
	"encoding/json"
	"fmt"
	lex "github.com/bits-notes/english-arg-validator/validation/lexicon"
	"os"
	"strings"
	"testing"
)

func TestV4796Fences(t *testing.T) {
	raw, err := os.ReadFile("testdata/v4796_fences.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Source, Text string
		Number       int
		Valid        bool
	}
	if err = json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	for _, tc := range rows {
		t.Run(fmt.Sprintf("%s/%d", tc.Source, tc.Number), func(t *testing.T) {
			r, v := CheckEntailmentGate(tc.Text)
			if v.Passed != tc.Valid {
				t.Fatalf("want valid=%v: %s / %v", tc.Valid, v.Message, docRules(r))
			}
		})
	}
}

func TestV4796PlaceTimeHeads(t *testing.T) {
	p := allStrictRules()
	for _, head := range strings.Fields(v4796PlaceTimeHeadList) {
		// Some specified seed/time heads are excluded by the older lexical
		// grammar. The new list must never waive that earlier restriction.
		if (lex.IsSingularNoun(head) || lex.IsPluralMassNoun(head)) && !p.v4796PlaceTimeObject([]string{"the", head}) {
			t.Errorf("head %s refused", head)
		}
	}
	for _, object := range []string{"the garden report", "the movie", "the surface", "the court", "the simulation", "the unknownplace"} {
		if p.v4796PlaceTimeObject(strings.Fields(object)) {
			t.Errorf("non-place admitted: %s", object)
		}
	}
}
