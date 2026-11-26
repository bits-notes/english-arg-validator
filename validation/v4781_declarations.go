package validation

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	"github.com/bits-notes/english-arg-validator/validation/lexicon"
	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

// declarationFunctionWords is the single lookalike inventory. Reuse the closed
// determiner, quantity/partitive, numeral and pronoun sets. declarationClosed
// also contains open-class weather/frame predicates: only its connective/modal
// prefix and ordinal segment belong here, not those predicates. No generated
// noun/adjective exclusions or productive "no..." prefixes are fuzzy matched.
//
// Only the core negation/quantifier/connective list (declarationFuzzyFunctionWords) is fuzzy matched at edit
// distance 1 (for words of 4+ letters); words merged in from the other closed sets are exact matches only, so an
// ordinary noun one letter from a merged determiner ("ore" ~ "more") is not refused.
var declarationFuzzyFunctionWords = wordSet("no not nor or if and all any few nobody none never every each some only then hardly scarcely barely rarely seldom neither nothing nowhere without unless except")

var declarationFunctionWords = func() []string {
	words := wordSet("no not nor or if and all any few nobody none never every each some only then hardly scarcely barely rarely seldom neither nothing nowhere without unless except")
	for _, set := range []map[string]bool{termDeterminers, singularClosedWords, singularPartitiveWords, quantityNumerals, nonReferringTermWords, indefiniteHeads} {
		for w := range set {
			words[w] = true
		}
	}
	for w := range declarationConnectivesModalsOrdinals {
		words[w] = true
	}
	out := make([]string, 0, len(words))
	for w := range words {
		out = append(out, w)
	}
	sort.Strings(out)
	return out
}()

func declarationKey(word string) string {
	return cases.Fold().String(strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, norm.NFD.String(word)))
}

func declarationParts(word string) []string {
	return append([]string{word}, strings.FieldsFunc(word, func(r rune) bool {
		return r == '-' || unicode.IsSpace(r) || r == '\'' || r == '’' || r == '‘'
	})...)
}

// Exact matches win over fuzzy matches; sorted inventory makes hints stable.
func declarationLookalike(word string) string {
	return declarationLookalikeParts(declarationParts(word))
}

func declarationLookalikeParts(parts []string) string {
	for i := range parts {
		parts[i] = declarationKey(parts[i])
	}
	for _, near := range []bool{false, true} {
		for _, key := range parts {
			for _, f := range declarationFunctionWords {
				if !near && key == f || near && len(f) >= 4 && declarationFuzzyFunctionWords[f] && v477Near(key, f) {
					return f
				}
			}
		}
	}
	return ""
}

func declarationAlreadyClosed(word string) bool {
	for _, part := range append([]string{strings.ToLower(word)}, strings.Split(strings.ToLower(word), "-")...) {
		if declarationWholeClosed(part) {
			return true
		}
	}
	return false
}

func declarationWholeClosed(word string) bool {
	w := strings.ToLower(word)
	return singularClosedWord(w) || lexicon.IsNameForbidden(w) || lexicon.IsDeclarationForbidden(w) || declarationClosed[w] || declarationCollectives[w] || framePrepositions[w] || crossStatementPronoun(w) || crossStatementPossessive(w)
}

func declarationLookalikeFailure(input, category, word, matched string) Result {
	hint := fmt.Sprintf("this declaration looks like the function word %q; choose another word", matched)
	r := declarationFailure("decl.function_word_lookalike", word, hint)
	refusal := r.Details["refusal"].(StepRefusal)
	refusal.Hint = hint
	notes := r.Details["notes"].([]StrictNote)
	notes[0].Since = "v47.8.1"
	notes[0].Fix = []string{hint}
	for i, line := range strings.Split(strings.ReplaceAll(input, "\r\n", "\n"), "\n") {
		m := declarationHeader.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil || !strings.EqualFold(m[1], category) {
			continue
		}
		for _, entry := range strings.Split(m[2], ",") {
			if strings.TrimSpace(entry) == word {
				r.Details["line"] = i + 1
				refusal.Why = fmt.Sprintf("line %d: %s", i+1, hint)
				r.Message = fmt.Sprintf("decl.function_word_lookalike: line %d: %q: %s", i+1, word, hint)
				r.Details["refusal"] = refusal
				return r
			}
		}
	}
	r.Details["refusal"] = refusal
	return r
}
