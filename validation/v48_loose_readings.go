package validation

// Presentation only: none of these rewrites are fed back into a checker.
import (
	"regexp"
	"strconv"
	"strings"

	"github.com/bits-notes/english-arg-validator/validation/lexicon"
)

type looseReadingRenderer func(string) (string, string)

var looseReadingRenderers = map[string]looseReadingRenderer{
	"scope.mixed_andor": looseGroupingReading, "amb.connective-grouping": looseGroupingReading,
	"cond.coordination_grouping": looseCoordinationReading, "coordination.clause": looseGroupingReading,
	"comma.exact": looseGroupingReading, "syntax": looseGroupingReading,
	"amb.every_trailing_modifier": looseModifierReading, "amb.scaffold_trailing_hedge": looseModifierReading,
	"amb.restrictor_pp": looseRestrictorReading, "amb.coordination_pp": looseCoordinationReading,
	"amb.conjunction-modifier": looseCoordinationReading, "amb.pp-attachment": loosePPReading,
	"amb.collective-coordination": looseCollectiveReading, "amb.collective-plural": looseCollectiveReading,
	"amb.quantifier-negation": looseQuantifierNegationReading, "amb.quantifier-order": looseQuantifierOrderReading,
	"amb.negative-coordination": looseNegativeCoordinationReading, "amb.negative-indefinite": looseNegativeIndefiniteReading,
	"amb.negative-adjunct": looseNegativeAdjunctReading, "scope.description_negation": looseDescriptionReading,
	"amb.bare-plural": looseGenericReading, "term.indefinite_singular": looseIndefiniteReading,
	"amb.bare-cardinality": looseCountReading, "amb.modal-flavour": looseModalReading,
	"cond.modus_tollens": looseFutureReading, "cond.universal_modus_tollens": looseFutureReading,
	"cond.disjunctive_syllogism": looseFutureReading,
	"opener.frame":               looseOpenerReading, "opener.adverb": looseOpenerReading,
	"opener.ing_frame": looseOpenerReading, "opener.ly_exception": looseOpenerReading,
	"conditional.postposed_if": loosePostposedReading, "unless.anaphor": looseUnlessReading,
	"scope.elided_copula": looseElidedReading, "amb.relative-head": looseRelativeReading,
	"term.pronoun_cross_statement": looseReferentReading, "term.possessive_cross_statement": looseReferentReading,
}

// design review (11/24, v48.1 install gate): warning text must render the user's own clause, never a catalog example.
// Families without a renderer used to print the catalog's stock rewrites ("Every dog is friendly") as the
// alternative and the hint.
var looseCatalogSentences = func() []string {
	var out []string
	add := func(s string) {
		s = strings.ToLower(looseClean(s))
		if len(s) > 0 {
			out = append(out, s)
		}
	}
	for _, f := range ambFamilies {
		add(f.Example)
		add(f.Also)
		for _, r := range f.Rewrites {
			add(r)
		}
	}
	add("If (A) and (B) and (C), then D")
	return out
}()

// looseHasCatalogSentence reports whether s contains a catalog example, also-refuses or rewrite sentence.
func looseHasCatalogSentence(s string) bool {
	lower := strings.ToLower(s)
	for _, c := range looseCatalogSentences {
		if strings.Contains(lower, c) {
			return true
		}
	}
	return false
}

// looseOtherReading names the uncertified reading on the user's own clause for a family with no specific renderer.
// The certified reading stays the certificate's own paraphrase (one uniform reading per pb's uniform-reading ruling).
func looseOtherReading(rule, source string) string {
	if rule == "amb.indefinite-generic" {
		return looseClean(source) + ", with an indefinite read generically in one occurrence and existentially in another"
	}
	label := strings.ReplaceAll(strings.TrimPrefix(strings.TrimPrefix(rule, "amb."), "scope."), "-", " ")
	label = strings.ReplaceAll(label, "_", " ")
	return looseClean(source) + " (read another way: " + label + ")"
}

// looseClauseHint replaces a catalog hint with an instruction on the user's own clause.
func looseClauseHint(source string) string {
	return "Rewrite \"" + looseClean(source) + "\" so that it states the intended reading explicitly."
}

