# english-arg-validator

`english-arg-validator` (formerly `argcheck`) is a deterministic checker in Go for transparently valid numbered
arguments. It runs offline with no LLM and no network access by default: every
conclusion step must instantiate a named inference form from the catalog
(currently **v48.8.1**, 122 forms) using only its cited earlier steps, with clauses
matched word for word after light surface normalization.

Coverage: the controlled-English catalog fragment, with factual propositional and extensional quantifier rules. Ordinary English if follows the conservative v47.5 restrictions; completeness for ordinary conditionals is not claimed.

Passing `english-arg-validator` shows that an argument's steps follow under the catalog. It
does not establish that the premises are true, that an encoding faithfully
captures a source text, or that an unstated assumption is warranted. If two
wordings are meant to be equivalent, state that link as an explicit premise.

## Modes

Strict is the default: every statement needs a supported grammatical reading and
every inference needs a structured certificate. `--loose` means "valid on the
printed reading" and prints that reading with any ambiguity warnings.
`--mode legacy` selects the frozen v47.9.10 checker. See the
[agent workflow](skills/english-arg-validator/SKILL.md) and
[strict grammar](docs/strict-grammar.md).

## Example

A twelve-step argument about an outage. Each "Therefore" line cites the earlier steps it uses.

```text
1. Either (the server crashed) or (the network failed).
2. If the network failed, then the request failed.
3. It is not the case that the request failed.
4. Therefore, it is not the case that the network failed. [2,3]
5. Therefore, the server crashed. [1,4]
6. If the server crashed, then every engineer is ready.
7. Therefore, every engineer is ready. [5,6]
8. Alice is an engineer.
9. Therefore, Alice is ready. [7,8]
10. If (both (Alice is ready) and (the server crashed)), then Alice owns the report.
11. Therefore, both (Alice is ready) and (the server crashed). [9,5]
12. Therefore, Alice owns the report. [10,11]
```

`english-arg-validator incident.txt` certifies every derived step and names the rule it matched:

```text
VALID  (gate catalog v48.8.1; local english-arg-validator@<commit>)
syntax: ok
step 4 [2,3]: ok: FOL modus tollens
step 5 [1,4]: ok: FOL disjunctive syllogism
step 7 [5,6]: ok: FOL modus ponens
step 9 [7,8]: ok: FOL universal instantiation and modus ponens
step 11 [9,5]: ok: FOL conjunction introduction
step 12 [10,11]: ok: FOL modus ponens
```

One natural slip: write premise 3 as "It is not the case that the request malfunctioned." The checker does not equate "malfunctioned" with "failed", so step 4 is no longer certified:

```text
NOT CERTIFIED  (gate catalog v48.8.1; local english-arg-validator@<commit>)
syntax: ok
step 4 [2,3]: FAIL: nearest form explicit-variable FOL: no one-step FOL rule matches; bind variables inside is such that and parenthesize scopes
step 5 [1,4]: ok: FOL disjunctive syllogism
step 7 [5,6]: ok: FOL modus ponens
step 9 [7,8]: ok: FOL universal instantiation and modus ponens
step 11 [9,5]: ok: FOL conjunction introduction
step 12 [10,11]: ok: FOL modus ponens
```

The fix is to word premise 3 the way premise 2 words its clause: "It is not the case that the request failed." A step that is not certified is not shown to be invalid. It means no catalog rule matched the wording as written.

## Install

Requires Go 1.25.0 or later.

Install the latest published version with `go install`:

```sh
go install github.com/bits-notes/english-arg-validator/cmd/english-arg-validator@latest
```

Or install from a local checkout (stamps the binary with the current git commit
into `$HOME/.local/bin`, overridable via `BIN_DIR`):

```sh
./install.sh
```

## Usage

```sh
english-arg-validator argument.txt        # check a file
english-arg-validator < argument.txt      # read from stdin
cat argument.txt | english-arg-validator -
english-arg-validator --quiet argument.txt
english-arg-validator --json argument.txt
english-arg-validator --forms             # list all 122 inference forms in catalog v48.8.1
english-arg-validator --version           # print catalog version and build stamp
```

Put flags before the file argument.

### Exit codes

| Code | Meaning |
| ---: | --- |
| `0` | `VALID` — syntax and every conclusion step pass |
| `1` | `NOT CERTIFIED` — syntax fails or at least one conclusion step matches no accepted rule. This does not mean the argument is invalid, only that english-arg-validator could not certify it. |
| `2` | Input, flag, or operational error (for example, empty input or missing remote configuration) |
| `3` | `DIVERGENT` — local and remote verdicts disagree (`--both`) |

## Worked examples

### Valid argument

Input (`valid.txt`):

```text
1. If the rain falls, then the street is wet.
2. The rain falls.
3. Therefore, the street is wet. [1,2]
```

