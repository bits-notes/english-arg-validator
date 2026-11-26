# v47.9.7 validation record

Base: `c6600de` (v47.9.6), plus docs-only `2b5d6c2`. The baseline executable and bounded audit were built before edits; the docs commit changes no validator code.

The audit contains **1,596** fences (476 VALID at baseline): all argcheck fences in the v4792*, v4793*, v4794*, v4795*, and v4796* briefs under the v47-9 workspace; every existing validation/testdata fence JSON file; the 20 new brief fences; and every requested r14 hit/control. No corpus sweep was run. All older brief/testdata fence verdicts remain unchanged. The new controls remain VALID. The only refused-to-VALID change is the Places target.

## Gazetteer

1,677 entries from Natural Earth, public domain, revision `ca96624a56bd078437bca8184e78163e5039ad19`. All five downloaded datasets were verified byte-for-byte against that pinned revision. See [licence and inputs](../validation/lexicon/LICENSE-places.txt), [exclusions](../validation/lexicon/EXCLUDED.md), and [generator](../scripts/gen-places.cjs).

## Commit A: bounded fence changes (33)

32 VALID → refused; 1 refused → VALID. The refusal reasons are the closed whole-place-NP/gazetteer policy or a nonliteral PP over clause coordination.

| Fence (subtest of TestV4797Fences) | Before → after | Reason |
|---|---|---|
| v4797-brief.md/1 | VALID → refused | amb.scaffold_trailing_hedge |
| v4797-brief.md/2 | VALID → refused | amb.scaffold_trailing_hedge |
| v4797-brief.md/3 | VALID → refused | amb.scaffold_trailing_hedge |
| v4797-brief.md/4 | VALID → refused | amb.scaffold_trailing_hedge |
| v4797-brief.md/5 | VALID → refused | amb.restrictor_pp |
| v4797-brief.md/6 | VALID → refused | amb.coordination_pp |
| v4797-brief.md/7 | VALID → refused | amb.coordination_pp |
| v4797-brief.md/15 | refused → VALID | Places declaration admits Avonlea |
| r14/claude/5 | VALID → refused | amb.scaffold_trailing_hedge |
| r14/claude/14 | VALID → refused | amb.every_trailing_modifier |
| r14/claude/9 | VALID → refused | amb.scaffold_trailing_hedge |
| r14/claude/6 | VALID → refused | amb.scaffold_trailing_hedge |
| r14/claude/11 | VALID → refused | amb.every_trailing_modifier |
| r14/claude/7 | VALID → refused | amb.scaffold_trailing_hedge |
| r14/claude/129 | VALID → refused | amb.restrictor_pp |
| r14/claude/135 | VALID → refused | amb.restrictor_pp |
| r14/claude/174 | VALID → refused | amb.coordination_pp |
| r14/claude/197 | VALID → refused | amb.coordination_pp |
| r14/codexA/1 | VALID → refused | amb.scaffold_trailing_hedge |
| r14/codexA/33 | VALID → refused | amb.every_trailing_modifier |
| r14/codexA/3 | VALID → refused | amb.scaffold_trailing_hedge |
| r14/codexA/39 | VALID → refused | amb.scaffold_trailing_hedge |
| r14/codexA/36 | VALID → refused | amb.every_trailing_modifier |
| r14/codexA/5 | VALID → refused | amb.scaffold_trailing_hedge |
| r14/codexA/35 | VALID → refused | amb.scaffold_trailing_hedge |
| r14/codexA/8 | VALID → refused | amb.scaffold_trailing_hedge |
| r14/codexA/6 | VALID → refused | amb.scaffold_trailing_hedge |
| r14/codexB/1 | VALID → refused | amb.scaffold_trailing_hedge |
| r14/codexB/4 | VALID → refused | amb.scaffold_trailing_hedge |
| r14/codexB/8 | VALID → refused | amb.scaffold_trailing_hedge |
| r14/codexB/61 | VALID → refused | amb.scaffold_trailing_hedge |
| r14/codexB/2 | VALID → refused | amb.scaffold_trailing_hedge |
| r14/codexB/7 | VALID → refused | amb.scaffold_trailing_hedge |