func looseClean(s string) string { return strings.TrimSuffix(strings.TrimSpace(s), ".") }
func looseCut(s, sep string) (string, string, bool) {
	i := strings.Index(strings.ToLower(s), sep)
	if i < 0 {
		return s, "", false
	}
	return strings.TrimSpace(s[:i]), strings.TrimSpace(s[i+len(sep):]), true
}
func looseSubject(s string) (string, string) {
	prev := ""
	for _, loc := range ambTokenRE.FindAllStringIndex(s, -1) {
		word := strings.ToLower(s[loc[0]:loc[1]])
		// v48.5 (design review l5 quality, codexA/042, 065): the finite verb of a relative clause ("every student who greets
		// Bob is happy") is inside the subject; the main verb is the next one. codexB/037: "used to" is a finite
		// periphrasis ("every student used to sleep").
		relative := looseRelativePronoun[prev]
		prev = word
		if loc[0] == 0 || relative {
			continue
		}
		if ambFinite[word] || word == "used" && strings.HasPrefix(strings.ToLower(s[loc[1]:]), " to ") {
			return strings.TrimSpace(s[:loc[0]]), s[loc[0]:]
		}
	}
	return s, ""
}

var looseRelativePronoun = wordSet("who whom which that whose")

// looseScaffoldNoun: the head noun a "that N" anaphor repeats: the subject minus its determiner, cut before a
// relative clause ("every student who greets Bob" -> "student").
func looseScaffoldNoun(subject string) string {
	_, noun, ok := strings.Cut(subject, " ")
	if !ok {
		return subject
	}
	w := strings.Fields(noun)
	for i, word := range w {
		if i > 0 && looseRelativePronoun[strings.ToLower(word)] {
			return strings.Join(w[:i], " ")
		}
	}
	return noun
}
func loosePair(s, reading, alternative string) (string, string) {
	// Explicitly scoped opaque slots preserve spelling even when the legacy
	// certificate supplies no internal syntax for a nominal or predicate.
	return reading + " (" + s + ")", alternative + " (" + s + ")"
}
func looseGroupingReading(s string) (string, string) {
	// v48.3 (design review l3 codexA/018, codexB/017): on a conditional line, group inside the antecedent or the consequent,
	// never across the if…then boundary ("If Alice sleeps and (Bob dances or Carol sings, then Dave is happy)").
	if lower := strings.ToLower(looseClean(s)); strings.HasPrefix(lower, "if ") {
		body := looseClean(s)[3:]
		if ante, cons, ok := looseCut(body, ", then "); ok {
			mixed := func(x string) bool {
				l := " " + strings.ToLower(x) + " "
				return strings.Contains(l, " and ") && strings.Contains(l, " or ")
			}
			if mixed(ante) {
				r, alt := looseGroupingReading(ante)
				return "If (" + r + "), then " + cons, "If (" + alt + "), then " + cons
			}
			if mixed(cons) {
				r, alt := looseGroupingReading(cons)
				return "If " + ante + ", then (" + r + ")", "If " + ante + ", then (" + alt + ")"
			}
		}
	}
	a, rest, ok := looseCut(s, " and ")
	if ok {
		if b, c, yes := looseCut(rest, " or "); yes {
			return a + " and (" + b + " or " + c + ")", "(" + a + " and " + b + ") or " + c
		}
	}
	a, rest, ok = looseCut(s, " or ")
	if ok {
		if b, c, yes := looseCut(rest, " and "); yes {
			return "(" + a + " or " + b + ") and " + c, a + " or (" + b + " and " + c + ")"
		}
	}
	for _, sep := range []string{" and ", " or ", ", "} {
		if a, b, ok := looseCut(s, sep); ok {
			return "(" + a + ")" + sep + "(" + b + ")", "(" + s + ") as one clause"
		}
	}
	// v48.3 measurement (probe b-unknownnoun-1): a clause with nothing to group prints as written, so it reads the same
	// inside the line it was cut from ("one clause is such that (the pump malfunctioned)" did not).
	return looseClean(s), looseClean(s) + " (read another way: separate operator scopes)"
}

// v48.2 (design review, l2 WARN-MISS): "only if", "even if", "unless" and "until" are tails as a whole ("only if" no
// longer leaves "only" behind), and so is a trailing sentence adverb ("A and B officially").
// Closed allowlist of sentence adverbs read as a tail when they end a line ("A and B officially"); manner adverbs
// and -ly adjectives ("Bob is friendly", "Alice runs quickly") are not tails.
var looseTrailingSentenceAdverbs = wordSet("officially allegedly purportedly reportedly supposedly apparently " +
	"presumably probably arguably hypothetically ostensibly evidently possibly certainly definitely admittedly " +
	"undoubtedly seemingly technically legally theoretically nominally perhaps maybe")

