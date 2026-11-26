package validation

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/bits-notes/english-arg-validator/validation/lexicon"
)

// strictReading carries the grammar's rendering, independently of the legacy
// English renderer. Every successful production constructs exactly one formula.
type strictReading struct {
	f         *folFormula
	canonical string
}
type strictError struct{ rule, hint string }

func (e *strictError) Error() string { return e.rule + ": " + e.hint }
func strictFail(rule, hint string) (strictReading, error) {
	return strictReading{}, &strictError{"strict." + rule, hint}
}

type strictGrammar struct {
	vocabulary     Vocabulary
	arbitrary      map[string]bool
	relaxed        bool
	categories     map[string]string
	schematic      map[string]bool
	conclusion     bool
	unknownAdverbs map[string]bool
	subjectNoun    string // v48.5: the noun of a quantified subject whose VP is being read (seal closure)
}
type strictBinder struct{ noun, variable string }

// Whitespace and case inside either kind of seal are significant.
func strictNormalize(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(s, ".")
	var b strings.Builder
	seal := rune(0)
	space := false
	for _, r := range s {
		if seal != 0 {
			b.WriteRune(r)
			if r == seal {
				seal = 0
			}
			continue
		}
		if unicode.IsSpace(r) {
			space = true
			continue
		}
		if space && b.Len() > 0 {
			b.WriteByte(' ')
		}
		space = false
		if r == '[' {
			seal = ']'
		}
		if r == '"' {
			seal = '"'
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

// syntax masks opaque payloads, retaining byte offsets for deterministic splits.
func strictSyntax(s string) string {
	b := []byte(s)
	seal := byte(0)
	for i, c := range b {
		if seal != 0 {
			b[i] = ' '
			if c == seal {
				seal = 0
			}
			continue
		}
		if c == '[' {
			seal = ']'
			b[i] = ' '
		}
		if c == '"' {
			seal = '"'
			b[i] = ' '
		}
	}
	return string(b)
}
func strictCut(s, sep string) (string, string, bool) {
	depth := 0
	syntax := strictSyntax(s)
	for i, c := range syntax {
		if c == '(' {
			depth++
		}
		if c == ')' {
			depth--
		}
		if depth == 0 && strings.HasPrefix(syntax[i:], sep) {
			return s[:i], s[i+len(sep):], true
		}
	}
	return "", "", false
}
func strictWrapped(s string) bool {
	if len(s) < 2 || s[0] != '(' || s[len(s)-1] != ')' {
		return false
	}
	depth := 0
	for i, c := range strictSyntax(s) {
		if c == '(' {
			depth++
		}
		if c == ')' {
			depth--
		}
		if depth < 0 || depth == 0 && i < len(s)-1 {
			return false
		}
	}
	return depth == 0
}
func (g strictGrammar) parse(s string) (strictReading, error) {
	g.schematic = map[string]bool{}
	var letters []string
	for _, word := range strings.FieldsFunc(strictSyntax(s), func(r rune) bool { return !unicode.IsLetter(r) }) {
		if len(word) == 1 && strings.Contains("XYZW", word) && !g.vocabulary.has(0, word) {
			key := strings.ToLower(word)
			if !g.schematic[key] {
				g.schematic[key] = true
				letters = append(letters, key)
			}
		}
	}
	r, e := g.statement(strictNormalize(s), nil)
	if e == nil {
		bytes := []byte(r.canonical)
		masked := strictSyntax(r.canonical)
		for i := 0; i < len(masked); i++ {
			if g.schematic[string(masked[i])] && (i == 0 || !unicode.IsLetter(rune(masked[i-1]))) && (i+1 == len(masked) || !unicode.IsLetter(rune(masked[i+1]))) {
				bytes[i] = byte(unicode.ToUpper(rune(bytes[i])))
			}
		}
		r.canonical = string(bytes)
		for i := len(letters) - 1; i >= 0; i-- {
			r.f = fol("every", r.f)
			r.f.symbol = letters[i]
		}
	}
	if e == nil {
		e = strictOpaqueShape(r.f)
	}
	if se, ok := e.(*strictError); ok && (strings.HasPrefix(se.hint, "Bob is happy;") || strings.Contains(se.hint, "[predicate]") || strings.Contains(se.hint, "(A)")) {
		se.hint = g.problemHint(s)
	}
	if se, ok := e.(*strictError); ok {
		for _, word := range strings.FieldsFunc(strictSyntax(s), func(r rune) bool { return !unicode.IsLetter(r) }) {
			se.hint = strings.ReplaceAll(se.hint, "“"+strings.ToLower(word)+"”", "“"+word+"”")
		}
	}

	return r, e
}
func (g strictGrammar) statement(s string, scope []strictBinder) (strictReading, error) {
	// Explicit notation has its own closed, renderer-certified spelling. Disable
	// extended English readings here: explicit syntax never calls v47 recognizers.
	syntax := strictSyntax(s)
	if explicitBinder.MatchString(syntax) || strings.Contains(syntax, "atom{") || strings.Contains(syntax, "name{") {
		policy := strictRules{}
		f, e := policy.parseFOLScopeMode(s, map[string]bool{}, true, false)
		hint := "every x is such that (atom{\"predicate\", x})"
		if e == nil {
			hint = policy.renderFOL(f)
			if s == hint {
				return strictReading{f, hint}, nil
			}
		}
		binder := explicitBinder.FindStringIndex(syntax)
		if binder != nil && binder[0] == 0 || strings.HasPrefix(s, "atom{") || strings.HasPrefix(s, "name{") || strictWrapped(s) || strings.HasPrefix(s, "if ") && !strings.Contains(s, ", then ") {
			return strictFail("ungrouped", hint)
		}
		// A readable compound can contain an explicit S. Its own commas
		// and scopes belong to S1; certify the explicit child recursively.
	}
	if strings.HasPrefix(s, "\"") && strings.HasSuffix(s, "\"") && strings.Count(s, "\"") == 2 && len(s) > 2 {
		return strictReading{&folFormula{op: "atom", symbol: s}, s}, nil
	}
	words := strings.Fields(s)
	// A such-that binder owns the following S, including its connectives.
	if len(words) > 4 && strictQuantifier(words[0]) && strings.Contains(s, " is such that ") {
		return g.quantified(s, scope)
	}
	if strings.HasPrefix(s, "if ") {
		a, b, ok := strictCut(s[3:], ", then ")
		if !ok {
			if left, right, found := strictCut(s[3:], " then "); found {
				return strictFail("ungrouped", "if ("+left+"), then ("+right+")")
			}
			return strictFail("ungrouped", "if (A), then (B)")
		}
		return g.pair("implies", a, b, scope, true)
	}
	if a, b, ok := strictCut(s, " if and only if "); ok {
		return g.pair("iff", a, b, scope, true)
	}
	if strings.HasPrefix(s, "it is not the case that ") {
		// v48.3 (design review s3): a negation over a scaffold body with an unsealed indefinite has the same specific-reading
		// hazard. Plain "it is not the case that (Alice reads a book)" (no scaffold) is the canonical narrow form.
		if inner := strings.TrimPrefix(s, "it is not the case that "); strings.Contains(strictSyntax(inner), " is such that ") && strictNegativeScopeIndefinite(inner) {
			return strictFail("negated_indefinite", "the negation scopes over an indefinite inside a such-that clause; "+strictNegatedIndefiniteHint)
		}
		r, e := g.part(strings.TrimPrefix(s, "it is not the case that "), scope)
		if e != nil {
			return r, e
		}
		return strictReading{fol("not", r.f), "it is not the case that (" + r.canonical + ")"}, nil
	}
	for _, op := range []string{"and", "or"} {
		t := s
		prefix := "both "
		if op == "or" {
			prefix = "either "
		}
		t = strings.TrimPrefix(t, prefix)
		// Oxford enumerations have one final conjunction; fold left explicitly.
		if a, b, ok := strictCut(t, ", "+op+" "); ok {
			parts := []string{}
			for {
				x, y, found := strictCut(a, ", ")
				if !found {
					parts = append(parts, a)
					break
				}
				parts = append(parts, x)
				a = y
			}
			parts = append(parts, b)
			if len(parts) < 3 {
				return strictFail("ungrouped", "(A), (B), and (C)")
			}
			var r strictReading
			for i, part := range parts {
				if !strictWrapped(part) {
					return strictFail("ungrouped", "(A), (B), and (C)")
				}
				n, e := g.statement(part[1:len(part)-1], scope)
				if e != nil {
					return n, e
				}
				if i == 0 {
					r = n
				} else {
					r = strictJoin(op, r, n)
				}
			}
			return r, nil
		}
		if a, b, ok := strictCut(t, " "+op+" "); ok {
			if !strictWrapped(a) || !strictWrapped(b) {
				return strictFail("ungrouped", "("+a+") "+op+" ("+b+")")
			}
			return g.pair(op, a, b, scope, false)
		}
	}
	if strictWrapped(s) {
		return strictFail("parse", "both (A) and (B); parentheses enclose compound parts")
	}
	w := strings.Fields(s)
	if r, e, handled := g.possessive(s, scope); handled {
		return r, e
	}
	if len(w) >= 2 && strictQuantifier(w[0]) {
		return g.quantified(s, scope)
	}
	return g.simpleClause(s, scope)
}
func (g strictGrammar) quantified(s string, scope []strictBinder) (strictReading, error) {
	w := strings.Fields(s)
	var rs []strictReading
	var chosen strictGrammar
	var first error
	for _, noun := range g.nounPrefixes(w[1:]) {
		b := g.branch()
		r, e := b.quantifiedNoun(s, noun, scope)
		if e == nil {
			rs = append(rs, r)
			chosen = b
		} else if first == nil {
			first = e
		}
	}
	if len(rs) == 1 {
		g.adopt(chosen)
		return rs[0], nil
	}
	if len(rs) > 1 {
		return strictOne(rs)
	}
	if first != nil {
		return strictReading{}, strictNounHint(s, first)
	}
	return g.quantifiedNoun(s, w[1], scope)
}
func (g strictGrammar) quantifiedNoun(s, noun string, scope []strictBinder) (strictReading, error) {
	w := strings.Fields(s)
	if lexicon.IsPluralMassNoun(noun) || g.vocabulary.has(3, noun) {
		return strictFail("unsupported", "Unsupported noun “"+noun+"”: plural or mass quantified restrictor; use a singular noun or seal \""+s+"\"")
	}
	if !g.nounPhrase(noun) {
		return strictFail("unknown_word", "Unsupported noun “"+noun+"”: "+strictWordReason(noun)+"; declare Nouns: "+noun+"; or seal \""+s+"\"")
	}
	if e := g.use(noun, "noun"); e != nil {
		return strictReading{}, e
	}
	rest := strings.TrimSpace(strings.TrimPrefix(s, w[0]+" "+noun))
	variable := fmt.Sprintf("$s%d", len(scope))
	subject := &folFormula{op: "atom", symbol: "is/" + noun, terms: []string{variable}}
	var r strictReading
	var e error
	such := strings.HasPrefix(rest, "is such that ")
	if such && w[0] == "no" && strictNegativeScopeIndefinite(strings.TrimPrefix(rest, "is such that ")) {
		return strictFail("negated_indefinite", "no "+noun+" is such that … has an indefinite inside the negation; "+strictNegatedIndefiniteHint+"; or no "+noun+" is such that some book is such that (that "+noun+" reads that book)")
	}
	if such {
		r, e = g.statement(strings.TrimPrefix(rest, "is such that "), append(append([]strictBinder(nil), scope...), strictBinder{noun, variable}))
	} else {
		if strings.HasPrefix(rest, "is not ") || strings.HasPrefix(rest, "does not ") || strings.HasPrefix(rest, "was not ") || strings.HasPrefix(rest, "did not ") {
			return strictFail("negated_quantified_subject", "no "+noun+" [predicate]; it is not the case that (every "+noun+" is happy)")
		}
		// "No student admires a teacher": "no" is negation over the VP, so an unsealed indefinite object is the same
		// specific-reading hazard as "does not admire a teacher" (design review s1 ruling). Predicate nominals stay valid.
		// Runs after the quantified-atom guard so its more specific refusals (seeks/lacks/looks for …) keep their rule.
		if w[0] == "no" && !strings.HasPrefix(rest, "[") && strictQuantifiedAtom(rest) == nil && strictNegatedIndefiniteObject(strings.Fields(rest)) {
			return strictFail("negated_indefinite", "no "+noun+" ["+rest+"]; "+strictNegatedIndefiniteHint)
		}
		sg := g
		sg.subjectNoun = noun
		r, e = sg.vp(variable, rest, scope)
	}
	if e != nil {
		if se, ok := e.(*strictError); ok {
			se.hint = strings.ReplaceAll(se.hint, variable, w[0]+" "+noun)
		}
		return r, e
	}
	body := r.f
	kind := w[0]
	if kind == "each" {
		kind = "every"
	}
	if kind == "no" {
		body = fol("not", body)
	}
	connective := "implies"
	quant := "every"
	if kind == "some" {
		connective = "and"
		quant = "some"
	}
	body = fol(connective, subject, body)
	body.materialGuard = connective == "implies"
	f := fol(quant, body)
	f.symbol = variable
	canonical := kind + " " + noun + " "
	if such {
		canonical += "is such that "
	}
	canonical += r.canonical
	return strictReading{f, canonical}, nil
}
func strictJoin(op string, a, b strictReading) strictReading {
	c := "(" + a.canonical + ") " + op + " (" + b.canonical + ")"
	if op == "implies" {
		c = "if (" + a.canonical + "), then (" + b.canonical + ")"
	}
	if op == "iff" {
		c = "(" + a.canonical + ") if and only if (" + b.canonical + ")"
	}
	return strictReading{fol(op, a.f, b.f), c}
}
func (g strictGrammar) pair(op, a, b string, scope []strictBinder, parts bool) (strictReading, error) {
	var x, y strictReading
	var e error
	if parts {
		x, e = g.part(a, scope)
	} else {
		x, e = g.statement(a[1:len(a)-1], scope)
	}
	if e != nil {
		return x, e
	}
	if parts {
		y, e = g.part(b, scope)
	} else {
		y, e = g.statement(b[1:len(b)-1], scope)
	}
	if e != nil {
		return y, e
	}
	return strictJoin(op, x, y), nil
}
func (g strictGrammar) part(s string, scope []strictBinder) (strictReading, error) {
	if strictWrapped(s) {
		return g.statement(s[1:len(s)-1], scope)
	}
	for _, sep := range []string{" and ", " or ", " if and only if ", ", and ", ", or "} {
		if _, _, ok := strictCut(s, sep); ok {
			return strictFail("ungrouped", "("+s+")")
		}
	}
	if strings.HasPrefix(s, "if ") || strings.HasPrefix(s, "it is not the case that ") || strings.Contains(strictSyntax(s), " is such that ") {
		return strictFail("ungrouped", "if (A), then (B)")
	}
	return g.statement(s, scope)
}
func strictQuantifier(s string) bool { return s == "every" || s == "each" || s == "some" || s == "no" }
func (g strictGrammar) noun(s string) bool {
	return lexicon.IsSingularNoun(s) || g.vocabulary.has(1, s)
}
func (g strictGrammar) adjective(s string) bool {
	return lexicon.IsAdjective(s) || g.vocabulary.has(2, s)
}
func (g strictGrammar) name(s string) bool {
	if lexicon.IsName(s) || g.arbitrary[s] || g.schematic[s] {
		return true
	}
	for _, n := range g.vocabulary.Names {
		if strings.EqualFold(n, s) {
			return true
		}
	}
	return false
}
func strictTermCanonical(t string, scope []strictBinder) string {
	if strings.HasPrefix(t, "the_") {
		return "the " + strings.TrimPrefix(t, "the_")
	}
	for i := len(scope) - 1; i >= 0; i-- {
		if scope[i].variable == t {
			return "that " + scope[i].noun
		}
	}
	return t
}
func (g strictGrammar) term(s string, scope []strictBinder) (string, string, error) {
	w := strings.Fields(s)
	if len(w) == 0 {
		return "", "", &strictError{"strict.parse", "Bob is happy"}
	}
	if strictQuantifier(w[0]) {
		return "", "", &strictError{"strict.quantifier_position", "every student is such that some teacher likes that student"}
	}
	if w[0] == "the" || w[0] == "that" {
		if len(w) < 2 {
			return "", "", &strictError{"strict.parse", "the student is happy"}
		}
		nouns := g.nounPrefixes(w[1:])
		if len(nouns) == 0 {
			return "", "", &strictError{"strict.unknown_word", "Unsupported noun “" + w[1] + "”: " + strictWordReason(w[1]) + "; declare Nouns: " + w[1] + "; or seal \"" + s + "\""}
		}
		noun := nouns[0]
		if w[0] == "that" {
			for _, candidate := range nouns {
				bound := false
				for i := len(scope) - 1; i >= 0; i-- {
					if scope[i].noun == candidate {
						noun = candidate
						bound = true
						break
					}
				}
				if bound {
					break
				}
			}
		}
		if e := g.use(noun, "noun"); e != nil {
			return "", "", e
		}
		rest := strings.TrimSpace(strings.TrimPrefix(s, w[0]+" "+noun))
		if w[0] == "the" {
			// v48.3 (design review s3 item 15, claude/082): "the N" inside the scope of an N-binder is ambiguous between the
			// bound individual and an independent description.
			for _, b := range scope {
				if b.noun == noun {
					return "", "", &strictError{"strict.ambiguous", "“the " + noun + "” inside the scope of a “" + noun + "” binder could be the bound " + noun + " or another one; write “that " + noun + "” for the bound one, or use a distinct noun or a name"}
				}
			}
			return "the_" + noun, rest, nil
		}
		// v48.2 (design review, s2 codexA/046): "that N" with more than one N-binder in scope has two readings (innermost
		// or outer binder); refuse rather than pick the innermost. Use distinct nouns or explicit variables.
		binders := 0
		for i := range scope {
			if scope[i].noun == noun {
				binders++
			}
		}
		if binders > 1 {
			return "", "", &strictError{"strict.ambiguous", "“that " + noun + "” has more than one “" + noun + "” binder in scope; use distinct nouns or explicit variables: every x is such that some y is such that x admires y"}
		}
		for i := len(scope) - 1; i >= 0; i-- {
			if scope[i].noun == noun {
				return scope[i].variable, rest, nil
			}
		}
		return "", "", &strictError{"strict.unbound_anaphor", "every " + w[1] + " is such that that " + w[1] + " is happy"}
	}
	// Longest declared name match; a shorter match is not a second derivation
	// unless its remainder also forms a VP (checked by the ambiguity gate).
	candidates := []string{w[0]}
	for _, n := range g.vocabulary.Names {
		n = strings.ToLower(n)
		if strings.HasPrefix(s, n+" ") {
			candidates = append(candidates, n)
		}
	}
	best := ""
	for _, n := range candidates {
		if g.name(n) && len(n) > len(best) {
			best = n
		}
	}
	if best != "" {
		if e := g.use(best, "name"); e != nil {
			return "", "", e
		}
		return best, strings.TrimSpace(strings.TrimPrefix(s, best)), nil
	}
	rule := "unknown_word"
	if strictUnsupported(w[0]) || lexicon.IsPluralMassNoun(w[0]) || g.vocabulary.has(3, w[0]) {
		rule = "unsupported"
	}
	if !strictNameCandidate(w[0]) {
		// v48.8 hint (pb, 11/26): never suggest declaring a function word as a Name; declarations are
		// trusted, so following that hint certified nonsense. Message only; the verdict is unchanged.
		if rule == "unsupported" {
			return "", "", &strictError{"strict." + rule, "Unsupported word “" + w[0] + "”: " + strictWordReason(w[0]) +
				"; it cannot be a name, and strict does not support this construction; seal \"" + s + "\" or use --loose"}
		}
		return "", "", &strictError{"strict." + rule, "Unsupported word “" + w[0] + "”: " + strictWordReason(w[0]) +
			"; it cannot be a name. Restate with the modifier at the end (e.g. \"the firm is registered in 2019\"), or seal \"" + s + "\""}
	}
	return "", "", &strictError{"strict." + rule, "Unsupported word “" + w[0] + "”: " + strictWordReason(w[0]) + "; declare Names: " + w[0] + "; or seal \"" + s + "\""}
}

// strictNameCandidate reports whether a hint may suggest declaring word as a Name. Hint text only.
func strictNameCandidate(word string) bool {
	w := strings.ToLower(word)
	if lexicon.IsName(w) {
		return true
	}
	if strictFunctions[w] || strictDeclarationClosed(w) || strictScopeWords[w] || strictQuantifier(w) ||
		lexicon.IsDeclarationForbidden(w) || strictWordReason(w) == "numeral" ||
		lexicon.IsSingularNoun(w) || lexicon.IsAdjective(w) || lexicon.IsVerb(w) || lexicon.IsMassNoun(w) ||
		lexicon.IsPluralMassNoun(w) || strings.HasSuffix(w, "ly") {
		return false
	}
	return true
}
func strictUnsupported(w string) bool {
	return wordSet("will would shall should can could must may might believes believe knows know says say thinks think wants want only just merely even always never often sometimes usually frequently most many few several all both a an who which whose than by are have has had")[w] || strings.HasSuffix(w, "ly") || strings.ContainsAny(w, "0123456789'’")
}
func (g strictGrammar) verb(w string, base bool) (string, bool) {
	if form, ok := lexicon.StrictVerbInflection(w, base); ok {
		return form, true
	}
	for _, entry := range g.vocabulary.Verbs {
		for _, v := range strings.Split(entry, ",") {
			v = strings.TrimSpace(strings.ToLower(v))
			b, third, ok := strings.Cut(v, ":")
			if !ok {
				third = strictVerbThird(b)
			}
			if !base && w == strictVerbPast(b) {
				return w, true
			}
			if base && w == b || !base && w == third {
				return third, true
			}
		}
	}
	return "", false
}
func strictVerbThird(b string) string {
	if f, ok := lexicon.LookupStrictVerbForms(b); ok {
		return f.Singular
	}
	if strings.HasSuffix(b, "y") && len(b) > 1 && !strings.ContainsRune("aeiou", rune(b[len(b)-2])) {
		return b[:len(b)-1] + "ies"
	}
	for _, s := range []string{"s", "x", "z", "ch", "sh", "o"} {
		if strings.HasSuffix(b, s) {
			return b + "es"
		}
	}
	return b + "s"
}
func strictTailStart(s string) bool {
	return v478LocativeTemporal[s] || v4798LocativeAdverbs[s] || wordSet("today tomorrow yesterday tonight now then")[s]
}
func (g strictGrammar) tail(s string) bool {
	w := strings.Fields(s)
	if len(w) == 1 {
		return v4798LocativeAdverbs[s] || wordSet("today tomorrow yesterday tonight now then")[s]
	}
	if !v478LocativeTemporal[w[0]] {
		return false
	}
	obj := strings.Join(w[1:], " ")
	_ = obj
	return g.relaxed || (strictRules{vocabulary: &g.vocabulary}).v4796PlaceTimeObject(w[1:])
}
