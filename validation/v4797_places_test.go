package validation

import (
	lex "github.com/bits-notes/english-arg-validator/validation/lexicon"
	"strings"
	"testing"
)

func TestV4797PlaceShape(t *testing.T) {
	p := allStrictRules()
	for _, object := range []string{"the room", "the world", "the country", "paris", "france", "new york", "atlantic ocean", "alps", "monday", "2020", "noon"} {
		if !p.v4796PlaceTimeObject(strings.Fields(object)) {
			t.Errorf("refused %s", object)
		}
	}
	for modifier := range v4797PlaceModifiers {
		if !p.v4796PlaceTimeObject([]string{"the", modifier, "garden"}) {
			t.Errorf("modifier %s", modifier)
		}
	}
	for _, object := range []string{"the old big room", "my room", "alice's room", "the virtual world", "the game world", "the game room", "the world of hamlet", "the room which is big", "the room, a garden", "the house", "the church", "the court", "the office", "the state", "the parliament", "the chamber", "the congregation", "the party", "hamlet", "congress", "paris of hamlet", "monday of fiction"} {
		if p.v4796PlaceTimeObject(strings.Fields(object)) {
			t.Errorf("admitted %s", object)
		}
	}
	if lex.IsPlace("Hamlet") || lex.IsPlace("Congress") {
		t.Fatal("fiction/institution in gazetteer")
	}
	p.vocabulary = &Vocabulary{Names: []string{"Hamlet"}}
	if p.v4796PlaceTimeObject([]string{"hamlet"}) {
		t.Fatal("Names granted place status")
	}
	p.vocabulary = &Vocabulary{Places: []string{"Hamlet"}}
	if !p.v4796PlaceTimeObject([]string{"hamlet"}) {
		t.Fatal("Places did not grant place status")
	}
}

func TestV4797PlacesDeclaration(t *testing.T) {
	for _, name := range []string{"Avonlea", "New Avonlea", "Avonlea-Hill"} {
		text := "Places: " + name + "\n1. Every student is such that that student sleeps in " + name + ".\n2. Alice is a student.\n3. Alice sleeps in " + name + ". [1,2]"
		_, r := CheckEntailmentGate(text)
		if !r.Passed {
			t.Errorf("%s: %s", name, r.Message)
		}
		_, r = CheckEntailmentGate("Places: " + name + "\n1. Every student is happy.\n2. " + name + " is a student.\n3. " + name + " is happy. [1,2]")
		if !r.Passed {
			t.Errorf("singular constant %s: %s", name, r.Message)
		}
	}
	emitted, r := EmitDeclarationHeader("Places: Avonlea\n1. Alice sleeps.", Vocabulary{Places: []string{"Riverton"}})
	if !r.Passed || !strings.Contains(emitted, "Places: Riverton, Avonlea") {
		t.Fatalf("%s: %s", emitted, r.Message)
	}
	for _, word := range []string{"may", "ńever", "Robots"} {
		_, _, _, r := ParseDeclarations("Places: "+word+"\n1. Alice sleeps.", Vocabulary{})
		if r.Passed {
			t.Errorf("unsafe declaration %s", word)
		}
	}
}

func TestV4797CoordinationScope(t *testing.T) {
	p := allStrictRules()
	for _, text := range []string{"Alice is rich or Bob is poor in Hamlet", "(Alice is rich or Bob is poor) on paper", "(Alice is rich) or (Bob is poor) in Hamlet"} {
		if !p.v4797CoordinationPPRefused(text) {
			t.Errorf("missed %s", text)
		}
	}
	for _, text := range []string{"Alice is rich or Bob is poor in the room", "Alice is rich or Bob is poor in Zürich", "Alice is rich or (Bob is poor in Hamlet)", "Alice is rich if and only if Bob is poor in Hamlet"} {
		if p.v4797CoordinationPPRefused(text) {
			t.Errorf("mis-scoped %s", text)
		}
	}
}
