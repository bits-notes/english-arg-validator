package validation

import "strings"

var v4793QuantityWords = wordSet("exactly just only single every all each some most many few several no least couple pair handful dozen dozens")

func v4793Quantity(w []string) bool {
	for i, word := range w {
		if v4793QuantityWords[word] || v477Numeral(word) || word == "number" && i+1 < len(w) && w[i+1] == "of" {
			return true
		}
	}
	return false
}

// Closed extensional list: lexical POS evidence alone cannot certify a passive.
// The -ed classifier excludes non-participles such as red (v479NotParticiple). Permitted and
// regulated preserve existing fixtures; bounded is required by the ruled
// finite-region target. All remaining entries come from the explicit list.
var v4794ExtensionalParticiples = wordSet("praised greeted admitted seen heard hired chased courted summoned paid thanked hit helped visited called met taught accredited approved labelled labeled esteemed envied admired recommended missed feared believed invented recognized described worshipped worshiped ordered retracted permitted regulated bounded")

func (p strictRules) v4793OpaqueUniversal(s string) bool {
	w, end, _ := p.v477Subject(s)
	if end == 0 {
		return false
	}
	if boundary := p.v4794NarrowRestrictorEnd(s); boundary > 0 {
		end = boundary
	}
	if i := strings.Index(strings.ToLower(s), " is such that "); i >= 0 {
		head := strings.TrimSpace(strings.ToLower(s[:i]))
		body := strings.ToLower(s[i+len(" is such that "):])
		class := strings.TrimPrefix(head, "every ")
		if !strings.HasPrefix(body, "that "+class+" ") {
			return false
		}
		w = v477Words.FindAllString(strings.TrimPrefix(body, "that "+class+" "), -1)
		end = 0
	}
	if end+1 >= len(w) || !v479Copulas[w[end]] {
		return false
	}
	i := end + 1
	if w[i] == "not" {
		i++
	}
	if i >= len(w) {
		return false
	}
	// A by-agent surface is passive even when the old -ed/adjective
	// classifier misses an irregular participle (for example, sung).
	if !v479Participle(w[i]) && !(i+1 < len(w) && w[i+1] == "by") {
		return false
	}
	return !v4794ExtensionalParticiples[w[i]]
}
