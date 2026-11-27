package validation

import (
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/text/unicode/norm"
)

type strictLineReport struct {
	Line      int    `json:"line"`
	FOL       string `json:"fol"`
	Canonical string `json:"canonical"`
}

// CheckStrictGate certifies one grammatical reading of every statement before
// applying structured, one-step FOL rules. It does not call the English gate.
func CheckStrictGate(text string, opts EntailmentGateOptions) (EntailmentGateReport, Result) {
	if limit := checkOutputLimit(text); !limit.Passed {
		return EntailmentGateReport{}, limit
	}
	var headerSyntax Result
	text, headerSyntax = stripHedgesHeader(text)
	if !headerSyntax.Passed {
		return EntailmentGateReport{}, headerSyntax
	}
	// v48.5 (design review, s5 codexB/054, 055): the v47.8 code-point allowlist and single-script token rule run before the
	// strict parser too, so seal contents are covered (a Cyrillic "е" or a zero-width space hid "her" from the
	// sealed-pronoun guard). Loose and legacy already run it in checkEntailmentGate.
	if report, result, refused := v478InputRefusal(norm.NFC.String(text)); refused {
		return report, result
	}
	arg, v, syntax := strictNumberedArgument(text, opts)
	if !syntax.Passed {
		return EntailmentGateReport{}, syntax
	}
	report := EntailmentGateReport{Passed: true, Declarations: arg.Declarations, Steps: []EntailmentGateStepReport{}}
	lines := []strictLineReport{}
	result := Result{Passed: true, Message: "every step has a strict grammatical reading and a structured FOL certificate", Details: map[string]any{}}
	finish := func() (EntailmentGateReport, Result) {
		result.Passed = report.Passed
		result.Details["steps"] = report.Steps
		result.Details["lines"] = lines
		return report, withDeclarations(result, arg.Declarations)
	}
	declared := declaredWords(v) // v48.7 seal allowlist (A)
	g := strictGrammar{vocabulary: v, arbitrary: map[string]bool{}, relaxed: opts.StrictPPRelaxed, categories: map[string]string{}}
	g.unknownAdverbs = map[string]bool{}
	for i, group := range append(v.groups(), v.Adverbs) {
		for _, entry := range group {
			word, alias, explicit := strings.Cut(strings.ToLower(entry), ":")
			words := []string{word}
			if i == 5 && explicit {
				words = append(words, alias)
			}
			for _, word := range words {
				if e := g.use(word, []string{"name", "noun", "adjective", "plural noun", "place", "verb", "adverb"}[i]); e != nil {
					report.Passed = false
					se := e.(*strictError)
					return report, withDeclarations(Result{Passed: false, Message: e.Error(), Details: map[string]any{"refusal": StepRefusal{Rule: se.rule, RuleSource: "strict", Hint: se.hint}}}, arg.Declarations)
				}
			}
		}
	}
	parsed := map[string]*folFormula{}
	steps := map[int]NumberedArgumentStep{}
	for _, s := range arg.Steps {
		steps[s.Number] = s
		if s.Kind == numberedArgumentStepArbitrary {
			m := arbitraryFOLPattern.FindStringSubmatch(s.Statement)
			if m == nil {
				r, e := strictFail("parse", "Let w be arbitrary")
				_ = r
				report.Passed = false
				report.Steps = append(report.Steps, strictRefused(s, e))
				result.Message = e.Error()
				return finish()
			}
			name := strings.ToLower(m[1])
			g.arbitrary[name] = true
			f := &folFormula{op: "equal", terms: []string{name, name}}
			canonical := (strictRules{}).renderFOL(f)
			lines = append(lines, strictLineReport{s.Number, canonical, canonical})
			continue
		}
		g.conclusion = s.Kind == numberedArgumentStepConclusion
		r, e := g.parse(s.Statement)
		if e == nil {
			e = strictOpaqueShape(r.f)
		}
		// design review (r14/r15 rulings): a name before a nominal head ("every Hamlet student", "a Hamlet ghost") is a
		// fiction/work frame, unsupported in both modes. Reuse the legacy detector on unsealed text; sealing is the
		// sanctioned way to state it verbatim.
		if e == nil && !strings.ContainsAny(s.Statement, "[\"") && allStrictRules().v4797PrenominalFrame(s.Statement) {
			e = &strictError{"strict.frame_pp", "A name before a noun can introduce a work or setting frame (e.g. 'Hamlet student'): seal the predicate, e.g. Alice [is a Hamlet student]."}
		}
		if e != nil {
			report.Passed = false
			report.Steps = append(report.Steps, strictRefused(s, e))
			result.Message = e.Error()
			return finish()
		}
		parsed[s.Statement] = r.f
		lines = append(lines, strictLineReport{s.Number, (strictRules{}).renderFOL(r.f), r.canonical})
	}
	parser := func(s string) (*folFormula, error) {
		f := parsed[s]
		if f == nil {
			return nil, fmt.Errorf("uncertified statement")
		}
		return f, nil
	}
	certificates := map[int]EntailmentGateStepReport{}
	conditionalSteps := map[int]NumberedArgumentStep{}
	for id, step := range steps {
		step.Statement = strictSyntax(step.Statement)
		conditionalSteps[id] = step
	}
	for _, s := range arg.Steps {
		if s.Kind != numberedArgumentStepConclusion {
			continue
		}
		r := (strictRules{}).gateFOLWithParser(s, steps, parser, strictFOLRule)
		if r.Passed {
			var premises []*folFormula
			for _, id := range s.Citations {
				premises = append(premises, parsed[steps[id].Statement])
			}
			if e := strictOpaqueInference(r.Form, premises, parsed[s.Statement]); e != nil {
				r = strictRefused(s, e)
			}
		}
		// v48.3 (design review s3 item 16: claude/051–053, 055, 092, 093): moving negation across a definite or possessive
		// description ("it is not the case that (the N is P)" ⊢ "the N is not P", or the converse) is refused in
		// strict; only names permit it. The FOL constant hides the scope, so compare the surface forms.
		// v48.3 (design review l3 items 2, 11): identity does not substitute into a mention position in strict either.
		if r.Passed && strings.Contains(strings.ToLower(r.Form), "identity") {
			var terms, texts []string
			for _, id := range s.Citations {
				if m := looseIdentityPremise.FindStringSubmatch(steps[id].Statement); m != nil {
					terms = append(terms, m[1], m[2])
				} else {
					texts = append(texts, steps[id].Statement)
				}
			}
			texts = append(texts, s.Statement)
			if len(terms) > 0 && identityMentionPosition(strings.Join(texts, " . "), terms...) {
				r = strictRefused(s, &strictError{"strict.sealed_substitution", "The name is mentioned there, not used; identity does not substitute into a mention position. State the claim about the other name as its own premise."})
			}
		}
		if r.Passed {
			for _, id := range s.Citations {
				if strictDescriptionNegationShift(steps[id].Statement, s.Statement) {
					r = strictRefused(s, &strictError{"scope.description_negation", "Wide negation need not assert that a description denotes; keep the wide form, or name the individual (Alice is not a teacher)."})
					break
				}
			}
		}
		if r.Passed {
			switch strictSealedConditionalStep(s, steps, r.Form, declared) {
			case "counterfactual":
				why := "Positive counterfactual polarity licenses material disjunction, not indicative-if coercion."
				hint := "A sealed 'would' clause under 'if' is still a counterfactual; a seal does not make it indicative. Drop 'would' if the claim is indicative, or state the conclusion with 'would' as a premise."
				r = strictRefused(s, &strictError{"cond.counterfactual_to_material", why + " " + hint})
				r.Refusal.RuleSource = "conditional"
			case "nested":
				why := "Conditional antecedents and consequents are outside the supported ordinary-if fragment."
				hint := "A sealed consequent that contains a conditional word (if, unless, when, in case, assuming, …), an inversion or a comma-set phrase is still a conditional consequent; modus ponens detaches only a non-conditional consequent. State the detached conditional as its own supported premise."
				r = strictRefused(s, &strictError{condID(r.Form), why + " " + hint})
				r.Refusal.RuleSource = "conditional"
			case "unreviewed":
				why := "A detached consequent seal may contain only reviewed words (lexicon, declared, names, numerals, function words): an unreviewed word can hide a condition."
				hint := "State the condition explicitly in the conditional, declare the word, or move the seal out of the consequent."
				r = strictRefused(s, &strictError{"strict.sealed_consequent", why + " " + hint})
				r.Refusal.RuleSource = "conditional"
			}
		}
		if r.Passed {
			if rule, why, hint := condCheck(conditionalSteps[s.Number], conditionalSteps, certificates, r.Form); rule != "" {
				r.Passed = false
				r.Refusal = &StepRefusal{Span: wholeRefusalSpan(s), Rule: rule, Why: why, Hint: hint, RuleSource: "conditional"}
				r.NearestForm, r.Mismatch = rule, why
			}
		}
		certificates[s.Number] = r
		if !r.Passed {
			report.Passed = false
			result.Message = "one or more strict steps have no one-step FOL certificate"
		}
		report.Steps = append(report.Steps, r)
	}
	tightenSeals(arg, &report, &result)
	return finish()
}
func strictRefused(s NumberedArgumentStep, e error) EntailmentGateStepReport {
	se, ok := e.(*strictError)
	if !ok {
		se = &strictError{"strict.parse", "Bob is happy; Bob [predicate]; or \"TEXT\""}
	}
	if strings.HasPrefix(se.hint, "Bob is happy;") || strings.Contains(se.hint, "[predicate]") {
		se = &strictError{se.rule, "State the intended claim as a premise: " + s.Statement}
	}
	refusal := &StepRefusal{Span: wholeRefusalSpan(s), Rule: se.rule, RuleSource: "strict", Hint: se.hint, Why: e.Error()}
	return EntailmentGateStepReport{Step: s.Number, Depth: s.Depth, Citations: s.Citations, Ranges: s.Ranges, NearestForm: se.rule, Mismatch: e.Error(), Refusal: refusal}
}

