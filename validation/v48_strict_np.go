package validation

import "strings"

// nounPhrase treats a compound as one lexical symbol, with no head entailment.
func (g strictGrammar) nounPhrase(s string) bool {
	parts := strings.Fields(s)
	if len(parts) == 0 || len(parts) > 4 {
		return false
	}
	declared := g.vocabulary.has(1, s)
	for _, word := range parts {
		for _, part := range strings.Split(word, "-") {
			if (!declared && !g.noun(part)) || strictScopeWords[part] || strictDeclarationClosed(part) || strings.ContainsAny(part, "0123456789'’") {
				return false
			}
		}
	}
	return true
}

func (g strictGrammar) nounPrefixes(words []string) []string {
	var out []string
	for n := min(4, len(words)); n > 0; n-- {
		s := strings.Join(words[:n], " ")
		if g.nounPhrase(s) {
			out = append(out, s)
		}
	}
	return out
}

// Speculative derivations must not leak lexical uses into other candidates.
func (g strictGrammar) branch() strictGrammar {
	if g.categories != nil {
		c := map[string]string{}
		for k, v := range g.categories {
			c[k] = v
		}
		g.categories = c
	}
	return g
}
func (g strictGrammar) adopt(other strictGrammar) {
	for k, v := range other.categories {
		g.categories[k] = v
	}
}
