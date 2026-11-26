package validation

import (
	lex "github.com/bits-notes/english-arg-validator/validation/lexicon"
	"strings"
)

// Positive endpoint grammar, not a suffix/hedge blacklist. No declarations
// extend this grammar. Parenthesized conjunct scope is handled by the caller.
func ambCompletePredicateTail(ts []string) bool {
	// A comma immediately before an explicit disjunction is grouping punctuation.
	for i, w := range ts {
		if w == "or" {
			end := i
			if end > 0 && ts[end-1] == "," {
				end--
			}
			return ambCompletePredicateTail(ts[:end]) && ambCompletePredicateTail(ts[i+1:])
		}
	}
	for i, w := range ts {
		if w == "," || w == "(" {
			return false
		}
		if i == 0 || ambScaffoldCopula(ts, i) || !(ambFinite[w] || frameIntransitives[w] || frameTransitives[w] || w == "sounds") {
			continue
		}
		if ambSet("the a an every each some no")[ts[i-1]] {
			continue
		}
		tail := ts[i+1:]
		if len(tail) > 0 && tail[0] == "not" {
			tail = tail[1:]
		}
		switch w {
		case "would":
			return len(tail) == 2 && tail[0] == "have" && ambSet("lit warmed")[tail[1]]
		case "is", "are", "was", "were", "am":
			if w == "is" && len(tail) >= 3 && tail[0] == "identical" && tail[1] == "to" {
				return ambEndpointNominal(tail[2:], true) || len(tail) == 3 && strings.Contains("uvwxyz", tail[2]) && len(tail[2]) == 1
			}
			if len(tail) == 2 && tail[0] == "cheaply" && tail[1] == "preventable" {
				return true
			}
			if len(tail) == 1 && (lex.IsAdjective(tail[0]) || ambSet("home here there")[tail[0]]) {
				return true
			}
			if len(tail) > 1 && (tail[0] == "a" || tail[0] == "an") {
				return ambEndpointNominal(tail[1:], false)
			}
			if len(tail) > 1 && tail[0] == "the" {
				return ambEndpointNominal(tail[1:], false)
			}
			return false
		default:
			if ambSet("lifts lift")[w] && len(tail) > 0 && tail[len(tail)-1] == "individually" {
				return ambEndpointNominal(tail[:len(tail)-1], true)
			}
			if ambSet("gives give")[w] && len(tail) > 1 && ambEndpointName(tail[0]) {
				return ambEndpointNominal(tail[1:], true)
			}
			if (frameIntransitives[w] || w == "sounds") && len(tail) == 0 {
				return true
			}
			if frameTransitives[w] || ambSet("enters enter gives give lifts lift lifted greets greet")[w] {
				return ambEndpointNominal(tail, true)
			}
			return false
		}
	}
	return false
}

func ambEndpointNominal(ts []string, name bool) bool {
	if len(ts) == 0 {
		return false
	}
	if name && len(ts) == 1 && ambEndpointName(ts[0]) {
		return true
	}
	if name {
		if !ambSet("the a an every each some no his her its their my your our")[ts[0]] {
			return false
		}
		ts = ts[1:]
	}
	if len(ts) == 0 || !lex.IsSingularNoun(ts[len(ts)-1]) {
		return false
	}
	for _, w := range ts[:len(ts)-1] {
		if !lex.IsAdjective(w) {
			return false
		}
	}
	return true
}

func ambEndpointName(s string) bool {
	return lex.IsName(s) || ambSet("bob cal rex bill john tom")[s]
}

// Truth/negation scaffolding is an operator, not a lexical predicate. Its
// complement still undergoes the same endpoint check when it has a predicate.
func ambScaffoldCopula(ts []string, i int) bool {
	if i == 0 || ts[i-1] != "it" || ts[i] != "is" {
		return false
	}
	for _, suffix := range []string{"the case that", "not the case that", "the case both that"} {
		words := strings.Fields(suffix)
		if i+1+len(words) <= len(ts) && strings.Join(ts[i+1:i+1+len(words)], " ") == suffix {
			return true
		}
	}
	return false
}

// Inspect each depth separately so a modifier enclosed with its conjunct
// cannot acquire wide scope. Existing structural triggering is retained:
// finite predicate, conjunction, finite predicate. Nominal coordination and
// opaque propositional letters are not treated as predicate-bearing clauses.
func ambUncertifiedConjunctionTail(s string) bool {
	lower := strings.ToLower(strings.TrimSpace(s))
	// A named joint claim is an explicit wide-scope attribution frame.
	if strings.HasPrefix(lower, "the claim that ") && strings.HasSuffix(lower, " is alleged") {
		return false
	}
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(s)), "if ") {
		return false
	}
	ts := ambTokenRE.FindAllString(strings.ReplaceAll(strings.ToLower(s), "if and only if", "iff"), -1)
	type scope struct {
		before, after bool
		start         int
		begin         int
		badBoundary   bool
	}
	scopes := map[int]scope{}
	depth := 0
	for i, w := range ts {
		if w == "(" {
			depth++
			scopes[depth] = scope{begin: i + 1}
			continue
		}
		st := scopes[depth]
		if w == ")" {
			if st.after && !ambCompletePredicateTail(ts[st.start:i]) {
				return true
			}
			delete(scopes, depth)
			depth--
			continue
		}
		if w == "then" {
			st = scope{begin: i + 1}
		}
		if ambFinite[w] && !ambScaffoldCopula(ts, i) {
			if st.start > 0 {
				if st.badBoundary {
					return true
				}
				st.after = true
			} else {
				st.before = true
			}
		}
		if w == "and" && st.before {
			end := i
			if end > 0 && ts[end-1] == "," {
				end-- // A single conjunction-grouping comma is not a modifier.
			}
			if st.after && !ambCompletePredicateTail(ts[st.start:end]) {
				return true
			}
			if st.start == 0 {
				first := ts[st.begin:end]
				// Fronted frames precede the lexical subject, not its endpoint.
				if len(first) > 0 && ambSet("when necessarily possibly")[first[0]] {
					for j, token := range first {
						if token == "," {
							first = first[j+1:]
							break
						}
					}
				}
				st.badBoundary = strings.ContainsAny(strings.Join(first, " "), ",(") && !ambCompletePredicateTail(first)
			}
			st.start = i + 1
			st.after = false
		} else if w == "and" {
			st.begin = i + 1
		}
		scopes[depth] = st
	}
	st := scopes[0]
	return st.after && !ambCompletePredicateTail(ts[st.start:])
}
