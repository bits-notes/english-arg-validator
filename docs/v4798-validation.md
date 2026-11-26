# v47.9.8 validation ledger

Base: a04df10 (v47.9.7). All existing test inputs are unchanged. No corpus sweep
or writer-bench run was performed. The 402-row `v4798_fences.json` snapshot
records the actual base verdicts of the historical workspace Markdown fences,
the current brief, and every specified r15 Claude hit; duplicate identical
brief entries are stored once.

## Commit A: sections 1, 3 and 4

VALID → refused, numbered by source fence/hit:

- `v4798-brief.md`: 1, 2 (unparsed epistemic adverbs), 16 (declared copular
  place), 17 (copular world).
- Historical workspace `v4798-b.md`: 1 (unparsed epistemic adverb).
- `r15/claude`: 028, 029, 031, 032, 039, 054, 055, 056, 057 (unparsed
  adverbs or modal `has to`). Other requested 028–045 and 054–057 refusals
  already failed on a04df10 and remain refused.
- Existing `TestV4797Fences/r14/claude/3`: **true → false**, because its
  copular `happy in the world` no longer has a certified physical adjunct.

Baseline discrepancy: r15/claude/050 (`a would-be king`) was **refused** on
actual a04df10, contrary to the brief's statement that 046–053 are VALID
controls. The counterfactual classifier matched the auxiliary `would` inside
the attributive `would-be`. Its token-boundary repair makes 050 VALID to satisfy
the explicit control. This is the sole refused → VALID exception. The other
046–053 controls retain VALID.

The positive grammar retains weather clauses, truth/case wrappers, structural
negation, closed degree modifiers and will; it preserves the historical DS
locative fence `r14/claude/188` while tightening the requested copular cases.
Ordinary particles and change-of-state predicates preserve existing controls
`TestEntailmentGateV16AcceptedCompatibility/case_207` and
`TestEntailmentSchemaCatalogPositiveAndNegative/modus_tollens_positive` without
changing their inputs or expectations.

## Commit B: sections 2 and 5

VALID → refused:

- `v4798-brief.md`: 8, 9, 10 (ungrouped introduction tails), 18 (ungrouped
  negative first quantifier during elimination).
- `r15/claude`: 062, 063, 066, 067, 068, 070, 072, 076, 077, 080, 084, 087,
  107, 108, 109, 115 (ungrouped introduction tails). Other specified hits
  already failed on a04df10 and retain that verdict.

Grouped introductions, grouped negative first quantifiers, ordinary every-first
elimination, and locative DS/conjunction elimination remain accepted. No
pre-existing test expectation changes were needed in B. The refusal uses
`cond.coordination_grouping`, the post-certificate namespace recognized by the
existing historical-inference test helper; the structured and displayed
messages include the parenthesizing hint.

## Commit C: catalog and documentation

No fence verdict changes. Catalog version expectations change from v47.9.7 to
v47.9.8 in:

- `TestCatalogV20`, `TestCatalogV21`, `TestCatalogV22`,
  `TestCatalogV23Exercises`, `TestCatalogV26Bound`, `TestV4721CatalogVersion`.
- CLI `TestArgcheckForms`, `TestArgcheckVersion`, `TestParaphraseCLI`.

The certified-reading golden file only appends three new documentation examples;
all prior readings are unchanged.

## Will cost and writer cost

**Will cost: 0 existing argument verdicts.** An AST/string-fixture audit of
existing validation tests, JSON testdata, historical workspace Markdown fences
and docs/rules.md found eight distinct complete arguments containing `will`
(including the noun `free will`). Seven pass via self-entailment, modus ponens,
or schematic instantiation, and one already fails. None is certified through
an ET route, so refusing future will in ET would change none of them. New
v47.9.8 unit controls deliberately require will and will-not to remain plain.
The audit and its result are in `workspace/v4798-will.go` and
`workspace/v4798-will.log` in this worktree.

Expected writer-style refusals for item 2: conjunction/disjunction introductions
with unparenthesized operand-final temporal PPs (`in the morning`, `on Monday`,
`after the meeting`), locations (`in the garden`, `in Paris`, `on Broadway`),
or adverbials (`yesterday`, `quickly`, `with joy`). Every-first coordinations
and introduction of an unused disjunct with such a tail are included. Grouped
operands and genuine governed complements remain available. The caller runs
the writer benchmark on the host; it was not run here.

## Verification

Targeted A and B tests passed, including historical fences and V16 compatibility.
`go vet ./validation/ ./cmd/...` passed once with the requested sandbox Go
configuration. The initial full test attempt stopped at the post-check namespace
contract; this was repaired in B without weakening the historical helper. CLI
version expectations and documentation snapshots were updated and checked.
The repaired full suite passed (validation 228.281s; CLI 0.542s). Subsequent
would-be and n-ary/adverb boundary tests passed with the historical fence and
counterfactual tests (13.658s). The final combined-state
`go test -vet=off ./validation/ ./cmd/...` passed (validation 227.969s; CLI
0.556s). Independent non-copular Broadway and world instantiation controls also
passed. No requested implementation remains outstanding.

## Part 2, D1 (baseline 63151c2)

Epistemic infinitive governors and predicate probability nouns fail only the
ET plain-clause gate. Bare universal instantiation remains unchanged.
Existing expectation changes (inputs untouched):
- `TestV4798Fences/v4798-b.md/2`: VALID → refused; `has a chance` is epistemic.
- `TestV4798Fences/v4798-b.md/3`: VALID → refused; `is a good bet` is epistemic.

New `TestV4798BFences` records the six spec fences and codexB hits at 63151c2.
D1 flips spec 2/3 and codexB 013/048/050 to refused; 012 (liable) and 017
(copular world) remain refused. The potential-winner control remains valid.

## Part 2, D2

Disjunction introduction exempts the exact cited adjunct-bearing operand from
its adjunct grouping check; downward quantifiers, nested grouping checks,
new disjuncts and conjunction introduction retain their checks.
Baseline expectation change (input untouched):
- `TestV4798BFences/v4798-b.md/5`: refused → VALID; the cited PP-bearing disjunct
  entails both readings. This row was added in D1; the older `TestV4798Fences`
  snapshot includes only the first four fences of that brief.

`TestV4798BCitedAdjunct` checks temporal, physical, gazetteer, declared-place
and adverbial tails, new operands, conjunction, and downward quantifiers.
Its newly drafted `cited-left` cases initially expected acceptance; all six
expectations were corrected to refusal because the existing clause-coordination
parser independently rejects that order. Their input text was not changed.
These are `TestV4798BCitedAdjunct/{in_the_morning,in_the_garden,in_Paris,
on_Broadway,quickly,yesterday}/cited-left`.

Part 2 verification: baseline `TestV4798BFences` passed on 63151c2 before
implementation. Targeted `TestV4798|TestV4797` passed for D1 and D2. The final
`go test -vet=off ./validation/ ./cmd/...` passed once, with the requested
workspace-local cache/module recipe. All 344 current historical brief fences
are represented verbatim across the old and new fixtures. No existing test
input was changed; all other tested fence verdicts are retained. No corpus
sweep or writer benchmark was run.
