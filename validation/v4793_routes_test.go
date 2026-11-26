package validation

import (
	"strings"
	"testing"
)

func TestV4793ReviewedRoutes(t *testing.T) {
	for _, tc := range []struct {
		name, text, rule string
		valid            bool
	}{
		{"unknown abstraction", "1. Carol is zorbaceous.\n2. Therefore, Carol has the property of being zorbaceous. [1]", "term.identity_unreviewed_word", false},
		{"unknown concretion", "1. Carol has the property of being zorbaceous.\n2. Therefore, Carol is zorbaceous. [1]", "term.identity_unreviewed_word", false},
		{"unknown instantiation", "1. Socrates has every property that Plato has.\n2. Plato has the property of being zorbaceous.\n3. Therefore, Socrates has the property of being zorbaceous. [1,2]", "term.identity_unreviewed_word", false},
		{"unknown identity", "1. Alice is identical to Carol.\n2. Carol is zorbaceous.\n3. Therefore, Alice is zorbaceous. [1,2]", "term.identity_unreviewed_word", false},
		{"opaque identity", "1. Alice is identical to Carol.\n2. Carol is mentioned.\n3. Therefore, Alice is mentioned. [1,2]", "term.opaque_property", false},
		{"unknown description", "1. The winner is Carol.\n2. The winner is zorbaceous.\n3. Therefore, Carol is zorbaceous. [1,2]", "term.identity_unreviewed_word", false},
		{"declared abstraction", "Adjectives: zorbaceous\n1. Carol is zorbaceous.\n2. Therefore, Carol has the property of being zorbaceous. [1]", "term.identity_unreviewed_word", false},
		{"whole explicit schema", "Names: Carol\n1. X is believed to be a spy.\n2. Therefore, Carol is believed to be a spy. [1]", "", true},
		{"feared pending", "1. Every student was feared by the mayor.\n2. Alice is a student.\n3. Therefore, Alice was feared by the mayor. [1,2]", "", true},
		{"long run", "1. Every student is in the long run.\n2. Alice is a student.\n3. Therefore, Alice is in the long run. [1,2]", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, v := CheckEntailmentGate(tc.text)
			if v.Passed != tc.valid || tc.rule != "" && !strings.Contains(strings.Join(docRules(r), " "), tc.rule) {
				t.Fatalf("%s / %v", v.Message, docRules(r))
			}
		})
	}
}

func TestV4793AllPropertyCertificates(t *testing.T) {
	p := allStrictRules()
	for _, form := range []string{"property abstraction", "property concretion", "property instantiation", "property existential", "shared property", "indiscernibility of identicals", "property generalization", "property instantiation (arbitrary property)", "distinguishing property", "distinguishing property nonidentity", "distinguishing property non-inclusion"} {
		for _, word := range []string{"zorbaceous", "mentioned", "rumored", "famous", "wise"} {
			c := NumberedArgumentStep{Number: 3, Statement: "Alice has every property that Carol has", Ranges: [][2]int{{1, 2}}}
			steps := map[int]NumberedArgumentStep{1: {Number: 1, Statement: "Carol has the property of being " + word}}
			why := p.v4792OpaquePropertyFailure(c, steps, form)
			rule := "term.opaque_property"
			if word == "zorbaceous" {
				rule = "term.identity_unreviewed_word"
			}
			if word == "wise" {
				if why != "" {
					t.Error(why)
				}
			} else if !strings.Contains(why, rule) {
				t.Errorf("%s/%s: %s", form, word, why)
			}
		}
	}
}

func TestV4793SharedTag(t *testing.T) {
	for word := range v4793IntensionalWords {
		if !opaqueContextWords.MatchString(word) || !v4793IntensionalRE.MatchString(word) {
			t.Errorf("missing shared tag %s", word)
		}
	}
	for _, phrase := range []string{"looked for", "looking for", "searching for", "on Carol's mind", "in Carol's thoughts", "the person Carol takes to be a spy"} {
		if ok, _ := transparentContext(phrase); ok {
			t.Errorf("transparent %q", phrase)
		}
	}
}

func TestV4793QuantityAndSourceScopes(t *testing.T) {
	p := allStrictRules()
	for _, q := range []string{"exactly two", "just two", "only two", "a single", "2", "two", "every", "all", "each", "some", "most", "many", "few", "several", "no", "at least two", "at most two"} {
		for _, vp := range []string{"sleeps at ", "is at "} {
			if p.v4792ScaffoldPredicate(strings.Fields(vp + q + " tables")) {
				t.Errorf("quantity accepted: %s%s", vp, q)
			}
		}
	}
	for _, pred := range []string{"is in the opinion of the mayor", "is in the view of the mayor", "is according to the mayor", "is in Bob's eyes"} {
		if p.v479BarePredicate("Every student " + pred) {
			t.Errorf("source accepted: %s", pred)
		}
	}
}

func TestV4793DescartesOpaque(t *testing.T) {
	for _, raw := range []string{v20Descartes, strings.TrimPrefix(v20Descartes, "Adjectives: doubtable\n")} {
		assertStrictRefusal(t, raw, "term.opaque_property", "Drop the property step")
	}
}

func TestV4793PartialCoreferenceAndDeclaredCompound(t *testing.T) {
	p := allStrictRules()
	steps := map[int]NumberedArgumentStep{
		1: {Number: 1, Statement: "Alice is identical to Carol"},
		2: {Number: 2, Statement: "Alice is zorbaceous and Alice is wise"},
	}
	c := NumberedArgumentStep{Number: 3, Statement: "Carol is zorbaceous and Alice is wise", Citations: []int{1, 2}}
	if why := p.v4793CoreferenceFailure(c, steps, "FOL identity substitution"); !strings.Contains(why, "term.identity_unreviewed_word") {
		t.Fatal(why)
	}
	r, v := CheckEntailmentGate("Adjectives: zorb-aceous\n1. Carol is zorb-aceous.\n2. Therefore, Carol has the property of being zorb-aceous. [1]")
	if v.Passed || !strings.Contains(strings.Join(docRules(r), " "), "term.identity_unreviewed_word") {
		t.Fatalf("%s / %v", v.Message, docRules(r))
	}
}
