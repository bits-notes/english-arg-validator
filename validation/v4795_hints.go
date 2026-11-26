package validation

import "strings"

const coordinatedAdjectiveHint = "Coordinated adjectives in a description (such as 'the wide and old gardens') can read as two things. Name the intended thing, or write the entire phrase into the rule instead of binding a singular variable."
const wouldChainHint = "Counterfactual transitivity fails: the closest worlds can change at each link. State the combined counterfactual as its own premise."
const howClauseHint = "A clause starting with 'how' is outside the inspected clause-start grammar. Restate it as a plain clause, for example 'the star is close'."
const initialIngHint = "A sentence-initial -ing frame is outside the inspected clause grammar. Restate it as a plain clause, for example 'Bob creates the map'."

func (p strictRules) coordinatedAdjectives(s string) bool {
	words := strings.Fields(strings.ToLower(s))
	if len(words) == 0 || words[0] != "the" {
		return false
	}
	for i := 1; i+1 < len(words); i++ {
		if words[i] == "and" && p.isAdjective(words[i-1]) && p.isAdjective(words[i+1]) {
			return true
		}
	}
	return false
}
