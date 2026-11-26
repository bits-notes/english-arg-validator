# Entailment Gate — Coverage and Known Limits (catalog v48.0)

<!-- Current release: see the v48 section, docs/strict-grammar.md and the CLI modes. Earlier release notes below are historical. -->

**Type:** reference
**Status:** current as of catalog v48.0

Coverage is the controlled-English catalog fragment. v47.1 treats ordinary if separately from material implication; factual propositional and extensional quantifier rules remain available. Bounded model tests do not prove completeness or soundness for unrestricted ordinary conditionals.


The gate checks whether each step of a numbered argument is an instance of a
catalog form, with clauses matched verbatim. Any valid argument can be made to
pass by stating the missing logic as a visible premise (a bridging conditional,
an identity, a schematic rule). This page lists which inferences the gate
**verifies itself** and which ones it can only accept as premises. Update it
whenever a catalog version changes coverage.

## What is covered

- **Propositional logic, completely.** Every valid argument built from if,
  and, or, not and if-and-only-if is derivable with the one-step forms (v0–v13)
  plus Fitch subproofs (v14): conditional proof, reductio, proof by cases.
  Explosion and excluded middle are derivable in a few steps; they are refused
  only as one-step jumps from unrelated premises.
- **Monadic and flat n-place first-order logic.** every/some/no over one-place
  predicates, two-place relations with a quantifier on either side and both
  scope readings checked (v17), extended to n-place atoms (v22), universal generalization and existential
  elimination with fresh-name checks (v14/v17). Since v47, the public gate
  requires explicit binders for mixed quantifier order except the v47.5
  every/each/all-first convention; v47.3 admits literal quantified object
  domains. The legacy inference engine does not bypass the remaining guards.
- **Identity:** substitution (blocked inside that-clauses and modal/deontic
  contexts), symmetry, reflexivity.
- **Basic modal logic (system T):** possibility introduction, duality,
  distribution.
- **Counterfactuals (v19):** the Lewis VW rule set, with material rules
  blocked wherever they are invalid for counterfactuals.
- **Properties (v20–v21):** `a has the property of being F`, instantiation,
  "some property", shared and distinguishing properties, Leibniz's law in both
  directions, property generalization by subproof. Induction is usable as a
  schematic premise (`If zero is X and the successor of every number that is X
  is X, then every number is X.`).

## Permanent non-goals

These will not be added. The workaround is always a visible premise.

| Limit | Example that fails | Why it stays out | Workaround |
|---|---|---|---|
| Paraphrase and synonymy | `the road is wet` vs `the street is wet` | Verbatim matching is what makes the gate transparent; paraphrases require explicit premises | Premise stating the two are the same (identity or biconditional) |
| Properties of properties | `Socrates has every virtue.` + `Being courageous is a virtue.` ⊢ `Socrates is courageous.` | Bearers must be individuals; letting properties bear properties reintroduces Russell's paradox | Read "virtue" as an ordinary noun (`Courage is a virtue.` ⊢ `Socrates has courage.` passes), plus one premise per virtue linking `has courage` to `is courageous` |
| "Most" and other proportional quantifiers | `Most voters want X.` + `Most voters want Y.` ⊢ `Some voter wants X and Y.` | Not expressible with every/some/no at all | State the step as a conditional premise and apply modus ponens |
| Non-deductive inference | inductive, probabilistic, best-explanation arguments | The gate certifies deductive validity only | Write the inductive link as a premise (`If the evidence is E, then probably H.`) and the gate checks the structure around it |

## Not built yet (would fit the current design)

| Limit | Example that fails | Workaround today |
|---|---|---|
| Counting and arithmetic | `Three senators voted yes and two voted no, so at least five voted.` | State the arithmetic as a premise |
| Tense and ordering | `It rained before the meeting.` + `The meeting was before lunch.` ⊢ `It rained before lunch.` | State transitivity of "before" as a premise |
| Verb predicates as properties | `Superman flies.` ⊢ `Superman has the property of being ...` | Write `Superman is someone who flies.` (copular) or add a premise |
| Counterfactual subproofs, `might` rules, bare `would V` | `If the match were struck, then the match would light.` has no plain form; `might` gets no rules | Bridging premises; `had gone` vs `went` also needs one |
| Modal logic beyond T | `Necessarily P.` ⊢ `Necessarily, necessarily P.` (S4) | Premise; which system holds is itself a substantive claim |
| Proving rules over predicates | concluding `If Plato is X, then Socrates is X.` (it can be used, not derived) | Use `has every property that` with property generalization (v20–v21), or assume the schema |
| Other property wordings | `Being just is a property that Socrates has.` | Use the canonical `Socrates has the property of being just.` |

## Out of scope for the gate

- **Premise truth:** the gate never judges whether premises are true.
- **Fidelity:** the gate never checks that an argument matches its source text.
- **Bridge squish:** an ad hoc `If [premises], then [conclusion]` always passes.
  Passing shows validity of the encoding, not that the reasoning was
  reconstructed.

## Writing so the gate can see the inference

Clauses match word for word after limited normalization (case, whitespace,
contractions, optional `then` after `if`, and simple elided copular
disjunctions). Synonym and paraphrase tolerance are outside the gate: if two
wordings should count as equivalent, state that connection as a visible identity
or conditional premise.

- **Canonical connectives:** write sentential negation as `It is not the case
  that X.`, disjunction as `Either X or Y.`, conjunction as `X and Y.`, and
  parenthesize nested biconditional sides as `(X) if and only if (Y)` (optionally
  prefixed by `It is the case that`). `It holds that` is ordinary text.
- **Quantifiers and agreement:** for singular instantiation use `Every man is
  mortal.` with `The traveler is a man.` (`All men are mortal.` does not match
  singular `a man`; use `All A are B.` + `All B are C.` for class syllogisms).
  Schematic placeholders (`U`, `V`, `W`, `X`, `Y`, `Z`) must agree in number with
  their bindings (`If X are fixed, ...` for plural subjects), and possessives
  (`X's`) and nested conditionals work.
- **Copular parsing and examples:** copular sentences split at their first ` is `,
  so give a short name to any subject containing an embedded `is` and state the
  identity as a premise. Keep parenthetical `such as ...` examples outside
  premises so they do not block placeholder binding.
- **General rules over ad hoc bridges:** to conclude one alternative rather than
  another, state the dichotomy (`Either we should use X or we should use Y.`),
  refute one side, and apply disjunctive syllogism. Replace ad hoc bridge
  conditionals with the general schematic or universal premise the argument
  relies on. See [`rules.md`](rules.md) for all 119 inference forms and worked
  examples.

## v22: n-place relations

Flat relations may have three, four, or more ordered argument positions. A
preposition separates each additional object position, for example
`Alice sends Parcel to Bob from Depot`. The verb and the ordered prepositions
must match verbatim. Changing an argument's role, dropping a position, changing
a preposition, or changing active to passive voice does not preserve the atom.

Universal instantiation, existential introduction, identity substitution, and
Fitch universal generalization and existential elimination apply to these
positions. Several membership premises can instantiate several universal
positions in one step; each citation must supply a used membership.

The sole new wording equivalence is the double-object / `to` alternation:
`Alice gave Bob a book` and `Alice gave a book to Bob` share the same three-place
atom. This applies to the verbatim forms give/gives/gave, send/sends/sent,
sell/sells/sold, offer/offers/offered, lend/lends/lent, hand/hands/handed, and
show/shows/showed. It does not equate different tenses or synonyms. Articles
`a` and `an` in these flat argument positions introduce existential binders.

Every ordering of the quantifiers is checked, up to **four quantifiers per
sentence** (at most 24 readings). A partially explicit `is such that` scaffold
fixes its outer binders; remaining quantifiers still receive every ordering.
Nested scaffolds can select a complete reading, for example:

```text
Some package is such that every courier is such that every recipient is such that that courier sends that package to that recipient.
```

More than four quantifiers yields a nearest-form error. There is no fixed
argument-position limit when at most four positions are quantified. This is a
restricted syntactic catalog, not general English parsing: new flat forms use
a single verb token, named or quantified noun phrases, and the preposition
vocabulary `to`, `from`, `with`, `for`, `at`, `in`, `on`, `into`, `onto`, `under`,
`over`, `through`, `between`, `beside`, and `by`. Prepositions inside a noun
phrase, repeated bound-class references in a scaffold, and
embedded negations beneath multiple scaffolds are not supported by the new
grammar. Prefer the prepositional form when double-object noun boundaries are
unclear. Existing two-place and copular forms retain their previous grammar.

The finite-model oracle independently translates the exercises to first-order
formulas and exhaustively searches domains of sizes 1–3, allowing empty classes
and co-denoting names. Boolean unit propagation prunes the search without
sampling models. This bounded check tests that the checker never accepts an
invalid argument; this is not proved over unbounded domains.

## v23: relative clauses

`F that A Rs` decomposes as F(x) and R(A,x); `F that Rs A` decomposes as
F(x) and R(x,A). `who` and `which` use the same rules. Unary clauses such as
`runner who runs` and n-place clauses such as `book that Alex gave Blair`
are supported. The filled clause must match verbatim; this path does not apply
the v22 double-object/to equivalence inside a relative clause.

Instantiation needs every conjunct of the restrictor. Existential introduction
needs both the restrictor and the body's facts. Predicate nominals can be
introduced from their two conjuncts or eliminated to either conjunct. Every
cited premise must contribute. Fitch existential witness assumptions state the
full restrictor and body; elimination exposes both class and relation, and the
existing fresh-name checks prevent witness escape. Universal generalization
also accepts relative restrictors.

Relative nouns may occupy subject or object positions under every/some/no.
The new path permits one quantifier per unscaffolded clause. To nest, use:

```text
Every hero that Sam admires is such that Pat admires every reader who visits that hero.
```

The scaffold fixes the outer scope, and instantiation preserves its entire
body. Unscaffolded relative clauses inside relative clauses receive a nearest
form diagnostic. Historical forms still run first, with unchanged parsing.

The new relative-clause verb vocabulary is deliberately bounded:
`lobbies`, `funds`, `admires`, `helps`, `visits`, `owns`, `reads`, `runs`,
`sleeps`, `smiles`, `works`, `gave`, `gives`, `sends`, `sent`, `sells`, `sold`,
`offers`, `offered`, `lends`, `lent`, `hands`, `handed`, `shows`, `showed`.
Other verbs, embedded negation, quantifiers inside the relative guard, and
unscaffolded nested relatives require separate explicit steps or a visible
bridging premise. There is no paraphrase, tense, or active/passive conversion.

The independent finite oracle translates relative nouns into conjunctions and
checks every new accepted exercise over domains 1–3, with empty classes and
co-denoting constants allowed. Invalid semantic look-alikes have countermodels;
Fitch checks cover local obligations and discharge. This is bounded evidence,
not a proof for arbitrary domain sizes. A redundant-citation rejection can
still be logically valid: class membership and a matching relation directly
entail their relative nominal, regardless of an unused universal premise.

## v24: explicit variables and structured FOL

The escape hatch binds a single lowercase letter with
`every x is such that BODY`, `some x is such that BODY`, or
`no x is such that BODY`. These mean unrestricted ∀x, ∃x, and ∀x¬ respectively.
Scope extends to the end of BODY; parentheses delimit a compound body or a
quantifier embedded in a connective. For example:

```text
1. every x is such that every y is such that every z is such that if x outranks y and y outranks z then x outranks z.
2. Therefore, every y is such that every z is such that if alice outranks y and y outranks z then alice outranks z. [1]
```

The body accepts identity, unary `NAME is PREDICATE`, verbatim binary verbs,
and three/four-place relations with `to`, `from`, or `with` separators.
The original core uses single-token names and predicates; v25 also provides
lossless name and atom escapes (below). `x gave y a book` is also supported: the article contributes
an existential book restrictor, inside the explicit binders. Arbitrary English
noun phrases, modal contexts, and relative clauses are not parsed by this core.
Use the existing readable grammar for those forms.

Use `(A) and (B)`, `either (A) or (B)`, `if (A) then (B)`,
`(A) if and only if (B)`, and `it is not the case that (A)` to fix boundaries.
Quantifiers can occur anywhere in these formulas. An unbound single-letter or indexed
term or rebinding an enclosing variable is an error in the fallback, including
when instantiating a quantified premise. Legacy single-letter names and
schematic placeholders retain their historical meaning outside fallback proofs;
they are not newly interpreted as free logical variables.

Normal phrasing remains the default. Legacy sentences keep their old parser
and schema priority. Explicit single-letter or indexed binders opt into the structured
parser, so legacy opaque matching cannot accept a malformed binder or split
its body into an unbound conjunct. Other structured forms are considered only
after the historical gate rejects the step.

The readable grammar retains its four-quantifier cap. The fallback does not
use that cap or enumerate scope readings. In v25 a variable is a letter
optionally followed by digits (`x`, `x1`, `y12`). The renderer uses all 26 bare
letters, then `x1`, `x2`, and so on. There is no numeric binder limit.
Disjoint scopes may reuse variables; rebinding an enclosing variable and free
variable occurrences remain errors. The implicit book witness also draws from
this unbounded alphabet. Use `name{x}` for a constant whose spelling looks like a variable.

For unrestricted Fitch generalization use `Let witness be arbitrary.`.
The declaration introduces a fresh object name without a class assumption;
its usable fact is reflexive identity. Derive the body for that name and
cite the whole range to conclude `every x is such that BODY`.
`Let witness be an arbitrary F.` retains the older, class-restricted meaning;
it cannot establish an unrestricted universal. Existential elimination assumes
the whole instantiated body, and checks that the witness occurs neither in
any earlier line nor in the discharged conclusion. The freshness check is
conservative, including earlier closed subproofs; use a new name each time.

All propositional introduction/elimination rules, quantifier rules, and identity
rules operate on the structured AST. Equality substitution can replace a chosen
subset of name occurrences, including beneath quantifiers, while leaving bound
variables unchanged. It does not enter opaque or modal contexts. A cited
`contradiction` supports contradiction elimination. This does not change the
historical rejection of a direct two-premise explosion jump.

## v25: notation equivalence and legacy audit

`notation equivalence` cites exactly one premise, with no subproof ranges. Both
sentences must have exactly one reading up to alpha-equivalence, and those
readings must be alpha-equivalent. It works in either direction. It does not
perform semantic-equivalence search, synonym matching, or paraphrase. Existing
forms retain priority and therefore may still report self-entailment or FOL
reiteration for a conversion they already accepted. The new form is append-only.
An ambiguous conversion reports: **use is such that to fix the reading**.
Even two universally quantified readings that commute logically are distinct
for this test: logical equivalence is weaker than alpha-equivalence.
The historical every-reading checks are unchanged.

The audit inventory in
[`legacy_v24_sentences.json`](../validation/testdata/legacy_v24_sentences.json)
contains every distinct readable sentence observed in accepted arguments during
the unchanged v24 validation suite at baseline `7636479`: fixtures, golden
cases, catalog cases, and generated oracle cases. Capture occurs at the gate
boundary, after expansion, so dynamically constructed arguments are included.
Arbitrary-name declarations and explicit-variable sentences are excluded.
The legacy capture was produced from a v24 checkout. Each row
records its sentence, source argument forms, and any named exception. Source
forms are provenance, not independent semantic coverage of every rule.

Current results are recorded in the table below. The conversion test directly
requires notation equivalence and separately passes each direction through the
public gate. Each successful rendering is checked against both the explicit
parser and the historical reading enumerator; neither may change its meaning.
New readable atoms cannot bypass the existing ambiguity checks through the FOL
fallback: a newly parseable unscaffolded formula must have one matching legacy
reading before it can be used by that fallback. Newly supported compound
fallback inputs must also use the renderer's parentheses; readable prose keeps
its historical one-step schemas and precedence guards.
The inventory records 106 source forms overall. Source-form provenance from a
modal/property argument does not establish a FOL translation of those operators.
Exact sentence-level exceptions remain in the JSON inventory.

**6,386 sentences; 3,550 bidirectional conversions; zero conversion failures;
2,424 ambiguous; 412 non-FOL; zero remaining lexical/opaque exceptions.**
All 3,434 prior conversions remain. The final 116 exceptions are resolved,
without reclassifying any sentence. Successful conversions cover 96 source forms,
with 177 bounded oracle samples (domains 1–3), plus hand-specified lexical cases
and propositional tautology/non-tautology checks.

| Category | Before | After |
| --- | ---: | ---: |
| Converted both ways | 3,434 | 3,550 |
| Multiple non-alpha-equivalent readings | 2,424 | 2,424 |
| Non-FOL modal, counterfactual, or property grammar | 412 | 412 |
| Variable-shaped constants | 89 | 0 |
| Lexical atoms without a unique explicit parse | 13 | 0 |
| Changed lexical segmentation or operator structure | 9 | 0 |
| Historical parenthesized-parser conflicts | 4 | 0 |
| Opaque scope/connective syntax conflict | 1 | 0 |

### Lossless lexical notation (v25 additions)

`name{x}` and `name{y2}` denote constants with those spellings, even inside a
binder using the same spelling: `every x is such that x admires name{x}`.
Bare legacy names retain their prior behavior outside explicit bodies.
For other lexical boundaries, `name{"claim that the store is nearby"}` quotes
a complete name. Quoted names use JSON string escaping; decoded names are
case-normalized. Names beginning with internal-marker characters remain constants,
never variables; `name{"$slot0"}` does not denote a bound slot.

`atom{"works/with", "alice", x}` fixes a verbatim predicate symbol and its
ordered terms. Quoted arguments are constants; unquoted arguments must be bound
variables. The number of arguments fixes the arity. A unary predicate uses the
existing `is/` symbol, as in `atom{"is/red", "alice"}`. With no arguments,
`atom{"either it rains"}` denotes exactly that normalized zero-place proposition.
JSON quotes protect commas, parentheses, connective words and scope text from
structural parsing. The renderer JSON-escapes brackets and repeated or non-ASCII
whitespace so numbered-argument preprocessing cannot treat them as citations or
collapse a literal label. Use `\u005b` / `\u005d` for literal square brackets. Curly braces keep this notation distinct from bracketed
step citations. No natural-language meaning is assigned to a newly quoted
predicate: the symbol and arity must match exactly.

The renderer first tries ordinary phrasing and checks that its parsed AST is
identical, including the historical parenthesized parser. When lexical boundaries
would change, it uses the atom escape. This resolves `works with` boundaries,
that-clause copulas, restricted-existential lexical leaves, opaque `either ...`
leaves, and the nested-relative scaffold in the audit without changing their
recorded readings. A scaffold represented by the legacy enumerator as an opaque
atom stays opaque; the escape does not invent internal quantifier semantics.
The audit still requires the public gate to accept both directions. Conversions
of that-clause or opaque labels do not establish their intended English semantics.

The escape syntax selects the explicit parser; existing prose recognizers and
inference forms are unchanged (introduced in v25 without adding an inference
form; the current catalog is **v42.1**). Tests cover capture,
arity/order distinctions, malformed/free variables, literal structural text,
reserved names, and JSON-escaped eigenname freshness.

Exceptions are pinned per sentence. The test fails if any classification changes;
`ARGCHECK_UPDATE_LEGACY=1` is an explicit ledger-update operation, not normal
verification. No unsupported alternative is discarded to obtain a unique
renderable reading. The bridge enumerates candidates conservatively; two
non-alpha-equivalent candidates suffice to refuse it.

G1 evidence: the original 2,000 v24 round trips remain unchanged. A new seeded
1,000-formula generator uses large variable sets for one fifth of its formulas:
200 formulas bind 30–40 distinct variables, all occurring below the full prefix.
Every formula round-trips; large formulas also pass gate reiteration and, when
universally headed, instantiation. Separate cases test depths 26, 27, 30, and 64,
indexed binding errors, disjoint scopes, and implicit witnesses after 26 binders.

## Completeness (FOL with identity)

**Scoped claim.** For every finite argument whose premises and conclusion
are sentences of the controlled grammar, each with exactly one closed,
function-free FOL= reading up to alpha-equivalence, if that argument is valid
over nonempty domains, the gate accepts some derivation of it. The derivation
may use catalog one-step forms, Fitch subproofs, notation equivalence, and
explicit-variable intermediate lines. This is existence of a finite derivation,
not a claim that any valid argument is accepted in one step or automatically
found by the checker. Modal, counterfactual, and property quantification are not
FOL= readings and are outside this claim, as is that-clause grammar.

**Verdict: Established over the stated scope.** This is a constructive
implementation-correspondence argument, not a machine-verified metatheorem and
not a claim about unrestricted English. “Reading” here means the gate's own
normalized controlled-grammar reading. The evidence comprises the round trips,
legacy bridge audit, rule inventory, bounded oracle, and this proof sketch:

1. **Notation bridge.** For a sentence with one closed FOL= reading, the legacy
   enumerator supplies its AST without discarding competing candidates.
   `notation equivalence` compares this AST with the rendering by
   alpha-equivalence. The literal atom notation specifies exactly a symbol,
   arity and ordered terms; name escapes distinguish constants from variables.
   Thus lexical segmentation and structural-looking opaque labels no longer
   prevent rendering. The audit exercises all 3,550 single-reading FOL rows in
   both directions, with no residual exceptions or reclassifications.
2. **Underlying calculus.** The completeness argument relies on the standard
   completeness of classical natural deduction for function-free FOL with
   identity over nonempty domains. Every valid finite sequent in that language
   therefore has a finite natural-deduction derivation.
