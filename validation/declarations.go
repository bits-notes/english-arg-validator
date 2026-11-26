package validation

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/bits-notes/english-arg-validator/validation/lexicon"
)

// Vocabulary is an evaluation-local extension of lexical lists, never of rules.
// Entries may be comma lists. Names preserve case; other entries are lowercased.
type Vocabulary struct {
	Adverbs     []string `json:"adverbs,omitempty"`
	Verbs       []string `json:"verbs,omitempty"`
	Names       []string `json:"names"`
	Places      []string `json:"places"`
	Nouns       []string `json:"nouns"`
	Adjectives  []string `json:"adjectives"`
	PluralNouns []string `json:"plural_nouns"`
}

// DeclarationReport lists used declarations by category and unused declarations
// as "category: word" strings. Empty categories encode as arrays, not null.
type DeclarationReport struct {
	Adverbs     []string `json:"adverbs,omitempty"`
	Verbs       []string `json:"verbs,omitempty"`
	Names       []string `json:"names"`
	Places      []string `json:"places"`
	Nouns       []string `json:"nouns"`
	Adjectives  []string `json:"adjectives"`
	PluralNouns []string `json:"plural_nouns"`
	Unused      []string `json:"unused"`
}

var declarationToken = regexp.MustCompile(`^[\pL]+(?:-[\pL]+)*$`)
var alphanumericDeclaredName = regexp.MustCompile(`^\p{Lu}\pL*[0-9]+$`)
var compoundDeclaredName = regexp.MustCompile(`^\p{Lu}\pL+(?:[- ]\pL+)+$`)
var declarationWords = regexp.MustCompile(`[\pL]+(?:-[\pL]+)*`)
var declarationHeader = regexp.MustCompile(`(?i)^(names|places|nouns|adjectives|plural nouns|verbs):\s*(.*)$`)
var declarationCollectives = wordSet("group set team crowd committee family army audience class herd flock pack swarm fleet staff crew gang jury public population community couple pair bunch collection aggregate assembly congregation consortium multitude mob troop troupe band company society")
var declarationConnectivesModalsOrdinals = wordSet("and or but nor if iff then therefore thus hence so because unless although though whether either neither not never cannot can could may might must shall should will would ought first second third fourth fifth sixth seventh eighth ninth tenth eleventh twelfth thirteenth fourteenth fifteenth sixteenth seventeenth eighteenth nineteenth twentieth thirtieth fortieth fiftieth sixtieth seventieth eightieth ninetieth hundredth thousandth millionth billionth")
var declarationClosed = func() map[string]bool {
	words := wordSet("true false case possible necessary likely unlikely certain clear obvious seems appears follows rains snows hails drizzles pours sleets thunders raining snowing hailing drizzling pouring sleeting thundering")
	for w := range declarationConnectivesModalsOrdinals {
		words[w] = true
	}
	return words
}()

func (v Vocabulary) groups() [][]string {
	return [][]string{v.Names, v.Nouns, v.Adjectives, v.PluralNouns, v.Places, v.Verbs}
}

var declarationLabels = []string{"names", "nouns", "adjectives", "plural nouns", "places", "verbs"}

func declarationFailure(rule, word, why string) Result {
	note := StrictNote{ID: rule, Name: "Unsafe vocabulary declaration", Since: "v47.2", Why: why, AlsoRefuses: []string{word}, Fix: []string{"Remove the declaration; use an admissible singular name or description."}}
	refusal := StepRefusal{Span: RefusalSpan{Text: word, End: len([]rune(word))}, Rule: rule, Why: why, AlsoRefuses: note.AlsoRefuses, Hint: note.Fix[0], RuleSource: "declaration"}
	return Result{Passed: false, Message: fmt.Sprintf("%s: %q: %s", rule, word, why), Details: map[string]any{"rule": rule, "notes": []StrictNote{note}, "refusal": refusal}}
}

