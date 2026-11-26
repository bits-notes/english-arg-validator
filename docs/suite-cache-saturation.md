# Suite cache saturation investigation, 2026-11-21

HQ task_1ade8503, brief 2, branch `v47-suite`; starting revision `c940e10`.
The brief and scratch evidence live under `workspace/speed2-*`.

## Cause

`normalizeClause` cached the first 50,000 distinct input strings forever.
After reaching the limit it still served those original keys, but never admitted
new keys. Later workloads repeatedly paid for literal normalization, contraction
expansion, whitespace, grouping, conditional and disjunction normalization, and
regex replacements. The bound prevented unlimited growth but made performance
depend on all earlier arguments processed by the package.

The same exact-input normalizer now clears its old generation on saturation and
admits the new key. A mutex serializes admission, duplicate-key rechecking,
clearing, and count updates. Hits still use `sync.Map.Load` without acquiring the
admission mutex. The bound remains 50,000; keys and values are unchanged.
No parser, matcher, rule, fixture, oracle candidate, or expected result changed.

## Method

All timing runs used the sandbox recipe from brief 1: GOCACHE and GOPATH inside
`workspace/.gocache`, `GOPROXY=file://$HOME/go/pkg/mod/cache/download`,
`GOSUMDB=off`, `GOFLAGS='-p=2 -modcacherw'`, and `GOMAXPROCS=2`.
Long commands ran through the `bg` supervisor. Timed workloads were sequential.
No host timing is presented as a sandbox measurement.

The unchanged diagnostic executable was saved before the fix as
`workspace/speed2-probe.test`. It runs selected prefixes in Go's package test
order, then invokes the actual Fitch test with the same assertions. It reports
cache counts and heap statistics before and after Fitch. Each experiment starts
a fresh process. Its temporary source was removed from `validation/` and saved
as `workspace/speed2_probe_test.go`; the driver is `workspace/speed2-probe.sh`.
`SPEED_RESET=normalized` resets only the normalization cache before Fitch.
These are scratch diagnostic controls, not production or coverage switches.

## Baseline and prefix evidence

The full baseline hit its 14-minute test timeout during
`TestAcceptedFixtureStepParity/earman-norton-1987_A11.txt`: package elapsed
840.962 seconds, command wall 844.212 seconds. It did **not** complete, so this is
a lower bound, not a completed full-suite timing. The supplied completed host
baseline was 939 seconds. In the sandbox attempt, the truth-table oracle took
256.46 seconds and Fitch took 361.05 seconds.

A second run of the exact original full-package executable completed in
**938.50 seconds wall** (993.38 user, 2.92 system): 385 top-level passes and two
existing skips, out of 387 registered tests. It used a
16-minute test timeout to allow completion of the approximately 15-minute
baseline, without profiling. The truth-table oracle took 256.20 seconds, Fitch
348.98 seconds, and A11 99.93 seconds (107.41 seconds for all fixture parity).
The original executable excludes compile time; the final fixed command timing
includes Go command/build overhead. The saved baseline executable contains no
diagnostic probe tests.

| Unchanged binary workload | Normalization entries before Fitch | Fitch seconds |
| --- | ---: | ---: |
| Fitch alone | 0 | 38.05 |
| First 88 tests, then Fitch | 8,586 | 38.29 |
| First 110 tests, then Fitch | 22,850 | 38.26 |
| First 111 tests, then Fitch | 44,388 | 96.07 |
| First 111 tests, reset only normalization, then Fitch | 0 (44,388 before reset) | 37.17 |

The next test, at zero-based index 110, is
`TestCatalogV25UnboundedVariables`. It adds 21,538 normalization keys. Fitch
needs about 19,600 more, so the 110-test prefix leaves enough space but the
111-test prefix causes saturation during Fitch. That run ended at exactly
50,000 entries. Resetting only the normalization cache restores the isolated
runtime without resetting ambiguity, binding, opaque-word, or other caches.
All probe runs report identical Fitch coverage: 4,374 formulas, 16,047
candidates, 4,157 valid, 355 accepted, and 11,890 invalid; accepted forms are
99 conditional proofs and 256 reductios.

## Profiles

The timed-out baseline still wrote both CPU and memory profiles. Across its
749.72 sampled CPU seconds, `normalizeClauseUncached` consumed 558.66 seconds
(74.52% cumulative). In isolated Fitch, it consumed 0.20 of 38.07 sampled seconds
(0.53%); the entire cached wrapper consumed 1.18 seconds (3.10%).
The 111-test prefix profile spent 51.40 of 134.11 sampled CPU seconds (38.33%)
in the uncached normalizer, also confirming the bisection result.

The baseline retained 54.71 MB, versus 15.08 MB after isolated Fitch. Its
background GC consumed 16.26 sampled seconds (2.17%); ambiguity detection took
about 3%. Total allocated bytes were 113.20 GB. The main cause was repeated
normalization after cache saturation, not a huge retained heap, a mutated rule
switch, or ambiguity-cache saturation.

## Correctness

Both new regression tests failed on the original implementation because new
keys were never retained after saturation. With the fix, they compare cold and
warm normalized values against the unchanged uncached function, check admission
after saturation, and stress concurrent shared/unique misses at rollover while
checking the size limit and entry-count consistency. They restore prior cache
contents afterward.

The targeted normalized-cache and existing lexical/strict memo tests passed
(0.495 seconds), including a race run (2.112 seconds). `go vet ./...` passed.
No additional parallel tests were needed for this fix.

## Final full-suite result

The fixed full package passed in **182.826 seconds package time**,
**185.13 seconds command wall** (222.63 user, 1.88 system), including Go
command/build overhead. That is a **5.07× speedup**, an **80.3% wall-time
reduction**, and comfortably below the 300-second target.

The command was `workspace/speed2-go.sh test -vet=off ./validation/ -count=1
-timeout 14m -v`, timed with `/usr/bin/time -p`. Vet had already passed
separately. This was the one final fixed full-package timing run, without
profiling. The log is `workspace/speed2-final.log`.

| Test within full package | Original seconds | Fixed seconds |
| --- | ---: | ---: |
| Truth-table oracle | 256.20 | 23.44 |
| Fitch truth-table oracle | 348.98 | 38.36 |
| All accepted-fixture step parity | 107.41 | 11.45 |
| A11 fixture alone | 99.93 | 8.20 |
| V25 unbounded variables | 34.05 | 34.06 |
| V25 legacy coverage | 37.20 | 8.76 |
| Relational oracle | 41.98 | 4.83 |
| Counterfactual sphere oracle | 31.08 | 8.58 |

All 385 original passing top-level tests still pass, plus the two new cache
regressions: 387 passes and the same two existing skips, out of 389 registered
tests. No coverage was removed or newly gated. Both oracle summaries are
identical before/after. The truth-table oracle still checks 18,725 candidates,
with 11,628 valid, 8,734 accepted, and 7,097 invalid; Fitch counts are above.
The CLI and lexicon package tests also passed; the formcoverage tool package
has no tests. `git diff --check` passed.

## Non-test files changed by brief 2

- `validation/entailment_gate_schemas.go`: cache admission/eviction only. The
  uncached function and exact string keys are unchanged; every miss recomputes
  the same immutable string. Eviction changes cost, not outputs or gate reports.
- `docs/suite-cache-saturation.md`: this investigation and measurement record;
  no executable effect.

## MEMORY-WORTHY

A bounded cache that permanently stops admitting entries can make later gate
workloads many times slower than isolated tests. The normalization cache's old
50,000-entry admission cutoff caused this suite's order-dependent slowdown.
Check admission after saturation, not just whether cache growth is bounded.
