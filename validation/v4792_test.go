package validation

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestV4792Fences(t *testing.T) {
	raw, err := os.ReadFile("testdata/v4792_fences.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Number     int
		Text, Rule string
		Valid      bool
	}
	if err = json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	for _, tc := range rows {
		r, v := CheckEntailmentGate(tc.Text)
		if v.Passed != tc.Valid || tc.Rule != "" && !strings.Contains(strings.Join(docRules(r), " "), tc.Rule) {
			t.Errorf("fence %d: %s / %v", tc.Number, v.Message, docRules(r))
		}
	}
}

func TestV4792PropertyRouteGuard(t *testing.T) {
	p := allStrictRules()
	for _, form := range []string{"property abstraction", "property concretion", "property instantiation", "property existential", "shared property", "indiscernibility of identicals", "property generalization", "property instantiation (arbitrary property)", "distinguishing property", "distinguishing property nonidentity", "distinguishing property non-inclusion"} {
		for _, pred := range []string{"believed to be a spy", "sought", "known to be a spy", "expected to win", "necessarily happy", "named Bob", "looking for a spy", "searching for a spy", "happy", "a spy"} {
			s := NumberedArgumentStep{Number: 1, Statement: "Carol has the property of being " + pred}
			c := NumberedArgumentStep{Number: 2, Statement: "Alice has every property that Carol has", Citations: []int{1}}
			safe, _ := transparentContext("is " + pred)
			got := p.v4792OpaquePropertyFailure(c, map[int]NumberedArgumentStep{1: s}, form)
			if (got != "") == safe {
				t.Errorf("%s / %s: %s", form, pred, got)
			}
		}
	}
	c := NumberedArgumentStep{Number: 2, Statement: "Alice has every property that Carol has", Citations: []int{1}}
	if why := p.v4792OpaquePropertyFailure(c, map[int]NumberedArgumentStep{1: {Number: 1, Statement: "Alice is identical to Carol"}}, "indiscernibility of identicals"); why != "" {
		t.Fatal(why)
	}
}