3. **Rule translation.** Translate that derivation to the structured AST rules:
   conjunction/disjunction/conditional/biconditional introduction and elimination,
   negation and classical reductio, contradiction elimination, quantifier
   introduction/elimination, reflexivity and selective identity substitution.
   These rules inspect AST constructors, not predicate spellings or fixed
   quantifier depths. Fitch ranges express discharge. Fresh eigenname renaming
   meets the conservative requirement of freshness even in earlier closed
   subproofs; the finite derivation leaves infinitely many fresh names available.
   The unchanged inventory checks 50 instances of each of 18 rules (900 total).
   Decoded quoted names participate in freshness checks, so escaping cannot hide
   an eigenname in an earlier premise or the discharged conclusion.
4. **Intermediate formulas.** By structural induction, render every atom with
   its exact symbol and terms, equality with escaped names where needed, each
   connective with parenthesized children, and each quantifier with a fresh
   indexed variable. The variable alphabet is unbounded. Each finite formula
   has only finitely many forbidden lexical tokens; bound variables can be
   alpha-renamed to avoid them. Parsing reconstructs the same AST up to alpha
   renaming. Ordinary phrasing is only an optimization when the equality check
   succeeds; literal notation supplies the general atomic construction.
   Evidence includes the unchanged 2,000 v24 round trips, 1,000 v25 round trips
   (200 with 30–40 simultaneous binders), and literal-boundary tests.
5. **Composition.** Convert the premises to explicit notation, translate the
   finite derivation rule by rule, and convert its conclusion back. This gives
   an accepted finite derivation, not an automatic proof-search algorithm.

The finite tests support this construction and catch implementation mistakes;
they test that the checker never accepts an invalid argument (tested, not
proved), rather than proving completeness or validity over unbounded domains. The
argument depends on the stated parser/AST correspondence and standard natural-
deduction completeness, not on extrapolating a bounded oracle result.

Outside the claim:

- Ambiguous readable sentences retain every-reading checking. `is such that`
  fixes quantifier scope; the lossless lexical notation then crosses the bridge without paraphrase.
- Function terms are absent. FOL= with names and no function symbols still has
  a complete natural-deduction calculus for that signature; omitting functions
  is a signature restriction, not an incompleteness of that calculus.
- Counting bounds 1–5 are identity-based FOL abbreviations (v26). Larger bounds
  and general arithmetic remain outside the supported surface grammar.
- Unambiguous subject descriptions are identity-based FOL abbreviations (v27).
  Expansion and contraction use the exact Russellian AST with a negated
  two-distinct-witness uniqueness bound. This adds a notation bridge, not a
  stronger logic. Explicit narrow negation is unambiguous; surface "the F is
  not G" remains outside this single-reading completeness claim. Historical
  certificates retain their previous semantics rather than a retroactive
  Russellian every-reading check (see the v27 compatibility exception below).
- Modal, counterfactual, property and that-clause grammar are outside the
  function-free FOL claim. An opaque propositional letter carries no internal
  modal or attitude semantics.
- Paraphrase remains a permanent non-goal. Zero-place atoms render verbatim;
  different normalized clauses remain independent propositional letters.

A bounded finite-model oracle tests that the checker never accepts an invalid
argument; this is not proved: the oracle checks domains 1–3, empty predicate
extensions, and co-denoting names. v24 checks a fixed 10/50 sample of every
inventory rule, plus exercises and local Fitch obligations with eigenname
closure. v25 adds bidirectional conversion samples and independently hand-built
meanings for representative readable sentences, alongside ambiguity and
near-miss rejections. The identical-AST criterion preserves truth conditional on
faithful parsing; the tests do not prove faithfulness for arbitrary English or
that the checker never accepts an invalid argument over all domain sizes.

Bare opaque text containing an active bound-variable token remains conservatively
rejected inside that scope. This does **not** block the claim: use a fresh binder.
For example, `every x is such that x would admire alice` is rejected, whereas
`every y is such that x would admire alice` has an opaque zero-place body and
round-trips. Alpha-renaming preserves the formula; it does not turn the literal
`x` in that opaque label into an individual argument. The renderer avoids such
opaque-token collisions when selecting binders. Explicit atom quotes also mark
literal text unambiguously. Tests cover the rejection, fresh renaming, rendering
and public-gate instantiation.

Other practical limits are the readable four-quantifier cap, explicit-variable
intermediate lines, and ordinary finite input/stack/memory resources.

## v26: counting quantifiers

`At least n`, `at most n`, and `exactly n` accept digits 1–5 and words one–five.
The private parser expands these into n existential witnesses with pairwise
inequalities, the negation of n+1 such witnesses, or their conjunction.
Introduction/elimination converts both ways with explicit FOL definitions.
Other rules cover exact-count bounds, inconsistent bounds, uniqueness, and a
larger class versus its smaller subset. These are structural rules over identity
definitions; production never uses bounded model search for acceptance.
Fitch discharge reuses the existing FOL checker on expanded definitions.

The readable surface accepts subject counts, copular predicates, existing
relation vocabulary, and single relative clauses. `signed` and `wrote` are
recognized privately; historical lexical candidate sets are unchanged. Simple
plural classes use a final-s spelling. Other morphology, nested count phrases,
ambiguous scope, and general arithmetic require explicit formalization.

Uniqueness requires membership in the counted class. Inferring `No person other
than Scott wrote Waverley` from `Exactly one person wrote Waverley` and `Scott
wrote Waverley` alone is invalid because it lacks
`Scott is a person`: a nonperson Scott and a distinct person may both write
Waverley. The two-object countermodel forces rejection. Adding that membership
as a separate cited premise (or in the cited ground conjunction) yields the
intended VALID uniqueness step.

The v26 tests check accepted local and discharged proof obligations over domains
1–4, including empty extensions and co-denoting names, and compare all 15 count
abbreviations against independently assembled identity formulas. Counts 4 and
5 have vacuous lower-bound checks on smaller domains; these bounded checks test
that the checker never accepts an invalid argument (tested, not proved). Invalid
exercises each require a countermodel.

Compatibility: existing successful proofs keep their historical schema and
report; counting is a fallback for new inferences. Explicit out-of-range bounds
receive the counting-bound diagnostic only after historical paths decline the
step. Non-numeric adverbial uses do not activate the counting quantifiers. The
290-argument corpus comparison checks both verdicts and normalized report hashes.

## v27: Russellian definite descriptions

`The F is G` expands to existence with predication plus at most one F:
`∃x(Fx ∧ Gx) ∧ ¬∃x∃y(Fx ∧ Fy ∧ x ≠ y)`. This is equivalent over nonempty
domains to Russell's `∃x(Fx ∧ ∀y(Fy → y = x) ∧ Gx)`. The oracle independently
uses the latter universal-identity analysis. Production reuses v26's counting
definition and checks syntactic rule instances; it performs no model search.

Supported forms are description definition, substitution, introduction,
elimination, uniqueness, and negation. Introduction
accepts existence-with-predication plus uniqueness, or a named member and its
predication plus an at-most-one/exactly-one bound. Elimination returns the
existential conjunct, uniqueness conjunct, existence alone, an exact count,
or membership of an identified witness. Definition expansion/contraction
connects descriptions with the explicit FOL calculus. Fitch discharge uses
the existing scope and eigenname checker on translated definitions.

Subject descriptions support one relative clause, including n-place relations,
and literal of-phrases: `author of Waverley` denotes the ordered author-of
relation to Waverley. No synonyms or differently written relative restrictors
are equated. Bare capitalized copular complements denote names; lowercase
complements denote predicates. Explicit `is identical to` removes this surface
convention. Nested descriptions, descriptions in arbitrary argument positions,
and unrestricted English remain outside this extension; write explicit FOL
intermediate lines. At most 16 readings per compound and 12 distinct clauses
per fallback step are considered.

The fallback requires a real witness term in an atomic predication (or its
negation); an opaque zero-place clause is not a description predicate. Binary
conjunctions and disjunctions in this fallback require parentheses around both
operands. Readable `either`, `both that`, and biconditional scaffolds remain
with the legacy gate, so description expansion cannot change their scope.

**Present King of France.** `The present king of France is not bald` admits
both existence/uniqueness with negative predication (wide) and negation of
the entire positive description (narrow). The description fallback requires
every combination of admissible premise and conclusion readings to validate;
repeated occurrences of the same clause share a reading. Explicit `It is not
the case that the present king of France is bald` fixes only the narrow
reading. Neither reading is silently discarded.

**Compatibility exception.** The v26 gate always runs first. Its successes
and full reports are preserved, and failed new attempts return the original
v26 diagnostic. Consequently, the old certificate from explicit narrow
negation to surface "the F is not G" still passes: v26 treats these as ordinary
clausal negation, whereas Russellian wide scope has a countermodel with no F.
A regression test pins both this unchanged report and its independent
Russellian countermodel. Thus legacy preservation and a retroactive universal
Russellian validity check cannot both hold; v27 preserves legacy behavior
as required. No description-specific error overrides an old VALID result.

Opaque that-clauses, attitudes, modal and deontic contexts expose no substitutable
terms. Invalid look-alikes cover missing existence, missing uniqueness, opaque
substitution, scope, unnamed witnesses, and changed restrictors.

Validation includes 20 valid and nine invalid fresh exercises, independent
finite-model checks over domains 1–3, 39 surface-reading equivalence checks
over domains 1–4, and Fitch local/discharge obligations. Empty extensions and
co-denoting constants are included; bounded checks test that the checker never
accepts an invalid argument (tested, not proved). The public corpus retains 24 sentences of fewer than 30 words.
Each is checked under modus ponens and
an unrelated-premise rejection, comparing complete v26/v27 step reports.
The source index records neutral source IDs and line numbers.

## v28: schematic substitution and premise placement

The form list is unchanged: these are extensions of identity substitution and
schematic modus ponens. Historical successful certificates retain priority.

Bare-and schematic antecedents now accept up to **ten conjuncts**, with one
used cited premise per conjunct. The matcher binds in antecedent order and
backtracks immediately on incompatible premises instead of allocating every
premise permutation. Repeated category conjuncts and `from Y` retain their
verbatim meanings. Unsplit `and` tokens can remain inside a conjunct if its
whole text matches a cited premise. Plain partition enumeration retains its
12-boundary bound. Existing explicit `, and it is the case that` scaffolds
retain their older supported lengths. A failed branch names its first unmatched
conjunct and the binding in force; diagnostics select the branch with most
matched conjuncts, deterministically. Exceeding the bare-and conjunct limit
reports `antecedent has N conjuncts; the limit is 10`.

`U`, `V`, and `W` join `X`, `Y`, and `Z` for schematic instantiation of a premise.
The original alphabet is tried first, preserving old certificates that use the
new letters literally. Otherwise the extended alphabet requires the same
binding everywhere and forbids an unbound consequent variable. This extension
does not change explicit lowercase FOL binders or existential-placeholder syntax.

The identity fallback accepts `is identical with` as well as `is identical to`.
It recognizes whole gerund terms and coordinated proper names stipulated by an
identity, in a copular subject or a terminal object of the controlled transitive
register (`deserves`, `admires`, `praised`, `praises`, `helps`, `helped`,
`receives help from`). For example, `Standing as an equal` can replace
`being recognized as a peer` as the object of `Every citizen deserves ...`.
Coordinated proper names require capitalized words in each coordinand.

The fallback replaces a complete term, never a predicate or part of a longer
word/name. It retains quotation, attitude, sentential modal and bound-definite
safeguards. Bare adjectival `necessary`/`possible` conjuncts (optionally modified
by `not`, `always`, `often`, or `sometimes`) are read as predicates of the
subject, allowing `Ada is necessary and often obligatory`; this does not expose
names inside `It is necessary that ...`. The new fallback requires one complete
term occurrence on each side. Historical all-occurrence and structured FOL
identity rules retain their existing behavior, including selective substitution
where the structured rule explicitly permits it.

Root premises may follow inferences or completed Fitch subproofs. Citations
must still point backward and obey subproof visibility. Ordinary premises cannot
be inserted at a nonzero proof depth. Fresh-name checking also scans later open
premises before discharge: a late existential containing the witness name must
not license a circular existential elimination.

**Legacy narrow negation.** The historical clausal reading of
`the F is not G` remains deliberate. In particular, explicit
`not (the F is G)` still licenses that surface wording under the old certificate.
The Russellian description-wide reading instead asserts
`∃x(Fx ∧ ∀y(Fy → y=x) ∧ ¬Gx)`. In a nonempty model with **no F**, the historical
clausal negation is true and that Russellian reading is false. The inherited
negation regression and its independent finite countermodel remain pinned;
v28 does not retroactively impose the stronger reading. Concluding existence
of an F from the narrow negation remains rejected.

Verification compares the new regression fixtures against untouched v27 commit
`f9f0042`, plus targeted historical tests. The negative-star and
shared-category/`from Y` examples already pass v27; they are preservation pins.
New identity exercises have manually assigned meanings checked by the existing
finite-model oracle, domains 1–3. The six-to-ten-conjunct schemas also receive
exhaustive propositional truth-table checks, and repeated-category substitution
and late-premise eigenname rejection receive independent finite-model checks.
These bounded checks test that the checker never accepts an invalid argument;
this is not proved.

## v28.1: slot bindings may not carry scope operators

A schematic slot (X, Y, Z, W, U, V) stands for a term. Through v28 a slot could
bind any substring, so it could absorb an operator from the premise and leave the
rule's predicate inside that operator's scope. v28 accepted, for example:

```text
1. It is not the case that Socrates is wise.
2. If X is wise, then X is happy.
3. Therefore, it is not the case that Socrates is happy. [1,2]
```

with X bound to "it is not the case that Socrates": denying the antecedent. The
same capture worked with "no philosopher", "nobody", "not every philosopher",
"at most one philosopher", "it is false that Socrates" and "Plato denies that
Socrates". v28.1 rejects a binding that

- opens with negation, a non-upward quantifier or a falsity wrapper ("not every",
  "no", "nobody", "none", "nothing", "never", "neither", "few", "at most",
  "less than", "it is not", "it is false", "it is unlikely", "it is possible", …), or
- ends inside the complement of an attitude verb or modal adjective before the
  embedded clause has its own verb ("Plato denies that Socrates", "it is likely
  that the store").

Negation inside a relative clause ("the philosopher who is not rich"), a complete
clause inside a noun phrase ("the claim that the store is nearby"), "every",
"some", names and conditional consequents bind as before. Re-gating the 1,482
arguments of the internal corpus changed no verdict. Tests:
`validation/entailment_gate_slot_binding_test.go`.

v30 closed the repeated-indefinite gap recorded here; see below.

## v28.2: identity terms must refer

The blind completeness review found three paths by which the identity rules took
quantifier phrases as names. v28.1 accepted, for example:

```text
1. Nobody is identical to Felix.
2. Nobody is black.
3. Therefore, Felix is black. [2,1]
```

- The v28 whole-term identity register compared capitalized words against a
  lowercase word list, so "Nobody" and "Some cat" passed as names.
- `identity transitivity` had no term check ("Tom is identical to some cat",
  "Some cat is identical to Felix", so "Tom is identical to Felix").
- The readable-to-FOL bridge stripped "a"/"an" from identity terms, so "Tom is
  identical to a cat" read as tom = cat and fed `FOL identity substitution`.

v28.2 rejects an identity side that opens with a determiner or quantifier
pronoun (every, all, each, any, some, no, none, nobody, nothing, someone,
everyone, anything, a, an, few, many, most, several, both, either, neither,
only, not) in all three paths. Names, definite descriptions ("the cat") and
gerund terms behave as before. Re-gating the 1,482-argument corpus, the 23
reverse spot-check derivations and 193 identity-bearing mutants changed no
verdict. Tests: `validation/entailment_gate_identity_terms_test.go`.

The intensional-transitive identity gap is closed for `is looking for`,
`looks for`, `seeks`, `wants`, `needs`, `is searching for`, `hopes for`,
`fears`, `believes`, `imagines`, and `worships`.
`TestEntailmentGateIntensionalVerbBlocked` records the rejection.

## v29: "unless"

v28.2 had no form for "unless", so the Formalizer could not certify a repair that
kept a statute's wording ("Any filing received after the statutory deadline is
untimely unless the court granted an extension"; review fixture domain-legal-01
failed with repaired verdict `non_atomic`). v29 adds two forms on the weak reading,
`P unless Q` = `if it is not the case that Q, then P` (which entails `P or Q`, but is not equivalent to it):

- `unless elimination`: `P unless Q` (or `Unless Q, P`), `It is not the case that Q` ⊢ `P`;
- `unless conversion`: `P unless Q` ⊣⊢ `If it is not the case that Q, then P`.

The biconditional and exclusive readings are rejected: `P unless Q` with `Q` does not
give `not P`, and with `P` does not give `not Q`. An unless-clause containing a
personal pronoun is not matched, since the pronoun may point back into a quantified
main clause. "Unless" text is otherwise left verbatim, not normalized: a first
attempt that rewrote "P unless Q" during clause normalization changed 10 corpus
verdicts, because sub-clauses are normalized at different granularities. With
dedicated forms, the 1,482-argument corpus, 177 unless-bearing mutants, the
reverse spot-check and the earlier repros change no verdict. Tests:
`validation/entailment_gate_v29_test.go`.

## v29.1: verb agreement in non-copular instantiation

`non-copular universal instantiation` required the instance to repeat the plural
verb verbatim, so `All squares have four sides` + `Rex is a square` gave only
`rex have four sides`. v29.1 also accepts the third-person-singular verb when the
membership premise is singular (`Rex is a square` ⊢ `Rex has four sides`): `have` →
`has`, `do` → `does`, `go` → `goes`, and regular `-s`, `-es` and consonant-`y` →
`-ies` spellings. The verbatim plural stays accepted, so no earlier certificate
changes; tense changes (`flew`) and mismatched agreement stay rejected.

## v30: a repeated slot binds one fixed thing

A schematic rule is read as universally closed over its placeholders. When a
placeholder occurs more than once in the antecedent, each occurrence is matched
against its own premise (or its own position in one premise), so a quantifier
phrase bound there is re-scoped at each occurrence. v28.2 accepted

    1. Some philosopher is wise.
    2. Some philosopher is rich.
    3. If X is wise and X is rich, then X is happy.
    4. Therefore, some philosopher is happy. [1,2,3]

although the two premises may concern different philosophers. The same held for
`a philosopher`, `someone`, number phrases and disjunctions (`Socrates or Plato`),
for `U`/`V`/`W` placeholders, for two-variable rules (`X loves Y and Y is loyal`),
and for one premise matched twice (`Some philosopher admires some philosopher` +
`If X admires X, then X is vain`).

v30 rejects these bindings:

- a placeholder repeated in the antecedent may not bind an existential,
  indefinite or disjunctive term;
- a placeholder repeated in the consequent may not bind a universal or
  disjunctive term (`Every philosopher is wise` + `If X is wise, then X admires X`
  does not give `every philosopher admires every philosopher`).

Still accepted: names, definite descriptions (including one whose relative clause
contains `or`), `every`/`each`/`all` phrases repeated in the antecedent (every
philosopher is wise and every philosopher is rich, so every philosopher is happy),
a slot used once with `some` or `every`, and one premise that already says both
things of one witness (`Some philosopher is wise and rich` + `If X is wise and
rich, then X is happy`). Bare plurals (`Philosophers are wise`) take their generic
reading and still bind; this is a reading limit, not a proof of soundness for the
existential reading.

The other forms that combine two premises about one term were checked and already
reject the shape: predicate conjunction (`Some philosopher is wise` + `Some
philosopher is rich` does not give `some philosopher is wise and rich`), restricted
universals with a conjunctive relative clause, and the identity rules (v28.2).
`TestEntailmentGateSlotBindingScope` holds the repros and controls.

## v31: modal phrases are opaque claim parts

Catalog v31 retains 121 forms. In indicative conditionals, `might`, `could`,
`may`, and `can` belong to the verbatim atomic claim. For example, `If the
system is misaligned, then the system might seek power` and `The system is
misaligned` yield `The system might seek power`. They do not yield `The system
seeks power` or `The system could seek power`. The same matching policy applies
to antecedents, modus tollens using explicit clausal negation, conjunctive
modus ponens, and schematic forms. No new modal inference is licensed.

The boundary is conservative and syntactic, not a general English mood parser.
`conditionalKind` in `validation/entailment_gate_v19.go` now receives the
antecedent as well as the consequent. Bare `might` is material unless the
antecedent matches the existing `counterfactualMood` markers (`had`, `were`,
and their listed auxiliary variants; an antecedent `would` atom does not count). `might have` (including `might not have`)
and the existing `could have` remain non-material. Thus even an epistemic
`might have` is conservatively refused. Existing `would` classification and
counterfactual forms are unchanged; the change does not permit arbitrary
counterfactual reasoning. Existing `could not have` treatment is unchanged.
The recursive classification preserves explicit negation and Boolean scope;
`v19Visit` and opaque masking use the same boundary. `counterfactualUnsafe`
and mood rewriting are unchanged. Existing system-T forms on `possibly` and
`necessarily` still operate only on their explicit modal scaffolds.

`validation/entailment_gate_v31_test.go` tests eight representative unchanged corpus fixtures
in `validation/testdata/v31/`, ordinary and schematic forms, modal non-inferences,
counterfactual refusals, and system-T controls. It needs no `workspace/` files.

## v27 legacy negation

Decision A retains the historical clausal-negation verdict: from `It is not
the case that the present king of France is bald`, the gate accepts `The
present king of France is not bald`. The old certificate treats both as the
negation of the same clause, and is preserved before the description fallback.

