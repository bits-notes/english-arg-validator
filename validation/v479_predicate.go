package validation

import (
	lex "github.com/bits-notes/english-arg-validator/validation/lexicon"
	"regexp"
	"strings"
)

const v479ModifierHint = `state the scope: "Every N is such that that N …"`

var v479NominalPrepositions = wordSet("of in on at with without from to for about by under over above below behind beside between near inside outside into onto through across within beyond during before after")
var v479Copulas = wordSet("is are was were am be been being")
var v479CopularPrepositions = wordSet("in on at under over near inside outside behind beside between among within with without into from of above below")

// Reuse the existing closed degree register and add the lead's copular shapes.
// The shared subject-opener register is not changed.
var v479DegreeAdverbs = func() map[string]bool {
	m := wordSet("very extremely quite rather highly fairly slightly somewhat completely entirely fully totally wholly utterly deeply too nearly")
	for w := range frameDegreeAdverbs {
		m[w] = true
	}
	return m
}()
var v479InfinitiveVerbs = wordSet("fail fails failed try tries tried want wants wanted need needs needed aim aims aimed hope hopes hoped plan plans planned attempt attempts attempted manage manages managed seem seems seemed appear appears appeared tend tends tended")

// POS evidence from the existing raising controls, not a modifier exemption.
var v479TestedInfinitiveHeads = wordSet("pass")

// Finite heads in the lead's pied-piped examples, absent from the verb-form
// lexicon. Nested-only POS evidence leaves subject boundary detection alone.
var v479RelativeVerbHeads = wordSet("blocked occupied")

// The lead's writer fence supplies finite-verb evidence for this noun/verb
// homograph, already lexically admitted by the old guard as a plural noun.
var v479TestedPredicateHeads = wordSet("mandates")

var v479AgentDeterminers = wordSet("the a an every some each this that these those his her its their our my your")
var v479AgentPronouns = wordSet("me you him her it us them")
var v479AgentCalendar = wordSet("spring summer autumn fall winter christmas easter hanukkah ramadan diwali thanksgiving halloween new year")

// Exclusion inside by-agent allowlist shape (a), per design review ruling,
// task_17ceec84. These heads count even when absent from the noun lexicon.
var v479AgentExcludedHeads = wordSet("majority minority handful score hundreds thousands lot bunch number testimony voice word evidence election vote deadline end start beginning middle close time moment morning afternoon evening night noon midnight dawn dusk weekend day week month year decade century hour minute second date season term semester spring summer autumn fall winter then way book dozen letter numbers means hand chance mistake accident default design force law nature heart rule rules report account accounts standard standards measure definition estimate estimates view lights token method process procedure route mail phone email train car bus plane river door sea fire window road lake shore wall gate side")

func v479ExcludedAgentHead(w string) bool {
	w = strings.ToLower(w)
	return v479AgentExcludedHeads[w] || v479AgentExcludedHeads[round2Singular(w)] || strings.HasSuffix(w, "ies") && v479AgentExcludedHeads[strings.TrimSuffix(w, "ies")+"y"]
}

func (p strictRules) v479AgentHeadExcluded(w []string) bool {
	head := ""
	for i := 1; i < len(w); i++ {
		if w[i] == "of" {
			return v479ExcludedAgentHead(w[i-1])
		}
		if v479ExcludedAgentHead(w[i]) || p.isSingularNoun(w[i]) || p.isPluralMassNoun(w[i]) {
			head = w[i]
		}
	}
	return v479ExcludedAgentHead(head)
}

// Intersect the existing NP grammar with the closed agent shapes. This cannot
// introduce an NP that the passive branch previously rejected.
func (p strictRules) v479ByAgent(w []string, depth int) bool {
	if len(w) > 2 && w[0] == "the" && w[1] == "same" {
		return false
	}
	if len(w) > 1 && p.v479AgentHeadExcluded(w) {
		return false
	}
	if len(w) == 0 || p.v479NP(w, "", depth) != len(w) {
		return false
	}
	if len(w) > 1 {
		base := strings.TrimSuffix(strings.TrimSuffix(w[0], "'s"), "’s")
		possessiveName := base != w[0] && (lex.IsName(base) || p.hasSlotName(base) || p.hasSlotName("possessive:"+base) || p.hasSlotName("cap:"+base))
		return v479AgentDeterminers[w[0]] || v477Numeral(w[0]) || possessiveName
	}
	if v479AgentPronouns[w[0]] {
		return true
	}
	return !v478CalendarNames[w[0]] && !v479AgentCalendar[w[0]] && (lex.IsName(w[0]) || p.hasSlotName(w[0]) || p.hasSlotName("cap:"+w[0]) || p.vocabulary.has(0, w[0]))
}

