package validation

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// v48.5 (design review ruling on the chief's bracket proposal): loose gets strict's SEAL semantics exactly. A [bracket]
// that is not a step citation is a sealed predicate atom: never parsed inside, reusable verbatim only, no identity,
// UI or EG into it, and the strict closed-seal rules apply (no pronoun, reflexive, schematic letter, closed-class
// anaphor or binder noun inside). "Quotes" were already sealed statements in loose.
//
// Implementation: each distinct payload (exact bytes: case and spacing are significant, as in strict) is replaced by
// one opaque predicate "is qxseal<k>" before the loose syntax and gate run, and mapped back in every output string.
// An opaque token has no internal structure, so no rule can substitute into, instantiate into or generalize into it.

const looseSealRule = "loose.sealed_substitution"

var looseCitationPayload = regexp.MustCompile(`^\s*\d+(?:\s*[,–-]\s*\d+)*\s*$`)

type looseSeals struct {
	tokens map[string]string // token -> "[payload]"
	order  []string
}

func looseSealToken(i int) string {
	const letters = "abcdefghijklmnopqrtuvwxyz" // no "s": a token never looks plural
	return "qxseal" + string(letters[i/len(letters)%len(letters)]) + string(letters[i%len(letters)])
}

// looseMaskSeals returns the masked text, the seal map, and a refusal when a seal is not a closed atom.
func looseMaskSeals(text string) (string, *looseSeals, *Result) {
	seals := &looseSeals{tokens: map[string]string{}}
	byPayload := map[string]string{}
	var out strings.Builder
	lines := strings.Split(text, "\n")
	for li, line := range lines {
		if li > 0 {
			out.WriteByte('\n')
		}
		inQuote := false
		for i := 0; i < len(line); i++ {
			c := line[i]
			if c == '"' {
				inQuote = !inQuote
			}
			if c != '[' || inQuote {
				out.WriteByte(c)
				continue
			}
			end := strings.IndexByte(line[i+1:], ']')
			if end < 0 {
				out.WriteString(line[i:])
				break
			}
			payload := line[i+1 : i+1+end]
			if looseCitationPayload.MatchString(payload) {
				out.WriteString(line[i : i+end+2])
				i += end + 1
				continue
			}
			if r := looseSealClosed(line, i, payload, li+1); r != nil {
				return "", nil, r
			}
			tok, ok := byPayload[payload]
			if !ok {
				tok = looseSealToken(len(seals.order))
				byPayload[payload] = tok
				seals.tokens[tok] = "[" + payload + "]"
				seals.order = append(seals.order, tok)
			}
			out.WriteString("is " + tok)
			i += end + 1
		}
	}
	if len(seals.order) == 0 {
		return text, nil, nil
	}
	return out.String(), seals, nil
}

func looseSealRefusal(line int, why string) *Result {
	msg := fmt.Sprintf("line %d: %s", line, why)
	return &Result{Passed: false, Message: looseSealRule + ": " + msg, Details: map[string]any{"refusal": StepRefusal{Rule: looseSealRule, RuleSource: "loose", Why: msg,
		Hint: "A seal is a closed atom: name the referent inside it, or keep the bound word outside it: every student is such that that student likes that student"}}}
}

// looseSealClosed applies the strict closed-seal rules to one payload at byte offset at of line.
func looseSealClosed(line string, at int, payload string, lineNo int) *Result {
	if strings.TrimSpace(payload) == "" || strings.ContainsAny(payload, "[\"“”") {
		return looseSealRefusal(lineNo, "empty or nested seals are not supported")
	}
	before := strings.Fields(strings.ToLower(line[:at]))
	if len(before) == 0 || wordSet("is are was were be been being a an the some every each no all any not")[before[len(before)-1]] {
		return looseSealRefusal(lineNo, "a [seal] is a whole predicate after its subject: Alice [has an entry pass]")
	}
	for _, raw := range strings.Fields(payload) {
		word := strings.Trim(raw, ".,;:!?'’\"()")
		if strictSealPronouns[strings.ToLower(word)] || len(word) == 1 && strings.Contains("XYZW", word) {
			return looseSealRefusal(lineNo, "“"+word+"” inside the seal refers outside it")
		}
	}
	payloadPad := " " + strings.Join(strings.Fields(strings.ToLower(payload)), " ") + " "
	if w := strictSealApostropheToken(payload); w != "" {
		return looseSealRefusal(lineNo, "“"+w+"” inside the seal is a contracted or clipped form that can refer outside it")
	}
	if w := strictSealAnaphor(payload, strictGrammar{}); w != "" {
		return looseSealRefusal(lineNo, "“"+w+"” inside the seal refers outside it")
	}
	// v48.7 allowlist (B): under a quantified or schematic subject the seal holds only reviewed tokens. Declarations are
	// not visible here (the masking runs before parsing), so a capitalized name or a lexicon word is required.
	quantified := false
	for _, w := range before {
		if wordSet("every each all any some no")[w] {
			quantified = true
		}
	}
	if subj := strings.Fields(line[:at]); len(subj) > 0 && len(subj[len(subj)-1]) == 1 && strings.Contains("XYZW", subj[len(subj)-1]) {
		quantified = true
	}
	if quantified {
		if w := sealUnreviewedToken(payload, nil); w != "" {
			return looseSealRefusal(lineNo, "“"+w+"” is not a reviewed word; a seal under a quantified or schematic subject may contain only lexicon words, names, numerals and function words")
		}
	}
	// Binder nouns: any noun after a quantifier, or after "that", earlier on the line (outside seals).
	for i, w := range before {
		if i+1 < len(before) && wordSet("every each all any some no that")[w] {
			noun := strings.Trim(before[i+1], ".,;:()")
			if noun != "" && (strictGrammar{}).noun(noun) && strictSealHasNoun(payloadPad, noun) {
				return looseSealRefusal(lineNo, "“"+noun+"” inside the seal could be the bound "+noun)
			}
		}
	}
	return nil
}

