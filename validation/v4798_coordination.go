package validation

import (
	"regexp"
	"strings"

	"github.com/bits-notes/english-arg-validator/validation/lexicon"
)

const v4798GroupingHint = "Parenthesize the affected clause: (A) and (B), both (A) and (B), or either (A) or (B)."

// Unlike the legacy candidate parsers, this scan retains operand parentheses.
// Parentheses around the entire coordination do not group its individual arms.
func v4798CoordinationParts(s string) []string {
	s = folStrip(normalizeClause(s))
	if scopeLiteralAtom(s) {
		return nil // quoted payloads have no English coordination structure
	}
	s = strings.TrimPrefix(strings.TrimPrefix(s, "both "), "either ")
	depth, start := 0, 0
	quoted, escaped := false, false
	var parts []string
	for i, r := range s {
		if quoted {
			if escaped {
				escaped = false
			} else if r == '\\' {
				escaped = true
			} else if r == '"' {
				quoted = false
			}
			continue
		}
		if r == '"' {
			quoted = true
			continue
		}
		if r == '(' {
			depth++
			continue
		}
		if r == ')' {
			depth--
			continue
		}
		if depth != 0 {
			continue
		}
		width := 0
		if strings.HasPrefix(s[i:], " and ") {
			width = 5
		}
		if strings.HasPrefix(s[i:], " or ") {
			width = 4
		}
		if width > 0 {
			parts = append(parts, strings.Trim(strings.TrimSpace(s[start:i]), ","))
			start = i + width
		}
	}
	if len(parts) == 0 {
		return nil
	}
	return append(parts, strings.TrimSpace(s[start:]))
}

// A positive subject contract: unlisted quantifiers cannot silently acquire
// narrow scope merely because they are absent from a downward-word list.
func (p strictRules) v4799FirstSubjectAllowed(s string) bool {
	if scopeLiteralAtom(s) {
		return true // an explicit opaque atom is not a quantified subject
	}
	// Parts already carry normalized surface text. Do not normalize a second
	// time: postposed conditionals can be moved ahead of their subject.
	w := v4798Words.FindAllString(strings.ToLower(s), -1)
	// "both X and …" / "either X or …": the operator word is not the subject.
	if len(w) > 1 && (w[0] == "both" || w[0] == "either") {
		w = w[1:]
	}
	if len(w) == 0 {
		return false
	}
	if p.v47910QuantifiedSubject(w) {
		return false
	}
	if wordSet("i you he she it we they me him her us them")[w[0]] {
		return true
	}
	// Reuse the definite-NP classifier, including possessives. A determiner
	// alone does not turn a quantity such as "the majority" into a definite.
	if p.v478PPObjectType(w, -1) == "definite" {
		return true
	}
	// A possessive of a definite or a name is definite ("the library's extension", "Bob's dog").
	for i := 0; i < len(w) && i < 4; i++ {
		if strings.HasSuffix(w[i], "'s") || strings.HasSuffix(w[i], "’s") {
			owner := strings.TrimSuffix(strings.TrimSuffix(w[i], "'s"), "’s")
			if (i >= 1 && w[0] == "the") || (i == 0 && (p.vocabulary.has(0, owner) || p.hasSlotName(owner) || lexicon.IsName(owner))) {
				return true
			}
			break
		}
	}
	if len(w) == 1 && len(w[0]) == 1 {
		return true // a propositional letter has no quantified subject
	}
	return !singularClosedWord(w[0]) && !lexicon.IsNameForbidden(w[0]) &&
		(p.vocabulary.has(0, w[0]) || p.hasSlotName(w[0]) || lexicon.IsName(w[0]) || len(w[0]) == 1)
}

func (p strictRules) v4798CoordinationRefused(s string, introduction bool) bool {
	return p.v4798CoordinationRefusedExcept(s, introduction, "")
}