var v479BracketRelative = regexp.MustCompile(`\b([a-z]+)\s+(which|whom)\s+\(`)

// Preserve explicit scope only in predicate NPs. The final token holds the
// entire raw group (and any forbidden tail), rather than losing parentheses.
func v479BracketPredicate(s string) ([]string, bool) {
	for _, loc := range v479BracketRelative.FindAllStringSubmatchIndex(s, -1) {
		if v479NominalPrepositions[s[loc[2]:loc[3]]] {
			start := loc[1] - 1
			return append(v477Words.FindAllString(s[:start], -1), s[start:]), true
		}
	}
	return nil, false
}

func v479WholeGroup(s string) bool {
	level := 0
	for i, r := range s {
		switch r {
		case '(':
			level++
		case ')':
			level--
			if level == 0 {
				return i == len(s)-1
			}
			if level < 0 {
				return false
			}
		}
	}
	return false
}

func v479BalancedPrefix(s string) bool {
	level := 0
	for _, r := range s {
		if r == '(' {
			level++
		} else if r == ')' {
			level--
			if level < 0 {
				return false
			}
		}
	}
	return level == 0
}

func (p strictRules) v479BarePredicate(s string) bool {
	s = normalizeClause(s)
	if !everyFirst(s) || strings.Contains(s, " is such that ") {
		return true
	}
	for _, c := range universalCandidates(s) {
		class := v477Words.FindAllString(c.left, -1)
		if words, scoped := v479BracketPredicate("is " + c.right); scoped && v479BalancedPrefix(c.left) && p.v479NPMode(class, "", 0, true) == len(class) {
			return p.v479Predicate(words, 0)
		}
		// Subject restrictors retain their old opaque relative-clause handling.
		if p.v479NPMode(class, "", 0, true) == len(class) && p.v479Predicate(v477Words.FindAllString("is "+c.right, -1), 0) {
			return true
		}
	}
	words, end, _ := p.v477Subject(s)
	if end == 0 {
		return false
	}
	// A non-copular subject may itself contain nominal PP attachments. Try
	// complete subject NPs before registered finite heads, not just the first noun.
	for boundary := end; v479NominalPrepositions[words[end]] && boundary < len(words); boundary++ {
		if p.v479Verb(words[boundary], 0) && p.v479NPMode(words[1:boundary], "", 0, true) == boundary-1 && p.v479Predicate(words[boundary:], 0) {
			return true
		}
	}
	for i := 2; i+1 < len(words) && i < end; i++ {
		if v478GovernedPP[words[i]+":"+words[i+1]] {
			end = i
			break
		}
	}
	if q, ok := relativeQuant(s); relativeMarker(s) && ok && strings.HasPrefix(q.body, relativeHole+" ") {
		words = v477Words.FindAllString(strings.TrimPrefix(q.body, relativeHole+" "), -1)
		end = 0
	}
	return p.v479Predicate(words[end:], 0)
}

func v479HedgePP(w []string) bool {
	if v4794FramePP(w) {
		return true
	}
	s := strings.Join(w, " ")
	if len(w) >= 3 && w[0] == "in" && (strings.HasSuffix(w[1], "'s") || strings.HasSuffix(w[1], "’s")) && w[2] == "eyes" {
		return true
	}
	if s == "in the main" || strings.HasPrefix(s, "in the main ") {
		return true
	}
	for _, phrase := range frameAdverbialPhrases {
		if s == phrase || strings.HasPrefix(s, phrase+" ") {
			return true
		}
	}
	return false
}

func (p strictRules) v479Adjective(w string) bool {
	return p.isAdjective(w) || v477PredicateAdjectives[w] || v4798Attributives[w]
}

// The adjective lexicon includes participles; -ed is the lead-approved fallback.
func v479Participle(w string) bool {
	if v479NotParticiple[w] {
		return false
	}
	return strings.HasSuffix(w, "ed") || lex.IsAdjective(w) && (lex.IsVerb(w) || v479IrregularParticiples[w])
}

