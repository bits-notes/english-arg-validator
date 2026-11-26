# v47.9.7 part 3 validation

Base: `99782ed`, branch `v47-9-7`. Commits are K, L, M, O, N in that order,
authored as bits. No push and no corpus sweeps.

## Changes

- K reuses the v47.8 governed-complement list, adding call/calls/called/calling
  with `for`. Temporal, relational and governed complements no longer trigger
  coordination or conditional PP refusals. No special `overnight` exemption
  was needed. A nominal `to` complement followed by the operand's finite
  predicate is not a trailing coordination adjunct.
- L adds the requested container/furniture heads to the shared physical-place
  inventory. The scaffold checker recognizes the closed admitted place object
  even when a general noun parser lacks its head. `the coat pocket` stays refused.
- M refuses non-place capitalized prenominal names. Relational `of Hamlet`,
  the Paris control and declared-place controls remain valid.
- O admits `the` plus an exact gazetteer name, preserving the physical/political
  distinction. It restores `is happy in the Nile` in the existing test. Sahara
  is extracted from the pinned Natural Earth desert feature; Atlantic is the
  requested conventional short name derived from Atlantic Ocean. The generator
  reproduces 1,679 place entries, with no change to political-places.txt.
- N changes fiction/work diagnostics and documents the real-location contract
  for Places:. The r14 claude/129 hint is asserted exactly; no verdict changes.

## Required fence flips relative to 99782ed

| Fence | Before | After | Reason |
|---|---|---|---|
| v4797-c.md/1 | VALID | refused | Hamlet prenominal frame (M) |
| v4797-c.md/4 | refused | VALID | the Nile is physical (O) |
| v4797-c.md/5 | refused | VALID | before/after sealing are temporal (K) |
| v4797-c.md/6 | refused | VALID | desk/drawer are physical (L) |

Blocks 2, 3, 7 and 8 keep their verdicts. All 1,673 earlier brief/testdata/r14
snapshot rows keep their exact input and verdict, including claude/174 and
197. The snapshot includes all twelve earlier v479[23456] brief files and the
existing testdata fence files; the checker rejects any identity, input or
verdict difference. No existing validation/testdata file was edited.

Writer paths below are relative to
`<corpora>/writer-bench-neon/out/`, each ending in `/argument.txt`.

| Writer file | Before | After |
|---|---|---|
| codex/structure-disjunctive-02 | refused | VALID |
| neon/structure-disjunctive-02 | refused | VALID |
| codex/enthymeme-01 | refused | VALID |
| neon/canonical-counterexample-02 | refused | VALID |
| codex/structure-disjunctive-01 | refused | refused |
| neon/structure-disjunctive-01 | refused | refused |

## Test expectation and input accounting

No existing test expectation changed. No existing test input changed except
for the explicitly required restoration in
`TestV4797BCopularPlaces/is_happy_in_the_Nile`: `is happy in Nile` becomes
`is happy in the Nile`; its expected VALID result is unchanged. All failures
encountered in new tests were repaired in implementation, without changing
those tests' input text or weakening their expectations.

New tests: TestV4797CTemporalScope, TestV4797CWriterFiles,
TestV4797CContainers, TestV4797CPrenominalFrames, TestV4797CPlaceArticles and
TestV4797CFictionHints. The six named writer files were present and tested.

## Verification

Targeted tests for each item and docs examples passed. Bounded earlier-fence
audit: 1,673 rows, zero changed verdicts. Full-suite results recorded below
when the final background command completes.

Completed: `go vet ./validation/ ./cmd/...` passed once. The requested full
`go test -vet=off ./validation/ ./cmd/...` ran once and passed (validation
226.917s; CLI 0.500s). Final multiword-place and conditional-hint refinements
were verified afterward with all TestV4797* tests, docs examples and the
bounded audit (3.697s). The exact eight spec blocks and six original writer
files also passed their final standalone check. No corpus sweeps ran.

K: `82c26a3`; L: `350721f`; M: `0c82a5a`; O: `6ceccb0`. This report is in N.
No requested work remains undone. All tracked changes are committed.

Memory-worthy: the part-2 Nile test had hidden article handling; bare Atlantic
and Sahara were also absent from the generated gazetteer despite the brief's
assumption. The pinned Natural Earth data contain Sahara, while Atlantic is
an explicit conventional short form of Atlantic Ocean. Preserve these
reproduction choices and the physical/political distinction in future changes.
