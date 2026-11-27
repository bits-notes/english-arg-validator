package validation

import (
	"fmt"
	"strings"
	"testing"
)

func TestV4721InstanceTerms(t *testing.T) {
	routes := []struct{ name, text string }{
		{"noncopular", "1. Every dog sleeps.\n2. %s is a dog.\n3. Therefore, %s sleeps. [1,2]"},
		{"relational subject", "1. Every dog greets Alice.\n2. %s is a dog.\n3. Therefore, %s greets Alice. [1,2]"},
		{"relational object", "1. Alice greets every dog.\n2. %s is a dog.\n3. Therefore, Alice greets %s. [1,2]"},
		{"copular", "1. Every dog is an animal.\n2. %s is a dog.\n3. Therefore, %s is an animal. [1,2]"},
		{"negative copular", "1. No cat is a dog.\n2. %s is a dog.\n3. Therefore, %s is not a cat. [1,2]"},
		{"negative relational", "1. No dog greets Alice.\n2. %s is a dog.\n3. Therefore, it is not the case that %s greets Alice. [1,2]"},
		{"nplace", "1. Every student gives every book to Alice.\n2. %s is a student.\n3. Atlas is a book.\n4. Therefore, %s gives Atlas to Alice. [1,2,3]"},
		{"universal MT", "1. Every dog is happy.\n2. It is not the case that %s is happy.\n3. Therefore, it is not the case that %s is a dog. [1,2]"},
		{"scope", "1. Alice greets every dog.\n2. Therefore, every dog is such that Alice greets that dog. [1]"},
		{"relative", "1. Every dog that sleeps is happy.\n2. %s is a dog.\n3. %s sleeps.\n4. Therefore, %s is happy. [1,2,3]"},
		{"identity", "1. %s is identical to Alice.\n2. Alice is happy.\n3. Therefore, %s is happy. [1,2]"},
		{"premise instance", "1. X greets Alice.\n2. Therefore, %s greets Alice. [1]"},
		{"conditional instance", "1. If X sleeps, then X rests.\n2. Therefore, if %s sleeps, then %s rests. [1]"},
		{"schematic MP", "1. If X sleeps, then X rests.\n2. %s sleeps.\n3. Therefore, %s rests. [1,2]"},
		{"FOL", "1. Every x is such that x greets Alice.\n2. Therefore, %s greets Alice. [1]"},
		{"existential", "1. %s is red.\n2. Therefore, something is red. [1]"},
	}
	for _, route := range routes {
		for _, term := range []string{"half", "lots", "the majority", "Leah"} {
			t.Run(route.name+"/"+term, func(t *testing.T) {
				text := route.text
				if route.name == "scope" {
					text = strings.ReplaceAll(text, "Alice", term)
				}
				for strings.Contains(text, "%s") {
					text = strings.Replace(text, "%s", term, 1)
				}
				report, result := checkInferenceGate(text, notesOn)
				if report.Passed != (term == "Leah") {
					t.Fatalf("passed=%v: %s\n%s", report.Passed, fmt.Sprintf("%s: %+v", result.Message, report.Steps), text)
				}
			})
		}
	}
}

// The FOL surface has single-word constants. Exercise the shared matcher
// directly as well, so the multiword refusal cannot pass just on parse failure.
func TestV4721FOLTermGate(t *testing.T) {
	p := allStrictRules()
	names := map[string]bool{"rex": true, "alice": true}
	p.slotNames = &names
	q := fol("every", &folFormula{op: "atom", symbol: "greets", terms: []string{"$x", "alice"}})
	q.symbol = "$x"
	for _, term := range []string{"half", "lots", "the majority", "rex"} {
		instance := &folFormula{op: "atom", symbol: "greets", terms: []string{term, "alice"}}
		if got := p.folRule([]*folFormula{q}, instance); (got != "") != (term == "rex") {
			t.Fatal(fmt.Sprintf("%s: %s", term, got))
		}
	}
}

func TestV4721SharedTermPolicy(t *testing.T) {
	p := allStrictRules()
	names := map[string]bool{"leah": true}
	p.slotNames = &names
	for word := range singularPartitiveWords {
		names[word] = true // Even deliberately planted capitalization cannot rescue it.
		for _, value := range []string{word, "the " + word} {
			if p.admissibleInstanceTerm(value) {
				t.Errorf("admitted %q", value)
			}
		}
	}
	for _, value := range []string{"dogs", "water", "a dog", "the dogs", "the majority", "half", "lots"} {
		if p.admissibleInstanceTerm(value) {
			t.Errorf("admitted %q", value)
		}
	}
	for _, value := range []string{"leah", "the dog", "the old dog"} {
		if !p.admissibleInstanceTerm(value) {
			t.Errorf("refused %q", value)
		}
	}
	if !p.without("slot.value_singular").admissibleInstanceTerm("half") {
		t.Fatal("diagnostic one-rule-off retry is blocked")
	}
}