// v48.6 (design review l6 claude/029): epistemic frame tails ("as far as Carol knows") are tails too.
// v48.7 (design review l7 codexA/063 "every teacher from Paris"): from/near are PP tails too. ("for" is not: it routed corpus
// fvb/P05 "no greater … for … losses" into the negative-adjunct renderer, which rewrote "no greater" unfaithfully.)
var looseTail = regexp.MustCompile(`(?i)\s+(in|on|at|with|by|from|near|under|according to|as far as|so far as|insofar as|only if|even if|if|unless|until|when|because)\s+`)

func looseTailParts(s string) (string, string) {
	s = looseClean(s)
	if fields := strings.Fields(s); len(fields) > 2 {
		last := strings.ToLower(strings.Trim(fields[len(fields)-1], ",;"))
		if looseTrailingSentenceAdverbs[last] {
			i := strings.LastIndex(s, fields[len(fields)-1])
			return strings.TrimSuffix(strings.TrimSpace(s[:i]), ","), fields[len(fields)-1]
		}
	}
	locs := looseTail.FindAllStringIndex(s, -1)
	if len(locs) > 0 {
		i := locs[len(locs)-1][0]
		return strings.TrimSpace(s[:i]), strings.TrimSpace(s[i:])
	}
	if i := strings.LastIndex(s, ", "); i >= 0 {
		return s[:i], s[i+2:]
	}
	return s, ""
}
func looseCoordinationReading(s string) (string, string) {
	head, tail := looseTailParts(s)
	if tail != "" {
		for _, sep := range []string{" and ", " or "} {
			if a, b, ok := looseCut(head, sep); ok {
				// v48.2: a trailing sentence adverb's wide alternative keeps it after the whole coordination.
				if looseTrailingSentenceAdverbs[strings.ToLower(tail)] {
					return "(" + a + ")" + sep + "(" + b + " " + tail + ")", "(" + a + sep + b + ") " + tail + " (the adverb covers the whole coordination)"
				}
				// v48.6 (design review l6 claude/029): an epistemic frame tail's wide alternative in the user's own word order.
				if lt := strings.ToLower(tail); strings.HasPrefix(lt, "as far as ") || strings.HasPrefix(lt, "so far as ") || strings.HasPrefix(lt, "insofar as ") {
					return "(" + a + ")" + sep + "(" + b + " " + tail + ")", "(" + head + ") " + tail + " (the phrase frames the whole coordination)"
				}
				return "(" + a + ")" + sep + "(" + b + " " + tail + ")", tail + ", (" + head + ") (the phrase frames the whole coordination)"
			}
		}
		return "(" + head + ") " + tail, tail + ", (" + head + ") (the phrase frames the whole claim)"
	}
	// A quantified final operand can instead bind the entire coordination.
	for _, sep := range []string{" and ", " or "} {
		if a, b, ok := looseCut(s, sep); ok {
			if q := looseQuantifier.FindStringIndex(a); q != nil && q[0] == 0 {
				subject, predicate := looseSubject(a)
				return "(" + a + ")" + sep + "(" + b + ")", subject + " is such that (that " + looseScaffoldNoun(subject) + " " + predicate + sep + b + ")"
			}
			subject, predicate := looseSubject(b)
			if predicate != "" {
				return "(" + a + ")" + sep + "(" + b + ")", subject + " is such that (" + a + sep + "that individual " + predicate + ")"
			}
		}
	}
	return looseGroupingReading(s)
}
func looseModifierReading(s string) (string, string) {
	head, tail := looseTailParts(s)
	subject, predicate := looseSubject(s)
	reading := s
	// v48.7 (l7 codexA/063): a bare name subject gets no scaffold ("Alice is such that that Alice …").
	if f := strings.Fields(subject); predicate != "" && len(f) > 1 && !strings.Contains(strings.ToLower(s), " is such that ") {
		reading = subject + " is such that that " + looseScaffoldNoun(subject) + " " + predicate
	}
	if tail != "" {
		return reading, tail + ", (" + head + ") (the phrase frames the whole claim)"
	}
	return reading, "the whole claim is qualified: (" + s + ")"
}
func looseRestrictorReading(s string) (string, string) {
	subject, predicate := looseSubject(s)
	head, pp := looseTailParts(subject)
	if pp != "" {
		return "(" + subject + ") is such that that individual " + predicate, pp + ", (" + head + " " + predicate + ")"
	}
	return looseModifierReading(s)
}
func loosePPReading(s string) (string, string) {
	head, pp := looseTailParts(s)
	if pp != "" {
		subject, pred := looseSubject(head)
		verb, obj, ok := strings.Cut(pred, " ")
		if ok {
			return subject + " " + verb + " (" + obj + " " + pp + ")", "(" + head + ") " + pp
		}
	}
	return looseModifierReading(s)
}
func looseCollectiveReading(s string) (string, string) {
	subject, pred := looseSubject(s)
	// v48.3 (design review l3 item 7, claude/101): a single named subject has no distributive/collective choice; print the
	// clause itself instead of "Alice: each of them is such that that individual …".
	if f := strings.Fields(subject); pred == "" || len(f) == 1 && lexicon.IsName(strings.ToLower(f[0])) {
		return looseClean(s), looseClean(s) + " (read another way: collective)"
	}
	return subject + ": each of them is such that that individual " + pred, subject + ": they " + pred + " together"
}
func looseQuantifierNegationReading(s string) (string, string) {
	if q := looseQuantifier.FindStringIndex(s); q != nil && strings.Contains(s, " not ") {
		np := s[q[0]:q[1]]
		_, noun, _ := strings.Cut(np, " ")
		body := s[:q[0]] + "that " + noun + s[q[1]:]
		positive := strings.Replace(body, " not ", " ", 1)
		narrow := np + " is such that it is not the case that (" + positive + ")"
		wide := "it is not the case that (" + np + " is such that " + positive + ")"
		if strings.Index(s, " not ") < q[0] {
			return wide, narrow
		}
		return narrow, wide
	}
	// v48.4 (design review l4 claude/104, 012): a quantified subject followed by adverbs ("Every student rarely sleeps")
	// binds its own noun; the adverbs stay inside the body: "Every student is such that that student rarely sleeps".
	if q := looseQuantifier.FindStringIndex(s); q != nil && q[0] == 0 {
		np := s[q[0]:q[1]]
		rest := strings.TrimSpace(looseClean(s[q[1]:]))
		// v48.5 (audit, writer domain-scientific-01): only an adverb right after the noun; a restrictor ("every
		// sample in which …", "every student who …") belongs to the subject, not the body.
		first := strings.ToLower(strings.Fields(rest + " x")[0])
		adverb := strings.HasSuffix(first, "ly") || wordSet("never always often seldom sometimes not rarely usually")[first]
		if _, noun, ok := strings.Cut(np, " "); ok && adverb && !strings.EqualFold(strings.Fields(np)[0], "a") && !strings.EqualFold(strings.Fields(np)[0], "an") {
			return np + " is such that that " + noun + " " + rest, looseClean(s) + " (read another way: the adverb or negation over the whole claim)"
		}
	}
	subject, pred := looseSubject(s)
	positive := strings.Replace(pred, " not ", " ", 1)
	if positive != pred {
		return subject + " is such that it is not the case that that individual " + positive, "it is not the case that (" + subject + " is such that that individual " + positive + ")"
	}
	return subject + " is such that that individual " + pred, looseClean(s) + " (read another way: the negation over the whole claim)"
}

