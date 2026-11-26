package validation

import "strings"

// v48.5 (design review s5: codexA/077 "[likes each other]", codexB/017 "[likes this student]", codexB/057 "[likes the
// student in question]"): seals are closed atoms, structurally and by a closed anaphor class.
//
// (b) Closed anaphor class, refused in any seal whatever the subject: reciprocals, "this/these/those" (always
// deictic or anaphoric), "that" + a singular noun (the demonstrative; a complementizer "that" before a name, pronoun,
// determiner or bare plural is not caught here), "in question", the former/latter, said/aforementioned N, the same N,
// such N, respectively. Personal and reflexive pronouns stay in strictSealPronouns.
var strictSealAnaphorPhrases = []string{
	" each other ", " one another ", " in question ", " the former ", " the latter ", " respectively ",
	" the same ", " such a ", " such an ",
}

// v48.7 (s7 codexB/065, 020): "respective" (adjective as well as the adverb) and "the N concerned".
var strictSealAnaphorWords = wordSet("this these those said aforementioned aforesaid former latter respective aforenamed abovementioned")

func strictSealAnaphor(payload string, g strictGrammar) string {
	clean := strings.NewReplacer(",", " ", ";", " ", ":", " ", ".", " ", "(", " ", ")", " ").Replace(payload)
	raw := strings.Fields(clean)
	p := " " + strings.ToLower(strings.Join(raw, " ")) + " "
	for _, phrase := range strictSealAnaphorPhrases {
		if strings.Contains(p, phrase) {
			return strings.TrimSpace(phrase)
		}
	}
	w := strings.Fields(p)
	for i, word := range w {
		// A degree demonstrative ("this much ink", "these many pages") is deictic, not anaphoric: verbatim reuse
		// keeps one reading (design review positive fence writer rhetoric-mimic-01).
		if wordSet("this these those")[word] && i+1 < len(w) && wordSet("much many far long little few")[w[i+1]] {
			continue
		}
		if strictSealAnaphorWords[word] {
			return word
		}
		if word == "concerned" && i >= 2 && w[i-2] == "the" {
			return "the " + w[i-1] + " concerned"
		}
		// v48.6: a capitalized word after "that" is a name opening a complement clause ("[believes that Carol stays]";
		// "carol" is also a lexicon noun), not a demonstrative + noun.
		capitalized := i+1 < len(raw) && raw[i+1] != "" && raw[i+1][0] >= 'A' && raw[i+1][0] <= 'Z'
		if i+1 < len(w) && !capitalized && (word == "that" || word == "such") && (g.noun(w[i+1]) || word == "such" && strictSealPluralNoun(g, w[i+1])) {
			return word + " " + w[i+1]
		}
	}
	return ""
}

func strictSealPluralNoun(g strictGrammar, w string) bool {
	for _, s := range []string{strings.TrimSuffix(w, "s"), strings.TrimSuffix(w, "es"), strings.TrimSuffix(w, "ies") + "y"} {
		if s != w && g.noun(s) {
			return true
		}
	}
	return false
}

// v48.7 (design review s7 codexB/068, 069 "[admires 'em]"): a seal token that starts with an apostrophe, or ends with one
// other than a plural possessive ("students'"), is a contraction or clipped form (’em, 'im, 'er) and is refused; so
// are the contracted pronouns y'all/ya/ye. ’ is normalised to ' first.
var strictSealContractedPronouns = wordSet("y'all yall ya ye em im 'em 'im 'er")

func strictSealApostropheToken(payload string) string {
	for _, raw := range strings.Fields(strings.ReplaceAll(strings.ReplaceAll(payload, "’", "'"), "‘", "'")) {
		tok := strings.Trim(raw, ".,;:!?\"()")
		lower := strings.ToLower(tok)
		if strings.HasPrefix(tok, "'") || strings.HasSuffix(tok, "'") && !strings.HasSuffix(lower, "s'") || strictSealContractedPronouns[lower] {
			return tok
		}
	}
	return ""
}

// (a) Under a bound, quantified or schematic subject, a seal must not contain the binder's noun in any form ("the N",
// "this/that N", "the N in question", the plural): verbatim reuse would carry a bound reference into an instance.
// Extends the v48.3 "the N under an N-binder" rule (strict.ambiguous) into seals.
func strictSealBinderNouns(subject, subjectNoun string, scope []strictBinder) []string {
	var nouns []string
	if subjectNoun != "" {
		nouns = append(nouns, strings.ToLower(subjectNoun))
	}
	for _, b := range scope {
		if b.noun != "" {
			nouns = append(nouns, strings.ToLower(b.noun))
		}
	}
	w := strings.Fields(strings.ToLower(subject))
	if len(w) >= 2 && wordSet("every each all any some no that")[w[0]] {
		nouns = append(nouns, strings.Join(w[1:], " "))
	}
	return nouns
}

func strictSealHasNoun(payload, noun string) bool {
	p := " " + strings.Join(strings.Fields(strings.NewReplacer(",", " ", ".", " ", ";", " ", ":", " ").Replace(payload)), " ") + " "
	for _, form := range []string{noun, noun + "s", noun + "es", strings.TrimSuffix(noun, "y") + "ies"} {
		if strings.Contains(p, " "+form+" ") || strings.Contains(p, " "+form+"'s ") || strings.Contains(p, " "+form+"’s ") {
			return true
		}
	}
	return false
}
