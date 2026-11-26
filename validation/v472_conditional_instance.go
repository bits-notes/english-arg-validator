package validation

import "strings"

// Match the entire premise literally: comparisonClause intentionally permits
// rewrites that are not part of this schema (wrappers, grouping and elision).
// The existing unifier checks each occurrence's slot, while the final singular
// check excludes clause/predicate substitutions and legacy slot exemptions.
func (policy strictRules) matchSchematicPremiseInstantiation(ps []NumberedArgumentStep, c NumberedArgumentStep) schemaMatchOutcome {
	if len(ps) != 1 || len(c.Ranges) != 0 {
		return schemaMatchOutcome{}
	}
	literal := func(s string) string {
		return strings.TrimSuffix(strings.Join(strings.Fields(s), " "), ".")
	}
	premise, target := literal(ps[0].Statement), literal(c.Statement)

	// Only schematic markers can change. In particular, a real quantified object
	// stays literal: this cannot instantiate it or bypass relation.object_extensional.
	template, variables := replaceSchematicAlphabet(premise, true)
	_, remaining := replaceSchematicAlphabet(target, true)
	if len(variables) == 0 || len(remaining) != 0 {
		return schemaMatchOutcome{}
	}
	out := schemaMatchOutcome{traction: true, mismatch: "premise instance must replace every variable with one admissible singular term and preserve all literal structure"}
	bindings := policy.unifySchematicRunes([]rune(strings.ToLower(template)), []rune(strings.ToLower(target)), 0, 0, schematicSubstitution{})
	for _, binding := range bindings {
		ok := true
		for variable := range variables {
			value := binding[variable]
			if !policy.singularOnlyValue(value) || policy.crossStatementBindingRefused(value) {
				ok = false
				break
			}
		}
		if ok {
			if out, refused := policy.universalAgreementRefusal(ps[0].Statement); refused {
				return out
			}
			return schemaMatchOutcome{matched: true, traction: true, reading: readingSubstitution(binding) + "The conclusion is the premise instance."}
		}
	}
	return out
}