// ParseDeclarations merges flags with leading header lines. It does not accept
// any other unnumbered text: the ordinary syntax parser still checks the body.
func ParseDeclarations(input string, extra Vocabulary) (string, Vocabulary, *DeclarationReport, Result) {
	body := strings.ReplaceAll(strings.ReplaceAll(input, "\r\n", "\n"), "\r", "\n")
	lines := strings.Split(strings.TrimSpace(body), "\n")
	groups := extra.groups()
	n := 0
	for n < len(lines) {
		m := declarationHeader.FindStringSubmatch(lines[n])
		if m == nil {
			break
		}
		for i, label := range declarationLabels {
			if strings.EqualFold(m[1], label) {
				groups[i] = append(append([]string(nil), groups[i]...), m[2])
			}
		}
		n++
	}
	body = strings.Join(lines[n:], "\n")
	normalized := make([][]string, 6)
	constantSpellings := map[string]string{}
	constantCategories := map[string]int{}
	for i, entries := range groups {
		seen := map[string]bool{}
		for _, entry := range entries {
			for _, word := range strings.Split(entry, ",") {
				word = strings.TrimSpace(word)
				if i == 5 {
					word = strings.ToLower(word)
					base, third, explicit := strings.Cut(word, ":")
					if !declarationToken.MatchString(base) || explicit && !declarationToken.MatchString(third) || strictDeclarationClosed(base) || explicit && strictDeclarationClosed(third) {
						return body, Vocabulary{}, nil, declarationFailure("decl.token", word, "Use Verbs: base or Verbs: base:third; closed words cannot be declared.")
					}
					if !seen[word] {
						normalized[i] = append(normalized[i], word)
						seen[word] = true
					}
					continue
				}
				if i == 0 || i == 4 {
					key := declarationKey(word)
					if previous, ok := constantSpellings[key]; ok && previous != word {
						return body, Vocabulary{}, nil, declarationFailure("decl.constant_collision", word, fmt.Sprintf("Declarations %q and %q collide after case folding and NFD diacritic stripping.", previous, word))
					}
					if category, ok := constantCategories[key]; ok && category != i {
						return body, Vocabulary{}, nil, declarationFailure("decl.name_place_collision", word, "A token cannot be declared in both Names: and Places:.")
					}
					// Exact repetitions remain the existing idempotent union.
					constantSpellings[key] = word
					constantCategories[key] = i
				}
				compoundName := (i == 0 || i == 4) && (compoundDeclaredName.MatchString(word) || alphanumericDeclaredName.MatchString(word))
				closed := declarationAlreadyClosed(word)
				if compoundName {
					closed = declarationWholeClosed(word)
				}
				if (i == 0 || i == 4) && alphanumericDeclaredName.MatchString(word) {
					closed = false // Digits belong to the fresh label, not a quantity.
				}
				if !declarationToken.MatchString(word) || !closed {
					matched := declarationLookalike(word)
					if compoundName {
						matched = declarationLookalikeParts([]string{word})
					}
					if matched != "" {
						return body, Vocabulary{}, nil, declarationLookalikeFailure(input, declarationLabels[i], word, matched)
					}
				}
				if !declarationToken.MatchString(word) && !compoundName {
					return body, Vocabulary{}, nil, declarationFailure("decl.token", word, "Declarations require one alphabetic token, optionally hyphenated.")
				}
				if i != 0 && i != 4 {
					word = strings.ToLower(word)
				}
				if !seen[word] {
					normalized[i] = append(normalized[i], word)
					seen[word] = true
				}
			}
		}
	}
	v := Vocabulary{Names: normalized[0], Nouns: normalized[1], Adjectives: normalized[2], PluralNouns: normalized[3], Places: normalized[4], Verbs: normalized[5]}
	report := &DeclarationReport{Names: []string{}, Places: []string{}, Nouns: []string{}, Adjectives: []string{}, PluralNouns: []string{}, Unused: []string{}}
	used := []*[]string{&report.Names, &report.Nouns, &report.Adjectives, &report.PluralNouns, &report.Places, &report.Verbs}
	tokens := map[string]bool{}
	lower := map[string]bool{}
	for _, w := range declarationWords.FindAllString(body, -1) {
		tokens[strings.ToLower(w)] = true
		if w == strings.ToLower(w) {
			lower[w] = true
		}
	}
	for _, name := range append(append([]string(nil), v.Names...), v.Places...) {
		if declaredNamePattern(name).MatchString(body) {
			tokens[strings.ToLower(name)] = true
		}
	}
	count := 0
	for i, words := range v.groups() {
		for _, word := range words {
			count++
			w := strings.ToLower(word)
			base, third, explicit := strings.Cut(w, ":")
			if !explicit {
				third = strictVerbThird(base)
			}
			if tokens[w] || i == 5 && (tokens[base] || tokens[third]) {
				*used[i] = append(*used[i], word)
			} else {
				report.Unused = append(report.Unused, declarationLabels[i]+": "+word)
			}
		}
	}
	if count == 0 {
		return body, v, nil, Result{Passed: true}
	}
	for i, words := range v.groups() {
		if i == 5 {
			continue
		}
		for _, word := range words {
			w := strings.ToLower(word)
			fail := func(id, why string) (string, Vocabulary, *DeclarationReport, Result) {
				r := declarationFailure(id, word, why)
				r = withDeclarations(r, report)
				return body, v, report, r
			}
			// Check hyphen components too: e.g. twenty-first cannot evade the numeral veto.
			closed := declarationAlreadyClosed(word)
			if (i == 0 || i == 4) && compoundDeclaredName.MatchString(word) {
				closed = declarationWholeClosed(word)
			}
			if (i == 0 || i == 4) && alphanumericDeclaredName.MatchString(word) {
				closed = false
			}
			if closed {
				return fail("decl.closed_word", "Closed, quantity, collective, numeral, connective, modal and expletive-frame vocabulary cannot be declared.")
			}
			if i == 1 && (lexicon.IsPluralMassNoun(w) || v.has(3, w) || singularPluralHead(w)) {
				return fail("decl.singular_noun", "A singular noun cannot be a plural, mass or collective noun.")
			}
			if (i == 0 || i == 4) && (lexicon.IsPluralMassNoun(w) && !lexicon.IsMassNoun(w) || v.has(3, w)) {
				return fail("decl.name_plural", "A declared name cannot override plural detection.")
			}
			if (i == 0 || i == 4) && lower[w] && (lexicon.IsSingularNoun(w) || lexicon.IsPluralMassNoun(w) || lexicon.IsAdjective(w) || v.has(1, w) || v.has(2, w)) {
				return fail("decl.name_collision", "A name cannot also occur in lowercase as a common noun or adjective in this argument.")
			}
		}
	}
	return body, v, report, withDeclarations(Result{Passed: true}, report)
}

