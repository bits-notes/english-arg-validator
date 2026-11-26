package validation

import (
	"regexp"
	"strings"
)

// These are speaker-epistemic adjectives even when embedded in a class NP.
// Third-party attributives (alleged, suspected, supposed, etc.) remain NPs.
var v4798EpistemicAdjectives = wordSet("likely unlikely probable possible apparent certain sure evident obvious")
var v4798Words = regexp.MustCompile(`[\pL\pN]+(?:['’-][\pL\pN]+)*`)
var v4798Attributives = wordSet("alleged suspected reputed so-called presumed supposed potential presumptive would-be")
var v4798Modals = wordSet("can could may might must will shall should would ought")
var v4798EpistemicGovernors = wordSet("likely unlikely liable apt bound sure certain set due expected")
var v4798ProbabilityNouns = wordSet("chance chances bet odds probability likelihood possibility prospect shot certainty certainties")
var v4798LocativeAdverbs = wordSet("indoors outdoors home upstairs downstairs abroad inside outside nearby here there")

// Parse a subject followed by a complete bare predicate. Trying complete NP
// boundaries handles noun/verb homographs without accepting arbitrary prefixes.
func (p strictRules) v4798PlainClause(s string) bool {
	if strings.HasPrefix(s, "not ") {
		return p.v4798PlainClause(strings.TrimSpace(s[4:]))
	}
	w := v4798Words.FindAllString(s, -1)
	if len(w) == 1 && len(w[0]) == 1 {
		return true
	} // propositional letters
	for _, word := range w {
		if v4798EpistemicAdjectives[word] || v4798Modals[word] || v47910ContractedModal(word) {
			return false
		}
	}
	if condEpistemic.MatchString(s) {
		return false
	}
	for end := 1; end < len(w); end++ {
		if !(end == 1 && (w[0] == "it" && v4797WeatherIt.MatchString(s) || p.hasSlotName("cap:"+w[0]))) && p.v479NPMode(w[:end], "", 0, true) != end {
			continue
		}
		if p.v4798PlainPredicate(w[end:]) {
			return true
		}
	}
	return false
}

func (p strictRules) v4798PlainPredicate(w []string) bool {
	if len(w) == 0 {
		return false
	}
	// These exclusions belong only to ET's plain predicates, not the bare
	// predicate grammar used for universal instantiation.
	for i, word := range w {
		if v47910ContractedModal(word) || wordSet("tend tends tended")[word] && i+1 < len(w) && w[i+1] == "to" {
			return false
		}
		if i > 0 && v4798ProbabilityNouns[word] || v4798EpistemicGovernors[word] && i+1 < len(w) && w[i+1] == "to" {
			return false
		}
	}
	// Will has a presumptive epistemic reading, just like would and shall.
	if w[0] == "will" || w[0] == "would" || w[0] == "shall" {
		return false
	}
	// Negation is structural, including
	// do-support; neither licenses an otherwise unparsed predicate.
	if w[0] == "not" {
		return p.v4798PlainPredicate(w[1:])
	}
	if len(w) > 2 && (v479Copulas[w[0]] || w[0] == "do" || w[0] == "does" || w[0] == "did") && w[1] == "not" {
		if v479Copulas[w[0]] {
			return p.v4798PlainPredicate(append([]string{w[0]}, w[2:]...))
		}
		return p.v4798PlainPredicate(w[2:])
	}
	// Closed predicative particles and change-of-state copulas are ordinary
	// factual predicates; they have no unparsed adverbial remainder.
	if len(w) == 2 && v479Copulas[w[0]] && wordSet("up down on off")[w[1]] {
		return true
	}
	if len(w) > 1 && wordSet("get gets got become becomes became")[w[0]] {
		return p.v479Predicate(append([]string{"is"}, w[1:]...), 0)
	}
	// Passive raising is not a factual predicate ("is supposed/known to be").
	if len(w) > 3 && v479Copulas[w[0]] && w[2] == "to" && v479Participle(w[1]) {
		return false
	}
	if p.v479Predicate(w, 0) {
		return true
	}
	// Bare locative adverbs are place tails (design review, v47.9.8): "the concert moved indoors". A PP such as "outside
	// the law" is not bare and is still checked as a PP below.
	if len(w) > 1 && v4798LocativeAdverbs[w[len(w)-1]] && p.v4798PlainPredicate(w[:len(w)-1]) {
		return true
	}
	// Detach only independently certified adjunct tails, then require the
	// remaining predicate to parse. This also preserves the v47.9.7 temporal
	// event complements, whose scope was explicitly ruled distributive.
	for i := 1; i < len(w); i++ {
		if !v478PPStart(w, i) {
			continue
		}
		if p.v4796PPAllowed(w, i) || p.v4797ScopeComplement(w, i) ||
			v478LocativeTemporal[w[i]] && p.v4796PlaceTimeObject(w[i+1:]) && !(v479Copulas[w[0]] && (w[len(w)-1] == "world" || p.vocabulary.has(4, strings.Join(w[i+1:], " ")))) {
			if p.v4798PlainPredicate(w[:i]) {
				return true
			}
		}
	}
	return false
}
