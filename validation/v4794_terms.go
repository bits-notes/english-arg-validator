package validation

import (
	"regexp"
	"strings"

	"github.com/bits-notes/english-arg-validator/validation/lexicon"
)

// These reviewed count nouns are absent from the generated noun inventory.
// Keep this extension local to PP descriptions, not quantifier or inference rules.
var v4794CountHeads = wordSet("deal week month day")

var definiteDescriptionPrepositions = wordSet("of about")

func (p strictRules) v4794CountHead(w string) bool {
	return (p.isSingularNoun(w) || v4794CountHeads[w]) && !singularPluralHead(w) && !singularClosedWord(w)
}

func (p strictRules) v4794Nominal(words []string, singular bool) bool {
	if len(words) == 0 {
		return false
	}
	// Preserve the description grammar's distinction between noun heads
	// and capitalized name components (for example, "the Bank of England").
	if p.slot_description_shape {
		for _, w := range words {
			if p.hasSlotName(w) || p.hasSlotName("cap:"+w) {
				p.hit("slot.description_shape")
				return false
			}
		}
	}
	head := words[len(words)-1]
	if singular {
		if !p.v4794CountHead(head) {
			return false
		}
	} else if !p.v4794CountHead(head) && !lexicon.IsPluralMassNoun(head) && !(strings.HasSuffix(head, "s") && v4794CountHeads[strings.TrimSuffix(head, "s")]) {
		return false
	}
	for _, w := range words[:len(words)-1] {
		if descriptionModifiers[w] {
			continue
		}
		if singularClosedWord(w) || indefiniteValueStoppers[w] || framePrepositions[w] {
			return false
		}
		if p.isAdjective(w) || p.v4794CountHead(w) {
			continue
		}
		parts := strings.Split(w, "-")
		if len(parts) == 2 && v477Numeral(parts[0]) && p.v4794CountHead(parts[1]) {
			continue
		}
		return false
	}
	return true
}

// A definite singular head determines the number of the entire description.
// Complements are bounded nominal phrases, never relative clauses or particles.
func (p strictRules) v4794DefinitePP(words []string) bool {
	if len(words) < 4 || words[0] != "the" {
		return false
	}
	for i := 2; i < len(words)-1; i++ {
		// Only of/about (design review): with/on/for/in/... can attach to the frame's verb
		// once the value is substituted ("sees [the man] [with the telescope]").
		if !definiteDescriptionPrepositions[words[i]] {
			continue
		}
		return p.v4794Nominal(words[1:i], true) && p.v4794Complement(words[i+1:])
	}
	return false
}

func (p strictRules) v4794Complement(words []string) bool {
	if len(words) == 0 {
		return false
	}
	// Existing term-slot tests deliberately refuse an embedded indefinite.
	if words[0] == "a" || words[0] == "an" {
		return false
	}
	if p.singularName(words) {
		return true
	}
	// Keep the existing one-PP boundary; nested attachment needs separate
	// review ("the death of the child of the king" remains refused).
	start := 0
	if words[0] == "the" || words[0] == "a" || words[0] == "an" {
		start = 1
	}
	if start == len(words) {
		return false
	}
	for i := start; i < len(words)-1; i++ {
		if strings.HasSuffix(words[i], "'s") || strings.HasSuffix(words[i], "’s") {
			owner := append([]string(nil), words[start:i+1]...)
			owner[len(owner)-1] = strings.TrimSuffix(strings.TrimSuffix(owner[len(owner)-1], "'s"), "’s")
			if !(start == 1 && words[0] == "the" && p.v4794Nominal(owner, true)) && !p.singularName(owner) {
				return false
			}
			return p.v4794Nominal(words[i+1:], false)
		}
	}
	if start == 0 {
		return false
	}
	return p.v4794Nominal(words[start:], words[0] == "a" || words[0] == "an")
}

// Lexical number/ambiguity scans must see a declared compound as one name.
// This projection is never used for matching or substituting argument terms.
func (p strictRules) v4794MaskNames(s string) string {
	if p.vocabulary == nil {
		return s
	}
	for _, name := range append(append([]string(nil), p.vocabulary.Names...), p.vocabulary.Places...) {
		if !compoundDeclaredName.MatchString(name) && !alphanumericDeclaredName.MatchString(name) {
			continue
		}
		// Match full token boundaries without the proper-name adjacency veto used
		// by identity transport; these are scans of syntax, not substitutions.
		re := declaredNamePattern(name)
		replacement := "${1}Alice${2}"
		if p.vocabulary.has(4, name) {
			replacement = "${1}Paris${2}"
		}
		s = re.ReplaceAllString(s, replacement)
	}
	return s
}

func declaredNamePattern(name string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)(^|[^\pL\pN-])` + regexp.QuoteMeta(name) + `([^\pL\pN-]|$)`)
}