// A cited disjunct with its own adjunct supports both the narrow and wide
// readings of disjunction introduction. The exception is an entire operand,
// never a substring or a relaxation of quantified-subject grouping.
func (p strictRules) v4798CoordinationRefusedExcept(s string, introduction bool, cited string) bool {
	if pair, ok := v4797TransparentBoth(folStrip(normalizeClause(s))); ok {
		// The paired that-markers delimit the two operands structurally.
		s = "(" + pair.left + ") and (" + pair.right + ")"
	}
	parts := v4798CoordinationParts(s)
	if len(parts) == 0 {
		return false
	}
	// Conditional operands have no first-clause subject at this level; the
	// ordinary-if gate owns their existing refusal and diagnostic.
	conditionalFirst := false
	for _, prefix := range []string{"if ", "unless ", "whenever ", "when "} {
		conditionalFirst = conditionalFirst || strings.HasPrefix(parts[0], prefix)
	}
	if !conditionalFirst && !(strings.HasPrefix(parts[0], "(") && v479WholeGroup(parts[0])) && !p.v4799FirstSubjectAllowed(parts[0]) {
		return true
	}
	for i, part := range parts {
		if strings.HasPrefix(part, "(") && v479WholeGroup(part) {
			if p.v4798CoordinationRefused(part, introduction) {
				return true
			}
			continue
		}
		if p.v47910EmbeddedClause(part) {
			return true
		}
		// Only the LAST operand's trailing adjunct can scope over the whole coordination; an earlier operand's PP is
		// followed by "and/or …" (design review, v47.9.8).
		if introduction && i < len(parts)-1 && p.v4798NestedGroupRefused(part) {
			return true // a non-last operand's own nested groups are still checked
		}
		// The cited-disjunct exemption (D2) holds only for upward-monotone place/time tails; a causal or other tail
		// ("because Carol sings") still needs grouping (design review, r16 claude/007).
		if introduction && i == len(parts)-1 && (part != cited || !p.v4799PlaceTimeTail(part)) && (p.v4798TrailingAdjunct(part) || v4799ClauseTail.MatchString(part)) {
			return true
		}
	}
	return false
}

// A subordinate-clause tail ("… because Carol sings") can take the whole coordination.
var v4799ClauseTail = regexp.MustCompile(`(?i)\s(because|since|although|though|while|whereas|unless|so that|in order to|for the sake of)\s`)

// v4799PlaceTimeTail: the operand ends in a place/time PP that passes the allowlist, or a bare locative/temporal adverb.
func (p strictRules) v4799PlaceTimeTail(s string) bool {
	w := v4798Words.FindAllString(strings.ToLower(s), -1)
	if len(w) < 2 {
		return false
	}
	if p.v47910ModifiedTail(w) {
		return false
	}
	// Positive: the tail must be BARE (design review, r17 OD). Before the tail there is only the head verb, or a plain
	// predicate with no adverb of any kind.
	head := p.v47910PredicateHead(w)
	bare := func(end int) bool {
		if head >= end {
			return false
		}
		if end == head+1 {
			return true
		}
		pred := w[head:end]
		for _, x := range pred {
			if v479DegreeAdverbs[x] || strings.HasSuffix(x, "ly") {
				return false
			}
		}
		return p.v4798PlainPredicate(pred)
	}
	if v4798LocativeAdverbs[w[len(w)-1]] || wordSet("today tomorrow yesterday tonight now then")[w[len(w)-1]] {
		return bare(len(w) - 1)
	}
	for i := len(w) - 2; i >= 1; i-- {
		if v478PPStart(w, i) {
			return v478LocativeTemporal[w[i]] && p.v4796PlaceTimeObject(w[i+1:]) && bare(i)
		}
	}
	return false
}

// v4798NestedGroupRefused checks only the parenthesized groups inside an operand (not the operand's own tail).
func (p strictRules) v4798NestedGroupRefused(s string) bool {
	depth, start := 0, 0
	for i, r := range s {
		switch r {
		case '(':
			if depth == 0 {
				start = i
			}
			depth++
		case ')':
			depth--
			if depth == 0 && p.v4798CoordinationRefused(s[start:i+1], true) {
				return true
			}
		}
	}
	return false
}

