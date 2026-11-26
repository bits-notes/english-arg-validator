package validation

import (
	"strings"
	"testing"
)

func TestV4797DeclarationCollisions(t *testing.T) {
	for _, header := range []string{"Names", "Places"} {
		for _, names := range []string{"Alice, ALICE", "Zoe, Zoë", "Zoë, Zoe", "Straße, Strasse", "New Avonlea, NEW AVONLEA"} {
			_, _, _, r := ParseDeclarations(header+": "+names+"\n1. Alice is happy.", Vocabulary{})
			if r.Passed || r.Details["rule"] != "decl.constant_collision" {
				t.Errorf("%s %s: %+v", header, names, r)
			}
		}
	}
	for _, extra := range []Vocabulary{{Names: []string{"ALICE"}}, {Places: []string{"ALICE"}}} {
		_, _, _, r := ParseDeclarations("Names: Alice\n1. Alice is happy.", extra)
		if r.Passed || r.Details["rule"] != "decl.constant_collision" {
			t.Fatal(r)
		}
	}
	for _, header := range []string{"Names: Alice, Schmingus", "Places: Avonlea, Riverton", "Names: Zoë"} {
		_, _, _, r := ParseDeclarations(header+"\n1. Alice is happy.", Vocabulary{})
		if !r.Passed {
			t.Errorf("distinct or identical declarations: %s: %s", header, r.Message)
		}
	}
	_, _, _, collision := ParseDeclarations("Names: Alice\nPlaces: Alice\n1. Alice is happy.", Vocabulary{})
	if collision.Passed || collision.Details["rule"] != "decl.name_place_collision" {
		t.Fatalf("cross-category declaration must be refused: %+v", collision)
	}
	// Identical repeated declarations remain an idempotent header/flag union;
	// the collision guard prevents distinct spellings from denoting one token.
	emitted, r := EmitDeclarationHeader("Names: Alice\n1. Alice is happy.", Vocabulary{Names: []string{"Alice"}})
	if !r.Passed || strings.Count(emitted, "Names: Alice") != 1 {
		t.Fatalf("%s: %s", emitted, r.Message)
	}
}
