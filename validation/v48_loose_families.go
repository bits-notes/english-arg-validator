package validation

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/bits-notes/english-arg-validator/validation/lexicon"
)

// design-review batch ruling (2026-11-24): loose v1 admits only true reading-choice families (scope, grouping,
// attachment, generic-vs-existential, pronoun referent). Soundness guards stay refusals. "syntax" admits only the
// isolated operator-scope branch (see looseSyntax); format errors stay refusals. The two cross-statement families are
// admitted under pb's one-speaker/uniform-reading rulings: the printed reading keeps one referent throughout.
var looseWarningFamilies = map[string]bool{
	"opener.frame": true, "opener.adverb": true, "opener.ing_frame": true, "opener.ly_exception": true,
	"coordination.clause": true, "comma.exact": true,
	// v48.5 (design review l5 codexA/054, 063, 064): scope.description_negation is a soundness guard, not a reading choice
	// (wide negation gives no existence), so it is refused in loose: see loosePostCertificateRefusals.
	"scope.mixed_andor": true, "scope.elided_copula": true,
	"conditional.postposed_if": true, "unless.anaphor": true, "term.indefinite_singular": true,
	"syntax":                          true,
	"term.pronoun_cross_statement":    true,
	"term.possessive_cross_statement": true,
}

// loosePostCertificateRefusals are post-certificate rules that stay REFUSALS in loose mode (design review ruling:
// term.opaque_property is a soundness guard, not a reading choice).
var loosePostCertificateRefusals = map[string]bool{
	"term.opaque_property": true,
	// design review (default review): fiction/work frames are not supported in either mode (r14 ruling).
	"amb.prenominal_frame": true,
	// v48.5 (design review l5): wide negation over a description gives no existence; the narrow conversion is refused.
	"scope.description_negation": true,
}

// design review post-certificate ruling (2026-11-24). WARN for reading choices (scope, grouping, attachment,
// collective/distributive, generic/existential, exactly/at-least, modal flavour). REFUSE where the guard encodes pb's
// "'If' is strict" rule or an epistemic/modal operator the printed reading would have to drop.
var loosePostCertWarnCond = map[string]bool{"cond.coordination_grouping": true}

// The plain-clause guards: WARN only when the sole non-plain trigger is a future modal (will/would/shall/'ll/'d) and
// the clauses are otherwise plain; any epistemic/modal/hedge trigger keeps the refusal.
var loosePostCertFutureOnly = map[string]bool{
	"cond.modus_tollens": true, "cond.universal_modus_tollens": true, "cond.disjunctive_syllogism": true,
}

var looseFutureModals = wordSet("will would shall")

// loosePostCertWarns decides a post-certificate refusal in loose mode. texts are the step's statement and its cited
// statements. Defaults (design review): an unlisted amb.* warns; an unlisted cond.* refuses; any other namespace refuses.
func loosePostCertWarns(r *StepRefusal, texts []string) bool {
	if r == nil || loosePostCertificateRefusals[r.Rule] {
		return false
	}
	switch {
	// scope.* post-certificate families are scope choices by name: WARN, reported to design review as a default.
	case strings.HasPrefix(r.Rule, "amb."), strings.HasPrefix(r.Rule, "scope."):
		return looseAdmitsFamily(r.Rule, texts)
	case loosePostCertWarnCond[r.Rule]:
		// design review (harness dry run, r17 CA): when the grouping guard fires because an operand contains an embedded
		// clause (that-clause, whether/if/wh-complement, "is that" copular clause), the split reading moves a
		// clause boundary out of the complement: strained, so REFUSE. Same-level grouping still warns.
		return !looseEmbeddedClauseOperand(texts) && looseAdmitsFamily(r.Rule, texts)
	case loosePostCertFutureOnly[r.Rule]:
		return looseOnlyFutureTrigger(texts)
	}
	return false
}

// design review l1 ruling (11/24, v48.1): loose must REFUSE, not warn, a coordination split when an ungrouped operand
// could sit inside ANY embedded or subordinate clause: adverbial subordinators (if, only if, even if, because,
// although, while, after, since, unless, provided, once, until, whenever, as, as long as, whereas, before, when, …),
// that/whether complements, and attitude/report/perception complements (knows, says, thinks, denies, doubts, sees, …,
// afraid, unlikely). Keyed to the trigger word, not the family id: one check for every coordination family.
var looseCoordinationFamilies = map[string]bool{
	"coordination.clause": true, "scope.mixed_andor": true, "comma.exact": true, "cond.coordination_grouping": true,
	// The admitted "syntax" branch is only the operator-grouping retry (looseSyntax): a coordination choice too.
	"syntax": true,
}

