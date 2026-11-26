package validation

import "strings"

const v4792ScaffoldHint = "There is no certified form for a hedged universal; state the hedge as a separate premise."

var v4792ScaffoldHedges = wordSet("mostly generally usually typically normally largely often sometimes rarely probably presumably supposedly allegedly")
var v4792ScaffoldFrequency = wordSet("always frequently regularly daily weekly monthly yearly")
var v4792ScaffoldTemporalClauses = wordSet("until before after since")
var v4792ScaffoldPreverbNegative = wordSet("never rarely seldom hardly scarcely barely")

// The argument parser owns the verb and its complements. Only one complete
// allowlisted adjunct may follow it; a PP must consume its entire NP so a
// temporal preposition cannot hide a subordinate clause.
func (p strictRules) v4792ScaffoldPredicate(w []string) bool {
	if v4794HasFramePP(w) {
		return false
	}
	// Negation belongs to the predicate, not its trailing material. Remove
	// only these structural markers for the local boundary check; the gate
	// and the older negative-adjunct detector still see the original clause.
	if len(w) > 2 && w[1] == "not" {
		if v479Copulas[w[0]] {
			w = append([]string{w[0]}, w[2:]...)
		} else if w[0] == "do" || w[0] == "does" || w[0] == "did" {
			w = w[2:]
		}
	}
	// This ruling concerns trailing material, not an adverb before the verb.
	// Include the existing non-positive register here: occasionally is
	// deliberately excluded from v477Manner, but only its trailing use is
	// subject to this guard's allowlist. "Only" itself is a sentence adverb.
	for len(w) > 1 && (v477PositiveAdverbs[w[0]] || v477OtherAdverbs[w[0]] || frameSentenceAdverbs[w[0]] || v477Manner(w[0]) || v4792ScaffoldPreverbNegative[w[0]]) && !p.v479Verb(w[0], 0) {
		w = w[1:]
	}
	if p.v4796PredicatePPRefused(w) {
		return false
	}
	for i := 1; i < len(w); i++ {
		// A copular PP is itself the predicate complement; a quantified
		// location there has the same scope risk as a trailing PP.
		if i == 1 && v479Copulas[w[0]] && v479CopularPrepositions[w[i]] && v4793Quantity(w[i:]) {
			return false
		}
		if !p.v479Predicate(w[:i], 0) {
			continue
		}
		tail := w[i:]
		if len(tail) == 1 && !v4794ScaffoldAdverbs[tail[0]] && (v477Manner(tail[0]) || v477PositiveAdverbs[tail[0]] || v477OtherAdverbs[tail[0]] || frameSentenceAdverbs[tail[0]] || v4792ScaffoldFrequency[tail[0]]) {
			return false
		}
		if v478PPStart(w, i) && !p.v478NonAdverbialPP(w, i, 0) && v4793Quantity(tail) {
			return false
		}
		s := strings.Join(tail, " ")
		if v4792ScaffoldTemporalClauses[tail[0]] && p.v479RelativeClause(tail[1:], 0) {
			return false
		}
		if v4792ScaffoldHedges[tail[0]] || v479HedgePP(tail) || s == "for the most part" || strings.HasPrefix(s, "for the most part ") || strings.HasPrefix(s, "according to ") || strings.HasPrefix(s, "to the best of ") || strings.HasPrefix(s, "by the report") || tail[0] == "in" && strings.HasSuffix(s, " view") {
			return false
		}
	}
	// A strict-if suffix is handled by the existing clause checks, not
	// certified anew here. Leading strict-if bodies never enter this helper.
	for i := 1; i < len(w); i++ {
		if w[i] == "if" {
			return p.v479Predicate(w[:i], 0)
		}
	}
	if p.v479Predicate(w, 0) {
		return true
	}
	for i := 1; i < len(w); i++ {
		if !p.v479Predicate(w[:i], 0) {
			continue
		}
		tail := w[i:]
		if len(tail) == 1 && v4794ScaffoldAdverbs[tail[0]] {
			return true
		}
		if len(tail) > 1 && p.v4796PPAllowed(tail, 0) && (p.v4796PlaceTimeObject(tail[1:]) || p.vocabulary.has(4, strings.Join(tail[1:], " ")) || p.v479NP(tail[1:], "", 0) == len(tail)-1) {
			return true
		}
	}
	return false
}