func (p strictRules) v4798TrailingAdjunct(s string) bool {
	// A grouped operand in a comma-separated n-ary list keeps its own tails.
	// Still inspect any coordination nested inside that group.
	var surface strings.Builder
	depth, start := 0, 0
	for i, r := range s {
		if r == '(' {
			if depth == 0 {
				start = i
			}
			depth++
			continue
		}
		if r == ')' {
			depth--
			if depth == 0 && p.v4798CoordinationRefused(s[start:i+1], true) {
				return true
			}
			continue
		}
		if depth == 0 {
			surface.WriteRune(r)
		}
	}
	w := v4798Words.FindAllString(surface.String(), -1)
	if p.v47910ModifiedTail(w) {
		return true
	}
	// Locate a finite predicate after a subject. Prefer copulas over noun/verb
	// homographs in the subject, as the existing place/ET scanner does.
	head := -1
	for i := 1; i < len(w); i++ {
		if v479Copulas[w[i]] {
			head = i
			break
		}
	}
	if head < 0 {
		for i := 1; i < len(w); i++ {
			if p.v479Verb(w[i], 0) {
				head = i
				break
			}
		}
	}
	if head < 0 {
		return false
	}
	for i := head + 1; i+1 < len(w); i++ {
		if !v478PPStart(w, i) {
			continue
		}
		// Governed arguments and nominal complements are not trailing adjuncts.
		if v478GovernedPP[w[i-1]+":"+w[i]] || p.v478NonAdverbialPP(w, i, head) {
			continue
		}
		// A passive by-agent is an argument, not a trailing adjunct ("is signed by Mira").
		if w[i] == "by" && v479Participle(w[i-1]) {
			continue
		}
		if i > head+1 && (w[i] == "of" || w[i] == "about") && p.isSingularNoun(w[i-1]) && !p.v479Verb(w[i-1], 0) {
			continue
		}
		if w[i] == "to" && i > head && (w[i-1] == "identical" || v479InfinitiveVerbs[w[i-1]] || v478InfinitiveGovernors[w[i-1]]) {
			continue
		}
		return true
	}
	if len(w) > head+1 {
		last := w[len(w)-1]
		adverb := ambAdvs[last] || v477PositiveAdverbs[last] || v477OtherAdverbs[last] || frameSentenceAdverbs[last] || v477Manner(last) || v4794ScaffoldAdverbs[last] || wordSet("here there now then tonight abroad upstairs downstairs fast hard straight")[last]
		end := len(w) - 1
		for end > head+1 && v479DegreeAdverbs[w[end-1]] {
			end--
		}
		predicate := w[head:end]
		// The ET ruling on will must not relax coordination's existing tail
		// guard: a future predicate can still carry a trailing adjunct.
		for len(predicate) > 0 && predicate[0] == "will" {
			predicate = predicate[1:]
		}
		return adverb && p.v4798PlainPredicate(predicate)
	}
	return false
}

func v4798CoordinationCheck(c NumberedArgumentStep, steps map[int]NumberedArgumentStep, base string) bool {
	p := allStrictRules()
	p.vocabulary = c.vocabulary
	p.slotNames = schematicNameEvidence(steps)
	switch base {
	case "disjunction introduction":
		if len(c.Citations) == 1 {
			cited := folStrip(normalizeClause(steps[c.Citations[0]].Statement))
			return p.v4798CoordinationRefusedExcept(c.Statement, true, cited)
		}
		return p.v4798CoordinationRefused(c.Statement, true)
	case "conjunction introduction", "n-ary conjunction introduction":
		return p.v4798CoordinationRefused(c.Statement, true)
	case "conjunction elimination", "disjunctive syllogism", "proof by cases":
		for _, id := range c.Citations {
			if p.v4798CoordinationRefused(steps[id].Statement, false) {
				return true
			}
		}
	}
	return false
}
