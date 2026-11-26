package validation

import (
	"fmt"
	"regexp"
	"strings"
)

// Conditional policy is a final certificate check, after ALL legacy dispatch,
// surface retries, and ambiguity checks. Thus a refusal cannot fall through to
// an alternative material reading, and pinned legacy refusals keep priority.
// The expanded argument, not its step-reference abbreviations, is inspected.
type condGateResult struct {
	report EntailmentGateReport
	result Result
}

func ambApplyResult(a NumberedArgument, r EntailmentGateReport, v Result) condGateResult {
	r, v = ambApply(a, r, v)
	return condGateResult{r, v}
}

const condChainHint = "If you mean that every F is H, state it as a quantified claim ('Every F is H'); otherwise give the chained conditional its own premise and support, or restate the argument as modus ponens steps on the actual antecedent."

// One epistemic list for cond.* (design review, r13 ET): the it-frames are epistemic modal frames, as a PHRASE so that
// ordinary "clear"/"plain" adjectives are unaffected. "it is true that P" is equivalent to P and deliberately absent.
var condEpistemic = regexp.MustCompile(`(?i)\b(likely|possible|possibly|seems|might|must|probably|necessarily)\b|\bit (?:is|seems) (?:pretty )?(?:clear|obvious|evident|plain|apparent|certain) that\b`)
var condSyntax = regexp.MustCompile(`(?i)\b(if|unless|whenever)\b|\bwhen\b[^,]*,`)

func condID(form string) string {
	form = strings.TrimSuffix(form, " (necessitation)")
	return "cond." + strings.ReplaceAll(strings.ReplaceAll(strings.ToLower(form), "-", "_"), " ", "_")
}
func condHas(s string) bool   { return condSyntax.MatchString(folSyntax(s)) }
func condPlain(s string) bool { return !condHas(s) }
func condPair(s string) []clausePair {
	s = folStrip(normalizeClause(s))
	if r, ok := allStrictRules().postposedConditional(s); ok {
		s = r
	}
	return conditionalCandidates(normalizeGateConditional(s))
}
func condNested(s string) bool {
	for _, p := range condPair(s) {
		if condHas(p.left) || condHas(p.right) {
			return true
		}
	}
	for _, p := range allStrictRules().unlessCandidates(s) {
		if condHas(p.left) || condHas(p.right) {
			return true
		}
	}
	for _, p := range biconditionalCandidates(s) {
		if condHas(p.left) || condHas(p.right) {
			return true
		}
	}
	return false
}
func condFormulaHas(f *folFormula) bool {
	if f == nil {
		return false
	}
	if (f.op == "implies" && !f.materialGuard) || f.op == "iff" {
		return true
	}
	for _, c := range f.children {
		if condFormulaHas(c) {
			return true
		}
	}
	return false
}

// Kind-sensitive equality is deliberately separate from the historical FOL
// matcher: the latter still produces legacy diagnostics before this guard.
func condKindsSame(a, b *folFormula) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.op != b.op || a.materialGuard != b.materialGuard || len(a.children) != len(b.children) {
		return false
	}
	for i := range a.children {
		if !condKindsSame(a.children[i], b.children[i]) {
			return false
		}
	}
	return true
}

func condApply(arg NumberedArgument, prior condGateResult) (EntailmentGateReport, Result) {
	report, result := prior.report, prior.result
	if !result.Passed {
		// The ambiguity guard has already run after the legacy certificate. Keep
		// its priority, but also explain a conditional restriction on that
		// certificate. Any legacy failure returns unchanged.
		for _, r := range report.Steps {
			if !r.Passed && !postCertificateRefusal(r.Refusal) {
				return report, result
			}
		}
	}
	expanded, _, err := ExpandNumberedArgumentBridges(arg)
	if err != nil {
		return report, result
	}
	steps := map[int]NumberedArgumentStep{}
	certificates := map[int]EntailmentGateStepReport{}
	for _, s := range expanded.Steps {
		steps[s.Number] = s
	}
	for _, r := range report.Steps {
		certificates[r.Step] = r
	}
	original := append([]EntailmentGateStepReport(nil), report.Steps...)
	for _, r := range original {
		if !r.Passed {
			continue
		}
		c := steps[r.Step]
		rule, why, hint := condCheck(c, steps, certificates, r.Form)
		if rule == "" {
			continue
		}
		refusal := &StepRefusal{Span: wholeRefusalSpan(c), Rule: rule, Why: why, AlsoRefuses: []string{"material alternative readings, surface aliases, and necessitation variants of this inference"}, Hint: hint, RuleSource: "conditional"}
		report.Steps = append(report.Steps, EntailmentGateStepReport{Step: c.Number, Depth: c.Depth, Citations: c.Citations, Ranges: c.Ranges, NearestForm: rule, Mismatch: rule + ": " + why, Refusal: refusal})
		report.Passed = false
	}
	if report.Passed {
		return report, result
	}
	result.Passed = false
	for _, r := range report.Steps {
		if !r.Passed {
			result.Message = fmt.Sprintf("step %d failed entailment_gate: %s", r.Step, r.Mismatch)
			break
		}
	}
	if result.Details == nil {
		result.Details = map[string]any{}
	}
	result.Details["steps"] = report.Steps
	result.Details["gated_steps"] = len(report.Steps)
	result.Details["catalog"] = EntailmentGateCatalogVersion
	return report, result
}

