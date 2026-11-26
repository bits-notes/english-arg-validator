package validation

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestV4791ByAgentFences(t *testing.T) {
	raw, err := os.ReadFile("testdata/v4791_fences.json")
	if err != nil {
		t.Fatal(err)
	}
	var fences []struct {
		Number          int
		Text            string
		Valid, Modifier bool
	}
	if err := json.Unmarshal(raw, &fences); err != nil {
		t.Fatal(err)
	}
	for _, f := range fences {
		r, v := CheckEntailmentGate(f.Text)
		if v.Passed != f.Valid {
			t.Errorf("fence %d: %s", f.Number, v.Message)
		}
		if f.Modifier && !strings.Contains(strings.Join(docRules(r), " "), "amb.every_trailing_modifier") {
			t.Errorf("fence %d: missing modifier refusal", f.Number)
		}
		for _, s := range r.Steps {
			if s.Refusal != nil && s.Refusal.Rule == "amb.every_trailing_modifier" && s.Refusal.Hint != v479ModifierHint {
				t.Errorf("fence %d: changed hint", f.Number)
			}
		}
	}
}

func TestV4791ByAgentShapes(t *testing.T) {
	p := allStrictRules()
	// Gate evaluation supplies case/declaration evidence before normalization.
	names := map[string]bool{"bob": true, "possessive:bob": true}
	p.slotNames = &names
	for _, agent := range []string{"the mayor", "a teacher", "every teacher", "the teachers", "bob's mother", "two teachers", "2 teachers", "me", "you", "him", "her", "it", "us", "them", "bob"} {
		if !p.v479BarePredicate("Every student was praised by " + agent) {
			t.Errorf("refused agent %s", agent)
		}
	}
	for _, agent := range strings.Fields("mistake accident default chance design hand force law nature heart car email 2030 noon midnight then now monday december spring christmas") {
		if p.v479BarePredicate("Every student was praised by " + agent) {
			t.Errorf("accepted non-agent %s", agent)
		}
	}
	for _, agent := range []string{"and large", "far", "all means", "no means", "new year", "the mayor in the main", "the way"} {
		if p.v479BarePredicate("Every student was praised by " + agent) {
			t.Errorf("accepted non-agent %s", agent)
		}
	}
	names = map[string]bool{"zorb": true, "monday": true, "christmas": true}
	p.slotNames = &names
	if !p.v479BarePredicate("Every student was praised by zorb") {
		t.Error("declared name refused")
	}
	for _, agent := range []string{"monday", "christmas"} {
		if p.v479BarePredicate("Every student was praised by " + agent) {
			t.Errorf("name evidence bypassed calendar exclusion: %s", agent)
		}
	}
}

func TestV4791ByAgentHeadExclusion(t *testing.T) {
	p := allStrictRules()
	// Exercise the head check itself, independently of NP lexical admission.
	for _, np := range []string{"the deadline", "the end of the day", "the hour", "the dozen", "the book", "the end of the week", "the way", "the long winter", "the books", "the centuries", "the rules", "the numbers", "the means", "the close of the meeting"} {
		words := strings.Fields(np)
		if !p.v479AgentHeadExcluded(words) {
			t.Errorf("head exclusion missed %s", np)
		}
		if p.v479ByAgent(words, 0) {
			t.Errorf("accepted excluded agent %s", np)
		}
	}
	for _, np := range []string{"the mayor", "the friend of the mayor", "the friend of the book", "the book club"} {
		if p.v479AgentHeadExcluded(strings.Fields(np)) {
			t.Errorf("excluded non-head in %s", np)
		}
	}
	// A proper-name agent remains shape (b), not a determiner-led head.
	names := map[string]bool{"chance": true}
	p.slotNames = &names
	if !p.v479ByAgent([]string{"chance"}, 0) {
		t.Error("shape (b) changed")
	}
}