// looseSplitAcrossSubordinate: the certified reading splits "both (X) and (Y)" where X carries a subordinator or
// complement governor, i.e. it cut a coordination out of a subordinate clause. The legacy certificate does this with
// no rule firing at all ("A because C and B ⊢ B", l1 codexA/014; "as happy as Bob and Carol are rich", codexB/043),
// so loose re-checks the certificate itself rather than relying on a family warning.
func looseSplitAcrossSubordinate(reading string, sources []string) bool {
	s := strings.ToLower(strings.ReplaceAll(reading, "\"", ""))
	for {
		i, n := strings.Index(s, "both ("), len("both (")
		if j := strings.Index(s, "either ("); j >= 0 && (i < 0 || j < i) {
			i, n = j, len("either (")
		}
		if i < 0 {
			return false
		}
		s = s[i+n:]
		depth, end := 1, -1
		for j, r := range s {
			if r == '(' {
				depth++
			} else if r == ')' {
				depth--
				if depth == 0 {
					end = j
					break
				}
			}
		}
		if end < 0 {
			return false
		}
		x := s[:end]
		if !looseHasClauseTrigger(v4798Words.FindAllString(looseUngroupedSurface(x), -1)) && !looseFrontedOpener(x) && !looseColonContent(x) {
			continue
		}
		// A real split: the conjunct is a proper part of ONE source line whose own ungrouped surface has a coordination
		// with a clause trigger, and the user did not pair it with "both"/"either" (conjunction introduction from
		// separate lines, or an explicit "both A and B", is the user's own grouping).
		nx := looseNormalize(x)
		for _, src := range sources {
			ns := looseNormalize(src)
			// v48.2: a fronted opener's scope is the whole line, so a conjunct cut out from under it is a split too.
			if ns != nx && strings.Contains(ns, nx) && !strings.Contains(ns, "both "+nx) && !strings.Contains(ns, "either "+nx) &&
				(looseCoordinationInSubordinate([]string{src}) || looseOpenerOverCoordination([]string{src})) {
				return true
			}
		}
	}
}

// looseHasClauseTrigger: a subordinator, or a complement governor that takes a clause (not an infinitive: "is
// expected to have rain", "is likely to rain" are raising/control, not a clause boundary).
func looseHasClauseTrigger(w []string) bool {
	for i, word := range w {
		if looseSubordinatorAt(w, i) || looseContentCopulaAt(w, i, len(w)) || looseHeadClauseAt(w, i, len(w)) || looseNounClauseAt(w, i, len(w)) {
			return true
		}
		if looseComplementGovernors[word] && !(i+1 < len(w) && w[i+1] == "to") {
			return true
		}
	}
	return false
}

// l2 (11/24): given, assuming, supposing, presuming, notwithstanding, considering, granted, granting, albeit, whereby,
// whereupon, inasmuch, insofar join the list ("Alice is happy given Carol sleeps and Bob dances" cut "Bob dances" out
// of the given-clause); "in case" is matched as a bigram (looseSubordinatorAt).
var looseSubordinators = wordSet("if unless because although though while whilst after before since once until till " +
	"whenever when wherever where whereas as provided providing lest whether that then " +
	"given assuming supposing presuming notwithstanding considering granted granting albeit whereby whereupon " +
	"inasmuch insofar modulo")

// looseSubordinatorAt: toks[i] opens a subordinate clause: a listed subordinator, or the bigrams "in case" and
// "subject to" (l2 codexB/060).
func looseSubordinatorAt(toks []string, i int) bool {
	// v48.6 (design review l6 codexB/013): "in the event (that)" is a subordinator.
	return looseSubordinators[toks[i]] || i > 0 && (toks[i] == "case" && toks[i-1] == "in" || toks[i] == "to" && toks[i-1] == "subject") ||
		i > 1 && toks[i] == "event" && toks[i-1] == "the" && toks[i-2] == "in"
}

// Content nouns. Since v48.3 the copula complement is structural (looseContentCopulaAt: any NP); this list now only
// marks a colon-introduced content clause ("Alice's prediction: Bob sleeps and Carol dances", l3 codexA/014), where
// the colon is a trigger after any of these nouns.
var looseContentNouns = wordSet("suspicion suspicions belief beliefs claim claims view views hope hopes fear fears " +
	"worry worries guess guesses idea ideas thought thoughts assumption assumptions conclusion conclusions hypothesis " +
	"theory thesis finding findings news hunch premise conjecture contention suggestion proposal concern complaint " +
	"argument point position opinion impression feeling sense expectation expectations prediction rumor rumour " +
	"answer explanation reason fact truth problem upshot lesson moral gist worry hunch verdict diagnosis report " +
	"assessment estimate forecast promise insistence objection reply response thought wish dream plan " +
	"condition motto slogan mantra creed maxim saying principle rule ground grounds basis assurance guarantee") // v48.4 l4

// looseNounClauseAt (v48.4, l4 codexA/011-013, codexB/010, 012): a content noun directly followed by a bare finite
// clause opens it ("has a hunch Carol sleeps", "owing to the fact Carol sleeps", "on condition Carol sleeps").
func looseNounClauseAt(toks []string, t, k int) bool {
	return looseContentNouns[toks[t]] && looseBareClauseAt(toks, t+1, k)
}

var looseCopulas = wordSet("is was are were be")

// v48.2 (design review, l2 Sonnet 11/24): a fronted sentence adverb or frame ("Allegedly, A and B"; Reportedly,
// Presumably, Probably, Hypothetically, Arguably, Officially, According to X, …) scopes over the whole line, so an
// ungrouped and/or after it is inside its scope. Detected by the gate's own opener classifier. Subordinators keep
// their own scope rules (the veridical "Because C, A and B" WARN is unchanged).
func looseFrontedOpener(s string) bool {
	toks := looseScopeTokens.FindAllString(looseUngroupedSurface(s), -1)
	if len(toks) == 0 || looseSubordinatorAt(toks, 0) {
		return false
	}
	// v48.3: the classifier returns early on a determiner-initial line, so check the multiword sentence adverbials
	// ("All things considered", "In the opinion of …") directly (probe opener-3).
	lower := strings.ToLower(strings.TrimSpace(s))
	for _, phrase := range frameAdverbialPhrases {
		if strings.HasPrefix(lower+" ", phrase+" ") || strings.HasPrefix(lower, phrase+",") {
			return true
		}
	}
	return allStrictRules().sentenceFrameOpener(s, nil) != ""
}

