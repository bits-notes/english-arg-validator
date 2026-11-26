package validation

import (
	"fmt"
	"strings"
	"testing"
)

func TestV4797CContainers(t *testing.T) {
	for _, head := range strings.Fields("desk drawer pocket box bag cupboard shelf table car closet wardrobe basket suitcase envelope jar bottle bucket crate chest") {
		p := allStrictRules()
		if !p.v4796PlaceTimeObject([]string{"the", head}) || !p.v4797CopularPlaceTimeObject([]string{"the", head}) {
			t.Error(head)
		}
		text := fmt.Sprintf("1. Every student is such that that student is happy in the %s.\n2. Alice is a student.\n3. Alice is happy in the %s. [1,2]", head, head)
		_, v := CheckEntailmentGate(text)
		if !v.Passed {
			t.Errorf("%s: %s", head, v.Message)
		}
	}
	_, v := CheckEntailmentGate("1. Either the key is in the desk or the key is in the drawer.\n2. It is not the case that the key is in the desk.\n3. Therefore, the key is in the drawer. [1,2]")
	if !v.Passed {
		t.Fatal(v.Message)
	}
	if allStrictRules().v4796PlaceTimeObject([]string{"the", "coat", "pocket"}) {
		t.Fatal("coat pocket admitted")
	}
}
