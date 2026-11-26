package validation

import (
	"fmt"
	"strings"
	"testing"
)

func TestV4797CPlaceArticles(t *testing.T) {
	p := allStrictRules()
	for _, name := range []string{"Nile", "Atlantic", "Alps", "Sahara", "France", "Paris"} {
		for _, article := range []string{"", "the "} {
			obj := strings.Fields(strings.ToLower(article + name))
			if !p.v4796PlaceTimeObject(obj) {
				t.Errorf("place: %s%s", article, name)
			}
			physical := name != "France" && name != "Paris"
			if p.v4797CopularPlaceTimeObject(obj) != physical {
				t.Errorf("physical: %s%s", article, name)
			}
			text := fmt.Sprintf("1. Every student is such that that student is happy in %s%s.\n2. Alice is a student.\n3. Alice is happy in %s%s. [1,2]", article, name, article, name)
			_, v := CheckEntailmentGate(text)
			if v.Passed != physical {
				t.Errorf("%s%s: %s", article, name, v.Message)
			}
		}
	}
	for _, s := range []string{"the Hamlet", "the old Nile", "the Nile of Hamlet"} {
		if p.v4796PlaceTimeObject(strings.Fields(strings.ToLower(s))) {
			t.Error(s)
		}
	}
}
