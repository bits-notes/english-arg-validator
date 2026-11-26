package validation

import (
	"fmt"
	lex "github.com/bits-notes/english-arg-validator/validation/lexicon"
	"golang.org/x/text/unicode/norm"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

const pluralUniversalHint = "Write the rule with singular 'every N' (Every sheep sheds wool)."

// The complete letter allowlist from Latin-1 Supplement and Latin Extended-A.
// Multiplication/division signs are not letters. Symbols and combining marks
// are deliberately outside this check; Greek/Cyrillic letters never pass it.
const v477LatinLetters = "ªºÀÁÂÃÄÅÆÇÈÉÊËÌÍÎÏÐÑÒÓÔÕÖØÙÚÛÜÝÞßàáâãäåæçèéêëìíîïðñòóôõöøùúûüýþÿĀāĂăĄąĆćĈĉĊċČčĎďĐđĒēĔĕĖėĘęĚěĜĝĞğĠġĢģĤĥĦħĨĩĪīĬĭĮįİıĲĳĴĵĶķĸĹĺĻļĽľĿŀŁłŃńŅņŇňŉŊŋŌōŎŏŐőŒœŔŕŖŗŘřŚśŜŝŞşŠšŢţŤťŦŧŨũŪūŬŭŮůŰűŲųŴŵŶŷŸŹźŻżŽžſ"

var v477Words = regexp.MustCompile(`[\pL\pN]+(?:['’][\pL\pN]+)?`)
var v477FunctionWords = strings.Fields("not never no none every each all some any only if then or and")

// Positive frequency/degree vocabulary: still/ever/yet/anymore/once/again
// are excluded because their temporal or continuation readings change scope.
var v477PositiveAdverbs = wordSet("always usually often sometimes frequently generally typically regularly daily weekly monthly yearly very quite fully completely entirely really too also extremely highly deeply purely wholly totally")
var v477ExcludedBases = wordSet("infrequent occasional rare seldom scarce hard bare uncommon sporadic intermittent near mere virtual approximate partial exclusive sole apparent supposed alleged putative ostensible probable possible necessary")

// Reviewed lexical gaps in the generated noun/adjective lists and finite
// register. These spellings supply a POS, never an inflection conversion.
var v477PredicateVerbs = wordSet("shed sheds sit sits sat attend attends attended avoid avoids avoided deny denies denied refuse refuses refused lack lacks lacked weave weaves wove retract retracts retracted prevent prevents prevented")
var v477PredicateAdjectives = wordSet("same numerous taller better worse preferable defensible")
var v477OtherAdverbs = wordSet("ever anymore nevermore seldomly infrequently occasionally uncommonly sporadically intermittently")
var v477Grammar = wordSet("a an the is are was were am be been being has have had do does did to of in on at by from for with into onto under over through between beside as than that which who whom whose and or not no never none every each all some any only if then exactly least most one two three four five six seven eight nine ten little much more less both either neither it its their his her this these those such there can could will would shall should must may might cannot next u v w x y z")

// Focus words that, directly before a numeral, form a quantity determiner.
var v477NumeralFocus = wordSet("just only exactly")

func v477Numeral(w string) bool {
	if ambNums[w] {
		return true
	}
	if w == "" {
		return false
	}
	for _, r := range w {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func v477Manner(w string) bool {
	if !strings.HasSuffix(w, "ly") {
		return false
	}
	base := strings.TrimSuffix(w, "ly")
	if strings.HasSuffix(base, "i") {
		base = strings.TrimSuffix(base, "i") + "y"
	}
	return lex.IsAdjective(base) && !v477ExcludedBases[base]
}

func (p strictRules) v477Declared(w string) bool {
	if p.vocabulary != nil {
		for _, g := range p.vocabulary.groups() {
			for _, entry := range g {
				for _, token := range v477Words.FindAllString(strings.ToLower(entry), -1) {
					if token == w {
						return true
					}
				}
			}
		}
	}
	return false
}

func v477Known(w string) bool {
	return v477PredicateVerbs[w] || v477PredicateAdjectives[w] || quantityNouns[w] || quantityNumerals[w] || singularPartitiveWords[w] || extensionalVerbHeads[w] || lex.IsSingularNoun(w) || lex.IsPluralMassNoun(w) || lex.IsAdjective(w) || lex.IsName(w) || lex.IsVerb(w) || v477Grammar[w] || declarationClosed[w] || singularClosedWords[w] || frameOpeners[w] || framePredicates[w] || frameIntransitives[w] || frameTransitives[w] || ambFinite[w] || ambAdvs[w] || ambNums[w] || v477PositiveAdverbs[w] || v477Manner(w)
}

// Levenshtein distance <= 1, with adjacent transpositions. Linear in token
// length, no matrix allocation. Exact function words are known words.
func v477Near(left, right string) bool {
	if left == right {
		return false
	}
	// Distance is in letters, not UTF-8 bytes: nót is one substitution.
	a, b := []rune(left), []rune(right)
	if len(a) > len(b) {
		a, b = b, a
	}
	if len(b)-len(a) > 1 {
		return false
	}
	i := 0
	for i < len(a) && a[i] == b[i] {
		i++
	}
	if len(a) != len(b) {
		return slices.Equal(a[i:], b[i+1:])
	}
	if i == len(a) {
		return false
	}
	if slices.Equal(a[i+1:], b[i+1:]) {
		return true
	}
	return i+1 < len(a) && a[i] == b[i+1] && a[i+1] == b[i] && slices.Equal(a[i+2:], b[i+2:])
}

func (p strictRules) v477Misspellings(s string) map[string]string {
	hits := map[string]string{}
	s = strings.ToLower(s)
	for _, span := range v477Words.FindAllStringIndex(s, -1) {
		w := s[span[0]:span[1]]
		// Only the prefix of an actual non- compound is exempt. A separate
		// bare "non" in this same sentence still gets the typo diagnostic.
		if w == "non" && span[1]+1 < len(s) && s[span[1]] == '-' && unicode.IsLetter(firstRune(s[span[1]+1:])) {
			continue
		}
		if v477Known(w) || lex.IsDeclarationForbidden(w) || v477OtherAdverbs[w] || frameSentenceAdverbs[w] || p.v477Declared(w) {
			continue
		}
		for _, f := range v477FunctionWords {
			if v477Near(w, f) {
				hits[w] = f
				break
			}
		}
	}
	return hits
}

// Non-Latin scripts with no Latin-confusable letters, allowed as whole
// single-script tokens (東京, Москва is not). An allowlist: Greek, Cyrillic,
// Armenian, Cherokee, Coptic, Latin letters outside v477LatinLetters and every
// unlisted script are refused. Han/Hiragana/Katakana/Hangul form one group, so
// Japanese and Korean words mixing them are single-script here.
var v477SafeScripts = []struct {
	group string
	table *unicode.RangeTable
}{
	{"cjk", unicode.Han}, {"cjk", unicode.Hiragana}, {"cjk", unicode.Katakana}, {"cjk", unicode.Hangul},
	{"arabic", unicode.Arabic}, {"hebrew", unicode.Hebrew}, {"thai", unicode.Thai}, {"lao", unicode.Lao},
	{"devanagari", unicode.Devanagari}, {"bengali", unicode.Bengali}, {"gurmukhi", unicode.Gurmukhi},
	{"gujarati", unicode.Gujarati}, {"tamil", unicode.Tamil}, {"telugu", unicode.Telugu},
	{"kannada", unicode.Kannada}, {"malayalam", unicode.Malayalam},
}

const v477LetterHint = `Retype the word in plain letters ("not"); write a Greek or Cyrillic name in Latin letters (Moskva), or declare it.`

// Shared-script letters used inside Japanese words: ー (long vowel mark), 々 (iteration mark).
const v477CJKCommonLetters = "ー々ゝゞヽヾ"

// v477LetterScript returns the script group of a letter, or "" if the letter
// is not allowed at all.
func v477LetterScript(r rune) string {
	if r <= 127 || strings.ContainsRune(v477LatinLetters, r) {
		return "latin"
	}
	if strings.ContainsRune(v477CJKCommonLetters, r) {
		return "cjk"
	}
	for _, s := range v477SafeScripts {
		if unicode.Is(s.table, r) {
			return s.group
		}
	}
	return ""
}

func v477TokenLettersOK(tok string) bool {
	script := ""
	for _, r := range tok {
		if !unicode.IsLetter(r) {
			continue
		}
		g := v477LetterScript(r)
		if g == "" || (script != "" && g != script) {
			return false
		}
		script = g
	}
	return true
}

func (p strictRules) v477InputRefusal(s string) (string, string) {
	// AST callers also inspect the NFC spelling, without clearing a refusal
	// of the original spelling. This is another veto, never normalization-based
	// permission. Whole-line character validation is owned by the raw parser.
	if normalized := norm.NFC.String(s); normalized != s {
		if id, hint := p.v477RawInputRefusal(normalized); id != "" {
			return id, hint
		}
	}
	return p.v477RawInputRefusal(s)
}

func (p strictRules) v477RawInputRefusal(s string) (string, string) {
	for _, tok := range v477Words.FindAllString(s, -1) {
		if !v477TokenLettersOK(tok) {
			return "input.non_ascii_letter", v477LetterHint
		}
	}
	// Letters outside any token (none today) are still checked one by one.
	for _, r := range s {
		if r > 127 && unicode.IsLetter(r) && v477LetterScript(r) == "" {
			return "input.non_ascii_letter", v477LetterHint
		}
	}
	hits := p.v477Misspellings(s)
	// Source order makes the diagnostic deterministic, including tied distances.
	for _, w := range v477Words.FindAllString(strings.ToLower(s), -1) {
		if f := hits[w]; f != "" {
			return "input.function_word_typo", fmt.Sprintf("possible misspelling of %q", f)
		}
	}
	return "", ""
}

// Controlled universal subject boundary: a determiner, optional the, and
// lexical noun phrase. The first noun ends the subject; a conjunction extends
// it only when the next phrase is also nominal. Never scan the object for it.
func (p strictRules) v477Subject(s string) (words []string, end int, plural bool) {
	words = v477Words.FindAllString(normalizeClause(s), -1)
	if len(words) < 3 || (words[0] != "every" && words[0] != "each" && words[0] != "all") {
		return words, 0, false
	}
	i := 1
	if words[i] == "the" {
		i++
	}
	for i < len(words)-1 && !p.isSingularNoun(words[i]) && !p.isPluralMassNoun(words[i]) && p.isAdjective(words[i]) {
		// After all, a nationality/adjective immediately before the finite
		// predicate is itself the nominal head (All Japanese read ...).
		// Keep the existing every/each subject parser unchanged.
		if words[0] == "all" && (lex.IsVerb(words[i+1]) || v477PredicateVerbs[words[i+1]] || ambFinite[words[i+1]]) {
			break
		}
		i++
	}
	// A reviewed nominal compound/adjective sequence can precede the head
	// (all red sheep). Stop before finite verbs, PPs and predicate adverbs.
	for i+1 < len(words)-1 && (p.isSingularNoun(words[i+1]) || p.isPluralMassNoun(words[i+1])) && !lex.IsVerb(words[i+1]) && !v477PredicateVerbs[words[i+1]] && !ambFinite[words[i+1]] && !v477PositiveAdverbs[words[i+1]] && !frameSentenceAdverbs[words[i+1]] {
		i++
	}
	if i >= len(words)-1 {
		return words, 0, false
	}
	// All quantifies a plural subject for every head, including unknown,
	// declared, mass and nationality nouns. No noun catalog grants exceptions.
	plural = words[0] == "all"
	end = i + 1
	if end+1 < len(words) && words[end] == "and" {
		j := end + 1
		if words[j] == "the" {
			j++
		}
		if j < len(words)-1 && (p.isSingularNoun(words[j]) || p.isPluralMassNoun(words[j])) {
			plural = true
			end = j + 1
		}
	}
	return
}

func (p strictRules) v477AdverbialRefused(s string) bool {
	if strings.Contains(normalizeClause(s), " is such that ") {
		return false
	}
	words, end, _ := p.v477Subject(s)
	if end == 0 {
		return false
	}
	if boundary := p.v4794NarrowRestrictorEnd(s); boundary > 0 {
		end = boundary
	}
	// Restrictors belong to the subject, not the predicate. Reuse the
	// controlled relative parser; the existing situation-frame syntax also
	// exposes a literal main copula outside its parenthesized restrictor.
	normalized := normalizeClause(s)
	if relativeMarker(normalized) {
		if q, ok := relativeQuant(normalized); ok && strings.HasPrefix(q.body, relativeHole+" ") {
			words = v477Words.FindAllString(strings.TrimPrefix(q.body, relativeHole+" "), -1)
			end = 0
		}
		if strings.HasPrefix(normalized, "every situation in which ") {
			depth := 0
			for i, r := range normalized {
				if r == '(' {
					depth++
				}
				if r == ')' {
					depth--
				}
				if depth == 0 && strings.HasPrefix(normalized[i:], " is a situation in which ") {
					words = v477Words.FindAllString(normalized[i:], -1)
					end = 0
					break
				}
			}
		}
	}
	for i := end; i < len(words); i++ {
		w := words[i]
		// The lead's closed degree shape is lexical permission only in a
		// copular adjective slot, including a coordinated adjective.
		if i > end && v479Copulas[words[end]] && v479DegreeAdverbs[w] && i+1 < len(words) && p.v479Adjective(words[i+1]) && (v479Copulas[words[i-1]] || words[i-1] == "and" || words[i-1] == "or") {
			continue
		}
		if (w == "hardly" || w == "scarcely" || w == "barely") && i+1 < len(words) && words[i+1] == "any" {
			continue
		}
		// "just/only/exactly + numeral" is a predicate-internal determiner
		// (read just one book = read exactly one book), covered by the
		// every-first convention. "only" before anything else stays refused.
		if v477NumeralFocus[w] && i+1 < len(words) && v477Numeral(words[i+1]) {
			continue
		}
		if w == "only" {
			return true
		}
		if v478PPStart(words, i) && !p.v478NonAdverbialPP(words, i, end) && !p.v478PPAllowed(words, i) {
			return true
		}
		if v477PositiveAdverbs[w] || v477Manner(w) {
			continue
		}
		// A quantity word before a finite predicate is an adverbial, not
		// its nominal object: "little attends" differs from "reads little".
		// This closed POS/context classification cannot grant an exception
		// to the positive-adverb allowlist checked above.
		if i == end && (singularPartitiveWords[w] || singularClosedWords[w]) && i+1 < len(words) {
			next := words[i+1]
			if lex.IsVerb(next) || v477PredicateVerbs[next] || ambFinite[next] || frameIntransitives[next] || frameTransitives[next] {
				return true
			}
		}
		// Lexically evidenced or contextual names are nominal arguments.
		if p.slotNames != nil && (*p.slotNames)[w] {
			continue
		}
		// -ly adjectives/nouns retain their nominal/copular use, not an
		// unrestricted adverb use (friendly child; is unlikely to pass).
		if strings.HasSuffix(w, "ly") && (p.isAdjective(w) || frameLyAdjectives[w] || frameLyNouns[w]) && ((i > end && (words[i-1] == "is" || words[i-1] == "are" || words[i-1] == "was" || words[i-1] == "were")) || (i+1 < len(words) && (p.isSingularNoun(words[i+1]) || p.isPluralMassNoun(words[i+1])))) {
			continue
		}
		if frameLyNouns[w] {
			continue
		}
		// Continuation/frequency words must not be laundered through another POS.
		if frameSentenceAdverbs[w] || ambAdvs[w] || w == "still" || w == "ever" || w == "yet" || w == "anymore" || w == "once" || w == "again" || w == "only" || w == "longer" || strings.HasSuffix(w, "ly") {
			return true
		}
		if framePrepositions[w] || v477Known(w) || p.v477Declared(w) {
			continue
		}
		return true
	}
	return false
}

// Coordination is plural even when its conjuncts are names. Stop at the first
// registered finite head, so coordination in the predicate/object is untouched.
func (p strictRules) v477PluralSubject(s string) bool {
	s = p.v4794MaskNames(s)
	if p.v4794NarrowRestrictorEnd(s) > 0 {
		return false
	}
	if _, end, plural := p.v477Subject(s); end > 0 {
		return plural
	}
	// Literal encodings and explicit scopes are not coordinated subjects.
	if strings.ContainsAny(s, "{}") || strings.Contains(normalizeClause(s), " is such that ") {
		return false
	}
	words := v477Words.FindAllString(normalizeClause(s), -1)
	if len(words) == 0 {
		return false
	}
	if frameOpeners[words[0]] && words[0] != "all" && words[0] != "every" && words[0] != "each" && words[0] != "the" {
		return false
	}
	for i, w := range words {
		if framePredicates[w] || frameIntransitives[w] || frameTransitives[w] || ambFinite[w] || lex.IsVerb(w) {
			return false
		}
		if w == "and" {
			left := words[:i]
			// A preceding whole clause or PP is not a nominal conjunct.
			nominal := p.singularName(left) || (len(left) == 1 && lex.IsName(left[0]))
			if len(left) > 0 && left[0] == "the" {
				left = left[1:]
			}
			if len(left) > 0 {
				lexical := p.isSingularNoun(left[len(left)-1]) || p.isPluralMassNoun(left[len(left)-1])
				for _, modifier := range left[:len(left)-1] {
					lexical = lexical && p.isAdjective(modifier)
				}
				nominal = nominal || lexical
			}
			// Number comes from the nominal conjunction, not a verb table:
			// Alice and Bob shed/frob must be plural even for an unknown verb.
			return nominal
		}
	}
	return false
}
