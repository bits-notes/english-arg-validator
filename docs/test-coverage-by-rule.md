# Test coverage by inference form

Positive is the number of gated steps the validation tests accepted with that form. Negative is the number of gated steps they rejected with that form as `nearest_form`.

Catalog version: `v45.1`.

The historical v45.1 table lists every form at that version; later additions are documented below. At that version, the list matches every form `english-arg-validator --forms` prints (`validation.EntailmentGateForms`), in that order. Regenerate it with the commands below.

## Regenerate

```
ARGCHECK_FORM_COVERAGE=$PWD/tmp/form-coverage.json go test ./validation/...
go run ./tools/formcoverage tmp/form-coverage.json > docs/test-coverage-by-rule.md
```

| Form | Positive | Negative |
| --- | ---: | ---: |
| `schematic conjunctive modus ponens` | 41 | 24 |
| `conjunctive modus ponens` | 111 | 384 |
| `modus ponens` | 381 | 2162 |
| `modus tollens` | 83 | 57 |
| `hypothetical syllogism` | 98 | 13 |
| `biconditional introduction` | 209 | 7 |
| `biconditional elimination` | 362 | 1547 |
| `biconditional modus ponens` | 733 | 1536 |
| `conjunction introduction` | 84 | 67 |
| `n-ary conjunction introduction` | 14 | 0 |
| `conjunction elimination` | 7169 | 1078 |
| `disjunction introduction` | 85 | 1956 |
| `disjunctive syllogism` | 83 | 251 |
| `double negation` | 30 | 48 |
| `self-entailment` | 5788 | 8205 |
| `identity transitivity` | 6 | 5 |
| `universal syllogism` | 4 | 4 |
| `universal negative syllogism` | 5 | 4 |
| `universal negative instantiation` | 11 | 14 |
| `schematic instantiation` | 43 | 17 |
| `non-copular universal instantiation` | 128 | 141 |
| `universal instantiation` | 27 | 16 |
| `existential generalization` | 18 | 0 |
| `existential introduction` | 15 | 13 |
| `existential counterexample` | 7 | 4 |
| `necessity elimination` | 5 | 0 |
| `existential syllogism` | 9 | 3 |
| `existential negative syllogism` | 9 | 1 |
| `schematic existential introduction` | 14 | 0 |
| `identity substitution` | 63 | 34 |
| `constructive dilemma` | 133 | 1721 |
| `simple dilemma` | 181 | 0 |
| `destructive dilemma` | 44 | 0 |
| `contraposition` | 45 | 4 |
| `De Morgan` | 65 | 1 |
| `commutation` | 78 | 38 |
| `exportation` | 40 | 10 |
| `importation` | 40 | 7 |
| `material implication` | 72 | 30 |
| `distribution` | 137 | 1117 |
| `absorption` | 60 | 298 |
| `double negation introduction` | 27 | 0 |
| `biconditional modus tollens` | 471 | 3648 |
| `biconditional chaining` | 284 | 310 |
| `biconditional commutation` | 205 | 51 |
| `negated conditional` | 93 | 11 |
| `identity symmetry` | 4 | 3 |
| `quantifier negation` | 7 | 2 |
| `conversion` | 9 | 2 |
| `universal modus tollens` | 6 | 4 |
| `possibility introduction` | 6 | 0 |
| `contradiction introduction` | 12500 | 0 |
| `identity reflexivity` | 50 | 0 |
| `modal duality` | 47 | 0 |
| `modal distribution` | 53 | 3 |
| `relational universal instantiation` | 3 | 0 |
| `relational existential generalization` | 98 | 0 |
| `relational universal negative instantiation` | 39 | 0 |
| `relational scope conversion` | 221 | 310 |
| `counterfactual modus ponens` | 39 | 0 |
| `counterfactual modus tollens` | 19 | 0 |
| `counterfactual to material` | 39 | 0 |
| `counterfactual consequent conjunction` | 31 | 0 |
| `counterfactual consequent conjunction elimination` | 43 | 0 |
| `counterfactual consequent disjunction introduction` | 41 | 0 |
| `counterfactual dilemma` | 23 | 0 |
| `counterfactual reflexivity` | 21 | 0 |
| `conditional proof` | 642 | 6 |
| `reductio` | 1644 | 0 |
| `proof by cases` | 7 | 2 |
| `universal generalization` | 7 | 46 |
| `existential elimination` | 27 | 48 |
| `relational universal generalization` | 21 | 0 |
| `relational existential elimination` | 10 | 0 |
| `property abstraction` | 150 | 0 |
| `property concretion` | 145 | 0 |
| `property instantiation` | 31 | 0 |
| `property existential` | 30 | 0 |
| `shared property` | 21 | 0 |
| `indiscernibility of identicals` | 21 | 0 |
| `property generalization` | 23 | 11 |
| `property instantiation (arbitrary property)` | 21 | 0 |
| `distinguishing property` | 40 | 0 |
| `distinguishing property nonidentity` | 34 | 0 |
| `distinguishing property non-inclusion` | 30 | 0 |
| `relative clause inference` | 27 | 1 |
| `FOL reiteration` | 622 | 0 |
| `FOL conjunction introduction` | 52 | 0 |
| `FOL conjunction elimination` | 57 | 0 |
| `FOL disjunction introduction` | 51 | 0 |
| `FOL modus ponens` | 206 | 0 |
| `FOL contradiction introduction` | 103 | 0 |
| `FOL contradiction elimination` | 51 | 0 |
| `FOL double negation` | 48 | 0 |
| `FOL double negation introduction` | 1 | 0 |
| `FOL biconditional introduction` | 51 | 0 |
| `FOL biconditional elimination` | 51 | 0 |
| `FOL universal instantiation` | 340 | 0 |
| `FOL existential introduction` | 56 | 0 |
| `FOL identity reflexivity` | 37 | 0 |
| `FOL identity substitution` | 32 | 0 |
| `FOL conditional proof` | 51 | 0 |
| `FOL reductio` | 51 | 0 |
| `FOL universal generalization` | 52 | 0 |
| `FOL existential elimination` | 52 | 0 |
| `FOL proof by cases` | 51 | 0 |
| `notation equivalence` | 5813 | 13 |
| `counting definition` | 73 | 30 |
| `counting introduction` | 1 | 0 |
| `counting elimination` | 1 | 0 |
| `counting contradiction` | 1 | 0 |
| `counting uniqueness` | 8 | 0 |
| `counting subset` | 4 | 0 |
| `description definition` | 8 | 0 |
| `description substitution` | 6 | 0 |
| `description introduction` | 4 | 0 |
| `description elimination` | 3 | 0 |
| `description uniqueness` | 2 | 0 |
| `description negation` | 2 | 0 |
| `unless elimination` | 4 | 1 |
| `unless conversion` | 3 | 0 |

