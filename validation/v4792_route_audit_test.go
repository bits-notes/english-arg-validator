package validation

import (
	"strings"
	"testing"
)

func TestV4792RouteAudit(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		valid      bool
	}{
		{"identity attitude", "1. Alice is identical to Carol.\n2. Carol is believed to be a spy.\n3. Therefore, Alice is believed to be a spy. [1,2]", false},
		{"identity modal description", "1. Alice is identical to the winner.\n2. Alice is necessarily happy.\n3. Therefore, the winner is necessarily happy. [1,2]", false},
		{"description attitude", "1. The winner is Carol.\n2. The winner is believed to be a spy.\n3. Therefore, Carol is believed to be a spy. [1,2]", false},
		{"description sought", "1. The winner is Carol.\n2. The winner is sought.\n3. Therefore, Carol is sought. [1,2]", false},
		{"Leibniz structural that", "1. Alice is identical to Carol.\n2. Therefore, Alice has every property that Carol has. [1]", true},
		{"schematic explicit conditional", "Names: Carol\n1. If X is believed to be a spy, then X is happy.\n2. Carol is believed to be a spy.\n3. Therefore, Carol is happy. [1,2]", true},
		{"description extra regex", "1. The winner is Carol.\n2. The winner is looking for a spy.\n3. Therefore, Carol is looking for a spy. [1,2]", false},
		{"schematic whole premise", "Names: Carol\n1. X is believed to be a spy.\n2. Therefore, Carol is believed to be a spy. [1]", true},
		{"schematic co-reference without schema", "1. X is identical to Y.\n2. Y is believed to be a spy.\n3. Therefore, X is believed to be a spy. [1,2]", false},
		{"shared opaque property", "1. Alice has the property of being sought.\n2. Carol has the property of being sought.\n3. Therefore, Alice shares some property with Carol. [1,2]", false},
		{"distinguishing opaque property", "1. Alice has the property of being sought.\n2. It is not the case that Carol has the property of being sought.\n3. Therefore, Alice has some property that Carol lacks. [1,2]", false},
		{"extra regex phrase", "1. Carol is looking for a spy.\n2. Therefore, Carol has the property of being looking for a spy. [1]", false},
		{"opaque subject transparent predicate", "1. The claim that the store is nearby is false.\n2. Therefore, The claim that the store is nearby has the property of being false. [1]", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, v := CheckEntailmentGate(tc.text)
			if v.Passed != tc.valid {
				t.Fatalf("want valid=%v: %s / %v", tc.valid, v.Message, docRules(r))
			}
			if strings.Contains(tc.name, "opaque property") || tc.name == "extra regex phrase" {
				if !strings.Contains(strings.Join(docRules(r), " "), "term.opaque_property") {
					t.Errorf("missing opacity refusal: %v", docRules(r))
				}
			}
		})
	}
}

func TestV4792ByHeads(t *testing.T) {
	p := allStrictRules()
	for _, head := range strings.Fields("report account accounts standard standards measure definition rule rules law estimate estimates view lights token method means way process procedure route mail phone email letter train car bus plane river door sea fire window road lake shore wall gate side") {
		for _, det := range []string{"the", "this", "that", "these", "those", "a", "an", "his"} {
			if p.v479ByAgent([]string{det, head}, 0) {
				t.Errorf("accepted %s %s", det, head)
			}
		}
	}
	for _, np := range []string{"the same teacher", "the same mayor", "the same teachers"} {
		if p.v479ByAgent(strings.Fields(np), 0) {
			t.Error(np)
		}
	}
}
