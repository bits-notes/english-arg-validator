package validation

import (
	lex "github.com/bits-notes/english-arg-validator/validation/lexicon"
	"strings"
	"unicode"
	"unicode/utf8"
)

const v4797FictionHint = "fiction/work frame: not supported yet; state the claim inside the frame as its own premise."

// Preserve spelling here: a name used before a nominal head is a setting
// frame, while the same name after relational of/about is not.
func (p strictRules) v4797PrenominalFrame(s string) bool {
	w := v477Words.FindAllString(s, -1)
	for i := 0; i < len(w); i++ {
		lower := strings.ToLower(w[i])
		start := -1
		if lower == "every" {
			start = i + 1
		}
		if v479Copulas[lower] && i+1 < len(w) && (strings.EqualFold(w[i+1], "a") || strings.EqualFold(w[i+1], "an") || strings.EqualFold(w[i+1], "the")) {
			start = i + 2
		}
		if start < 0 {
			continue
		}
		for j := start; j+1 < len(w); j++ {
			word, next := strings.ToLower(w[j]), strings.ToLower(w[j+1])
			// Stop at a clause boundary or function word ("then", "and", "if"), so the
			// scan never reaches a later clause's subject ("… surface, then X will …").
			if framePrepositions[word] || v479Copulas[word] || v4793FunctionWords[word] {
				break
			}
			first, _ := utf8.DecodeRuneInString(w[j])
			// Gazetteer/declaration entries can be multiword names. Match the
			// whole prefix before its nominal head, not just its final token.
			placeEnd := -1
			if unicode.IsUpper(first) {
				for end := j + 1; end < len(w); end++ {
					name := strings.ToLower(strings.Join(w[j:end], " "))
					if (lex.IsPlace(name) || p.vocabulary.has(4, name)) && (p.isSingularNoun(strings.ToLower(w[end])) || p.isPluralMassNoun(strings.ToLower(w[end]))) {
						placeEnd = end
					}
					r, _ := utf8.DecodeRuneInString(w[end])
					if !unicode.IsUpper(r) {
						break
					}
				}
			}
			if placeEnd >= 0 {
				j = placeEnd - 1
				continue
			}
			// A modal or other function word ("will", "can") is never the nominal head.
			if unicode.IsUpper(first) && !v4793FunctionWords[next] && (p.isSingularNoun(next) || p.isPluralMassNoun(next)) {
				if !lex.IsPlace(word) && !p.vocabulary.has(4, word) {
					return true
				}
				continue
			}
			if !p.isAdjective(word) && (p.isSingularNoun(word) || p.isPluralMassNoun(word)) {
				break
			}
			if !p.isAdjective(word) && !p.isSingularNoun(word) && !p.isPluralMassNoun(word) && !unicode.IsUpper(first) {
				break
			}
		}
	}
	return false
}

// Locate a non-place capitalized name inside a locative object. Relational
// of/about alone never activates this diagnostic, and declared places retain
// their literal-location contract.
func (p strictRules) v4797FictionPlaceFrame(s string) bool {
	w := v477Words.FindAllString(s, -1)
	for i := 0; i+1 < len(w); i++ {
		prep := strings.ToLower(w[i])
		if !v478LocativeTemporal[prep] {
			continue
		}
		switch prep {
		case "before", "after", "during", "until", "since":
			continue
		}
		j := i + 1
		if strings.EqualFold(w[j], "the") {
			j++
		}
		if j >= len(w) {
			continue
		}
		start := j
		for j < len(w) {
			first, _ := utf8.DecodeRuneInString(w[j])
			if !unicode.IsUpper(first) {
				break
			}
			j++
		}
		if j == start {
			continue
		}
		name := strings.ToLower(strings.Join(w[start:j], " "))
		if !lex.IsPlace(name) && !p.vocabulary.has(4, name) && !v478CalendarNames[name] {
			return true
		}
	}
	return false
}
