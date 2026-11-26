package validation

import (
	"github.com/bits-notes/english-arg-validator/validation/lexicon"
	"strings"
)

const universalAgreementHint = "An every/each subject takes the singular verb (Every student walks the dog) or a past form (Every student walked the dog)."

// Inspect only the head of the controlled every/each N predicate. Never scan
// its object for a verb, infer morphology from suffixes, or treat a modal or
// do-support auxiliary as a lexical agreement error.
func singularUniversalAgreementError(statement string) bool {
	words := strings.Fields(normalizeClause(statement))
	if len(words) < 3 || (words[0] != "every" && words[0] != "each") {
		return false
	}
	verb := words[2]
	switch verb {
	case "can", "must", "will", "may", "should", "would", "could", "might", "shall", "do", "does", "did":
		return false
	}
	forms, ok := lexicon.LookupVerbForms(verb)
	return ok && forms.Base == verb && forms.Singular != verb && forms.Past != verb
}

func (policy strictRules) universalAgreementRefusal(statement string) (schemaMatchOutcome, bool) {
	if policy.term_inflection_verbatim && policy.v477PluralSubject(statement) && policy.hit("term.inflection_verbatim") {
		return schemaMatchOutcome{refusal: true, traction: true, mismatch: "term.inflection_verbatim: " + pluralUniversalHint}, true
	}
	if policy.term_inflection_verbatim && singularUniversalAgreementError(statement) && policy.hit("term.inflection_verbatim") {
		return schemaMatchOutcome{refusal: true, traction: true, mismatch: "term.inflection_verbatim: " + universalAgreementHint}, true
	}
	return schemaMatchOutcome{}, false
}
