package validation

import (
	lex "github.com/bits-notes/english-arg-validator/validation/lexicon"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// Closed ambiguity recognizers from the narrowed v47 inventory. Candidate
// relations are unioned; no reading is selected.

var ambTokenRE = regexp.MustCompile(`[A-Za-z]+(?:['’][A-Za-z]+)?|[0-9]+|[(),;]`)

func ambSet(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

var ambPreps = ambSet("to from with for at in on into onto under over through between beside by")
var ambAdvs = ambSet("manually automatically deliberately accidentally quickly slowly carefully yesterday today tomorrow")
var ambFinite = ambSet("recommends is are was were am has have had does do did can could will would shall should must may might sees see saw inserts insert enters enter hits hit runs run sleeps sleep gives give gave waits wait arrives arrive admires admire greets greet likes like reads read lifted lift lifts left leave leaves said says say knows know owns own carries carry purr purrs lifted laughs laugh falls fall carried exist exists sings sing talks talk drinks drink eats eat opens open walks walk buys buy met meets meet accepts accept rejects reject sent sends send funds fund lobbies lobby visits visit works work smiles smile helps help")
var ambNums = ambSet("zero one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty thirty forty fifty sixty seventy eighty ninety hundred thousand million billion dozen")

// Positive, closed distributive predicates; never computed by subtracting from a lexicon.
var ambDistributiveAdjectives = ambSet("happy ready awake asleep present absent tired hungry alive dead alert ill sick healthy conscious unconscious")
var ambContentNouns = ambSet("claim fact idea belief hypothesis thesis proposition statement view possibility")

var ambUnitsOfMeasure = ambSet("kg ton tons kilogram kilograms gram grams pound pounds litre litres liter liters meter meters metre metres")
var ambUniversal = ambSet("every each all everybody everyone everything")
var ambExistential = ambSet("some a an somebody someone something")
var ambRelative = ambSet("who which whom whose")
var ambReNot = regexp.MustCompile(`\b(?:not|no|never|cannot)\b|n't\b`)
var ambReNegQuant = regexp.MustCompile(`\b(?:every|each|all|some|any)\b.*\bnot\b|\bnot\b.*\b(?:every|each|all|some|any)\b`)

// Closed negative-adverb allowlist, restricted to universal-first scopes.
var ambReUniversalNegAdverb = regexp.MustCompile(`^(?:every|each|all)\b.*\b(?:never|rarely|seldom|hardly|scarcely|barely)\b`)

// "hardly any N" (and scarcely/barely any) is a predicate-internal quantity
// determiner, not a sentence adverb; the every-first convention reads it under
// the universal (pb ruling: predicate-internal quantifiers are not holes).
var ambReNegAnyDeterminer = regexp.MustCompile(`\b(?:hardly|scarcely|barely) any\b`)
var ambReNegIndef = regexp.MustCompile(`(?:\b(?:not|no|never|cannot)\b|n['’]t\b).*\b(?:a|an|some|something|someone|somebody)\b`)
var ambReRelCoord = regexp.MustCompile(`\b(?:who|which|that)\b.*\b(?:and|or)\b`)
var ambReSomePlural = regexp.MustCompile(`\bsome\s+([a-z]+)\b`)
var ambReIndef = regexp.MustCompile(`(?:^|\b(?:and|or)\s+)(?:a|an)\s+`)
var ambReComparative = regexp.MustCompile(`\b(?:more|less|better|worse)\s+than\b`)
var ambReNotBecause = regexp.MustCompile(`\bnot\b.*\bbecause\b`)
var ambReSuchOr = regexp.MustCompile(`\bor\b.*\bsuch that\b`)
var ambReNegCoord = regexp.MustCompile(`\bnot\b.*\b(?:and|or)\b`)
var ambStripPrefix = regexp.MustCompile(`(?i)^(?:it is not the case that|it is the case that|necessarily,?|possibly,?)\s+`)

func ambUnits(s string, depth int) []string {
	if depth > 16 {
		return []string{s}
	}
	// Exported recognizer, not a guessed general English clause parser.
	pairs := ConditionalClauses(s)
	if len(pairs) > 0 {
		out := []string{}
		for _, p := range pairs {
			if p[0] != s && p[1] != s && ambBalanced(p[0]) && ambBalanced(p[1]) {
				out = append(out, ambUnits(p[0], depth+1)...)
				out = append(out, ambUnits(p[1], depth+1)...)
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return []string{s}
}
func (policy strictRules) ambDetectFlat(statement string) []string {
	found := map[string]bool{}
	add := func(id string, b bool) {
		if b {
			found["amb."+id] = true
		}
	}
	for _, node := range ambModifierNodes(statement, 0) {
		add("conjunction-modifier", ambTrailingConjunctionModifier(node))
	}
	for _, raw := range ambUnits(statement, 0) {
		s := strings.ToLower(raw)
		// Inspect original scope before stripping canonical wrappers.
		scoped := strings.Contains(s, " is such that ")
		neg := ambReNot.MatchString(s) && !strings.HasPrefix(s, "no ")
		add("collective-plural", policy.ambCountedPlural(s))
		add("quantifier-negation", !scoped && !strings.HasPrefix(s, "not every ") && !strings.HasPrefix(s, "not all ") && !strings.HasPrefix(s, "it is not the case that ") && (ambReNegQuant.MatchString(s) || ambReUniversalNegAdverb.MatchString(ambReNegAnyDeterminer.ReplaceAllString(s, " "))))
		add("negative-indefinite", !policy.ambPredicateNominal(s) && !scoped && !strings.HasPrefix(s, "it is not the case that ") && ambReNegIndef.MatchString(s))
		add("not-because", ambReNotBecause.MatchString(s))
		add("such-that-disjunction", ambReSuchOr.MatchString(s))
		add("negative-coordination", !strings.ContainsAny(s, "()") && !strings.Contains(s, "both ") && !strings.Contains(s, "either ") && ambReNegCoord.MatchString(strings.ReplaceAll(s, "if and only if", "iff")))
		add("comparative-ellipsis", ambComparativeEllipsis(s))
		// Scope traversal has already isolated the residual clause.
		for ambStripPrefix.MatchString(s) {
			s = ambStripPrefix.ReplaceAllString(s, "")
		}
		ts := ambTokenRE.FindAllString(s, -1)
		np := 0
		hasAdv, hasRel := false, false
		for i, w := range ts {
			if ambPreps[w] {
				np++
			}
			if ambAdvs[w] {
				hasAdv = true
			}
			if ambRelative[w] || w == "that" && i > 0 && ts[i-1] != "such" && ts[i-1] != "case" {
				hasRel = true
			}
			digit := len(w) > 0 && w[0] >= '0' && w[0] <= '9'
			if (ambNums[w] || digit) && i+1 < len(ts) && (policy.isPluralMassNoun(ts[i+1]) || ambUnitsOfMeasure[ts[i+1]]) {
				bound := i > 0 && (ts[i-1] == "exactly" || ts[i-1] == "least" || ts[i-1] == "most" || ts[i-1] == "than")
				add("bare-cardinality", !bound)
			}
		}
		add("quantifier-order", ambMixedQuantifiers(s))
		add("connective-grouping", strings.Contains(" "+s+" ", " and ") && strings.Contains(" "+s+" ", " or ") && !strings.ContainsAny(s, "()") && !strings.Contains(" "+s+" ", " both ") && !strings.Contains(" "+s+" ", " either "))
		add("pp-attachment", ambPpAttachment(s))
		add("relative-head", policy.ambRelativeHead(s))
		add("relative-restriction", hasRel && policy.ambRelativeRestriction(s))
		add("relative-coordination", ambRelativeCoordination(s))
		add("adverb-attachment", hasAdv && ambEventVerbs(ts) >= 2)
		add("negative-adjunct", neg && (hasAdv || np > 0))
		add("modal-flavour", ambModalFlavour(raw))
		add("indefinite-generic", ambIndefiniteSubject(s))
		for _, m := range ambReSomePlural.FindAllStringSubmatch(s, -1) {
			add("some-plural", policy.isPluralMassNoun(m[1]) && !lex.IsMassNoun(m[1]))
		}
		// Subject approximation: first closed finite word, preceding NP's final noun.
		vi := -1
		for i, w := range ts {
			if ambFinite[w] {
				vi = i
				break
			}
		}
		if vi > 0 {
			head := ts[vi-1]
			plural := policy.isPluralMassNoun(head) && !lex.IsMassNoun(head)
			explicit := false
			for _, w := range ts[:vi] {
				if w == "every" || w == "each" {
					explicit = true
				}
			}
			together := false
			for _, w := range ts {
				if w == "together" || w == "individually" {
					together = true
				}
			}
			add("collective-plural", plural && !explicit && !together && !ambDistributiveCount(ts))
			determ := ambSet("the a an some all every each no any these those this that my your his her its our their")
			add("bare-plural", plural && !determ[ts[0]] && !ambCountSubject(ts))
		}
		// Coarse nominal coordination: and + determiner, or nonempty spans
		// on both sides of and before the first closed-list finite word.
		for i, w := range ts {
			if w != "and" || i == 0 || i+1 == len(ts) {
				continue
			}
			nominal := i+2 < len(ts) && (ts[i+1] == "the" || ts[i+1] == "a" || ts[i+1] == "an") && ts[i+2] != "and" && ts[i+2] != "or"
			subject := vi > i+1
			// The inventory explicitly exempts separate complete clauses.
			// Reuse the gate's clause-start recognizer for the right operand.
			if (vi >= 0 && vi < i || (i == 1 || i == 2 && ts[1] == ",") && len(ts[0]) == 1 || operandHasVerbCue(strings.Join(ts[:i], " "))) && clauseOperandStart(strings.Join(ts[i+1:], " ")) {
				continue
			}
			add("collective-coordination", nominal || subject)
		}
	}
	// Use the actual syntax parser for existing ambiguous grouping diagnostics.
	_, res := ParseNumberedArgumentLine("1. "+statement+".", 1)
	add("connective-grouping", !res.Passed && (strings.Contains(res.Message, "group") || strings.Contains(res.Message, "and/or")))
	out := []string{}
	for id := range found {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// Scope decomposition is local, never an exemption for an entire sentence
// merely because parentheses or a binder occur somewhere in it.
var ambCache = struct {
	sync.Mutex
	entries map[string][]string
}{entries: make(map[string][]string)}

func (policy strictRules) ambDetect(statement string) []string {
	if policy.vocabulary != nil {
		// Extensions can add refusals, never remove an existing ambiguity.
		hits := map[string]bool{}
		for _, id := range allStrictRules().ambDetect(statement) {
			hits[id] = true
		}
		for _, id := range policy.ambDetectUncached(statement) {
			hits[id] = true
		}
		out := make([]string, 0, len(hits))
		for id := range hits {
			out = append(out, id)
		}
		sort.Strings(out)
		return out
	}
	ambCache.Lock()
	hits, ok := ambCache.entries[statement]
	ambCache.Unlock()
	if ok {
		return hits
	}
	hits = policy.ambDetectUncached(statement)
	// Lexicons and recognizers are immutable. Bound both entry count and key
	// size; a long-running process never retains an unbounded argument corpus.
	if len(statement) <= 4096 {
		ambCache.Lock()
		if len(ambCache.entries) < 2048 {
			ambCache.entries[statement] = hits
		}
		ambCache.Unlock()
	}
	return hits
}

func (policy strictRules) ambDetectUncached(statement string) []string {
	statement = policy.v4794MaskNames(statement)
	found := map[string]bool{}
	// Explicit scaffolds retain their existing residual-scope checks.
	flat := func(s string) []string {
		hits := policy.ambDetectFlat(s)
		if strings.Contains(strings.ToLower(statement), " is such that ") && ambMixedQuantifiersUnordered(strings.ToLower(s)) {
			hits = append(hits, "amb.quantifier-order")
		}
		return hits
	}
	var ambVisit func(string, int)
	boundNames := map[string]bool{}
	ambVisit = func(s string, depth int) {
		if depth > 32 {
			return
		}
		s = strings.TrimSpace(s)
		stripped := folStrip(s)
		op, a, b, managed, why := gateGroupingPlan(stripped)
		s = stripped
		lower := strings.ToLower(s)
		lexical := strings.Join(strings.Fields(strings.NewReplacer("(", " ", ")", " ").Replace(lower)), " ")
		for _, m := range ambReSomePlural.FindAllStringSubmatch(lexical, -1) {
			if policy.isPluralMassNoun(m[1]) && !lex.IsMassNoun(m[1]) {
				found["amb.some-plural"] = true
			}
		}
		if strings.ContainsAny(s, "()") {
			for _, id := range flat(lexical) {
				if id == "amb.bare-cardinality" {
					found[id] = true
				}
			}
		}
		// A modal word is not disambiguated by Boolean or quantifier scope.
		if ambModalFlavour(s) {
			found["amb.modal-flavour"] = true
		}
		if !strings.HasPrefix(lower, "if ") && ambTrailingConjunctionModifier(s) {
			found["amb.conjunction-modifier"] = true
		}
		// Complete canonical outer scopes fix ONLY their own operator. Inspect the
		// operand afresh, so e.g. not (every student greets some teacher) still fires.
		for _, prefix := range []string{"it is not the case that ", "it is the case that ", "necessarily ", "possibly "} {
			if strings.HasPrefix(lower, prefix) {
				operand := strings.TrimSpace(s[len(prefix):])
				ol := strings.ToLower(operand)
				if prefix == "it is not the case that " && !strings.HasPrefix(ol, "(") && !strings.HasPrefix(ol, "both ") && !strings.HasPrefix(ol, "either ") && (strings.Contains(strings.ReplaceAll(ol, "if and only if", "iff"), " and ") || strings.Contains(ol, " or ") || strings.Contains(ol, " because ")) {
					for _, id := range flat(s) {
						found[id] = true
					}
					return
				}
				ambVisit(operand, depth+1)
				return
			}
		}
		if i := strings.Index(lower, " is such that "); i >= 0 {
			head := lower[:i]
			projectedHead := ambCountingBinder.ReplaceAllString(head, "no ")
			ts := ambTokenRE.FindAllString(projectedHead, -1)
			if len(ts) >= 2 && (ambUniversal[ts[0]] || ambExistential[ts[0]] || ts[0] == "no") && !strings.ContainsAny(head, "(),;") {
				if projectedHead != head {
					// New counting scope must not erase existing non-scope vetoes
					// (notably counted plurals) on the literal statement.
					for _, id := range flat(s) {
						if id != "amb.quantifier-order" {
							found[id] = true
						}
					}
				}
				// Binder scope is fixed; its body may still contain unbound ambiguities.
				for _, m := range ambReSomePlural.FindAllStringSubmatch(head, -1) {
					if policy.isPluralMassNoun(m[1]) && !lex.IsMassNoun(m[1]) {
						found["amb.some-plural"] = true
					}
				}
				body := s[i+len(" is such that "):]
				class := strings.Join(ts[1:], " ")
				prefix := "that " + class + " "
				// Only the new argument parser needs generated outer binders as
				// NP evidence. Keep the older ambiguity detectors' policy intact.
				scaffoldPolicy := policy
				scaffoldNames := map[string]bool{}
				if policy.slotNames != nil {
					for name, known := range *policy.slotNames {
						scaffoldNames[name] = known
					}
				}
				for name := range boundNames {
					scaffoldNames[name] = true
				}
				scaffoldPolicy.slotNames = &scaffoldNames
				if ts[0] == "every" && strings.HasPrefix(strings.ToLower(body), prefix) && !scaffoldPolicy.v4792ScaffoldPredicate(v477Words.FindAllString(strings.ToLower(body[len(prefix):]), -1)) {
					found["amb.scaffold_trailing_hedge"] = true
				}
				// A lowercase, nonlexical token stays one token and supplies no
				// numeral, determiner or proper-name evidence to any detector.
				bound := "zzboundindividual" + strings.Repeat("z", depth+1)
				body = strings.ReplaceAll(body, "that "+class, bound)
				boundNames[bound] = true
				ambVisit(body, depth+1)
				delete(boundNames, bound)
				return
			}
		}
		if managed && why == "" && op != "" && a != "" && b != "" {
			// Preserve unknown modifier scope before using a Boolean grouping plan.
			ambVisit(a, depth+1)
			ambVisit(b, depth+1)
			return
		}
		us := ambUnits(s, 0)
		if len(us) > 1 {
			for _, u := range us {
				ambVisit(u, depth+1)
			}
			return
		}
		// The biconditional owns its internal "and". folSplit respects parentheses.
		if a, b, ok := folSplit(s, " if and only if "); ok {
			ambVisit(a, depth+1)
			ambVisit(b, depth+1)
			return
		}
		// A pair of complete clauses has no shared nominal argument. Do not
		// split mixed or opaque coordination; those still need explicit scope.
		if !ambReNot.MatchString(lower) && !groupingOpaque(s) && !(strings.Contains(lower, " and ") && strings.Contains(lower, " or ")) {
			pairs := append(conjunctionCandidates(s), disjunctionCandidates(s)...)
			split := false
			for _, p := range pairs {
				if p.left != s && p.right != s && ambBalanced(p.left) && ambBalanced(p.right) && ambCompleteClause(p.left) && ambCompleteClause(p.right) {
					ambVisit(p.left, depth+1)
					ambVisit(p.right, depth+1)
					split = true
				}
			}
			if split {
				return
			}
		}
		// Parentheses delimit attachment/scope sites. Inspect contents separately
		// and substitute a nonlexical placeholder in the surrounding token stream.
		if strings.Contains(s, "(") {
			var ambOuter strings.Builder
			start, level := 0, 0
			for i, c := range s {
				if c == '(' {
					if level == 0 {
						ambOuter.WriteString(s[start:i])
						start = i + 1
					}
					level++
				}
				if c == ')' {
					level--
					if level == 0 {
						ambVisit(s[start:i], depth+1)
						ambOuter.WriteString(" scopeoperand ")
						start = i + 1
					}
				}
			}
			if level == 0 {
				ambOuter.WriteString(s[start:])
				for _, id := range flat(ambOuter.String()) {
					found[id] = true
				}
				return
			}
		}
		for _, id := range flat(s) {
			found[id] = true
		}
	}
	ambVisit(statement, 0)
	out := []string{}
	for id := range found {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

func ambModalFlavour(s string) bool {
	ts := ambTokenRE.FindAllString(s, -1)
	for i, w := range ts {
		l := strings.ReplaceAll(strings.ToLower(w), "’", "'")
		if l == "may" || l == "must" || l == "can" || l == "cannot" || l == "can't" {
			if w == "May" && i > 0 && lex.IsName(w) {
				continue
			}
			return true
		}
	}
	return false
}

func (policy strictRules) ambPredicateNominal(s string) bool {
	ts := ambTokenRE.FindAllString(s, -1)
	for i := 1; i < len(ts); i++ {
		if ts[i] != "is" && ts[i] != "are" && ts[i] != "was" && ts[i] != "were" && ts[i] != "am" {
			continue
		}
		j := i + 1
		if j < len(ts) && ts[j] == "not" {
			j++
		} else if ts[0] != "no" {
			continue
		}
		if j >= len(ts) || (ts[j] != "a" && ts[j] != "an") {
			continue
		}
		j++
		if j >= len(ts) || !policy.isSingularNoun(ts[len(ts)-1]) {
			continue
		}
		adjectiveOnly := true
		// Only an uninterrupted prenominal modifier span: no second binder,
		// relation, relative, connective, negation, or punctuation.
		for _, w := range ts[j : len(ts)-1] {
			if ambFinite[w] || ambPreps[w] || ambRelative[w] || ambSet("a an some every each all no not that and or of , ; ( )")[w] {
				adjectiveOnly = false
			}
		}
		if adjectiveOnly {
			return true
		}
	}
	return false
}

func ambEventVerbs(ts []string) int {
	n := 0
	aux := ambSet("is are was were am has have had does do did can could will would shall should must may might")
	for _, w := range ts {
		if ambFinite[w] && !aux[w] {
			n++
		}
	}
	return n
}

// A complete second clause supplies the elided subject/object. A numeric
// comparison is not the two-subject/two-object ellipsis in this family.
func ambComparativeEllipsis(s string) bool {
	m := ambReComparative.FindStringIndex(s)
	if m == nil {
		return false
	}
	tail := ambTokenRE.FindAllString(s[m[1]:], -1)
	if len(tail) == 0 {
		return false
	}
	if ambNums[tail[0]] || tail[0][0] >= '0' && tail[0][0] <= '9' {
		return false
	}
	for _, w := range tail {
		if ambFinite[w] {
			return false
		}
	}
	return true
}

func ambRelativeCoordination(s string) bool {
	if !ambReRelCoord.MatchString(s) {
		return false
	}
	// A repeated overt subject or relative marker removes subject sharing.
	for _, sep := range []string{" and ", " or "} {
		_, tail, ok := strings.Cut(s, sep)
		if !ok {
			continue
		}
		ts := ambTokenRE.FindAllString(tail, -1)
		if len(ts) == 0 {
			continue
		}
		if ambRelative[ts[0]] || ts[0] == "that" {
			continue
		}
		if ambFinite[ts[0]] {
			return true
		}
	}
	return false
}
func (policy strictRules) ambRelativeRestriction(s string) bool {
	// Explicit supplementary punctuation separates a marker from its head.
	// It fixes that relative only, not another unpunctuated relative nearby.
	ts := ambTokenRE.FindAllString(s, -1)
	for i, w := range ts {
		if i < 2 || !(ambRelative[w] || w == "that") {
			continue
		}
		if w == "that" && (ambContentNouns[ts[i-1]] || ts[i-1] == "case") {
			continue // Content-noun complements and the canonical case-that wrapper.
		}
		if !policy.isSingularNoun(ts[i-1]) && (!policy.isPluralMassNoun(ts[i-1]) || lex.IsMassNoun(ts[i-1])) {
			continue
		}
		if ts[i-2] == "the" {
			return true
		}
	}
	return false
}

func ambPpAttachment(s string) bool {
	ts := ambTokenRE.FindAllString(s, -1)
	// Use v22's ordered slots, not every preposition in the sentence. Its
	// relation verb is intentionally opaque; constrain it to the frozen V list
	// to avoid treating any arbitrary noun as a transitive verb.
	for _, r := range relationCandidates(s) {
		verb := strings.Split(r.verb, "\x00")[0]
		if len(r.terms) >= 3 && r.terms[1].text != "scopeoperand" && len(r.separators) > 0 && strings.Contains(" "+s+" ", " "+r.separators[0]+" ") && ambFinite[verb] && !ambSet("is are was were am has have had does do did can may must")[verb] {
			return true // verb / direct-object NP / PP: two candidate attachment sites
		}
	}
	// The v23 recognizer is bounded and excludes PP-bearing relatives. Recognize
	// the extension structurally using its markers and the same closed V list.
	prepPositions := []int{}
	relAt := -1
	for i, w := range ts {
		if ambRelative[w] || w == "that" && i > 0 && ts[i-1] != "such" && ts[i-1] != "case" {
			relAt = i
		}
		if ambPreps[w] && i > 0 && i+1 < len(ts) {
			prepPositions = append(prepPositions, i)
		}
	}
	if len(prepPositions) >= 2 {
		first := prepPositions[0]
		for _, w := range ts[:first] {
			if ambFinite[w] {
				return true
			}
		}
	}
	if relAt > 0 {
		for _, p := range prepPositions {
			if p > relAt+1 && ambEventVerbs(ts[:p]) >= 2 {
				return true
			}
		}
	}
	return false
}

func ambMixedQuantifiers(s string) bool {
	if everyFirst(s) {
		return false
	}
	return ambMixedQuantifiersUnordered(s)
}

func ambMixedQuantifiersUnordered(s string) bool {
	// Counting determiners are noncommuting binders. Project only for this
	// ambiguity check; never pass the projection to the inference engine.
	s = ambCountingBinder.ReplaceAllString(s, "no ")
	// Normalize only closed determiner spellings for candidate discovery. No
	// noun/verb inference or selected reading is introduced by this projection.
	ts := ambTokenRE.FindAllString(s, -1)
	for i, w := range ts {
		switch w {
		case "a", "an":
			ts[i] = "some"
		case "all":
			ts[i] = "every"
		case "someone", "somebody":
			ts[i] = "some person"
		case "something":
			ts[i] = "some thing"
		case "everyone", "everybody":
			ts[i] = "every person"
		case "everything":
			ts[i] = "every thing"
		}
	}
	for _, r := range relationCandidates(strings.Join(ts, " ")) {
		u, e, n := 0, 0, 0
		for _, t := range r.terms {
			switch t.quant {
			case "every", "each":
				u++
			case "some":
				e++
			case "no":
				n++
			}
		}
		if u > 0 && e > 0 || n > 0 && u+e > 0 || n >= 2 {
			return true
		}
	}
	return false
}

var ambCountingBinder = regexp.MustCompile(`\b(?:(?:exactly|at least|at most|more than|fewer than) ` + countingNumeral + `|` + countingNumeral + `|most|few|several|many)\s+`)

func (policy strictRules) ambRelativeHead(s string) bool {
	ts := ambTokenRE.FindAllString(s, -1)
	ofAt := -1
	for i, w := range ts {
		if w == ";" {
			ofAt = -1
		}
		if w == "of" {
			ofAt = i
		}
		if ofAt < 0 || i <= ofAt+1 || !(ambRelative[w] || w == "that") {
			continue
		}
		// Relative head must occupy the immediately preceding nominal slot, not a
		// complementizer following an arbitrary verb such as implies/said.
		if policy.isSingularNoun(ts[i-1]) || policy.isPluralMassNoun(ts[i-1]) {
			return true
		}
	}
	return false
}

// Retain conditional nodes BEFORE decomposition: a postposed conditional may
// be the ambiguous modifier, not an unambiguous instruction to split the text.
func ambModifierNodes(s string, depth int) []string {
	out := []string{}
	if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(s)), "if ") {
		out = append(out, s)
	}
	if depth >= 16 {
		return out
	}
	for _, p := range ConditionalClauses(s) {
		if p[0] != s && p[1] != s && ambBalanced(p[0]) && ambBalanced(p[1]) {
			out = append(out, ambModifierNodes(p[0], depth+1)...)
			out = append(out, ambModifierNodes(p[1], depth+1)...)
		}
	}
	return out
}

func ambTrailingConjunctionModifier(s string) bool {
	if ambUncertifiedConjunctionTail(s) {
		return true
	}
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(s)), "if ") {
		return false
	}
	ts := ambTokenRE.FindAllString(strings.ReplaceAll(strings.ToLower(s), "if and only if", "iff"), -1)
	andAt := map[int]bool{}
	verbsBefore := map[int]bool{}
	verbsAfter := map[int]bool{}
	depth := 0
	for i, w := range ts {
		if w == "(" {
			depth++
			continue
		}
		if w == ")" {
			delete(andAt, depth)
			delete(verbsBefore, depth)
			delete(verbsAfter, depth)
			depth--
			continue
		}
		if w == "then" {
			delete(andAt, depth)
			delete(verbsBefore, depth)
			delete(verbsAfter, depth)
		}
		if ambFinite[w] {
			if andAt[depth] {
				verbsAfter[depth] = true
			} else {
				verbsBefore[depth] = true
			}
		}
		if andAt[depth] && verbsAfter[depth] && (w == "if" || w == "when" || w == "in" ||
			w == "according" && i+1 < len(ts) && ts[i+1] == "to" ||
			(w == "perhaps" || w == "allegedly") && i > 0 && ts[i-1] == ",") {
			return true
		}
		if w == "and" && verbsBefore[depth] {
			andAt[depth] = true
		}
	}
	return false
}

// Explicit individually/together fixes distributivity; other count predicates
// require the positive closed copular adjective allowlist.
// Number recognition shares the original frozen numbers list plus decimal digits.
// A count must be in the subject, never a measurement in the object.
func ambCountSubject(ts []string) bool {
	i := 0
	if len(ts) > 0 && ts[0] == "exactly" {
		i = 1
	} else if len(ts) > 1 && ts[0] == "at" && (ts[1] == "least" || ts[1] == "most") {
		i = 2
	} else {
		return false
	}
	return i+1 < len(ts) && (ambNums[ts[i]] || ts[i][0] >= '0' && ts[i][0] <= '9')
}

func ambDistributiveCount(ts []string) bool {
	if !ambCountSubject(ts) {
		return false
	}
	for i, w := range ts {
		if ambFinite[w] {
			return (w == "is" || w == "are" || w == "was" || w == "were") && i+2 == len(ts) && ambDistributiveAdjectives[ts[i+1]]
		}
	}
	return false
}

func (policy strictRules) ambCountedPlural(s string) bool {
	if strings.Contains(" "+s+" ", " individually ") || strings.Contains(" "+s+" ", " together ") {
		return false
	}
	ts := ambTokenRE.FindAllString(s, -1)
	if !ambCountSubject(ts) || ambDistributiveCount(ts) {
		return false
	}
	for i, w := range ts {
		if ambFinite[w] && i > 0 {
			head := ts[i-1]
			// The counted branch admits unknown plural heads, but not singular nouns.
			return !lex.IsMassNoun(head) && (policy.isPluralMassNoun(head) || !policy.isSingularNoun(head) && strings.HasSuffix(head, "s"))
		}
	}
	return false
}

func ambIndefiniteSubject(s string) bool {
	for _, loc := range ambReIndef.FindAllStringIndex(s, -1) {
		tail := ambTokenRE.FindAllString(s[loc[1]:], -1)
		if len(tail) > 0 && !ambFinite[tail[0]] && tail[0] != "and" && tail[0] != "or" && tail[0] != "," && tail[0] != ")" {
			return true
		}
	}
	return false
}

func ambBalanced(s string) bool {
	depth := 0
	for _, r := range s {
		if r == '(' {
			depth++
		}
		if r == ')' {
			depth--
			if depth < 0 {
				return false
			}
		}
	}
	return depth == 0
}
func ambCompleteClause(s string) bool {
	s = strings.TrimSpace(folStrip(s))
	for ambStripPrefix.MatchString(s) {
		s = ambStripPrefix.ReplaceAllString(s, "")
	}
	ts := ambTokenRE.FindAllString(strings.ToLower(s), -1)
	if len(ts) == 1 && len(ts[0]) == 1 {
		return true
	}
	for i, w := range ts {
		if i > 0 && ambFinite[w] {
			return true
		}
	}
	return clauseOperandStart(s) && operandHasVerbCue(s)
}

// Legacy recognizers use the immutable built-in vocabulary.
func ambDetect(statement string) []string     { return allStrictRules().ambDetect(statement) }
func ambDetectFlat(statement string) []string { return allStrictRules().ambDetectFlat(statement) }
func ambDetectUncached(statement string) []string {
	return allStrictRules().ambDetectUncached(statement)
}
func ambPredicateNominal(s string) bool    { return allStrictRules().ambPredicateNominal(s) }
func ambRelativeRestriction(s string) bool { return allStrictRules().ambRelativeRestriction(s) }
func ambRelativeHead(s string) bool        { return allStrictRules().ambRelativeHead(s) }
func ambCountedPlural(s string) bool       { return allStrictRules().ambCountedPlural(s) }
