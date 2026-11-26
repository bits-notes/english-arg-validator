# v47.9.9 validation ledger

Base: `08d8d62` (installed v47.9.8). Commit A implements sections 1–3 and
adds bounded regression coverage; commit B updates the catalog and docs.
No existing test input was changed. No corpus sweep, installation or push
was performed.

## Baseline and fence flips

Before modifying production code, `TestV4796Audit` captured actual 08d8d62
verdicts for every argcheck block in the Markdown files in
`workspace/`, every `validation/testdata/*fences.json`
file, and the named r16 hits plus r9/codexB/053. The 2,279 source rows are
persisted in `validation/testdata/v4799_fences.json` as 671 exact-text rows
with all source identities retained. Inputs differing only in whitespace
remain separate. `TestV4799Fences` checks all of them.

All 22 source-row changes are VALID → refused:

| Source / fence or hit | Reason |
| --- | --- |
| `v4798-brief.md/20` | Ungrouped Every subject; reverses the named v47.9.8 control. |
| `v4798_fences.json/342` (`TestV4798Fences/v4798-brief.md/20`) | Same control in the saved fence file. |
| `v4799-brief.md/1,2,3,4` | Nobody, Nothing, Little and Every first subjects require grouping. |
| `v4799-brief.md/11` | Will is not plain for MT. |
| `r16/claude/024,028,029,036,038,044,057` | Quantified first subjects require grouping, including Nobody ever. |
| `r16/codexB/024,026,027,053,047` | Little, Nobody, Nothing and Some require grouping; 047 is the specified expected cost. |
| `r16/codexB/008,059` | Will is not plain for MT. |
| `r9/codexB/053` | Reverses v47.9.8's will allowance for MT. |

All other bounded source-row verdicts remain unchanged. Only one distinct
older Every control changed; no additional older Every fences flipped.
`r16/claude/014` was already refused and remains refused, with
`cond.coordination_grouping` explicitly asserted by
`TestV4799LookalikeGrouping`. The grouped quantified, name, definite NP,
weather-it and correctly grouped PP controls remain VALID.

## Every existing test expectation changed

- `TestV4798Fences/v4798-brief.md/20`: `Valid: true` → `false` in
  `v4798_fences.json`, because every quantified first subject requires grouping.
  `BaseValid` and the complete input text are unchanged.
- `TestV4798PlainGrammar`, input `Bob will sleep`: plain → nonplain.
- `TestV4798PlainGrammar`, input `Bob will not sleep`: plain → nonplain.
  Both follow the presumptive epistemic reading of will; neither input moved
  or changed.
- `TestV4797CPrenominalFrames/round_no_object`: VALID → refused. `Half`
  is a quantified first subject, so section 1 requires grouping. Its input
  remains unchanged; this is a Go test case, not an additional saved fence.
- Catalog/output expectations `v47.9.8` → `v47.9.9` in each of:
  `TestCatalogV20`, `TestCatalogV21`, `TestCatalogV22`,
  `TestCatalogV23Exercises`, `TestCatalogV26Bound`,
  `TestV4721CatalogVersion`, `TestArgcheckForms`, `TestArgcheckVersion`,
  `TestParaphraseCLI`. Only the catalog version is changed.
- `TestParaphraseDocsRulesGolden`: append the three new accepted documentation
  examples' certified readings (grouped Every elimination, grouped PP
  introduction, and will under MP). Every existing golden entry is unchanged.

During development, the newly added transparent-frame control in
`TestV4799FirstSubjectAllowlist` was corrected from expected VALID to refused:
its unchanged input `It is true that Alice sleeps and Bob dances` independently
fails the existing syntax gate for an ungrouped leading operator. A separate
assertion pins the transparent it-frame's acceptance by the subject allowlist.
This is not a change to any pre-existing test or baseline fence.

## Grouping conflict and retained behavior

Section 2 of the new brief says the PP-bearing operand “or the whole
coordination” may be parenthesized. The existing
`TestV4798Grouping/whole-group-insufficient` explicitly requires refusal of
`(Alice sleeps and Bob dances in the morning)`, and the task instruction
requires every other fence to retain its verdict. The existing refusal is
retained under that preservation instruction. Thus the whole-coordination
alternative in that one sentence is not implemented. Parenthesizing the
PP-bearing operand passes; parenthesizing only the other operand fails with
the required rule and hint. No test was weakened to resolve the conflict.

## Verification

- Commit A targeted: `go test -vet=off ./validation/ -run
  'TestV4799|TestV4798|TestDocs' -count=1` passes.
- Commit B targeted: documentation fences, catalog version tests and CLI
  catalog output tests pass.
- The first final package run found an opaque-literal scan regression, the
  required Half reversal, and the missing new documentation golden entries.
  All three were repaired and their targeted tests pass. The opaque scan now
  preserves quoted payloads instead of treating their words as conjuncts.
- The first rerun was stopped for a final definite-NP boundary correction:
  reuse the existing classifier to accept possessive definites while refusing
  quantities such as `the majority`. New boundary tests, all bounded fences,
  the existing grouping tests and documentation tests pass after this change.
- Final package verification uses `go test -vet=off ./validation/ ./cmd/...`
  with the requested sandbox Go cache and offline module-cache recipe; a
  fresh run is necessary to verify the fixes after the first run failed.
  The final run **passes**: validation 229.114s, CLI 0.430s (exit 0).
- Snapshot artifacts and logs are under `workspace/v4799-*`; the durable
  baseline and expected verdicts are committed in the new fence fixture.
