package validation

import (
	"fmt"
	"strings"
)

const v4792OpaquePropertyHint = "An attitude, modal or naming word blocks substitution: X is believed to be a spy says nothing about co-referring names. Drop the property step."

// Match first, then check the predicates used by that property certificate.
// Inclusions and eigenproperties have no concrete predicate; in particular,
// their structural 'that' must never be sent to transparentContext.
func (p strictRules) v4792OpaquePropertyFailure(c NumberedArgumentStep, steps map[int]NumberedArgumentStep, form string) string {
	if p.literal_identity || !p.term_opaque_property && !p.term_identity_unreviewed_word && !p.identity_extensional_context {
		return ""
	}
	form = strings.TrimSuffix(strings.ToLower(form), " (necessitation)")
	if !v20PropertyForm(form) && !v21PropertyForm(form) && form != "property generalization" {
		return ""
	}
	// Property parsing normalizes case. Recover argument name evidence before
	// reviewing the concrete predicate, so Plato is not an unknown adjective.
	p.slotNames = schematicNameEvidence(steps)
	inputs := []NumberedArgumentStep{c}
	for _, id := range c.Citations {
		inputs = append(inputs, steps[id])
	}
	for _, span := range c.Ranges {
		for id := span[0]; id <= span[1]; id++ {
			inputs = append(inputs, steps[id])
		}
	}
	for _, step := range inputs {
		text, _ := propertyOuterNegation(fitchAssumptionStatement(step))
		for _, prop := range propertyPossessions(text) {
			if why := p.v4793PredicateFailure(prop.right); why != "" {
				return why
			}
			// Restore only the copula, never the bearer or property wrapper.
			// identityOpaqueExtra includes phrases such as "is looking for".
			if safe, _ := transparentContext("is " + prop.right); !safe && p.term_opaque_property && p.hit("term.opaque_property") {
				return fmt.Sprintf("term.opaque_property: predicate %q is opaque. %s", prop.right, v4792OpaquePropertyHint)
			}
			// Use the exact identity-substitution check, including its term
			// occurrence boundary, irrespective of how the inclusion was proved.
			if p.identity_extensional_context && !extensionalIdentityContext(prop.left+" is "+prop.right, prop.left) && p.hit("identity.extensional_context") {
				return "identity.extensional_context: substitution requires a closed extensional copular predicate; state the substituted claim as a premise"
			}
		}
	}
	return ""
}