var looseQuantifier = regexp.MustCompile(`(?i)\b(every|each|all|some|a|an|no)\s+[^\s,()]+`)

func looseQuantifierOrderReading(s string) (string, string) {
	qs := looseQuantifier.FindAllStringIndex(s, -1)
	if len(qs) >= 2 {
		a, b := qs[0], qs[1]
		// Quantifiers in different top-level conjuncts have no relative order to choose; keep the text verbatim
		// so a conjunct repeated on another line reads the same (v48.1 inconsistent-reading family bug).
		for _, sep := range []string{" and ", " or "} {
			if i := strings.Index(strings.ToLower(s), sep); i >= 0 && a[1] <= i && b[0] >= i+len(sep) {
				return loosePair(s, "each conjunct keeps its own quantifier", "one quantifier scopes over the coordination")
			}
		}
		body :=s[:a[0]] + "that first individual" + s[a[1]:b[0]] + "that second individual" + s[b[1]:]
		x, y := s[a[0]:a[1]], s[b[0]:b[1]]
		return x + " is such that " + y + " is such that (" + body + ")", y + " is such that " + x + " is such that (" + body + ")"
	}
	c := looseClean(s)
	return c + " (the first quantifier takes wide scope)", c + " (the second quantifier takes wide scope)"
}
func looseNegativeCoordinationReading(s string) (string, string) {
	for _, sep := range []string{" and ", " or "} {
		if a, b, ok := looseCut(s, sep); ok {
			prefix := "it is not the case that "
			// v48.3 measurement (writer neon/long-realistic-12): when the first conjunct carries no negation of its
			// own, the reading must not invent one ("(it is not the case that X's total is nine) and …"); keep the
			// line as written.
			if !strings.HasPrefix(strings.ToLower(a), prefix) && !strings.Contains(" "+a+" ", " not ") {
				return looseClean(s), looseClean(s) + " (read another way: the negation over the whole coordination)"
			}
			if strings.HasPrefix(strings.ToLower(a), prefix) {
				a = a[len(prefix):]
			} else {
				a = strings.Replace(a, " not ", " ", 1)
			}
			return "(it is not the case that " + a + ")" + sep + "(" + b + ")", "it is not the case that (" + a + sep + b + ")"
		}
	}
	return looseQuantifierNegationReading(s)
}
func looseNegativeIndefiniteReading(s string) (string, string) {
	if loc := looseQuantifier.FindStringIndex(s); loc != nil {
		np := s[loc[0]:loc[1]]
		// The quantifier match is determiner + one word; when that word is a modifier ("an ethically neutral
		// proposition", fvb B63) the NP is cut in the middle, so keep the clause as written.
		if f := strings.Fields(np); len(f) == 2 && (strings.HasSuffix(strings.ToLower(f[1]), "ly") || lexicon.IsAdjective(strings.ToLower(f[1])) ||
			strings.HasSuffix(f[1], "'s") || strings.HasSuffix(f[1], "’s")) { // possessive head ("an individual's attitudes", fvb B84)
			return looseClean(s), looseClean(s) + " (read another way: the indefinite taking scope outside the negation)"
		}
		body := s[:loc[0]] + "that individual" + s[loc[1]:]
		// v48.3 measurement (corpus rules-1ec944a82d): with no "not" to remove (the negation is a "no" quantifier), the
		// wide reading would stack a second negation; keep the clause as written.
		if !strings.Contains(" "+body+" ", " not ") {
			return looseClean(s), looseClean(s) + " (read another way: the indefinite taking scope outside the negation)"
		}
		positive := strings.Replace(body, " not ", " ", 1)
		return "it is not the case that (" + np + " is such that " + positive + ")", np + " is such that (" + body + ")"
	}
	return looseQuantifierNegationReading(s)
}
func looseNegativeAdjunctReading(s string) (string, string) {
	head, tail := looseTailParts(s)
	if tail == "" {
		if i := strings.LastIndex(s, " "); i >= 0 && ambAdvs[strings.ToLower(s[i+1:])] {
			head, tail = s[:i], s[i+1:]
		}
	}
	// v48.3 measurement: the wide-negation reading must remove the clause's own negation, or it reverses the claim
	// ("it is not the case that (X has no percept …)", corpus maps-cd0ec0c242; "… is not especially encouraging" after
	// the tail split, foom F11-A9). With no negation in the head, keep the clause verbatim in the gloss form.
	if tail != "" {
		var positive string
		switch {
		case strings.Contains(head, " not "):
			positive = strings.Replace(head, " not ", " ", 1)
		case strings.Contains(" "+head+" ", " no "):
			positive = strings.TrimSpace(strings.Replace(" "+head+" ", " no ", " any ", 1))
		}
		if positive != "" {
			return "it is not the case that (" + positive + " " + tail + ")", "(" + positive + "), but it is not the case that (" + positive + " " + tail + ")"
		}
	}
	// v48.5 (audit quality, F11-A9, writer long-realistic-07): no template words; describe the scope on the user's clause.
	c := looseClean(s)
	return c + " (the negation covers the whole action)", c + " (the negation covers only the adjunct)"
}
func looseDescriptionReading(s string) (string, string) {
	prefix := "it is not the case that "
	wide := strings.HasPrefix(strings.ToLower(s), prefix)
	if wide {
		s = s[len(prefix):]
	}
	subject, pred := looseSubject(s)
	pred = strings.Replace(pred, " not ", " ", 1)
	narrowReading := subject + " exists and is such that it is not the case that that individual " + pred
	wideReading := "it is not the case that (" + subject + " " + pred + ")"
	if wide {
		return wideReading, narrowReading
	}
	return narrowReading, wideReading
}
func looseGenericReading(s string) (string, string) {
	subject, pred := looseSubject(s)
	return subject + " in general " + pred, "some " + subject + " " + pred
}
func looseIndefiniteReading(s string) (string, string) {
	subject, pred := looseSubject(s)
	return subject + " (one fixed individual throughout) is such that that individual " + pred, subject + " (a typical member of the kind) is such that that individual " + pred
}

