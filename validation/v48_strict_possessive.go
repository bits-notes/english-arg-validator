package validation

import "strings"

// Possession is an opaque predicate spelling about its possessor, not a
// function term or an existential claim about the possessed object.
func (g strictGrammar) possessive(s string, scope []strictBinder) (strictReading, error, bool) {
	at := strings.Index(s, "'s ")
	width := len("'s ")
	if at < 0 {
		at = strings.Index(s, "’s ")
		width = len("’s ")
	}
	if at < 0 {
		return strictReading{}, nil, false
	}
	owner := s[:at]
	words := strings.Fields(owner)
	if len(words) == 0 {
		return strictReading{}, nil, false
	}
	if strictQuantifier(words[0]) || wordSet("nobody everybody somebody anybody everyone someone anyone no one")[words[0]] {
		r, e := strictFail("unsupported", "Unsupported word “"+words[0]+"”: possessive of a quantifier; seal the whole statement: \""+s+"\"")
		return r, e, true
	}
	// An apostrophe inside the VP (including a frame PP) belongs to that VP.
	b := g.branch()
	term, rest, e := b.term(owner, scope)
	if e != nil || rest != "" || strings.HasPrefix(owner, "that ") {
		return strictReading{}, nil, false
	}
	tail := s[at+width:]
	var rs []strictReading
	var chosen strictGrammar
	var first error
	for _, noun := range g.nounPrefixes(strings.Fields(tail)) {
		c := b.branch()
		if e := c.use(noun, "noun"); e != nil {
			first = e
			continue
		}
		vp := strings.TrimSpace(strings.TrimPrefix(tail, noun))
		r, e := c.vp(term, vp, scope)
		if e != nil {
			if first == nil {
				first = e
			}
			continue
		}
		f := r.f
		negative := f.op == "not"
		if negative {
			f = f.children[0]
		}
		if f.op != "atom" || strictSealedSymbol(f.symbol) {
			continue
		}
		symbol := "'s " + noun + " " + f.symbol
		for _, object := range f.terms[1:] {
			symbol += " " + strictTermCanonical(object, scope)
		}
		atom := &folFormula{op: "atom", symbol: symbol, terms: []string{term}}
		if negative {
			atom = fol("not", atom)
		}
		rs = append(rs, strictReading{atom, strictTermCanonical(term, scope) + "'s " + noun + " " + r.canonical})
		chosen = c
	}
	if len(rs) == 1 {
		g.adopt(chosen)
		return rs[0], nil, true
	}
	if len(rs) > 1 {
		r, e := strictOne(rs)
		return r, e, true
	}
	if first != nil {
		return strictReading{}, first, true
	}
	r, e := strictFail("unknown_word", "Unsupported possessed noun “"+strings.Fields(tail)[0]+"”; declare it with Nouns: or seal \""+s+"\"")
	return r, e, true
}
