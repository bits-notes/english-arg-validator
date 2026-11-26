package validation

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestV4794R12Fences(t *testing.T) {
	raw, err := os.ReadFile("testdata/v4794_r12_fences.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Source, Text, Rule string
		Number             int
		Valid              bool
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	for _, tc := range rows {
		t.Run(fmt.Sprintf("%s/%03d", tc.Source, tc.Number), func(t *testing.T) {
			r, v := CheckEntailmentGate(tc.Text)
			if v.Passed != tc.Valid || tc.Rule != "" && !strings.Contains(strings.Join(docRules(r), " "), tc.Rule) {
				t.Fatalf("want valid=%v rule=%s: %s / %v", tc.Valid, tc.Rule, v.Message, docRules(r))
			}
		})
	}
}

func TestV4794R12Registers(t *testing.T) {
	p := allStrictRules()
	names := map[string]bool{"bob": true}
	p.slotNames = &names
	for _, word := range []string{"pursued", "coveted", "craved", "celebrity", "celebrities", "legend", "legends", "secret", "secrets", "mystery", "mysteries", "icon", "icons", "star", "stars", "myth", "myths", "enigma", "enigmas", "household name", "household names"} {
		if !v4793IntensionalRE.MatchString(word) {
			t.Errorf("missing shared tag %s", word)
		}
	}
	for _, tail := range []string{"quickly", "slowly", "quietly", "loudly", "early", "late", "well", "badly", "alone", "together", "daily", "weekly", "in the garden", "on monday"} {
		if !p.v4792ScaffoldPredicate(strings.Fields("sleeps " + tail)) {
			t.Errorf("refused tail %s", tail)
		}
	}
	for _, tail := range []string{"near bob", "officially", "legally", "nominally", "technically", "theoretically", "essentially", "practically", "monthly", "on paper", "in name", "at heart", "in spirit", "in principle", "in theory", "in practice", "in effect", "at a couple of places", "at a pair of places", "at a few places", "at a number of places", "at a handful of places", "at dozens of places"} {
		if p.v4792ScaffoldPredicate(strings.Fields("sleeps " + tail)) {
			t.Errorf("accepted tail %s", tail)
		}
	}
	for _, head := range strings.Fields("majority minority handful dozen score hundreds thousands lot bunch number testimony voice word evidence election vote means") {
		if p.v479ByAgent(strings.Fields("the "+head), 0) || !p.v479AgentHeadExcluded(strings.Fields("the "+head)) {
			t.Errorf("accepted by-agent head %s", head)
		}
	}
	for _, pred := range []string{"is on the surface", "is in the abstract", "is in the story", "is on occasion", "is in the long run", "is in the garden"} {
		if !p.v479BarePredicate("Every student " + pred) {
			t.Errorf("refused ruled literal %s", pred)
		}
	}
	for _, head := range []string{"opinion", "judgment", "estimation", "view", "eyes", "impression", "illusion", "average case", "assumption", "authority", "perspective", "standpoint", "point of view", "account"} {
		for _, pred := range []string{"is in the " + head, "is a genius in the " + head, "is in Bob's " + head} {
			if p.v479BarePredicate("Every student " + pred) {
				t.Errorf("accepted frame %s", pred)
			}
		}
	}
}

func TestV4794NarrowRestrictors(t *testing.T) {
	for _, subject := range []string{"Every friend of the mayor", "Each friend of the mayor", "All friends of Bob"} {
		class := "friend of the mayor"
		copula := "is"
		if strings.HasPrefix(subject, "All ") {
			class = "friend of Bob"
			copula = "are"
		}
		_, v := CheckEntailmentGate("1. " + subject + " " + copula + " happy.\n2. Alice is a " + class + ".\n3. Therefore, Alice is happy. [1,2]")
		if !v.Passed {
			t.Errorf("%s: %s", subject, v.Message)
		}
	}
}

func TestV4794RestrictorBoundaries(t *testing.T) {
	for _, subject := range []string{"Every friend of a teacher", "Every friend of teachers", "Every friend of every teacher", "Every friend of the mayor from Paris", "Every rival of the celebrity"} {
		class := strings.TrimPrefix(subject, "Every ")
		r, v := CheckEntailmentGate("1. " + subject + " is happy.\n2. Alice is a " + class + ".\n3. Therefore, Alice is happy. [1,2]")
		if v.Passed {
			t.Errorf("accepted %s", subject)
		}
		if subject != "Every friend of every teacher" && !strings.Contains(strings.Join(docRules(r), " "), "amb.restrictor_pp") {
			t.Errorf("missing restrictor diagnostic: %s / %v", subject, docRules(r))
		}
	}
	// The loosening must not erase genuine quantifier-negation ambiguity.
	r, v := CheckEntailmentGate("1. Every friend of the mayor is not happy.\n2. Alice is a friend of the mayor.\n3. Therefore, Alice is not happy. [1,2]")
	if v.Passed || !strings.Contains(strings.Join(docRules(r), " "), "amb.quantifier-negation") {
		t.Errorf("lost quantifier-negation refusal: %s / %v", v.Message, docRules(r))
	}
}

func TestV4794RestrictorKeepsTightenings(t *testing.T) {
	for _, pred := range []string{"was pursued by the mayor", "was kicked by the mayor", "was praised by the majority", "is in Bob's opinion", "is a genius in the eyes of the mayor"} {
		r, v := CheckEntailmentGate("1. Every friend of the mayor " + pred + ".\n2. Alice is a friend of the mayor.\n3. Therefore, Alice " + pred + ". [1,2]")
		if v.Passed {
			t.Errorf("restrictor bypassed tightening: %s", pred)
		}
		if strings.Contains(pred, "pursued") || strings.Contains(pred, "kicked") {
			if !strings.Contains(strings.Join(docRules(r), " "), "term.opaque_property") {
				t.Errorf("missing passive refusal: %s / %v", pred, docRules(r))
			}
		}
	}
}

func TestV4794RestrictorPreservesPredicateGrouping(t *testing.T) {
	for _, s := range []string{"Each friend of the mayor is (happy or rich) and poor", "All friends of Bob are (happy or rich) and poor"} {
		candidates := universalCandidates(s)
		if len(candidates) != 1 || candidates[0].right != "(happy or rich) and poor" {
			t.Errorf("predicate grouping changed: %s / %+v", s, candidates)
		}
	}
}