var looseNumber = regexp.MustCompile(`(?i)\b(?:[0-9]+|zero|one|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve|thirteen|fourteen|fifteen|sixteen|seventeen|eighteen|nineteen|twenty|thirty|forty|fifty|sixty|seventy|eighty|ninety|hundred|thousand|million|billion|dozen)\b`)

func looseCountReading(s string) (string, string) {
	if loc := looseNumber.FindStringIndex(s); loc != nil {
		return s[:loc[0]] + "at least " + s[loc[0]:], s[:loc[0]] + "exactly " + s[loc[0]:]
	}
	c := looseClean(s)
	return c + " (at least the stated number)", c + " (exactly the stated number)"
}
func looseModalReading(s string) (string, string) {
	// Opaque modal slots support a uniform literal sense. State that convention
	// explicitly; do not pretend the certificate inferred a modal operator.
	for _, loc := range ambTokenRE.FindAllStringIndex(s, -1) {
		word := strings.ToLower(s[loc[0]:loc[1]])
		subject, predicate := strings.TrimSpace(s[:loc[0]]), strings.TrimSpace(s[loc[1]:])
		var literal, other string
		switch word {
		case "may":
			literal, other = "is permitted to ", "it is possible for "
		case "must":
			literal, other = "is required to ", "it is necessarily the case for "
		case "can":
			literal, other = "is able to ", "it is permitted for "
		case "cannot", "can't":
			literal, other = "is unable to ", "it is not permitted for "
		default:
			continue
		}
		return subject + " " + literal + predicate + " (uniform literal sense of '" + s[loc[0]:loc[1]] + "')", other + subject + " to " + predicate
	}
	return loosePair(s, "one fixed modal sense throughout:", "a different modal sense:")
}

