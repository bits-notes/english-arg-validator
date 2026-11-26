package validation

import (
	"strings"
)

func strictSealedSymbol(symbol string) bool {
	return strings.HasPrefix(symbol, "[") && strings.HasSuffix(symbol, "]")
}
func strictQuotedSymbol(symbol string) bool {
	return strings.HasPrefix(symbol, "\"") && strings.HasSuffix(symbol, "\"")
}
func strictContainsQuote(f *folFormula) bool {
	if f == nil {
		return false
	}
	if f.op == "atom" && strictQuotedSymbol(f.symbol) {
		return true
	}
	for _, c := range f.children {
		if strictContainsQuote(c) {
			return true
		}
	}
	return false
}

// Seals retain their delimiters in the internal symbol namespace. The payload
// is byte-for-byte intact, and can never collide with an ordinary predicate.
func strictOpaqueShape(f *folFormula) error {
	if f.op == "atom" && (strictSealedSymbol(f.symbol) && len(f.terms) != 1 || strictQuotedSymbol(f.symbol) && len(f.terms) != 0) {
		return &strictError{"strict.sealed_substitution", "Use Bob [verbatim predicate] or \"verbatim statement\"; seals cannot acquire extra term slots."}
	}
	if (f.op == "every" || f.op == "some") && strictContainsQuote(f) {
		return &strictError{"strict.sealed_substitution", "Quoted statements support propositional rules only: if \"A\", then \"B\"."}
	}
	for _, c := range f.children {
		if e := strictOpaqueShape(c); e != nil {
			return e
		}
	}
	return nil
}
func strictSealedKeys(f *folFormula) map[string]int {
	m := map[string]int{}
	var visit func(*folFormula)
	visit = func(n *folFormula) {
		if n == nil {
			return
		}
		if n.op == "atom" && strictSealedSymbol(n.symbol) {
			m[folKey(n, nil, 0)]++
		}
		for _, c := range n.children {
			visit(c)
		}
	}
	visit(f)
	return m
}
func strictSameSeals(a, b *folFormula) bool {
	x, y := strictSealedKeys(a), strictSealedKeys(b)
	if len(x) != len(y) {
		return false
	}
	for k, n := range x {
		if y[k] != n {
			return false
		}
	}
	return true
}
// strictDescriptionNegationShift: one line is a wide negation over a clause with a definite/possessive description
// and the other negates a predicate of a description (v48.3 item 16).
func strictDescriptionNegationShift(a, b string) bool {
	wide := func(s string) bool {
		return strings.HasPrefix(strings.ToLower(strings.TrimSpace(strictSyntax(s))), "it is not the case that")
	}
	narrow := func(s string) bool {
		l := " " + strings.ToLower(strictSyntax(s)) + " "
		return !wide(s) && (strings.Contains(l, " not ") || strings.Contains(l, "n't "))
	}
	desc := func(s string) bool {
		body := strings.ReplaceAll(strings.ToLower(strictSyntax(s)), "it is not the case that", " ")
		for _, w := range strings.Fields(strings.Trim(body, "(). ")) {
			w = strings.Trim(w, "().,")
			if w == "the" || w == "his" || w == "her" || w == "its" || w == "their" || strings.HasSuffix(w, "'s") || strings.HasSuffix(w, "’s") {
				return true
			}
		}
		return false
	}
	if !desc(a) || !desc(b) {
		return false
	}
	return wide(a) && narrow(b) || narrow(a) && wide(b)
}

func strictOpaqueInference(form string, ps []*folFormula, c *folFormula) error {
	if form == "FOL identity substitution" {
		// pb literal-identity ruling (2026-11-24, relayed verbatim by design review): "the literal validity of the argument
		// is correct, and we should allow all three" (attitude/report, reputation adjectives, role nouns). Leibniz's law
		// is read literally: identity substitutes into ANY predicate. Only seals stay verbatim (below).
		for _, p := range ps {
			if p.op != "equal" && !strictSameSeals(p, c) {
				return &strictError{"strict.sealed_substitution", "Sealed predicates are opaque: identity substitution isn't certified. Reuse Bob [predicate] verbatim, or state the new sealed claim as a premise."}
			}
		}
	}
	return nil
}

