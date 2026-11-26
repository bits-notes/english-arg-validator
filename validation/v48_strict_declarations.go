package validation

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/bits-notes/english-arg-validator/validation/lexicon"
)

var strictDeclarationHeader = regexp.MustCompile(`(?i)^(names|places|nouns|adjectives|plural nouns|verbs|adverbs):\s*(.*)$`)
var strictDeclarationLabels = append(append([]string(nil), declarationLabels...), "adverbs")

// Strict vocabulary declarations extend lexical categories, never grammar.
// Legacy ParseDeclarations also imposes historical English-heuristic vetoes
// (including the name Bob); those are not S1's vocabulary contract.
func strictDeclarations(text string, extra Vocabulary) (string, Vocabulary, *DeclarationReport, Result) {
	groups := append(extra.groups(), extra.Adverbs)
	lines := strings.Split(text, "\n")
	n := 0
	for n < len(lines) {
		m := strictDeclarationHeader.FindStringSubmatch(lines[n])
		if m == nil {
			break
		}
		for i, label := range strictDeclarationLabels {
			if strings.EqualFold(m[1], label) {
				groups[i] = append(append([]string(nil), groups[i]...), m[2])
			}
		}
		n++
	}
	body := strings.Join(lines[n:], "\n")
	normalized := make([][]string, len(groups))
	report := &DeclarationReport{Names: []string{}, Nouns: []string{}, Adjectives: []string{}, PluralNouns: []string{}, Places: []string{}, Unused: []string{}}
	used := []*[]string{&report.Names, &report.Nouns, &report.Adjectives, &report.PluralNouns, &report.Places, &report.Verbs, &report.Adverbs}
	count := 0
	categories := map[string]int{}
	spellings := map[string]string{}
	for i, entries := range groups {
		seen := map[string]bool{}
		for _, entry := range entries {
			for _, word := range strings.Split(entry, ",") {
				word = strings.TrimSpace(word)
				key := strings.ToLower(word)
				parts := []string{key}
				if i == 0 || i == 1 || i == 4 {
					parts = strings.Fields(key)
				}
				if i == 5 {
					parts = strings.Split(key, ":")
				}
				valid := len(parts) > 0 && len(parts) <= 2 || i == 0 || i == 4
				if i == 1 {
					valid = len(parts) > 0 && len(parts) <= 4
				}
				for _, part := range parts {
					if !declarationToken.MatchString(part) || strictDeclarationClosed(part) || strictScopeWords[part] || strictFunctions[part] || wordSet("was did")[part] {
						valid = false
					}
				}
				if !valid {
					e := &strictError{"strict.unknown_word", "Use Names: Alice; Nouns: student; Adjectives: happy; Verbs: glorp:glorps. Grammar words cannot be declared."}
					return body, Vocabulary{}, nil, Result{Passed: false, Message: e.Error(), Details: map[string]any{"refusal": StepRefusal{Rule: e.rule, RuleSource: "strict", Hint: e.hint, Span: RefusalSpan{Text: word, End: len([]rune(word))}}}}
				}
				if i == 6 && strictAdverbExcluded(key) {
					return body, Vocabulary{}, nil, declarationFailure("strict.adverb_excluded", word, "This adverb has scope or discipline/institution readings; seal the predicate.")
				}
				categoryWords := []string{key}
				if i == 5 {
					categoryWords = parts
				}
				for _, categoryWord := range categoryWords {
					if old, ok := categories[categoryWord]; ok && old != i {
						return body, Vocabulary{}, nil, declarationFailure("strict.ambiguous", categoryWord, "Use one category per word per argument.")
					}
					categories[categoryWord] = i
				}
				// Legacy decl.constant_collision (design review v47.9.7, r14/codexB/053): "Alice" and "ALICE" are distinct
				// declarations that fold together; refuse instead of silently merging them.
				if i == 0 || i == 4 {
					if previous, ok := spellings[key]; ok && previous != word {
						return body, Vocabulary{}, nil, declarationFailure("decl.constant_collision", word, fmt.Sprintf("Declarations %q and %q collide after case folding.", previous, word))
					}
					spellings[key] = word
				}
				if seen[key] {
					continue
				}
				seen[key] = true
				count++
				if i != 0 && i != 4 {
					word = key
				}
				normalized[i] = append(normalized[i], word)
				inUse := strings.Contains(strings.ToLower(body), key)
				if i == 5 {
					base, third, explicit := strings.Cut(key, ":")
					if !explicit {
						third = strictVerbThird(base)
					}
					inUse = strings.Contains(strings.ToLower(body), base) || strings.Contains(strings.ToLower(body), third)
				}
				if inUse {
					*used[i] = append(*used[i], word)
				} else {
					report.Unused = append(report.Unused, strictDeclarationLabels[i]+": "+word)
				}
			}
		}
	}
	v := Vocabulary{Names: normalized[0], Nouns: normalized[1], Adjectives: normalized[2], PluralNouns: normalized[3], Places: normalized[4], Verbs: normalized[5]}
	v.Adverbs = normalized[6]
	if count == 0 {
		report = nil
	}
	return body, v, report, Result{Passed: true}
}