// looseOpenerOverCoordination: some text has a fronted opener and an ungrouped and/or after it.
func looseOpenerOverCoordination(texts []string) bool {
	for _, s := range texts {
		if !looseFrontedOpener(s) {
			continue
		}
		toks := looseScopeTokens.FindAllString(looseUngroupedSurface(s), -1)
		for _, tok := range toks[1:] {
			if tok == "and" || tok == "or" {
				return true
			}
		}
	}
	return false
}

// looseBareClauseAt (v48.3, design review l3 structural ruling): toks[from:] opens a bare finite clause before toks[k]: a
// short subject (one to three words, none a verb cue, not starting with a relative pronoun or a coordination) followed
// by a finite verb, all before any and/or/comma. "Bob sleeps", "the cats bark", "his plan failed".
func looseBareClauseAt(toks []string, from, k int) bool {
	// A clause subject never starts with a preposition or an adverb ("praise of Voltra probably lacks" is not a clause).
	if from >= k || wordSet("who whom whose which that and or , to : of in on at by for with from into about as than "+
		"over under after before during without within between among against through via per probably possibly")[toks[from]] ||
		strings.HasSuffix(toks[from], "ly") {
		return false
	}
	for j := from + 1; j < k && j <= from+3; j++ {
		w := toks[j]
		if w == "and" || w == "or" || w == "," || w == "who" || w == "which" || w == "that" {
			return false
		}
		// The adjective slot after a determiner and hyphenated compounds are not verbs ("a controlled advantage").
		if looseDeterminers[toks[j-1]] || strings.ContainsAny(w, "-‐") {
			continue
		}
		// An -ed/-ing word followed by a noun-like word is attributive ("a firsthand lived rollout", writer lr-09), not
		// the clause's finite verb; a finite participle verb ends the clause or meets a determiner/preposition/connective.
		if (strings.HasSuffix(w, "ed") || strings.HasSuffix(w, "ing")) && !irregularFiniteVerbs[w] && !auxiliaryWords[w] && j+1 < len(toks) &&
			!looseDeterminers[toks[j+1]] && !wordSet("and or , to of in on at by for with from into about as than that")[toks[j+1]] {
			continue
		}
		if looseClauseVerb(w) {
			for _, s := range toks[from:j] {
				if looseClauseVerb(s) {
					return false
				}
			}
			return true
		}
	}
	return false
}

func looseFinite(w string) bool { return auxiliaryWords[w] || irregularFiniteVerbs[w] || finiteVerbCue(w) }

// looseClauseVerb: a finite verb for the bare-clause test. finiteVerbCue accepts any -s word, so plural nouns
// ("limitations", "agents") looked like verbs (writer lr-07, ie askell A505); the stem must be a lexicon verb.
func looseClauseVerb(w string) bool {
	if auxiliaryWords[w] || irregularFiniteVerbs[w] {
		return true
	}
	for _, suf := range []string{"es", "s", "ed", "d"} {
		if len(w) > len(suf)+2 && strings.HasSuffix(w, suf) && lexicon.IsVerb(strings.TrimSuffix(w, suf)) {
			return true
		}
	}
	if strings.HasSuffix(w, "ies") && lexicon.IsVerb(strings.TrimSuffix(w, "ies")+"y") || strings.HasSuffix(w, "ied") && lexicon.IsVerb(strings.TrimSuffix(w, "ied")+"y") {
		return true
	}
	return false
}

// looseContentCopulaAt (v48.3 structural): toks[t] is a copula after a noun phrase, followed by a bare finite clause
// before toks[k], whatever the head noun ("Alice's mantra is Carol sleeps and Bob dances" = her mantra is that …).
// A relative clause ("is a student who sleeps") and a predicate with no clause of its own ("is good and Bob sleeps")
// stay top level.
func looseContentCopulaAt(toks []string, t, k int) bool {
	if t == 0 || !looseCopulas[toks[t]] || wordSet("it there this that what which who he she they i you we")[toks[t-1]] {
		return false
	}
	return looseBareClauseAt(toks, t+1, k)
}