## Summary

0 forms have 0 positive. 67 forms have 0 negative.

## Forms counted outside `--forms`

A name in this list was reported for a gated step and is not printed by `english-arg-validator --forms`. Reported names can differ from catalog names by a suffix such as ` (necessitation)`.

- `Fitch discharge`: positive 0, negative 13810
- `antecedent strengthening`: positive 0, negative 2
- `counterfactual content`: positive 0, negative 125
- `counterfactual rules`: positive 0, negative 357
- `explicit-variable FOL`: positive 0, negative 44
- `material to counterfactual`: positive 0, negative 4
- `modus ponens (necessitation)`: positive 2, negative 0
- `none`: positive 0, negative 480
- `relational grammar`: positive 0, negative 4
- `scope`: positive 0, negative 1
- `simplification of disjunctive antecedents`: positive 0, negative 5
- `strong centering`: positive 0, negative 3
- `universal negative syllogism (necessitation)`: positive 4, negative 0

### v31 modal atom regression

`entailment_gate_v31_test.go` covers indicative modal atoms in modus ponens,
modus tollens, conjunctive modus ponens and schematic instantiation, plus eight representative
real arguments in `testdata/v31/`. Negative controls reject converse,
modal introduction/elimination/substitution and counterfactual might detachment.
System-T controls and the explicit v27 empty-restrictor countermodel pin the
unchanged boundaries. The modus ponens entry in `docs/rules.md` includes
executable accepted/rejected modal examples. Catalog v31 still has 121 forms.

## Catalog v42.1 strictness notes

