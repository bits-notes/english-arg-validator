package validation

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Inspect existing test literals and every saved release fence, so adding a
// refused identity predicate to either also exercises all property guards.
func TestV4796IdentityPropertyParity(t *testing.T) {
	p := allStrictRules()
	predicates := map[string]bool{}
	collect := func(text string) {
		for _, line := range strings.Split(text, "\n") {
			line = regexp.MustCompile(`^[|\s]*[0-9]+\.\s*(?:Therefore,\s*)?`).ReplaceAllString(line, "")
			if i := strings.Index(line, " ["); i >= 0 {
				line = line[:i]
			}
			line = strings.TrimSuffix(line, ".")
			for _, pair := range p.groundInstanceCandidates(line) {
				predicates[pair.right] = true
			}
			for _, pair := range propertyPossessions(line) {
				predicates[pair.right] = true
			}
		}
	}
	files, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		f, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				s, err := strconv.Unquote(lit.Value)
				if err == nil {
					collect(s)
				}
			}
			return true
		})
	}
	raw, err := os.ReadFile("testdata/v4796_fences.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct{ Text string }
	if err = json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		collect(row.Text)
	}
	for _, pred := range []string{"can fly", "wrote a book", "popular", "familiar", "admired", "esteemed", "respected", "recommended"} {
		predicates[pred] = true
	}
	checked := 0
	for pred := range predicates {
		if !propertyPredicate(pred) || extensionalIdentityContext("Carol is "+pred, "Carol") {
			continue
		}
		checked++
		for _, form := range []string{"property abstraction", "property instantiation", "property concretion", "indiscernibility of identicals"} {
			c := NumberedArgumentStep{Number: 2, Statement: "Alice has every property that Carol has", Citations: []int{1}}
			steps := map[int]NumberedArgumentStep{1: {Number: 1, Statement: "Carol has the property of being " + pred}}
			if why := p.v4792OpaquePropertyFailure(c, steps, form); why == "" {
				t.Errorf("%s permits identity-refused predicate %q", form, pred)
			}
		}
	}
	if checked < 100 {
		t.Fatalf("predicate extraction unexpectedly small: %d", checked)
	}
	t.Logf("checked %d identity-refused predicates on four property routes", checked)
}

func TestV4796PropertyEntryPoints(t *testing.T) {
	for _, pred := range []string{"admired", "popular", "familiar", "esteemed", "respected", "recommended", "taller than Bob", "happy in the garden"} {
		for _, text := range []string{
			"1. Carol is " + pred + ".\n2. Therefore, Carol has the property of being " + pred + ". [1]",
			"1. Carol has the property of being " + pred + ".\n2. Therefore, Carol is " + pred + ". [1]",
			"1. Alice has every property that Carol has.\n2. Carol has the property of being " + pred + ".\n3. Therefore, Alice has the property of being " + pred + ". [1,2]",
		} {
			if _, v := CheckEntailmentGate(text); v.Passed {
				t.Errorf("property bypass: %s", text)
			}
		}
	}
	for _, pred := range []string{"admired", "esteemed", "recommended"} {
		text := "1. Every student was " + pred + " by the mayor.\n2. Alice is a student.\n3. Therefore, Alice was " + pred + " by the mayor. [1,2]"
		if _, v := CheckEntailmentGate(text); !v.Passed {
			t.Errorf("passive UI %s: %s", pred, v.Message)
		}
	}
}

// A strict note promises that removing that guard alone certifies the step.
// These existing examples now have two independent guards. Assert both the
// absent note and the exact joint counterfactual, rather than skipping them.
func v4796AssertJointIdentityNote(t *testing.T, text, id string, found bool) bool {
	t.Helper()
	other := ""
	switch id {
	case "identity.extensional_context":
		other = "term.opaque_property"
	case "term.opaque_property", "term.identity_unreviewed_word":
		other = "identity.extensional_context"
	default:
		return false
	}
	if found {
		t.Errorf("%s must not claim a single-guard recovery", id)
	}
	for _, removed := range []string{id, other} {
		if _, v := allStrictRules().without(removed).CheckEntailmentGate(text); v.Passed {
			t.Errorf("removing only %s unexpectedly recovered %s", removed, id)
		}
	}
	if _, v := allStrictRules().without(id).without(other).CheckEntailmentGate(text); !v.Passed {
		t.Errorf("joint %s + %s removal did not recover: %s", id, other, v.Message)
	}
	return true
}