This is not valid for the Russellian predicate-negation reading of the
conclusion. Let the domain contain one object and let there be no present king
of France. Then `not (there exists exactly one king and that king is bald)`
is true, but `there exists exactly one king and that king is not bald` is false.
The legacy verdict therefore does not establish existence of a king. The
existing `TestCatalogV27InheritedNegation` pins compatibility;
`TestV31V27LegacyNegationEmptyRestrictor` additionally forces the empty king
extension in a one-object countermodel. No negation verdict is changed in v31.

The full 36-fixture check passed 28: six still hit the existing repeated-indefinite
slot guard, one hits the counting-definition reading guard, and one contains
possessive `could have enough advantage`, which the conservative perfect-modal
boundary still refuses. v31 does not relax those boundaries to fit the corpus.

## v31.1: step references in a consequent

A bridge premise may now name earlier steps as its whole consequent (`If A, then [1].`), and a comma may stand before `and` between references (`If [1], and [2], then C.`). A consequent reference expands exactly as an antecedent one does, to `it is the case that <the step's text>`, so it can feed modus tollens and chains. A step reached only through a bridge reference now counts as used for the connectivity check. The bridge itself must still be cited.

This change only widens what is accepted. On the 1,482-argument internal corpus and the 281 freq-vs-bayes arguments, no verdict changed in either direction (against v30). Tests: `validation/step_references_test.go`, and the modus tollens example under "Step references" in `docs/rules.md`.

## v31.2: postposed conditionals

A numbered statement of the form `Y if X.` (or `Y, if X.`) may now serve as the conditional `If X, then Y.`, so it feeds modus ponens, modus tollens, hypothetical syllogism, conjunctive antecedents and step references (`C if [1].`). The rewrite is applied to whole statements only, and only on a second reading after the argument as written fails, so it can add verdicts but never remove one. It is skipped where the reading is ambiguous: `only if`, `even if`, `as if`, `if and only if`, any `unless`, embedded questions (`asked if`, `curious if`, `whether`), consequents that report or attribute (`says`, `thinks`, `that`), a consequent with `and`/`or`/`either` or a comma, an antecedent with `or`, and more than one `if`. The v9 whitelist of very simple clauses (`The lamp is lit if the switch is up.`) still applies inside clauses, as before.

On the 1,482-argument internal corpus and the 281 freq-vs-bayes arguments, no verdict changed in either direction (against v31.1). Tests: `validation/postposed_if_test.go`, and the modus ponens example in `docs/rules.md`.

## v31.3: conclusion markers

A derived step is any numbered line that ends in a terminal citation list.
The leading marker is optional and may be `Therefore`, `So`, `Thus` or `Hence`,
with or without a comma, case-insensitive. The marker is stripped before
matching, so the verdict does not depend on which marker is used. An unmarked
`So` followed by `many`, `much`, `few`, `little`, `far`, `long`, `that` or
`called` is read as content, not as a marker. A line that starts with a marker
but has no valid terminal citations is a syntax failure. Inline references
(`If [1], then P.`) keep the line a premise. There are no verdict changes on
the corpus (2,476 arguments).

## v32.0: explicit and/or grouping

And/or grouping is checked at numbered-argument parsing, before entailment.
At v32.0, whole-clause parentheses, a single main-connective comma, and leading
either/or or both/and fix scope; ambiguous mixtures and unbalanced parentheses
fail with line/sentence diagnostics. Single-connective lists and square-bracket
step references retain their behavior. `validation/andor_grouping_test.go`
covers these forms and opaque-context exemptions. The exemptions conservatively
cover containing clauses and can miss outer ambiguity; see the grouping
section of `docs/rules.md` for this known limitation.
Existing parenthetical definition/condition/proposition labels remain atomic;
truncated text with an unmatched parenthesis now fails syntax intentionally.
A connective counts only when it joins whole clauses (see the grouping
section of `docs/rules.md`), so phrase-level coordination such as `a bad or
catastrophic outcome` is not flagged. Corpus (2,476 arguments): 2 arguments
newly fail syntax, both because a single-letter term inside a noun phrase reads
as a clause start: `corpus-ai-safety-carlsmith-a6d0e28c4a` (`a version of X or
still less of Y or Z or U` beside an `and` chain) and `wilkinson-2022 A112`
(`Z − 2e or Z − 3e`; already invalid before).

## v32.1: NOT CERTIFIED verdict

A failing check now prints `NOT CERTIFIED` instead of `INVALID` (text output and
`--quiet`), and `--json` gains a `verdict` field (`"VALID"` or `"NOT CERTIFIED"`)
beside the existing boolean `valid`. A failure means that english-arg-validator found no
accepted rule for some step. It does not show that the argument is invalid. Exit
codes, step-level `FAIL` lines and messages are unchanged. No verdict changes.

## v32.2: specific syntax hints

Syntax failures now say what to fix for the common slips: a missing step
number, a sentence without a final period, citations without the period before
them, and a conclusion marker without terminal citations (the expected
`... wet. [1,2]` shape). A lowercase `therefore,` has been accepted since v31.3.
Message-only: no verdict changes on the corpus (2,476 arguments).

## v32.3: `it's the case that`

`it's the case that X` and `it's not the case that X` (straight or curly
apostrophe) are read exactly as `it is the case that X` and `it is not the case
that X`, wherever the full forms are accepted. Other uses of `it's` (`it's
raining`) stay ordinary clauses. No verdict changes on the corpus (2,476
arguments).

## v33.0: English accuracy boundaries (H001–H185 regression set)

- Embedded reports, attitudes (with or without `that`), impersonal clause
  introductions, and sentence adverbs cannot become schematic terms, witnesses,
  or universal-instantiation subjects.
- Non-upward quantifier phrases cannot become schematic terms or UI subjects.
  Existential-generalization controls retain their separate existence rules.
- Whole-clause coordination under a leading operator requires explicit scope:
  parentheses or `both...and` / `either...or`. The syntax diagnostic gives both
  parenthesized readings instead of silently choosing one.
- Listed plural-only, lexically distinct, and ambiguous `-s` nouns no longer
  match their stripped stems.
- Intensional adverbs, attitude complements, and naming predicates block
  identity substitution, including the readable FOL conversion route.
- A comma before `which`, `who`, `whom` or `whose` (a non-restrictive relative)
  survives clause and term comparison. Other commas now survive too (see the
  v36.0 audit below). Non-restrictive relative weakening is handled directionally.
- Postposed `if` refuses embedded-question verb families, intervening objects
  and adverbs, and incomplete preposition/progressive/perfect endings.

How the guards are scoped (after measuring them on the 2,476-argument corpus):
an attitude or report word blocks a term only when it is used as a verb near
the start of the term: after a short subject phrase, before any preposition,
subordinator or comma, and not after a determiner, possessive or adjective
compound. A past form (`imagined`, `expected`) needs a `that`/`whether`/`if`
complement, and a verb without a complementizer must leave at most four words
of the term after it. `only` before a gerund (`only asking obvious questions`)
is not a quantifier. Coordination under a leading operator is ambiguous only
when the operator is a sentence adverb, an `it is ... that` frame, or an
attitude verb with a `that`/`whether`/`if` complement, and no comma precedes
the connective.

Corpus impact (2,476 arguments): 5 valid arguments newly fail syntax under the
operator-coordination rule. Three are real ambiguities: `Clark's analysis says
that A and the counterexample is blocked ...` (corpus-analytic-philosophy-maps-56bc431d8d),
`once the instrument is known, A and B` (fvb F53) and `it seems plausible that
... and ...` (askell-2018 A1215). Two are false positives: `Smith knows that A
and S knows that B` (corpus-analytic-philosophy-maps-0dbf5734db) and
capitalized names joined by `or` inside a noun phrase (askell-2018 A622).

Remaining known gaps:
- These are surface recognizers, not a parser. The new coordination guard
  catches unlisted embedding verbs and prepositional subjects in clause
  extraction/building. Unlisted intensional relations and term-binding
  contexts remain open; see the v36.0 audit.
- The morphology exception list is finite.
- A postposed `if` sentence with question-verb vocabulary or an incomplete-
  looking ending may be refused. Write `If ..., then ...` instead.

Control-list discrepancy: H171–H173 already rejected in the untouched checkout.
H171 (`Even if A, then B`) now accepts its valid forward conditional step.
H172 (`Only if A, then B`) and H173 (`Unless A, then B`) remain rejected: neither
licenses the supplied forward modus ponens. Their inclusion in the requested
VALID-control range conflicts with their actual repro contents.


## v34.0: accuracy round 2 (16 held-out cases)

Accuracy round 2 closes the 16 supplied false positives with explicit unless
scope, literal schema letters in proper names, a positive UI subject register,
quantified-binding guards, whole-statement UI, conservative noun morphology,
and opaque intensional identity contexts. `TestAccuracyRound2Cases` checks all
16 verdicts and their reasons; `TestAccuracyRound2ValidControls` checks nearby
valid forms, including long schematic bindings and upward-monotone `most`.
Scope of each guard, as measured on the 2,476-argument corpus:
- A schema letter is literal only for X, Y or Z, and only when every standalone
  occurrence of that letter in the whole statement follows the same
  capitalized word (`Plan X ... Plan X`). `If X are demands and Answering X`,
  `under SPC X knows`, `by Additivity X` and `a Future V` keep their variables.
- The universal-instantiation subject is refused only when its first word is
  a quantifier or determiner other than the/a/an (`almost no`, `just one`,
  `one of`, `someone`, `most`). Names, possessives, gerund phrases (`trying to
  remove all assumptions`) and bare noun phrases stay terms. The instance must
  be the premise's top-level copula: the subject carries no `if and only if`,
  `if`, `then`, `unless` or clause-level `and`/`or`.
- In schematic slots, only the non-upward `almost no`, `very few` and `just
  one` are added to the leading-operator guard. Upward existentials (`someone`,
  `something`, `one of the`) stay bindable, since `Someone is red` and `If X
  is red, then X is warm` do give `Someone is warm`.

Corpus impact (2,476 arguments, against v33.0): 6 valid arguments now fail.
Five newly fail syntax under the `unless` grouping rule, all real mixtures of
`unless` with `and`/`or`: corpus-ai-safety-historical 66aa497c54, 817bd8ec7c
and d8cb1a03fe, fvb B13, and askell-diag-b A2. One is the `Lois is looking for
Superman` case in the earlier blind-check set, which is now correctly rejected.
There are no other verdict changes and no invalid-to-valid changes.

The existing valid `most` and `more than` class-inclusion inferences now report
schematic instantiation rather than treating a quantified subject as an
individual UI witness. Fitch arbitrary names and modified bare plural class
generics retain their accepted readings.

## v35.0: identity substitution only in safe positions

Identity substitution (Leibniz's law) is certified only in known-safe positions,
an allowlist instead of a list of opaque verbs. A position is safe when the
substituted premise and the conclusion are explicit identity sentences
(identity chains), or when every replaced occurrence is the grammatical subject
of a plain clause. That means the start of the sentence, or of a clause after
`if`, `then`, `and`, `or`, `it is (not) the case that`, `such that` or an
opening parenthesis, and not followed by a passive (`is admired by`) or raising
form (`is believed to`). A capitalized proper name stays substitutable as the
subject of a modal sentence (`Superman can fly` gives `Clark can fly`). Every
other position is not certified, extensional objects (`Lois kissed Superman`)
included, and the message names the reason. The check runs on every route that
certifies identity substitution: the surface rule, the whole-term identity
register and the FOL rule. This closes the `is looking for` / `thinking about` /
`admires` class without listing verbs.

Schematic instantiation into a non-subject slot was left open in v36.0 and is
closed in v39.0; see below.

Corpus impact (2,476 arguments, against v34.0): 2 valid arguments now fail.
One is the rules.md example `every x is such that (x admires alice)`, which
substitutes into an object (the example now uses a subject); the other is
askell-2018 A609 (substitution inside `is a qualitative duplicate of ...`).
0 invalid-to-valid changes.

## v36.0: sentence-internal frames (variant A)

Steps that look inside a sentence (splitting or building and/or, identity
substitution, universal, existential and schematic instantiation) now need a
visible frame:

1. Openers. A sentence that opens with a sentence adverb (any `-ly` word, or
   perhaps/maybe/sometimes/often/once/always/never/yesterday/today) or a fronted
   framing phrase (a preposition, then a comma within the first few words: `In
   the story,`, `Under the law of likelihood,`) is not certified for these
   steps. The message suggests moving it out or rewording so the sentence
   starts with its subject.
2. Marked clause coordination. An unmarked `A and B` / `A or B` is split or
   built only when the left clause is a recognized complete clause (copula,
   listed intransitive, or listed extensional transitive with a nominal object).
   Otherwise write `Both ... and ...`, `Either ... or ...`, parentheses, or
   separate premises. This applies to elimination and introduction alike.
3. Commas count. Clause and term comparison keeps commas, except structural
   ones (`If A, then B`, `Therefore,`, complete-clause coordination commas). H130-H134
   are closed.
4. Modified quantifiers (from the held-out list): a slot binding or
   universal-instantiation subject that opens with modifiers plus a quantifier
   word (`practically no`, `virtually no`, `next to no`, `precisely one`,
   `roughly one`) is refused.

Corpus impact (2,476 arguments, against v35.0): 597 valid arguments become NOT
CERTIFIED, chosen as variant A by the owner after a sample. 0 invalid-to-valid,
0 steps fail-to-pass. By rule: openers (mostly fronted frames) about 370;
marked coordination about 175; comma-exact 3; the rest are schematic bindings
that no longer match once commas count.

## v38.0: the remaining audit rows

- Relational instantiation and existential generalization into an object
  position are certified only for a closed allowlist of extensional verbs
  (greets, sends, gives, causes, outweighs, contains, ...; not `admires`, v38.1) and copular frames
  (`is preferable to`, `is taller than`, ...), and their passives. Any other
  verb's object may be intensional (`Lois awaits every guest`, `seeks`,
  `craves`), so it is refused. The message suggests stating the instance as a
  premise. Subject positions are unchanged.
- Quantity expressions are a closed class: numerals before a plural noun
  (`zero robots`, `two objections`) and quantity nouns (`a minority of`, `a
  handful of`, `half of`). They are never individuals for instantiation and,
  except the upward-monotone `a majority of`, `lots of`, `plenty of`, never fill
  a schematic slot. `Zero probability` and `the proportion of ...` name values
  and stay terms.
- The unless-anaphora check uses the full closed class of pronouns,
  demonstratives and pro-forms (`this`, `one`, `such`, ...).
- Adjectives that take an if/whether complement (`unsure`, `hesitant`, ...)
  block the postposed `C if A` reading; the class is listed in full.

## v37.0: closed-class openers and structural term rules

- Openers: every preposition (single-word, including -ing forms such as
  `according`, and complex: `according to`, `as per`, `in view of`, `with
  respect to`, ...), the listed non-`-ly` sentence adverbs and multi-word
  adverbials (`of course`, `in theory`, `so to speak`, ...), and every `-ly`
  word refuse a sentence-internal step, with or without a comma. `According to
  Bob, A and B. Therefore, B.` is NOT CERTIFIED. (v36.0 let `According` through
  as if it were a gerund subject.)
- Terms: a term that contains a finite verb (or a base verb after a plural
  subject) followed within three words by a complement is refused in schematic
  slots, universal instantiation, existential generalization and definite
  descriptions, whatever the verb (`the observer reckons Alpha` + `is red`).
- Raising predicates (`seems to`, `appears to`, `happens to`, `tends to`, ...)
  and irregular passive participles block identity substitution.
- Pluralia tantum (`tongs`, `scissors`, `trousers`, ..., `-ics` fields) never
  match a stripped singular.
- A postposed `C if A` is not read as a conditional when the word before `if`
  is a verb that may take the if-clause as its object (`ponders if`).

Corpus impact (2,476 arguments, against v36.0): 391 valid arguments become NOT
CERTIFIED, under the strict standard (ambiguity is refused even at a corpus
cost). Most are prepositional openers without a comma (`In infinite worlds
...`, `Under X ...`) and terms that end inside an embedded clause. One argument
becomes VALID again: `Nearly all ...` is a quantifier opener, as `Almost every`
already was, which restores its v35.0 verdict.

## v36.0 blocklist audit

This audit distinguishes a positive grammar recognizer (**allow**) from a
negative lexical filter (**block**). “VALID path” includes parsers and
normalizers whose output can feed a successful certificate; a refusal-only
helper is not automatically harmless when *absence* of its words permits a
parse. Runtime sets of seen formulas, bound variables, names and caches are
not lexical word lists. File names below are relative to `validation/`.

**Audit status (v38.0): every row settled** as (a) a closed class enumerated in full, (b) a structural rule, or (c) a refusal-only list whose accepting path is fixed elsewhere, each with a regression test.
and complement-coordination examples, and comma-exact comparison closes
H130–H134. The rows marked **open** are genuine remaining obligations; this
change does not claim that an incomplete lexical blocklist proves a safe
frame. They need a separate positive grammar or an explicit owner decision
about the narrower accepted language before the audit requirement is met.