var looseFuture = regexp.MustCompile(`(?i)\b(will|would|shall)\b|['’](ll|d)\b`)

func looseFutureReading(s string) (string, string) {
	alternative := looseFuture.ReplaceAllStringFunc(s, func(word string) string {
		if strings.HasPrefix(word, "'") || strings.HasPrefix(word, "’") {
			return " presumably"
		}
		return "presumably"
	})
	alternative = strings.ReplaceAll(alternative, "presumably be ", "is presumably ")
	return "'will'/'would'/'shall' as a plain future fact: " + s, "presumptive future: " + alternative
}
func looseOpenerReading(s string) (string, string) {
	frame, clause := "", ""
	if i := strings.Index(s, ","); i >= 0 {
		frame, clause = s[:i], strings.TrimSpace(s[i+1:])
	} else {
		for _, loc := range ambTokenRE.FindAllStringIndex(s, -1) {
			word := strings.ToLower(s[loc[0]:loc[1]])
			if loc[0] > 0 && (word == "the" || word == "every" || word == "some") {
				frame, clause = strings.TrimSpace(s[:loc[0]]), s[loc[0]:]
				break
			}
		}
	}
	if frame != "" && clause != "" {
		for _, sep := range []string{" and ", " or "} {
			if a, b, ok := looseCut(clause, sep); ok {
				return "(" + frame + " " + a + ")" + sep + "(" + b + ")", frame + ", (" + a + sep + b + ")"
			}
		}
		subject, predicate := looseSubject(clause)
		return "(" + frame + " " + subject + ") is such that that subject " + predicate, frame + ", (" + clause + ")"
	}
	for _, sep := range []string{" and ", " or "} {
		if a, b, ok := looseCut(s, sep); ok {
			return "(" + a + ")" + sep + "(" + b + ")", "the opening frame applies to both (" + a + ")" + sep + "(" + b + ")"
		}
	}
	return loosePair(s, "the opening words are part of the literal clause:", "the opening words frame the whole claim:")
}
func loosePostposedReading(s string) (string, string) {
	if a, b, ok := looseCut(s, " if "); ok {
		return "if (" + b + "), then (" + a + ")", "(" + a + ") if (" + b + ") (the if-clause modifies only the final predicate)"
	}
	return looseOpenerReading(s)
}
func looseUnlessReading(s string) (string, string) {
	if a, b, ok := looseCut(s, " unless "); ok {
		return "either (" + a + ") or (" + b + ") (one fixed referent throughout)", "either (" + a + ") or (" + b + ") (the anaphor changes referent)"
	}
	return looseReferentReading(s)
}
func looseElidedReading(s string) (string, string) {
	if a, b, ok := looseCut(s, " or "); ok {
		subject, pred := looseSubject(a)
		verb, _, _ := strings.Cut(pred, " ")
		subject = strings.TrimPrefix(subject, "Either ")
		return a + " or (" + subject + " " + verb + " " + b + ")", a + " or (" + subject + " " + b + ")"
	}
	return looseGroupingReading(s)
}
func looseRelativeReading(s string) (string, string) {
	// v48.5 (design review quality, ai-safety F11-A9): "whose"/"whom" are relative markers too; the nearest noun is the one
	// after the LAST " of " before the marker; with no "of" phrase, describe the attachment on the user's own clause.
	for _, marker := range []string{" who ", " whose ", " whom ", " which ", " that "} {
		if head, body, ok := looseCut(s, marker); ok {
			if i := strings.LastIndex(strings.ToLower(head), " of "); i >= 0 {
				outer, inner := head[:i], head[i+len(" of "):]
				return outer + " of (" + inner + marker + body + ")", "(" + outer + " of " + inner + ")" + marker + body
			}
		}
	}
	c := looseClean(s)
	return c + " (the relative clause modifies the nearest noun)", c + " (the relative clause modifies an earlier noun)"
}
func looseReferentReading(s string) (string, string) {
	return loosePair(s, "one fixed referent for each pronoun or possessive throughout:", "a different referent at another occurrence:")
}

