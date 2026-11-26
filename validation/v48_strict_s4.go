package validation

import (
	"github.com/bits-notes/english-arg-validator/validation/lexicon"
	"strings"
)

var strictInfinitiveScope = wordSet("required permitted obliged obligated allowed forbidden supposed meant entitled expected likely unlikely probable apparent certain sure evident obvious liable apt bound set due tend tends tended has have had ought")
var strictNegativeImplicatives = wordSet("fail fails failed refuse refuses refused neglect neglects neglected decline declines declined cease ceases ceased")
var strictNegativeObjects = wordSet("lack lacks lacked miss misses missed lose loses lost omit omits omitted")
var strictRelationalAdjectives = wordSet("different same other another similar")
var strictReputation = wordSet("unknown mysterious famous notorious anonymous renowned infamous well-known")
var strictCollectivePredicates = wordSet("surround surrounds surrounded gather gathers gathered meet meets met disperse disperses dispersed outnumber outnumbers outnumbered elect elects elected")
var strictQuantifiedIntensional = func() map[string]bool {
	words := map[string]bool{}
	for word := range strictAttitudes {
		words[word] = true
	}
	// These are the attitude/report verb families in the shared tags, as
	// distinct from their broader naming, reputation and attention vocabulary.
	for _, base := range strings.Fields("seek hunt pursue want need rumor rumour report allege desire anticipate request promise mention cite refer describe depict portray quote discuss crave covet") {
		if forms, ok := lexicon.LookupStrictVerbForms(base); ok {
			family := append([]string{forms.Base, forms.Singular}, forms.Past...)
			family = append(family, forms.Participle...)
			tagged := false
			for _, word := range family {
				tagged = tagged || v4793IntensionalWords[word]
			}
			if tagged {
				for _, word := range family {
					words[word] = true
				}
			}
		}
	}
	return words
}()

// Inspect only the predicate of a quantified subject. Naming and positive
// appraisal are not attitude/report governors (nicknamed and recommended are
// explicitly sound UI cases); the shared identity-opacity list is broader.
func strictQuantifiedAtom(s string) error {
	w := strings.Fields(s)
	for i, word := range w {
		reason := ""
		if strictCollectivePredicates[word] || wordSet("lift lifts lifted")[word] && strings.Contains(s, "the piano") {
			reason = "collective predicate"
		}
		if strictRelationalAdjectives[word] {
			reason = "relational adjective"
		}
		if !strictQuantifier(word) && (v4793QuantityWords[word] || v477Numeral(word)) && !(i > 0 && v478LocativeTemporal[w[i-1]] && v4797Year.MatchString(word)) {
			reason = "counting phrase"
		}
		if strictNegativeImplicatives[word] && i+1 < len(w) && w[i+1] == "to" {
			reason = "negative implicative"
		}
		if strictNegativeObjects[word] && i+1 < len(w) && wordSet("a an some")[w[i+1]] {
			reason = "negative indefinite object"
		}
		if strictQuantifiedIntensional[word] {
			reason = "intensional/report predicate"
		}
		if (word == "look" || word == "looks" || word == "looked" || word == "search" || word == "searches" || word == "searched") && i+1 < len(w) && w[i+1] == "for" {
			reason = "intensional predicate"
		}
		if reason != "" {
			return &strictError{"strict.quantified_atom", reason + " '" + word + "' under a quantified subject: seal it or state it per member"}
		}
	}
	return nil
}

func strictPassiveOpaque(symbol string) bool {
	_, pred, cop := strings.Cut(symbol, "/")
	if !cop {
		return false
	}
	w := strings.Fields(pred)
	return len(w) > 0 && lexicon.IsStrictParticiple(w[0]) && !v4794ExtensionalParticiples[w[0]]
}