func (v *Vocabulary) has(kind int, w string) bool {
	if v == nil {
		return false
	}
	if kind == 0 && v.has(4, w) {
		return true
	}
	for _, s := range v.groups()[kind] {
		if strings.EqualFold(s, w) {
			return true
		}
	}
	return false
}
func (p strictRules) isAdjective(w string) bool {
	return lexicon.IsAdjective(w) || p.vocabulary.has(2, w)
}
func (p strictRules) isSingularNoun(w string) bool {
	return !p.vocabulary.has(3, w) && (lexicon.IsSingularNoun(w) || p.vocabulary.has(1, w))
}
func (p strictRules) isPluralMassNoun(w string) bool {
	return lexicon.IsPluralMassNoun(w) || p.vocabulary.has(3, w)
}
func vocabularyOf(steps map[int]NumberedArgumentStep) *Vocabulary {
	for _, s := range steps {
		if s.vocabulary != nil {
			return s.vocabulary
		}
	}
	return nil
}

func withDeclarations(r Result, d *DeclarationReport) Result {
	if d == nil {
		return r
	}
	if r.Details == nil {
		r.Details = map[string]any{}
	}
	r.Details["declarations"] = d
	if len(d.Unused) > 0 {
		r.Details["warnings"] = []string{"Unused declarations: " + strings.Join(d.Unused, ", ")}
	}
	return r
}
func (d *DeclarationReport) Summary() string {
	if d == nil {
		return ""
	}
	parts := []string{}
	for i, words := range [][]string{d.Names, d.Nouns, d.Adjectives, d.PluralNouns, d.Places} {
		if len(words) > 0 {
			parts = append(parts, declarationLabels[i]+" "+strings.Join(words, ", "))
		}
	}
	if len(d.Adverbs) > 0 {
		parts = append(parts, "adverbs "+strings.Join(d.Adverbs, ", "))
	}
	if len(parts) == 0 {
		return "declared: none used"
	}
	return "declared: " + strings.Join(parts, "; ")
}

// EmitDeclarationHeader validates and serializes the merged vocabulary so that
// flags survive copying the argument to a library caller or another machine.
func EmitDeclarationHeader(input string, extra Vocabulary) (string, Result) {
	body, v, _, r := ParseDeclarations(input, extra)
	if !r.Passed {
		return "", r
	}
	var b strings.Builder
	for i, words := range v.groups() {
		if len(words) > 0 {
			label := declarationLabels[i]
			fmt.Fprintf(&b, "%s: %s\n", strings.ToUpper(label[:1])+label[1:], strings.Join(words, ", "))
		}
	}
	b.WriteString(body)
	b.WriteByte('\n')
	return b.String(), r
}
