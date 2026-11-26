---
name: english-arg-validator
description: "Check a numbered argument for syntactically transparent validity with the deterministic `english-arg-validator` CLI (offline Go checker, no LLM). Use whenever drafting, checking, or repairing a premises-to-conclusion argument: write in the gate's numbered format, run `english-arg-validator`, read any step mismatch, and repair until it passes while keeping fidelity to the source text."
---

# english-arg-validator — deterministic validity check for numbered arguments

`english-arg-validator` checks numbered-argument syntax and cited inferences with
catalog **v48.8**, deterministically in Go, with no LLM or network access in local mode.

**Validity is syntactic: the gate is the standard. Never overrule a gate failure
with your own judgment that a step "obviously follows."** Rephrase into an
accepted form or make the missing link a visible premise. If no phrasing works,
report that the inference is outside the catalog rather than calling it valid.

**Fidelity to the source is your job, not the gate's.** The gate checks form,
not premise truth, source faithfulness, or whether supplied assumptions are warranted.

## Run it

This argument is `VALID` in strict and loose modes:

```bash
english-arg-validator <<'EOF'
1. If the student sleeps, then the student rests.
2. The student sleeps.
3. Therefore, the student rests. [1,2]
EOF
```

- Read a file with `english-arg-validator file.txt`, or stdin with
  `english-arg-validator < file.txt` or `english-arg-validator -`. Put flags first.
- **Strict (default, also `--strict`):** a closed grammar checks every statement,
  then structured rules check the cited inferences. Words outside seals must be
  in the appropriate lexicon or declared; declarations cannot override grammar.
- **`--loose`:** certifies the printed reading and warns where another reading
  exists. Its claim is **"valid on the printed reading"**. Read the readings and
  warnings against the source; switching modes does not repair source fidelity.
- **`--mode legacy`:** the frozen v47.9.10 gate, kept for compatibility only.
- `--json` prints structured reports; strict line certificates include FOL and
  canonical readings. `--paraphrase` prints passed-step readings.
- `--quiet` prints the verdict plus any declaration summary/warnings.
- `--forms` prints a version line followed by **122 inference forms**. This is
  the catalog listing, not a promise that every form is available in every mode.
- `--version` uses the format
  `entailment gate catalog v48.8 (english-arg-validator@<build stamp>)`.
  With `go run ./cmd/english-arg-validator --version`, it prints
  `entailment gate catalog v48.8 (english-arg-validator@unknown (build with go build, not go run))`.
  Verdict headers instead use `gate catalog v48.8; local english-arg-validator@<build stamp>`.
- Exit codes: `0` valid, `1` not certified, `2` input/operational error;
  `3` local/remote divergence when using `--both`.
- `NOT CERTIFIED` can mean a syntax/grammar refusal or an unmatched inference.
  It does not establish invalidity. Read the rule ID and mismatch before repairing.
- Install with
  `go install github.com/bits-notes/english-arg-validator/cmd/english-arg-validator@latest`
  or `./install.sh` from a checkout.

## Format (strict)

- **Premises:** numbered statements ending in a period, without trailing citations.
- **Conclusions:** end with citations to earlier steps, as in the run example.
  Leading `Therefore`, `So`, `Thus`, or `Hence` is optional and case-insensitive,
  with an optional comma. A marker without terminal citations is a syntax error.
- **Layout:** declarations before line 1; numbered steps sequential from 1,
  without blank lines, leading/trailing spaces, code fences or inline commentary.
  The final step must be a conclusion.
- **Connectedness:** every premise and scoped step must support a later step.
  Root premises may follow intermediate conclusions; citations still point backward.
- **Fitch subproofs:** prefix each active depth with `| `, open with `Suppose`,
  and discharge by citing the full range. Outside a closed subproof, do not cite
  individual interior lines. See `docs/strict-grammar.md` for supported binders.
  Ordinary-if restrictions still apply; a subproof cannot bypass them.

## The repair loop

1. **Draft** in the numbered format and run the gate in the intended mode.
2. **Read each refusal:** distinguish grammar from inference failure. Align
   clauses, make scope explicit, split multi-hop jumps, and correct citations.
   Where a hint identifies inert citations, remove them.
3. **Supply missing links visibly:** add an unstated premise explicitly and tell
   the user it was supplied. Never hide it inside an existing premise or a seal.
4. **Re-run until `VALID`**, or report the remaining limitation. Include the final
   numbered argument, mode, declaration summary and version stamp in the result.