// Keep the original statement at a warning's step; conditional guards may
// instead be triggered by a cited clause. Never use catalog example sentences.
func looseWarningSource(w GateWarning, steps map[int]NumberedArgumentStep) string {
	step := steps[w.Step]
	// A warning placed on a veridical frame line (scope.clause_start path) is rendered from that line.
	if w.Line != 0 && w.Line != w.Step {
		if s, ok := steps[w.Line]; ok && looseVeridicalFrameAdmitted([]string{s.Statement}) {
			return looseClean(s.Statement)
		}
	}
	candidates := []string{step.Statement}
	for _, id := range step.Citations {
		candidates = append(candidates, steps[id].Statement)
	}
	for _, span := range step.Ranges {
		for id := span[0]; id <= span[1]; id++ {
			candidates = append(candidates, steps[id].Statement)
		}
	}
	if loosePostCertFutureOnly[w.Rule] {
		for _, s := range candidates {
			if looseFuture.MatchString(s) {
				if _, consequent, ok := looseCut(s, ", then "); ok && looseFuture.MatchString(consequent) {
					s = consequent
				}
				return looseClean(s)
			}
		}
	}
	if w.Rule == "cond.coordination_grouping" {
		for _, s := range candidates {
			if strings.Contains(s, " and ") || strings.Contains(s, " or ") {
				return looseClean(s)
			}
		}
	}
	return looseClean(step.Statement)
}
var looseFrameOpeners = []string{"if", "when", "whenever", "unless", "provided", "because", "although", "though",
	"since", "while", "whereas", "once", "after", "before", "until", "as"}

// looseSubordinateFrame splits "If A, then C" / "Because A, C" into the frame and its two clauses. The amb.*
// families describe a choice INSIDE one clause; rendering them over the whole line treats the antecedent as a
// top-level coordination and garbles the reading (v48.1 design review: family bug, not a ruling).
func looseSubordinateFrame(s string) (opener, first, sep, second string, ok bool) {
	lower := strings.ToLower(s)
	for _, w := range looseFrameOpeners {
		if !strings.HasPrefix(lower, w+" ") {
			continue
		}
		body := s[len(w)+1:]
		for _, cut := range []string{", then ", ", "} {
			if i := strings.Index(strings.ToLower(body), cut); i > 0 {
				return s[:len(w)], body[:i], cut, body[i+len(cut):], true
			}
		}
		return "", "", "", "", false
	}
	return "", "", "", "", false
}

