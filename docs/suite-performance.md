# Suite performance, 2026-11-21

Work: HQ task_1ade8503, local branch `v47-suite`, baseline `526a732`.
No oracle cases, truth conditions, golden files, or expected outcomes changed.
Nothing is gated behind a new environment variable.

## Measurements

All measurements below are sandbox runs, inheriting the agent shell's CPU/QoS
constraints, launched through the tracked `bg` supervisor without `run-heavy` or
host execution. They are not directly comparable with the supplied host baseline.
`GOMAXPROCS=2`, `GOFLAGS='-p=2 -modcacherw'`, `GOSUMDB=off`, and the local file
GOPROXY were used; GOCACHE/GOPATH lived in `workspace/.gocache`.

Each slow test ran separately with an anchored `-run`, `-count=1`, a nine-minute
Go timeout and a CPU profile. The original binary was retained for baseline runs
while source edits proceeded. The first two baseline times are Go package times;
the other entries use test elapsed times (profiling/startup adds under 0.6 seconds
to the final package timings). The parallel finite test uses its cleanup elapsed
time, not the parent's misleading `0.00s` line.

| Test | Before seconds | After seconds |
| --- | ---: | ---: |
| TestEntailmentGateFitchTruthTableOracle | 61.6 | 41.7 |
| TestEntailmentGateTruthTableOracle | 39.3 | 25.4 |
| TestAcceptedFixtureStepParity | 38.5 | 12.0 |
| TestCatalogV25UnboundedVariables | 49.5 | 42.1 |
| TestEntailmentGateRelationalOracle | 10.2 | 4.9 |
| TestCatalogV25LegacyCoverage | 13.7 | 10.7 |
| TestCounterfactualSphereOracle | 10.0 | 9.5 |
| TestCatalogV22FiniteOracle | 26.0 | 15.1 |

These eight tests total approximately 249 seconds before and 161 seconds after.
This is a sum of isolated runs, **not a measured full-suite runtime**. The caller
must still run plain `go test ./validation/` and the full suite on the host; the
brief explicitly prohibited a full-suite run here. No scheduler defaults were
changed: an original-binary counterfactual probe with GOMAXPROCS=10 also took
10.0 seconds, so it did not explain the supplied host timings.

## Changes and evidence

Profiles identified repeated lexical regex work in the truth/Fitch oracles,
repeated relational parsing in A11, and repeated grouping normalization in the
unbounded-variable test. Exact-input caches preserve casing and punctuation.
Global caches retain only immutable bool/string results, bypass inputs over 4096
bytes, and clear at 8192 entries. Policy-sensitive caches are step-local, capped
at 2048 entries, include the entire rule policy and local evidence in their keys,
and replay refusal-hit sets on a cache hit. They do not cache whole gate reports.

The historical helper `validation/v47_legacy_test.go` already reused retained
passing inference reports at the baseline; no additional change was needed there.

The finite oracle's profile was 98% SAT search. Its 43 independent exercises now
run as parallel subtests; counting stays in the parent, and elapsed reporting is
in cleanup after the children finish. The SAT implementation is unchanged. A
trial to skip inactive branching variables passed a brute-force check but did
not improve elapsed time, so it was removed.

### A11 diagnosis

The initial isolated A11 profile took 35.8 seconds. In the full fixture test,
A11 took 33.52 seconds before and 8.69 seconds after. Its long schematic clauses
and five-premise steps cause repeated relational scope alternatives and schema
matching, including ordered premise selections and the nearest-form fallback.
About 50% of sampled CPU was in `matchRelationalRule`, 27% in
`relationCandidates`, and 24% in `nplaceCandidates` (inclusive, overlapping
figures). Bridge expansion was not the observed hotspot.

A temporary `TestStrictMemoA11ReportParity` compared the entire report and Result
with the step cache disabled/enabled using `reflect.DeepEqual`: it passed in
31.82 seconds. Verdict, each step's form, diagnostics, and recorded refusal hits
were identical; A11 remains refused. This expensive duplicate check was kept in
scratch rather than added to the permanent default suite. Its source is
`workspace/suite_memo_with_a11_test.go`; its run log/profile are under workspace.
Permanent tests compare cold/warm cache values, rule-policy separation,
refusal-hit replay, concurrent lexical cache use, and complete smaller reports.

## Every non-test file changed

- `README.md`: documents scratch Go placement and exclusion.
- `workspace/go.mod`: nested throwaway module excludes scratch packages.
- `validation/clause_memo.go`: bounded, synchronized immutable lexical caches.
- `validation/strict_memo.go`: evaluation-local policy-keyed memoization with
  refusal-hit replay; nil maps bypass caching for parity checks.
- `validation/strict_rules.go`: gives each recording evaluation its own memo.
- `validation/entailment_gate_schemas.go`: caches case-preserving normalization;
  excludes local memos from the global schema catalog cache.
- `validation/entailment_gate_v13.go`: caches plain-clause recognition.
- `validation/andor_grouping.go`: caches grouping syntax normalization.
- `validation/entailment_gate_v17.go`: memoizes relational candidates.
- `validation/entailment_gate_v22.go`: memoizes n-place candidates.
- `validation/slot_value_singular.go`: memoizes individual-term admissibility.
- `docs/suite-performance.md`: this measurement and handoff record.

Scratch scripts, binaries, profiles, logs, and caches remain ignored in
`workspace/`. No production dependency was added. `go list ./...` now lists only
`cmd/english-arg-validator`, `tools/formcoverage`, `validation`, and
`validation/lexicon` under the repository module prefix.

## Final validation

All eight targeted oracle/fixture tests passed. The selected diagnostic suite
(cache/report parity, finite-oracle sanity/local Fitch checks, strict-note tests,
v47.2 declarations/instances, and ambiguity-scope controls) passed in 3.437 seconds.
Focused race checks covering the caches, complete report parity, concurrent
strict notes, and declaration visibility/isolation passed in 7.206 seconds.
`git diff --check` passed. The full suite was deliberately not run.

## MEMORY-WORTHY

Historical inference-report reuse is already implemented in
`validation/v47_legacy_test.go` at `526a732`; do not redo that optimization.
A11's observed bottleneck is relational scope/schema re-evaluation of long
clauses, not bridge expansion. Cache refusal hits as well as values when
memoizing strict-rule operations, or diagnostics can silently change.
