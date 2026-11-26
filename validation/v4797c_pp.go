package validation

import (
	"strings"
)

// These complements do not take scope over a clause coordination. Keep this
// separate from the general predicate grammar: K narrows the coordination/ET gate.
func (p strictRules) v4797ScopeComplement(w []string, i int) bool {
	if i+1 >= len(w) {
		return false
	}
	if w[i] == "of" || w[i] == "about" {
		return true
	}
	if i > 0 && v478GovernedPP[w[i-1]+":"+w[i]] {
		return true
	}
	switch w[i] {
	case "before", "after", "during", "until", "since":
		obj := w[i+1:]
		if p.v4796PlaceTimeObject(obj) {
			return true
		}
		if len(obj) == 1 && strings.HasSuffix(obj[0], "ing") && len(obj[0]) > 4 {
			return true
		}
		return len(obj) == 2 && obj[0] == "the" && v4797TemporalEvents[obj[1]]
	}
	return false
}

var v4797TemporalEvents = wordSet("meeting sealing meal breakfast lunch dinner ceremony concert trial lecture class session event")