// looseHeadClauseAt (v48.3 structural, design review l3 Sonnet): a verb or adjective predicate head immediately followed by
// a bare finite clause opens a complement ("Alice is confident Bob sleeps", "it seems Bob sleeps", "Alice is hoping
// Bob sleeps"), list or no list. A noun object followed by a new clause needs a conjunction, so "Alice admires Bob
// and Carol dances" is not caught (no finite verb before the and).
func looseHeadClauseAt(toks []string, t, k int) bool {
	w := toks[t]
	// "Rumor/word/legend has it CLAUSE" (v36 probe q7): the idiom introduces a reported clause.
	if w == "it" && t > 0 && toks[t-1] == "has" {
		return looseBareClauseAt(toks, t+1, k)
	}
	if looseCopulas[w] || auxiliaryWords[w] || looseDeterminers[w] || w == "," || w == ":" || looseObjectPreferringGovernors[w] {
		return false // object-preferring governors keep their own rule (looseGovernorTakesClause)
	}
	// An attributive adjective after a determiner ("the true cost exceeds …") and sentence adverbs ("Perhaps Ann
	// sings") are not predicate heads.
	// -ly adjectives ("unlikely", "likely" after a copula) are heads; other -ly words are adverbs.
	if t > 0 && looseDeterminers[toks[t-1]] || frameSentenceAdverbs[w] || looseTrailingSentenceAdverbs[w] || strings.HasSuffix(w, "ly") && !lexicon.IsAdjective(w) {
		return false
	}
	// Writer corpus (v48.3 measurement): a bare noun/verb homograph ("the forum praise of X lacks …") is not a head. A
	// verb head must be inflected (-s/-ed/-ing or an irregular finite form); an adjective head must follow a copula or
	// a raising verb ("is confident Bob sleeps", "seems certain").
	inflected := irregularFiniteVerbs[w] || len(w) > 4 && (strings.HasSuffix(w, "ing") || strings.HasSuffix(w, "ed")) ||
		len(w) > 3 && strings.HasSuffix(w, "s") && (lexicon.IsVerb(strings.TrimSuffix(w, "s")) || lexicon.IsVerb(strings.TrimSuffix(w, "es")))
	afterCopula := t > 0 && (looseCopulas[toks[t-1]] || wordSet("seems seemed appears appeared remains remained became becomes feels felt")[toks[t-1]])
	// Participles (-ed/-ing) are attributive before a noun ("the author's experienced practitioner intuition opposes …"),
	// so they count only after a copula, like adjectives ("is hoping Bob sleeps", "is rumoured Bob sleeps").
	participle := len(w) > 4 && (strings.HasSuffix(w, "ing") || strings.HasSuffix(w, "ed"))
	head := wordSet("seem seems seemed appear appears appeared")[w] || // raising verbs ("it seems Bob sleeps")
		inflected && !participle && (lexicon.IsVerb(strings.TrimSuffix(w, "s")) || lexicon.IsVerb(strings.TrimSuffix(w, "es")) || irregularFiniteVerbs[w]) ||
		(participle || lexicon.IsAdjective(w)) && afterCopula
	return head && looseBareClauseAt(toks, t+1, k)
}

// Only the tail-ATTACHMENT families: the coordination families keep the v48.1 ruling that a trailing trigger
// ("A and B, because C") never covers the coordination before it (TestV481LooseCoordinationOutsideClause).
var looseTailAttachmentFamilies = map[string]bool{"amb.conjunction-modifier": true, "amb.coordination_pp": true}

// looseCommaSetTail: some text has an ungrouped and/or followed later by a comma with no further and/or or "then"
// after it, and the line does not open with a subordinator (a fronted "If A and B, C" closes at its comma).
func looseCommaSetTail(texts []string) bool {
	for _, s := range texts {
		// v48.6 (design review l6 codexA/064): a dash-set tail ("A and B — allegedly") is set off like a comma-set one.
		s = strings.NewReplacer(" — ", ", ", "—", ", ", " – ", ", ", " -- ", ", ").Replace(s)
		toks := looseScopeTokens.FindAllString(looseUngroupedSurface(s), -1)
		if len(toks) == 0 || looseSubordinatorAt(toks, 0) {
			continue
		}
		last := -1
		for i, tok := range toks {
			if tok == "and" || tok == "or" {
				last = i
			}
		}
		if last < 0 {
			continue
		}
		for c := last + 1; c < len(toks); c++ {
			if toks[c] != "," {
				continue
			}
			then := false
			for _, tok := range toks[c+1:] {
				if tok == "then" {
					then = true
				}
			}
			// A veridical tail ("A and B, because C") asserts A and B on both readings, so the split stays sound.
			veridical := c+1 < len(toks) && wordSet("because although though whereas since while whilst")[toks[c+1]]
			if !then && !veridical && c+1 < len(toks) {
				return true
			}
		}
	}
	return false
}

// looseColonContent (v48.3, l3 codexA/014): s has a content noun directly before a colon ("Alice's prediction: …").
func looseColonContent(s string) bool {
	i := strings.Index(s, ":")
	if i <= 0 {
		return false
	}
	w := v4798Words.FindAllString(strings.ToLower(s[:i]), -1)
	return len(w) > 0 && looseContentNouns[w[len(w)-1]]
}

// looseCommaFor (v48.3, l3 codexA/011): causal "for" after a comma ("A, for B and C") opens a reason clause.
func looseCommaFor(toks []string, t int) bool { return toks[t] == "for" && t > 0 && toks[t-1] == "," }

var looseComplementGovernors = wordSet("know knows knew known believe believes believed think thinks thought " +
	"say says said deny denies denied claim claims claimed doubt doubts doubted wonder wonders wondered ask asks asked " +
	"see sees saw seen check checks checked decide decides decided hope hopes hoped fear fears feared suspect suspects " +
	"suspected suggest suggests suggested report reports reported insist insists insisted assume assumes assumed " +
	"expect expects expected wish wishes wished worry worries worried notice notices noticed realize realizes realized " +
	"realise realises realised remember remembers remembered forget forgets forgot hear hears heard learn learns " +
	"learned learnt prove proves proved show shows showed shown argue argues argued feel feels felt guess guesses " +
	"guessed imagine imagines imagined pretend pretends pretended mean means meant find finds found discover discovers " +
	"discovered admit admits admitted announce announces announced explain explains explained predict predicts " +
	"predicted promise promises promised swear swears swore confirm confirms confirmed agree agrees agreed " +
	"afraid aware sure unsure certain uncertain likely unlikely possible impossible probable improbable true false " +
	"clear unclear evident obvious doubtful convinced")