// Post-certificate refusal contract. The ambiguity guard (v47_refusal.go) and
// the conditional guard (condCheck, below) run only after every legacy
// inference certificate has passed. Each refusal they append carries one of
// these RuleSource values, whatever its rule namespace (amb.*, cond.*, scope.*,
// term.opaque_property, ...). A NEW post-certificate refusal family must set
// one of them too. Code that tells post-certificate refusals from legacy ones
// keys on postCertificateRefusal, never on rule-name prefixes: the legacy
// inference test helper checkInferenceGate (v47_legacy_test.go) and the
// legacy-failure check before condCheck runs.
var postCertificateRuleSources = map[string]bool{"ambiguity": true, "conditional": true}

// postCertificateRefusal reports whether r came from a post-certificate guard.
func postCertificateRefusal(r *StepRefusal) bool {
	return r != nil && postCertificateRuleSources[r.RuleSource]
}

func condCheck(c NumberedArgumentStep, steps map[int]NumberedArgumentStep, cert map[int]EntailmentGateStepReport, form string) (string, string, string) {
	base := strings.TrimPrefix(strings.TrimSuffix(form, " (necessitation)"), "FOL ")
	if v4798CoordinationCheck(c, steps, base) {
		return "cond.coordination_grouping", "A trailing adjunct or quantified first subject can scope over the coordination. " + v4798GroupingHint, v4798GroupingHint
	}
	texts := []string{c.Statement}
	for _, id := range c.Citations {
		texts = append(texts, steps[id].Statement)
	}
	for _, span := range c.Ranges {
		texts = append(texts, steps[span[0]].Statement, steps[span[1]].Statement)
	}
	has, nested, epistemic := false, false, false
	for _, s := range texts {
		has = has || condHas(s)
		nested = nested || condNested(s)
		epistemic = epistemic || condEpistemic.MatchString(folSyntax(s))
	}
	refuse := func(reason, hint string) (string, string, string) { return condID(form), reason, hint }
	material := "Valid only if 'if' is read as the material conditional; ordinary English 'if' is not."
	plainHint := "Use factual, conditional-free antecedents and consequents; give a nested conditional its own premise and support."

	// Special counting/description rules may recognize an explicit forall-if
	// target as their old internal restrictor even without using folRule.
	if (strings.HasPrefix(base, "counting ") || strings.HasPrefix(base, "description ")) && condHas(c.Statement) {
		inputConditional := false
		for _, id := range c.Citations {
			inputConditional = inputConditional || condHas(steps[id].Statement)
		}
		if !inputConditional {
			id := "cond.counting_definition"
			if strings.HasPrefix(base, "description ") {
				id = "cond.description_definition"
			}
			return id, "A categorical definition supplies a material restrictor, not an ordinary English conditional.", "Keep the counting or description claim in quantified form; support an indicative-if claim independently."
		}
	}
	switch base {
	case "hypothetical syllogism", "biconditional chaining":
		return refuse(material, condChainHint)
	case "contraposition", "negated conditional", "exportation", "importation":
		return refuse(material, "State the required conditional or factual claim as its own premise and support it independently.")
	case "conditional proof":
		if !condReplay(c, steps, cert) {
			return refuse("Conditional proof requires factual endpoints and same-antecedent pointwise replay; imported facts or different antecedents are valid only under a material reading.", "Use only the assumption, logical truths, and certified conditionals with exactly that antecedent; otherwise supply the conditional as a supported premise. The strict-if rule refuses chaining two outer conditionals (hypothetical syllogism) and importing an outer fact ('B, so if A then B'). State the chained conditional as its own premise.")
		}
	case "material implication":
		if condHas(c.Statement) || nested {
			return refuse(material, "Use conditional-to-disjunction only; a disjunction does not establish an ordinary English conditional.")
		}
	case "counterfactual to material":
		if condHas(c.Statement) {
			return refuse("Centering supports an actual-world material disjunction, not an indicative conditional.", "Conclude 'Either not A or B', or support the indicative conditional independently.")
		}
	case "schematic instantiation of a premise", "modus ponens", "conjunctive modus ponens", "schematic conjunctive modus ponens", "schematic instantiation", "biconditional modus ponens", "unless elimination", "constructive dilemma", "simple dilemma", "biconditional introduction", "biconditional elimination", "biconditional commutation":
		if nested {
			for _, text := range texts {
				if biconditionalEmbeddedInConditional(strings.ToLower(text)) {
					plainHint += " The biconditional 'if and only if' inside a conditional antecedent has a grouping ambiguity. Restate the antecedent without the embedded biconditional."
					break
				}
			}
			return refuse("Conditional antecedents and consequents are outside the supported ordinary-if fragment.", plainHint)
		}
	case "absorption":
		if nested {
			return refuse("Absorption requires conditional-free leaves.", plainHint)
		}
		if has {
			for _, s := range texts {
				if len(condPair(s)) == 0 {
					return refuse("Boolean absorption on conditional assertions requires unsupported conditional embedding semantics.", "Use factual Boolean absorption, or same-antecedent conditional absorption with factual leaves.")
				}
			}
		}
	case "modus tollens", "biconditional modus tollens", "universal modus tollens", "destructive dilemma":
		if nested || epistemic {
			return refuse("Material modus tollens does not license epistemic/evidential clauses or nested ordinary conditionals.", "Use factual clauses without likely, possible, seems, might, must, or probably; otherwise support the conclusion independently.")
		}
	case "notation equivalence", "counting definition", "description definition":
		parse := func(text string) []*folFormula {
			if base == "counting definition" {
				f, e := allStrictRules().countParse(text)
				if e == nil {
					return []*folFormula{f}
				}
				return nil
			}
			if base == "description definition" {
				fs, _ := allStrictRules().descriptionParse(text)
				return fs
			}
			fs, _ := allStrictRules().legacyFOLReadings(text)
			return fs
		}
		targets := parse(c.Statement)
		var ps []*folFormula
		for _, id := range c.Citations {
			fs := parse(steps[id].Statement)
			for _, a := range fs {
				for _, b := range targets {
					if folSame(a, b) && !condKindsSame(a, b) {
						return refuse("An internal material quantifier guard is not an ordinary English conditional.", "Keep the quantified surface claim; do not convert its restrictor to 'if ... then'.")
					}
				}
			}
			if len(fs) == 1 {
				ps = append(ps, fs[0])
			}
		}
		if len(targets) == 1 && len(ps) == len(c.Citations) {
			inner := allStrictRules().folRule(ps, targets[0])
			if inner != "" {
				typed := make([]*folFormula, len(ps))
				for i, p := range ps {
					typed[i] = condTypedFormula(p)
				}
				if allStrictRules().folRule(typed, condTypedFormula(targets[0])) == "" {
					return refuse("An inference cannot identify a material quantifier guard with an ordinary conditional.", "Preserve the quantified surface form; do not introduce indicative if through projection, instantiation, or substitution.")
				}
				if id, why, hint := condCheck(c, steps, cert, "FOL "+inner); id != "" {
					return refuse(why, hint)
				}
			}
		}
	case "necessity elimination", "possibility introduction", "modal duality", "modal distribution":
		if has {
			return refuse("Modal distribution for material implication does not supply a semantics for modalized ordinary conditionals.", "Use conditional-free modal rules, or state the modal conditional as its own supported premise.")
		}
	case "disjunction introduction", "disjunctive syllogism", "double negation", "double negation introduction", "De Morgan", "distribution", "contradiction introduction", "reductio", "proof by cases", "existential elimination", "relational existential elimination", "identity substitution", "schematic existential introduction", "existential introduction", "universal generalization":
		if has {
			if base == "disjunctive syllogism" {
				return refuse("Boolean or quantified transformations of conditional commitments require semantics beyond the supported ordinary-if fragment.", "Apply this rule to factual clauses; keep conditional commitments as separate premises. A disjunct containing 'if' or 'only if' cannot be eliminated: an embedded conditional has no plain truth value. Restate the disjunct without the conditional.")
			}
			return refuse("Boolean or quantified transformations of conditional commitments require semantics beyond the supported ordinary-if fragment.", "Apply this rule to factual clauses; keep conditional commitments as separate premises.")
		}
	case "commutation":
		if has && len(disjunctionCandidates(c.Statement)) > 0 {
			return refuse("Disjunction of conditional assertions is outside the supported ordinary-if fragment.", "Keep conditional commitments as a conjunction bundle or separate premises.")
		}
	}
	switch base {
	case "modus tollens", "biconditional modus tollens", "universal modus tollens", "destructive dilemma", "contraposition", "disjunctive syllogism":
		policy := allStrictRules()
		policy.vocabulary = c.vocabulary
		policy.slotNames = schematicNameEvidence(steps)
		for _, text := range texts {
			if !policy.v4797ETPlain(text, 0) {
				if policy.v4797FictionPlaceFrame(text) || policy.v4797PrenominalFrame(text) {
					return refuse("ET requires a plain clause without a fiction/work frame.", v4797FictionHint)
				}
				return refuse("ET requires plain clauses without that-clause embedding, it-frames, or modal/epistemic vocabulary.", "Use plain factual clauses; only the exact frames 'it is true that P' and 'it is the case that P' are transparent. Otherwise support the conclusion independently.")
			}
		}
	}
	if strings.HasSuffix(form, " (necessitation)") && has {
		return refuse("Necessitation of conditional claims requires a separate modal conditional semantics.", "Use conditional-free necessitation or support the modal conditional separately.")
	}
	// v19's positive-polarity coercion must not silently turn a CF into an
	// indicative proposition through a non-CF schema. Exact opaque transport is OK.
	if !strings.HasPrefix(base, "counterfactual") {
		ps := []NumberedArgumentStep{}
		cf := false
		for _, id := range c.Citations {
			p := steps[id]
			ps = append(ps, p)
			v19Visit(p.Statement, true, func(o v19Occurrence) { cf = cf || o.kind != materialConditional })
		}
		if cf && has {
			for _, schema := range allStrictRules().schemas() {
				if schema.name == base && !allStrictRules().v19OpaqueStep(ps, c, schema.match) {
					return "cond.counterfactual_to_material", "Positive counterfactual polarity licenses material disjunction, not indicative-if coercion.", "Keep counterfactual rules separate, or explicitly derive the factual material disjunction. A 'would' consequent is a counterfactual, not an ordinary 'if'. Drop 'would' if the claim is indicative, or state the conclusion with 'would' as a premise."
				}
			}
		}
	}
	return "", "", ""
}