func TestV4721RelationAuditProbes(t *testing.T) {
	for _, term := range []string{"Half", "Lots", "The majority"} {
		text := fmt.Sprintf("1. Alice greets every dog.\n2. %s is a dog.\n3. Therefore, Alice greets %s. [1,2]", term, strings.ToLower(term))
		assertV461SingularRefusal(t, text)
	}
	text := "1. Alice greets every dog.\n2. Rex is a dog.\n3. Therefore, Alice greets Rex. [1,2]"
	if _, result := CheckEntailmentGate(text); !result.Passed {
		t.Fatal(result.Message)
	}
}

// Exercise secondary matchers directly to isolate their admission boundary
// from earlier grammar/opacity refusals and alternative catalog forms.
func TestV4721SecondaryRoutes(t *testing.T) {
	for _, term := range []string{"half", "lots", "the majority", "leah"} {
		p := allStrictRules()
		names := map[string]bool{"leah": true, "alice": true}
		p.slotNames = &names
		atom := func(name, value string) *folFormula {
			return &folFormula{op: "atom", symbol: "is/" + name, terms: []string{value}}
		}
		dog := atom("dog", "$count")
		eq := &folFormula{op: "equal", terms: []string{"$count", term}}
		description := descriptionDefinition(dog, eq)
		uniqueness := countQ("every", "$count", fol("implies", dog, eq))
		step := func(s string) NumberedArgumentStep { return NumberedArgumentStep{Statement: s} }
		routes := map[string]func() bool{
			"description elimination": func() bool { return p.descriptionRule([]*folFormula{description}, atom("dog", term)) != "" },
			"counting uniqueness": func() bool {
				return p.countingRule([]*folFormula{countDefinition("at most", 1, dog), atom("dog", term)}, uniqueness) != ""
			},
			"relational EE": func() bool {
				return p.relationalEEName(step(term+" is a dog and "+term+" greets Alice"), step("Some dog greets Alice")) != ""
			},
			"relative EE": func() bool {
				return p.relativeEEName(step(term+" is a dog that sleeps and "+term+" is happy"), step("Some dog that sleeps is happy")) != ""
			},
			"schematic EG": func() bool {
				return p.matchSchematicExistentialIntroduction([]NumberedArgumentStep{step(term + " is red")}, step("there is an X such that X is red")).matched
			},
			"restricted EI": func() bool {
				return p.matchExistentialIntroduction([]NumberedArgumentStep{step(term + " is red"), step(term + " is happy")}, step("some red is happy")).matched
			},
		}
		for name, run := range routes {
			t.Run(name+"/"+term, func(t *testing.T) {
				if got := run(); got != (term == "leah") {
					t.Fatalf("matched=%v", got)
				}
			})
		}
	}
}

func TestV4721CatalogVersion(t *testing.T) {
	if EntailmentGateCatalogVersion != "v48.8.1" {
		t.Fatal(EntailmentGateCatalogVersion)
	}
}

func TestV4721ScopedTerms(t *testing.T) {
	for _, term := range []string{"Half", "Lots", "the majority", "Leah"} {
		for name, pattern := range map[string]string{
			"readable UG": "1. Every dog is red.\n| 2. Let TERM be an arbitrary dog.\n| 3. Therefore, TERM is red. [1,2]\n4. Therefore, every dog is red. [2-3]",
			"FOL UG":      "1. Every x is such that x is red.\n| 2. Let TERM be arbitrary.\n| 3. Therefore, TERM is red. [1]\n4. Therefore, every x is such that x is red. [2-3]",
		} {
			t.Run(name+"/"+term, func(t *testing.T) {
				text := strings.ReplaceAll(pattern, "TERM", term)
				_, result := CheckEntailmentGate(text)
				if result.Passed != (term == "Leah") {
					t.Fatalf("passed=%v: %s", result.Passed, result.Message)
				}
			})
		}
	}
}

// Legacy instance routes do not require schematic name evidence.
func TestV4721EvidenceCompatibility(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		pass       bool
	}{
		{"unevidenced Rex", "1. Every dog is happy.\n2. Rex is a dog.\n3. Therefore, Rex is happy. [1,2]", true},
		{"declared Rex", "Names: Rex\n1. Every dog is happy.\n2. Rex is a dog.\n3. Therefore, Rex is happy. [1,2]", true},
		{"lowercase FOL constant", "1. Every x is such that x is red.\n2. Therefore, alice is red. [1]", true},
		{"evidenced FOL constant", "1. Every x is such that x is red.\n2. Therefore, Alice is red. [1]", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, result := CheckEntailmentGate(tc.text)
			if result.Passed != tc.pass {
				t.Fatalf("passed=%v: %s", result.Passed, result.Message)
			}
		})
	}
}

func TestV4721ValueClassWithoutNameEvidence(t *testing.T) {
	p := allStrictRules()
	for _, name := range []string{"Rex", "Acme", "Robin", "a", "b", "alice"} {
		if !p.admissibleInstanceTerm(name) {
			t.Errorf("instance requires name evidence: %s", name)
		}
		if p.singularOnlyValue(name) {
			t.Errorf("full schematic check lost name evidence: %s", name)
		}
	}
	for _, value := range []string{"42", "42 dogs", "some dogs", "a dog", "an officer", "dogs", "water", "the dogs"} {
		if p.admissibleInstanceTerm(value) {
			t.Errorf("admitted non-individual value: %s", value)
		}
	}
}
