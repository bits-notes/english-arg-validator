package validation

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/bits-notes/english-arg-validator/validation/lexicon"
)

const sealMultiClauseRule = "seal.multi_clause"
const sealNoopConjunctRule = "seal.noop_conjunct"

// Includes the v48.6 conditional class and temporal, causal, relative and
// complement markers. These introduce dependent claims, not independent dumps.
var sealSubordinators = map[string]bool{
	"if": true, "unless": true, "when": true, "whenever": true, "provided": true, "providing": true,
	"assuming": true, "supposing": true, "presuming": true, "after": true, "before": true,
	"while": true, "whilst": true, "where": true, "wherever": true, "because": true, "since": true,
	"until": true, "till": true, "once": true, "although": true, "though": true, "whereas": true,
	"as": true, "lest": true, "whether": true, "who": true, "whom": true, "which": true,
	"whose": true, "what": true, "how": true, "why": true, "that": true, "to": true, "by the time": true,
}

var sealSubjectPronouns = wordSet("i you he she it we they")

// Closed grammatical classes, not a content-word blacklist. Verb membership
// comes exclusively from lexicon; these classify auxiliaries and nominal slots.
var sealClauseWords = map[string]string{
	"am": "aux", "is": "aux", "are": "aux", "was": "aux", "were": "aux",
	"be": "aux", "been": "aux", "being": "aux", "has": "aux", "have": "aux", "had": "aux",
	"do": "aux", "does": "aux", "did": "aux", "can": "aux", "could": "aux",
	"may": "aux", "might": "aux", "must": "aux", "shall": "aux", "should": "aux", "will": "aux", "would": "aux",
	"a": "det", "an": "det", "the": "det", "some": "det", "every": "det", "each": "det", "no": "det",
	"many": "det", "few": "det", "several": "det", "all": "det", "both": "det", "any": "det",
	"this": "det", "these": "det", "those": "det",
	"in": "prep", "on": "prep", "at": "prep", "of": "prep", "with": "prep", "by": "prep", "for": "prep", "from": "prep",
	"into": "prep", "onto": "prep", "over": "prep", "under": "prep", "near": "prep", "across": "prep", "along": "prep", "around": "prep",
	"through": "prep", "within": "prep", "without": "prep", "between": "prep", "among": "prep", "behind": "prep", "beside": "prep", "beyond": "prep", "upon": "prep",
	"and": "coord", "or": "coord", "but": "coord", "nor": "coord", "yet": "coord",
	"that": "complement", "to": "infinitive", "not": "adverb", "very": "adverb", "already": "adverb",
}

type sealPayload struct {
	text  string
	quote bool
}

// Walk delimiters once: quotes inside brackets and brackets inside quotes are
// payload, not additional seals. Citations are never predicate payloads.
func sealPayloads(s string) []sealPayload {
	var out []sealPayload
	for i := 0; i < len(s); i++ {
		end := byte(0)
		if s[i] == '[' {
			end = ']'
		}
		if s[i] == '"' {
			end = '"'
		}
		if end == 0 {
			continue
		}
		j := strings.IndexByte(s[i+1:], end)
		if j < 0 {
			break
		}
		p := s[i+1 : i+1+j]
		if end == '"' || !looseCitationPayload.MatchString(p) {
			out = append(out, sealPayload{p, end == '"'})
		}
		i += j + 1
	}
	return out
}

