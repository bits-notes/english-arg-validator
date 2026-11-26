package validation

import (
	"regexp"
	"strings"

	"github.com/bits-notes/english-arg-validator/validation/lexicon"
)

// v48.4 (design review rulings on writer multiple-independent-01 and the seal bypass audit): condCheck sees
// strictSyntax text, where seal contents are blanked, so a sealed consequent hid its mood or its embedded
// conditional from the strict-if rules. A seal is a closed atom for substitution; it does not change the
// conditional it sits in.
//   - pb: counterfactual-to-material stays refused ("E1 counterfactual stays refused"). A sealed 'would'/'were to'
//     consequent ("If X [P], then X [would Q]") is a counterfactual, not an indicative if.
//   - pb's strict-if ruling keeps modus ponens with a NON-conditional consequent only (MP with a conditional
//     consequent is McGee's counterexample). A sealed consequent containing if/unless/only if/provided/whenever
//     is a conditional consequent.
// Only consequent seals count: a 'would' or 'if' clause in the antecedent of an indicative if is plain detachment.

var strictCounterfactualMarker = regexp.MustCompile(`(?i)\b(?:would|were\s+to|could\s+have|might\s+have)\b|\b(?:would|could|might)'ve\b`)

// v48.6 (design review l6 claude/127, 130, 131, 133, 134, 135): the nested-consequent guard is structural. A consequent seal
// is conditional when it contains a conditional subordinator (the conditional members of the loose list: if, unless,
// when, whenever, provided, providing, assuming, supposing, presuming, in case, in the event, given/granted/granting
// + clause, once + subject), the phrases as/so long as, as soon as, as if, on condition, even if, only if, or a
// conditional inversion ("should Carol stay", "were Carol to stay", "had Carol stayed"). Non-conditional
// subordinators (because, while, where, after, before, since, that, then, comparative as …) do not make a consequent
// conditional.
var strictConditionalMarker = sealConditionalMatcher{}

type sealConditionalMatcher struct{}

func (sealConditionalMatcher) MatchString(s string) bool { return strictSealConditional(s) }

var strictSealSpan = regexp.MustCompile(`\[([^\]]*)\]|"([^"]*)"`)

var sealConditionalWords = wordSet("if unless when whenever provided providing assuming supposing presuming")

var sealConditionalPhrases =[]string{" as long as ", " so long as ", " as soon as ", " as if ", " as though ", " on condition ", " in the event ", " even if ", " only if "}

// v48.7 (design review s7 codexA/057 "[will leave, weather permitting]"): absolute-construction conditionals.
// (a) Structural: comma-, semicolon- or dash-set material inside a consequent seal is a clause-level modifier, which is
// where absolute conditionals live, so such a seal is treated as conditional. (b) The closed absolute-conditional
// class, with or without punctuation.
var sealAbsolutePhrases = []string{" weather permitting ", " god willing ", " time permitting ", " circumstances permitting ",
	" all else equal ", " all else being equal ", " all things equal ", " all things being equal ", " other things equal ",
	" other things being equal ", " ceteris paribus ", " but for ", " with luck ", " failing that ", " failing which ",
	// v48.7 (l7 codexA/029, codexB/046, 028, codexA/059): conditional PPs
	" contingent on ", " contingent upon ", " conditional on ", " conditional upon ", " depending on ", " depending upon ",
	" on the assumption ", " on the supposition ", " on the understanding ", " on the proviso ", " in the absence of ",
	" in the event of ", " in case of ", " subject to ", " pending ", " if need be ", " if necessary ", " if possible "}

// sealClauseComma: a comma that is not between two coordinate adjectives ("a further, nonphysical component" is one
// NP; measurement: writer canonical-explicit-premises-02).
func sealClauseComma(s string) bool {
	for i := strings.Index(s, ","); i >= 0; {
		before := strings.Fields(s[:i])
		after := strings.Fields(s[i+1:])
		adj := func(w string) bool {
			w = strings.ToLower(strings.Trim(w, ".,;"))
			if lexicon.IsAdjective(w) || w == "further" || w == "farther" || lexicon.IsAdjective(strings.TrimSuffix(w, "er")) {
				return true
			}
			for _, p := range sealPrefixes {
				if rest := strings.TrimPrefix(w, p); rest != w && lexicon.IsAdjective(rest) {
					return true
				}
			}
			return false
		}
		if len(before) == 0 || len(after) == 0 || !adj(before[len(before)-1]) || !adj(after[0]) {
			return true
		}
		next := strings.Index(s[i+1:], ",")
		if next < 0 {
			break
		}
		i += 1 + next
	}
	return false
}

