package validation

import (
	"github.com/bits-notes/english-arg-validator/validation/lexicon"
	"strings"
)

const verbNumberMessage = "term.verb_number: keep copula or auxiliary number verbatim in matched clauses; changing number can change the proposition"

// Only diagnoses an otherwise identical clause. This folded spelling is never
// used as a matching key or as evidence for an inference.
func verbNumberOnlyDifference(left, right string) bool {
	a, b := strings.Fields(normalizeClause(left)), strings.Fields(normalizeClause(right))
	if len(a) != len(b) {
		return false
	}
	different := false
	for i := range a {
		if a[i] == b[i] {
			continue
		}
		switch a[i] + "/" + b[i] {
		case "is/are", "are/is", "was/were", "were/was", "has/have", "have/has", "does/do", "do/does":
			different = true
		default:
			return false
		}
	}
	return different
}

func (p strictRules) unambiguousNumberHead(value string) bool {
	words := strings.Fields(normalizeClause(value))
	if len(words) == 0 {
		return false
	}
	head := words[len(words)-1]
	if lexicon.IsNumberInvariantNoun(head) {
		return false
	}
	return p.isSingularNoun(head) || p.isPluralMassNoun(head) || p.singularName(words)
}

func (p strictRules) verbNumberRefusal(c NumberedArgumentStep, steps map[int]NumberedArgumentStep) *EntailmentGateStepReport {
	if !p.term_verb_number || len(c.Citations) != 1 || len(c.Ranges) != 0 || !verbNumberOnlyDifference(steps[c.Citations[0]].Statement, c.Statement) {
		return nil
	}
	p.hit("term.verb_number")
	return &EntailmentGateStepReport{Step: c.Number, Depth: c.Depth, Citations: c.Citations, NearestForm: "clause matching", Mismatch: verbNumberMessage}
}
