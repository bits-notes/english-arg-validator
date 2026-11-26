package validation

import (
	"regexp"
	"strings"
)

// ET is a positive surface contract. Only the two exact transparent truth
// frames may wrap a plain clause; the standard outer negation is structural.
// Unknown it-frames and all that embeddings fail without enumerating phrases.
var v4797ETEmbedding = regexp.MustCompile(`\b(that|it)\b`)

func v4797ETPlain(s string, depth int) bool {
	p := allStrictRules()
	p.slotNames = schematicNameEvidence(map[int]NumberedArgumentStep{1: {Number: 1, Statement: "it is true that " + s}})
	return p.v4797ETPlain(s, depth)
}

func (p strictRules) v4797ETPlain(s string, depth int) bool {
	if depth > 32 {
		return false
	}
	s = folStrip(strings.ToLower(strings.TrimSpace(expandGateContractions(s))))
	for _, prefix := range []string{"it is not the case that ", "it is true that ", "it is the case that "} {
		if strings.HasPrefix(s, prefix) {
			if prefix == "it is not the case that " && !p.v4797ETPPPlain(s[len(prefix):], depth+1) {
				return false
			}
			return p.v4797ETPlain(s[len(prefix):], depth+1)
		}
	}
	if pair, ok := v4797TransparentBoth(s); ok {
		return p.v4797ETPlain(pair.left, depth+1) && p.v4797ETPlain(pair.right, depth+1)
	}
	// Weather "it" ("it rains", "it is snowing") is an expletive plain clause, not an it-frame.
	if strings.HasPrefix(s, "it ") && !v4797WeatherIt.MatchString(s) {
		return false
	}
	if pairs := biconditionalCandidates(s); len(pairs) > 0 {
		for _, pair := range pairs {
			if !p.v4797ETPPPlain(pair.left, depth+1) || !p.v4797ETPPPlain(pair.right, depth+1) || !p.v4797ETPlain(pair.left, depth+1) || !p.v4797ETPlain(pair.right, depth+1) {
				return false
			}
		}
		return true
	}
	// A conditional contributes its consequent. The denied premise/conclusion
	// is checked independently; an opaque antecedent alone is not an ET veto.
	if pairs := condPair(s); len(pairs) > 0 {
		for _, pair := range pairs {
			if !p.v4797ETPPPlain(pair.left, depth+1) || !p.v4797ETPPPlain(pair.right, depth+1) || !p.v4797ETPlain(pair.right, depth+1) {
				return false
			}
		}
		return true
	}
	for _, pairs := range [][]clausePair{disjunctionCandidates(s), conjunctionCandidates(s)} {
		if len(pairs) > 0 {
			for _, pair := range pairs {
				if !p.v4797ETPlain(pair.left, depth+1) || !p.v4797ETPlain(pair.right, depth+1) {
					return false
				}
			}
			return true
		}
	}
	return !v4797ETEmbedding.MatchString(strings.TrimPrefix(s, "it ")) && p.v4798PlainClause(s)
}

// Weather "it": a whole clause that is only an expletive weather predication (the pronoun-check allowlist's verbs).
var v4797WeatherIt = regexp.MustCompile(`^it ((rains|snows|hails|drizzles|pours|sleets|thunders)|is (raining|snowing|hailing|drizzling|pouring|sleeting|thundering))\.?$`)

// PP scope is checked in antecedents too, independently of the ET opacity
// policy. Use the evaluation-local vocabulary so Places: remains effective.
func (p strictRules) v4797ETPPPlain(s string, depth int) bool {
	if depth > 32 {
		return false
	}
	s = folStrip(strings.ToLower(strings.TrimSpace(expandGateContractions(s))))
	if pair, ok := v4797TransparentBoth(s); ok {
		return p.v4797ETPPPlain(pair.left, depth+1) && p.v4797ETPPPlain(pair.right, depth+1)
	}
	for _, prefix := range []string{"it is not the case that ", "it is true that ", "it is the case that "} {
		if strings.HasPrefix(s, prefix) {
			return p.v4797ETPPPlain(s[len(prefix):], depth+1)
		}
	}
	for _, pairs := range [][]clausePair{biconditionalCandidates(s), condPair(s), disjunctionCandidates(s), conjunctionCandidates(s)} {
		if len(pairs) > 0 {
			for _, pair := range pairs {
				if !p.v4797ETPPPlain(pair.left, depth+1) || !p.v4797ETPPPlain(pair.right, depth+1) {
					return false
				}
			}
			return true
		}
	}
	w := v477Words.FindAllString(s, -1)
	// A bare particle ("the switch is up") is not a PP with an object.
	hasPP := false
	for i := 1; i+1 < len(w); i++ {
		hasPP = hasPP || v478PPStart(w, i)
	}
	if !hasPP {
		return true
	}
	// Prefer a copula to subject noun/verb homographs such as "switch".
	for i := 1; i < len(w); i++ {
		if v479Copulas[w[i]] {
			return !p.v4797PredicatePPRefused(w[i:], true)
		}
	}
	for i := 1; i < len(w); i++ {
		if v479Copulas[w[i]] || p.v479Verb(w[i], 0) {
			return !p.v4797PredicatePPRefused(w[i:], true)
		}
	}
	return true
}

// Only the exact both-that conjunction wrapper is transparent. Split outside
// grouping so a conjunction nested in an operand is checked recursively.
func v4797TransparentBoth(s string) (clausePair, bool) {
	const prefix = "it is the case both that "
	const separator = ", and that "
	if !strings.HasPrefix(s, prefix) {
		return clausePair{}, false
	}
	body := s[len(prefix):]
	depth := 0
	for i, r := range body {
		if r == '(' {
			depth++
		}
		if r == ')' {
			depth--
		}
		if depth < 0 {
			return clausePair{}, false
		}
		if depth == 0 && strings.HasPrefix(body[i:], separator) {
			left, right := strings.TrimSpace(body[:i]), strings.TrimSpace(body[i+len(separator):])
			if left != "" && right != "" {
				return clausePair{left: left, right: right}, true
			}
		}
	}
	return clausePair{}, false
}