// Words ending in -ed that are not passive participles (design review, v47.9.4).
// Real participles (bled, bred, fled, sped, fed, led, shed, wed) are deliberately NOT listed: excluding them would
// bypass the positive passive list.
var v479NotParticiple = wordSet("red bed sled need needs seed weed reed creed deed feed greed speed steed tweed breed bleed hundred kindred sacred naked wicked rugged ragged jagged crooked")

var v479IrregularParticiples = wordSet("been beaten begun bent bound broken brought built bought caught chosen come cut done drawn driven eaten fallen fed felt found flown forgotten forgiven frozen given gone grown held hidden hit hurt kept known laid led left lent let lost made meant met paid put read ridden risen run said seen sent set shaken shown shut slept sold spoken spent stood stolen struck taught taken told thought thrown understood worn won written")

func (p strictRules) v479Verb(w string, depth int) bool {
	return lex.IsVerb(w) || ambFinite[w] || v477PredicateVerbs[w] || frameIntransitives[w] || frameTransitives[w] || extensionalVerbHeads[w] || v479TestedPredicateHeads[w] || depth > 0 && (v479TestedInfinitiveHeads[w] || v479RelativeVerbHeads[w])
}

func (p strictRules) v479Predicate(w []string, depth int) bool {
	if len(w) == 0 || depth > 24 {
		return false
	}
	if v4794HasFramePP(w) || p.v4796PredicatePPRefused(w) {
		return false
	}
	verb := w[0]
	if v479Copulas[verb] {
		if len(w) < 2 {
			return false
		}
		if len(w) == 2 && (lex.IsVerb(w[1]) || strings.HasSuffix(w[1], "ed")) {
			return true
		}
		if len(w) > 3 && (lex.IsVerb(w[1]) || strings.HasSuffix(w[1], "ed")) && w[2] == "by" {
			return p.v479ByAgent(w[3:], depth+1)
		}
		if len(w) > 3 && (v478InfinitiveGovernors[w[1]] || v479Participle(w[1])) && w[2] == "to" {
			return p.v479Predicate(w[3:], depth+1)
		}
		if v479CopularPrepositions[w[1]] && !v479HedgePP(w[1:]) {
			return p.v479NP(w[2:], "", depth+1) == len(w)-2 && len(w) > 2
		}
		if end := p.v479NP(w[1:], "", depth+1); end == len(w)-1 && (!p.isAdjective(w[1]) || termDeterminers[w[1]]) {
			return true
		}
		i := 1
		for {
			if i < len(w) && v479DegreeAdverbs[w[i]] {
				i++
			}
			if i >= len(w) || !p.v479Adjective(w[i]) {
				return false
			}
			adjective := w[i]
			i++
			if i == len(w) {
				return true
			}
			if w[i] == "and" || w[i] == "or" {
				i++
				continue
			}
			if v478AdjectivePP[adjective+":"+w[i]] {
				return p.v479NP(w[i+1:], "", depth+1) == len(w)-i-1
			}
			return false
		}
	}
	if len(w) > 1 && v478GovernedPP[verb+":"+w[1]] {
		return p.v479NP(w[2:], "", depth+1) == len(w)-2
	}
	if len(w) > 2 && v479InfinitiveVerbs[verb] && w[1] == "to" {
		return p.v479Predicate(w[2:], depth+1)
	}
	if !p.v479Verb(verb, depth) {
		return false
	}
	i := 1
	if i == len(w) {
		return true
	}
	for objects := 0; objects < 2 && i < len(w); objects++ {
		n := p.v479NP(w[i:], verb, depth+1)
		if n == 0 {
			return false
		}
		i += n
		if i == len(w) {
			return true
		}
		if v478RecipientPP[verb+":"+w[i]] {
			return p.v479NP(w[i+1:], "", depth+1) == len(w)-i-1
		}
	}
	return false
}

func (p strictRules) v479NP(w []string, recipientVerb string, depth int) int {
	return p.v479NPMode(w, recipientVerb, depth, false)
}

// Subject relatives have a complete bare VP. Object relatives have an NP
// subject and exactly one registered transitive verb, or a governed verb+PP
// with the relative filling its object. No free-form clause parser is used.
func (p strictRules) v479Relative(marker string, w []string, depth int) bool {
	if len(w) == 0 || depth > 24 {
		return false
	}
	if marker != "whom" && p.v479Predicate(w, depth+1) {
		return true
	}
	if marker == "who" {
		return false
	}
	n := len(w) - 1
	if n > 0 && (frameTransitives[w[n]] || extensionalVerbHeads[w[n]]) && p.v479NP(w[:n], "", depth+1) == n {
		return true
	}
	n = len(w) - 2
	return n > 0 && v478GovernedPP[w[n]+":"+w[n+1]] && p.v479NP(w[:n], "", depth+1) == n
}