// Replay only the dependency graph of the discharged endpoint. External
// conditionals become their consequents at the fixed antecedent world; local
// detachment becomes reiteration. Every remaining step must have a factual
// certificate. Derived imports retain their own proof and premise provenance.
func condReplay(c NumberedArgumentStep, steps map[int]NumberedArgumentStep, cert map[int]EntailmentGateStepReport) bool {
	if len(c.Ranges) != 1 {
		return false
	}
	span := c.Ranges[0]
	assumption := steps[span[0]].Statement
	endpoint := steps[span[1]].Statement
	if !condPlain(assumption) || !condPlain(endpoint) || normalizeClause(assumption) == "contradiction" {
		return false
	}
	// Impossible antecedents have no agreed conditional-probability convention.
	for _, p := range conjunctionCandidates(assumption) {
		for _, n := range negationCandidates(p.left) {
			if equalClauses(n, p.right) {
				return false
			}
		}
		for _, n := range negationCandidates(p.right) {
			if equalClauses(n, p.left) {
				return false
			}
		}
	}
	policy := allStrictRules()
	sameImport := func(s string) (string, bool) {
		for _, p := range condPair(s) {
			if policy.equalClauses(folStrip(p.left), folStrip(assumption)) && condPlain(p.left) && condPlain(p.right) {
				return p.right, true
			}
		}
		return "", false
	}
	var provenance func(int, map[int]bool, map[int]bool) bool
	provenance = func(id int, local, seen map[int]bool) bool {
		if seen[id] {
			return true
		}
		seen[id] = true
		s, ok := steps[id]
		if !ok {
			return false
		}
		if s.Kind == numberedArgumentStepAssumption {
			return local[id]
		}
		if s.Kind == numberedArgumentStepPremise {
			_, ok := sameImport(s.Statement)
			return ok
		}
		r, ok := cert[id]
		if !ok || !r.Passed {
			return false
		}
		if strings.HasSuffix(r.Form, "identity reflexivity") {
			return true
		}
		for _, rg := range s.Ranges {
			local[rg[0]] = true
		}
		for _, dep := range s.Citations {
			if !provenance(dep, local, seen) {
				return false
			}
		}
		for _, rg := range s.Ranges {
			if !provenance(rg[1], local, seen) {
				return false
			}
		}
		return true
	}
	var theorem func(int, map[int]bool, map[int]bool) bool
	theorem = func(id int, local, seen map[int]bool) bool {
		if seen[id] {
			return true
		}
		seen[id] = true
		s, ok := steps[id]
		if !ok || !condPlain(s.Statement) {
			return false
		}
		if local[id] {
			return s.Kind == numberedArgumentStepAssumption || s.Kind == numberedArgumentStepArbitrary
		}
		r, ok := cert[id]
		if !ok || !r.Passed {
			return false
		}
		if strings.HasSuffix(r.Form, "identity reflexivity") {
			return true
		}
		if s.Kind != numberedArgumentStepConclusion {
			return false
		}
		for _, rg := range s.Ranges {
			local[rg[0]] = true
		}
		for _, dep := range s.Citations {
			if !theorem(dep, local, seen) {
				return false
			}
		}
		for _, rg := range s.Ranges {
			if !theorem(rg[1], local, seen) {
				return false
			}
		}
		return true
	}
	replay := map[int]NumberedArgumentStep{}
	done := map[int]bool{}
	imports := map[int]bool{}
	var visit func(int) bool
	visit = func(id int) bool {
		if done[id] {
			return true
		}
		s, ok := steps[id]
		if !ok {
			return false
		}
		done[id] = true
		if id < span[0] {
			if b, ok := sameImport(s.Statement); ok {
				if s.Kind == numberedArgumentStepConclusion {
					r, exists := cert[id]
					if !exists || !r.Passed {
						return false
					}
					if rule, _, _ := condCheck(s, steps, cert, r.Form); rule != "" {
						return false
					}
					if !provenance(id, map[int]bool{}, map[int]bool{}) {
						return false
					}
				} else if s.Kind != numberedArgumentStepPremise {
					return false
				}
				s.Statement = b
				s.Kind = numberedArgumentStepPremise
				s.Citations = nil
				s.Ranges = nil
				replay[id] = s
				imports[id] = true
				return true
			}
			if theorem(id, map[int]bool{}, map[int]bool{}) {
				replay[id] = s
				return true
			}
			return false
		}
		if id > span[1] || !condPlain(s.Statement) {
			return false
		}
		replay[id] = s
		if s.Kind == numberedArgumentStepAssumption || s.Kind == numberedArgumentStepArbitrary {
			return true
		}
		if s.Kind != numberedArgumentStepConclusion {
			return false
		}
		for _, dep := range s.Citations {
			if !visit(dep) {
				return false
			}
		}
		for _, rg := range s.Ranges {
			if !visit(rg[0]) || !visit(rg[1]) {
				return false
			}
		}
		r, ok := cert[id]
		if !ok || !r.Passed {
			return false
		}
		// At an A-world the imported A=>B supplies B directly. Preserve the
		// dependency edge to that import, including the external proof's budget.
		if strings.Contains(r.Form, "modus ponens") || r.Form == "schematic instantiation" {
			for _, dep := range s.Citations {
				if imports[dep] && policy.equalClauses(replay[dep].Statement, s.Statement) {
					s.Citations = []int{dep}
					replay[id] = s
					break
				}
			}
		}
		return policy.gateConclusionStep(s, replay).Passed
	}
	return visit(span[1])
}

// The legacy engine uses structural material equality to preserve its original
// refusal ordering. Recheck its folRule certificate with guard kinds included
// in equality; this also covers guard conversion hidden in a projection, UI,
// or identity substitution rather than only whole-formula equivalence.
func condTypedFormula(f *folFormula) *folFormula {
	if f == nil {
		return nil
	}
	g := *f
	g.children = nil
	if f.op == "implies" && f.materialGuard {
		g.symbol = "\x00material-restrictor"
	}
	for _, child := range f.children {
		g.children = append(g.children, condTypedFormula(child))
	}
	return &g
}