## Commit B: bounded fence changes (10)

10 VALID → refused. The consequent/denied it-frame is outside the exact transparent-frame allowlist.

| Fence (subtest of TestV4797Fences) | Before → after | Reason |
|---|---|---|
| v4797-brief.md/16 | VALID → refused | cond.modus_tollens |
| v4797-brief.md/17 | VALID → refused | cond.modus_tollens |
| r14/codexA/17 | VALID → refused | cond.modus_tollens |
| r14/codexA/60 | VALID → refused | cond.modus_tollens |
| r14/codexA/19 | VALID → refused | cond.modus_tollens |
| r14/codexA/20 | VALID → refused | cond.modus_tollens |
| r14/codexB/17 | VALID → refused | cond.modus_tollens |
| r14/codexB/18 | VALID → refused | cond.modus_tollens |
| r14/codexB/63 | VALID → refused | cond.modus_tollens |
| r14/codexB/64 | VALID → refused | cond.modus_tollens |

## Commit C: bounded fence changes (2)

2 VALID → refused. Distinct declared spellings collide after case folding and NFD diacritic stripping.

| Fence (subtest of TestV4797Fences) | Before → after | Reason |
|---|---|---|
| v4797-brief.md/20 | VALID → refused | decl.constant_collision |
| r14/codexB/53 | VALID → refused | decl.constant_collision |

## Commit D: bounded fence changes (0)

The catalog/documentation commit changes no verdicts.

## Every changed existing test expectation

The original argument texts are retained. No test was removed or skipped.

| Commit | Test | Previous → current | Required reason |
|---|---|---|---|
| A | TestV4794R12Registers (`near bob`) | accepted → refused | Bob is name evidence, not a gazetteer or declared place. The same input moved to the refusal list. |
| B | TestEntailmentGateV16AcceptedCompatibility/case_250 | VALID → refused | Biconditional MT uses “it is the case both that …”, not either exact transparent frame. Assert cond.biconditional_modus_tollens and the plain-clause reason. |
| B | TestEntailmentGateV16AcceptedCompatibility/case_251 | VALID → refused | Biconditional MT uses “it is the case both that …”, not either exact transparent frame. Assert cond.biconditional_modus_tollens and the plain-clause reason. |
| B | TestEntailmentGateV16AcceptedCompatibility/case_319 | VALID → refused | Biconditional MT uses “it is the case both that …”, not either exact transparent frame. Assert cond.biconditional_modus_tollens and the plain-clause reason. |
| B | TestEntailmentGateV16AcceptedCompatibility/case_320 | VALID → refused | Biconditional MT uses “it is the case both that …”, not either exact transparent frame. Assert cond.biconditional_modus_tollens and the plain-clause reason. |
| B | TestEntailmentGateV16AcceptedCompatibility/case_526 | VALID → refused | Biconditional MT uses “it is the case both that …”, not either exact transparent frame. Assert cond.biconditional_modus_tollens and the plain-clause reason. |
| B | TestEntailmentGateV16AcceptedCompatibility/case_527 | VALID → refused | Biconditional MT uses “it is the case both that …”, not either exact transparent frame. Assert cond.biconditional_modus_tollens and the plain-clause reason. |
| B | TestEntailmentGateV16AcceptedCompatibility/case_559 | VALID → refused | Biconditional MT uses “it is the case both that …”, not either exact transparent frame. Assert cond.biconditional_modus_tollens and the plain-clause reason. |
| B | TestEntailmentGateV16AcceptedCompatibility/case_560 | VALID → refused | Biconditional MT uses “it is the case both that …”, not either exact transparent frame. Assert cond.biconditional_modus_tollens and the plain-clause reason. |
| B | TestEntailmentGateV16AcceptedCompatibility/case_567 | VALID → refused | Biconditional MT uses “it is the case both that …”, not either exact transparent frame. Assert cond.biconditional_modus_tollens and the plain-clause reason. |
| B | TestEntailmentGateV16AcceptedCompatibility/case_568 | VALID → refused | Biconditional MT uses “it is the case both that …”, not either exact transparent frame. Assert cond.biconditional_modus_tollens and the plain-clause reason. |
| B | TestEntailmentGateV16AcceptedCompatibility/case_590 | VALID → refused | Biconditional MT uses “it is the case both that …”, not either exact transparent frame. Assert cond.biconditional_modus_tollens and the plain-clause reason. |
| B | TestEntailmentGateV16AcceptedCompatibility/case_591 | VALID → refused | Biconditional MT uses “it is the case both that …”, not either exact transparent frame. Assert cond.biconditional_modus_tollens and the plain-clause reason. |
| B | TestEntailmentGateV16AcceptedCompatibility/case_597 | VALID → refused | Biconditional MT uses “it is the case both that …”, not either exact transparent frame. Assert cond.biconditional_modus_tollens and the plain-clause reason. |
| D | TestCatalogV20 | catalog v47.9.6 → v47.9.7 | Release metadata assertion; no verdict change. |
| D | TestCatalogV21 | catalog v47.9.6 → v47.9.7 | Release metadata assertion; no verdict change. |
| D | TestCatalogV22 | catalog v47.9.6 → v47.9.7 | Release metadata assertion; no verdict change. |
| D | TestCatalogV23Exercises | catalog v47.9.6 → v47.9.7 | Release metadata assertion; no verdict change. |
| D | TestCatalogV26Bound | catalog v47.9.6 → v47.9.7 | Release metadata assertion; no verdict change. |
| D | TestV4721CatalogVersion | catalog v47.9.6 → v47.9.7 | Release metadata assertion; no verdict change. |
| D | TestArgcheckForms | catalog v47.9.6 → v47.9.7 | CLI release metadata assertion; no verdict change. |
| D | TestArgcheckVersion | catalog v47.9.6 → v47.9.7 | CLI release metadata assertion; no verdict change. |
| D | TestParaphraseCLI | catalog v47.9.6 → v47.9.7 | CLI release metadata assertion; no verdict change. |
| D | TestParaphraseDocsRulesGolden | append the Avonlea certified reading | New accepted Places documentation fence; exactly three lines appended, no previous golden output changed. |

