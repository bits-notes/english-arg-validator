package validation

import (
	lex "github.com/bits-notes/english-arg-validator/validation/lexicon"
	"strings"
)

// Ruling 5d examines the subject relative only. Preserve raw offsets because
// one balanced group immediately after the marker supplies explicit scope.
func (p strictRules) v479RelativeRestrictorIndefinite(s string) bool {
	s = normalizeClause(s)
	loc := v477Words.FindAllStringIndex(s, -1)
	w, end, _ := p.v477Subject(s)
	if end == 0 {
		return false
	}
	for i := end; i < len(w); i++ {
		marker := w[i]
		if marker != "who" && marker != "that" && marker != "which" && marker != "whom" {
			if p.v479Verb(marker, 0) {
				return false
			}
			continue
		}
		raw := strings.TrimSpace(s[loc[i][1]:])
		if _, ok := p.v479RestrictorGroup(raw); ok {
			return false
		}
		body := w[i+1:]
		for j := 1; j < len(body); j++ {
			if !p.v479Verb(body[j], 0) {
				continue
			}
			clause := body[:j]
			if p.v479Relative(marker, clause, 0) || p.v479RelativeClause(clause, 0) {
				return p.v479RelativeBodyIndefinite(clause)
			}
		}
		return false
	}
	return false
}

func (p strictRules) v479RelativeBodyIndefinite(w []string) bool {
	for _, word := range w {
		if word == "a" || word == "an" || word == "some" {
			return true
		}
	}
	seenVerb := false
	for i := 0; i < len(w); i++ {
		word := w[i]
		if v479AgentDeterminers[word] || strings.HasSuffix(word, "'s") || strings.HasSuffix(word, "’s") || v477Numeral(word) {
			if n := p.v479NP(w[i:], "", 0); n > 0 {
				i += n - 1
				continue
			}
		}
		if !seenVerb && p.v479Verb(word, 0) {
			seenVerb = true
			continue
		}
		if p.hasSlotName(word) || lex.IsName(word) || singularClosedWords[word] {
			continue
		}
		if p.isSingularNoun(word) && !lex.IsMassNoun(word) && !p.v479Adjective(word) {
			return true
		}
	}
	return false
}