// looseUngroupedSurface lowercases s and blanks parenthesized, bracketed and quoted spans (explicit grouping and
// seals), and "such that" (the explicit binder, not a complementizer).
func looseUngroupedSurface(s string) string {
	var b strings.Builder
	depth, quote := 0, false
	for _, r := range strings.ToLower(s) {
		switch {
		case r == '"':
			quote = !quote
			b.WriteRune(' ')
		case !quote && (r == '(' || r == '['):
			depth++
			b.WriteRune(' ')
		case !quote && (r == ')' || r == ']') && depth > 0:
			depth--
			b.WriteRune(' ')
		case quote || depth > 0:
			b.WriteRune(' ')
		default:
			b.WriteRune(r)
		}
	}
	return strings.ReplaceAll(b.String(), "such that", " ")
}

// looseVeridicalSubordinators: adverbial subordinators whose main clause is asserted outright. When one fronts the
// sentence ("Because C, A and B"), its clause closes at the first comma and the main clause is top level.
// Conditional and temporal-conditional ones (if, unless, provided, when, whenever, until, …) and every complement
// governor keep their scope to the end of the sentence: "If C, A and B" puts the coordination in the consequent.
// design review (11/24): after/before/once are temporal, not admitted (same list as the scope.clause_start WARN).
var looseVeridicalSubordinators = wordSet("because although though whereas since while whilst as")

var looseScopeTokens = regexp.MustCompile(`[\pL\pN]+(?:['’-][\pL\pN]+)*|,|:`)

// looseCoordinationInSubordinate (design review narrowing, 11/24): some text has an ungrouped and/or that lies INSIDE
// the scope of a subordinator or clause-taking complement governor. A trigger's scope starts at the trigger and
// runs to the end of the sentence, except a sentence-initial veridical subordinator, whose scope ends at its first
// comma. So "A because C and B" and "Alice knows that A and B" are in scope (refuse a split); "Because C, A and B"
// and "A and B, because C" are top-level coordinations (warn).
func looseCoordinationInSubordinate(texts []string) bool {
	for _, s := range texts {
		toks := looseScopeTokens.FindAllString(looseUngroupedSurface(s), -1)
		for k, tok := range toks {
			if tok != "and" && tok != "or" {
				continue
			}
			for t := 0; t < k; t++ {
				word := toks[t]
				trigger := looseSubordinatorAt(toks, t) || looseComplementGovernors[word] && looseGovernorTakesClause(toks, t, k) ||
					looseContentCopulaAt(toks, t, k) || looseHeadClauseAt(toks, t, k) || looseCommaFor(toks, t) || looseNounClauseAt(toks, t, k) ||
					word == ":" && t > 0 && looseContentNouns[toks[t-1]]
				if !trigger {
					continue
				}
				if !looseClauseStraddle(toks, t, k) {
					continue
				}
				return true
			}
		}
	}
	return false
}

var looseObjectPreferringGovernors = wordSet("show shows showed shown prove proves proved find finds found " +
	"discover discovers discovered confirm confirms confirmed report reports reported explain explains explained " +
	"predict predicts predicted announce announces announced remember remembers remembered forget forgets forgot " +
	"learn learns learned learnt check checks checked notice notices noticed")

var looseImpersonalAdjectives = wordSet("true false clear unclear evident obvious possible impossible probable " +
	"improbable likely unlikely certain uncertain doubtful")

var looseDeterminers = wordSet("a an the no some every each any this that these those its his her their our my your")

// looseGovernorTakesClause: the complement governor at toks[t] opens a CLAUSE before the coordination at toks[k],
// not an infinitive ("expected to rain") or a plain noun-phrase object ("X showed a controlled advantage and Y is
// excluded": a noun-phrase object cannot coordinate with the following clause, so that clause is top level).
// Conservative: any auxiliary or finite-verb cue after the governor's first word counts as a clause, except a word
// in the adjective slot right after a determiner and a hyphenated compound.
func looseGovernorTakesClause(toks []string, t, k int) bool {
	if t+1 >= k {
		return false
	}
	// "is doubtful and …", "is false or …": the governor took no complement at all.
	if toks[t+1] == "to" || toks[t+1] == "and" || toks[t+1] == "or" || toks[t+1] == "," {
		return false
	}
	if toks[t+1] == "that" || toks[t+1] == "whether" || toks[t+1] == "if" {
		return true
	}
	// Impersonal adjectives take a clause only through a complementizer ("it is true that …", "likely that …");
	// without one they are attributive or bare predicates ("X's true all-in cost exceeds …").
	if looseImpersonalAdjectives[toks[t]] {
		return false
	}
	// Object-preferring verbs ("showed a controlled advantage", "found the residue") with a determiner-initial
	// complement and no "that" take a noun-phrase object; their clause complements are written with "that".
	objectPreferring := looseObjectPreferringGovernors[toks[t]]
	if objectPreferring && looseDeterminers[toks[t+1]] {
		return false
	}
	for i := t + 2; i < k; i++ {
		w := toks[i]
		if w == "," {
			continue
		}
		if auxiliaryWords[w] || irregularFiniteVerbs[w] {
			return true
		}
		if strings.ContainsAny(w, "-‐") || looseDeterminers[toks[i-1]] {
			continue
		}
		// The lexicon's bare forms catch plural-subject verbs ("the cats bark") for clause-taking governors; an
		// object-preferring governor needs an inflected cue, since its noun objects ("revenue decline") overlap verbs.
		if finiteVerbCue(w) || !objectPreferring && lexicon.IsVerb(w) {
			return true
		}
	}
	if objectPreferring {
		return false
	}
	// A determiner-initial object with no verb cue before the coordination is a noun phrase. Anything else
	// (a bare name or pronoun start with no verb yet) stays a clause, conservatively.
	return !looseDeterminers[toks[t+1]]
}

