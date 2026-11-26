package validation

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestV4791RelativeRestrictor(t *testing.T) {
	raw, err := os.ReadFile("testdata/v4791_relative_restrictor.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, Text, Rule string
		Valid            bool
	}
	if err = json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			r, v := CheckEntailmentGate(tc.Text)
			if v.Passed != tc.Valid || tc.Rule != "" && !strings.Contains(strings.Join(docRules(r), " "), tc.Rule) {
				t.Fatalf("%s; rules=%v", v.Message, docRules(r))
			}
		})
	}
}

func TestV4791RelativeRestrictorBodies(t *testing.T) {
	p := allStrictRules()
	for _, quant := range []string{"Every", "Each", "All"} {
		for _, tc := range []struct {
			rest    string
			refused bool
		}{
			{"student who reads a book is happy", true},
			{"student that reads some book is happy", true},
			{"student which reads book is happy", true},
			{"situation in which Alice sees a child is happy", true},
			{"person with whom Alice reads a book is happy", true},
			{"student who reads the book is happy", false},
			{"student who (reads a book) is happy", false},
			{"situation in which (Alice sees a child) is happy", false},
		} {
			if got := p.v479RelativeRestrictorIndefinite(quant + " " + tc.rest); got != tc.refused {
				t.Errorf("%s %s: got %v", quant, tc.rest, got)
			}
		}
	}
}
