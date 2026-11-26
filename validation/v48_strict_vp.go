package validation

import (
	"github.com/bits-notes/english-arg-validator/validation/lexicon"
	"strings"
	"unicode"
)

// Reviewed extensional direct-object slots. All other VPs retain their objects
// inside the unary symbol, so equality cannot reach into them.
var strictExtensionalVerbs = wordSet("like likes liked love loves loved touch touches touched greet greets greeted visit visits visited hit hits hurt hurts help helps helped kick kicks kicked own owns owned carry carries carried hold holds held see sees saw meet meets met")
var strictManner = wordSet("quickly slowly quietly loudly early late well badly alone together daily weekly")

// v48.4 (design review s4: claude/064, 070, 098; codexB/057, 078): frequency words can scope over the whole binder
// ("each week, every teacher reads"), so they are not scaffold tails: refused under a bound or schematic subject like
// declared adverbs. They stay manner words for a named subject ("Alice reads daily").
var strictFrequency = wordSet("daily weekly monthly yearly annually hourly nightly fortnightly quarterly")
var strictScopeWords = wordSet("not never no nobody nothing and or if unless nor either both all every each some most many few several any one two three four five six seven eight nine ten only just even merely simply purely also more less than that whether who whom whose which what where when why how likely probable apparent certain sure evident obvious unlikely liable apt bound set due expected chance odds bet likelihood prospect always often sometimes usually frequently occasionally rarely seldom generally normally certainly probably possibly apparently reportedly officially allegedly supposedly necessarily actually indeed perhaps already still again ever almost nearly approximately virtually respectively")
var strictAttitudes = wordSet("believe believes believed believing think thinks thought thinking know knows knew known knowing suspect suspects suspected expect expects expected want wants wanted need needs needed seek seeks sought await awaits awaited fear fears feared hope hopes hoped imagine imagines imagined dream dreams dreamed consider considers considered pretend pretends pretended worship worships worshipped wish wishes wished doubt doubts doubted suppose supposes supposed say says said claim claims claimed assert asserts asserted deny denies denied intend intends intended realize realizes realized recognize recognizes recognized notice notices noticed learn learns learned wonder wonders wondered prefer prefers preferred pursued coveted craved")
var strictFunctions = wordSet("the a an to of in on at with for from by into onto about as")

// Quantity-excluded adjectives (adjective-exclusions.txt) that are sound as a bare copular predicate: "the tank is
// full". Only directly after the copula; attributive ("a full tank"), measure ("half full") and "full of" PPs stay refused,
// and the predicate stays one opaque atom, so "full" never licenses a quantity inference (design review 11/24 review).
var strictPredicativeOnlyAdjectives = wordSet("full empty")

// strictNegatedIndefiniteObject: an indefinite determiner after the verb of a VP that a negation scopes over. The
// article right after a copula is a predicate nominal ("is a teacher"), not an object, and stays valid.
func strictNegatedIndefiniteObject(w []string) bool {
	from := 1
	if len(w) > 1 && (w[0] == "is" || w[0] == "was" || w[0] == "are" || w[0] == "were") {
		from = 2
	}
	for _, word := range w[min(from, len(w)):] {
		if wordSet("a an some every each any no")[word] {
			return true
		}
	}
	return false
}

// v48.4 (s4 codexB/023, 056): every personal and reflexive pronoun, incl. "oneself"/"self"/"one's".
var strictSealPronouns = wordSet("he him his himself she her hers herself it its itself they them their theirs themselves " +
	"oneself self one's ones myself yourself yourselves ourselves themself i me my mine we us our ours you your yours " +
	// v48.7 (s7 codexB/066): non-standard reflexives
	"theirself theirselves hisself ourself")