func sealMultiClause(payload string) bool {
	if strings.ContainsAny(payload, ";:?!") || strings.Contains(payload, "--") {
		return true
	}
	for _, dash := range []string{" — ", " – ", " - "} {
		if strings.Contains(payload, dash) {
			return true
		}
	}
	rs := []rune(payload)
	for i, r := range rs {
		if r != '.' {
			continue
		}
		// Dotted abbreviations (e.g., U.S.) and decimals are tokens.
		if i > 0 && i+1 < len(rs) && unicode.IsLetter(rs[i-1]) && unicode.IsLetter(rs[i+1]) {
			continue
		}
		if i+1 < len(rs) && (unicode.IsLower(rs[i+1]) || unicode.IsDigit(rs[i+1])) {
			continue
		}
		if i >= 2 && rs[i-2] == '.' && unicode.IsLetter(rs[i-1]) {
			continue
		}
		j := i + 1
		for j < len(rs) && unicode.IsSpace(rs[j]) {
			j++
		}
		if j == len(rs) || j > i+1 && unicode.IsUpper(rs[j]) {
			return true
		}
	}
	rawWords := strings.FieldsFunc(strings.ReplaceAll(payload, ",", " , "), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '\'' && r != ',' })
	words := make([]string, len(rawWords))
	for i, w := range rawWords {
		words[i] = strings.ToLower(w)
	}
	finite := 0
	auxiliary := false
	coordinatedAux := false
	infinitive := false
	nominal := false
	dependent := false
	comma := -1
	for i, w := range words {
		kind := sealClauseWords[w]
		if w == "," {
			comma = i
			// A dependent adjunct ends at its comma. A comma list with a
			// final coordinator shares one claim, including its earlier verbs.
			if dependent {
				dependent = false
			} else {
				for _, later := range words[i+1:] {
					if sealClauseWords[later] == "coord" {
						finite = 0
						break
					}
				}
			}
			auxiliary, nominal = false, false
			continue
		}
		toComplement := false
		if w == "to" && i+1 < len(words) {
			_, toComplement = lexicon.LookupStrictVerbForms(words[i+1])
		}
		thatClause := w == "that" && sealThatClause(words[i+1:])
		if w == "that" && i+1 < len(words) {
			_, relativeVerb := lexicon.StrictVerbInflection(words[i+1], false)
			thatClause = thatClause || relativeVerb || sealClauseWords[words[i+1]] == "aux"
		}
		if sealSubordinators[w] && (w != "that" || thatClause) && (w != "to" || toComplement) {
			dependent = true
		}
		for end := i + 2; end <= len(words) && end <= i+3; end++ {
			if sealSubordinators[strings.Join(words[i:end], " ")] {
				dependent = true
			}
		}
		if dependent {
			continue
		}
		nextFinite := false
		if i+1 < len(words) {
			_, nextFinite = lexicon.StrictVerbInflection(words[i+1], false)
			nextFinite = nextFinite || sealClauseWords[words[i+1]] == "aux"
		}
		if kind == "" && unicode.IsUpper([]rune(rawWords[i])[0]) && (lexicon.IsName(w) || lexicon.IsSingularNoun(w) || nextFinite) {
			auxiliary = false
			infinitive = false
			coordinatedAux = false
			continue
		}
		// A that-complement after a matrix verb or noun owns the remainder. Require
		// a clause (subject followed by a verb), not demonstrative "that book".
		if kind == "complement" && i > 0 && sealThatClause(words[i+1:]) {
			break
		}
		if kind == "complement" {
			kind = "det"
		}
		if kind == "coord" {
			finite = 0
			comma = -1
			coordinatedAux = auxiliary || infinitive
			auxiliary = false
			nominal = false
			continue
		}
		if kind == "det" || ambNums[w] || unicode.IsDigit([]rune(w)[0]) {
			nominal = true
			auxiliary = false
			continue
		}
		if kind == "prep" {
			nominal = true
			auxiliary = false
			continue
		}
		if kind == "adverb" || strictManner[w] || strings.HasSuffix(w, "ly") {
			continue
		}
		if nominal {
			if lexicon.IsAdjective(w) && !(sealNoun(w) && nextFinite) || lexicon.IsStrictParticiple(w) && i+1 < len(words) && sealNoun(words[i+1]) {
				continue
			}
			if sealNoun(w) {
				nominal = false
			}
			continue
		}
		if i > 0 && words[i-1] == "to" {
			if _, ok := lexicon.LookupStrictVerbForms(w); ok {
				auxiliary = kind == "aux"
				infinitive = true
				continue
			}
		}
		if coordinatedAux {
			_, base := lexicon.LookupStrictVerbForms(w)
			if kind != "aux" && (base || lexicon.IsStrictParticiple(w)) {
				auxiliary = true
				continue
			}
			coordinatedAux = false
		}
		if auxiliary && (lexicon.IsStrictParticiple(w) || lexicon.IsStrictVerb(w) || kind == "aux" || strings.HasSuffix(w, "ing")) {
			continue
		}
		_, base := lexicon.LookupStrictVerbForms(w)
		_, inflected := lexicon.StrictVerbInflection(w, false)
		// A noun can also be a past verb ("ground"). Look through manner
		// modifiers to its actual predicate before classifying it as finite.
		if sealNoun(w) && kind == "" {
			j := i + 1
			for j < len(words) && (lexicon.IsAdjective(words[j]) || strictManner[words[j]] || strings.HasSuffix(words[j], "ly")) {
				j++
			}
			if j < len(words) {
				_, following := lexicon.StrictVerbInflection(words[j], false)
				if following || sealClauseWords[words[j]] == "aux" {
					continue
				}
			}
		}
		if kind == "" && i+1 < len(words) && sealNoun(words[i+1]) &&
			(lexicon.IsAdjective(w) || finite == 0 && lexicon.IsSingularNoun(w)) {
			continue // nominal modifier: "gray boulders", "traffic restriction"
		}
		if i+1 < len(words) && sealClauseWords[words[i+1]] == "prep" && sealNoun(w) && kind == "" {
			continue // compound nominal head, e.g. "guard escorts along ..."
		}
		if kind == "" && nextFinite && (lexicon.IsSingularNoun(w) || lexicon.IsMassNoun(w)) {
			continue // subject noun, e.g. "rain will fall"
		}
		// A bare form after the first finite verb needs a clause position;
		// nouns such as "work", "paper", and "pass" are also lexicon verbs.
		if base && finite > 0 {
			base = i > 0 && (sealClauseWords[words[i-1]] == "coord" ||
				lexicon.IsName(words[i-1]) || strictSealPronouns[words[i-1]])
		}
		if base || inflected || kind == "aux" {
			finite++
			// Lexical finite membership alone is not a second independent
			// clause: past forms also modify nouns ("surveys conducted by").
			// Require an overt new subject, either a name/pronoun adjacent
			// to its verb or a comma-set nominal subject. Ambiguous reduced
			// relatives and unmarked complements remain opaque claims.
			subject := i - 1
			for subject >= 0 && (strictManner[words[subject]] || strings.HasSuffix(words[subject], "ly")) {
				subject--
			}
			independent := subject >= 0 && (lexicon.IsName(words[subject]) || sealSubjectPronouns[words[subject]] || unicode.IsUpper([]rune(rawWords[subject])[0]))
			if comma >= 0 && comma+1 < i && sealClauseWords[words[comma+1]] == "det" && subject > comma && sealNoun(words[subject]) {
				independent = true
			}
			if finite > 1 && independent {
				return true
			}
			auxiliary = kind == "aux"
		} else {
			auxiliary = false
			infinitive = false
		}
	}
	return false
}

