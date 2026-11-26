package validation

import (
	"fmt"
	"strings"
	"testing"
)

func TestV4721VerbNumber(t *testing.T) {
	for _, noun := range strings.Fields("fish sheep deer series species aircraft offspring dog") {
		for _, pair := range [][2]string{{"is hungry", "are hungry"}, {"was hungry", "were hungry"}, {"has eaten", "have eaten"}, {"does swim", "do swim"}} {
			for direction := 0; direction < 2; direction++ {
				left, right := "The "+noun+" "+pair[direction], "The "+noun+" "+pair[1-direction]
				t.Run(noun+"/"+pair[direction], func(t *testing.T) {
					for _, proof := range []string{
						fmt.Sprintf("1. %s.\n2. Therefore, %s. [1]", left, right),
						fmt.Sprintf("1. If %s, then Alice is happy.\n2. %s.\n3. Therefore, Alice is happy. [1,2]", left, right),
					} {
						if r, _ := CheckEntailmentGate(proof); r.Passed {
							t.Fatalf("certified number change: %s", proof)
						}
					}
					proof := fmt.Sprintf("1. %s.\n2. Therefore, %s. [1]", left, left)
					if r, res := CheckEntailmentGate(proof); (noun == "dog" || noun == "fish") && !r.Passed {
						t.Fatalf("refused reiteration: %s: %s", proof, res.Message)
					}
				})
			}
		}
	}
}

func TestV4721VerbNumberRule(t *testing.T) {
	assertStrictRefusal(t, "1. The dog is hungry.\n2. Therefore, the dog are hungry. [1]", "term.verb_number", "number verbatim")
}

// Test the conversion below the ambiguity gate too: some invariant nouns
// already trigger collective/distributive ambiguity before clause matching.
func TestV4721VerbNumberReadings(t *testing.T) {
	p := allStrictRules()
	for _, noun := range strings.Fields("fish sheep deer series species aircraft offspring dog") {
		for _, prefix := range []string{"the ", "every ", "some ", "no "} {
			left, right := prefix+noun+" is hungry", prefix+noun+" are hungry"
			if p.equalClauses(left, right) {
				t.Fatalf("equal clauses: %s / %s", left, right)
			}
			a, aw := p.legacyFOLReadings(left)
			b, bw := p.legacyFOLReadings(right)
			if aw != "" || bw != "" || len(a) != 1 || len(b) != 1 {
				continue
			}
			if prefix == "the " || noun != "dog" {
				if folSame(a[0], b[0]) {
					t.Errorf("number lost: %s / %s", left, right)
				}
			}
		}
	}
	for _, noun := range strings.Fields("fish sheep deer series species aircraft offspring") {
		if p.unambiguousNumberHead(noun) {
			t.Errorf("invariant noun has fixed number: %s", noun)
		}
	}
	for _, noun := range []string{"dog", "dogs", "the dog"} {
		if !p.unambiguousNumberHead(noun) {
			t.Errorf("lost number control: %s", noun)
		}
	}
}

func TestV4721PredicateNumber(t *testing.T) {
	if equalTerms("are hungry", "is hungry") {
		t.Fatal("predicate fragment lost number")
	}
	if !equalTerms("am hungry", "is hungry") {
		t.Fatal("singular person control failed")
	}
}