func strictSealConditional(s string) bool {
	if sealClauseComma(s) || strings.ContainsAny(s, ";—–") || strings.Contains(s, " - ") || strings.Contains(s, "--") {
		return true
	}
	raw := strings.Fields(strings.NewReplacer(",", " ", ";", " ", ":", " ", ".", " ").Replace(s))
	w := make([]string, len(raw))
	for i, x := range raw {
		w[i] = strings.ToLower(x)
	}
	pad := " " + strings.Join(w, " ") + " "
	for _, p := range append(append([]string{}, sealConditionalPhrases...), sealAbsolutePhrases...) {
		if strings.Contains(pad, p) {
			return true
		}
	}
	for i, x := range w {
		// "barring X", and "absent X" when not a predicate adjective after a copula ("[is absent]").
		if i+1 < len(w) && (x == "barring" || x == "absent" && !(i > 0 && wordSet("is are was were be been being")[w[i-1]])) {
			return true
		}
	}
	for i, x := range w {
		// The CONDITIONAL members of the loose subordinator list (measurement: the full list also caught "while",
		// "the point where", "given the council's choices" in sound writer steps). given/granted/granting count only
		// before a clause (not a determiner or possessive NP); "once" only before a name or pronoun ("[was once a
		// sailor]" is the adverb).
		next := ""
		if i+1 < len(w) {
			next = w[i+1]
		}
		switch {
		case sealConditionalWords[x]:
			return true
		case i > 0 && x == "case" && w[i-1] == "in", i > 1 && x == "event" && w[i-1] == "the" && w[i-2] == "in":
			return true
		case (x == "given" || x == "granted" || x == "granting") && next != "" &&
			!wordSet("the a an his her its their our my your this these those some any every no all each")[next] && !strings.HasSuffix(next, "'s"):
			return true
		case x == "once" && next != "" && (wordSet("he she it they we i you")[next] || raw[i+1][0] >= 'A' && raw[i+1][0] <= 'Z'):
			return true
		}
		// Conditional inversion: should/were/had after the first word, followed by a name, determiner or pronoun.
		if i > 0 && i+1 < len(w) && (x == "should" || x == "were" || x == "had") {
			// The caller may have lowercased the text, so a name is also recognized through the lexicon.
			next := raw[i+1]
			if wordSet("the a an some every each no any this that these those he she it they we i you")[w[i+1]] ||
				next != "" && next[0] >= 'A' && next[0] <= 'Z' || lexicon.IsName(w[i+1]) {
				return true
			}
		}
	}
	return false
}

type sealMarker interface{ MatchString(string) bool }

// strictSealedConsequent reports whether statement has an unsealed "if ..., then ..." conditional with a
// consequent seal that matches marker.
func strictSealedConsequent(statement string, marker sealMarker) bool {
	syntax := strings.ToLower(strictSyntax(statement))
	if !condHas(syntax) {
		return false
	}
	at := strings.LastIndex(syntax, " then ")
	if at < 0 {
		return false
	}
	for _, m := range strictSealSpan.FindAllStringSubmatch(statement[at:], -1) {
		if marker.MatchString(m[1] + " " + m[2]) {
			return true
		}
	}
	return false
}

// strictSealedConditionalStep reports which ruling step s violates by detaching from, or rewriting, a cited
// conditional whose sealed consequent is counterfactual ("counterfactual") or conditional ("nested"); "" if none.
// Verbatim transport (the conditional carried into or out of a conjunction, or repeated) stays allowed, as in
// condCheck's v19OpaqueStep exemption.
// v48.7: a third kind, "unreviewed" (design review allowlist (A)): a detached sealed consequent with a token off the
// reviewed allowlist (v487_seal_allowlist.go); declared holds the argument's declared words.
type sealUnreviewedMatcher struct{ declared map[string]bool }

func (m sealUnreviewedMatcher) MatchString(s string) bool { return sealUnreviewedToken(s, m.declared) != "" }

func strictSealedConditionalStep(s NumberedArgumentStep, steps map[int]NumberedArgumentStep, form string, declared ...map[string]bool) string {
	var decl map[string]bool
	if len(declared) > 0 {
		decl = declared[0]
	}
	base := strings.TrimPrefix(strings.TrimSuffix(form, " (necessitation)"), "FOL ")
	// The certificate has already matched the parts; lowercasing only lets a sentence-initial "If" match an
	// embedded "if".
	// v48.6: detection runs on the case-preserved text (a conditional inversion "should Carol stay" is recognized by
	// the capitalized name); only the transport comparison is lowercased.
	keep := func(t string) string { return strings.Trim(strings.TrimSpace(t), ".()") }
	trim := func(t string) string { return strings.ToLower(keep(t)) }
	conclusion := trim(s.Statement)
	for _, kind := range []string{"counterfactual", "nested", "unreviewed"} {
		var marker sealMarker = strictCounterfactualMarker
		if kind == "nested" {
			marker = strictConditionalMarker
		} else if kind == "unreviewed" {
			marker = sealUnreviewedMatcher{decl}
		} else if strings.HasPrefix(base, "counterfactual") {
			continue
		}
		for _, id := range s.Citations {
			p := trim(steps[id].Statement)
			if !strictSealedConsequent(keep(steps[id].Statement), marker) {
				continue
			}
			if strings.Contains(strings.ToLower(s.Statement), p) || strings.Contains(p, conclusion) && strictSealedConsequent(keep(s.Statement), marker) {
				continue
			}
			return kind
		}
	}
	return ""
}
