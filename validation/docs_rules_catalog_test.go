package validation

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Explicit coverage exceptions for pre-step errors, replaced diagnostics, and
// defensive rules masked by the default grammar. Each entry needs a reason.
var docsRuleExceptions = map[string]string{
	// Legacy diagnostic fallbacks, replaced before structured output or caught by syntax.
	"scope":                                "Scope validation fails during syntax checking, before a structured gate refusal is attached.",
	"clause matching":                      "verb_number.go's fallback is replaced by the term.verb_number strict refusal.",
	"schematic instantiation of a premise": "The only literal fallback emission in instance capture supplies instance.capture explicitly.",
	// Earlier default guards own these refusals; toggling rules/notes is not a docs example.
	"noun.pluralia_tantum":     "Plural-only class examples fire the earlier slot.value_singular rule; the plural-only attribution needs diagnostic retries.",
	"conditional.postposed_if": "Unsafe postposed-if examples fire the earlier term.clause_inside rule in default structured output.",
	"amb.connective-grouping":  "The numbered syntax grouping check refuses these surfaces as scope.mixed_andor before ambApply.",
	// condCheck is a conservative dispatch inventory: these defensive branches are
	// masked by the current grammar/strict guards before a certificate reaches it.
	"cond.counting_definition":                "Indicative-if counting expansions require bound identities, refused by identity.constant_sides before condCheck.",
	"cond.identity_substitution":              "Conditional identity contexts fail identity.extensional_context before conditional certificate checking.",
	"cond.fol_identity_substitution":          "FOL conditional identity contexts fail identity.extensional_context before condCheck.",
	"cond.universal_generalization":           "The typed copular generalization requires v13PlainClause predicates; conditional bodies use the FOL form instead.",
	"cond.schematic_existential_introduction": "A conditional has no admissible subject witness; eg.subject_only/name_witness runs before condCheck.",
	"cond.existential_introduction":           "Copular existential introduction requires plain predicates, so it cannot certify a conditional body.",
	"cond.fol_existential_introduction":       "FOL existential witnesses inside conditional bodies fail the subject-only witness guard before condCheck.",
	"slot.plural_witness":                     "Default policy refuses plural/mass values earlier under slot.value_singular (since v46.1).",
}

// Read live catalogs and emission sites rather than copying their IDs. Nearest
// form fallback labels are also structured refusal rules (structured_refusal.go).
func docsRuleIDs(t *testing.T) map[string]bool {
	t.Helper()
	ids := map[string]bool{}
	for _, n := range strictNotes {
		ids[n.ID] = true
	}
	for _, f := range ambFamilies {
		ids["amb."+f.ID] = true
	}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				s, _ := strconv.Unquote(lit.Value)
				if (strings.HasPrefix(s, "decl.") || strings.HasPrefix(s, "cond.")) && !strings.ContainsAny(s, " \n") && !strings.HasSuffix(s, ".") {
					ids[s] = true
				}
			}
			if kv, ok := n.(*ast.KeyValueExpr); ok {
				if key, ok := kv.Key.(*ast.Ident); ok && (key.Name == "Rule" || key.Name == "NearestForm") {
					if lit, ok := kv.Value.(*ast.BasicLit); ok && lit.Kind == token.STRING {
						s, _ := strconv.Unquote(lit.Value)
						if s != "" {
							ids[s] = true
						}
					}
				}
			}
			// condCheck derives codes from the forms in its dispatch switch. FOL
			// aliases preserve their prefix in condID, so include catalog aliases.
			if fn, ok := n.(*ast.FuncDecl); ok && fn.Name.Name == "condCheck" {
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					c, ok := n.(*ast.CaseClause)
					if !ok {
						return true
					}
					for _, expr := range c.List {
						lit, ok := expr.(*ast.BasicLit)
						if !ok || lit.Kind != token.STRING {
							continue
						}
						base, _ := strconv.Unquote(lit.Value)
						for _, form := range EntailmentGateForms() {
							if strings.TrimPrefix(form, "FOL ") == base {
								ids[condID(form)] = true
							}
						}
					}
					return true
				})
			}
			return true
		})
	}
	return ids
}