func sealNoun(w string) bool {
	return lexicon.IsSingularNoun(w) || lexicon.IsMassNoun(w) || lexicon.IsPluralMassNoun(w) ||
		lexicon.IsSingularNoun(strings.TrimSuffix(w, "s")) || lexicon.IsSingularNoun(strings.TrimSuffix(w, "es"))
}

func sealThatClause(words []string) bool {
	for i, w := range words {
		if sealClauseWords[w] == "coord" {
			return false
		}
		if i == 0 {
			continue
		} // an overt subject precedes its predicate
		_, base := lexicon.LookupStrictVerbForms(w)
		_, finite := lexicon.StrictVerbInflection(w, false)
		if sealClauseWords[w] == "aux" || finite || base && !lexicon.IsSingularNoun(w) && !lexicon.IsAdjective(w) {
			return true
		}
	}
	return false
}

// This pass can only refuse, never create a certificate or alter a legacy
// result. Premise refusals get their own step. Loose may already refuse a
// quoted conjunct under its clause-start restriction; retain the more specific
// unused-content diagnostic at the introducing step in that case.
func tightenSeals(arg NumberedArgument, report *EntailmentGateReport, result *Result) {
	forms := map[int]string{}
	for _, r := range report.Steps {
		forms[r.Step] = r.Form
		if r.Form == "" && r.NearestForm == "conjunction elimination" {
			forms[r.Step] = r.NearestForm
		}
	}
	for _, st := range arg.Steps {
		rule, payload := "", ""
		for _, p := range sealPayloads(st.Statement) {
			if sealMultiClause(p.text) {
				rule, payload = sealMultiClauseRule, p.text
				break
			}
		}
		if rule == "" {
			for _, q := range sealConjunctQuotes(st.Statement) {
				dropped, used := false, false
				for _, later := range arg.Steps {
					if later.Number <= st.Number {
						continue
					}
					for _, span := range later.Ranges {
						if span[0] <= st.Number && st.Number <= span[1] {
							used = true
						}
					}
					for _, c := range later.Citations {
						if c == st.Number {
							if strings.Contains(forms[later.Number], "conjunction elimination") && !strings.Contains(later.Statement, q) {
								dropped = true
							} else {
								used = true
							}
						}
					}
				}
				if dropped && !used {
					rule, payload = sealNoopConjunctRule, strings.Trim(q, "\"")
					break
				}
			}
		}
		if rule == "" {
			continue
		}
		why := fmt.Sprintf("Seal %q contains multiple clauses.", payload)
		if rule == sealNoopConjunctRule {
			why = fmt.Sprintf("Quoted content %q is never used; its conjunct is only eliminated away.", payload)
		}
		hint := "State each source claim as its own step; seal only an unparseable predicate."
		refusal := &StepRefusal{Rule: rule, RuleSource: "seal", Why: why, Hint: hint, Span: wholeRefusalSpan(st)}
		r := EntailmentGateStepReport{Step: st.Number, Citations: st.Citations, Depth: st.Depth, Refusal: refusal, Mismatch: rule + ": " + why + " " + hint}
		found := false
		for i := range report.Steps {
			if report.Steps[i].Step == st.Number {
				r.NearestForm = report.Steps[i].Form
				report.Steps[i] = r
				found = true
				break
			}
		}
		if !found {
			report.Steps = append(report.Steps, r)
		}
		report.Passed = false
		result.Passed = false
		result.Message = fmt.Sprintf("step %d failed entailment_gate: %s", st.Number, r.Mismatch)
		if result.Details == nil {
			result.Details = map[string]any{}
		}
		result.Details["steps"] = report.Steps
		return
	}
}

func sealConjunctQuotes(s string) []string {
	s = folStrip(s)
	op, left, right, managed, reason := groupingPlan(s)
	if !managed {
		pairs := conjunctionCandidatesPreservingCase(s)
		if len(pairs) == 0 {
			return nil
		}
		left, right, op = pairs[0].left, pairs[0].right, "and"
	}
	if reason != "" || op != "and" {
		return nil
	}
	var out []string
	for _, part := range []string{left, right} {
		part = folStrip(part)
		if len(part) >= 2 && part[0] == '"' && part[len(part)-1] == '"' && strings.Count(part, "\"") == 2 {
			out = append(out, part)
		} else {
			out = append(out, sealConjunctQuotes(part)...)
		}
	}
	return out
}