ET cost on existing tests: **13** formerly accepted biconditional-MT cases; **0** changed ordinary-MT or DS expectations, and **0** historical brief/testdata fence flips. Standard negation contractions, both exact transparent truth frames, and existing conditional refusal hints remain covered and passing.

TestV4781Declarations changes only an unkeyed Vocabulary literal to keyed fields to accommodate Places; its assertions and expected outcomes are unchanged. TestV4797Fences activates the baseline-to-target transitions in A/B/C as specified; its data retain BaseValid and Stage for provenance. Identical repeated header/flag entries retain the existing idempotent union; the collision guard rejects distinct spellings, including across Names and Places.

## Verification

`go vet ./validation/ ./cmd/...` ran once and passed. Go used workspace/.gocache (with a scratch go.mod), GOMAXPROCS=2, GOFLAGS="-p=2 -modcacherw", the local file GOPROXY, and GOSUMDB=off. Full suites ran at most once per commit; failed runs were followed by focused checks of the repaired paths. A and B focused checks and C declaration/fence checks passed. The final D full run exercised all tests (validation: 224.823 seconds). Its only failures were stale CLI version expectations in TestArgcheckForms/TestArgcheckVersion/TestParaphraseCLI and the new documentation reading in TestParaphraseDocsRulesGolden. Those expectations were updated, the golden diff was inspected (three appended lines only), and all CLI tests plus the affected validation/catalog/docs/declaration/fence tests passed in a focused rerun. All other tests passed in the full run. The full suite was not repeated, honoring the one-full-run-per-commit cap.

No push, deployment, installed binary replacement, corpus sweep, browser or screenshot work was performed. The requested implementation, source attribution and verification are complete. No work remains outstanding.