// A pied-piped relative has an explicit subject NP and a complete bare VP.
// Try the closed NP boundaries because a verb spelling can also be a noun.
// This helper is used only for predicate NPs, never subject restrictors.
func (p strictRules) v479RelativeClause(w []string, depth int) bool {
	if depth > 24 {
		return false
	}
	if len(w) > 0 && strings.HasPrefix(w[0], "(") {
		return len(w) == 1 && v479WholeGroup(w[0])
	}
	for end := 1; end < len(w); end++ {
		if p.v479NP(w[:end], "", depth+1) == end && p.v479Predicate(w[end:], depth+1) {
			return true
		}
	}
	return false
}

func (p strictRules) v479NPMode(w []string, recipientVerb string, depth int, restrictor bool) int {
	if len(w) == 0 || depth > 24 {
		return 0
	}
	if p.vocabulary.has(4, strings.Join(w, " ")) {
		return len(w)
	}
	i := 0
	if singularClosedWords[w[0]] && (len(w) == 1 || w[1] != "of" && w[1] != "than") {
		return 1
	}
	// In predicate NPs, a possessive name must retain its nominal head;
	// contextual name evidence must not truncate "R's active site" to R's.
	// Keep the original subject-restrictor name path unchanged.
	possessive := strings.HasSuffix(w[0], "'s") || strings.HasSuffix(w[0], "’s")
	if (restrictor || !possessive) && (p.hasSlotName(w[0]) || lex.IsName(w[0]) || len(w[0]) == 1 && strings.Contains("uvwxyz", w[0])) {
		return 1
	}
	if v477NumeralFocus[w[0]] && len(w) > 1 && (v477Numeral(w[1]) || singularPartitiveWords[w[1]]) {
		i++
	}
	if i+2 < len(w) && (w[i] == "fewer" || w[i] == "more" || w[i] == "less") && w[i+1] == "than" && v477Numeral(w[i+2]) {
		i += 2
	}
	if i+2 < len(w) && w[i] == "at" && (w[i+1] == "least" || w[i+1] == "most") && v477Numeral(w[i+2]) {
		i += 2
	}
	if i+1 < len(w) && (w[i] == "hardly" || w[i] == "scarcely" || w[i] == "barely") && w[i+1] == "any" {
		i++
	}
	if i < len(w) && (termDeterminers[w[i]] || v478Possessives[w[i]] || v477Numeral(w[i]) || strings.HasSuffix(w[i], "'s") || strings.HasSuffix(w[i], "’s")) {
		i++
	}
	// Consider each adjective/noun boundary; a dual-POS word must not commit
	// early to a noun reading. Compound nouns can themselves be verb homographs.
	end := 0
	for head := i; head < len(w); head++ {
		if p.isSingularNoun(w[head]) || p.isPluralMassNoun(w[head]) || singularPartitiveWords[w[head]] {
			j := head + 1
			for j < len(w) && (p.isSingularNoun(w[j]) || p.isPluralMassNoun(w[j])) && !framePrepositions[w[j]] {
				j++
			}
			if j > end {
				end = j
			}
		}
		if !p.v479Adjective(w[head]) && !v477ExcludedBases[w[head]] {
			break
		}
	}
	if end == 0 {
		return 0
	}
	i = end
	for i < len(w) {
		if v478RecipientPP[recipientVerb+":"+w[i]] {
			break
		}
		if !restrictor && v479HedgePP(w[i:]) {
			break
		}
		if v479NominalPrepositions[w[i]] {
			if i+2 < len(w) && (w[i+1] == "which" || w[i+1] == "whom") {
				// Preserve the subject-restrictor early return exactly.
				if restrictor {
					return len(w)
				}
				if p.v479RelativeClause(w[i+2:], depth+1) {
					return len(w)
				}
				break
			}
			n := p.v479NPMode(w[i+1:], recipientVerb, depth+1, restrictor)
			if n == 0 {
				break
			}
			i += 1 + n
			continue
		}
		if w[i] == "who" || w[i] == "which" || w[i] == "that" || w[i] == "whom" {
			if restrictor && i+2 < len(w) || !restrictor && p.v479Relative(w[i], w[i+1:], depth+1) {
				return len(w)
			}
		}
		break
	}
	return i
}