// The shared numbered parser owns numbering, citations, scope and discharge.
// Its English statement scanner treats [] as citations and punctuation in quotes
// as syntax. Hide only valid line bodies while it checks the unchanged skeleton;
// restore verbatim bodies before grammar parsing. Invalid line syntax is never
// repaired by this adapter.
func strictNumberedArgument(text string, opts EntailmentGateOptions) (NumberedArgument, Vocabulary, Result) {
	options := numberedArgumentOptions{AllowSingleFencedBlock: opts.AllowSingleFencedBlock, AllowBlankLines: opts.AllowBlankLines}
	text, r := unwrapOptionalFence(strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")), options)
	if !r.Passed {
		return NumberedArgument{}, Vocabulary{}, r
	}
	body, v, d, r := strictDeclarations(text, opts.Declarations)
	if !r.Passed {
		return NumberedArgument{}, v, r
	}
	// Soundness vetoes (design review 11/24): strict keeps the legacy declaration vetoes (closed, quantity, collective,
	// numeral, quantifier, plural/mass-as-singular, name/plural and name/noun collisions). Without them, declared
	// "dozen", "cattle", "police", "Someone" reopen the r2–r5 holes. Multiword strict nouns are checked part by part
	// by strictDeclarations; legacy validates the single-token entries against the body.
	if lr := strictLegacyDeclarationVetoes(body, v); !lr.Passed {
		return NumberedArgument{}, v, lr
	}
	originals := map[int]string{}
	originalLines := map[int]string{}
	ls := strings.Split(body, "\n")
	for i, line := range ls {
		stripped := line
		prefix := ""
		for strings.HasPrefix(stripped, "| ") {
			prefix += "| "
			stripped = stripped[2:]
		}
		m := conclusionLinePattern.FindStringSubmatch(stripped)
		conclusion := m != nil
		if !conclusion {
			m = premiseLinePattern.FindStringSubmatch(stripped)
		}
		if m == nil {
			continue
		}
		number, _ := strconv.Atoi(m[1])
		statement := m[2]
		placeholder := "Alice is happy"
		if conclusion {
			_, statement = stripConclusionMarker(statement)
		} else {
			if marker, _ := stripConclusionMarker(statement); marker != "" {
				continue
			}
			if strings.HasPrefix(statement, "Suppose ") {
				placeholder = "Suppose " + placeholder
				statement = strings.TrimPrefix(statement, "Suppose ")
			}
			if arbitraryFOLPattern.MatchString(statement) {
				placeholder = statement
			}
		}
		if strings.TrimSpace(statement) == "" {
			continue
		}
		originals[number] = strings.TrimSpace(statement)
		originalLines[number] = line
		ls[i] = prefix + m[1] + ". " + placeholder + "."
		if conclusion {
			ls[i] += " [" + m[3] + "]"
		}
	}
	arg, r := ParseNumberedArgument(strings.Join(ls, "\n"), options)
	if !r.Passed {
		return arg, v, withDeclarations(r, d)
	}
	for i := range arg.Steps {
		arg.Steps[i].Statement = originals[arg.Steps[i].Number]
		arg.Steps[i].Line = originalLines[arg.Steps[i].Number]
	}
	arg.Declarations = d
	return arg, v, withDeclarations(r, d)
}

// These are bounded structural schemas missing from the original folRule's
// small catalog, not English recognition or proof search. All operands are
// already-certified formulas; UI+MP is the categorical instantiation schema.
func strictFOLRule(ps []*folFormula, c *folFormula) string {
	if form := (strictRules{}).folRule(ps, c); form != "" {
		return form
	}
	if len(ps) != 2 {
		return ""
	}
	for i := 0; i < 2; i++ {
		p, q := ps[i], ps[1-i]
		if p.op == "implies" && q.op == "not" && c.op == "not" && folSame(p.children[1], q.children[0]) && folSame(p.children[0], c.children[0]) {
			return "modus tollens"
		}
		if p.op == "or" && q.op == "not" {
			for j := 0; j < 2; j++ {
				if folSame(p.children[j], q.children[0]) && folSame(p.children[1-j], c) {
					return "disjunctive syllogism"
				}
			}
		}
		if p.op == "every" && p.children[0].op == "implies" {
			body := p.children[0]
			for _, name := range folNames(q) {
				if folSame(folSub(body.children[0], p.symbol, name), q) && folSame(folSub(body.children[1], p.symbol, name), c) {
					return "universal instantiation and modus ponens"
				}
			}
			if q.op == "every" && q.children[0].op == "implies" && c.op == "every" && c.children[0].op == "implies" {
				pb := folSub(body, p.symbol, "$strict")
				qb := folSub(q.children[0], q.symbol, "$strict")
				cb := folSub(c.children[0], c.symbol, "$strict")
				if folSame(pb.children[1], qb.children[0]) && folSame(pb.children[0], cb.children[0]) && folSame(qb.children[1], cb.children[1]) {
					return "universal syllogism"
				}
			}
		}
		if c.op == "some" && folInstance(c, fol("and", p, q)) != "" {
			return "conjunction and existential introduction"
		}
	}
	return ""
}
