package validation

import (
	"strings"
	"unicode"
)

func strictWordReason(word string) string {
	for _, r := range word {
		if unicode.IsDigit(r) {
			return "numeral"
		}
	}
	if wordSet("one two three four five six seven eight nine ten")[word] {
		return "numeral"
	}
	if word == "that" {
		return "that-clause"
	}
	if strictQuantifier(word) {
		return "quantifier in an unsupported position"
	}
	if strictAttitudes[word] || bindingAttitude.MatchString(word) {
		return "attitude predicate"
	}
	if strictScopeWords[word] || strictUnsupported(word) {
		return "scope-bearing or unsupported word"
	}
	return "word not licensed in this position"
}

// This fallback is only for old schematic hints. Production-specific errors
// supply their exact token before reaching it.
func (g strictGrammar) problemHint(s string) string {
	words := strings.Fields(strictNormalize(s))
	for _, word := range words {
		if strictUnsupported(word) || strictScopeWords[word] && !wordSet("if then that not")[word] {
			return "Unsupported word “" + word + "”: " + strictWordReason(word) + "; seal the statement: \"" + s + "\""
		}
	}
	word := "end of statement"
	if len(words) > 0 {
		word = words[len(words)-1]
	}
	return "Unsupported token “" + word + "”: no complete strict production; seal the statement: \"" + s + "\""
}

func strictNounHint(s string, e error) error {
	se, ok := e.(*strictError)
	if !ok || se.rule != "strict.unknown_word" || !strings.Contains(se.hint, "Verbs:") {
		return e
	}
	words := strings.Fields(s)
	if len(words) < 3 || !(strictQuantifier(words[0]) || words[0] == "the" || words[0] == "that") {
		return e
	}
	end := 1
	for end < len(words) && end <= 4 && !wordSet("is was does did")[words[end]] {
		end++
	}
	if end <= 2 {
		return e
	}
	noun := strings.Join(words[1:end], " ")
	return &strictError{se.rule, "Unrecognized noun/verb boundary at “" + words[end-1] + "”; if this is a compound noun, declare Nouns: " + noun + "; or seal \"" + s + "\""}
}