// looseClauseStraddle: the coordination at toks[k] may straddle the right edge of the clause opened by the trigger
// at toks[t] (t < k), i.e. some reading puts its right operand outside the clause. It cannot when the clause's
// edges are marked around it:
//   - a sentence-initial veridical subordinator closed by a comma before k ("Because C, A and B");
//   - a sentence-initial subordinator closed by a comma after k ("If A and B, C");
//   - a subordinator answered by "then" after k ("If both A and B, then C").
//
// l2 (11/24): "both"/"either" right after the trigger no longer closes the clause. It groups the coordination
// INSIDE the clause ("Alice believes both Carol sleeps and Bob dances"), so a split still cuts a conjunct out of it.
func looseClauseStraddle(toks []string, t, k int) bool {
	word := toks[t]
	sub := looseSubordinatorAt(toks, t)
	if sub && t == 0 {
		for c := 1; c < len(toks); c++ {
			if toks[c] != "," {
				continue
			}
			if c < k && looseVeridicalSubordinators[word] || c > k {
				return false
			}
			break
		}
	}
	if sub && word != "then" {
		for c := k + 1; c < len(toks); c++ {
			if toks[c] == "then" {
				return false
			}
		}
		// v48.3: a "then" between the subordinator and the coordination closed the clause; the coordination is in the
		// consequent ("If C, then A and B").
		for c := t + 1; c < k; c++ {
			if toks[c] == "then" {
				return false
			}
		}
	}
	return true
}

// looseComplementIf: "doubts/wonders/asks/sees/checks if", "unsure if": the "if" introduces a complement (whether),
// not a postposed conditional (design review l1 B/040).
func looseComplementIf(texts []string) bool {
	for _, s := range texts {
		w := v4798Words.FindAllString(looseUngroupedSurface(s), -1)
		for i := 1; i < len(w); i++ {
			if w[i] == "if" && looseComplementGovernors[w[i-1]] {
				return true
			}
		}
	}
	return false
}

// looseAdmitsFamily: the shared loose admission test for a reading-choice family on these texts.
func looseAdmitsFamily(rule string, texts []string) bool {
	coordination := looseCoordinationFamilies[rule] || strings.Contains(rule, "coordination") ||
		strings.Contains(rule, "conjunction") || strings.Contains(rule, "connective") || strings.Contains(rule, "andor")
	if coordination && looseCoordinationInSubordinate(texts) {
		return false
	}
	if rule == "conditional.postposed_if" && looseComplementIf(texts) {
		return false
	}
	// v48.3 (design review l3 items 6/9/12: claude/023, 028, 029, 040, 041, 042, 043): a tail set off by a comma after the
	// last conjunct ("A and B, probably" / ", as far as Cal knows" / ", unless C") marks a top-level boundary, so the
	// wide reading is the default; the narrow-attachment warning families refuse. Without the comma they still warn.
	if looseTailAttachmentFamilies[rule] && looseCommaSetTail(texts) {
		return false
	}
	// v48.2: an opener warning never certifies a reading that splits a coordination out from under the opener.
	if strings.HasPrefix(rule, "opener.") && looseOpenerOverCoordination(texts) {
		return false
	}
	if rule == "scope.clause_start" {
		return looseVeridicalFrameAdmitted(texts)
	}
	return true
}

// design review (11/24): scope.clause_start WARNs in loose only for a line opening with a veridical subordinator
// (because, although, though, whereas, since, while, as) + clause + comma + main clause. Both readings of
// "Because C, A and B" assert A and B, so elimination is sound. A disjunctive main clause is not admitted
// ("Because C, A or B" does not assert "because C, A"); conditional/temporal openers never reach this path.
var looseVeridicalFrameWords = wordSet("because although though whereas since while as")