**Source fidelity while repairing:** keep every substantive qualifier and scope
restriction. Change only surface syntax needed by the gate. Record any hedge
that cannot be represented outside the argument and flag the encoding's limitation;
never silently strengthen the claim. Passing by watering down or overstating the
source is a failure. For sentence ledgers, anchored/supplied premises and fidelity
passes, see `skills/formalize-from-source/SKILL.md`.

## Passing is not the same as reconstructed

An ad hoc conditional from all the premises to the desired conclusion can put
all the disputed weight into one bridge. Certification of that bridge's use is
not a reconstruction of the author's reasoning. State the general rule the author
actually relies on, then instantiate it. Mark supplied bridges and justify them
against the source separately.

## Writing so the gate can see the inference

### Strict conventions (catalog v48.8)

- **Vocabulary:** use admitted names, nouns, adjectives and finite verbs, or
  declare them below. Capitalization alone is not a substitute for a declaration.
- **Matching:** outside seals, case and whitespace normalize; preserve lexical
  wording and tense. Synonyms and paraphrases need visible connecting premises.
  Inside seals, preserve the payload verbatim, including case and spacing.
- **Negation:** use the grammar's grammatical negation or whole-statement
  `it is not the case that (...)`. Moving negation across a definite or possessive
  description is restricted; do not assume those readings are equivalent.
- **Descriptions:** strict treats `the N` as a constant, not a Russellian
  existence-and-uniqueness assertion. State identity explicitly with `is identical to`.
- **Identity:** literal substitution reaches admitted term positions. It cannot
  reach explicit mentions or seals, including a sealed predicate's subject.
- **One hop per step:** cite only the support for that inference. Probe unfamiliar
  constructions before writing a long chain.
- **Unsupported English:** modals, attitude clauses, fronted frames, unrestricted
  adverbs and implicit scope are not freely admitted. Follow the diagnostic;
  declare vocabulary only when vocabulary is the problem.

### Sealed atoms: "Trust the brackets"

`[predicate]` after a subject and a whole `"statement"` are opaque, trusted
stipulations. The gate treats the content as one atom and never looks inside it
**to derive its internal meaning or infer from its words**. This is not permission
to evade the existing closure, input or conditional-consequent checks: v48.8
added no new in-seal word lists and removed none of those checks.

A seal replaces the whole predicate, including its verb. This is `VALID` in
strict and loose:

```text
1. If Ada [has an entry pass], then Ada sleeps.
2. Ada [has an entry pass].
3. Therefore, Ada sleeps. [1,2]
```

A quoted statement is a zero-argument atom, supports propositional rules only,
and is refused beneath quantifiers. This reiteration is `VALID` in both modes:

```text
1. "The signal is ready".
2. Therefore, "The signal is ready". [1]
```

Seals must be closed. The retained restrictions in `docs/strict-grammar.md` and
`docs/rules.md` exclude:

- Personal/possessive pronouns, reflexives (including `self` and `oneself`),
  schematic letters `X`, `Y`, `Z`, `W`, outer-bound variables and scaffold anaphors.
- Reciprocals (`each other`, `one another`); `this/these/those`, `that` + noun;
  `in question`, `the former/latter`, `said/aforementioned N`, `the same N`,
  `such N`, `respectively`, `respective`, and `the N concerned`. Degree
  demonstratives are an exception; a complementizer before a name is not `that N`.
- Contracted/clipped bound forms such as `'em`, `'im`, `y'all`, `theirself` and
  `hisself`; under quantified/bound/schematic subjects, the binder's noun in any
  form and `other/another` are also excluded.
- Empty/nested seals, embedded quote delimiters and input-allowlist violations
  such as zero-width characters or disguised letters. Explicit escapes cannot
  add term slots to a seal.

Under quantified/bound/schematic subjects, and in detached sealed consequents,
reviewed-token allowlists still apply. Detached consequents also retain guards
for conditional subordinators/inversions, counterfactual mood, clause-level
punctuation and absolute conditionals. Use the detailed lists and diagnostics
in `docs/rules.md` (v48.3–v48.8); "trusted" does not mean all payloads certify.

**Sealing a phrase containing a quantifier blocks instantiation through it.**
The quantifier becomes part of the opaque payload. Do not seal a quantifier
position error when the inference needs that quantifier.

### Quantifiers and relations

In strict, put a quantified noun phrase first. To bind a relational object,
use `is such that` and `that N`. The following is `NOT CERTIFIED` in strict
(`strict.quantifier_position`), although loose certifies its printed reading:

```text
Names: Imani
1. Imani greets every student.
2. Ada is a student.
3. Therefore, Imani greets Ada. [1,2]
```

