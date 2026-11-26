# v47.9.7 part 2 validation

Base: `b29895d5b85f182c7f9f2ccd451353be2e2f443b`, branch `v47-9-7`.
Spec: `workspace/v4797-b.md`. Six commits, one per item, authored as bits;
no push and no corpus sweeps.

## Changes and bounded fence flips

The bounded audit captured **1,673 rows at b29895d** before any edits. It
includes the v4792–v4796 briefs in `workspace/`,
every local `validation/testdata/*fence*.json` file, the part-1 brief and hits,
and the part-2 brief and added r14 hits. Baseline and per-item snapshots are
in `workspace/v4797b-{baseline,E,F,G,I,J}.json`; collection and diff scripts
are in workspace. Only the following rows change, all VALID → refused:

| Item | Fence | Reason |
|---|---|---|
| E | `v4797-b.md/1` | Identity transport of authority |
| E | `r14/codexA/012` | Identity transport of authority |
| F | `v4797-b.md/2` | Copular innocent in the country |
| F | `v4797-b.md/3` | Copular guilty in France |
| F | `v4797-b.md/4` | Copular legal in the city |
| F | `r14/codexA/004` | Copular innocent in the country |
| F | `r14/claude/004` | Copular voter in the country; authorized reversal |
| F | `testdata/v4797_fences.json:r14/claude/4` | Same reversal, separately collected row |
| F | `r14/codexB/003` | Copular rich in the country; authorized reversal |
| G | `v4797-b.md/7` | Conditional/denied duke in Hamlet |
| G | `r14/claude/189` | Conditional/denied duke in Hamlet |
| I | `v4797-b.md/9` | Same token in Names and Places |

H has no behavioral change: codexA/035 and claude/009 already had refusal
fences; claude/084 now has one too. All three were refused at the baseline.
J changes no row in this bounded fence set. It restores the 13 compatibility
cases below, which are covered by their existing compatibility test.

The part-2 brief's final verdicts, in order, are **refused, refused, refused,
refused, VALID, VALID, refused, VALID, refused**. All older-release brief
fences and other testdata fences keep their baseline verdicts. In particular,
the part-1 `r14/claude/188` positive disjunction remains VALID: G checks PPs
in conditional operands and denied clauses rather than imposing F on every
positive atom traversed by ET.

## Every changed existing test expectation

- `TestV4797Fences/r14/claude/4`: VALID → refused (F).
- `TestV4797DeclarationCollisions`: the `Names: Alice\nPlaces: Alice` case
  changes from accepted to `decl.name_place_collision` (I). It remains
  explicitly tested; same-category repeated declarations still pass.
- `TestEntailmentGateV16AcceptedCompatibility/case_250`: refused → VALID (J).
- `TestEntailmentGateV16AcceptedCompatibility/case_251`: refused → VALID (J).
- `TestEntailmentGateV16AcceptedCompatibility/case_319`: refused → VALID (J).
- `TestEntailmentGateV16AcceptedCompatibility/case_320`: refused → VALID (J).
- `TestEntailmentGateV16AcceptedCompatibility/case_526`: refused → VALID (J).
- `TestEntailmentGateV16AcceptedCompatibility/case_527`: refused → VALID (J).
- `TestEntailmentGateV16AcceptedCompatibility/case_559`: refused → VALID (J).
- `TestEntailmentGateV16AcceptedCompatibility/case_560`: refused → VALID (J).
- `TestEntailmentGateV16AcceptedCompatibility/case_567`: refused → VALID (J).
- `TestEntailmentGateV16AcceptedCompatibility/case_568`: refused → VALID (J).
- `TestEntailmentGateV16AcceptedCompatibility/case_590`: refused → VALID (J).
- `TestEntailmentGateV16AcceptedCompatibility/case_591`: refused → VALID (J).
- `TestEntailmentGateV16AcceptedCompatibility/case_597`: refused → VALID (J).

`TestV4797Fences/r14/codexB/3` is now a refusal fence with `BaseValid: true`.
Although the brief describes it as an existing part-1 fence, that row was
absent from the b29895d fixture. Its VALID baseline was measured before F.
The original text of every existing compatibility case and its required
per-step forms remain unchanged. No golden snapshots or other test
expectations were changed.

## Implementation details and limits

E uses the shared identity-route tags for authority, expert, figure and
personality (including plurals); the pre-existing name tag covers “a big
name”. **Character is omitted**, as the spec permits: a lexical tag cannot
reliably distinguish its reputational meaning from a character in a play.

F adds a reproducible political subset of the existing pinned public-domain
Natural Earth names, without changing `places.txt`. Countries and populated
places are political; continents are not. Known political names cannot be
overridden by Places declarations. Non-copular political locations and the
existing time-PP contract remain available.

G passes the evaluation-local vocabulary into the ET checks. Physical,
non-copular political and declared-location controls pass. A bare particle
such as “the switch is up” is not misclassified as a PP with an object.

I checks Names/Places overlap across headers and flags. Existing distinct
spellings that collide after case folding/NFD keep `decl.constant_collision`;
identical tokens across categories receive `decl.name_place_collision`.
The latter has the required executable docs/rules.md refusal fence.

J recognizes the exact both-that wrapper and recursively checks both
conjuncts, including grouped nested conjunctions. Modal, epistemic, malformed
and embedded-that controls remain refused.

## Verification

Targeted tests passed for each completed item, including all 999 v16
compatibility cases after J and the docs and paraphrase-golden tests after I.
The 1,673-row bounded audit has only the 12 row flips listed above.

Final verification passed: `go vet ./validation/ ./cmd/...` ran once with
no diagnostics; the full requested suite ran once and passed (validation
224.733s; CLI 0.498s). `git diff --check` passed.
The prescribed sandbox environment is `workspace/.gocache` (with scratch
`go.mod`), local GOCACHE/GOPATH/XDG_CACHE_HOME, GOMAXPROCS=2,
GOFLAGS='-p=2 -modcacherw', GOPROXY=file://$HOME/go/pkg/mod/cache/download,
GOSUMDB=off. Vet is run once, then `go test -vet=off ./validation/ ./cmd/...`
once at the end. Logs: `workspace/v4797b-vet.log`, `workspace/v4797b-full.log`.

MEMORY-WORTHY: At b29895d codexB/003 had no fixture row despite the brief's
wording; it is now fenced. The part-1 claude/188 disjunction is a protected
VALID control, so the new conditional PP policy must not blanket-reject all
positive copular atoms encountered by ET recursion.