// looseJointFrameRelaxation: a fronted veridical frame fires several rules on one clause at once (opener.frame,
// comma.exact, scope.clause_start), so no single relaxation passes. Starting from the frame exemption, relax each
// rule that then fires, provided it is an admitted loose family on these texts; any other rule, or clause_start
// firing again despite the exemption, refuses. Every relaxed rule becomes a warning.
func looseJointFrameRelaxation(policy strictRules, step NumberedArgumentStep, steps map[int]NumberedArgumentStep, texts []string) ([]StrictNote, strictRules, bool) {
	relaxed := policy
	relaxed.loose_veridical_frame = true
	ids := []string{"scope.clause_start"}
	for round := 0; round < 6; round++ {
		recorder, fired := relaxed.recording()
		if recorder.strictStepPassesEitherReading(step, steps) {
			var notes []StrictNote
			for _, note := range strictNotes {
				for _, id := range ids {
					if note.ID == id {
						notes = append(notes, note)
					}
				}
			}
			return notes, relaxed, true
		}
		next := []string{}
		for id := range fired.ids {
			if id == "scope.clause_start" || !looseWarningFamilies[id] || !looseAdmitsFamily(id, texts) {
				return nil, policy, false
			}
			next = append(next, id)
		}
		if len(next) == 0 {
			return nil, policy, false
		}
		for _, id := range next {
			relaxed = relaxed.without(id)
			ids = append(ids, id)
		}
	}
	return nil, policy, false
}

func looseVeridicalFrameAdmitted(texts []string) bool {
	found := false
	for _, s := range texts {
		w := v4798Words.FindAllString(strings.ToLower(s), -1)
		if len(w) == 0 || !looseVeridicalFrameWords[w[0]] {
			continue
		}
		_, main, ok := strings.Cut(s, ", ")
		if !ok {
			return false
		}
		for _, word := range v4798Words.FindAllString(looseUngroupedSurface(main), -1) {
			if word == "or" || word == "nor" || word == "unless" || word == "if" {
				return false
			}
		}
		found = true
	}
	return found
}

// looseEmbeddedClauseOperand: some text's top-level coordination has an ungrouped operand containing an embedded
// clause, the v47.9.10 CA rule (v47910EmbeddedClause).
func looseEmbeddedClauseOperand(texts []string) bool {
	p := allStrictRules()
	for _, s := range texts {
		for _, part := range v4798CoordinationParts(s) {
			if strings.HasPrefix(part, "(") && v479WholeGroup(part) {
				continue
			}
			if p.v47910EmbeddedClause(part) {
				return true
			}
		}
	}
	return false
}

// looseOnlyFutureTrigger: at least one future modal, and no other non-plain trigger anywhere in the texts.
func looseOnlyFutureTrigger(texts []string) bool {
	future := false
	for _, s := range texts {
		s = strings.ToLower(s)
		if condEpistemic.MatchString(s) {
			return false
		}
		w := v4798Words.FindAllString(s, -1)
		for i, word := range w {
			switch {
			case looseFutureModals[word] || v47910ContractedModal(word):
				future = true
			case v4798Modals[word] || v4798EpistemicAdjectives[word] || i > 0 && v4798ProbabilityNouns[word]:
				return false
			case (v4798EpistemicGovernors[word] || wordSet("tend tends tended has have had ought")[word]) && i+1 < len(w) && w[i+1] == "to":
				return false
			}
		}
	}
	return future
}

// looseSyntax retries only identified, admitted syntax families. Pure formatting
// errors have no catalog rule and can never enter this path.
func looseSyntax(text string, opts numberedArgumentOptions) (NumberedArgument, Result, strictRules, []GateWarning) {
	policy := allStrictRules()
	policy.looseSyntax = true
	warnings := []GateWarning{}
	for i, line := range strings.Split(text, "\n") {
		_, r := allStrictRules().parseNumberedArgumentLine(strings.TrimSpace(line), i+1)
		refusal, _ := r.Details["refusal"].(*StepRefusal)
		// The operator-grouping retry is admitted wholesale by policy.looseSyntax, so a grouping choice inside a
		// subordinate/complement clause on ANY line turns the whole retry off (v48.1 l1 ruling).
		if refusal != nil && refusal.Rule == "syntax" && !looseAdmitsFamily("syntax", []string{line}) {
			policy.looseSyntax = false
		}
		// scope.clause_start is admitted only per step through the veridical-frame exemption, never wholesale.
		if refusal != nil && looseWarningFamilies[refusal.Rule] && refusal.Rule != "scope.clause_start" && (refusal.Rule != "syntax" || strings.HasSuffix(r.Message, operatorGroupingMessage)) && looseAdmitsFamily(refusal.Rule, []string{line}) {
			warnings = append(warnings, GateWarning{Step: refusal.Span.Step, Rule: refusal.Rule, Why: r.Message, Hint: refusal.Hint})
			policy = policy.without(refusal.Rule)
		}
	}
	arg, result := policy.ParseNumberedArgument(text, opts)
	steps := map[int]NumberedArgumentStep{}
	for _, step := range arg.Steps {
		steps[step.Number] = step
	}
	populateLooseReadings(warnings, steps, nil)
	return arg, result, policy, warnings
}

