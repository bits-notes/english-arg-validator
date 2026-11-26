# v47.9.10 expectation ledger

Baseline: dcaa213. Test inputs are unchanged. Every entry below is a subtest
of `TestV47910Fences`, changing baseline VALID to refused. All other snapshot
verdicts stay unchanged; no previously refused input becomes VALID.

| Subtest source identities | Reason |
| --- | --- |
| r17/codexA/006, 036, 037, 038, 058, 059; v47910-brief.md/1, /2 | Embedded that-clause requires operand grouping. |
| r17/claude/011, 024, 025, 032, 033, 034; r17/codexB/004, 061; v47910-brief.md/6, /7 | Quantifier or negative occurs inside the first subject NP, including possessive owners. |
| r17/claude/040, 041, 055, 056, 057, 060, 062, 063, 067; r17/codexB/011, 063, 070; v47910-brief.md/10, /11, /12 | Focus, frequency, degree, or count modifier requires grouping; the cited bare-place/time exemption does not apply. |
| r17/claude/075, 087, 088; v47910-brief.md/15, /16 | Contracted modal is not plain for MT. |
| r17/codexB/022; v47910-brief.md/17 | Tends-to is not plain for MT; reject before the shared infinitive grammar. |

The two identical hit texts r17/claude/067 and r17/codexB/011 share one row,
retaining both source identities. Brief controls 3, 4, 5, 8, 9, 13, 14, 18 stay
VALID. Every older workspace brief and existing testdata fence keeps its
baseline verdict.

The following assertions change the expected version string from v47.9.9 to
v47.9.10 for the release bump; no argument input is changed:

- `TestCatalogV20`, `TestCatalogV21`, `TestCatalogV22`,
  `TestCatalogV23Exercises`, `TestCatalogV26Bound`, `TestV4721CatalogVersion`.
- CLI `TestArgcheckForms`, `TestArgcheckVersion`, `TestParaphraseCLI`.

`TestParaphraseDocsRulesGolden` gains exactly two expected readings for the
new accepted documentation controls: grouped embedded-claim conjunction
elimination and grouped focused-tail disjunction introduction. Every existing
golden reading remains byte-for-byte unchanged.

Verification: `go test -vet=off ./validation/ ./cmd/...` passed with the
prescribed worktree-local GOCACHE/GOPATH/XDG_CACHE_HOME, scratch go.mod,
GOMAXPROCS=2, GOFLAGS='-p=2 -modcacherw', local-file GOPROXY, and GOSUMDB=off.
The validation package took 230.581s; CLI tests took 0.499s. No corpus sweep
was run. Focused regressions and exact-byte hit-fixture verification also pass.
