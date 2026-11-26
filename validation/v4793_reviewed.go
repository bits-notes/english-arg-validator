package validation

import (
	"fmt"
	lex "github.com/bits-notes/english-arg-validator/validation/lexicon"
	"strings"
)

const v4793UnreviewedHint = "There is no certified form for moving this predicate; state the claim about the other term as a premise."

// Closed function-word vocabulary, independent of the content-word lexicon.
const v4793FunctionWordList = `a an the this that these those such every each all some any no both either neither another other
of in on at to for from with without by about as into onto over under above below before after between among through during within beyond near beside behind inside outside across against around along upon since until than
is are was were am be been being do does did have has had having will shall can could may might must should would ought
I me my mine myself you your yours yourself yourselves he him his himself she her hers herself it its itself we us our ours ourselves they them their theirs themselves who whom whose which what where when whether
and or nor but if then not never only exactly just least most more less single once twice`

var v4793FunctionWords = wordSet(strings.ToLower(v4793FunctionWordList))

func (p strictRules) v4793PredicateFailure(predicate string) string {
	if p.term_opaque_property && v4793IntensionalRE.MatchString(predicate) && p.hit("term.opaque_property") {
		return fmt.Sprintf("term.opaque_property: predicate %q is opaque. %s", predicate, v4792OpaquePropertyHint)
	}
	if !p.term_identity_unreviewed_word {
		return ""
	}
	// A declared compound name is one reviewed term, even though the word
	// tokenizer splits hyphens. Opacity was checked before this replacement.
	if p.vocabulary != nil {
		for _, term := range append(append([]string(nil), p.vocabulary.Names...), p.vocabulary.Places...) {
			predicate, _, _ = replaceTermOccurrences(predicate, term, "it")
		}
	}
	for _, word := range v477Words.FindAllString(strings.ToLower(predicate), -1) {
		w := strings.TrimSuffix(strings.TrimSuffix(word, "'s"), "’s")
		if v4793FunctionWords[w] || v477Numeral(w) || lex.IsSingularNoun(w) || lex.IsPluralMassNoun(w) || lex.IsAdjective(w) || lex.IsVerb(w) || v477PositiveAdverbs[w] || v477OtherAdverbs[w] || frameSentenceAdverbs[w] || v477Manner(w) || p.hasSlotName(w) || p.hasSlotName("cap:"+w) {
			continue
		}
		if v4793ReviewedComparison(w) {
			continue
		}
		if p.hit("term.identity_unreviewed_word") {
			return fmt.Sprintf("term.identity_unreviewed_word: predicate word %q is not reviewed. %s", word, v4793UnreviewedHint)
		}
	}
	return ""
}

// Identify actual co-reference transport, including a schematic certificate
// that happens to prove it. Explicit unrelated schemas are not identity moves.
func (p strictRules) v4793CoreferenceFailure(c NumberedArgumentStep, steps map[int]NumberedArgumentStep, form string) string {
	if p.literal_identity || len(c.Citations) < 2 || !p.term_identity_unreviewed_word && !p.term_opaque_property {
		return ""
	}
	p.slotNames = schematicNameEvidence(steps)
	ps := []NumberedArgumentStep{}
	for _, id := range c.Citations {
		ps = append(ps, steps[id])
	}
	// Preserve earlier positional refusals. No certificate transports a
	// predicate through those positions, so this is diagnostic priority only.
	if p.identitySubstitutionUnsafe(stepStatements(ps), c.Statement) != "" {
		return ""
	}
	for _, identity := range ps {
		pairs := p.round2IdentityPairs(identity.Statement)
		// Description identity is admitted only when the existing route selected
		// description substitution; arbitrary predication is never an identity.
		if strings.Contains(strings.ToLower(form), "description") {
			if subject, tail, ok := descriptionParts(normalizeClause(identity.Statement)); ok && strings.HasPrefix(tail, "is ") {
				pairs = append(pairs, clausePair{left: "the " + subject, right: strings.TrimPrefix(tail, "is ")})
			}
		}
		for _, pair := range pairs {
			invalidSides := explicitIdentity(identity.Statement) && p.identity_constant_sides && (!p.singularOnlyValue(pair.left) || !p.singularOnlyValue(pair.right))
			for _, d := range [][2]string{{pair.left, pair.right}, {pair.right, pair.left}} {
				for _, src := range ps {
					if src.Number == identity.Number {
						continue
					}
					if len(p.round2IdentityPairs(src.Statement)) > 0 && len(p.round2IdentityPairs(c.Statement)) > 0 {
						continue // Identity chains carry terms, not predicates.
					}
					text := normalizeClausePreservingCase(src.Statement)
					// FOL/schematic alternatives can replace only some of the
					// occurrences. Compare the two contexts after erasing both
					// co-referring terms, rather than demanding an all-occurrence
					// substitution from the readable identity matcher.
					left, n, ok := replaceTermOccurrences(text, d[0], "zzidentityterm")
					left, _, okLeft := replaceTermOccurrences(left, d[1], "zzidentityterm")
					right, m, okRight := replaceTermOccurrences(normalizeClausePreservingCase(c.Statement), d[1], "zzidentityterm")
					right, _, okRest := replaceTermOccurrences(right, d[0], "zzidentityterm")
					if !ok || !okLeft || !okRight || !okRest || n == 0 || m == 0 || p.equalClauses(text, c.Statement) || !p.equalClauses(left, right) {
						continue
					}
					predicate := strings.ReplaceAll(left, "zzidentityterm", "")
					if invalidSides {
						p.hit("identity.constant_sides")
						// Keep the earlier term-shape diagnostic even when a new
						// shared tag also blocks the same literal substitution.
						return "identity.constant_sides: identity sides must be names or singular definites; name the thing, or use 'the dog'; alternatively, state the substituted claim as a premise"
					}
					if why := p.v4793PredicateFailure(predicate); why != "" {
						return why
					}
				}
			}
		}
	}
	return ""
}