// looseSealedConditionals applies the v48.4 sealed-consequent rulings (pb: counterfactual-to-material stays refused;
// MP only with a non-conditional consequent) to loose steps: masking hides "would"/"if" inside a consequent seal from
// loose's own conditional guards, exactly as strictSyntax hid them from strict's (writer multiple-independent-01).
func (ls *looseSeals) looseSealedConditionals(masked string, opts EntailmentGateOptions, report *EntailmentGateReport, result *Result) {
	if ls == nil {
		return
	}
	arg, _ := ParseNumberedArgument(masked, gateParseOptions(opts))
	declared := map[string]bool{}
	if d := arg.Declarations; d != nil {
		declared = declaredWords(Vocabulary{Names: d.Names, Nouns: d.Nouns, Adjectives: d.Adjectives, Places: d.Places, Verbs: d.Verbs, Adverbs: d.Adverbs})
	}
	steps := map[int]NumberedArgumentStep{}
	for _, st := range arg.Steps {
		st.Statement = ls.unmask(st.Statement)
		steps[st.Number] = st
	}
	changed := false
	for i := range report.Steps {
		s := &report.Steps[i]
		if !s.Passed {
			continue
		}
		kind := strictSealedConditionalStep(steps[s.Step], steps, s.Form, declared)
		if kind == "" {
			continue
		}
		rule, why := "cond.counterfactual_to_material", "A sealed 'would'/'were to' consequent is a counterfactual; detaching it as a material conditional is refused."
		if kind == "unreviewed" {
			rule, why = "loose.sealed_consequent", "A detached consequent seal may contain only reviewed words (lexicon, declared, names, numerals, function words): an unreviewed word can hide a condition."
		}
		if kind == "nested" {
			rule, why = condID(s.Form),"A sealed consequent containing a subordinator (if, when, unless, in case, assuming, …) or a conditional inversion (should/were/had + subject) is a conditional consequent; modus ponens is supported only with a non-conditional consequent."
		}
		s.Passed = false
		s.NearestForm = s.Form
		s.Mismatch = rule + ": " + why
		s.Refusal = &StepRefusal{Rule: rule, RuleSource: "conditional", Why: why,
			Hint: "Write the consequent in the indicative, or keep the conditional verbatim.", Span: wholeRefusalSpan(steps[s.Step])}
		changed = true
	}
	if !changed {
		return
	}
	report.Passed = false
	result.Passed = false
	for _, s := range report.Steps {
		if !s.Passed {
			result.Message = fmt.Sprintf("step %d failed entailment_gate: %s", s.Step, s.Mismatch)
			break
		}
	}
	if result.Details != nil {
		if _, ok := result.Details["steps"]; ok {
			result.Details["steps"] = report.Steps
		}
	}
}

// unmask replaces every token in s with its "[payload]".
func (ls *looseSeals) unmask(s string) string {
	if ls == nil {
		return s
	}
	for _, tok := range ls.order {
		s = strings.ReplaceAll(s, "is "+tok, ls.tokens[tok])
		s = strings.ReplaceAll(s, tok, ls.tokens[tok])
	}
	return s
}

// unmaskGate maps tokens back in a loose gate report (typed struct: a JSON round trip is lossless) and in the
// result's message and steps. Other Details values keep their Go types (the CLI type-asserts them).
func (ls *looseSeals) unmaskGate(report *EntailmentGateReport, result *Result) {
	if ls == nil {
		return
	}
	ls.unmaskValue(report)
	result.Message = ls.unmask(result.Message)
	if result.Details != nil {
		if _, ok := result.Details["steps"]; ok {
			result.Details["steps"] = report.Steps
		}
	}
}

// unmaskValue rewrites every string inside v (through a JSON round trip) and stores the result back into v.
func (ls *looseSeals) unmaskValue(v any) {
	if ls == nil {
		return
	}
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	var tree any
	if json.Unmarshal(b, &tree) != nil {
		return
	}
	b, err = json.Marshal(ls.walk(tree))
	if err != nil {
		return
	}
	_ = json.Unmarshal(b, v)
}

func (ls *looseSeals) walk(x any) any {
	switch t := x.(type) {
	case string:
		return ls.unmask(t)
	case []any:
		for i := range t {
			t[i] = ls.walk(t[i])
		}
	case map[string]any:
		for k := range t {
			t[k] = ls.walk(t[k])
		}
	}
	return x
}
