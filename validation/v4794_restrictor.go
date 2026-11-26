package validation

import (
	lex "github.com/bits-notes/english-arg-validator/validation/lexicon"
	"strings"
)

const v4794RestrictorHint = "Use every/each/all + a noun (optional preceding adjectives) + exactly one PP with a definite NP, name or bare mass noun as its object, and no further modifiers, PPs or relative clauses."

// Return the main predicate boundary only for the ruled single-PP shape.
// This is a lexical scope permission, not an additional inference rule.
func (p strictRules) v4794NarrowRestrictorEnd(s string) int {
	w, end, _ := p.v477Subject(s)
	if end < 2 || end >= len(w) || !v479NominalPrepositions[w[end]] {
		return 0
	}
	for _, word := range w[1 : end-1] {
		if !p.isAdjective(word) {
			return 0
		}
	}
	if !p.isSingularNoun(w[end-1]) && !p.isPluralMassNoun(w[end-1]) {
		return 0
	}
	for boundary := end + 2; boundary < len(w); boundary++ {
		if !v479Copulas[w[boundary]] && !p.v479Verb(w[boundary], 0) {
			continue
		}
		object := w[end+1 : boundary]
		if v4793IntensionalRE.MatchString(strings.Join(w[1:boundary], " ")) || v4794HasFramePP(w[end:boundary]) {
			continue
		}
		allowed := false
		// The generated inventory records space only as count; the ruling
		// explicitly supplies its mass reading for this restrictor shape.
		if len(object) == 1 && (lex.IsMassNoun(object[0]) || object[0] == "space") && !singularClosedWord(object[0]) {
			allowed = true
		}
		if p.singularName(object) {
			allowed = true
		}
		if len(object) >= 2 && object[0] == "the" {
			nominal := true
			for _, modifier := range object[1 : len(object)-1] {
				nominal = nominal && p.isAdjective(modifier) && !singularClosedWord(modifier)
			}
			head := object[len(object)-1]
			allowed = nominal && !singularClosedWord(head) && (p.isSingularNoun(head) || p.isPluralMassNoun(head))
		}
		if allowed {
			if v478LocativeTemporal[w[end]] && !p.v4796PlaceTimeObject(object) {
				continue
			}
			return boundary
		}
	}
	return 0
}
