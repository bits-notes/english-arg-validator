package validation

import "strings"

// Lexical categories are unions, not priority lists. Multiword declarations can
// create genuinely different term boundaries; count complete derivations.
type strictTermReading struct{ term, rest string }

func (g strictGrammar) terms(s string, scope []strictBinder) ([]strictTermReading, error) {
	term, rest, e := g.term(s, scope)
	if e != nil {
		return nil, e
	}
	out := []strictTermReading{{term, rest}}
	words := strings.Fields(s)
	if words[0] == "the" || words[0] == "that" {
		for _, noun := range g.nounPrefixes(words[1:]) {
			t := "the_" + noun
			if words[0] == "the" {
				for _, b := range scope {
					if b.noun == noun { // v48.3 item 15: "the N" under an N-binder is ambiguous
						return nil, &strictError{"strict.ambiguous", "“the " + noun + "” inside the scope of a “" + noun + "” binder could be the bound " + noun + " or another one; write “that " + noun + "” for the bound one, or use a distinct noun or a name"}
					}
				}
			}
			if words[0] == "that" {
				t = ""
				for i := len(scope) - 1; i >= 0; i-- {
					if scope[i].noun == noun {
						t = scope[i].variable
						break
					}
				}
			}
			if t != "" && t != term {
				out = append(out, strictTermReading{t, strings.TrimSpace(strings.TrimPrefix(s, words[0]+" "+noun))})
			}
		}
		return out, nil
	}
	for i := 1; i <= len(words); i++ {
		name := strings.Join(words[:i], " ")
		if name != term && g.name(name) {
			out = append(out, strictTermReading{name, strings.Join(words[i:], " ")})
		}
	}
	return out, nil
}
func strictOne(rs []strictReading) (strictReading, error) {
	if len(rs) > 1 {
		return strictFail("ambiguous", "Use distinct one-word Names: Alice, David; or seal the statement as \"TEXT\" to fix its reading.")
	}
	if len(rs) == 0 {
		return strictFail("parse", "Bob is happy; Bob [predicate]; or \"TEXT\".")
	}
	return rs[0], nil
}
func (g strictGrammar) simpleClause(s string, scope []strictBinder) (strictReading, error) {
	terms, e := g.terms(s, scope)
	if e != nil {
		return strictReading{}, e
	}
	var readings []strictReading
	var chosen strictGrammar
	for _, term := range terms {
		b := g.branch()
		r, err := b.vp(term.term, term.rest, scope)
		if err != nil {
			if se, ok := err.(*strictError); ok && se.rule == "strict.ambiguous" {
				return r, err
			}
			if e == nil {
				e = err
			}
			continue
		}
		r.canonical = strictTermCanonical(term.term, scope) + " " + r.canonical
		readings = append(readings, r)
		chosen = b
	}
	if len(readings) == 0 {
		return strictReading{}, strictNounHint(s, e)
	}
	if len(readings) == 1 {
		g.adopt(chosen)
	}
	return strictOne(readings)
}
func strictPredicate(symbol, canonical, tail string, terms []string, negative bool) strictReading {
	if tail != "" {
		symbol += " " + tail
		canonical += " " + tail
	}
	f := &folFormula{op: "atom", symbol: symbol, terms: terms}
	if negative {
		f = fol("not", f)
	}
	return strictReading{f, canonical}
}
func (g strictGrammar) verbRemainder(subject, symbol, canonical, rest string, scope []strictBinder, negative bool) (strictReading, error) {
	if rest == "" {
		return strictPredicate(symbol, canonical, "", []string{subject}, negative), nil
	}
	var readings []strictReading
	if g.tail(rest) {
		readings = append(readings, strictPredicate(symbol, canonical, rest, []string{subject}, negative))
	}
	ts, e := g.terms(rest, scope)
	for _, term := range ts {
		if term.rest == "" || g.tail(term.rest) {
			readings = append(readings, strictPredicate(symbol, canonical+" "+strictTermCanonical(term.term, scope), term.rest, []string{subject, term.term}, negative))
		}
	}
	if len(readings) > 0 {
		return strictOne(readings)
	}
	if e != nil && !strictTailStart(strings.Fields(rest)[0]) {
		return strictReading{}, e
	}
	return strictFail("unsupported", "Bob ["+canonical+" "+rest+"]; or \"TEXT\".")
}