Output (`english-arg-validator valid.txt`, exit `0`):

```text
VALID  (gate catalog v48.8.1; local english-arg-validator@<commit>)
syntax: ok
step 3 [1,2]: ok: FOL modus ponens
```

### Rejected argument

Catalog v47 also refuses 23 known ambiguity families in every numbered statement,
including verbatim reuse and unused premises. Structured refusals provide the
rule, source span, reason and explicit rewrites; see [the catalog](docs/rules.md#v470-known-ambiguity-refusals).

Clauses must match verbatim (after case, whitespace, contraction (`isn't`, `it's not the case
that`), and optional
`then` normalization). Replacing `the street is wet` with `the road is wet` is
not certified (`uncertified.txt`):

```text
1. If the rain falls, then the street is wet.
2. The rain falls.
3. Therefore, the road is wet. [1,2]
```

Output (`english-arg-validator uncertified.txt`, exit `1`):

```text
NOT CERTIFIED  (gate catalog v48.8.1; local english-arg-validator@<commit>)
syntax: ok
step 3 [1,2]: FAIL: nearest form explicit-variable FOL: no one-step FOL rule matches; bind variables inside is such that and parenthesize scopes
```

When a conclusion fails only because it cites an extra step that does no work,
`english-arg-validator` prints an advisory `hint:` line naming the form that passes on the
used subset and the inert citation(s) to drop.

## The numbered format

- **Premises:** `1. Statement.` — one declarative sentence per line, ending in a
  period, with no inference marker and no trailing citation brackets.
- **Conclusions:** `3. Therefore, statement. [1,2]` — ends in a period followed by
  bracketed citations to earlier steps. The leading `Therefore`, `So`, `Thus`,
  or `Hence` is optional, case-insensitive, and accepts an optional comma.
  A marker without terminal citations is a syntax error. Inline references
  (`If [1,2], then P.` or `P if [1].`) remain premises. Re-rendered steps use
  canonical `Therefore,`.
- **Structure:** Steps are numbered sequentially from `1` with no blank lines,
  leading/trailing spaces, code fences, or commentary. The final step must be a
  conclusion. Every premise and every scoped step must support a later step (no
  unused premises). Root-level premises may appear after intermediate conclusions
  as long as every citation points to an earlier step.
- **Canonical phrasing:** Write sentential negation as `It is not the case that X.`,
  disjunction as `Either X or Y.`, conjunction as `X and Y.`, and identity as
  `A is identical to B.` (or `A is identical with B.`).
- **Conditionals:** `If X, then Y.` (also `If X, Y.`). The postposed form
  `Y if X.` (or `Y, if X.`) reads the same. `only if`, `even if`, `as if`,
  embedded questions (`asked if`), reports (`says … if`) and a consequent containing `and`/`or` are not
  read as postposed conditionals.
- **Inline bridge premises:** `If [1], then C.`, `If [1,2], then C.` or
  `If A, then [1].` expands the referenced steps verbatim. References may fill
  a whole antecedent or consequent and nowhere else; see "Step references" in `docs/rules.md`. An ad hoc bridge puts the
  inferential weight into that conditional premise rather than proving it.

### Fitch subproofs

Prefix each active subproof level with `| `. Open an assumption with
`Suppose X.` (or `Let a be an arbitrary F.` / `Let x be arbitrary.` for
universal generalization) and discharge the closed subproof by citing its full
line range `[i-j]`:

```text
1. If the rain falls, then the street is wet.
| 2. Suppose the rain falls.
| 3. Therefore, the street is wet. [1,2]
4. Therefore, if the rain falls, then the street is wet. [2-3]
```

Steps outside a closed subproof cannot cite individual lines inside it. Reductio
subproofs conclude `Therefore, contradiction. [i,j]`.

## `--json` and `--forms`

`--json` emits structured syntax and entailment results (here for `valid.txt`):

```json
{
  "mode": "strict",
  "warnings": [],
  "valid": true,
  "verdict": "VALID",
  "syntax": {
    "passed": true,
    "message": "output matches numbered_argument_syntax",
    "details": {
      "step_count": 3
    }
  },
  "entailment": {
    "passed": true,
    "message": "every step has a strict grammatical reading and a structured FOL certificate",
    "details": {
      "lines": [
        {
          "line": 1,
          "fol": "if (atom{\"falls\", \"the_rain\"}) then (the_street is wet)",
          "canonical": "if (the rain falls), then (the street is wet)"
        },
        {
          "line": 2,
          "fol": "atom{\"falls\", \"the_rain\"}",
          "canonical": "the rain falls"
        },
        {
          "line": 3,
          "fol": "the_street is wet",
          "canonical": "the street is wet"
        }
      ],
      "mode": "strict",
      "steps": [
        {
          "step": 3,
          "citations": [
            1,
            2
          ],
          "passed": true,
          "form": "FOL modus ponens",
          "paraphrase": "SEMI-FORMAL: (\"falls\"(\"the_rain\") ⇒ \"is/wet\"(\"the_street\")); \"falls\"(\"the_rain\") ⊢ \"is/wet\"(\"the_street\")",
          "reading": "if (the rain falls), then (the street is wet); The rain falls; so the street is wet"
        }
      ],
      "warnings": []
    }
  },
  "entailment_catalog": "v48.8.1",
  "backend": "local",
  "version": "english-arg-validator@<commit>"
}
```

`verdict` is `"VALID"` or `"NOT CERTIFIED"`; the boolean `valid` is kept for
existing clients. A failing check means english-arg-validator found no accepted rule for some
step, not that the argument is invalid.

`--forms` prints the catalog header (`entailment gate catalog v48.8.1 (english-arg-validator@<commit>)`)
followed by all 122 accepted form names, covering propositional schemas,
syllogisms, schematic rules (`U`, `V`, `W`, `X`, `Y`, `Z` up to 10 conjuncts),
identity, system-T modals, counterfactuals, properties, n-place relations,
relative clauses, explicit-variable FOL with notation equivalence, counting
quantifiers (`1`–`5`), and Russellian definite descriptions.

- Every inference form, schema, accepted example, and rejected near-miss:
  [`docs/rules.md`](docs/rules.md)
- Detailed grammar rules and known limits: [`docs/coverage.md`](docs/coverage.md).
  Example authoring guidance and regeneration: [Writing examples](docs/rules.md#writing-examples).
- Agent workflow skill: [`skills/english-arg-validator/SKILL.md`](skills/english-arg-validator/SKILL.md)
- Formalizing from a source text (sentence ledger, supplied premises, fidelity
  pass): [`skills/formalize-from-source/SKILL.md`](skills/formalize-from-source/SKILL.md)

## Go library and development

The library contains the deterministic entailment checker and numbered-argument
parser and syntax validator. LLM output contracts and reconstruction, repair,
canonicalization, and disputation workflows belong in their consuming application.

```go
syntax := validation.Validate(ctx,
    validation.BuiltinSpec(validation.BuiltinNumberedArgumentSyntax), argument)
if syntax.Passed {
    report, entailment := validation.CheckEntailmentGate(argument)
    _ = report // per-step forms or mismatches; entailment.Passed is the verdict
}
```

Run tests locally with `go test -timeout 30m ./...`. The full suite takes about 6 to 10 minutes, mostly in the truth-table and Fitch oracle tests in `validation/`, which is close to Go's default 10-minute per-package timeout.

## Advanced: remote MCP comparison

`--prod` sends the argument over HTTP JSON-RPC (`tools/call`) to a remote MCP
validation endpoint; `--both` runs local and remote checks and exits `3` if they
disagree. Both `EAV_REMOTE_URL` and `EAV_REMOTE_TOOL` must be set, either
in the environment or in `$XDG_CONFIG_HOME/english-arg-validator/config` (default
`~/.config/english-arg-validator/config`), one `KEY=VALUE` per line; the environment wins.
There are no built-in defaults; if either is unset, `english-arg-validator` exits `2`.

```text
# ~/.config/english-arg-validator/config
EAV_REMOTE_URL=https://example.com/mcp
EAV_REMOTE_TOOL=formalizer.validate
```

## License

[MIT](LICENSE)

Failed steps may include structured strictness notes explaining the rule,
legitimate arguments it also refuses, and suggested repairs. See
[Strictness notes](docs/rules.md#strictness-notes). Notes are diagnostic only;
catalog v42.1 preserves v42.0 verdicts.

Since v47.5, successful uses of every/each/all-first scope can carry the
advisory `note.every_wide_scope`, with a for-each paraphrase and clearer
notation suggestions. These appear in text and JSON without enabling
strictness diagnostics; they never refuse a step.

## v46.1: bare plural/mass slot values refused

A bare plural or mass term ("dogs", "water") has no fixed quantity: its
reading can shift between premise and conclusion. The default policy now
disables `slot.plural_mass_value`, refusing these values under
`slot.value_singular`. Rewrite the claim with an explicit quantifier ("some
dogs", "every dog"), use a singular definite description or a name, or write
the phrase itself into the rule. Quantified phrases do not become singular
slot values. The flag remains available for future designs. The noun
allowlists still serve description heads, clause starts, adjectives and
coordinated predicates; `slot.plural_witness` is unchanged.

## v46.2: pronouns across statements

Matched clauses, terms, and schema values may not use personal pronouns or
possessive determiners to link different numbered statements. This includes
weather “it” and “his wife”; use explicit names or noun phrases instead.
Pronouns inside unused clauses remain allowed. See [the rule reference](docs/rules.md#v462-free-pronouns-across-statements)
for the closed token lists and strict-note IDs.

## Declaring vocabulary (v47.5)

Declare unlisted names and singular count nouns instead of rephrasing around
lexicon limits:

```text
Names: Schmingus, Flerbbus
1. If X sleeps, then X rests.
2. Schmingus Flerbbus sleeps.
3. Therefore, Schmingus Flerbbus rests. [1,2]
```

This historical multiword-name example passes with `--mode legacy`; strict mode refuses the multiword subject.

Alternatively use `argcheck --mode legacy --name Schmingus --name Flerbbus FILE`.
`--place`, `--noun`, `--adjective` and `--plural-noun` work the same way. Each flag accepts
comma lists, can repeat, and merges with `Names:`, `Places:`, `Nouns:`, `Adjectives:` and
`Plural nouns:` headers. Save the merged settings with
`argcheck --emit-header --name Schmingus,Flerbbus FILE > self-contained.txt`.
Header emission validates vocabulary, not the inference. Header keywords ignore
case; entries are single alphabetic tokens, optionally hyphenated. Names retain
case, as do Places; other entries become lowercase. No inflections are inferred.

Declarations cannot override closed words or semantic rules. Plural/mass
entries only tighten detection. General adjective declarations do not extend
the distributive-copular list. Text verdicts (including quiet/paraphrase output)
show used declarations and warn about unused entries. Files without declarations
retain their previous output shape apart from the catalog version.

### Declaration JSON contract

When declarations are present, `--json` adds this top-level object; syntax and
entailment `details.declarations` and the library `EntailmentGateReport` expose
the same shape:

```json
{
  "declarations": {
    "names": ["Schmingus", "Flerbbus"],
    "nouns": [],
    "adjectives": [],
    "plural_nouns": [],
    "unused": ["nouns: quuxtron"]
  }
}
```

The four category arrays list declared entries actually occurring as whole
tokens in the body (case-insensitive); this does not imply they were necessary
for certification. `unused` contains category-prefixed strings. Arrays are
empty rather than null. Objects are omitted for declaration-free inputs.
Unused entries also appear in `details.warnings`. Declaration vetoes return
`passed: false`, `details.rule` (`decl.*`), and `details.notes[]` with `id`,
`name`, `since`, `why`, `also_refuses`, and `fix`. A malformed entry can prevent
construction of the declarations object; its `decl.token` note still appears.

Go callers can pass `EntailmentGateOptions{Declarations: Vocabulary{...}}` to
`CheckEntailmentGate`. `Validate`/`Compile` builtin options accept
`{"declarations":{"names":["Schmingus","Flerbbus"]}}`. Headers work without
caller changes. Parsed arguments preserve declaration context in memory;
for transport, preserve the original header or use `EmitDeclarationHeader`
rather than serializing only numbered steps. See [rules](docs/rules.md#v472-writer-declared-vocabulary).

Scratch Go programs belong under `workspace/`; its nested throwaway module keeps them out of production `go list ./...` and `go test ./...` runs.

### Literal place declarations (v47.9.7)

Use `Places: Avonlea, Riverton` before line 1, or repeat `--place Avonlea` on
the CLI. Places: is for real locations the gazetteer lacks. Declaring a fiction or a
work as a place misuses this header. The author asserts that each entry names
a literal location. A place
also counts as a singular constant, without introducing an inference rule.
The header is merged, validated, reported and emitted like `Names:`; library
callers can supply `Vocabulary.Places` (`declarations.places` in JSON).

```text
Places: Avonlea
1. Every student is such that that student sleeps in Avonlea.
2. Alice is a student.
3. Therefore, Alice sleeps in Avonlea. [1,2]
```

`Names: Hamlet` alone does **not** make Hamlet a place. Place/time PPs require
an admitted whole NP, a name in the 1,677-entry public-domain Natural Earth
gazetteer, a declared place, or an admitted date/time expression. See
[the rules](docs/rules.md) and [gazetteer licence](validation/lexicon/LICENSE-places.txt).
Names and Places preserve spelling. Distinct entries colliding after Unicode
case folding and NFD diacritic stripping (such as `Zoe, Zoë`) are refused,
including across flags and headers. Identical repetitions retain the existing
idempotent merge behavior.

Tests that need the external corpora read `$ARGCHECK_CORPORA` and skip when it is
unset. Set it to the directory containing `bar-rounds`, the writer benchmark
outputs, `fol-check`, and `la2-launch`; keep their relative directory layout.
Small regression fixtures are included under `validation/testdata/corpus`.
The optional v47.8 audit manifest also expects `ai-safety/historical/arguments`
and `soundness-v44/audit/probes` below that directory.
