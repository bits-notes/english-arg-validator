package validation

import "strings"

var v47910Quantifiers = wordSet("no nobody nothing none every each all some any anyone neither either few fewer fewest many more most everything everyone anything something someone somebody anybody everybody several both little less least much enough half majority minority one two three four five six seven eight nine ten eleven twelve dozen hundred thousand million billion zero")
var v47910TailModifiers = wordSet("only just solely exclusively mostly even merely simply purely twice once rarely seldom scarcely barely often always never sometimes frequently occasionally usually hardly almost nearly least most")
var v47910Complements = wordSet("whether if who whom whose what which where when why how")

// Use the same finite-head preference as the coordination tail scanner. Scan
// the entire subject, including possessive owners and of-complements.
func (p strictRules) v47910PredicateHead(w []string) int {
	for i := 1; i < len(w); i++ {
		if v479Copulas[w[i]] {
			return i
		}
	}
	for i := 1; i < len(w); i++ {
		if p.v479Verb(w[i], 0) {
			return i
		}
	}
	return len(w)
}
func (p strictRules) v47910QuantifiedSubject(w []string) bool {
	for _, word := range w[:p.v47910PredicateHead(w)] {
		word = strings.TrimSuffix(strings.TrimSuffix(word, "'s"), "’s")
		if v47910Quantifiers[word] {
			return true
		}
		for _, r := range word {
			if r >= '0' && r <= '9' {
				return true
			}
		}
	}
	return false
}
func (p strictRules) v47910ModifiedTail(w []string) bool {
	head := p.v47910PredicateHead(w)
	// A predicate modifier may precede its finite verb ("Bob only dances").
	for head > 1 && (v47910TailModifiers[w[head-1]] || w[head-1] == "at") {
		head--
	}
	for _, word := range w[head:] {
		if v47910TailModifiers[word] {
			return true
		}
	}
	return false
}

// That as a demonstrative has no following finite clause. Infinitives with
// an overt subject differ from ordinary same-subject complements (tries to).
func (p strictRules) v47910EmbeddedClause(s string) bool {
	if scopeLiteralAtom(s) {
		return false
	}
	// These exact structural truth/negation frames were already transparent;
	// inspect their contents without classifying the wrapper as an embedding.
	for _, prefix := range []string{"it is not the case that ", "it is true that ", "it is the case that "} {
		if strings.HasPrefix(s, prefix) {
			return p.v47910EmbeddedClause(s[len(prefix):])
		}
	}
	if pair, ok := v4797TransparentBoth(s); ok {
		return p.v47910EmbeddedClause(pair.left) || p.v47910EmbeddedClause(pair.right)
	}
	w := v4798Words.FindAllString(strings.ToLower(s), -1)
	for i, word := range w {
		if i > 0 && v47910Complements[word] && (word != "if" || wordSet("wonder wonders wondered know knows knew ask asks asked decide decides decided see sees saw determine determines determined unsure uncertain")[w[i-1]]) {
			return true
		}
		if word == "that" && i+2 < len(w) {
			for j := i + 2; j < len(w); j++ {
				if v479Copulas[w[j]] || p.v479Verb(w[j], 0) {
					return true
				}
			}
		}
		if word == "to" && i >= 2 && i+1 < len(w) && !v479InfinitiveVerbs[w[i-1]] && !v478InfinitiveGovernors[w[i-1]] {
			if p.v479Verb(w[i+1], 0) {
				for start := 1; start < i; start++ {
					if (w[start-1] == "for" || p.v479Verb(w[start-1], 0)) && p.v479NPMode(w[start:i], "", 0, true) == i-start {
						return true
					}
				}
			}
		}
	}
	return false
}

func v47910ContractedModal(word string) bool {
	word = strings.ReplaceAll(word, "’", "'")
	return strings.HasSuffix(word, "'ll") || strings.HasSuffix(word, "'d") || strings.HasSuffix(word, "'ld")
}
