// Frozen 0279d07 lexical/subject guard, renamed only, for the optional
// differential corpus audit. Never called by the production gate.
package validation

import (
	"fmt"
	lex "github.com/bits-notes/english-arg-validator/validation/lexicon"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

const v478OldPluralHint = "Write the rule with singular 'every N' (Every sheep sheds wool)."

// The complete letter allowlist from Latin-1 Supplement and Latin Extended-A.
// Multiplication/division signs are not letters. Symbols and combining marks
// are deliberately outside this check; Greek/Cyrillic letters never pass it.
const v478OldLatinLetters = "ªºÀÁÂÃÄÅÆÇÈÉÊËÌÍÎÏÐÑÒÓÔÕÖØÙÚÛÜÝÞßàáâãäåæçèéêëìíîïðñòóôõöøùúûüýþÿĀāĂăĄąĆćĈĉĊċČčĎďĐđĒēĔĕĖėĘęĚěĜĝĞğĠġĢģĤĥĦħĨĩĪīĬĭĮįİıĲĳĴĵĶķĸĹĺĻļĽľĿŀŁłŃńŅņŇňŉŊŋŌōŎŏŐőŒœŔŕŖŗŘřŚśŜŝŞşŠšŢţŤťŦŧŨũŪūŬŭŮůŰűŲųŴŵŶŷŸŹźŻżŽžſ"

var v478OldWords = regexp.MustCompile(`[\pL\pN]+(?:['’][\pL\pN]+)?`)
var v478OldFunctionWords = strings.Fields("not never no none every each all some any only if then or and")

// Positive frequency/degree vocabulary: still/ever/yet/anymore/once/again
// are excluded because their temporal or continuation readings change scope.
var v478OldPositiveAdverbs = wordSet("always usually often sometimes frequently generally typically regularly daily weekly monthly yearly very quite fully completely entirely really too also extremely highly deeply purely wholly totally")
var v478OldExcludedBases = wordSet("infrequent occasional rare seldom scarce hard bare uncommon sporadic intermittent near mere virtual approximate partial exclusive sole apparent supposed alleged putative ostensible probable possible necessary")

// Reviewed lexical gaps in the generated noun/adjective lists and finite
// register. These spellings supply a POS, never an inflection conversion.
var v478OldPredicateVerbs = wordSet("shed sheds sit sits sat attend attends attended avoid avoids avoided deny denies denied refuse refuses refused lack lacks lacked weave weaves wove retract retracts retracted prevent prevents prevented")
var v478OldPredicateAdjectives = wordSet("same numerous taller better worse preferable")
var v478OldOtherAdverbs = wordSet("ever anymore nevermore seldomly infrequently occasionally uncommonly sporadically intermittently")
var v478OldGrammar = wordSet("a an the is are was were am be been being has have had do does did to of in on at by from for with into onto under over through between beside as than that which who whom whose and or not no never none every each all some any only if then exactly least most one two three four five six seven eight nine ten little much more less both either neither it its their his her this these those such there can could will would shall should must may might cannot next u v w x y z")

// Focus words that, directly before a numeral, form a quantity determiner.
var v478OldNumeralFocus = wordSet("just only exactly")

func v478OldNumeral(w string) bool {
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

func v478OldManner(w string) bool {
	if !strings.HasSuffix(w, "ly") {
		return false
	}
	base := strings.TrimSuffix(w, "ly")
	if strings.HasSuffix(base, "i") {
		base = strings.TrimSuffix(base, "i") + "y"
	}
	return lex.IsAdjective(base) && !v478OldExcludedBases[base]
}

func (p strictRules) v478OldDeclared(w string) bool {
	if p.vocabulary != nil {
		for _, g := range p.vocabulary.groups() {
			for _, entry := range g {
				for _, token := range v478OldWords.FindAllString(strings.ToLower(entry), -1) {
					if token == w {
						return true
					}
				}
			}
		}
	}
	return false
}

func v478OldKnown(w string) bool {
	return v478OldPredicateVerbs[w] || v478OldPredicateAdjectives[w] || quantityNouns[w] || quantityNumerals[w] || singularPartitiveWords[w] || extensionalVerbHeads[w] || lex.IsSingularNoun(w) || lex.IsPluralMassNoun(w) || lex.IsAdjective(w) || lex.IsName(w) || lex.IsVerb(w) || v478OldGrammar[w] || declarationClosed[w] || singularClosedWords[w] || frameOpeners[w] || framePredicates[w] || frameIntransitives[w] || frameTransitives[w] || ambFinite[w] || ambAdvs[w] || ambNums[w] || v478OldPositiveAdverbs[w] || v478OldManner(w)
}

// Levenshtein distance <= 1, with adjacent transpositions. Linear in token
// length, no matrix allocation. Exact function words are known words.
func v478OldNear(left, right string) bool {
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

func (p strictRules) v478OldMisspellings(s string) map[string]string {
	hits := map[string]string{}
	for _, w := range v478OldWords.FindAllString(strings.ToLower(s), -1) {
		if v478OldKnown(w) || lex.IsDeclarationForbidden(w) || v478OldOtherAdverbs[w] || frameSentenceAdverbs[w] || p.v478OldDeclared(w) {
			continue
		}
		for _, f := range v478OldFunctionWords {
			if v478OldNear(w, f) {
				hits[w] = f
				break
			}
		}
	}
	return hits
}

// Non-Latin scripts with no Latin-confusable letters, allowed as whole
// single-script tokens (東京, Москва is not). An allowlist: Greek, Cyrillic,
// Armenian, Cherokee, Coptic, Latin letters outside v478OldLatinLetters and every
// unlisted script are refused. Han/Hiragana/Katakana/Hangul form one group, so
// Japanese and Korean words mixing them are single-script here.
var v478OldSafeScripts = []struct {
	group string
	table *unicode.RangeTable
}{
	{"cjk", unicode.Han}, {"cjk", unicode.Hiragana}, {"cjk", unicode.Katakana}, {"cjk", unicode.Hangul},
	{"arabic", unicode.Arabic}, {"hebrew", unicode.Hebrew}, {"thai", unicode.Thai}, {"lao", unicode.Lao},
	{"devanagari", unicode.Devanagari}, {"bengali", unicode.Bengali}, {"gurmukhi", unicode.Gurmukhi},
	{"gujarati", unicode.Gujarati}, {"tamil", unicode.Tamil}, {"telugu", unicode.Telugu},
	{"kannada", unicode.Kannada}, {"malayalam", unicode.Malayalam},
}

const v478OldLetterHint = `Retype the word in plain letters ("not"); write a Greek or Cyrillic name in Latin letters (Moskva), or declare it.`

// Shared-script letters used inside Japanese words: ー (long vowel mark), 々 (iteration mark).
const v478OldCJKCommonLetters = "ー々ゝゞヽヾ"

// v478OldLetterScript returns the script group of a letter, or "" if the letter
// is not allowed at all.
func v478OldLetterScript(r rune) string {
	if r <= 127 || strings.ContainsRune(v478OldLatinLetters, r) {
		return "latin"
	}
	if strings.ContainsRune(v478OldCJKCommonLetters, r) {
		return "cjk"
	}
	for _, s := range v478OldSafeScripts {
		if unicode.Is(s.table, r) {
			return s.group
		}
	}
	return ""
}

func v478OldTokenLettersOK(tok string) bool {
	script := ""
	for _, r := range tok {
		if !unicode.IsLetter(r) {
			continue
		}
		g := v478OldLetterScript(r)
		if g == "" || (script != "" && g != script) {
			return false
		}
		script = g
	}
	return true
}

func (p strictRules) v478OldInputRefusal(s string) (string, string) {
	for _, tok := range v478OldWords.FindAllString(s, -1) {
		if !v478OldTokenLettersOK(tok) {
			return "input.non_ascii_letter", v478OldLetterHint
		}
	}
	// Letters outside any token (none today) are still checked one by one.
	for _, r := range s {
		if r > 127 && unicode.IsLetter(r) && v478OldLetterScript(r) == "" {
			return "input.non_ascii_letter", v478OldLetterHint
		}
	}
	hits := p.v478OldMisspellings(s)
	// Source order makes the diagnostic deterministic, including tied distances.
	for _, w := range v478OldWords.FindAllString(strings.ToLower(s), -1) {
		if f := hits[w]; f != "" {
			return "input.function_word_typo", fmt.Sprintf("possible misspelling of %q", f)
		}
	}
	return "", ""
}

// Controlled universal subject boundary: a determiner, optional the, and
// lexical noun phrase. The first noun ends the subject; a conjunction extends
// it only when the next phrase is also nominal. Never scan the object for it.
func (p strictRules) v478OldSubject(s string) (words []string, end int, plural bool) {
	words = v478OldWords.FindAllString(normalizeClause(s), -1)
	if len(words) < 3 || (words[0] != "every" && words[0] != "each" && words[0] != "all") {
		return words, 0, false
	}
	i := 1
	if words[i] == "the" {
		i++
	}
	for i < len(words)-1 && !p.isSingularNoun(words[i]) && !p.isPluralMassNoun(words[i]) && p.isAdjective(words[i]) {
		i++
	}
	// A reviewed nominal compound/adjective sequence can precede the head
	// (all red sheep). Stop before finite verbs, PPs and predicate adverbs.
	for i+1 < len(words)-1 && (p.isSingularNoun(words[i+1]) || p.isPluralMassNoun(words[i+1])) && !lex.IsVerb(words[i+1]) && !v478OldPredicateVerbs[words[i+1]] && !ambFinite[words[i+1]] && !v478OldPositiveAdverbs[words[i+1]] && !frameSentenceAdverbs[words[i+1]] {
		i++
	}
	if i >= len(words)-1 {
		return words, 0, false
	}
	plural = words[0] == "all" && ((p.isSingularNoun(words[i]) && p.isPluralMassNoun(words[i])) || lex.IsNumberInvariantNoun(words[i]))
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

func (p strictRules) v478OldAdverbialRefused(s string) bool {
	if strings.Contains(normalizeClause(s), " is such that ") {
		return false
	}
	words, end, _ := p.v478OldSubject(s)
	if end == 0 {
		return false
	}
	// Restrictors belong to the subject, not the predicate. Reuse the
	// controlled relative parser; the existing situation-frame syntax also
	// exposes a literal main copula outside its parenthesized restrictor.
	normalized := normalizeClause(s)
	if relativeMarker(normalized) {
		if q, ok := relativeQuant(normalized); ok && strings.HasPrefix(q.body, relativeHole+" ") {
			words = v478OldWords.FindAllString(strings.TrimPrefix(q.body, relativeHole+" "), -1)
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
					words = v478OldWords.FindAllString(normalized[i:], -1)
					end = 0
					break
				}
			}
		}
	}
	for i := end; i < len(words); i++ {
		w := words[i]
		if (w == "hardly" || w == "scarcely" || w == "barely") && i+1 < len(words) && words[i+1] == "any" {
			continue
		}
		// "just/only/exactly + numeral" is a predicate-internal determiner
		// (read just one book = read exactly one book), covered by the
		// every-first convention. "only" before anything else stays refused.
		if v478OldNumeralFocus[w] && i+1 < len(words) && v478OldNumeral(words[i+1]) {
			continue
		}
		if v478OldPositiveAdverbs[w] || v478OldManner(w) {
			continue
		}
		// A quantity word before a finite predicate is an adverbial, not
		// its nominal object: "little attends" differs from "reads little".
		// This closed POS/context classification cannot grant an exception
		// to the positive-adverb allowlist checked above.
		if i == end && (singularPartitiveWords[w] || singularClosedWords[w]) && i+1 < len(words) {
			next := words[i+1]
			if lex.IsVerb(next) || v478OldPredicateVerbs[next] || ambFinite[next] || frameIntransitives[next] || frameTransitives[next] {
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
		if framePrepositions[w] || v478OldKnown(w) || p.v478OldDeclared(w) {
			continue
		}
		return true
	}
	return false
}

// Coordination is plural even when its conjuncts are names. Stop at the first
// registered finite head, so coordination in the predicate/object is untouched.
func (p strictRules) v478OldPluralSubject(s string) bool {
	if _, end, plural := p.v478OldSubject(s); end > 0 {
		return plural
	}
	// Literal encodings and explicit scopes are not coordinated subjects.
	if strings.ContainsAny(s, "{}") || strings.Contains(normalizeClause(s), " is such that ") {
		return false
	}
	words := v478OldWords.FindAllString(normalizeClause(s), -1)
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
