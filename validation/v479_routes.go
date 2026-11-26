package validation

import "strings"

// These rules manipulate whole clauses, not the predicate of a universal.
// All other catalog/bridge routes go through the predicate guard. A new route
// therefore cannot accidentally bypass it by omitting a form-name allowlist.
func v479ConsumesPredicate(form string) bool {
	form = strings.TrimSuffix(strings.ToLower(form), " (necessitation)")
	form = strings.TrimPrefix(form, "fol ")
	switch form {
	case "self-entailment", "reiteration", "conditional proof", "reductio", "proof by cases", "contradiction elimination",
		"modus ponens", "modus tollens", "conjunctive modus ponens",
		"hypothetical syllogism", "biconditional introduction", "biconditional elimination", "biconditional modus ponens",
		"conjunction introduction", "n-ary conjunction introduction", "conjunction elimination", "disjunction introduction",
		"disjunctive syllogism", "double negation", "double negation introduction", "necessity elimination",
		"constructive dilemma", "simple dilemma", "destructive dilemma", "de morgan", "commutation", "exportation",
		"importation", "material implication", "absorption", "biconditional modus tollens", "biconditional chaining",
		"biconditional commutation", "negated conditional", "possibility introduction", "contradiction introduction",
		"modal duality", "modal distribution", "unless elimination", "unless conversion",
		"counterfactual modus ponens", "counterfactual modus tollens", "counterfactual to material",
		"counterfactual consequent conjunction", "counterfactual consequent conjunction elimination",
		"counterfactual consequent disjunction introduction", "counterfactual dilemma", "counterfactual reflexivity":
		return false
	}
	return true
}

func v479ConsumedSteps(arg NumberedArgument, report EntailmentGateReport) map[int]bool {
	used := map[int]bool{}
	for _, checked := range report.Steps {
		if !checked.Passed || !v479ConsumesPredicate(checked.Form) {
			continue
		}
		for _, id := range checked.Citations {
			used[id] = true
		}
		for _, span := range checked.Ranges {
			for _, step := range arg.Steps {
				if step.Number >= span[0] && step.Number <= span[1] {
					used[step.Number] = true
				}
			}
		}
	}
	return used
}

// The only new non-scaffold lexical acceptance is the explicitly approved
// passive by-agent. The bare-predicate parser must accept the entire VP first.
func (p strictRules) v479PassiveAgent(s string) bool {
	w, end, _ := p.v477Subject(s)
	return end > 0 && len(w) > end+3 && v479Copulas[w[end]] && w[end+2] == "by" && p.v479BarePredicate(s)
}