// Retry the same per-step checks used by StrictNotes. All individually
// certificate-enabling rules must be admitted; then obtain a real certificate
// with those rules disabled. A warning alone never substitutes for a proof.
func looseRetrySteps(text string, opts EntailmentGateOptions, policy strictRules, report *EntailmentGateReport, result *Result) {
	if len(looseWarningFamilies) == 0 || report.Passed {
		return
	}
	argument, parsed := policy.ParseNumberedArgument(text, gateParseOptions(opts))
	if !parsed.Passed {
		return
	}
	argument = protectArgumentNameLetters(argument)
	expanded, _, err := ExpandNumberedArgumentBridges(argument)
	if err != nil {
		return
	}
	steps := map[int]NumberedArgumentStep{}
	for _, s := range expanded.Steps {
		steps[s.Number] = s
	}
	changed := false
	for i, failed := range report.Steps {
		if failed.Passed || postCertificateRefusal(failed.Refusal) || failed.Refusal == nil || failed.Refusal.RuleSource == "input" {
			continue
		}
		step, ok := steps[failed.Step]
		if !ok {
			continue
		}
		recorder, fired := policy.recording()
		plain := recorder.strictStepPassesEitherReading(step, steps)
		var notes []StrictNote
		admitted := true
		texts := []string{step.Statement}
		for _, id := range failed.Citations {
			texts = append(texts, steps[id].Statement)
		}
		for _, span := range failed.Ranges {
			for id := span[0]; id <= span[1]; id++ {
				texts = append(texts, steps[id].Statement)
			}
		}
		retryPolicy := policy
		for _, note := range strictNotes {
			if !plain && !fired.ids[note.ID] {
				continue
			}
			// scope.clause_start is never disabled in loose: only the fronted-veridical-frame exemption is added.
			// A fronted "Because C, …" fires opener.frame and scope.clause_start together; for an admitted veridical
			// frame each is tested with the other relaxed (opener.frame off, clause_start's frame exemption on).
			relaxed := policy.without(note.ID)
			frame := looseVeridicalFrameAdmitted(texts)
			if note.ID == "scope.clause_start" {
				relaxed = policy.without("opener.frame")
				relaxed.loose_veridical_frame = true
			} else if note.ID == "opener.frame" && frame {
				relaxed.loose_veridical_frame = true
			}
			if !relaxed.strictStepPassesEitherReading(step, steps) {
				continue
			}
			notes = append(notes, note)
			// scope.clause_start stays a soundness guard (not in looseWarningFamilies); only its veridical-frame
			// exemption is admitted, through looseAdmitsFamily.
			family := looseWarningFamilies[note.ID] || note.ID == "scope.clause_start"
			admitted = admitted && family && looseAdmitsFamily(note.ID, texts)
			if note.ID == "scope.clause_start" {
				retryPolicy.loose_veridical_frame = true
			} else if note.ID == "opener.frame" && frame {
				retryPolicy.loose_veridical_frame = true
				retryPolicy = retryPolicy.without(note.ID)
			} else {
				retryPolicy = retryPolicy.without(note.ID)
			}
		}
		if (len(notes) == 0 || !admitted) && looseVeridicalFrameAdmitted(texts) {
			notes, retryPolicy, admitted = looseJointFrameRelaxation(policy, step, steps, texts)
		}
		if len(notes) == 0 || !admitted {
			continue
		}
		certificate := retryPolicy.gateNumberedArgument(expanded, false)
		// Retain the legacy alternate postposed-conditional reading too.
		var chosen *EntailmentGateStepReport
		choose := func(r EntailmentGateReport) {
			for _, s := range r.Steps {
				if s.Step == failed.Step && s.Passed {
					c := s
					chosen = &c
					return
				}
			}
		}
		choose(certificate)
		if chosen == nil {
			if rewritten, ok := retryPolicy.rewritePostposedSteps(expanded); ok {
				choose(retryPolicy.gateNumberedArgument(rewritten, false))
			}
		}
		if chosen == nil {
			continue
		}
		chosen.fired = nil
		report.Steps[i] = *chosen
		// Warnings admitted through a veridical frame belong to the frame line, so their readings are printed for it.
		frameLine := 0
		if retryPolicy.loose_veridical_frame {
			for _, id := range append(append([]int{}, failed.Citations...), failed.Step) {
				if looseVeridicalFrameAdmitted([]string{steps[id].Statement}) {
					frameLine = id
					break
				}
			}
		}
		for _, note := range notes {
			line := failed.Step
			if failed.Refusal != nil && failed.Refusal.Rule == note.ID && failed.Refusal.Span.Step != 0 {
				line = failed.Refusal.Span.Step
			}
			if frameLine != 0 {
				line = frameLine
			}
			// v48.2: an opener warning belongs to the line that opens with the adverb or frame, never a cited line
			// without one ("Bob is rich" printed as "the opening words are part of the literal clause").
			if strings.HasPrefix(note.ID, "opener.") && allStrictRules().sentenceFrameOpener(steps[line].Statement, nil) == "" {
				for _, id := range append(append([]int{}, failed.Citations...), failed.Step) {
					if allStrictRules().sentenceFrameOpener(steps[id].Statement, nil) != "" {
						line = id
						break
					}
				}
			}
			report.Warnings = append(report.Warnings, GateWarning{Step: failed.Step, Line: line, Rule: note.ID, Why: note.Why, Hint: strings.Join(note.Fix, " ")})
		}
		changed = true
	}
	if changed {
		report.Passed = true
		for _, s := range report.Steps {
			if !s.Passed {
				report.Passed = false
			}
		}
		result.Passed = report.Passed
		if result.Passed {
			result.Message = "output passes entailment_gate"
			// A newly completed certificate still receives every post-certificate
			// guard; finishLooseGate converts their refusals into warnings.
			*report, *result = condApply(argument, ambApplyResult(argument, *report, *result))
		} else {
			for _, s := range report.Steps {
				if !s.Passed {
					result.Message = fmt.Sprintf("step %d failed entailment_gate: nearest form %s; %s", s.Step, s.NearestForm, s.Mismatch)
					break
				}
			}
		}
	}
}