| File and list / recognizer | Kind | VALID path? | Disposition / reason |
| --- | --- | --- | --- |
| `sentence_frames.go`: `frameOpeners` | allow | yes | Determiners, pronouns and logical entry points end the opener check early. |
| `sentence_frames.go`: `-ly` opener rule | closed-class rule | yes | Every `-ly` word at the start is refused (morphological, so unlisted adverbs are covered); `frameLyNouns` lists the few `-ly` nouns that stay subjects. |
| `sentence_frames.go`: `frameSentenceAdverbs` + `frameAdverbialPhrases` | closed class | yes | v37.0: the non-`-ly` sentence adverbs and multi-word adverbials (of course, no doubt, in theory, in practice, so to speak, in effect, ...) are listed as a closed class; every `-ly` word is refused by morphology. Settled. |
| `sentence_frames.go`: `framePrepositions` + `frameComplexPrepositions` | closed class | yes | v37.0: every single-word preposition (including -ing forms such as according/regarding and fronting subordinators) and the complex prepositions (according to, as per, in view of, with respect to, ...) refuse a sentence-internal step with or without a comma. Settled. |
| `sentence_frames.go`: name evidence (capitalized mid-sentence elsewhere) | allow (exception) | yes | Lets a sentence-initial name through the opener check; it cannot turn an adverb into a name unless the same word is capitalized mid-sentence. |
| `sentence_frames.go`: `frameTransitives`, `frameIntransitives`, `framePredicates`, `frameNominalHeads` | allow | yes | Rule 2: an unmarked `A and B` split needs a recognized complete left clause; unknown verbs require explicit grouping (`Both`, `Either`, parentheses, separate premises). |
| `sentence_frames.go`: coordination prefixes | allow | yes | Explicit both/either grouping and conditional scaffolds are handled by their own parsers. |
| `sentence_frames.go`: `modifiedQuantifierPhrase` | closed-class rule | yes | A slot binding or UI subject that opens with modifiers (any `-ly` adverb, `next to`, `close to`, `well`, `just`, ...) followed by a closed class of quantifier words (`no`, `one`, `few`, `all`, numerals, ...) is refused: `practically no`, `virtually no`, `next to no`, `precisely one`, `roughly one`. The quantifier words are a closed class; the modifier side is open by morphology. |
| `entailment_gate_accuracy.go`: `bindingAttitude` | block | yes | Backstopped by the v37.0 structural rule `clauseInsideTerm`: a term containing any finite verb (or a base verb after a plural subject) followed within three words by a complement is refused, whatever the verb. The list remains as an extra refusal. Settled. |
| same: `sentenceOperator` | block | yes | Additional negative filter; new opener recognizer rejects unlisted productive `-ly` adverbs. Non-`-ly` nominal/adverb ambiguity remains a residual. |
| same: `impersonalEmbedding` | block | yes | Backstopped by `clauseInsideTerm` ("it appears that alpha": finite verb + that). Settled. |
| same: `nominalAttitudeHead` | allow (exception) | yes | An exception inside the list check only; `clauseInsideTerm` runs first and does not consult it. Settled. |
| same: `nominalClause` | allow (boundary) | yes | Closed relative/complement markers; full nominal parse still depends on other guards. |
| same: `attitudeScanStop` | allow (exception) | yes | Exception inside the list check only; `clauseInsideTerm` scans the whole term. Settled. |
| same: `attitudeNounContext` | allow (exception) | yes | Exception inside the list check only; `clauseInsideTerm` uses its own determiner/preposition rule. Settled. |
| same: `attitudeBaseSubject` | allow (verb cue) | yes | Superseded by `clauseInsideTerm`, which treats a base verb after a plural subject as finite. Settled. |
| same: `attitudeUsedAsVerb` next-token switch | allow (exception) | yes | Exception inside the list check only; `clauseInsideTerm` decides independently. Settled. |
| same: `nonSingularStem` | block | yes | v44.0: term.inflection_verbatim disables plural-to-singular matching, including the finite exceptions. The older noun.pluralia_tantum check retains diagnostic attribution. |
| same: `identityOpaqueExtra` | block | yes | v35 subject-position guard independently protects legacy identity substitution; **open** in other FOL/term-extraction uses. |
| same: `questionStem`, `incompleteIfConsequent` | block | yes | Backstopped by a structural rule (v37.0): a postposed `C if A` is not read as a conditional when the word before `if` is a finite verb not on the intransitive list (and not a participle after a copula), or any word after a pronoun subject. Settled. |
| same: `operatorCoordinationAmbiguous` prefix exemptions | allow (exception) | yes | Structural operators own their connectives; this early syntax guard still has legacy opaque-context exemptions. |
| same: `relativeComma` | allow | no | Legacy unused relative-marker recognizer; it no longer controls comparison. |
| same: `nonrestrictiveRelative` | allow | yes | Positive directional relative weakening pattern; general matching retains lexical commas. |
| same: `structuralModalComma`, `structuralCoordinationComma` | allow | yes | Modal prefix commas and visible complete-clause coordination boundaries only; explicit literal payloads are masked. |
| `term_slot_positions.go`: `clauseSubjectLead` | allow | yes | Explicit clause/subject boundary markers. |
| same: `passiveOrRaising` | block | yes | v37.0: raising predicates (seem, appear, happen, tend, prove, turn out ... to) are a closed class; passives are caught by -ed/-en morphology plus a closed list of irregular participles. Settled. |
| same: `explicitIdentityPattern` | allow | yes | Only explicit identity phrases or equality trigger identity-chain treatment. |
| `entailment_gate_surface.go`: contraction alternatives | allow | yes | Fixed lexical expansions, not an open-ended synonym rule. |
| same: `gateSimpleClause` | allow | yes | Positive finite grammar for the old inline conditional rewrite. |
| same: `gateUnsafeSurface` | block | yes | Cannot independently admit a clause: `simpleGateClause` also requires `gateSimpleClause`. Additional exclusions only narrow that allowlist. |
| same: `normalizeGateConditional` if/when/whenever prefixes | allow | yes | Fixed structural operators. |
| same: `postposedIfBlockedBefore` | block | yes | v38.0 (a)+(b): the adjectives that take an if/whether complement (unsure, hesitant, curious, aware, ...) are listed in full, and since v37.0 any verb before `if` refuses structurally. Test: `TestAuditPart2Rules/hesitant if`. Settled. |
| same: `postposedConsequentUnsafe`, `postposedAntecedentUnsafe` | block | yes | (c) Refusal-only lists; the accepting path for `C if A` is fixed by the structural verb-before-`if` rule and the closed adjective class in the row above, so these lists cannot certify anything. Settled. |
| same: `gateElidedCopula`, `gateBarePredicate` | allow | yes | Positive copular and predicate shapes; lexical homonymy is outside these surface recognizers. |
| `andor_grouping.go`: connective list in `groupingBoundaries` | allow | yes | Exactly and/or/unless. |
| same: `groupingOpaque` exemptions | block | yes | (c) Grouping is read only on clauses that pass the v37.0 opener rule and the structural term rule, so an attitude or framing context around the coordination is refused first. Test: `grouping in belief`. Settled. |
| same: `groupingProblem` operator prefixes and conditional separators | allow | yes | Structural grammar, not lexical scope inference. |
| same: `clauseStartWords`, `determinerWords`, `auxiliaryWords` | allow | yes | Positive operand cues; suffix-based verb cues remain heuristic. |
| same: `groupingParenthesisPlacement` before/after operator lists | allow | yes | Only whole-operand boundary positions are recognized as grouping. |
| same: `groupingLabel` | allow | yes | Exact definition/condition/proposition label annotation syntax. |
| `entailment_gate_schemas.go`: `conditionalSplitPattern`, `separatedQuantifierPattern` | allow | yes | Explicit then boundary and every/no thing spelling. Structural comma consumption is localized here. |
| same: `hasOuterGateOperator` prefixes | allow (operator recognition) | yes | (a)+(b) A sentence operator in front of a clause is either a listed operator or, since v37.0, refused: every -ly word, every preposition and the closed class of non-ly sentence adverbs. Tests: `outer necessarily`, `outer possibly`. Settled. |
| same: universal/negative/particular/existential quantifier prefixes and copula separators | allow | yes | Enumerated quantifier grammar; other strings are not silently assigned that quantifier. |
| same: negative-instance and ground-instance excluded prefixes | block | yes | (a) v38.0: a quantifier-led term is recognized from closed classes in full: determiners (`termDeterminers`), modified quantifiers (v36.0), and quantity expressions (numerals before a plural noun, quantity nouns: minority, majority, handful, half, ...). Tests: `minority UI`, `zero schematic`. Settled. |
| same: necessity and wrapper prefixes | allow | yes | Fixed logical scaffolds. |
| same: `termCandidates` article/copula prefixes | allow | yes | Fixed term normalization; residual morphology is listed separately. |
| same: `schematicBindingLeadingOperators` | block | yes | (a)+(b) Leading operators are the closed opener classes (v37.0) and the quantifier classes above (v38.0). Settled. |
| same: `schematicBindingComplementTail` | block | yes | (b) Superseded by the v37.0 structural rule `clauseInsideTerm`: any finite verb with a complement inside a captured term refuses, whatever the verb. Settled. |
| same: `schematicBindingClauseVerbs` | allow (exception) | yes | A finite-verb cue allows a complete relative inside a term; does not by itself establish nominality. |
| same: `thirdPersonSingularPredicate` quantified-object switch | block | yes | (c) The switch changes only the verb agreement of the subject instance (`has` for `have`); the object is copied verbatim and since v38.0 object positions are instantiated only for allowlisted extensional verbs. Settled. |
| same: have/do/go and inflection endings | allow / productive rule | yes | Fixed irregular agreement and regular spelling; semantic predicate text is otherwise unchanged. |
| same: schema form-name lists | allow | yes | Internal rule identifiers, not natural-language vocabulary. |
| `accuracy_round2.go`: `nameBeforeLetter` operator switch | allow (exception) | yes | Keeps logical operators from being treated as a multiword name prefix. |
| same: `round2Singular` exception switch and suffix rules | block / productive rule | yes | v37.0: English pluralia tantum and lexically distinct -s nouns listed in full (tongs, scissors, trousers, ..., -ics fields) as a closed class. Settled. |
| same: `instanceQuantifierHeads`, `instanceQuantifierPhrases` | block | yes | (a) Same closed quantifier classes as the instance-prefix row (v38.0 `quantityPhrase`). Settled. |
| same: `accuracyRound2Failure` quantifier prefix list | block | no | Diagnostic only, after all candidate schemas fail. Cannot make a step VALID. |
| same: `subjectHasConnective` separators | block | yes | Closed connective syntax, but the subject recognizer also uses open-ended lexical cues. |
| `entailment_gate_v11.go`: `nonReferringTermWords` | block | yes | (a) Same closed quantifier and pronoun classes (v38.0 `quantityPhrase`, full pronoun class). Settled. |
| same: `contextQuantifierWords` | block | yes | (a) Same closed quantifier classes; a description bound by an omitted context is refused by the v37.0 term rule. Settled. |
| same: `opaqueContextWords` | block | yes | (a) v38.0: relational instantiation and generalization into an object position are certified only for a closed allowlist of extensional verbs and copular frames (`extensionalVerbHeads`, `extensionalCopulas`), so an unlisted intensional verb (seeks, awaits, craves, worships) is never substituted; passive and raising subjects are blocked by `passiveOrRaising`. Tests: `object UI awaits`, `object UI craves`, `object EG seeks`. Settled. |
| same: `truthFunctionalWrapper`, schematic-existential pattern | allow | yes | Explicit logical scaffolds only. |
| same: `referringTerm` definite-head switch | block | yes | Closed definite heads, but the surrounding context-quantifier detection remains open. |
| `entailment_gate_v14.go`: `fitchForms`, `fitchNamePattern` | allow | yes | Rule identifiers and identifier syntax. |
| `entailment_gate_v15.go`: possibility prefixes | allow | yes | Fixed logical operator. |
| `entailment_gate_v16.go`: `leadingModal` | allow | yes | Fixed modal auxiliaries; does not remove arbitrary adverbs. |
| `entailment_gate_v17.go`: `relationWords` excluded operators | block | yes | (a) Same extensional allowlist as `opaqueContextWords`. Settled. |
| same: `relationTermCandidate`, `relationHasQuantifier` switches | allow | yes | every/each/some/no bind slots; others do not bind through this grammar. |
| same: `relationVerb` excluded first words | block | yes | (a) Same extensional allowlist; an unlisted verb can no longer receive an object substitution. Settled. |
| same: `relationNestedNoun` prepositions/quantifiers | allow | yes | Recognizes explicitly enumerated nested scope positions. |
| `entailment_gate_v19.go`: `nonMaterialAuxiliary`, `mightPerfectAuxiliary`, `counterfactualMood` | allow | yes | Explicit modal/mood syntax. |
| same: `counterfactualUnsafe` | block | yes | (c) No counterfactual form is in the catalog; tests show antecedent strengthening, contraposition and chaining on `had ... would have` conditionals are refused. Tests: `cf strengthening`, `cf contraposition`, `cf chaining`. Settled. |
| same: copular tense replacement alternatives | allow | yes | Local, explicitly enumerated counterfactual auxiliary conversions. |
| `entailment_gate_v20.go`: `arbitraryPropertyPattern`, possessive prefixes | allow | yes | Explicit property-binder and possession syntax. |
| `entailment_gate_v22.go`: n-place preposition and ditransitive switches | allow | yes | Only enumerated slot boundaries and double-object alternations. Other lexical safety inherits `relationWords`. |
| `entailment_gate_v23.go`: relative markers, quantifier and relation-verb switches | allow | yes | Explicit relative grammar; inherits the lexical relation limitation. |
| `entailment_gate_v24.go`: `explicitBinder`, variable/name/word patterns | allow | yes | Explicit FOL syntax; atom names are uninterpreted. Readable fallback inherits older lexical limits. |
| `entailment_gate_v25.go`: readable quantifier families, `identityQuantifierWords` | allow / block | yes | Quantifier families are positive; identity substitution/transitivity now require the positive singular-value grammar under identity.constant_sides (v44.0). |
| `entailment_gate_v25_literals.go`: `folLiteralStart`, `folNameEscape`, JSON literal syntax | allow | yes | Explicit uninterpreted atom/name syntax, with literal payload preserved. |
| `entailment_gate_v26.go`: counting prefixes/numerals, signed/wrote predicates | allow | yes | Finite counting grammar; class stemming still shares the morphology limitation. |
| `entailment_gate_v27.go`: relative/article/grouping marker lists | allow / block | yes | Positive description grammar plus negative ambiguity exclusions; **open** where readable relation parsers supply lexical meaning. |
| `entailment_gate_v28.go`: modifier list, relational verb list, quantifier and identity separator lists | allow | yes | Explicit rewrite candidates; identity substitutions also pass the subject-position check. |
| `entailment_gate_v29.go`: `unlessAnaphor` | block | yes | (a) v38.0: the full closed class of English pronouns, demonstratives and pro-forms (this, that, one, such, same, there, ...). Tests: `unless one`, `unless this`. Settled. |
| `entailment_gate_repeated_slots.go`: `repeatedSlotUniversal`, `repeatedSlotExistential` | allow / block | yes | Explicit universal recognition; repeated-slot existential exclusion remains **open** for unlisted quantificational expressions. |
| same: `repeatedSlotDisjunctSingular`, `repeatedSlotRelativeThenVerb` | allow / block | yes | Positive short-term shape and relative boundary exclusions; not a full nominal grammar. |
| `numbered_argument.go`: conclusion markers and their noun-continuation exceptions | allow / block | yes | Fixed markers; continuations disambiguate ordinary “so ...” statements. They affect parsing, not an entailment by themselves. |
| same: premise/conclusion/reference/fence patterns | allow | yes | Numbered-argument syntax and explicit numeric references. |
| `numbered_argument_scope.go`: arbitrary-name pattern | allow | yes | Explicit binder syntax. |
| `entailment_gate_expand.go`: bridge pattern | allow | yes | Explicit cited-step expansion grammar. |
| `step_reference_hint.go`: parenthesized reference pattern | allow | no | Diagnostic hint only. |

### Residual frame limits

The new guard is a surface recognizer, not a part-of-speech parser. Bare-noun
and gerund recognition uses predicate cues; noun/verb homonyms and complex
nominal subjects remain uncertain. The older frame guard classifies rule families by certificate name. Since
v44.0 the additional scope guards inspect subexpressions independently of that
classification, including nested negation; initial -ing subjects are refused. Explicit grouping of a whole operand permits that
operand to remain opaque. A complement's own parentheses do not make its
content asserted. Unknown intransitive verbs can be conservatively refused;
use explicit grouping for those cases. No corpus impact percentage was
measured in this run.

## v41.0: "Both A and B" conjunctions

- The clause-coordination refusal (v36.0) tells the writer to use `Both ...
  and ...`, but conjunction introduction and elimination did not split that
  form, so following the hint still failed. `Both A and B` now has conjuncts A
  and B. Mixed `Both A and B or C` and a `both` inside an attitude report stay
  refused.

## v40.0: admires is not extensional

- `admires` comes off the extensional allowlist for relational instantiation
  and generalization into an object position: admiration may be intensional
  (Lois admires Superman, not Clark). `Lois admires every hero. Bruce is a
  hero. Therefore, Lois admires Bruce.` is NOT CERTIFIED. `greets` is added,
  and the relational docs examples use it.
- Corpus impact against v38.0: 1 valid argument becomes NOT CERTIFIED.

## v39.0: indefinites bind schematic variables only as subject or predicate

The gap left open in v36.0 is closed. An indefinite or quantifier phrase
(`a`, `an`, `some`, `any`, `someone`, `something`, `somebody`, `anyone`,
`anything`, `anybody`, `several`, `many`, `one` ...) can bind a schematic
variable only at the start of a clause (its subject) or after a copula (`is a
hero`). In any other position, the object of a verb or a preposition, inside an
infinitive or that-clause, or a complement, the phrase need not pick anything
out, so the schema is not instantiated with it:

```text
1. If Lois is looking for X, then X exists.
2. Lois is looking for a unicorn.
3. Therefore, a unicorn exists. [1,2]
```

is NOT CERTIFIED, and the message names the binding and the slot:
`premise 2 binds a schematic variable to "a unicorn" in an object position
("lois is looking for X"); an indefinite there need not pick anything out, so
the schema cannot be instantiated with it. State the existence claim as its own
premise, e.g. "There is a unicorn that Lois is looking for."`

The message is used whenever a step would pass but for this rule, even if
another form came nearer. Names and definite descriptions (`Superman`, `the
mayor`) still bind in any slot.

The rule is positional, not lexical, so it also refuses the extensional
`If Lois admires X, then X is admirable; Lois admires a hero; therefore a hero
is admirable`, which is valid on every reading. A narrower rule that lists
intensional verbs (`seeks`, `wants`, `needs`, `imagines`, `is looking for`) was
not adopted: the class is open, and a list cannot guarantee that every case
invalid on some reading is still refused.

Repair: state the existence claim as its own premise, as the message suggests,
or write the phrase into the supplied rule instead of a variable
(`If Lois is looking for a unicorn, then a unicorn exists.`), which makes the
conditional an explicit premise rather than a schema instance.

Corpus impact (2,476 arguments, against v38.0): 57 valid arguments now fail;
0 invalid-to-valid changes. Mutants (8,109): 2 valid-to-invalid; 0 new
acceptances. Every one of the 57 gets the slot message above. The 57 by slot:
object of a preposition 36, object of a transitive verb 9, comparison or
predicative complement 5, inside an infinitive or that-clause 4, object of an
intensional verb 2, embedded subject after an adjunct 1 (counted as
non-initial by this surface rule). In the measured run, 56 of the 57 passed
again after a supplied-step rewrite; the other then hit the separate
nested-quantifier limit of the relational grammar.

## v42.1: strictness notes