// looseRenderInClause renders an amb.* reading on the clause of a subordinate frame that holds the coordination
// (the antecedent first), keeping the frame verbatim around it.
func looseRenderInClause(render looseReadingRenderer, source, rule string) (string, string) {
	both := rule == "amb.modal-flavour"
	// A negation family applies only to a clause that has a negation of its own (fvb F19: "the action is negated" was
	// printed over a non-negated antecedent).
	negOK := func(x string) bool {
		if !strings.HasPrefix(rule, "amb.negative") {
			return true
		}
		l := " " + strings.ToLower(x) + " "
		return strings.Contains(l, " not ") || strings.Contains(l, " no ") || strings.Contains(l, "n't ") || strings.Contains(l, " never ")
	}
	opener, first, sep, second, ok := looseSubordinateFrame(source)
	if !ok {
		return render(source)
	}
	coord := func(s string) bool { return strings.Contains(s, " and ") || strings.Contains(s, " or ") }
	// The clause reading is parenthesized so its own punctuation ("subject: each of them …") stays inside the frame.
	if !coord(first) && !coord(second) {
		// v48.3: with no coordination, render inside whichever clause the renderer changes, so a PP/attachment reading
		// of a conditional never crosses its if…then boundary (inv-51f8 foom F01-A20, caught by the round-trip check).
		if strings.HasPrefix(strings.ToLower(opener), "if") {
			r1, a1 := render(first)
			r2, a2 := render(second)
			// A clause is "changed" only when its certified reading differs; a verbatim fallback that adds just an
			// alternative note does not apply the family to that clause (writer codex/domain-scientific-01).
			c1 := r1 != looseClean(first) && negOK(first)
			c2 := r2 != looseClean(second) && negOK(second)
			// Both clauses carry the family (two modals, amb.modal-flavour only): render both, so each clause reads the
			// way its own line does. Other renderers "change" clauses the family does not apply to ("the lamp is lit").
			switch {
			case both && c1 && c2:
				return opener + " (" + r1 + ")" + sep + "(" + r2 + ")", opener + " (" + a1 + ")" + sep + "(" + a2 + ")"
			case c1:
				return opener + " (" + r1 + ")" + sep + second, opener + " (" + a1 + ")" + sep + second
			case c2:
				return opener + " " + first + sep + "(" + r2 + ")", opener + " " + first + sep + "(" + a2 + ")"
			}
		}
		return render(source)
	}
	if coord(first) {
		r, a := render(first)
		return opener + " (" + r + ")" + sep + second, opener + " (" + a + ")" + sep + second
	}
	r, a := render(second)
	return opener + " " + first + sep + "(" + r + ")", opener + " " + first + sep + "(" + a + ")"
}

func populateLooseReadings(warnings []GateWarning, steps map[int]NumberedArgumentStep, certificates []EntailmentGateStepReport) {
	for i := range warnings {
		w := &warnings[i]
		source := looseWarningSource(*w, steps)
		if strings.HasPrefix(w.Rule, "amb.") || looseHasCatalogSentence(w.Hint) {
			w.Hint = looseClauseHint(source)
		}
		if render := looseReadingRenderers[w.Rule]; render != nil {
			if strings.HasPrefix(w.Rule, "amb.") {
				w.Reading, w.Alternative = looseRenderInClause(render, source, w.Rule)
			} else {
				w.Reading, w.Alternative = render(source)
			}
			if w.Rule == "scope.mixed_andor" || w.Rule == "amb.connective-grouping" || w.Rule == "syntax" {
				for _, c := range certificates {
					if !looseCertificateUses(c, w.Step) {
						continue
					}
					// Match the actual quoted operand in the proof, rather than
					// imposing precedence on the user's ungrouped sentence.
					if looseGroupingEvidence(w.Alternative, c.Paraphrase) && !looseGroupingEvidence(w.Reading, c.Paraphrase) {
						w.Reading, w.Alternative = w.Alternative, w.Reading
					}
					if looseGroupingEvidence(w.Reading, c.Paraphrase) {
						break
					}
				}
			}
			continue
		}
		// design review (11/24, v48.1 install gate): the certified reading is the line's own clause, grouped by the
		// certificate's evidence, never the whole-step certificate paraphrase repeated on every line.
		w.Reading = looseClean(source)
		for _, c := range certificates {
			if !c.Passed {
				continue
			}
			uses := c.Step == w.Step
			for _, id := range c.Citations {
				uses = uses || id == w.Step
			}
			for _, span := range c.Ranges {
				uses = uses || w.Step >= span[0] && w.Step <= span[1]
			}
			if uses && c.Paraphrase != "" {
				w.Reading = stepReadingClause(source, c.Paraphrase)
				break
			}
		}
		w.Alternative = looseOtherReading(w.Rule, source)
	}
}

func looseCertificateUses(c EntailmentGateStepReport, step int) bool {
	if !c.Passed {
		return false
	}
	if c.Step == step {
		return true
	}
	for _, id := range c.Citations {
		if id == step {
			return true
		}
	}
	for _, span := range c.Ranges {
		if step >= span[0] && step <= span[1] {
			return true
		}
	}
	return false
}

var looseReadingGroup = regexp.MustCompile(`\(([^()]*)\)`)

func looseGroupingEvidence(reading, certificate string) bool {
	for _, group := range looseReadingGroup.FindAllStringSubmatch(reading, -1) {
		if strings.Contains(strings.ToLower(certificate), strconv.Quote(strings.ToLower(group[1]))) {
			return true
		}
	}
	return false
}
