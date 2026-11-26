package validation

import (
	"regexp"
	"strings"
)

var v4797CoordinationWords = regexp.MustCompile(`[\pL\pN]+(?:['’-][\pL\pN]+)*|[(),;]`)

// A PP after two finite clauses may scope over their whole coordination.
// Track grouping depth so a PP confined to a parenthesized operand is not
// mistaken for an ungrouped coordination tail. Literal location tails may
// distribute; other tails require an independently stated claim.
func (p strictRules) v4797CoordinationPPRefused(s string) bool {
	w := v4797CoordinationWords.FindAllString(strings.ReplaceAll(strings.ToLower(s), "if and only if", "iff"), -1)
	finite, coordinated, second := map[int]bool{}, map[int]bool{}, map[int]bool{}
	groupStart := map[int]int{}
	depth := 0
	for i, word := range w {
		switch word {
		case "(":
			depth++
			groupStart[depth] = i
			continue
		case ")":
			wasFinite, wasCoordination := finite[depth], second[depth]
			start := groupStart[depth]
			clauseGroup := start == 0 || w[start-1] == "(" || w[start-1] == "and" || w[start-1] == "or" || w[start-1] == "both" || w[start-1] == "either"
			prefix := strings.Join(w[:start], " ")
			clauseGroup = clauseGroup || strings.HasSuffix(prefix, "it is true that") || strings.HasSuffix(prefix, "it is the case that") || strings.HasSuffix(prefix, "it is not the case that")
			delete(finite, depth)
			delete(coordinated, depth)
			delete(second, depth)
			depth--
			if wasFinite && clauseGroup {
				finite[depth] = true
				if coordinated[depth] || wasCoordination {
					second[depth] = true
				}
			}
			continue
		case "then":
			delete(finite, depth)
			delete(coordinated, depth)
			delete(second, depth)
			continue
		}
		if ambFinite[word] || p.v479Verb(word, 0) {
			if coordinated[depth] {
				second[depth] = true
			}
			finite[depth] = true
		}
		if (word == "and" || word == "or") && finite[depth] {
			coordinated[depth] = true
		}
		// A preposition-like word with no object ("Half is round") is not a PP.
		if second[depth] && v478PPStart(w, i) && i+1 < len(w) && !strings.ContainsAny(w[i+1], "(),;") {
			if word == "if" || word == "unless" || word == "when" {
				continue // Clause modifiers keep their existing refusal and hint.
			}
			// A PP followed by a finite predicate within this operand belongs
			// inside that clause (e.g. "X's right to life holds").
			internal := false
			for j := i + 2; j < len(w); j++ {
				if w[j] == "and" || w[j] == "or" || w[j] == "then" || w[j] == ")" {
					break
				}
				if word == "to" && i > 0 && p.isSingularNoun(w[i-1]) && p.v479Verb(w[j], 0) {
					internal = true
					break
				}
			}
			if internal {
				continue
			}
			// Identity's to-complement is part of the relation, not an adjunct.
			if i > 0 && word == "to" && w[i-1] == "identical" {
				continue
			}
			end := len(w)
			for end > i+1 && (w[end-1] == ")" || w[end-1] == ".") {
				end--
			}
			if !p.v4797ScopeComplement(w[:end], i) && !((v478LocativeTemporal[word] || word == "for" || word == "with") && p.v4796PlaceTimeObject(w[i+1:end])) {
				return true
			}
		}
	}
	return false
}

// The legacy subject scan can consume noun/verb homographs ("student lives").
// A restrictor must still have a main finite predicate after its PP object.
func (p strictRules) v4797LocativeRestrictor(w []string, end int) bool {
	if end <= 0 || end+2 >= len(w) || !v478LocativeTemporal[w[end]] {
		return false
	}
	for i := end + 2; i < len(w); i++ {
		if v479Copulas[w[i]] || p.v479Verb(w[i], 0) {
			return true
		}
	}
	return false
}