// strictNegativeScopeIndefinite (v48.3, design review s3 codexA/041, 088, 089): the body of a negative binder ("no N is
// such that …", "it is not the case that … such that …") contains an unsealed indefinite object anywhere: an a/an
// that is not a predicate nominal (right after a copula), or a "some" right after a verb. An indefinite can take
// specific (wide) scope out of a "such that" clause, so the scaffold does not fix the s1 hazard. Explicit
// "some N is such that" binders (opening a clause) and seals are the canonical forms and stay valid.
func strictNegativeScopeIndefinite(body string) bool {
	var b strings.Builder
	depth, quote := 0, false
	for _, r := range strings.ToLower(body) {
		switch {
		case r == '"':
			quote = !quote
		case !quote && r == '[':
			depth++
		case !quote && r == ']' && depth > 0:
			depth--
		case quote || depth > 0:
		case r == '(' || r == ')' || r == ',':
			b.WriteString(" ( ")
		default:
			b.WriteRune(r)
		}
	}
	w := strings.Fields(b.String())
	copula := wordSet("is was are were be been being")
	opener := wordSet("( and or that then if")
	for i, word := range w {
		prev := ""
		if i > 0 {
			prev = w[i-1]
		}
		switch word {
		case "a", "an":
			if !copula[prev] && !(prev == "not" && i > 1 && copula[w[i-2]]) {
				return true
			}
		case "some":
			if i > 0 && !opener[prev] && !(i+3 < len(w) && w[i+2] == "is" && w[i+3] == "such") {
				return true
			}
		}
	}
	return false
}

// The time heads of the closed v47.9.6 place/time head list (no lexicon or declaration growth).
var strictTimeHeads = wordSet("morning evening afternoon night week weekend noon midnight dawn dusk day month year hour minute second summer winter autumn spring")

const strictNegatedIndefiniteHint = "choose narrow scope: it is not the case that (Alice chases a mouse); or wide scope: some mouse is such that Alice does not chase that mouse"

