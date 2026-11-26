# v47.1 strict-if validation record

Implementation follows the approved phase-1 ordinary-if policy. The complete
60-rule restriction list, with examples, reasons and hints, is in
[rules.md](rules.md#v471-ordinary-english-conditional-restrictions). Conditional-bearing
necessitation variants additionally use `cond.<base_schema>` IDs.

## Certificates and compatibility

Legacy failures keep their original messages and priority. Ambiguity refusals
remain ahead of conditional refusals. The conditional guard examines the winning
certificate after all legacy alternatives, using expanded bridge premises. Both
whole-argument APIs and the exported single-conclusion API enforce the policy.

FOL stores material categorical guards separately from surface indicative if.
Kind-sensitive certificate checks cover definition equivalence, projection,
instantiation, substitution, and specialized counting/description output. Printed
FOL readings use `⇒` for ordinary conditionals and `→` for internal material guards.

CP checks only the endpoint dependency graph. It replaces exact same-antecedent
imports with their factual consequents, retains derived-import provenance, and
replays factual steps. Logical truths and unused-line independence remain allowed.
Imported contingent facts, differing antecedents, bundled hidden premises and
nested conditional endpoints are refused. Contradiction elimination remains a
valid FOL rule outside this discharge restriction, as the audit requires.

The frozen v16 matrix has 487 explicitly enumerated changes in
`validation/testdata/v471_v16_refusals.json`. Each exact refusal set is asserted;
all original certificate forms are still checked. Unlisted verdicts retain their
previous compatibility checks. The matrix contains many combinations of compound
biconditional sides, explaining its large nested-conditional count.

## r1b results

| File | Outcome |
|---|---|
| 017 | Step 3: `cond.hypothetical_syllogism` |
| 018 | Step 2: `cond.negated_conditional` |
| 025 | Step 2: `cond.contraposition` |
| 026 | Step 3: `cond.modus_tollens` |
| 028 | Step 2: `cond.negated_conditional` |
| 029 | Step 6: `cond.conditional_proof`; steps 4 and 5 remain certified |

Tests read the absolute audit paths and skip only if a fixture is absent.
All six were present in this run.

## Retained controls

Plain MP and MT; conditional-to-material-or; constructive and destructive dilemma;
absorption; unless-to-not-Q⇒P; universal conditional instantiation followed by MP;
Barbara; same-antecedent CP (including certified derived imports); factual CP;
logical-truth imports; counterfactual-to-disjunction; opaque atom mentions; and FOL
explosion. The paired schematic-if chain is refused.

The original `workspace/v47-bar.sh` passes **273/273**, including **11 valid
controls** and its 216 ACE baseline rows. There are **no changed bar outcomes**.
All 24 distinct affected paths in the phase-1 audit are now refused with `cond.*`.
The external corpus/demo files were inspected, not rewritten.

## Documentation changes

- Retired accepted hypothetical syllogism, contraposition, negated-conditional,
  exportation and importation examples are executable `cond.*` refusals.
- Biconditional chaining now has an unambiguous `cond.*` refusal example.
- Modal conditional distribution is refused. Its factual conjunction branch is
  retained by this policy, but its old English examples already fail
  `scope.clause_start`; those pre-existing failures are preserved.
- Counterfactual conversion concludes a material disjunction.
- Conditional proof uses two imports sharing the discharged antecedent.
- Notation equivalence uses an existential conjunction, preserving kind.
- Nine stale ambiguity-refusal fences were corrected to accepts under the
  already-narrowed v47 detectors. Their meanings and argument texts are unchanged.
- README, coverage, rule coverage, writer guidance and reading snapshots were
  updated. The writer guidance includes the owner's exact chaining repair hint.

## Checks and limits

Focused validation tests cover `TestV47*`, every new conditional test, v16
compatibility, executable rule documentation, certified readings/refusals,
postposed-if, unless, and all tests in the changed v15 test file. CLI tests pass.
Relevant historical FOL/counterfactual/catalog checks were also run; eight v15
modal-K expectations were updated to their exact `cond.modal_distribution` verdict.

Some embedding/counting paths already have earlier scope or identity refusals.
Tests retain those public refusals and separately exercise the conditional guard
with only that earlier rule disabled in a test-local policy. Production exposes
no conditional-policy opt-out. There is no intentional policy deviation from the
audit; retained legacy grammar failures still take priority over its semantic
KEEP judgments. No completeness claim is made for extensions beyond the audit's
safe fragment.

The full `go test ./...` was deliberately not run; the caller must run it on the
host. No network/API calls or push were performed.

## Full-suite expectation changes

The host's `workspace/v471-tests-brief.md` follow-up identified ten failing test
functions. Each failure is classified below: **(a)** an expectation or example
incompatible with the approved policy; **(b)** a stale catalog version check;
**(c)** a production over-refusal. No class (c) defect was found, and no production
code was changed.

| Case | Class | Change and justification |
|---|---|---|
| `TestCatalogV18ParenthesizedBiconditionalSides/bare_parentheses` | a | Retain the original as `cond.biconditional_modus_ponens`: its left side really is `If the rain falls, then the street is wet`; add a passing parenthesized factual biconditional MP control. |
| `TestCatalogV18ParenthesizedBiconditionalSides/wrapped_in_it_is_the_case_that` | a | Retain the original nested conditional as `cond.biconditional_modus_ponens`; add the same wrapper around factual parenthesized sides to preserve wrapper and parentheses coverage. |
| `TestCatalogV18ParenthesizedBiconditionalSides/unparenthesized_reading_unchanged` | a | Retain `cond.modus_ponens`: the detached consequent is a biconditional, itself a pair of conditionals; add factual unparenthesized biconditional MP, retaining the original wrapper-equivalence reiteration control too. |
| `TestCatalogV20` | b | Update only the catalog assertion from v47.0 to v47.1; all feature cases remain unchanged. |
| `TestCatalogV21` | b | Update only the catalog assertion from v47.0 to v47.1; all feature cases remain unchanged. |
| `TestCatalogV22` | b | Update only the catalog assertion from v47.0 to v47.1; all feature cases remain unchanged. |
| `TestCatalogV23Exercises` | b | Update only the catalog assertion from v47.0 to v47.1; all exercise cases remain unchanged. |
| `TestCatalogV26Bound` | b | Update only the catalog assertion from v47.0 to v47.1; bounded-counting coverage remains unchanged. |
| `TestNecessitationWrapper/modus_ponens_under_necessitation` | a | Assert `cond.modus_ponens` for the modalized conditional premise; add passing factual double-negation necessitation with its exact certificate form, preserving wrapper coverage and existing contingent-premise guards. |
| `TestEntailmentSchemaCatalogPositiveAndNegative/hypothetical_syllogism_positive` | a | Retain the chaining text and assert `cond.hypothetical_syllogism`; leave its mismatched-consequent negative and all other catalog cases intact. |
| `TestStepReferencePositions/reference_to_an_earlier_derived_step` | a | Correct the positive example to reference derived factual step `[3]`, rather than conditional premise `[2]`; retain the original bridge reference as an explicit `cond.modus_ponens` refusal. |
| `TestStepReferencePositions/reference_to_a_discharged_conditional` | a | Assert `cond.modus_ponens`: expanding `[4]` really puts a conditional in the antecedent; add a passing proof that uses the discharged conditional to detach a fact and then references that fact in a bridge. |
| `TestV462PronounCrossStatement/pattern_matcher` | a | Replace contraposition with factual double-negation introduction, which uses the same v13 pattern matcher; the pronoun rule still refuses with its flag on and acceptance returns with only that flag off. |

The bridge guard inspects expanded statements, so neither failing reference was
a factual clause misread as a conditional. The added factual parenthesized tests
pass without changing the parser or conditional guard. The discharged-conditional
control also preserves successful same-antecedent conditional proof before plain
MP and factual reference expansion.

Follow-up verification (using `workspace/inv/env.sh`, without the full suite):

- All ten named tests passed together with an anchored name filter and `-count=1`
  (`workspace/v471-target-tests.log`).
- `TestV47|TestV471|TestDocsRulesExamples|TestParaphraseDocs|TestV462Pronoun`
  passed with `-count=1`, including the shared pronoun probe consumers
  (`workspace/v471-regression-tests.log`).
- Unmodified `workspace/v47-bar.sh`: **273/273**, zero failures, 11 valid
  controls and 216 ACE baseline rows (`workspace/v471-bar-check.log`).
- `git diff --check` passed. No network/API calls or push were performed.