Repair it as follows (`VALID` in strict and loose):

```text
Names: Imani
1. Every student is such that Imani greets that student.
2. Ada is a student.
3. Therefore, Imani greets Ada. [1,2]
```

Do **not** seal the first predicate. This is `NOT CERTIFIED` in both modes:

```text
Names: Imani
1. Imani [greets every student].
2. Ada is a student.
3. Therefore, Imani greets Ada. [1,2]
```

Only `is such that` introduces the readable anaphoric binder. Multiple matching
noun binders make `that N` ambiguous; use distinct nouns or explicit variables.
Within an N-binder, `the N` is not a substitute for `that N`. For deep scopes,
use the explicit-variable grammar in `docs/strict-grammar.md`, not an opaque seal.

## Contradictions between encodings vs contradictions between authors

Two passing encodings that contradict each other do not establish that their
authors disagree. Check every contradicting claim against source quotations,
including quantifiers, scope and terminology. Align vocabulary only when both
sources warrant it. Keep hypothetical or persona arguments separate from each
author's own commitments.

## Coverage and limits

Strict certifies its controlled grammar with structured inference rules; loose
certifies a printed reading. Neither judges truth or faithfulness, supplies
unstated premises, or tolerates arbitrary paraphrase. Neither promises complete
proof search or coverage of unrestricted English.

Use `docs/strict-grammar.md` for strict syntax and `docs/rules.md` for the catalog
and mode-specific restrictions. Historical examples in the rule reference run
in legacy mode; do not assume they pass under the current default.

## Make and/or scope explicit

Group every compound member. A compound inside another compound or conditional
needs its own enclosing parentheses. `either (...) or (...)` is inclusive.
Do not rely on commas or inferred precedence to disambiguate mixed connectives.
This extraction is `VALID` in strict (loose refuses this wording):

```text
1. Both (Ada sleeps) and (either (Ada rests) or (Ada dances)).
2. Therefore, Ada sleeps. [1]
```

### Read back the certified reading

Inspect strict canonical/FOL line certificates or loose printed readings and
warnings. Check scope, referents, quantifiers and hedges against the source.
An opaque atom is not an independently analyzed English claim. A changed reading
is a fidelity problem even when the inference passes.

## Ordinary-if restrictions

Ordinary English `if` is not unrestricted material implication. Do not assume
conditional chaining, contraposition, antecedent strengthening, or-to-if,
negated-conditional elimination or detachment of nested conditionals is available.
Use supported MP/MT with the actual premises and obey `cond.*` diagnostics.
Conditional proof has restrictions too; it cannot import arbitrary contingent
facts to manufacture a conditional. Keep an unsupported conditional visible as
a premise requiring support rather than hiding it in a proof or notation change.

## Declare unlisted vocabulary

Headers precede line 1. The following exact syntax is accepted and the argument
is `VALID` in strict; loose refuses the final conjunction with the invented verb:

```text
Names: Zora
Nouns: quuxtron
Adjectives: glimmish
Verbs: glorp:glorps
1. Zora is a quuxtron.
2. Zora is glimmish.
3. Zora glorps.
4. Therefore, both (Zora is a quuxtron) and (Zora is glimmish). [1,2]
5. Therefore, both (both (Zora is a quuxtron) and (Zora is glimmish)) and (Zora glorps). [4,3]
```

Entries are comma-separated. `Verbs:` accepts a base or `base:third-person`;
regular inflections are available. Strict also accepts local noun compounds.
`Places:`, `Adverbs:` and `Plural nouns:` serve their documented categories;
plural declarations detect unsupported plurals rather than licensing them.
Declare each word of a multiword name separately. Conflicting categories and
closed grammar/scope words cannot be repaired by declarations.

Repeatable flags include `--name`, `--noun`, `--adjective` and `--verb`.
`--emit-header` saves merged declarations with the argument; header emission
alone is not certification. Keep declarations with the certified text and review
unused-entry warnings. Strict verb declarations do not promise loose recognition.

## Applying a principle to a hypothetical case

Strict's undeclared `X`, `Y`, `Z`, `W` in term positions introduce universal
closure; declaring one as a name disables that role. Instantiate a principle
without silently adding premises or chaining conditionals. This is `VALID` in
strict and loose:

```text
1. If X sleeps, then X rests.
2. Therefore, if Ada sleeps, then Ada rests. [1]
```

Preserve scope and wording during instantiation. For more complex principles,
check the grammar and run a small probe before relying on a schematic reading.
