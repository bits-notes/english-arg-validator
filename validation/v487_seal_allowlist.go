package validation

import (
	"strings"

	"github.com/bits-notes/english-arg-validator/validation/lexicon"
)

// v48.7 (design review s7/l7 ruling): seals stayed the main leak in both modes because the hidden-conditional and
// bound-element blocklists kept missing forms. Two SCOPED ALLOWLISTS replace growth of those lists:
//   (A) a sealed consequent that a conditional-detaching rule detaches, and
//   (B) a seal under a bound, quantified or schematic subject,
// may contain only reviewed tokens: lexicon words (nouns, adjectives, strict verbs and participles, names, places),
// declared words, capitalized names, numerals, -ly adverbs of lexicon adjectives, and a closed set of function words.
// The punctuation, subordinator, inversion, absolute-conditional, pronoun, anaphor and binder-noun bans still apply.
// Seals under NAMED subjects in non-detached positions stay fully arbitrary.

var sealFunctionWords = wordSet("a an the some every each no any all of in on at to from with by for about into onto " +
	"over under near across along around through within without between among behind beside beyond toward towards " +
	"up down out off than as and or not nor is are was were be been being am has have had having do does did done " +
	"can could may might must shall will very more most less least much many few several own both also too quite " +
	"rather only just even still already again never always often sometimes usually rarely " +
	// non-conditional subordinators and relatives (the conditional ones are banned separately), modals and
	// demonstratives (the anaphor and inversion rules run separately)
	"that which who whom whose what how why where while because after before since though although whereas whether " +
	"can could may might must shall should will would this these those such so yet but " +
	// temporal deixis (constant across the instances of a verbatim seal)
	"today tomorrow yesterday tonight now later earlier soon ago once either neither percent per cent " +
	"against despite except like unlike versus via per amid throughout upon twice thrice half quarter " +
	"first second third fourth fifth sixth seventh eighth ninth tenth hundredth thousandth " +
	// conditional words: not a binding hazard for (B); (A) refuses them separately (strictSealConditional)
	"if unless when whenever provided providing assuming supposing then " +
	// personal pronouns: the allowlist targets hidden conditions; binding pronouns are banned separately under (B)
	"i me my mine we us our ours you your yours he him his she her hers it its they them their theirs there")

var sealPrefixes = []string{"pre", "re", "un", "non", "co", "over", "under", "mis", "sub", "inter", "multi", "post", "anti",
	"micro", "macro", "meta", "semi", "pseudo", "proto", "neo"}

// sealTokenReviewed reports whether one seal token is on the allowlist; declared is the argument's declarations.
func sealTokenReviewed(tok string, declared map[string]bool) bool {
	tok = strings.Trim(tok, ".,;:!?\"()")
	if tok == "" {
		return true
	}
	if tok[0] >= 'A' && tok[0] <= 'Z' || tok[0] >= '0' && tok[0] <= '9' {
		return true // a name or a numeral
	}
	lower := strings.ToLower(tok)
	lower = strings.TrimSuffix(strings.TrimSuffix(lower, "'s"), "’s")
	if strings.HasSuffix(lower, "s'") || strings.HasSuffix(lower, "s’") {
		lower = strings.TrimRight(lower, "'’") // plural possessive "teachers'"
	}
	for _, part := range strings.Split(lower, "-") {
		if part == "" || sealWordReviewed(part, declared) {
			continue
		}
		return false
	}
	return true
}

func sealWordReviewed(w string, declared map[string]bool) bool {
	if sealFunctionWords[w] || declared[w] || ambNums[w] {
		return true
	}
	// a productive prefix on a reviewed content word ("preregistered", "unpaid")
	for _, p := range sealPrefixes {
		if rest := strings.TrimPrefix(w, p); rest != w && len(rest) > 2 && !sealFunctionWords[rest] && sealContentWord(rest) {
			return true
		}
	}
	return sealContentWord(w)
}

func sealContentWord(w string) bool {
	if lexicon.IsSingularNoun(w) || lexicon.IsPluralMassNoun(w) || lexicon.IsMassNoun(w) || lexicon.IsAdjective(w) ||
		lexicon.IsName(w) || lexicon.IsStrictVerb(w) || lexicon.IsStrictParticiple(w) || lexicon.IsPlace(w) {
		return true
	}
	if strictTimeHeads[w] || strictTimeHeads[strings.TrimSuffix(w, "s")] {
		return true
	}
	// comparatives and superlatives of lexicon adjectives ("taller", "biggest", "happier")
	for _, suf := range []string{"er", "est"} {
		if stem := strings.TrimSuffix(w, suf); stem != w && len(stem) > 1 {
			for _, base := range []string{stem, stem + "e", stem[:len(stem)-1], strings.TrimSuffix(stem, "i") + "y"} {
				if lexicon.IsAdjective(base) {
					return true
				}
			}
		}
	}
	// regular -ing / -ed / -able forms of lexicon verbs ("lifting", "delivering", "attributable")
	for _, suf := range []string{"ing", "ed", "able", "ible"} {
		if stem := strings.TrimSuffix(w, suf); stem != w && len(stem) > 2 {
			for _, base := range []string{stem, stem + "e", stem[:len(stem)-1]} {
				if lexicon.IsVerb(base) || lexicon.IsStrictVerb(base) {
					return true
				}
			}
		}
	}
	// regular plurals of lexicon nouns ("hours", "boxes", "cities")
	for _, sg := range []string{strings.TrimSuffix(w, "s"), strings.TrimSuffix(w, "es"), strings.TrimSuffix(w, "ies") + "y"} {
		if sg != w && sg != "" && lexicon.IsSingularNoun(sg) {
			return true
		}
	}
	if base := strings.TrimSuffix(w, "ly"); base != w && (lexicon.IsAdjective(base) || lexicon.IsAdjective(strings.TrimSuffix(base, "i")+"y")) {
		return true
	}
	return false
}

// sealUnreviewedToken returns the first token of payload that is not on the allowlist, or "".
func sealUnreviewedToken(payload string, declared map[string]bool) string {
	for _, raw := range strings.Fields(payload) {
		if !sealTokenReviewed(raw, declared) {
			return strings.Trim(raw, ".,;:!?\"()")
		}
	}
	return ""
}

// declaredWords flattens an argument's vocabulary declarations (lowercased).
func declaredWords(v Vocabulary) map[string]bool {
	out := map[string]bool{}
	for _, group := range append(v.groups(), v.Adverbs) {
		for _, entry := range group {
			word, alias, _ := strings.Cut(strings.ToLower(entry), ":")
			for _, w := range append(strings.Fields(word), strings.Fields(alias)...) {
				out[w] = true
			}
		}
	}
	return out
}
