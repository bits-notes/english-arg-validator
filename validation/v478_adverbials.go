package validation

import (
	"strings"

	lex "github.com/bits-notes/english-arg-validator/validation/lexicon"
)

// The complete allowed adverbial-PP preposition vocabulary. Object shape is
// checked separately; admission here never waives an older ambiguity refusal.
var v478LocativeTemporal = wordSet("in on at during before after near inside outside under over above below behind beside between from to into onto since until")
var v478CalendarNames = wordSet("monday tuesday wednesday thursday friday saturday sunday january february march april may june july august september october november december")
var v478Possessives = wordSet("my your his her its our their")

// Closed verb-governed complement frames, in their literal inflections. These
// PPs are arguments of the verb, not the optional adverbial frames checked here.
// No suffix inference or arbitrary verb/preposition exemption is used.
var v478GovernedPP = wordSet("call:for calls:for called:for calling:for rely:on relies:on relied:on relying:on depend:on depends:on depended:on depending:on live:in lives:in lived:in living:in listen:to listens:to listened:to listening:to")

func v478PPStart(words []string, i int) bool {
	w := words[i]
	// Quantity determiners and infinitival complements are not PPs.
	if w == "at" && i+2 < len(words) && (words[i+1] == "least" || words[i+1] == "most") && v477Numeral(words[i+2]) {
		return false
	}
	if w == "to" && i > 0 && v478InfinitiveGovernors[words[i-1]] {
		return false
	}
	if !framePrepositions[w] {
		return false
	}
	// These entries in the shared opener table introduce clauses/comparisons,
	// rather than prepositional objects. They retain the existing checks.
	switch w {
	case "although", "though", "while", "whereas", "whilst", "once", "whenever", "wherever", "lest", "because", "than", "but":
		return false
	}
	// Infinitival to has no nominal object.
	if w == "to" && i+1 < len(words) && (lex.IsVerb(words[i+1]) || v477PredicateVerbs[words[i+1]] || frameIntransitives[words[i+1]] || frameTransitives[words[i+1]] || ambFinite[words[i+1]]) {
		return false
	}
	return true
}

// v478PPObjectType is shared with the cost audit, so categories describe the
// actual decision. Quantified/indefinite objects never count as names, even
// when contextual name evidence happens to contain their spelling.
func (p strictRules) v478PPObjectType(words []string, i int) string {
	if i+1 >= len(words) {
		return "missing"
	}
	object := words[i+1:]
	w := object[0]
	if w == "a" || w == "an" {
		return "indefinite"
	}
	if singularQuantityWord(w) || termDeterminers[w] && w != "the" && !v478Possessives[w] {
		return "quantified"
	}
	if w == "the" || v478Possessives[w] || strings.HasSuffix(w, "'s") || strings.HasSuffix(w, "’s") {
		if len(object) < 2 {
			return "missing"
		}
		// A definite determiner cannot disguise a quantity expression (the most
		// part). Ordinary nominal modifiers/heads use the existing NP vocabulary.
		for _, n := range object[1:] {
			if framePrepositions[n] || n == "and" || n == "or" {
				break
			}
			if singularQuantityWord(n) {
				return "quantified"
			}
			if p.isSingularNoun(n) || p.isPluralMassNoun(n) {
				return "definite"
			}
			if !p.isAdjective(n) {
				return "bare"
			}
		}
		return "bare"
	}
	if v478CalendarNames[w] || p.hasSlotName(w) || lex.IsName(w) {
		return "name/date"
	}
	return "bare"
}

func (p strictRules) v478PPAllowed(words []string, i int) bool {
	if i > 0 && v478GovernedPP[words[i-1]+":"+words[i]] {
		return true
	}
	if !v478LocativeTemporal[words[i]] {
		return false
	}
	kind := p.v478PPObjectType(words, i)
	return kind == "definite" || kind == "name/date"
}

const v478AdverbialHint = "Write the scope explicitly: Every N is such that that N … . Recheck the complete rewrite: other ambiguity rules still apply; a bare noun in a PP may also need an explicit determiner."

// Structural nominal complements and relative-clause links are not adverbials.
// The finite-head boundary prevents a verb also listed as a noun (sleeps) from
// turning its following adjunct into a nominal complement.
func (p strictRules) v478NonAdverbialPP(words []string, i, predicateStart int) bool {
	if i <= predicateStart+1 {
		return false
	}
	prev := words[i-1]
	if words[i] == "of" && (singularPartitiveWords[prev] || p.isSingularNoun(prev) && !lex.IsVerb(prev)) {
		return true
	}
	if i+1 < len(words) && words[i+1] == "which" && (p.isSingularNoun(prev) || p.isPluralMassNoun(prev)) {
		return true
	}
	// Ruling 5b: a predicate-NP P-whom link has a checked subject+VP body.
	// The predicateStart bound above excludes subject-restrictor attachments.
	if i+2 < len(words) && words[i+1] == "whom" && v479NominalPrepositions[words[i]] && (p.isSingularNoun(prev) || p.isPluralMassNoun(prev)) && p.v479RelativeClause(words[i+2:], 0) {
		return true
	}
	// Ditransitive recipient slots have an intervening direct object. Their
	// closed verb+preposition frames are distinct from locative adjuncts.
	for j := predicateStart; j < i-1; j++ {
		if v478RecipientPP[words[j]+":"+words[i]] {
			return true
		}
	}
	return v478AdjectivePP[prev+":"+words[i]]
}

var v478RecipientPP = wordSet("sell:to sells:to sold:to send:to sends:to sent:to give:to gives:to gave:to given:to prevent:from prevents:from prevented:from preventing:from")
var v478AdjectivePP = wordSet("fond:of different:from happy:with")

// Closed infinitival adjective/modal governors; their to introduces a verb, not a nominal object.
var v478InfinitiveGovernors = wordSet("able unable likely unlikely ready eager reluctant ought")
