package validation

import "strings"

const instanceCaptureWhy = "the substituted term refers to or could be bound by a quantifier in the premise, so the instance would not be an instance of the scheme"
const instanceCaptureHint = "use a term that stands alone (a name or a self-contained description). The guard is deliberately strict: it also refuses any substituted description with a relative clause (who/which/that) or a pronoun; name the thing, or state that instance as its own premise."

// Closed, case-insensitive word guard. Demonstratives are refused even without
// a following noun, since they can themselves be referring pronouns. No
// expletive-it exemption applies to a substituted term. 'Such' also catches
// the explicit 'is such that' scaffold, including nested re-scoping.
func instanceCaptureValue(value string) bool {
	if containsSchematicMarker([]rune(value)) {
		return true
	}
	words := crossStatementWord.FindAllString(strings.ToLower(value), -1)
	for i, word := range words {
		switch word {
		case "that", "this", "those", "these", "such",
			"i", "me", "my", "mine", "myself", "we", "us", "our", "ours", "ourselves",
			"you", "your", "yours", "yourself", "yourselves",
			"he", "him", "his", "himself", "she", "her", "hers", "herself",
			"it", "its", "itself", "they", "them", "their", "theirs", "themself", "themselves",
			"who", "whom", "whose", "which", "what", "whoever", "whomever", "whichever", "whatever",
			"one", "ones", "oneself", "someone", "somebody", "something", "anyone", "anybody", "anything",
			"everyone", "everybody", "everything", "nobody", "nothing", "none", "each", "either", "neither", "both", "other", "others":
			return true
		case "the":
			if i+1 < len(words) && words[i+1] == "same" {
				return true
			}
		}
	}
	return false
}

// A binder introduced inside an explicit scaffold could change its scope.
func instanceCaptureBinder(value string) bool {
	for _, word := range crossStatementWord.FindAllString(strings.ToLower(value), -1) {
		switch word {
		case "every", "all", "some", "any", "no", "each", "either", "neither":
			return true
		}
	}
	return false
}

// Match literal structure without the term-admissibility filters: those filters
// would hide capture behind incidental slot/pronoun refusals. This matcher can
// only refuse; the normal schema still decides admissibility and certification.
func instanceCaptureMatch(template, target []rune, bindings schematicSubstitution, captured, scaffold bool) bool {
	for len(template) > 0 {
		variable, marker := schematicVariableForMarker(template[0])
		if !marker {
			if len(target) == 0 || template[0] != target[0] {
				return false
			}
			template, target = template[1:], target[1:]
			continue
		}
		if bound, exists := bindings[variable]; exists {
			runes := []rune(bound)
			if len(target) < len(runes) || string(target[:len(runes)]) != bound {
				return false
			}
			template, target = template[1:], target[len(runes):]
			continue
		}
		for end := 1; end <= len(target); end++ {
			value := string(target[:end])
			if strings.TrimSpace(value) != value {
				continue
			}
			bindings[variable] = value
			if instanceCaptureMatch(template[1:], target[end:], bindings, captured || instanceCaptureValue(value) || scaffold && instanceCaptureBinder(value), scaffold) {
				delete(bindings, variable)
				return true
			}
			delete(bindings, variable)
		}
		return false
	}
	return len(target) == 0 && captured
}

func instanceCaptureRefusal(c NumberedArgumentStep, steps map[int]NumberedArgumentStep) *EntailmentGateStepReport {
	if len(c.Citations) != 1 || len(c.Ranges) != 0 {
		return nil
	}
	literal := func(s string) string { return strings.TrimSuffix(strings.Join(strings.Fields(s), " "), ".") }
	premise := literal(fitchAssumptionStatement(steps[c.Citations[0]]))
	target := literal(c.Statement)
	if strings.EqualFold(premise, target) {
		return nil // Literal reiteration does not substitute a term.
	}
	template, variables := replaceSchematicAlphabet(premise, true)
	if len(variables) == 0 {
		return nil
	}
	// Preserve the gate's uppercase-variable recognition before case folding.
	target, _ = replaceSchematicAlphabet(target, true)
	if !instanceCaptureMatch([]rune(strings.ToLower(template)), []rune(strings.ToLower(target)), schematicSubstitution{}, false, strings.Contains(strings.ToLower(premise), "is such that")) {
		return nil
	}
	return &EntailmentGateStepReport{
		Step: c.Number, Depth: c.Depth, Citations: c.Citations, Ranges: c.Ranges,
		NearestForm: "schematic instantiation of a premise", Mismatch: "instance.capture: " + instanceCaptureWhy + "; " + instanceCaptureHint,
		Refusal: &StepRefusal{Span: wholeRefusalSpan(c), Rule: "instance.capture", Why: instanceCaptureWhy, Hint: instanceCaptureHint, RuleSource: "instance"},
	}
}