func strictPPWord(w string) bool {
	return v478LocativeTemporal[w] || wordSet("of about with for by as")[w]
}
func (g strictGrammar) use(word, category string) error {
	if g.categories == nil {
		return nil
	}
	word = strings.ToLower(word)
	if old := g.categories[word]; old != "" && old != category {
		return &strictError{"strict.ambiguous", word + " is used as both " + old + " and " + category + "; use one category per word"}
	}
	g.categories[word] = category
	return nil
}
func (g strictGrammar) vp(subject, s string, scope []strictBinder) (strictReading, error) {
	hint := strictTermCanonical(subject, scope) + " [" + s + "]"
	fail := func(rule string) (strictReading, error) { return strictFail(rule, hint) }
	failWord := func(rule, word, reason string) (strictReading, error) {
		return strictFail(rule, "Unsupported word “"+word+"”: "+reason+"; seal the predicate: "+hint)
	}
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") && strings.Count(s, "[") == 1 && strings.Count(s, "]") == 1 && len(s) > 2 {
		// v48.2 (design review, s2 codexB/023): seals are closed atoms. A payload may not contain a scaffold anaphor
		// ("that N" for an N-binder in scope) or a variable bound outside it: verbatim reuse would carry the bound
		// word unbound into an instance ("Alice [likes that student]").
		payload := " " + strings.Join(strings.Fields(strings.ToLower(strings.Trim(s, "[]"))), " ") + " "
		// v48.3 (design review s3 items 14: codexA/021, 074; codexB/020): seals are fully closed. A personal pronoun or a
		// schematic letter inside a seal has its antecedent outside it (a seal holds no binder), so refuse them too.
		for _, raw := range strings.Fields(strings.Trim(s, "[]")) {
			word := strings.Trim(raw, ".,;:!?'’\"()")
			if strictSealPronouns[strings.ToLower(word)] || len(word) == 1 && strings.Contains("XYZW", word) {
				return strictFail("sealed_substitution", "A seal is a closed atom: “"+word+"” refers outside the seal. Name the referent inside the seal, or keep the pronoun/letter outside it: every student is such that that student likes that student")
			}
		}
		// v48.7 allowlist (B): a seal under a quantified, bound or schematic subject holds only reviewed tokens.
		bound := g.subjectNoun != "" || len(scope) > 0 || len(subject) == 1 && strings.Contains("XYZW", subject) || strings.HasPrefix(subject, "$")
		if bound {
			if word := sealUnreviewedToken(strings.Trim(s, "[]"), declaredWords(g.vocabulary)); word != "" {
				return strictFail("sealed_substitution", "A seal under a quantified or schematic subject may contain only reviewed words (lexicon, declared, names, numerals, function words); “"+word+"” is not one and could hide a bound element. Declare the word, or name the referent inside the seal")
			}
		}
		if word := strictSealApostropheToken(strings.Trim(s, "[]")); word != "" {
			return strictFail("sealed_substitution", "A seal is a closed atom: “"+word+"” is a contracted or clipped form that can refer outside the seal. Write the word out in full inside the seal, or name the referent")
		}
		if word := strictSealAnaphor(strings.Trim(s, "[]"), g); word != "" {
			return strictFail("sealed_substitution", "A seal is a closed atom: “"+word+"” refers outside the seal. Name the referent inside the seal, or keep the anaphor outside it: every student is such that that student likes that student")
		}
		for _, noun := range strictSealBinderNouns(subject, g.subjectNoun, scope) {
			if strictSealHasNoun(payload, noun) {
				return strictFail("sealed_substitution", "A seal is a closed atom: “"+noun+"” inside the seal could be the bound "+noun+". Keep the bound word outside the seal: every "+noun+" is such that that "+noun+" likes that "+noun)
			}
		}
		for _, b := range scope {
			if b.noun != "" && strings.Contains(payload, " that "+strings.ToLower(b.noun)+" ") ||
				folVariable.MatchString(b.variable) && strings.Contains(payload, " "+b.variable+" ") {
				return strictFail("sealed_substitution", "A seal is a closed atom: it cannot contain a word bound outside it. Keep the bound word outside the seal: every student is such that that student likes that student")
			}
		}
		return strictReading{&folFormula{op: "atom", symbol: s, terms: []string{subject}}, s}, nil
	}
	w := strings.Fields(s)
	if len(w) == 0 {
		return fail("parse")
	}
	// v48.3 (design review s3 item 15, claude/082): "the N" anywhere in a VP under an N-binder could be the bound N or an
	// independent one ("Every student is such that that student admires the student"); refuse.
	for i := 0; i+1 < len(w); i++ {
		if w[i] == "the" {
			for _, b := range scope {
				if b.noun != "" && strings.Trim(w[i+1], ".,") == b.noun {
					return strictReading{}, &strictError{"strict.ambiguous", "“the " + b.noun + "” inside the scope of a “" + b.noun + "” binder could be the bound " + b.noun + " or another one; write “that " + b.noun + "” for the bound one, or use a distinct noun or a name"}
				}
			}
		}
	}
	if strings.HasPrefix(subject, "$s") || g.schematic[subject] {
		if e := strictQuantifiedAtom(s); e != nil {
			return strictReading{}, e
		}
	}
	negative := false
	past := w[0] == "was" || w[0] == "did"
	cop := w[0] == "is" || w[0] == "was"
	start := 1
	if len(w) > 1 && w[1] == "not" && (cop || w[0] == "does" || w[0] == "did") {
		negative = true
		start = 2
	}
	if !cop {
		start = 0
		if negative {
			start = 2
		}
	}
	if start >= len(w) {
		return fail("parse")
	}
	// design review s1 ruling (11/24): negation over an unsealed indefinite object is refused in EVERY position, premise
	// and conclusion (the specific reading defeats ¬∃; r4/049 family). It was conclusion-only, so a negated premise
	// could reach "it is not the case that …" by reiteration.
	if negative {
		for _, word := range w[start+1:] {
			if wordSet("a an some every each any no")[word] {
				verb, _ := g.verb(w[start], true)
				if past {
					verb = strictVerbPast(w[start])
					if forms, ok := lexicon.LookupStrictVerbForms(w[start]); ok && len(forms.Past) > 0 {
						verb = forms.Past[0]
					}
				}
				if cop {
					verb = w[0] + " " + w[start]
				}
				return strictFail("negated_indefinite", "it is not the case that ("+strictTermCanonical(subject, scope)+" "+verb+" "+strings.Join(w[start+1:], " ")+"); "+strictNegatedIndefiniteHint)
			}
		}
	}
	for i, word := range w {
		if strictInfinitiveScope[word] && i+1 < len(w) && w[i+1] == "to" {
			return failWord("unsupported", word, "deontic or epistemic infinitive governor")
		}
		if i == 1 && negative {
			continue
		}
		if strictQuantifier(word) {
			// v48.8 hint (pb, 11/26): suggest the scaffold, not a seal. Sealing "[greets every student]" blocks
			// instantiation; "every student is such that imani greets that student" keeps it. Message only.
			if i+1 < len(w) && g.noun(w[i+1]) {
				rest := append(append(append([]string{}, w[:i]...), "that", w[i+1]), w[i+2:]...)
				return strictFail("quantifier_position", "Unsupported word “"+word+"”: "+strictWordReason(word)+
					"; put the quantifier first: "+word+" "+w[i+1]+" is such that "+strictTermCanonical(subject, scope)+" "+strings.Join(rest, " "))
			}
			return failWord("quantifier_position", word, strictWordReason(word))
		}
		if word == "if" || word == "not" {
			return fail("ungrouped")
		}
		if word == "that" && i > 0 && ((!cop && w[i-1] == w[start]) || (cop && w[start] == "identical")) {
			continue
		}
		if word == "that" && i >= 2 && v478GovernedPP[w[i-2]+":"+w[i-1]] {
			if _, _, e := g.branch().term(strings.Join(w[i:], " "), scope); e == nil {
				continue
			}
		}
		if word == "may" && i > 0 && strictPPWord(w[i-1]) {
			continue
		}
		if strings.HasSuffix(word, "ly") && !g.adverb(word) && !(cop && i == start && g.adjective(word) || i+1 < len(w) && g.noun(w[i+1]) && g.adjective(word)) && !g.name(word) && !(negative && i == start && lexicon.IsStrictVerb(word)) {
			g.logAdverb(word)
			return failWord("unsupported", word, strictWordReason(word))
		}
		// Administrative denial is the reviewed passive exception. Active deny
		// and every other attitude predicate retain their exclusion.
		passiveDenied := cop && i == start && word == "denied" && lexicon.IsStrictParticiple(word)
		if strictScopeWords[word] || (wordSet("tend tends tended has have had")[word] && i+1 < len(w) && w[i+1] == "to") || (!passiveDenied && (strictAttitudes[word] || (i == start && bindingAttitude.MatchString(word)))) || wordSet("will would shall should can could must may might ought")[word] || (strings.ContainsAny(word, "'’") && !(i > 0 && strictPPWord(w[i-1]) && (strings.HasSuffix(word, "'s") || strings.HasSuffix(word, "’s")))) {
			return failWord("unsupported", word, strictWordReason(word))
		}
		for _, r := range word {
			if unicode.IsDigit(r) && !(i > 0 && v478LocativeTemporal[w[i-1]] && v4797Year.MatchString(word)) {
				return failWord("unsupported", word, "numeral")
			}
		}
	}
	if cop && strings.Join(w[start:min(start+2, len(w))], " ") == "identical to" {
		t, left, e := g.term(strings.Join(w[start+2:], " "), scope)
		if e != nil {
			return strictReading{}, e
		}
		if left != "" || past {
			return fail("unsupported")
		}
		f := &folFormula{op: "equal", terms: []string{subject, t}}
		if negative {
			f = fol("not", f)
		}
		return strictReading{f, s}, nil
	}
	if cop && w[start] == "as" || strings.Count(" "+s+" ", " as ") > 1 {
		return fail("unsupported")
	}
	symbol := ""
	terms := []string{subject}
	content := start
	if cop {
		article := w[start] == "a" || w[start] == "an"
		if article {
			content++
		}
		if content >= len(w) {
			return fail("parse")
		}
		if w[content] == "the" {
			return fail("unsupported")
		}
		head := content
		if article {
			for head+1 < len(w) && !strictPPWord(w[head+1]) && !g.adverb(w[head+1]) && !strictTailStart(w[head+1]) {
				head++
			}
		}
		cat := "adjective"
		valid := g.adjective(w[head]) || lexicon.IsStrictParticiple(w[head]) || strictPPWord(w[head]) || !article && strictPredicativeOnlyAdjectives[w[head]]
		if article {
			cat = "noun"
			valid = g.noun(w[head]) || g.nounPhrase(strings.Join(w[content:head+1], " "))
		}
		if !valid {
			return failWord("unknown_word", w[head], strictWordReason(w[head]))
		}
		if !strictPPWord(w[head]) {
			if e := g.use(w[head], cat); e != nil {
				return strictReading{}, e
			}
		}
		symbol = "is/" + strings.Join(w[content:], " ")
		if past {
			symbol = "was/" + strings.Join(w[content:], " ")
		}
	} else {
		form, ok := g.verb(w[start], negative)
		if !ok {
			return strictFail("unknown_word", "declare it (Verbs: "+w[start]+"); or "+hint)
		}
		if e := g.use(w[start], "verb"); e != nil {
			return strictReading{}, e
		}
		if negative && past {
			if f, ok := lexicon.LookupStrictVerbForms(w[start]); ok && len(f.Past) > 0 {
				form = f.Past[0]
			} else {
				form = strictVerbPast(w[start])
			}
		}
		symbol = form
		content = start + 1
		// Bound anaphors and names share a relational symbol. Definite objects
		// retain the existing reviewed-verb restriction.
		object := strings.Join(w[content:], " ")
		_, _, boundErr := g.branch().term(object, scope)
		boundObject := strings.HasPrefix(object, "that ") && boundErr == nil
		if (strictExtensionalVerbs[w[start]] || boundObject || g.name(object)) && content < len(w) {
			ts, e := g.terms(strings.Join(w[content:], " "), scope)
			if e != nil && strings.HasPrefix(strings.Join(w[content:], " "), "that ") {
				return strictReading{}, e
			}
			if e == nil {
				var rs []strictReading
				for _, t := range ts {
					// v48.4 (design review s4 codexA/062, 063): an object followed by a PP ("greets the teacher in the garden")
					// may attach the PP to the noun phrase, so the object is not extracted as a term (no identity or EG
					// through it); the VP stays one verbatim atom.
					ppTail := t.rest != "" && strictPPWord(strings.Fields(t.rest)[0])
					if t.rest == "" || g.tail(t.rest) && !ppTail {
						rs = append(rs, strictPredicate(symbol, strings.Join(w[:content], " ")+" "+strictTermCanonical(t.term, scope), t.rest, []string{subject, t.term}, negative))
					}
				}
				if len(rs) > 0 {
					return strictOne(rs)
				}
			}
		}
		if content < len(w) {
			symbol += " " + strings.Join(w[content:], " ")
		}
	}
	policy := strictRules{vocabulary: &g.vocabulary}
	inNP := cop && content > start
	nounCount := 0
	for i := content; i < len(w); i++ {
		word := w[i]
		if word == "a" || word == "an" || word == "the" {
			inNP = true
			nounCount = 0
		}
		if strictPPWord(word) {
			inNP = false
		}
		if strictPPWord(word) && !(i == len(w)-1 && v4798LocativeAdverbs[word]) {
			obj := w[i+1:]
			allowed := g.relaxed
			if word == "at" && strings.Join(obj, " ") == "home" {
				allowed = true
			}
			if i > 0 && v478GovernedPP[w[i-1]+":"+word] {
				allowed = true
			}
			if word == "to" && i > 0 && (v478InfinitiveGovernors[w[i-1]] || v479InfinitiveVerbs[w[i-1]] || wordSet("permitted allowed required authorized")[w[i-1]]) && i+1 < len(w) && lexicon.IsStrictVerb(w[i+1]) {
				allowed = true
			}
			if (word == "of" || word == "about") && i > content && g.noun(w[i-1]) {
				allowed = true
			}
			if word == "by" && cop && i > content && lexicon.IsStrictParticiple(w[i-1]) && policy.v479ByAgent(obj, 0) {
				allowed = true
			}
			if v478LocativeTemporal[word] {
				if cop {
					allowed = allowed || policy.v4797CopularPlaceTimeObject(obj)
				} else {
					allowed = allowed || policy.v4796PlaceTimeObject(obj)
				}
			}
			if !allowed {
				return failWord("frame_pp", word+" "+strings.Join(obj, " "), "frame PP is not a governed complement, agent or approved place/time tail")
			}
			object := strings.Join(obj, " ")
			if i > 0 && v478GovernedPP[w[i-1]+":"+word] && (strings.HasPrefix(object, "that ") || g.name(object)) {
				t, rest, e := g.term(object, scope)
				if e == nil && rest == "" {
					// Replace the object spelling in the symbol with its FOL term.
					symbol = strings.TrimSuffix(symbol, " "+object)
					return strictPredicate(symbol, s, "", []string{subject, t}, negative), nil
				}
			}
			// A closed time head on the reviewed place/time tail ("in the morning", "during the winter") is a literal
			// temporal adjunct with the v47.9.6 object shape. The strict noun lexicon has no time heads, so without this the
			// allowlisted tail was refused as an unknown word (design review, 11/24). The tail stays inside the atom's symbol.
			if v478LocativeTemporal[word] && len(obj) > 0 && strictTimeHeads[obj[len(obj)-1]] && policy.v4796PlaceTimeObject(obj) {
				if e := g.use(obj[len(obj)-1], "time"); e != nil {
					return strictReading{}, e
				}
				i = len(w) - 1
				continue
			}
			if lexicon.IsPlace(object) || g.vocabulary.has(4, object) {
				if e := g.use(object, "place"); e != nil {
					return strictReading{}, e
				}
				i = len(w) - 1
				continue
			}
			if g.name(object) {
				if e := g.use(object, "name"); e != nil {
					return strictReading{}, e
				}
				i = len(w) - 1
				continue
			}
		}
		if g.adverb(word) {
			// v48.3 (design review s3 item 17: codexB/061, 063, 064): a DECLARED adverb in the VP of a bound or schematic
			// subject (a scaffold body or schematic rule) can scope over the whole binder ("intermittently", "optionally",
			// "alternately"); only the closed manner set may appear there.
			if (!strictManner[word] || strictFrequency[word]) && (strings.HasPrefix(subject, "$s") || g.schematic[subject]) {
				return strictFail("adverb_excluded", "Declared adverb “"+word+"” under a quantified subject can scope over the whole claim; state it about a named individual, or seal the predicate: "+hint)
			}
			if e := g.use(word, "adverb"); e != nil {
				return strictReading{}, e
			}
		}
		if strictFunctions[word] || strictPPWord(word) || g.adverb(word) || strictTailStart(word) || v478CalendarNames[word] || wordSet("noon midnight dawn dusk")[word] || v4797Year.MatchString(word) {
			continue
		}
		if inNP {
			if nouns := g.nounPrefixes(w[i:]); len(nouns) > 0 {
				noun := nouns[0]
				nounCount += len(strings.Fields(noun))
				if nounCount > 4 {
					return failWord("unsupported", word, "noun compounds have at most four parts")
				}
				if e := g.use(noun, "noun"); e != nil {
					return strictReading{}, e
				}
				i += len(strings.Fields(noun)) - 1
				continue
			}
		}
		if !inNP && g.name(word) {
			if e := g.use(word, "name"); e != nil {
				return strictReading{}, e
			}
			continue
		}
		if lexicon.IsPlace(word) || g.vocabulary.has(4, word) {
			if e := g.use(word, "place"); e != nil {
				return strictReading{}, e
			}
			continue
		}
		if cop && i == content && !(content > start) {
			continue
		}
		if (inNP || g.noun(word) && !g.adjective(word)) && (g.noun(word) || g.adjective(word) || wordSet("would-be alleged so-called")[word]) {
			category := "noun"
			if !g.noun(word) {
				category = "adjective"
			}
			if e := g.use(word, category); e != nil {
				return strictReading{}, e
			}
			continue
		}
		_, declaredBase := g.verb(word, true)
		if i > 0 && w[i-1] == "to" && declaredBase {
			if e := g.use(word, "verb"); e != nil {
				return strictReading{}, e
			}
			continue
		}
		if strings.HasSuffix(word, "ly") || g.adjective(word) {
			return fail("unsupported")
		}

		return failWord("unknown_word", word, strictWordReason(word))
	}
	f := &folFormula{op: "atom", symbol: symbol, terms: terms}
	if negative {
		f = fol("not", f)
	}
	return strictReading{f, s}, nil
}

func strictVerbPast(b string) string {
	if strings.HasSuffix(b, "e") {
		return b + "d"
	}
	if strings.HasSuffix(b, "y") && len(b) > 1 && !strings.ContainsRune("aeiou", rune(b[len(b)-2])) {
		return b[:len(b)-1] + "ied"
	}
	return b + "ed"
}
