package validation

import (
	lex "github.com/bits-notes/english-arg-validator/validation/lexicon"
	"regexp"
	"strings"
)

// Closed physical-place/time heads. No lexicon growth or declaration can add
// a head. The whole object must have the closed v47.9.7 NP shape.
const v4796PlaceTimeHeadList = `garden room kitchen hall library park city town village school field street road river lake sea forest building station market shop yard square museum hospital classroom bedroom attic cellar barn beach mountain valley country world morning evening afternoon night week weekend
airport alley apartment balcony basement bathroom bay box bridge cabin canal canyon cave coast corridor cottage courtyard creek desert doorway farm garage harbor harbour hill island meadow ocean orchard pavement playground pond porch roof shore sidewalk staircase stream suburb terrace tunnel warehouse woodland
noon midnight dawn dusk day month year hour minute second summer winter autumn spring
desk drawer pocket bag cupboard shelf table car closet wardrobe basket suitcase envelope jar bottle bucket crate chest`

var v4796PlaceTimeHeads = wordSet(v4796PlaceTimeHeadList)
var v4797PlaceModifiers = wordSet("old new big small large little north south east west northern southern eastern western upper lower front back main local nearby central inner outer")
var v4797Year = regexp.MustCompile(`^[0-9]{4}$`)

// After a copula, political/administrative heads (jurisdiction reading) and institution heads (role reading:
// "a king in the school") are refused; after non-copular verbs they stay literal locatives (design review, v47.9.7).
var v4797PoliticalHeads = wordSet("country nation state province county city town village district suburb " +
	"school college university hospital prison army company firm club team church house world")

// Jurisdiction readings are not literal copular adjuncts. Declarations cannot
// override a known political name; time objects keep their existing contract.
func (p strictRules) v4797CopularPlaceTimeObject(w []string) bool {
	if len(w) > 1 && w[0] == "the" && lex.IsPlace(strings.Join(w[1:], " ")) {
		w = w[1:]
	}
	if len(w) == 0 || p.vocabulary.has(4, strings.Join(w, " ")) || lex.IsPoliticalPlace(strings.Join(w, " ")) || v4797PoliticalHeads[w[len(w)-1]] {
		return false
	}
	return p.v4796PlaceTimeObject(w)
}

func (p strictRules) v4796PlaceTimeObject(w []string) bool {
	name := strings.Join(w, " ")
	if len(w) > 1 && w[0] == "the" && lex.IsPlace(strings.Join(w[1:], " ")) {
		return true
	}
	if lex.IsPlace(name) || p.vocabulary.has(4, name) {
		return true
	}
	if len(w) == 1 && (v478CalendarNames[w[0]] || v4797Year.MatchString(w[0]) || w[0] == "noon" || w[0] == "midnight" || w[0] == "dawn" || w[0] == "dusk") {
		return true
	}
	return len(w) == 2 && w[0] == "the" && v4796PlaceTimeHeads[w[1]] ||
		len(w) == 3 && w[0] == "the" && v4797PlaceModifiers[w[1]] && v4796PlaceTimeHeads[w[2]]
}

// The PP which is itself a copular predicate is not an adjunct. Nominal
// of/about complements, relative links, governed PPs and checked passive
// agents retain their existing parsers. All other tails use the same gate.
func (p strictRules) v4796PredicatePPRefused(w []string) bool {
	return p.v4797PredicatePPRefused(w, false)
}

func (p strictRules) v4797PredicatePPRefused(w []string, scope bool) bool {
	for i := 1; i < len(w); i++ {
		if !v478PPStart(w, i) {
			continue
		}
		if scope && p.v4797ScopeComplement(w, i) {
			continue
		}
		if i == 1 && v479Copulas[w[0]] && v479CopularPrepositions[w[i]] {
			continue
		}
		if i == 2 && v479Copulas[w[0]] && w[i] == "by" && v479Participle(w[1]) && p.v479ByAgent(w[i+1:], 0) {
			continue
		}
		if w[i] == "about" && i > 1 && (p.isSingularNoun(w[i-1]) || p.isPluralMassNoun(w[i-1])) {
			continue
		}
		if p.v478NonAdverbialPP(w, i, 0) {
			continue
		}
		if !p.v4796PPAllowed(w, i) {
			return true
		}
	}
	return false
}

func (p strictRules) v4796PPAllowed(w []string, i int) bool {
	if i > 0 && v478GovernedPP[w[i-1]+":"+w[i]] {
		return true
	}
	if len(w) > 0 && v479Copulas[w[0]] {
		return v478LocativeTemporal[w[i]] && p.v4797CopularPlaceTimeObject(w[i+1:])
	}
	return v478LocativeTemporal[w[i]] && p.v4796PlaceTimeObject(w[i+1:])
}
