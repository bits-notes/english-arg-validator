package validation

import "strings"

var v4794FrameHeads = wordSet("eyes judgment opinion estimation view impression illusion average case assumption authority perspective standpoint account")
var v4794FramePPs = []string{"on paper", "in name", "at heart", "in spirit", "in principle", "in theory", "in practice", "in effect", "under the law", "on the books"}

// Check the PP's first nominal head, including possessive source heads.
// Literal locatives (and the ruled surface/abstract/story exceptions) survive.
func v4794FramePP(w []string) bool {
	if len(w) < 2 || !v479NominalPrepositions[w[0]] {
		return false
	}
	s := strings.Join(w, " ")
	for _, phrase := range v4794FramePPs {
		if s == phrase || strings.HasPrefix(s, phrase+" ") {
			return true
		}
	}
	for i := 1; i < len(w); i++ {
		if strings.HasPrefix(strings.Join(w[i:], " "), "point of view") {
			return true
		}
		if v479NominalPrepositions[w[i]] {
			break
		}
		if v4794FrameHeads[w[i]] {
			return true
		}
	}
	return false
}

func v4794HasFramePP(w []string) bool {
	for i := range w {
		if v4794FramePP(w[i:]) {
			return true
		}
	}
	return false
}

var v4794ScaffoldAdverbs = wordSet("quickly slowly quietly loudly early late well badly alone together daily weekly")

// The main predicate is outside the relative scaffold. Use the universal
// parser's subject boundary so its copula cannot be swallowed as a tail.
func (p strictRules) v4794ScaffoldRestrictorRefused(s string) bool {
	for _, c := range universalCandidates(normalizeClause(s)) {
		for _, marker := range []string{" who is such that that ", " that is such that that ", " which is such that that "} {
			class, body, ok := strings.Cut(c.left, marker)
			if !ok || !strings.HasPrefix(body, class+" ") {
				continue
			}
			if !p.v4792ScaffoldPredicate(v477Words.FindAllString(strings.TrimPrefix(body, class+" "), -1)) {
				return true
			}
		}
	}
	return false
}