`TestStrictNotesExamples` covers all thirteen rule IDs, unchanged baseline
verdicts and mismatch text, and certifying fixes. `TestDocsRulesStrictNotes`
keeps the generated [strictness table](rules.md#strictness-notes) synchronized
with the Go catalog.

## v47.0 ambiguity guards

- `amb.quantifier-order`: `TestV47Catalog/quantifier-order`, with example, also-refuses, all inventory rewrites and structured fields.
- `amb.quantifier-negation`: `TestV47Catalog/quantifier-negation`, with example, also-refuses, all inventory rewrites and structured fields.
- `amb.negative-indefinite`: `TestV47Catalog/negative-indefinite`, with example, also-refuses, all inventory rewrites and structured fields.
- `amb.negative-adjunct`: `TestV47Catalog/negative-adjunct`, with example, also-refuses, all inventory rewrites and structured fields.
- `amb.not-because`: `TestV47Catalog/not-because`, with example, also-refuses, all inventory rewrites and structured fields.
- `amb.such-that-disjunction`: `TestV47Catalog/such-that-disjunction`, with example, also-refuses, all inventory rewrites and structured fields.
- `amb.pp-attachment`: `TestV47Catalog/pp-attachment`, with example, also-refuses, all inventory rewrites and structured fields.
- `amb.relative-head`: `TestV47Catalog/relative-head`, with example, also-refuses, all inventory rewrites and structured fields.
- `amb.relative-restriction`: `TestV47Catalog/relative-restriction`, with example, also-refuses, all inventory rewrites and structured fields.
- `amb.relative-coordination`: `TestV47Catalog/relative-coordination`, with example, also-refuses, all inventory rewrites and structured fields.
- `amb.adverb-attachment`: `TestV47Catalog/adverb-attachment`, with example, also-refuses, all inventory rewrites and structured fields.
- `amb.connective-grouping`: `TestV47Catalog/connective-grouping`, with example, also-refuses, all inventory rewrites and structured fields.
- `amb.negative-coordination`: `TestV47Catalog/negative-coordination`, with example, also-refuses, all inventory rewrites and structured fields.
- `amb.collective-plural`: `TestV47Catalog/collective-plural`, with example, also-refuses, all inventory rewrites and structured fields.
- `amb.collective-coordination`: `TestV47Catalog/collective-coordination`, with example, also-refuses, all inventory rewrites and structured fields.
- `amb.indefinite-generic`: `TestV47Catalog/indefinite-generic`, with example, also-refuses, all inventory rewrites and structured fields.
- `amb.bare-plural`: `TestV47Catalog/bare-plural`, with example, also-refuses, all inventory rewrites and structured fields.
- `amb.bare-cardinality`: `TestV47Catalog/bare-cardinality`, with example, also-refuses, all inventory rewrites and structured fields.
- `amb.some-plural`: `TestV47Catalog/some-plural`, with example, also-refuses, all inventory rewrites and structured fields.
- `amb.modal-flavour`: `TestV47Catalog/modal-flavour`, with example, also-refuses, all inventory rewrites and structured fields.
- `amb.comparative-ellipsis`: `TestV47Catalog/comparative-ellipsis`, with example, also-refuses, all inventory rewrites and structured fields.
- `amb.conjunction-modifier`: `TestV47Catalog/conjunction-modifier`, with example, also-refuses, all inventory rewrites and structured fields.

`TestV47NarrowingBoundaries`, `TestV47SingleSiteAndLocalScopeControls`, `TestV47ScopeDoesNotChooseAmbiguousReading`, `TestV47OuterDenialNeedsBoundaryForCompoundOperand`, `TestV47ParenthesesDoNotDecideLexicalForce`, `TestV47RelativeRestrictionExemptionsAreLocal` and `TestV47R1bBoundaries` test scope and allowlisted boundaries. `TestV47EveryStatement` tests unused premises, conclusions, negation and assumptions; `TestV47Attempts` replays the external required r1/r1b attempts (skips absent directories).

Historical inference/schema fixtures use the test-only `checkInferenceGate`
helper. It runs the public gate first and returns every legacy failure unchanged;
only an `amb.*` refusal allows inspection of the underlying inference result.
This preserves the old inference coverage without advertising those sentences as
v47-compatible. The executable documentation still uses the public CLI-equivalent
path; 19 former accept examples are now explicitly marked refused.
`testdata/v47_rewrite_conflicts.json` pins the 14 distinct inventory rewrites that
trigger another required family (15 of 97 rewrite occurrences). All 97 still
pass legacy reuse and clear their own family; 82 pass the public v47 gate.

## v47.1 conditional policy

`v471_conditional_test.go` checks the public gate: six external r1b cases (skip only when absent), retained factual controls, nested MP on both sides, all six wholly refused schemas, CP paradoxes/strengthening, epistemic MT and categorical/indicative notation separation. `v471_v16_refusals.json` pins the 487 changed historical matrix cases by exact rule set; all other v16 verdicts and every historical certificate form remain checked. The v47 ambiguity reuse fixture uses reiteration for conditional statements rather than forbidden nested MP.

Every restricted audit rule is documented in the [v47.1 table](rules.md#v471-ordinary-english-conditional-restrictions); executable documentation covers valid replacements and retired whole schemas. Targeted adversarial tests cover dispatch, encoding, CP provenance and surface aliases. Full `go test ./...` is reserved for the host.

### v47.2 premise instances

`TestV472ConditionalInstance` covers `schematic instantiation of a premise`:
Singer, two variables (including U/V), a declared name, consequent-only variables,
and preserved disjunction, negation and grouping are accepted; partial/mixed bindings,
connective changes, dropped/added conjuncts, swapped sides, added negation,
indefinite/plural/pronoun values, nesting, reordering and regrouping are refused.
`TestV472ConditionalProofContingentLimit` pins `B ⊢ if A then B` to
`cond.conditional_proof`. The schema has 4 accept and 21 reject executable
examples in `docs/rules.md`. `TestV47Attempts` and `TestV471R1b` preserve the
39 ambiguity and 6 strict-if refusal attempts; the baseline bar remains required.

`TestV472PremiseInstance` adds situation frames, atomic premises, schematic
intensional objects and preserved real quantifiers; it refuses partial/mixed
substitution, frame/quantifier/connective changes, two citations and quantified
object smuggling, including a subsequent v38 object-instantiation step.
`TestV472PremiseInstanceSingerWhole` checks the external eight-step Singer
fixture by absolute path (skipping only when absent).