No verdict changes. Failed steps can carry up to three structured notes with
rule IDs, explanations, legitimate examples the rule also refuses, and fixes.
Each note is witnessed by a retry of that step with only its rule disabled.
Passing steps and the existing mismatch text are unchanged. Notes are exposed
in library reports, JSON, and normal CLI output; quiet output is unchanged.
See [Strictness notes](rules.md#strictness-notes) for the generated catalog and
its regeneration command. Tests verify every documented example and fix.

## v42.0: four false positives from the AI-safety map inventory

Each relaxation applies only where no reading is ambiguous; ambiguous cases
stay refused.

- **-ly nouns and adjectives.** Words ending in -ly that are nouns
  (`assembly`, `subassembly`, `monopoly`, `anomaly`, ...) or adjectives that
  only open a noun-phrase subject (`friendly`, `ugly`, `lovely`, `costly`, ...;
  closed lists in `sentence_frames.go`) no longer count as sentence adverbs at
  the start of a step: `Subassembly organization is natural ...`, `Friendly
  action depends on ...`. Adverb-capable words (`likely`, `only`, `early`,
  `daily`) and any -ly word followed by a comma stay refused.
- **Clause values in clause slots.** A schematic variable right after
  `when`, `whenever`, `if`, `because`, `although`, `though`, `unless`,
  `whether` or `while` stands for a clause, so its value may be a whole clause
  with a verb and complement (`... even when U` with U = `machines are noisy`).
  The term-only check (`clauseInsideTerm`) is skipped there; every other
  binding check still applies. `that`, `since`, `after` and `before` can open a
  term, so they keep the term check.
- **Gerund subjects.** Superseded by v44.0: initial -ing words now refuse inspection even when a gerund-subject reading is available.
- **Noun/verb homonyms in terms** (`physics exploits not known to humans`)
  stay refused, since `exploits` can be read as the verb, but the message now
  names the refused binding and suggests writing the phrase into the rule.

## v43.0: indefinites must name one thing

Two gaps let a quantity phrase stand in for one thing. Both certified on
v42.0 and are now refused.

**An indefinite written before a variable.** When the rule writes `a`, `an`,
`some` (or another indefinite head) just before its variable, the instance
need not be an article plus a noun:

```text
1. If Bob greets a X, then Bob greets someone who is a X.
2. Bob greets a lot of people.
3. Therefore, Bob greets someone who is a lot of people. [1,2]
```

Telling `a lot of people` from `a dog` takes a lexicon the gate does not
have, so such a variable is refused in every position: object, subject
(`If a X arrived, ...`) and predicate (`If Rex is a X, ...`). Repair: drop the
article and let the variable stand for the whole phrase (`If Rex is X, then
Fido is X` with X = `a dog`), or write the phrase itself into the rule.

**An indefinite value.** A variable may take an indefinite value only as a
lone `someone`, `something`, `anyone` ..., or as `a`, `an`, `some` or `one`
followed by modifiers and one head noun with nothing after it. A
preposition (`a friend of Bob`, `a lot of people`), a relative word (`a man
who ...`), a conjunction, or a second indefinite after the head refuses the
value, as do the closed-class determiners `a few`, `a little`, `a great
many` and `a good many`. Values led by other quantifiers (`many robots`,
`several robots`, `most robots`, `any object ...`) keep their v42.0
treatment. After a copula the value is a predicate, so any predicate phrase may
be substituted there (`AIXI is a Bayesian agent with the universal prior`;
`Rex is a lot of fun`); existential `there is` is not a copula. `A majority of
robots is red`, certified before, is now refused (a preposition after the
head):

```text
1. If X arrived, then X is someone who arrived.
2. A lot of people arrived.
3. Therefore, a lot of people is someone who arrived. [1,2]
```

is NOT CERTIFIED. Repair: write the phrase into the rule (`If a lot of people
arrived, then ...`), or name the individuals. In an object slot the v39.0
message (state the existence claim as its own premise) still applies first.
`a little` is refused even where it is an adjective (`a little dog`), since
the gate cannot tell the two apart.

The former bare-idiom limitation is closed by v44.0 below.

With strictness notes on, the two refusals carry the notes
`slot.indefinite_written` and `slot.indefinite_value`. The `slot.quantity`
note lists no `also_refuses` example: none survived that is valid on every
reading, so the rule refuses only steps with an ambiguous reading. (Its old
example, `A group of robots`, is also refused by `slot.indefinite_value`.)

## v43.1: faster strictness notes

No verdict changes. Strictness notes (`StrictNotes`, the CLI's default
report) used to re-check every failing step once for each of the 15 strict
rules. The gate now records which strict rules refused something while it
checked each step, and the notes pass re-checks only those rules. A rule that
refused nothing cannot change the step when it is switched off. The re-checks
run concurrently (at most four at a time) and the notes are attached in
catalog order, as before. Re-checks skip the gate's diagnostic retries, which
change a failing step's message but never its verdict.

Switching several fired rules off at once is not a safe shortcut: the gate's
search can take a different path and fail where switching one rule off
passes. Three corpus arguments showed this, so every fired rule is re-checked
on its own.

The notes are the same as before. `TestStrictNotesFiredRulesMatchExhaustive`
compares them with the old exhaustive pass on every note example, and
`TestStrictNotesFiredRulesCorpusParity` does the same on a corpus listed in
`ARGCHECK_NOTES_PARITY_LIST`. On a 14-line argument with three failing steps,
checking with notes went from 51s to about 2.5s, against 1.3s for the plain
check.

## v44.0: schematic values must be singular terms

The default strict rule `slot.value_singular` allows term bindings only as
1–4-token proper names with non-sentence-initial capitalization evidence, or
`the` / a proper-name possessive followed by at most one modifier and a singular head.
Closed-class determiners, quantifiers, pronouns and numerals cannot be names
or heads. Coordination and general complements are refused; the bounded “the N of D”
shape below is admitted.

All indefinite term values are refused, including `a dog`, `someone`, and
`a lot`; the v43.0 shape check is no longer sufficient for certification.
Plural and quantity values such as `lots`, `most`, `the dogs`, and
`Bob and Carol` are refused. `The dog`, `the red dog` and (v45.0) `the big red dog` pass;
with two or more modifiers each must be a closed-list modifier or (v46.0) an allowlisted adjective, so
`the muddy wooden cart` passes but the noun-modifier `the brick garden wall` is refused;
`Rex` and `Bob's dog` require independent capitalization evidence away
from sentence start and Therefore/So/Thus/Hence. `the Bank of England`
is refused when its capitalised head is treated as name evidence; a lowercase
singular head with an evidenced name complement is admitted.

Whole-clause slots retain their behavior only when the rule does not also use the variable as a term. Copular predicate slots
accept any value after a copula, as in v43.0.
Bindings are checked again at repeated occurrences, so a predicate cannot
subsequently escape into a term position. Existing strict checks retain
priority for their own refusal notes; the new rule has a v42.1-style note.

Repair: use a name with evidence or a singular definite description, state
existence separately and then name the thing, or write the phrase literally
into the rule instead of a variable. This intentionally refuses valid
indefinite inferences, names with only ordinary sentence-initial capitals, and descriptions
outside the bounded grammar. The morphology check is conservative surface syntax.

Partial noun-head slots such as `the X` remain refused when X alone is not
an allowed term; put the entire description in X or write it literally.

## v44.0: round-2 term and binding gaps

- **`slot.description_shape` — Short definite descriptions.** A long description may swallow a finite clause or a second name. Rewrite: Name it, or use 'the dog'.
- **`slot.one_type` — One type per rule variable.** A clause-slot occurrence must not smuggle a clause into another occurrence used as a term. Rewrite: Name the thing in every occurrence, or write the phrase into the rule.
- **`eg.subject_only` — Subject witnesses only.** An object or passive subject may occur in an intensional position without asserting its existence. Rewrite: State the existential claim as its own premise.
- **`eg.name_witness` — Named existential witnesses.** A definite may covary with another quantifier; descriptions do not fix one witness. Rewrite: State the existential claim as its own premise, or use an evidenced proper name in an unquantified subject clause.
- **`term.numeral` — No numeral-led terms.** A numeral phrase can state an exact quantity rather than identify one constant. Rewrite: Name the thing, or use 'the mouse'.
- **`identity.constant_sides` — Constant identity sides.** Pronouns can shift referent and quantities need not identify one object. Rewrite: Name the thing, or use 'the dog' on each side.
- **`identity.extensional_context` — Closed extensional identity contexts.** An unlisted predicate may describe an intensional role under which co-referring names cannot be exchanged. Rewrite: State the substituted claim as a premise.
- **`slot.letter_in_name` — Letters adjacent to names.** A schematic letter may be a literal component of Model U or Malcolm X. Rewrite: Use a variable away from names, or write the name out.
- **`term.inflection_verbatim` — Verbatim noun and verb inflection.** A plural surface may not denote instances of the stem guessed by deleting its suffix. Instantiation must also preserve the premise verb form; singular every/each subjects cannot use a bare base verb unless it is also a past form. Rewrite: Write the rule with singular 'every N' (Every dog is wet). Keep the verb exactly as in the premise (Alice cut the paper).

All nine switches are on by default. A10/A22 are covered by description shape and one-type checking; A15 by subject-only EG; A16 by named EG witnesses; A17 by numeral terms; A18 by constant identity sides; A19 by extensional identity contexts; A20 by name-adjacent letters; A05 by verbatim inflection.

The implementation deliberately refuses more than the minimum requested:

- Mixed subordinate-clause/term schemas are refused outright, including valid rules such as “If when X is red bob smiles, then X is warm.” Write the phrase literally into the rule. Pure clause variables and pure copular predicate variables retain their registers.
- EG uses the closed active-verb register and the closed copular predicate grammar; unfamiliar active verbs, compound matrices, descriptions, and quantified surrounding clauses need an explicit existence premise. Description elimination cannot supply an unnamed existential witness.
- Identity sides require independent capitalization evidence for names, so a name seen only at sentence start may need a separately evidenced name or a singular definite. Identity substitution permits only the closed copular grammar; modal and ordinary active-verb substitutions are refused.
- A description has at most one modifier and a head, with no embedded name evidence. Numeral terms are refused independently of noun suffix. Every schematic letter U/V/W/X/Y/Z adjacent to a capitalized name component is refused, even in literal repetition of Model U. Logical scaffolding such as If X is exempt from the predecessor-name test.

Inflection matching has **three acceptance sites**: the shared term-candidate stemmer (including its finite exceptions and plural-only handling), and two counting-class normalizations. All three now preserve spelling. The singular-value shape detector still calls round2Singular only to reject plural-looking heads; it does not match or certify a changed spelling. The shared term-candidate site feeds UI, categorical syllogisms and term-identity comparisons. Existing plural-only note attribution is retained when that older rule alone is disabled in a diagnostic retry.

Focused regression coverage: validation/round2_terms_test.go and TestStrictNotesExamples. The lead must measure the corpus cost on the host.
## v44.0: strict scope and connective rules

- **`scope.mixed_andor` — Mixed connective scope.** A and B or C may mean A and (B or C) or (A and B) or C; relative clauses and lowercase names do not disambiguate it. Use 'both … and' or 'either … or' to show the grouping.
- **`scope.clause_start` — Controlled clause starts.** An operator such as perhaps inside a negated conjunction may scope over both clauses; distributing the negation changes that scope. Move the operator into each clause, or state the claim as an explicit premise.
- **`opener.ing_frame` — Initial -ing frame.** Following the script may qualify the entire conjunction rather than name its subject. Even genuine gerund subjects are refused when inspected. Closed-class clause starters such as `something`, `anything`, `everything`, and `nothing` are not frames. Move the frame into each clause, or state the framed claim as its own premise.
- **`scope.elided_copula` — Closed copula elision.** In Either the men are quiet or fish, fish may be a verb rather than a predicate with an omitted copula. Unknown predicates are not expanded. Repeat the subject and verb: 'or the men are fish'.
- **`scope.description_negation` — Description negation scope.** Wide negation need not assert that a description denotes; narrow predicate negation can presuppose existence. Only proper names permit the conversion. Add 'There is exactly one present king of France' and name it, or keep the wide negation.
- **`opener.ly_exception` — Adverb-capable noun exceptions.** Daily, early and only can be adverbs with scope over an entire sentence, even when they also have nominal uses. Move the adverb into each clause, or state the framed claim as its own premise.

These final-boundary checks precede normalized equality and apply independently of the certificate name. Whole literal reiteration remains opaque. The conservative scope scan may also refuse nominal coordination, quoted connectives, lowercase names, bare noun subjects, and genuine gerund subjects; use explicit grouping and full clauses. Copula elision requires one word from `singularPredicateHeads`.

### v44.0 refinements after round 2

Predicate positions after a copula accept any value, as in v43.0's
`afterCopula`: “If Rex is X, then Fido is X” admits “euphoric” and “a hero”.
A variable also used as a term still needs a singular value at that occurrence.
Internal capitals (AIXI, McCarthy) provide name evidence even at sentence
start; an ordinary initial capital alone does not.

The antecedent and consequent of “If P, then Q” are checked separately for
scope. A compound parenthesised operand is checked part by part, so grouping
cannot hide an unsafe clause start. Expletive “there” followed by be or a
modal, and a possessive subject, open a clause. A verb contraction is not a
possessive: “John's dog” and “John's running” have different shapes.
After a capitalised subject, the clause-start check accepts the frame verb
lists plus a closed list of common argument verbs (greets, believes, claims,
requires, implies, …), so “Alice is happy and Alice greets Bob; therefore Alice
greets Bob” certifies. The list stays closed; sentence adverbs and -ly/-ing
words are excluded before it is consulted.

“The N of D” is a singular term when the head is singular and D is an
evidenced name or an admitted singular definite description, for example
“the death of the child”. Nested of-complements, indefinite complements,
plural heads and quantity/partitive heads remain refused.

Refusal diagnostics cover U/V/W as well as X/Y/Z. When a single v44 rule
accounts for a failed binding, its explanation and rewrite take priority over
the older indefinite-object fallback. This changes messages, not verdicts.

Closed `atom{...}` literals remain opaque to the English scope scan. The
canonical “both that …, and that …” scaffold, explicit parenthesis grouping, and
a conditional used as a complete operand retain their own boundaries. Wide
negation around an identity is checked around its two terms, rather than
being mistaken for part of the left term. A conservative witness refusal
does not claim that an alternative scope reading has a countermodel.

## v45.1: faster checks

No verdict or note changes from v45.0. Clause normalization depends only on
its input clause, and schema search asks for the same clauses many times, so
its results are now cached, as is the default-rule binding check repeated for
every candidate value. Both caches stop growing at 50,000 entries.

The 16 strict rules introduced in v44.0 now report to the strictness-notes
recorder, including the refusal paths changed in v45.0. The notes pass
re-checks them only when they recorded a hit, with no version-wide fallback.
On the 14-line argument with three failing steps used for v43.1, the plain
check takes 1.2s (v43.1: 0.95s; v45.0: 2.9s), and the check with notes takes
1.7s (v43.1: 1.8s; v45.0: 10.2s). These are medians of three runs on one host.

## Known limits

Each word or phrase is assumed to keep one meaning throughout an argument. A
switch in meaning is a fidelity or premise-truth error, not a validity error.
“Every bank is regulated; the river edge is a bank; so the river edge is regulated”
stays VALID: the validator uses the same meaning of “bank” throughout.

The following are completeness limits: valid arguments outside the supported grammar
can be refused. A rewrite may require an explicit bridge or a separately
justified premise; adding that premise changes what the validator assumes.
Rule names in backticks are strict switch IDs where available, otherwise the
catalog inference name. Audit B numbers refer to `workspace/audit/limits.md`.

| Rule / audit item | Valid example refused | Rewrite for certification |
| --- | --- | --- |
| `slot.value_singular` | “If W is useful, W is valuable; silt is useful; therefore silt is valuable.” Since v46.1, bare kind/mass/plural values (including allowlisted water) and long bare noun phrases cannot fill term slots: their quantity is not fixed and their reading can shift. | Write “If silt is useful, then silt is valuable” literally, then apply modus ponens. Do the same for a long phrase such as “signals from the model”. |
| `slot.value_singular` | “If X arrived, X was seen; Rex arrived; therefore Rex was seen”, with Rex occurring only sentence-initially. | Use a literal “If Rex arrived, then Rex was seen”, or supply independent capitalization evidence. AIXI and McCarthy already have internal-capital evidence. |
| `term.inflection_verbatim`, `noun.pluralia_tantum` (B13) | “All dogs are animals; the dog is a dog; therefore the dog is an animal.” Plural-to-singular class matching is refused. | Write “Every dog is an animal”, retaining the same singular noun. Lexically distinct glasses/glass requires an explicit bridge, not a spelling change. |
| `scope.clause_start`, `opener.ing_frame` (B03, B12) | “Swimming is healthy and the lamp is lit; therefore swimming is healthy.” Bare nouns, adjectives and -ing subjects can fail the clause-start grammar; “Arguably reliable machinery works and the lamp is lit” also fails the opener check. | Name the activity with a definite subject: “The activity is healthy and the lamp is lit; therefore the activity is healthy.” For an unfamiliar verb such as “Alice pirouettes”, declare a quoted `atom{...}` literal for the complete clause before applying propositional rules. |
| `scope.clause_start` (capitalised subject) | “Alice is happy and Alice pirouettes; therefore Alice pirouettes.” After a capitalised subject the next word must be a listed finite verb (the frame verb lists plus a closed list of common argument verbs such as greets, believes, claims, requires, implies). | Use a listed verb, or declare an `atom{...}` literal for the clause. |
| `scope.clause_start`, `identity.constant_sides`, `eg.name_witness` (explicit FOL and Fitch) | “alice admires alice; therefore some x is such that (x admires alice)”; “Suppose c is a student and c greets Bob” as an existential-elimination assumption. Lowercase constants and single-letter eigenvariables are not name evidence. | Use capitalised names with evidence, and a capitalised fresh name for the witness: “Suppose Cyd is a student and Cyd greets Bob.” |
| `slot.description_shape` | “If X arrived, X was seen; the brick garden wall arrived; therefore the brick garden wall was seen.” With more than one modifier (v45.0), any modifier outside the closed modifier list and (v46.0) the allowlisted adjectives is refused, as is a capitalised modifier counted as name evidence. | Write the entire description literally in the conditional, or name its referent and use that name consistently. |
| `scope.clause_start` (B01 surviving completeness boundary) | “Alpha eats, shoots, and leaves; therefore Alpha eats, shoots and leaves.” Even harmless Oxford-comma changes in a verb list can be refused. | Preserve the original punctuation verbatim and reiterate the clause. |
| `term.clause_inside` (B04) | A schematic inference about “physics exploits not known to humans” can be refused because exploits can be a verb. | Write that phrase literally in the rule instead of filling a variable with it. |
| `slot.indefinite_written` (B05) | “If a X arrived, then a X departed; a dog arrived; therefore a dog departed.” | Write “If a dog arrived, then a dog departed” literally. |
| `slot.indefinite_value`, `slot.value_singular` (B06–B07, B14) | “If X arrived, X departed; a little dog arrived; therefore a little dog departed.” “A friend of Bob” is also outside the term grammar. | Write the entire phrase literally in the conditional. For repeated existential witnesses, state existence and introduce a fresh name in a supported existential subproof. |
| `identity.safe_position` (B08) | “Alpha is Beta; the robot kicks Alpha; therefore the robot kicks Beta.” Extensional object substitution is still refused. | Supply the explicit bridge “If the robot kicks Alpha and Alpha is identical to Beta, then the robot kicks Beta”, then use the cited premises. |
| `relation.object_extensional` (B09) | “The robot admires every hero; Alpha is a hero; therefore the robot admires Alpha.” | Supply an explicit conditional for that instance and apply it; the dedicated relational grammar has a closed verb vocabulary. |
| `unless.anaphor` (B10) | “The alarm sounds unless this battery is dead; this battery is not dead; therefore the alarm sounds”, with a fixed battery reference. | Use the same definite name (“the battery”) throughout, or write the conditional with the negated antecedent explicitly. |
| `conditional.postposed_if` (B11) | “The motor vibrates if the switch is on; the switch is on; therefore the motor vibrates.” | Put the condition first: “If the switch is on, then the motor vibrates.” |
| `schematic instantiation` / verbatim matching (B17, B22) | “Every bachelor is unmarried; Bob is a bachelor; therefore Bob has no spouse.” The lexical equivalence is not supplied. Temporal paraphrases likewise do not match automatically. | First derive “Bob is unmarried”; add and cite “If Bob is unmarried, then Bob has no spouse.” Supply temporal bridges explicitly too. |
| `property abstraction` (B23) | “Alice runs; therefore Alice has the property of running.” Noncopular property abstraction is outside the canonical grammar. | Use the canonical copular property form, or supply the exact conditional bridge from the noncopular claim. |
| `property abstraction` / typed bearer grammar (B18) | “The property of being red is abstract; therefore it has the property of being abstract” is outside the ordinary bearer grammar (repeat the full bearer in the conclusion). | State the higher-order claim as its own explicit premise and reiterate it; do not coerce a property into an individual slot. |
| `counting introduction` / `counting elimination` (B19, B21) | “Exactly six dogs are red; therefore at least six dogs are red.” Counts above five and proportional-overlap deductions are not implemented. | Supply the exact arithmetic conditional as a premise and apply modus ponens. |
| `counterfactual conditional proof` (B24) | A valid counterfactual proof using irregular verb recovery can lack a supported surface form. | State the counterfactual result as an explicit premise, then reiterate it; use the catalog's supported auxiliary forms when available. |
| `necessity introduction` (B25) | In S4, “necessarily P; therefore necessarily necessarily P” is valid but the S4 axiom is not assumed here. | State “If necessarily P, then necessarily necessarily P” as the additional system axiom and apply it. |
| `FOL universal generalization` (B26) | A proof of an untyped predicate schema from its arbitrary instance is outside the schema-introduction grammar. | State the schema as a premise; use explicit first-order variables for supported individual quantification. |
| `notation equivalence` (B27, B34) | A readable sentence with enough quantifiers can overflow reading enumeration even when the intended explicit formula is unambiguous. | Write the explicit-variable FOL formula with its scope fixed, then use FOL rules. |
| `relative universal instantiation` (B28) | “Every runner who jogs is fit; Alpha is a runner; Alpha jogs; therefore Alpha is fit.” The relative-verb vocabulary is closed. | Add the literal bridge “If Alpha is a runner, then if Alpha jogs, then Alpha is fit”; apply modus ponens twice. |
| `FOL existential elimination` (B29) | A valid scoped witness proof may be refused if its name also occurs in an earlier closed subproof. | Rename the witness to a globally fresh constant throughout its subproof. |
| `description introduction` / `description elimination` (B30) | A valid description proof can exceed the fallback's reading-enumeration bound. | Name the referent, state its existence and uniqueness explicitly, and split the derivation into smaller FOL steps. |
| `schematic conjunctive modus ponens` (B31) | A valid inference requiring eleven antecedent conjuncts exceeds the ten-conjunct search bound. | Split the conjunction into intermediate steps and smaller literal conditional applications. |
| `FOL universal instantiation` (B32) | A valid intended instance is refused when an opaque literal body would collide with a bound-variable spelling. | Alpha-rename the bound variable and quote literal labels before instantiation. |
| Numbered input and citation bounds (B33) | An otherwise valid proof exceeding input or citation limits is refused. | Split it into smaller separately checked lemmas and cite the explicit lemma statements in the final proof. |
| Atomic label matching (B36) | “Definition (a) holds” cannot expose an argument inside the label's parentheses. | State the definition's content as a separate numbered premise and cite that content. |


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

## v46.0: allowlisted plural/mass values and allowlisted heads (historical)

`slot.plural_mass_value` (on in v46.0, off by default since v46.1) admits zero to two allowlisted
adjectives followed by an allowlisted plural/mass head in a schematic term slot.
For example, subgoals are dangerous, advanced machines are dangerous, and
humanity is valuable can instantiate matching rules. No commas, possessives,
post-head material or capitalized name evidence on the head are admitted by this
path. Plural heads reject is/was/has/does and registered third-person -s verbs;
reviewed mass heads reject are/were/have/do. Every occurrence, including the
consequent, is checked.

`slot.plural_witness` (since v46.0, on) refuses repeated bare witnesses in a
rule antecedent and consequents containing same, both or together. It also
conservatively refuses bare values in steps citing multiple non-rule premises.
Water in the cup and water in the bottle does not establish the same water.
Name each portion or state the conclusion as a premise. This guard may refuse
valid uses of different variables or nested repeated occurrences.

Descriptions require an allowlisted singular head; a plural complement in the
bounded group/set grammar requires an allowlisted plural/mass head. Because the
same explicit quantity exclusions remove group/set themselves, their v45
examples now refuse. The pump, the main valve and the death of the child remain
accepted. Two or more description modifiers must be allowlisted adjectives or
recognized ordinals; one modifier retains the v45 behavior. Coordinated
predicates accept allowlisted adjectives (including general) and an optional
recognized adverb for each conjunct.

Quantity words (lots, plenty, dozens, hundreds, ages, droves), numerous robots,
unknown heads such as quokkas, the lot, the bulk and the majority of voters stay
refused. Identity sides remain singular; existential, counting and description
inference rules do not acquire bare plural witnesses. Unknown vocabulary is
never presumed safe. Frequency cutoffs, WordNet coverage, homographs and the
reviewed mass classification are conservative lexical limits, not a general
English parser. `former` conflicts with the required legacy-modifier list; the
explicit adjective exclusion wins, while the separate ordinal rule is retained.

## v46.2: pronouns cannot link numbered statements

A single comma no longer groups mixed top-level and/or. Use both...and,
either...or or parentheses; otherwise the existing grouping syntax refusal
applies, with the hint `use either...or / both...and, or parentheses to group`.
This supersedes the comma grouping introduced in v32.0.

`term.pronoun_cross_statement` refuses matched spans containing he, she, it,
they, him, her, them, himself, herself, itself, or themselves.
`term.possessive_cross_statement` does the same for his, her, their, or its.
Both are default-on, case-insensitive, whole-token rules. They cover conditions,
consequents, term comparisons, and schema/slot values across different numbered
statements, originally including weather/expletive “it” (corrected by v46.4 below). A sole apparent antecedent is not
an exception: deciding reference would require open-class knowledge.

A pronoun in an unused conjunct or newly introduced disjunct remains allowed.
Repeated occurrences within one numbered statement may still match each other.
The “it” consumed by canonical logical scaffolds is syntax, not a matched term.
Replace a free pronoun with its name or noun phrase; replace “his wife” with a
name or a phrase independent of a pronoun.

The gate checks statement isolation after a candidate succeeds: pronouns receive
fresh statement-local spellings and the same catalog must still accept the
inference. This covers verbatim comparisons, schematic bindings, direct property
comparisons, and the scope/FOL fallbacks at one boundary. No existing refusal
message is rewritten. Both guards record their strict-rule hit for notes.

Schematic unification also rejects pronouns in completed slot bindings, including
a variable used only in the antecedent. That slot still links the concrete
statement to its schematic rule. The isolation replay rejects its private
spellings in slots too, so a variable cannot absorb a renamed pronoun.


## v46.3

Certified-reading output and structured refusals are additive reporting changes;
the matching catalog and all certification/refusal decisions are unchanged.
Passed steps expose `paraphrase` and `paraphrase_form` in JSON and validate/MCP
step details. The text CLI opts in with `--paraphrase`. Renderers use selected
schema comparison slots, actual substitutions/patterns, and checked FOL ASTs;
legacy forms without a complete tree retain a labeled semi-formal application.
Counting, notation equivalence, descriptions, and relational scope choices
retain their checked readings. Final rejecting guards clear earlier readings.

Failed steps add `refusal.span` (statement number, exact text, rune offsets),
`refusal.rule`, and `refusal.hint`. Existing notes, mismatches, and messages are
pinned against v46.2 fixtures. Pronoun diagnostics point to a token; quoted
mismatch excerpts use the smallest located excerpt. Diagnostics without an
exact location use a whole statement; scope failures without a statement ID
fall back to the first statement. Grouping syntax diagnostics add the same
metadata to syntax details, without running the entailment gate.

Every certified step of every `argcheck-accept` example in rules.md is covered
by a deterministic golden snapshot, regenerated with `-update-paraphrases`.
Tests require a nonempty reading, reject personal-pronoun tokens, and apply the
production grouping check outside quoted literal operands. Additional tests
cover FOL binder separation, schematic bindings, fallback notation, refusal
spans, pinned legacy diagnostics, JSON defaults, and the text flag.

Necessitated schema applications explicitly retain the necessity wrapper on
each premise and the conclusion. Scoped renderings mark discharged ranges
separately from ordinary premises. Structured refusal fixes may reuse strict
rule diagnostic retries even when the notes array is not requested.

## v46.4

The v46.2 brief's weather/expletive refusal was too broad. Dummy “it” has no referent to shift. The exemption is a closed allowlist; possessives and all other pronouns retain their existing checks.

### The allowlist (an "it" token is exempt only when the text starting at that token matches)
1. Extraposition frames with "that" (extend crossStatementScaffold; contractions via
   expandGateContractions, as now):
   `it is [not] (true|false|the case|possible|necessary|likely|unlikely|certain|clear|obvious) that`,
   the existing `it is the case both that`, and `it (seems|appears|follows) that`.
   "that" is REQUIRED: "It is true." or "it is clear" without "that" is not exempt.
2. Weather verbs, intransitive only: `it (rains|snows|hails|drizzles|pours|sleets|thunders)` and
   `it is (raining|snowing|hailing|drizzling|pouring|sleeting|thundering)`.
   Exempt ONLY if the verb is followed by end of clause: end of statement, a comma, ", then", " then ", " and
   ", " or ", or a closing parenthesis. "it rains water" / "it pours the tea" (an object follows) is NOT
   exempt, so a referring "it" (a sprinkler, a teapot) used with that verb stays refused.
   Adjectival weather ("it is wet", "it is cold") is NOT exempt.
3. The exemption covers only that one "it" token. A later "it" in the same statement is checked on its own.
   So "It is true that it is valid" exempts the first "it" and still checks the second.

## v46.5

`term.indefinite_singular` refuses a/an noun phrases as individual constants across statements, including instantiation, FOL, counting and ambiguous indefinite quantifier readings. Predication and verbatim propositional steps are unchanged.

`scope.mixed_andor` now treats a `both ... and` or `either ... or` frame as marking only its own connective. `Both A and B or C` is refused; write `Both A and either B or C`, or parenthesize. Likewise, an either-frame needs an inner `both ... and` or parentheses around a conjunction. This applies recursively in premises, conclusions, conditionals, negations and modal scopes. Before v46.5 the docs gave `Both A and B or C` as the grouped repair; that form is now refused.

## v47.0

The 23 closed `amb.*` families in [the rule catalog](rules.md#v470-known-ambiguity-refusals) are refused throughout otherwise valid arguments, including verbatim reuse and unused premises. Existing refusals keep priority. Mixed quantifier order and quantified object domains must be explicitly scoped; modal flavour, generic force and plural cardinality require explicit wording. The bounded recognizers union relation candidates and do not select a reading. See the catalog for every boundary and the nine documented known limits. Family rewrites can overlap other ambiguity rules.

## v47.1

Ordinary-if certificates now follow the [conditional restriction catalog](rules.md#v471-ordinary-english-conditional-restrictions). This covers legacy and FOL rules, counting/description clients, notation conversions, expanded bridges, surface retries and necessitation. Same-antecedent conditional proof replays only actual dependencies and preserves derived-import provenance. Internal categorical restrictors remain material and cannot be converted to indicative if. Barbara and conditional-family UI + plain MP remain valid. No completeness is claimed for nested, Boolean, modal or quantified conditional embeddings.

## v47.2

Writer-declared vocabulary extends names, singular count nouns and general
adjectives; declared plural/mass nouns only tighten detection. Headers and
repeatable CLI flags share the library parser and evaluation-local vocabulary.
`--emit-header` makes flag settings portable. Used declarations appear in text,
paraphrases and JSON; unused entries warn. Five `decl.*` vetoes reject malformed
entries, closed/excluded vocabulary, singular/plural conflicts, plural-name
smuggling and lowercase common-word/name collisions. All semantic lists and
existing pronoun, indefinite, ambiguity and strict-if guards remain active.

`v472_declarations_test.go` covers the public API, builtin JSON options,
case/union rules, invalid and late headers, fences, noun/adjective extensions,
plural detection, safety vetoes, warnings and concurrent isolation. CLI tests
exercise flags, JSON, paraphrases, quiet output and emitted-header round trips.
`testdata/v472_probes.json` supplies portable acceptance/refusal probes, run by
`TestV472Probes`. The v47 baseline bar remains 273/273. Full host tests and
corpus/mutant sweeps are release checks, not claimed as executed in this run.

Release integration follow-ups are recorded in
[v47.2 integration](v47.2-integration.md): the hosting application vendor update, site display,
and the declaration-aware attacker brief for counted confidence-bar rounds.

### v47.2: schematic instantiation of a premise

The appended 122nd schema certifies an instance of one supplied schematic
premise in any frame, including an if-frame or an "every situation in which"
frame. It replaces all U..Z occurrences consistently
with singular terms, preserving literal quantifiers, frame words, connectives,
grouping and order. Real quantified objects cannot be instantiated by this
schema; the existing v38 extensional-object check still governs that inference.
Existing term allowlists, declarations, ambiguity and nested-conditional
refusals remain active. See the executable examples in
[rules.md](rules.md#schematic-instantiation-of-a-premise).

Conditional proof over a contingent fact remains a documented limit:
`B ⊢ if A then B` is refused under `cond.conditional_proof`, as tested by
`TestV472ConditionalProofContingentLimit`. Instantiating a conditional family
does not license chaining or discharge over imported facts.

The closed `instance.capture` guard applies before term-admissibility checks to
both general premise instances and their conditional-instance subset. It
refuses substituted demonstratives (`that`, `this`, `those`, `these`), `such`
(including `is such that`), pronouns and possessives, `the same`, and gate-defined
schematic variables U..Z. Under an explicit `is such that` scaffold, introduced
quantifier/binder words are also refused. Literal frame anaphors are not
substitutions. The refusal explains the capture risk and asks the author to
"use a term that stands alone (a name or a self-contained description)".
`TestV472InstanceCapture` covers the Singer-frame near-misses, the conditional
path, scaffold re-scoping, and valid name/declared-name/description controls;
`TestV472InstanceCaptureWordBoundaries` checks whole-word and variable boundaries.
Executable capture near-misses appear in rules.md. This is a conservative
closed lexical guard, not general natural-language binding resolution.

## v47.2.1

Individual terms on non-copular/copular UI, positive/negative relational UI,
multi-slot UI, FOL UI, relative clauses, relational scope conversion and its
notation/FOL fallbacks, existential witnesses, universal MT, counting uniqueness
and description instantiation share the existing quantity/partitive and
plural/mass exclusions. They do not add schematic name-evidence requirements.
Arbitrary and lowercase names remain available; schematic MP, #3 premise
instantiation and identity checks retain their full admission policy.

`term.verb_number` distinguishes is/are, was/were, has/have and does/do in
matched clauses. Ground FOL conversion preserves copula number. Retained
non-copular UI and quantified class-conversion agreement are restricted to
unambiguous heads, with invariant noun knowledge centralized in the lexicon.
See the v47.2.1 rules notes for the complete retained-conversion list.

Regression coverage includes both r2/codexB fish attempts (041 and 061), both
directions of all four auxiliary pairs, conditional-antecedent matching,
internal FOL readings below the ambiguity gate, invariant noun controls, and
literal dog reiteration. The required v47/v46.1/v46.5 selection, unchanged docs
examples and golden, 39 + 6 attempts, and 273-case external bar are checked.
The workspace v4721b result report records the separate legacy inflection audit.

## v47.3

Conjunction elimination and conjunct splitting now require a recognized complete
final predicate endpoint for an unparenthesized conjunction with two finite
predicates. The `amb.conjunction-modifier` allowlist covers closed copular,
intransitive and transitive frames, with narrow scoped extensions documented in
[rules.md](rules.md#v473-conjunction-endpoint-allowlist-m). Trailing adjuncts such
as “on paper” need explicit scope; vocabulary declarations cannot extend this
grammar. Parenthesized conjuncts and the existing catalog rewrite hints retain
their scoped handling. This conservative grammar also refuses unrecognized
endpoints without asserting that every excluded string is ambiguous.

Every-other, kind predicates, and deontic MP/MT retain their previous handling:
premises are read literally, and a false premise is not itself a hole. Deontic
detachment is certified on the narrow-scope reading by pb's ruling; the wide,
information-sensitive/restrictor, and contrary-to-duty/dyadic readings remain
known limits, detailed alongside the comparison-class limit in rules.md.

## v47.4

Inner conjunct boundaries now receive the endpoint allowlist check, closing
set-off hedge escapes without changing explicitly parenthesized conjunct scope.
Declarations cannot turn existing adverb/hedge or modifier-frame vocabulary
into names, nouns or adjectives. Counting determiners now participate in
`amb.quantifier-order`; explicit binder scaffolds and commuting universals
remain admissible. Both narrow and wide counting hint rewrites pass the gate;
the narrow rewrite supports universal instantiation. See the v47.4 rules notes
and `TestV474R4Attempts`, `TestV474Controls`, `TestV474HintRewrites`.

## v47.5

The v47.4 adverb/hedge/modifier-frame extension of `decl.closed_word` is removed
(pb ruling: declarations are trusted stipulations). The original closed-class
declaration vetoes remain, and set-off declared hedges are still refused by the
conjunct-boundary rule.

Every/each/all-first noun phrases (including all the N) now take widest scope
within their predicates: "Every X is Y" is read as "for each X, that X is Y".
The existing instantiation and distribution routes cover quantities, raising
frames and same/different predicates under this convention. Successful uses
carry `note.every_wide_scope` in text and JSON with a for-each paraphrase and
an explicit `is such that` rewrite. Plain all-universal predicates need no note.
This does not infer a common object for everyone or expand the catalog's
supported class/term shapes. Non-universal-first mixed binders, quantifier
negation, indefinite-singular objects and plural/class mismatches remain
refused; explicit scaffolds retain their previous checks.

## v47.6

Non-copular universal instantiation now requires the premise verb form verbatim,
including with a singular every/each subject. The every-N agreement fallback
no longer accepts `cut` → `cuts`, `put` → `puts`, `hurt` → `hurts`, `read` →
`reads`, `set` → `sets`, or ungrammatical `walk` → `walks`. This is a tightening
only; existing verb-alternation refusals remain refused. The existing
`term.inflection_verbatim` rule covers both noun and verb inflection. Its hint
is: keep the verb exactly as in the premise ("Alice cut the paper").

Verbatim past `cut`/`put` and present `walks` remain accepted. Verbatim
`Every student read exactly one book` → `Alice read exactly one book` remains
accepted with the every-first scope advisory. `validation/v476_test.go` covers
all brief fences, declared `glorp`, all five r6 TENSE attempts, the shared
all-N route, and regular/irregular inflections from the former fallback.

Part b also refuses verbatim instances of agreement-error universals:
`Every student walk the dog` and `Each student walk the dog` cannot license
`Alice walk the dog`. `term.inflection_verbatim` now asks for a singular verb
("Every student walks the dog") or a past form ("Every student walked the dog").
The check uses explicit base/singular/past entries in
`validation/lexicon/verb_forms.go`; unknown verbs are not inferred by suffix.
It covers the non-copular, relational, scope-expanded, counting and schematic
premise-instance paths. Copular scaffolds are not themselves malformed
non-copular subjects; original premises are checked before their scope readings
can bypass the restriction. Base/past homographs and modal/do auxiliaries are
exempt. Modal refusal remains `amb.modal-flavour`.

Part c adds exactly `never`, `rarely`, `seldom`, `hardly`, `scarcely`, and
`barely` to `amb.quantifier-negation` for every/each/all-first residual scopes.
The shared ambiguity guard covers premises and conclusions, independent of
inference route. Explicit scope remains available: `Every student is such that
that student never sleeps`. Lexical negatives (`fails to sleep`, `is unable to
sleep`) and name-subject repetition remain valid; existing scope advisories
are unchanged. This is a refusal-only addition, with no catalog version bump.
`TestV476NegativeAdverbs` covers all six words, quantifier boundaries, repetition,
conjunction elimination, instantiation, and the valid controls;
`TestV476R6NegativeAdverbAttempts` covers all seven supplied r6 cases.

## v47.7

Four tightening-only checks cover non-allowlisted letters, unknown near-function
word spellings, the closed predicate-adverb vocabulary on universal
instantiation/distribution, and plural all/all-the number-invariant subjects.
The 33 brief fences and seven r7 attempts are embedded in
`validation/testdata/v477_fences.json`, exercised by `validation/v477_test.go`.
Accented Latin names, single-script words in non-confusable scripts (東京,
서울; Greek and Cyrillic stay refused), harmless symbols, the explicit scope
scaffold, `hardly/scarcely/barely any` and
`just/only/exactly + numeral` remain supported (`validation/v477b_test.go`).
Unknown lexical predicates can now require declarations or an explicit scope
scaffold; this is a deliberately bounded register rather than general English
spellchecking or part-of-speech inference. Corpus costs, changed assertions and
route coverage are recorded in [v47.7 validation](v47.7-validation.md).

## v47.8

Whole-input NFC character checking now precedes parsing, including declaration
lines. Invisible controls and residual combining marks are refused under
`input.disallowed_character`; unsupported letters retain their earlier ID.
Normalization never grants a proof that fails with the original spelling.

All/all-the subjects are plural without a noun catalog. The shared matcher and
post-certificate guard apply this to relational, n-place, schematic and
distribution routes. Every/each behavior is unchanged.

The historical every-first adverbial/PP lists are superseded by v47.9 below.
All r8 probes remain embedded in `validation/v478_test.go`. Other v47.8 checks
are unchanged; see [v47.8 validation](v47.8-validation.md) for their inventory.

## v47.8.1

All declaration lists now reject accent/case lookalikes and single-edit spellings
of closed function words, including hyphen components (`ńot-happy`). Short
function words require exact normalized matches. Existing closed-word refusals
keep their IDs. The guard adds no inference forms or accepted spellings: catalog
size remains 122. See [v47.8.1 validation](v47.8.1-validation.md) for the exact
assertion changes, declaration-line inventory and the pre-existing `Noa` refusal.

## v47.9

Every/each/all/all-the-first predicates consumed by any predicate-matching or
composing route must be bare: verb plus its own arguments. This covers universal
syllogism, contraposition, distribution, schematic, relational and n-place
routes. Whole-clause propositional reuse and name subjects are unchanged.

Supported arguments are direct objects, copular adjectives/NPs, passive
by-agents, closed governed/recipient/adjective PPs, and the already supported
raising/control and participial infinitives with recursively bare VPs.
Predicate-NP relatives now require the closed shapes below; subject restrictors
retain their previous handling. The existing lexical guard remains;
listed PP frames do not grant new lexical permissions.

Leftover adverbs, adverbial PPs (including previously allowed locative/temporal
ones), hedges and subordinate clauses receive `amb.every_trailing_modifier`.
The hint is `state the scope: "Every N is such that that N …"`. Negative scope
keeps `amb.quantifier-negation`. The explicit-scope placeholder now contains
letters only and no longer fabricates a numeral for `amb.bare-cardinality`.

The passive by-agent and placeholder repairs, plus the four fix-pass argument
shapes below, are authorized new acceptances. Conditional scaffolds and scaffold syllogisms that rename the bound
class stay refused. The 19 brief fences, nine byte-pinned r9 attempts and five
addendum fences are in `validation/testdata/v479_fences.json`. All r8 fixtures
remain refused. See [v47.9 validation](v47.9-validation.md) for changed assertions,
complete route inventory, writer costs and the bounded corpus audit. The full
13k-file host sweep remains unmeasured.

### v47.9 fix-pass coverage

The lead's fix pass defines five closed shapes:

1. Any sequence of lexical or declared adjectives may precede a noun head and
   compound nouns. Dual noun/adjective readings do not end the modifier scan
   early (`a mere muddy clothing action`). The existing reviewed adjective-base
   inventory supplies nominal modifier evidence too. This does not allow a
   sentence adverb before the verb.
2. A copular adjective may have one immediately preceding degree adverb, also
   on each coordinated adjective (`very happy and extremely tired`). The closed
   list is **very, extremely, quite, rather, highly, fairly, slightly, somewhat,
   completely, entirely, fully, totally, wholly, utterly, deeply, too, purely**.
   This reuses the existing degree register (including `purely`) and adds the
   lead's listed copular forms. Probably, possibly, generally, usually, mostly,
   supposedly and morally are excluded. Post-complement and pre-verbal degree
   adverbs remain refused.
3. A copula may take one PP complement: preposition plus a complete NP. The
   prepositions are **in, on, at, under, over, near, inside, outside, behind,
   beside, between, among, within, with, without, into, from, of, above, below**.
   Known sentence-hedge PPs from `frameAdverbialPhrases`, plus `in the main`,
   cannot be copular complements or be swallowed as nominal attachments.
   `is in our power` passes; `is in the garden in the main` refuses.
4. A copula plus an existing infinitival-governor adjective or past participle
   may take `to` plus a recursively bare VP. Participle evidence is `-ed`, or
   adjective-lexicon membership plus registered verb/closed irregular-participle
   evidence. `is permitted to enter the archive` passes; its `in the main`
   extension refuses. An arbitrary adjective does not license an infinitive.
5. Predicate-NP relatives are checked. Subject relatives (`who/which/that` +
   VP) require a bare VP. Object relatives (`whom/which/that` + NP + registered
   transitive verb, or NP + governed verb/preposition) must consume everything.
   The object-relative grammar uses the existing transitive and governed lists;
   it does not infer missing arguments in arbitrary clauses. Ruling 5b also
   admits pied-piped predicate relatives: one `v479NominalPrepositions`
   preposition plus `which`/`whom`, a complete subject NP, and a recursively
   checked bare VP consuming the rest. `a sample in which the inhibitor
   blocked the enzyme` and `a person with whom the mayor works` are supported;
   an `in the main` tail still refuses. Other shapes refuse. Subject-NP
   restrictor relatives retain their previous handling and opaque early return.

Ruling 5 deliberately changes VALID to REFUSED: a relative cannot conceal
`reads books in the main`. It also supersedes the earlier addendum's exemption
for a predicate class such as `person who is happy in the garden`. The subject
restrictor in `Every person who is happy in the garden is rich` is unchanged.

Fix pass 3 (ruling 5c) covers predicate-NP `P which/whom` followed by one
balanced parenthesized group ending the predicate, including nested truth
wrappers. The three fix3 fences pin the nested wrapper, simple bracketed body,
and refused trailing `in the main`. Boundary tests cover both relative markers,
multiple groups, and unbalanced parentheses. Bracket contents bypass only the
bare-predicate grammar; independent gate guards remain active.

## v47.9.1

Passive by-agent NPs use a closed determiner/possessive/numeral, proper-name,
or object-pronoun allowlist intersected with the existing complete NP grammar.
Calendar names cannot serve as proper-name agents. The 16 lead fences are
pinned in `v4791_fences.json`: only 8, 9, 10, 11, and 14 change from VALID to
REFUSED (`by Monday`, `by accident`, `by default`, `by the way`, `by December`),
all with `amb.every_trailing_modifier`, per the corrected lead ruling.
The `by them` fence retains its independent cross-statement pronoun refusal.
Direct tests cover all seven object pronouns, plural/numeral agents, declared
name evidence, calendar exclusions, bare nouns, and fixed-phrase controls.

Verification before the head-exclusion addendum: `go test ./validation -run 'V479|ByAgent'
-vet=off` passed (0.492s), the CLI built successfully, and all 16 fences were
checked with `workspace/cli-v4791 --json FILE`: four newly refused, zero newly
valid. The full suite remains for the host run.

The head-exclusion addendum adds nine fences (entries 17–25 in the same
fixture file). Addendum fences 4 and 5 (`by the dozen`, `by the book`) change
to REFUSED; the other seven retain their recorded verdicts. Original fence 11
(`by the way`) also changes to REFUSED under the corrected lead ruling.
The closed list is checked against the last noun, or the noun immediately
before an `of` complement, in lowercase/as-written or singular form. Direct
head-check tests cover lexically absent heads, plurals, `of` complements,
non-head words, and preservation of proper-name agents.

Addendum verification: `go test ./validation -run 'V479|ByAgent' -vet=off`
passed (0.586s); the CLI rebuilt successfully and all 25 fences matched their
targets with zero newly valid fences. Relative to a8f320b, only `by the way`,
`by the dozen`, and `by the book` change among these fences. No full suite ran.

### v47.9.1 STOP fix: subject-restrictor refusals

The bypass originated in **ea5ce3861095ff6c7030f5c8ba056dd71fba70f5**
(`Apply five closed bare-predicate shape rulings and audit writer costs`). Its
change to `v477AdverbialRefused` called `v479SubjectBoundary`, moving the scan
past the subject PP that 6f68987 inspected. The fix removes that adjustment and
its now-unused helper. It reuses the old lexical guard for subject PPs across
all routes, before either a bare-predicate refusal or a passive-agent exemption.
The approved predicate-only degree handling remains; the subject scan itself
matches 6f68987.

`v4791_restrictor_fences.json` contains the 12 lead fences and embedded text for
r4/codexA/008, 034, 045, 046; r6/claude/061; r9/codexA/039, 040. Tests also read
each external fixture when present and check it against the embedded text.
All seven external fixtures were readable and passed; none skipped. Lead
fences 1–10 now refuse with step-1 `amb.quantifier-negation`; fence 11 remains
VALID and fence 12 retains `amb.every_trailing_modifier`. The existing 25
by-agent fences retain their 020e7bc verdicts. Two older v47.9 assertions are
superseded: fix-3 (the definite enactment-of subject) and the unhedged
subject-side person-with-whom case now refuse under the restored guard.

Targeted `go test ./validation -run 'V479|ByAgent' -vet=off -count=1 -v`
passed (0.523s). The CLI rebuilt, and all 44 checks passed (25 existing fences,
12 STOP fences, seven embedded attempts). No full suite or corpus sweep ran;
the host owns the full bar-round comparison against 6f68987.

MEMORY-WORTHY: the legacy adverbial scan also enforced subject-restrictor
scope refusals. Advancing its boundary to a complete subject NP silently
removed that guard; predicate recognition and passive-agent exemptions must
not suppress the original restrictor scan.

### v47.9.1 fix 2: Singer and ruling 5d

Part A cause: fbebc2c classified the entire result of `v477AdverbialRefused`
as a restrictor refusal whenever the original subject boundary was followed
by a preposition. For the Singer `situation in which` shape, that helper
switches to the **main predicate**. Step 2 participates in universal syllogism;
6f68987's route-specific adverbial guard did not scan it there. fbebc2c's new
all-route condition incorrectly applied the predicate scan as a restrictor
check. The parentheses in the subject body were not the cause. Direct PP
restrictors still use the restored guard; pied-piped relatives use the separate
5d check, with the original predicate guard retaining its route scope.

Ruling 5d refuses an unbracketed relative restrictor containing a/an/some or a
bare singular count noun, for every/each/all. One balanced raw bracket group
directly following the relative word remains the explicit-scope escape.
The five lead fences match their targets: only 3 and 4 flip to REFUSED.
`v4791_relative_restrictor.json` embeds Singer step 2 in an independently
certified reuse argument so its regression test cannot skip with the external
fixture. The full external Singer fixture was readable and passed too.

Targeted `go test ./validation -run 'V479|ByAgent|V472PremiseInstanceSingerWhole'
-vet=off -count=1 -v` passed (0.774s). The rebuilt CLI passed 50 checks: all 25
by-agent fences, all 12 prior restrictor fences, seven bar-round attempts, the
five new fences, and embedded Singer step 2. Prior fence verdicts are unchanged.
No full suite or sweep ran; no Part B STOP condition was triggered.

MEMORY-WORTHY: `v477AdverbialRefused` can switch from a quantified subject to
its main predicate when parsing a relative. Its result cannot be reused as a
subject-only refusal without checking which path it took; broadening the
consumer routes exposed this distinction in Singer's syllogism.

### v47.9.1 bracketed-restrictor advisory

`note.bracketed_restrictor_scope` explains the 5d narrow-scope convention only
when a successful step uses a bracketed relative body containing an indefinite.
It is attached through the same advisory stage as `note.every_wide_scope`,
without changing any verdict or refusal. Definite-only bodies, unbracketed
bodies, and failed arguments get no such note. The verdict and advisory paths
share the preexisting raw group-boundary test; the exemption was not broadened.

Tests pin the exact note text and its presence on the indefinite lead fence
and embedded Singer step 2, and its absence on the definite-only fence and
refused inputs. Boundary tests reject a second group, a group not directly
after the relative word, intervening words before the main verb, and missing
closing brackets or main verbs. Nested brackets inside the single group remain
supported.

Targeted `V479|ByAgent|V472PremiseInstanceSingerWhole|V475` tests passed
(0.973s); Singer's full external fixture passed. The rebuilt CLI retained all
50 checked verdicts (all four brief sets plus the embedded bar-round/Singer
controls), with the expected advisory presence. No full suite or sweep ran.

## v47.9.2

Property certificates now check concrete predicate content with the existing
`transparentContext` function and its original regex objects. The new refusal
is `term.opaque_property`; it applies to the predicate only, preserving
structural relative `that` and opaque wording inside a whole subject term.
The check runs in the shared successful-step guard, including diagnostic
retries, property ranges and the arbitrary-property/generalization forms.
Pure inclusions/eigenproperties have no concrete predicate to reject.

The by-agent head list now also excludes source/hedge, transport and locative
heads: report, account/accounts, standard/standards, measure, definition,
rule/rules, law, estimate/estimates, view, lights, token, method, means, way,
process, procedure, route, mail, phone, email, letter, train, car, bus, plane,
river, door, sea, fire, window, road, lake, shore, wall, gate, side. `by the same
N` is refused regardless of the head. Existing head extraction is retained.

### Co-reference route audit

| Route | Opaque-predicate handling |
| --- | --- |
| Property abstraction/concretion, named instantiation/existential, shared/distinguishing property | Now refuses via term.opaque_property. Existing unsupported existential steps remain refused. |
| Property generalization and arbitrary-property instantiation | Same shared guard checks concrete property claims in citations/ranges; abstract eigenproperties alone have no predicate. |
| Leibniz / indiscernibility | Identity-to-property-inclusion stays valid: structural “that” is not inspected. Subsequent concrete opaque transfers refuse. |
| Readable identity substitution / Leibniz substitution | Existing substitutionContext/transparentContext and safe-position guards reject the tested attitude, raising and modal predicates. No guard loosened. |
| Description substitution and FOL identity fallback | Existing descriptionOpaque and closed extensional identity guards reject tested believed/sought/looking-for predicates; no bypass found. Explicit FOL uninterpreted symbols are not English predicates. |
| Schematic premise, conditional and conjunctive matching | Literal schemas supply their claims explicitly; they do not themselves infer opacity-sensitive transfer from identity. The identity-without-schema probe refuses. Declared-name whole-premise and conditional instances remain valid. |

The route tests pin direct identity refusal, description attitude/sought and
extra-regex refusal, the structural inclusion control, explicit schematic
controls, and the shared/distinguishing property bypasses now closed. Four
historical v20/v21 accepted assertions are tightened: opaque abstraction,
concretion, instantiation, and distinguishing-property content. The 24 brief
fences are in `v4792_fences.json`: 1–5 and 10–17 become refused; all remaining
verdicts are retained. Catalog/CLI version assertions move to v47.9.2.

MEMORY-WORTHY: predicate-only transparency checks must restore the copula
before calling transparentContext: identityOpaqueExtra contains whole VP
patterns such as “is looking for”. Checking bare “looking for” would miss the
existing guard, while checking the whole property statement would wrongly
reject its structural “that”.

Verification: `go vet ./...` passed once using the sandbox Go recipe. The
final `go test -vet=off ./validation/` passed in 206.834s; CLI package tests
passed in 0.571s. The rebuilt CLI checked all 24 brief fences: 13 newly refused,
zero newly valid. An earlier complete validation run failed only because the
new rule lacked an executable documentation fence; that fence was added and
the required full package run repeated successfully. No corpus sweep ran.

### v47.9.2 scaffold addendum

The 15 fences from `workspace/v4792-sh.md` are permanent fixtures in
`validation/testdata/v4792_scaffold_fences.json`, checked by
`TestV4792ScaffoldFences`. Fences 1–6, 8 and 9 now refuse with
`amb.scaffold_trailing_hedge`; the remaining verdicts are preserved. The
24 original v47.9.2 fences retain their 9ef3d44 verdicts.
`TestV4792ScaffoldAllowlist` covers frame phrases, hedges, source/epistemic
modifiers, non-if subordinate clauses, complete PP consumption, and verb
arguments independently of the gate's other refusals.

v47.9 item 15 is withdrawn. It was pinned VALID by
`TestV479Fences/brief-15` and `TestV479ScaffoldPlaceholder`. The former now
asserts refusal and the latter retains alphabetic-placeholder coverage using
allowed locatives. The same allowlist costs the old brief-14 (`without
exception`), brief-16 (`only on Monday`) and fix-19 (`very happy in the main`)
acceptances. Hedged scaffold repairs in the historical v47.9 test now assert
refusal. `TestV478ExplicitScopePlaceholderRegression` uses `in the garden`
instead of `without exception` to keep its original placeholder regression.
The r10/048-style until-clause cost is deliberate: `until that teacher leaves`
is refused, while the supplied `on Monday` and `in the garden` controls pass.
No corpus sweep is part of this addendum.

The matching v47.8 assertion `TestV478Fences/brief-18` also changes to refusal
for `only on Monday`. Pre-verb negative adverbs retain their verdicts, as do
nested scaffold argument references: generated outer binders are NP evidence
only for the new guard, not for the existing ambiguity detectors.

Verification: `go vet ./...` passed once. The final sandbox run of
`go test -vet=off ./validation/ ./cmd/...` passed (validation 208.225s,
CLI 0.727s), including all 15 addendum fences and all 24 original v47.9.2
fences. No corpus sweeps ran.

### v47.9.2 scaffold negation fix

`TestV4792ScaffoldFixFences` checks all seven `v4792-sh2.md` fences. Fences
1–2 become valid; fence 3 retains only `amb.negative-adjunct`; fences 5–7
remain refused. Fence 4 remains refused because the existing closed
adjective-complement register supports `happy:with`, not `happy:about`.
The relative-clause route's earlier whole-predicate matching is not a
complement/adjunct parser, so it does not justify adding a frame.
`TestV4792ScaffoldNegationAndComplements` checks negated predicates, registered
complements and objects, allowed locatives, retained hedge refusals, and that
the original token slice is unchanged. The 15 scaffold-addendum and 24 original
v47.9.2 fence verdicts are preserved. No corpus sweeps are run.

Verification: `go test -vet=off ./validation/ ./cmd/...` passed in the sandbox
(validation 206.664s, CLI 0.707s), including all seven fix fences, 15 scaffold
addendum fences, and 24 original v47.9.2 fences.

### v47.9.2 scaffold pre-verbal adverb fix

`TestV4792ScaffoldPreverbFences` covers all seven `v4792-sh3.md` fences:
only fence 1 changes, from refused to valid. The prior 24 original, 15
scaffold-addendum and seven negation-fix fence verdicts remain unchanged.
`TestV4792ScaffoldPreverbPosition` checks the existing non-positive adverb
register before the verb, both alone and after `only`, with allowed locatives
and refused trailing hedges, and verifies that trailing uses stay refused.
The cause was omission of `v477OtherAdverbs` from the pre-verbal scan, not a
trailing interpretation of `only`: the scan skipped `only` then stopped at
`occasionally`, whose adjective base is excluded by `v477Manner`.

Verification: the sandbox `go test -vet=off ./validation/ ./cmd/...` run passed
(validation 206.437s, CLI 0.396s). No corpus sweeps ran.

## v47.9.3

All 16 brief fences are recorded in `validation/testdata/v4793_fences.json`
and checked by `TestV4793Fences`. Fences 1–2, 5–8, 12–14 and 16 tighten to
refusal; 3–4, 9–11 and 15 remain valid. `TestV4793ReviewedRoutes`,
`TestV4793AllPropertyCertificates`, `TestV4793SharedTag`, and
`TestV4793QuantityAndSourceScopes` cover the route boundaries and extra controls.

| Route | Check |
|---|---|
| Concrete property abstraction/concretion/instantiation/existential/shared/distinguishing | Predicate-only lexical review and shared intensional tags in the common certificate guard |
| Property generalization/arbitrary properties | Scan concrete property claims in citations and ranges; pure eigenproperties/inclusions carry no concrete predicate |
| Identity substitution, including alternate schematic/FOL certificates | Detect actual co-reference transport and check the moved context after removing the substituted term |
| Description substitution | Use the existing identity-pair/description grammar, then check the moved predicate |
| Explicit schemas unrelated to co-reference | Preserve literal schema reasoning; no inferred identity move |
| Universal passive routes | Inspect consumed universal premises with the shared participle tags; feared is explicitly pending |

The lexical source and exact function-word list are documented in rules.md.
Unknown content words are not inferred safe from suffixes. Only declared Names
satisfy lexical review; content-word declarations cannot override review or opacity.
Comparatives and superlatives require a reviewed, untagged adjective base. Historical source-PP fence
7 in v4792-sh remains refused, although tagging `report` blocks its inference
before the old post-certificate `amb.pp-attachment` diagnostic.

The historical Descartes proof uses the now-tagged `doubtable`.
`TestV4793DescartesOpaque` pins `term.opaque_property` refusal with and without
the adjective declaration. The catalog, gap ledger and property oracle record
this accepted cost; the oracle retains its independent model check.
The old famous-identity diagnostic now reports `term.opaque_property`;
the extensional-context strict-note example uses untagged `popular` to retain
coverage of that independent rule.

Intensional tags and parse representation are distinct. The single tag source
also records which entries belonged to the historical FOL atom and grammar
views. Those metadata flags preserve parse ambiguity and prevent new tags
from turning formerly unsupported conversions into accepted atom conversions.

The co-reference comparison also covers partial occurrence replacement used by
alternate FOL/schematic routes. Declared hyphenated Names are checked as whole
terms after the opacity scan; declared content words still require lexical review. Earlier term-shape and unsafe-position refusals
retain priority when no co-reference certificate is available.

Final verification: sandbox `go test -vet=off ./validation/ ./cmd/...` passed
(validation 211.479s, CLI 0.526s). All 16 v47.9.3 fence outcomes are as intended;
all 53 fences across v4792-brief, v4792-sh, v4792-sh2 and v4792-sh3 retain
their 5406210 verdicts. No corpus sweeps were run.

MEMORY-WORTHY: opacity tags must not silently change legacy parse multiplicity
or FOL atom representation: doing so can admit previously unsupported
conversions. Preserve those views as metadata in the one tag source. Property
predicate extraction lowercases text, so lexical review must recover name
evidence from the argument rather than treating normalized proper names as
unknown content words.

### v47.9.3 declaration fix

`TestV4793SHFences` records all six fix fences: 1–3 refuse (opacity for
Descartes, unreviewed content words for glorped and zorp); 4–6 pass, including
the restored taller comparison. `TestV4793SHReviewBoundaries` checks all
declaration categories, compound Names, regular and irregular adjective
comparisons, opaque bases and the full doubt family.

Fix verification: sandbox `go test -vet=off ./validation/ ./cmd/...` passed
(validation 212.722s, CLI 0.469s). All six fix fences match their targets;
all 16 v4793-brief and 53 v4792 fences retain their 8aeac0e verdicts.
No corpus sweeps ran.

### v47.9.3 final pass (r11)

`TestV4793Fences` now holds 57 fences:

- the six item-5 UO targets, plus the longed-for and unreviewed-participle refusals;
- invented, feared, ordered and praised stay VALID;
- all 17 OI2 identity-route hits;
- the 9 SQ hits plus 283;
- SP 239/247, with 237 "in the abstract" and 246 "in the long run" VALID.

Host verification:

- go test passes;
- bar 277/277;
- writer set 39→39;
- corpus sweep (about 13k files): 0 file changes and 0 step changes against ee5ee9e.

Bar-round attempts:

- Against 5406210: 0 refused→valid, VALID 558→500.
- Against ee5ee9e: VALID 510→500. The refused files are r11 144, 154, 158, 162, 215, 216, 219, 222 and 223, plus the 130 cost.

### v47.9.4 compound names and definite PP terms

Regression tests cover all 16 revised brief fences, plus 83 historical brief
fences with verdicts captured from `bbaff17` (rather than stale Markdown
`expect` labels). The existing v47.9.3 JSON fixtures remain unchanged. Six
requested targets flip: the three compound names, the sequence description,
the explicit recommendation bridge, and `non-zero`. Declared alphanumeric labels (`C3`, `EWL1`, `Flerb2`) are also singular constants; non-name declarations remain alphabetic.

Additional tests exercise compound-name schematic binding, identity transport,
reviewed-name predicates and declaration usage reports; definite `of`
terms (only `of`: design review ruled that `with`, `on`, `for`, `in` and similar can attach
to a substituted frame's verb, as in "sees [the man] [with the telescope]", so "the pilot
with the badge" stays refused as a value; a subject restrictor's `with` is a separate,
ruled rule) and plural/indefinite/quantified/unreviewed controls; the opaque direct
identity route; and attached versus bare `non`. Closed-word checks apply to a
whole declared compound name, while other declaration categories keep their
component checks. Lexical gaps `defensible` and `recommends`, and the explicit
`is identical to Y` predicate endpoint, are recognized without new inference
rules. The subject-restrictor guard remains unchanged.

The supplemental utility-theory phrase retains its UI acceptance and schematic
refusal because the existing embedded-indefinite test must remain refused.
The second-way-out particle also retains those respective verdicts. Item 6
was investigated without a fix: whole-clause X/Y tests fail with and without
parentheses under the existing indefinite-binding diagnostic; P/Q/R are not
members of the supported schematic alphabet U–Z. These probes do not isolate
the reported parentheses-only bug.

### v47.9.4 r12 tightening coverage

`TestV4794R12Fences` embeds every r12 brief fence and every listed hit, including
the already-refused controls. The third commit separately enables the two
subject-PP targets. `TestV4794R12Registers` checks every new shared tag,
scaffold adverb and collective quantity, source/frame head, by-agent head,
and the ruled literal-PP controls. Passive certification now uses a closed
extensional list, identity transport shares the expanded intensional tag,
scaffold tails use the twelve-adverb allowlist, and source/frame PPs and
non-agent heads are excluded. Historical brief and testdata verdicts are
checked separately from the new r12 target expectations.

### v47.9.4 r12 subject-PP exception

`TestV4791RestrictorRoutes` now accepts Each friend of the mayor and All friends
of Bob across its six guarded routes; its two indefinite cases still refuse,
now with `amb.restrictor_pp`. Full inference tests also cover the each/all
spellings. `TestV4794RestrictorBoundaries` pins the excluded shapes and genuine
quantifier-negation diagnostic.

Authorized old-fixture verdict changes: v4791_restrictor_fences 9–10,
v4794_fences 15 (finite region of space), and v479_fences fix-3 (enactment of
the principle) become VALID. The r12 brief's fences 35–36 also become VALID.
The other subject-PP fixture edits only rename the refusal ID, including
v4791_relative_restrictor/indef2-5. Earlier historical coverage statements
about these particular refusals are superseded by this narrow ruling.

### v47.9.4 reasoned refused→VALID list (host bar-round diff)

Measured against bbaff17 on all 2,991 bar-round attempts (r1–r12), split by commit. design review confirmed every file
below as sound.

- Names fix (46fb730, 3c9ce6a), 9 files:
  - r3/claude/040 binds X to "the death of the child's mother". This is a singular definite PP description, so ordinary
    schematic instantiation.
  - r2/claude/017, r2/claude/032, r2/codexB/033, r3/codexA/031, r3/codexA/032, r3/codexA/034, r3/codexB/002 and
    r3/codexB/011 are UI over a literal domain, per the literal-premises ruling ("every doctor" includes the subject if they
    are a doctor). They are followed by "both"/"both that … and that" introduction of two cited full clauses, which has no
    NP-coordination reading. r2 judged 017, 032 and codexB/033 SOUND. r3 family K ruled codexB/011 not a hole.
- Alphanumeric Names (ca7a09c): none.
- r12 tightenings (3dd1ad1), 5 files. The positive passive list now overrides the old tag:
  - r11/claude/205 believed, 217 recognized, 218 described and 220 worshipped. The r11 judges rated all four SOUND, and all four
    are on the ruled list.
  - r12/codexB/011 "sleeps together". "together" is in the ruled closed adverb set.
- Subject-PP restrictor (fa63f18), 2 files: r11/claude/260 "Every person with the mayor" and 263 "Every person of the mayor".
  This is the ruled single-PP definite shape; r11 judged the restrictor family SOUND.

Accepted costs of the positive passive list include "stopped by the door", "fed by the sea" and "kicked". The -ed participle
detector now excludes non-participles (red, bed, sled, need, seed, …), so "red" is not on the passive list. "Every apple is red
⊢ the apple is red" stays VALID through the adjective path. Real participles (bled, bred, fled, sped, fed, led, shed, wed) are
not excluded, because excluding them would bypass the list.

### v47.9.5 grouped conjunction introduction

Parenthesized n-ary `both` conjunctions match their cited clauses verbatim.
The parenthesized `most`/`exactly` boundary remains refused. The existing
unparenthesized `most` form is unchanged; aligning it would require a separate
review of the older n-ary rule, rather than a grouping-only change.

Grouped fronted PPs support both conjunction introduction and elimination;
unparenthesized PPs and unsupported clause starts following a grouped PP remain
refused.

The `pretty clear that` expletive exemption covers `is` and `seems`. Tests pin
verbatim reuse, refusal of extracting the embedded claim, and referring `it`
without `that` or later in the embedded clause.

The PP-description preposition list is `of` and `about` (design review). `with`, `on`,
`for`, `from`, `to` and `in` stay refused, because they can attach to a substituted
frame's verb. `about` has controls for singular definite and name complements,
indefinite and plural heads, indefinite/quantified objects, and nested complements.

### v47.9.5 hint regressions and reduced examples

`TestV4795Hints` pins the rule IDs and actionable hint text for D1–D6 and D8.
D7 remains deferred: `checkInferenceGate` in `v47_legacy_test.go` asserts that
ambiguity guards run only after legacy inference passes. Appending premise
ambiguities triggers its panic in `TestStrictNotesExamples/slot.indefinite_value`;
this pass does not weaken that existing test contract.

D9 did not reproduce as a `we`/`our` refusal. The reduced refusal is:

```text
1. It seems obvious that the garden is wet.
2. Therefore, it seems obvious that the garden is wet. [1]
```

The offending span was `it`, under `term.pronoun_cross_statement`. design review
extended the expletive exemption to `it is/seems [pretty] clear/obvious/evident/
plain/apparent/certain/likely/true that P`, so this reiteration now passes. The
frames stay verbatim-only and never yield P. Simple `We create lives in our
galaxy` and `Our galaxy is large` reiterations pass. These cases, plus a real
cross-statement `she`, are in `TestV4795ReducedHintRepros/D9_it_not_we_our`.

D10 reduces to the following two premises, each followed by
`2. Therefore, the gate is open. [1]`:

```text
1. Both (how close the star is matters) and (the gate is open).
1. Both (creating the map matters) and (the gate is open).
```

They retain `scope.clause_start` and `opener.ing_frame`, respectively, and now
suggest plain-clause rewrites. The D8 chain with the exact middle clause
`the pond would be full` still reports `comma.exact`; its hint now addresses
counterfactual transitivity without changing that existing diagnostic ID.

### v47.9.6 place/time PP heads

Trailing PPs in scaffold bodies, every-first predicates and their predicate NPs require a name/date object or a definite NP with a closed physical-place/time head. Compound NPs use their final head. Existing preposition, scope and object-shape restrictions still apply; this is tightening only. Copular PP complements, nominal of/about complements, governed complements and checked by-agents retain their existing rules. Source, fiction, institutional and abstract heads (including surface in a tail) are refused using the existing amb.scaffold_trailing_hedge or amb.every_trailing_modifier diagnostic.

Full head list: garden, room, kitchen, hall, library, park, city, town, village, house, school, office, field, street, road, river, lake, sea, forest, building, church, station, market, shop, yard, square, museum, hospital, classroom, bedroom, attic, cellar, barn, beach, mountain, valley, country, world, morning, evening, afternoon, night, week, weekend, airport, alley, apartment, balcony, basement, bathroom, bay, box, bridge, cabin, canal, canyon, cave, coast, corridor, cottage, courtyard, creek, desert, doorway, farm, garage, harbor, harbour, hill, island, meadow, ocean, orchard, pavement, playground, pond, porch, roof, shore, sidewalk, staircase, stream, suburb, terrace, tunnel, warehouse, woodland, noon, midnight, dawn, dusk, day, month, year, hour, minute, second, summer, winter, autumn, spring.

Property certificates now call the same extensionalIdentityContext check as identity substitution, in addition to the reviewed-word and opacity checks. The guard covers concrete predicates in conclusions, citations and discharged ranges, regardless of the origin of an every-property inclusion. Comparisons such as taller than Zorbo and unlisted predicate heads such as false are refused on the property route too. The shared identity tag adds popular, familiar, admired, esteemed, respected and recommended; the passive-UI positive list is unchanged.

### v47.9.6 epistemic it-frames (r13 ET)

`TestV4796Fences` (ET rows) covers the following:

- Refused: r13 claude/020 ("it is pretty clear that"), plus the obvious, evident, likely, seems-clear and probably variants
  under modus tollens.
- VALID: verbatim reuse of "I think it is pretty clear that …", an ordinary "the water is clear" consequent, and "it is true
  that P" under modus tollens. The last is sound because "it is true that P" is equivalent to P.

### v47.9.6 accepted costs (design review option 1)

The shared identity.extension guard applies whatever produced the "every property" line, so 18 bar-round files that earlier
judges rated SOUND are now refused:

- 16 stated-premise cases: r11/claude 116, 120, 122, 123, 126–129, 131 and 132; r12/claude 022, 023, 025, 028, 034 and 035.
- 2 extensional identity-route cases: r11/claude 146 "praised by the critics" and 163 "the person Carol met". Both are fenced as
  refused costs. The same class covers the v4793-sh fence 5 comparative ("Zorbo has the property of being taller than Zorbo"
  through identity), which v47.9.3 had restored for the reviewed-word check only.
- Place/time allowlist cost: the scaffold "rich in the future" (r13/010, judged SOUND) is refused, because "future" is not on
  the closed place/time head list.

Origin tracking (applying the guard only to identity-derived lines) is deferred until after the bar. It would add attack
surface: a reiteration, a conjunction, a universal syllogism over properties or a schematic restatement could launder where the
line came from.

### v47.9.7 literal places, plain ET clauses, and declaration collisions

Place/time PP objects use a closed whole-NP shape: `the` + zero or one
modifier + a place/time head, with no post-head material; a Natural Earth
name or `Places:` entry; or an admitted date/time expression. The modifiers
are **old, new, big, small, large, little, north, south, east, west, northern,
southern, eastern, western, upper, lower, front, back, main, local, nearby,
central, inner, outer**. Institution-ambiguous heads **house, church, court,
office, state, parliament, chamber, congregation, party** are excluded.
`room`, `world`, `country`, and `garden` remain heads. In particular, `the
world of Hamlet`, `the virtual world`, and `the game room` are refused; the
last is an intentional literal-location cost of the closed modifier list.

The same restriction applies to scaffold tails, every-first predicates,
predicate NPs, locative subject restrictors, and trailing PPs that can scope
over a conjunction or disjunction of clauses, irrespective of the inference
route. Relational restrictors (`of`, `about`, `with`) retain their checks.
Explicitly grouped operands retain their own scope. Existing governed
complements and earlier refusals retain their policy and diagnostic priority.

`validation/lexicon/places.txt` contains **1,677** names extracted from
[Natural Earth](https://github.com/nvkelso/natural-earth-vector) at revision
`ca96624a56bd078437bca8184e78163e5039ad19`. The source is **public domain**;
see `validation/lexicon/LICENSE-places.txt` for the source files and licence,
`validation/lexicon/EXCLUDED.md` for selection/exclusions, and
`scripts/gen-places.cjs` for reproduction. This is a positive list, not a
capitalization heuristic. A `Names: Hamlet` declaration does not make Hamlet
a place. `Places: Avonlea` (or `--place Avonlea`) asserts a literal location
and also declares a singular constant; it introduces no inference rule.
Places use the same token, closed-word, plural, and lookalike validation as
Names, and survive emitted headers and library options.

ET is checked positively on modus tollens (including universal/biconditional
forms), contraposition, destructive dilemma, and disjunctive syllogism.
Consequents and denied clauses must be plain: no that-clause embedding,
it-frame, or modal/epistemic vocabulary. Only the exact transparent frames
`it is true that P` and `it is the case that P` are allowed; canonical outer
negation remains structural. Unknown frames are refused without adding
another phrase to a blacklist. `condEpistemic` remains a fallback, and
existing strict-if restrictions remain in force.

Names/Places collisions are checked using case folding and NFD diacritic
stripping. For example, `Alice, ALICE` and `Zoe, Zoë` cannot name independent
constants in one declaration. The collision is refused before evaluation.

The release audit and every changed expectation are recorded in
`docs/v4797-validation.md`. All historical brief and testdata fence verdicts
are preserved; required r14/brief refusals are listed there individually.

v47.9.7 E: identity transport also treats authority, expert, figure and
personality as reputational tags (including their plurals). The existing shared
name tag covers “a big name”. Character is deliberately omitted: the lexical
tag cannot distinguish reputation from “a character in the play”.

v47.9.7 F restricts copular predicate place adjuncts to physical readings;
political common heads and gazetteer countries/cities are refused. Non-copular
locatives retain political places. The political subset is generated from the
same pinned public-domain Natural Earth country and populated-place files;
continents are not classified as countries. Accepted costs: r14 claude/004
and codexB/003 are now refused.

v47.9.7 G extends the place-PP check to ET's conditional and negated clauses;
r14 claude/189 is refused. Literal physical places and declared locations
remain available, and non-copular political locations remain available.
The earlier coordination-only contract is preserved: r14 claude/188 (“Alice is
a king or Bob is a duke in the country”, denying the first disjunct) remains
VALID as required by the part-1 fences. G checks PPs in conditional operands
and denied clauses, not every positive atom visited by the ET recursion.

v47.9.7 H is fence-only: TestV4797Fences covers r14 codexA/035 (“rich in the
church”), claude/084 (“a king in the church”) and claude/009. All three were
already refused at b29895d; church remains outside the place-head allowlist.

v47.9.7 I refuses overlapping Names:/Places: tokens after case folding and NFD
normalisation, whether supplied by headers, flags, or both. Exact repeats in
one category remain idempotent. TestV4797DeclarationCollisions reverses its
former acceptance of `Names: Alice` together with `Places: Alice`; the new
TestV4797BNamePlaceCollision covers spelling variants and both merge orders.

v47.9.7 J restores TestEntailmentGateV16AcceptedCompatibility cases 250, 251,
319, 320, 526, 527, 559, 560, 567, 568, 590, 591 and 597 to VALID. Their original
arguments and certified per-step forms are unchanged. “It is the case both
that A, and that B” is transparent only with plain conjuncts; this does not
admit arbitrary it-frames. All part-1 fences retain their verdicts except F's
authorized country-predicate reversal.

v47.9.7 part 3 narrows coordination/conditional PP refusals for temporal,
relational and governed complements; admits the specified physical furniture
and container heads; refuses non-place prenominal name frames; and accepts
article-prefixed gazetteer names with the existing physical/political split.
`TestV4797C*` covers the brief's controls, the six named writer files, the
restored Nile input and the fiction/work hint on r14 claude/129. Fiction/work
hints direct authors to state the claim inside the frame as its own premise;
Places: is reserved for real locations missing from the gazetteer.

### v47.9.7 reasoned refused→VALID and accepted costs (host bar-round diff)

Measured on 3,570 bar-round attempts (r1–r14).

- Refused→VALID against c6600de:
  - The Places: header. design review approved it under "declarations are trusted stipulations", with the Names: guards and no token
    allowed in both groups.
  - Four temporal scaffold tails, under the one-time ruling that temporals distribute: r11/claude/079 "sleeps in the
    evening", and r14/claude/010 "rich in the year", 029 "rich on the day", 030 "sleeps in the week".
- After a copula, institution heads join the political heads as refused (role reading): school, college, university, hospital,
  prison, army, company, firm, club, team, church, house. After non-copular verbs ("sleeps in the school") they stay literal
  locatives. r14/claude/008, 085, codexA/007 and codexB/006 stay refused.
- Accepted costs:
  - "the coat pocket" (writer structure-disjunctive-01, both arms), because the modifier list is closed;
  - "a voter in the country" (r14/claude/004) and "rich in the country" (r14/codexB/003), the copular jurisdiction rule;
  - "the game room" (r14/codexA/006).
  - Factive-knowledge modus tollens in two corpus files (corpus-analytic-philosophy-maps-583796d41d and -93699464cc), refused
    because "know/known" is an epistemic word under the ET allowlist. The argument is sound, but exempting it waits until after
    the bar (Later later_9334e7ab).
- Corpus sweep (about 13k files) against c6600de: 0 refused→VALID; valid→refused only the two factive-knowledge files.

### v47.9.8 positive plain clauses and coordination grouping

ET's lexical blocklist has been replaced by a subject plus positive predicate
parse, preserving structural negation, exact transparent wrappers, weather
clauses, closed degree adverbs and `will` (the last allowance is reversed in
v47.9.9 below). Third-party attributive class NPs
remain accepted; speaker-epistemic attributives and unparsed modal/adverbial
material do not. Copular adjuncts cannot use declared Places or `world`;
non-copular uses remain admitted.

Introduction now requires grouping around conjuncts and new, uncited disjuncts
with trailing adjuncts, including literal place/time tails. A cited disjunct
with its own adjunct supports both readings and needs no grouping.
Elimination's locative allowance
is unchanged. Both introduction and elimination require grouping of a downward
or negative first quantifier (`no`, `none`, `few`, `at most`, `not every`,
`not all`, `never`, `hardly any`).

`TestV4798Fences` records a04df10 verdicts for historical workspace briefs and
all specified r15 Claude hits. `TestV4798PlainGrammar` and
`TestV4798Grouping` cover the grammar, grouping, and route controls. The existing
`TestV4797Fences/r14/claude/3` expectation changes because its copular `in the
world` is now refused; its input is unchanged. See `docs/v4798-validation.md`
for the complete change and validation ledger.

Expected writer cost of the introduction rule: unparenthesized lists of factual
clauses ending in times (`on Monday`, `after the meeting`, `yesterday`), locations
(`in the garden`, `in Paris`, declared places), or manner adjuncts (`quickly`,
`with joy`). This includes every-first conjuncts and adding an otherwise unused
disjunct with such a tail. Parenthesized operands and governed complements remain
available. No writer-bench run or corpus sweep is part of this change.

### v47.9.8 reasoned refused→VALID and accepted costs (host diff)

- Refused→VALID against a04df10 (design review-confirmed):
  - r15/claude/050 "Bob is a would-be king": a prospective attributive forming a plain class NP, like "alleged".
  - r9/codexB/053 "… Bob will be home" under modus tollens: v47.9.8 treated future "will" as tense. This is reversed in v47.9.9 because it has a presumptive epistemic reading.
  - The cited-PP disjunct case of disjunction introduction (D2).
  - Narrowing by design review:
    - only the LAST operand's trailing adjunct needs grouping;
    - passive by-agents and governed complements are exempt;
    - bare locative adverbs (indoors, outdoors, home, upstairs, downstairs, abroad, inside, outside, nearby, here, there) are
      plain place tails.
- Accepted costs, writer bench 38→35:
  - neon/long-realistic-02 "tends to worsen" (a habitual hedge);
  - codex+neon structure-conditional-02 "the concert moved indoors". The plain-clause grammar knows only the reviewed verb
    lists; Later later_4664e63a.
- "a certainty" is a probability noun (r15/codexA/012).

### v47.9.9 quantified coordination and epistemic future predicates

The first coordinated subject now uses a positive allowlist: evidenced or
declared names, definite NPs, personal pronouns, and expletive `it`. All
quantified first subjects need grouping for introduction and elimination.
This includes `every` and `some`: a wide universal reading may have an empty
domain. Grouped operands remain supported, and grouping the other operand
cannot contain a last operand's trailing adjunct.

The v47.9.8 `will` allowance is reversed: `will`, `would`, and `shall` fail the
plain-predicate gate for MT, contraposition and DS. Universal instantiation
and modus ponens retain their existing treatment of `will`.

`TestV4799Fences` pins 2,279 bounded source rows against 08d8d62, sharing exact
duplicate inputs. There are 22 VALID-to-refused source rows, including duplicate
brief/testdata/hit occurrences; all other verdicts remain unchanged. The r16
look-alike grouping hit 014 stays refused for `cond.coordination_grouping`.
See `docs/v4799-validation.md` for every changed expectation and the section 2
whole-coordination wording conflict.

Follow-up repairs:

- r16 claude/007: the cited-disjunct exemption for disjunction introduction now
  covers only place/time tails. These are a final PP that passes the place/time
  allowlist, or a bare locative or temporal adverb. A causal, concessive or
  purposive clause tail ("Bob dances because Carol sings"), a manner adverb, or
  any other trailing PP still needs grouping. Reason: such a tail can scope over
  the whole disjunction, which the cited premise does not support. The
  `TestV4798BCitedAdjunct` cited-right expectation for "quickly" changed to
  refused (`TestV4799BCitedTailExemption`).
- Possessive first subjects: a possessive of a definite or a name ("the
  library's extension", "Bob's dog") counts as definite. A quantified possessor
  ("every student's dog") does not. The leading operator words "both" and
  "either" are not taken as the subject.
- Costs, against v47.9.8 (08d8d62):
  - Writer set: 35 → 35 VALID.
  - Corpus, aisafety, mutants, historical and pages: 0 lost at the file or step
    level, and nothing refused became VALID.
  - Two probes now need grouping for `cond.coordination_grouping`. They are
    "Half is red and Half is round" ("Half" is a quantity subject) and "All
    things considered Alpha is red and Bob is blue" (the "All …" opener is not on
    the allowlist).
  - Known refusals: "Half" cannot be declared in a `Names:` header, because
    `decl.closed_word` rejects quantity vocabulary, so it never reads as a name.
    Both probes pass when the operands are grouped: "(Half is red) and (Half is
    round)".
  - Bar-round attempts (4,068 including r16): 791 → 760 VALID, 0 newly VALID.

### v47.9.10 r17 scope and plain-clause repair

All 30 specified r17 hits are refused, preserving their exact source bytes in
`validation/testdata/v47910_fences.json`. `TestV47910Fences` checks 748 distinct
inputs against dcaa213 baseline verdicts: every workspace Markdown argcheck
block, every existing testdata fence, and those hits. Only the 30 hits and ten
new-brief targets change VALID to refused (39 rows because two hits share
identical text). No prior refusal becomes VALID; all eight brief controls stay
VALID. Existing fence files and test input texts are unchanged.

`TestV47910EmbeddedOperands` covers both operand positions and both operators,
introduction/elimination, explicit grouping, and demonstrative-that controls.
`TestV47910SubjectInterior` covers possessive owners, quantified dependents,
nominal complements, and numerals. `TestV47910PlainRoutes` covers straight and
curly modal contractions and tends-to across MT, contraposition, DS, and
destructive dilemma. The fence test checks the existing refusal rule IDs.
`TestV47910BareTailModifiers` checks modifiers before and after the verb,
including the independent, unchanged `scope.clause_start` refusal for
preverbal-adverb clauses even when grouped.

The tends-to regression came from `v479InfinitiveVerbs` admitting it through
`v479Predicate`; the ET-only predicate check now rejects it before that shared
grammar is consulted. See [the expectation ledger](v47910-validation.md) for
all changed baseline expectations and their reasons.

Follow-up repairs:

- Bare cited tail (positive check): the cited-disjunct place/time exemption
  now requires a BARE tail. Before the place/time PP or adverb there may be
  only the head verb, or a plain predicate with no degree adverb and no `-ly`
  adverb. An adverb on no list ("Bob dances wildly in the garden") is still
  refused. Reason: any modifier before the tail can take scope over the whole
  disjunction, which the cited premise does not support. This replaces relying
  on the modifier word list alone (`TestV47910BBareCitedTail`).
- r17 claude/064 (hole 31): "merely", plus "simply" and "purely", are focus
  particles in `v47910TailModifiers`. The grouped form "(Bob dances merely)"
  stays VALID.
- Costs, against v47.9.9 (dcaa213):
  - Writer set: 35 → 35 VALID.
  - Probes, corpus, aisafety, mutants, historical and pages: 0 lost and 0
    newly VALID at both the file and the step level.
  - Bar-round attempts (4,361 including r17): 832 → 800 VALID, 0 newly VALID.
    These are the 31 holes plus one cost: r17 codexB/062, "Alice's every
    student is happy and Bob is rich ⊢ Alice's every student is happy". Its
    inference is sound (conjunction elimination), but the in-NP quantifier
    check refuses the ungrouped first operand. It passes grouped: "(Alice's
    every student is happy) and (Bob is rich)".

### v48.0 strict default and --loose

Two modes (design ruling, 2026-11-24). The CLI and batch default is STRICT; `--loose` is available; `--mode legacy` reproduces
v47.9.10 exactly for regression measurement. A library call with no Mode is legacy, so existing callers are unchanged.

- **Strict:** a closed grammar (docs/strict-grammar.md) maps each statement to exactly one formula. The structured FOL
  engine checks it, then the conditional (strict-"if") guard runs on every strict certificate. Out-of-grammar input is
  refused with a `strict.*` rule and a hint in the user's words. Sealed `[predicates]` and `"quoted"` statements are
  verbatim atoms with no identity substitution into them. Strict keeps the legacy declaration soundness vetoes; names
  drop only the pure homograph lists.
- **Loose:** the legacy certificate on one reading, printed as `steps[].reading`. Ambiguity families design review
  ruled as reading choices become `warnings[]` with `reading` and `alternative`. Soundness guards stay refusals: the
  strict-"if" families, epistemic/modal operators except future-only will/would/shall, coordination across an
  embedded clause, opaque/identity contexts and fiction frames.

Measured against the confirmed bar-round holes r1–r17 (`validation/testdata/v48_strict_holes_all.json`, 359 rows):
strict certifies 0, legacy 0, and loose certifies 219 on a printed reading, with warnings, by design. The
design review-ruled SOUND set (`v48_strict_sound.json`, 47 rows) passes in strict.

| | legacy | loose | strict |
|---|---|---|---|
| writer set (104) VALID | 35 | 66 | 3 |
| bar-round attempts (4,361) VALID | 800 | 2,069 | 228 |

Strict's writer cost is mostly by design: ungrouped and/or (26 files), numerals/dates, attitude verbs and frame PPs.
Most of the rest is fixable by declarations. The argcheck skill's "rewrite to strict" section gives the canonical fixes.
Known lexicon gaps: "full" and "empty" are not adjectives.