// strictLegacyDeclarationVetoes runs the legacy declaration validator (ParseDeclarations) on the single-token strict
// declarations, minus verbs and adverbs, which legacy does not know.
func strictLegacyDeclarationVetoes(body string, v Vocabulary) Result {
	single := func(ws []string) []string {
		var out []string
		for _, w := range ws {
			if !strings.ContainsAny(strings.TrimSpace(w), " \t") {
				out = append(out, w)
			}
		}
		return out
	}
	// design review split (11/24): strict's grammar is positional, so a NAME vetoed only by the pure homograph lists
	// (name_forbidden / declaration_forbidden, e.g. "Bob") is allowed. Every soundness category still applies, and
	// nouns/adjectives keep the full legacy vetoes.
	// Names are checked here for the soundness categories only; name/noun homograph collisions are covered by strict's
	// own one-category-per-word rule (strict.ambiguous).
	lowerTokens := map[string]bool{}
	for _, w := range declarationWords.FindAllString(body, -1) {
		if w == strings.ToLower(w) {
			lowerTokens[w] = true
		}
	}
	for _, n := range v.Names {
		for _, part := range strings.Fields(n) {
			if strictNameSoundnessVeto(part) {
				return declarationFailure("decl.closed_word", n, "Closed, quantity, collective, numeral, quantifier, frame and function-word-lookalike vocabulary cannot be declared as a name.")
			}
		}
		// Legacy decl.name_collision is a soundness guard here (r4/codexB/052: "Names: Rose. Rose is red ⊢ rose is
		// red"): a declared name may not also occur in lowercase as a common noun or adjective. Single letters are
		// witness names and exempt.
		w := strings.ToLower(n)
		if len([]rune(w)) > 1 && lowerTokens[w] && (lexicon.IsSingularNoun(w) || lexicon.IsPluralMassNoun(w) || lexicon.IsAdjective(w) || v.has(1, w) || v.has(2, w)) {
			return declarationFailure("decl.name_collision", n, "A name cannot also occur in lowercase as a common noun or adjective in this argument.")
		}
	}
	legacy := Vocabulary{Nouns: single(v.Nouns), Adjectives: single(v.Adjectives), PluralNouns: single(v.PluralNouns), Places: single(v.Places)}
	_, _, _, r := ParseDeclarations(body, legacy)
	return r
}

// strictNameSoundnessVeto: the legacy soundness categories for a declared name (not the pure homograph lists
// name_forbidden / declaration_forbidden, which strict's positional grammar makes unnecessary for names).
func strictNameSoundnessVeto(name string) bool {
	w := strings.ToLower(name)
	return singularClosedWord(w) || declarationClosed[w] || declarationCollectives[w] || framePrepositions[w] ||
		crossStatementPronoun(w) || crossStatementPossessive(w) || declarationLookalike(name) != "" ||
		lexicon.IsPluralMassNoun(w) && !lexicon.IsMassNoun(w)
}

// EmitStrictDeclarationHeader keeps strict flags and headers on the same path,
// including positional homographs and adverbs, without changing legacy emit.
func EmitStrictDeclarationHeader(input string, extra Vocabulary) (string, Result) {
	body, v, _, r := strictDeclarations(input, extra)
	if !r.Passed {
		return "", r
	}
	var b strings.Builder
	for i, words := range append(v.groups(), v.Adverbs) {
		if len(words) > 0 {
			label := strictDeclarationLabels[i]
			b.WriteString(strings.ToUpper(label[:1]) + label[1:] + ": " + strings.Join(words, ", ") + "\n")
		}
	}
	return b.String() + body + "\n", r
}
func strictDeclarationClosed(s string) bool {
	return wordSet("every each some no the that a an is not identical to does both and either or if then only it case such all most many few several will would shall should can could must may might believes believe knows know says say thinks think wants want just merely even always never often sometimes usually frequently who which whose than")[s]
}
