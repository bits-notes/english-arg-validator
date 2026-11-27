# S4 strict grammar

`CheckStrictGate(text, EntailmentGateOptions)` certifies each statement before
checking cited inferences with structured FOL rules. Strict is the CLI default;
`--loose` and the internal legacy mode retain their separate parsers. Strict does
not call the legacy English gate. It reuses only the reviewed lexical/frame
helpers and the existing FOL rules.

The numbered-argument adapter preserves numbering, citations, conclusion markers,
Fitch depth, `Suppose`, and `Let w be arbitrary`. Statement bodies are masked
while that shared syntax parser runs, then restored verbatim. Invalid proof
structure is not repaired.

## Statement grammar

```text
S        := EXPLICIT | QUOTED | COMP | CLAUSE
COMP     := 'both (' S ') and (' S ')' | '(' S ') and (' S ')'
          | 'either (' S ') or (' S ')' | '(' S ') or (' S ')'
          | '(' S '), (' S '), and (' S ')' ...
          | '(' S '), (' S '), or (' S ')' ...
          | 'if ' P ', then ' P | P ' if and only if ' P
          | 'it is not the case that ' P | QN ' is such that ' S
P        := CLAUSE | QUOTED | '(' S ')'
CLAUSE   := TERM VP | QN VP1 | POSSESSOR "'s " NOUN VP
QN       := ('every' | 'each' | 'some' | 'no') NOUN
TERM     := NAME | SCHEMATIC | 'the ' NOUN | 'that ' NOUN
POSSESSOR := NAME | SCHEMATIC | 'the ' NOUN
NOUN     := one through four whitelisted/declared noun words
VP       := ('is' | 'was') ['not'] PREDICATE
          | FINITE_VERB CONTENT*
          | ('does' | 'did') 'not' BASE_VERB CONTENT*
          | 'is' ['not'] 'identical to' TERM
          | '[' SEALED ']'
VP1      := VP without grammatical negation or an object quantifier
```

Outside seals, whitespace collapses, case folds, and one final period is removed.
Every compound member must be grouped; there is no inferred connective
precedence. Lists need at least three members and associate left. `each`
canonicalizes to `every`. A compound used as P has its own enclosing parentheses.
`either (A) or (B)` is INCLUSIVE, the same as `(A) or (B)`: it is true when both
members are true. For exclusive "or", state it: `both ((A) or (B)) and (it is not
the case that (both (A) and (B)))`.

`every student is happy` is `∀x(student(x) → happy(x))`; `some` uses existential
conjunction; `no` universally negates the predicate. Only `is such that` introduces
an anaphoric binder: the innermost matching `that NOUN` wins. `the student` is an
individual constant, not an existence or uniqueness claim. `is the student` is
refused; use `is identical to the student` or `is a student`.

Undeclared capital X, Y, Z and W in the readable statement introduce an outermost
universal closure, ordered by first occurrence. They are available as terms in
the body. Declaring one as a name disables its schematic role. Sealed payloads
are not scanned. Canonical readable output retains the capital letters, so it
reparses with the same closure. For example, `If X is happy, then X sleeps`
combines with `Alice is happy` by UI plus MP. No legacy schematic parser runs.

Past spelling is part of the predicate symbol: `danced` differs from `dances`,
and `was/happy` differs from `is/happy`. `did not dance` negates `danced`, and
`was not happy` negates `was/happy`. Present articles retain S1's normalization:
`is a student` uses the same student predicate as a quantified restrictor.

## Vocabulary and declarations

Strict nouns and adjectives use the existing lexical allowlists. Names and
places use their existing allowlists. Headers and CLI declaration flags extend
these categories per argument. Strict bypasses legacy declaration/name homograph
vetoes, but declarations cannot introduce grammar operators or scope words.
A word declared or used in two categories is refused as `strict.ambiguous`.
Lexicon membership alone is not a use of a word in every category it could have.

Strict verbs use `lexicon.IsStrictVerb` and `lexicon.LookupStrictVerbForms`, backed
by `validation/lexicon/verbs_strict.txt`. The legacy verb table is unchanged.
`python3 scripts/gen-verb-allowlist/generate.py` regenerates the list using the
pinned, SHA-256-checked sources in `scripts/gen-noun-allowlist/sources.json`, cached
under `.cache/verb-allowlist`. The better independent corpus rank is used, with a
9,000-base cap; the current frequency-attested WordNet pool has 8,098 bases.
Rows contain base, third person, simple past and participle alternatives.
WordNet's exception file is untagged: reviewed irregular tense splits and the
existing finite-past annotations separate common past/participle spellings;
regular doubled consonants require frequency attestation. Present participles
are excluded from the finite-past column.

`Verbs: glorpify, zip:zips` declares base forms, optionally with an exceptional
third person. Regular third-person and past spelling are available for invented
verbs. All declarations remain local to the argument. Multiword names retain
complete-reading ambiguity checks. Plural-noun declarations detect unsupported
plural subjects; they do not license them.

## One-atom VPs and exclusions

A compound predicate such as `is a badge holder`, `holds a badge`, or
`is signed by the mayor` is one atom. Its entire normalized predicate
is reused; no rule extracts its component words or drops a tail. Content must
be a whitelisted or declared noun, adjective or verb, a name/place in its slot,
or an approved function word. Function words include `the a an to of in on at
with for from by into onto about as`; existing place/time prepositions remain
available in checked tails. `than` is not allowed.

TERM includes `'that ' NOUN` in object position only when bound by an enclosing
`is such that` scaffold; the innermost matching noun binder wins. This works
after a finite verb, after `does not`/`did not` plus a base verb, and after an
already allowed governed preposition. Bound objects and name objects become
FOL arguments with the same relational symbol. Unbound object anaphors remain
refused. Definite direct objects become FOL arguments only for the reviewed
verbs in `strictExtensionalVerbs`; other object spellings stay inside the unary
symbol, with no identity substitution inside those spellings.

The following are excluded inside an unsealed VP:

- Quantifiers, numerals, negation except at the grammar's designated negation
  position, coordination/conditional operators, modals and contractions.
- Attitude verbs, that/wh clauses, comparatives, focus words (`only just even
  merely simply purely also`), frequency and sentence/evidential adverbs.
- Speaker-epistemic attributives: likely, probable, apparent, certain, sure,
  evident, obvious; epistemic infinitive governors including unlikely, liable,
  apt, bound, set, due, expected, tends to, has to and ought to.
- Probability nouns: chance, odds, bet, likelihood, prospect.

`would-be`, `alleged`, and `so-called` are permitted. The only manner adverbs are
`quickly slowly quietly loudly early late well badly alone together daily weekly`.
The existing bare place/time adverbs remain allowed. `Adverbs:` and `--adverb`
extend manner vocabulary locally; declarations are checked against the embedded
`validation/v48_strict_adverb_exclusions.txt`, the S4 extensions, and academic,
discipline and institution derivations. The exclusion list applies even when a
word is otherwise a built-in manner adverb. `ARGCHECK_LOG_ADVERBS=1` logs unknown
-ly adverbs encountered by the strict parser to stderr, one word per line, once
per gate run. Sealed payloads are not inspected.

## PP checks

Every PP inside an atom must satisfy one of these conditions:

1. A reviewed governed complement (`v478GovernedPP`), or an approved infinitive
   governor with a verb complement (except the deontic and epistemic governors below).
2. The existing place/time-object checker. After a copula its stricter checker
   excludes political/institutional and jurisdiction readings. The whole object
   must pass: `in the world of Hamlet` cannot pass as the prefix `in the world`.
3. A passive by-agent satisfying the existing agent-head and NP rules.
4. Relational `of` or `about` inside a nominal phrase.

`in the garden` is accepted, including after a copula. `in the story`,
`in Hamlet`, `in the main`, `on paper`, `under the constitution`, `in the report`
and copular `in the world` are refused as `strict.frame_pp`. Possessive frame
objects remain unsupported. Hints seal the user's predicate, for example
`Alice [is happy in the story]`.

`EntailmentGateOptions.StrictPPRelaxed` (JSON `strict_pp_relaxed`, omitted when
false) disables only these PP restrictions for measurement. The hidden local
CLI flag is `--strict-pp-relaxed`; it is not accepted for remote measurement.
The vocabulary, scope, identity and adverb restrictions still apply.

## Identity and seals

v48.1 reads identity literally (pb's literal-identity ruling, 2026-11-24; see the
"v48.1: literal identity" section of rules.md). `a is identical to b` licenses
replacing a by b in any predicate the strict grammar accepts and in any term
position: reputation and attitude adjectives (famous, beloved, notorious), role
nouns (a hero, a character, an idol), passives and relational objects.
`strict.opaque_identity` no longer exists. What strict still refuses here is
grammar, not identity: an attitude or intensional word the grammar does not
accept (`Alice is sought by Carol`) is `strict.unsupported` and must be sealed,
and a sealed predicate is verbatim only. Because a seal is verbatim, identity does
not reach its subject either: `Alice [is sought by the mayor]; Alice is identical
to Bob; so Bob [is sought by the mayor]` is refused (`strict.sealed_substitution`);
state the new sealed claim as a premise. Only explicit mention is excluded from
identity, in both modes (v48.5, pb's unquoted-name rule): quotation, or `the
word/name/term/string/label/nickname Alice`. `is called Alice` uses the name.

v48.2 (design review, s2): seals are closed atoms. A seal may not contain a scaffold
anaphor for a binder outside it or an outer-bound variable: `Every student is such
that that student [likes that student]` is `strict.sealed_substitution` (verbatim
reuse would leave "that student" unbound in an instance). A `that N` anaphor with
more than one N-binder in scope (`Every student is such that some student is such
that that student admires that student`) is `strict.ambiguous`, never bound to
the innermost binder: use distinct nouns or explicit variables.

v48.3 (design review, s3): seals are fully closed. A seal also may not contain a
personal pronoun (he, him, his, she, her, it, its, they, them, their, …) or a
schematic letter (X, Y, Z, W): `Every student [likes her mother]`, `Alice [likes
him]` and `X [likes X]` are refused. `the N` inside the scope of an N-binder
(`Every student is such that that student admires the student`) is
`strict.ambiguous`: write `that N` for the bound one. A negative binder over an
unsealed indefinite in its body (`No student is such that that student reads a
book`) is `strict.negated_indefinite`; `No student is such that some book is such
that that student reads that book` and `Some book is such that no student is such
that that student reads that book` are the canonical forms. Moving negation across
a definite or possessive description (`it is not the case that (the student is a
teacher)` ⊢ `the student is not a teacher`, and the converse) is
`scope.description_negation`; only names permit it. A declared adverb (`Adverbs:`)
in the VP of a bound or schematic subject is `strict.adverb_excluded`: only the
closed manner set may end a scaffold body. (v48.3 also excluded naming positions
from identity; v48.5 removed that: only quotation and `the word/name … X` mention a
name, see rules.md.)

v48.4 (design review, s4): a seal may not contain a reflexive bound outside it
(`oneself`, `self`, `himself`, `themselves`, …). Frequency words (`daily`,
`weekly`, `rarely`, …) are not scaffold tails. An object followed by a PP
(`Alice greets the teacher in the garden`) is not a term for identity or
existential introduction. Seal contents are visible to the strict-if guards in
a consequent: `If X [has high attendance], then X [would serve more patrons]`
does not detach (`cond.counterfactual_to_material`), and a sealed consequent
containing if/unless/provided/whenever is a conditional consequent, refused for
modus ponens. Seals in the antecedent are unaffected.

v48.5 (design review, s5): the v47.8 input allowlist runs before the strict parser,
seal contents included ("her" spelled with a Cyrillic letter or a zero-width space is
`input.non_ascii_letter` / `input.disallowed_character`). Under a quantified,
bound or schematic subject a seal may not contain the binder's noun in any form
(`Every student [likes the student in question]`, `[likes this student]`). A
closed anaphor class is refused in every seal: each other, one another,
this/these/those, that + noun, in question, the former/latter, said or
aforementioned N, the same N, such N, respectively. Degree demonstratives
(`[wastes this much ink]`) are allowed. Loose now uses these seal rules too.

v48.6 (design review, l6): a sealed consequent with a conditional or suppositional
subordinator is a conditional consequent and does not detach. The class is
closed: if, unless, when, whenever, provided, providing, assuming, supposing,
presuming, in case, in the event; given / granted / granting before a clause
(not before a determiner or possessive NP); once before a name or pronoun; the
phrases as long as, so long as, as soon as, as if, as though, on condition, even
if, only if; and the conditional inversions should / were / had + subject
(`[leaves should Carol stay]`, `were Carol to stay`, `had Carol stayed`).
Temporal, causal, locative and comparative subordinators do not make a
consequent conditional: while, after, before, since, because, where, that, then
and comparative as are excluded, so `[sings while Carol dances]`, `[is past the
point where repair is economical]`, `[believes that Carol stays]`, `[is as tall
as Carol]` and `[had a long day]` detach.
`could have`/`might have` consequents are counterfactual.

v48.7 (design review, s7): scoped seal allowlists. A detached sealed consequent, and a
seal under a quantified, bound or schematic subject, may contain only reviewed
tokens (lexicon words and their regular forms, declared words, names, numerals,
function words); seals under a named subject elsewhere stay arbitrary. A
detached consequent seal with a clause-level comma, semicolon or dash, or an
absolute conditional (`[will leave, weather permitting]`, `barring delays`,
`contingent on …`) does not detach. Contracted forms (`[admires 'em]`),
`theirself`, `the individual concerned` and `respective` are bound elements.

v48.8 (pb): seal content is a trusted stipulation ("Trust the brackets"). No new
in-seal word lists; see rules.md.

`Alice [is sought by Bob]` is a unary opaque predicate. Its bracketed payload
retains case, spacing and punctuation and occupies a separate namespace.
`"Alice believes that Bob will dance"` is an opaque zero-argument proposition.
Identity cannot change a sealed predicate's subject. Quoted propositions support
propositional rules only and are refused beneath quantifiers. Seals support
verbatim UI, MP, conjunction/disjunction and the other structural rules, without
semantic inspection. Empty/nested seals and embedded quote delimiters remain
unsupported. Explicit escapes cannot add term slots to seals.

## Explicit notation, certificates and refusals

The existing explicit-variable parser runs with extended English recognition
disabled. `name{...}`, `atom{...}` and explicit binders must exactly match the
FOL renderer's normalized spelling. It is not an alternate English recognizer.

Every line certificate exposes `{line, fol, canonical}` in `details.lines`.
`details.steps` records citation, form and scope/discharge information. Strict
uses the existing FOL checker plus bounded MT, DS, categorical UI+MP, existential
introduction and universal-syllogism schemas. It does not perform semantic search.
Every premise is grammar-checked, whether cited or not.

Grammar refusals have source `strict` and a `strict.*` rule ID. Ungrouped clauses
are regrouped using the user's text where possible. Unknown words suggest a
declaration or sealing the actual predicate. A failed inference is distinct from
a grammar refusal. Identity has no refusal of its own in strict (v48.1): a failed
substitution is either a grammar refusal on one of its lines or a failed inference.

## S1 expectation changes and remaining questions

S1's copular `Bob is a student in Paris` is now `strict.frame_pp`; `Bob is happy
near Alice` is replaced with an accepted physical-head example. S1 removed the
name-object reading of `Bob dances home`; v48.1 permits a relational reading
when the object is a name, to match bound object anaphors. The old Home ambiguity test is removed; the multiword-name ambiguity
test remains. No pre-v48 tests or testdata change.

The original 193 confirmed holes remain refused by the default strict gate.
The S4 corpus results and the two unaddressed noun-compound cases are recorded below. WordNet has no tense labels; future
lexicon expansions may need further reviewed irregular annotations. Expanding
the extensional verb list, sealed escape syntax or explicit-renderer conventions
requires a separate ruling.

## S3 noun compounds

NP noun symbols may contain two through four whitelisted or declared nouns,
including hyphenated noun parts. Multiword `Nouns:` declarations are local to the
argument. A compound is one symbol: `badge holder` does not entail `holder`.
Definite subjects, quantified restrictors, anaphors, predicate nouns and objects
share this convention. Determiner boundaries enumerate complete readings;
a competing complete verb reading is `strict.ambiguous`.

Possessives of names, schematic letters and definite terms are unary atoms
about the possessor: `Leah's bicycle is hot` uses `'s bicycle is/hot(leah)`.
They support schematic closure, instantiation and grammatical negation.
Quantified possessors and anaphoric possessors remain refused. Possessed nouns
and VP content pass the same vocabulary and scope checks as ordinary clauses.
Identity substitution reaches possessive predicates like any other (v48.1 literal identity).
Copular place predicates use the existing PP checks; `at home` is additionally
accepted as the exact place phrase required by the S3 writer example.

S3 changes one prior v48 expectation: `Bob's student dances` is accepted instead
of `strict.unsupported` (moved from the refusal table to the S3 positive tests).

Copular passives use the strict lexicon's participle column (not arbitrary base
or finite verb forms). Governed complements, checked by-agents and approved
tails remain inside the atom. `was denied` is the reviewed administrative
passive exception to the attitude exclusion; active `denies`, other attitude
verbs, that-clauses and frame PPs remain excluded. Tense and negation preserve
the existing strict conventions.

Refusal hints identify the failing word and its reason, including numerals,
that-clauses and quantified possessors. Failed noun boundaries suggest a local
compound `Nouns:` declaration rather than treating its second noun as a verb.

## S4 certificate and atom restrictions

Every strict certificate passes through the existing `condCheck` guard with its
`FOL ` form name, including subproof certificates and prior certificates used
for pointwise replay. Sealed/quoted payloads are masked before this surface
check. No legacy ambiguity guard runs. Ordinary MP and MT remain available;
material-if paradoxes, antecedent strengthening, contraposition, or-to-if,
negated-conditional elimination and hypothetical syllogism are refused.

Under every/each/some/no and schematic subjects, unsealed atoms refuse collective
predicates (surround, gather, meet, disperse, outnumber, elect, lift the piano),
attitude/intensional/report verbs and their passives, negative implicatives
(fail/refuse/neglect/decline/cease + to), negative indefinite-object verbs
(lack/miss/lose/omit + a/an/some), counting phrases, and relational adjectives
(different/same/other/another/similar). The rule is `strict.quantified_atom`;
its hint names the offending word. This also covers bound subjects inside
`is such that`. Shared intensional tags supply verb families; naming/appraisal
passives such as nicknamed and recommended retain their ruled sound readings.
Years in approved temporal PPs are not counts. Ordinary indefinite objects such
as `Every student admires a teacher` remain accepted.

Deontic and epistemic governors followed by `to` are refused in all unsealed
positions: required, permitted, obliged, obligated, allowed, forbidden, supposed,
meant, entitled, expected, and the existing epistemic list. Use
`Alice [is permitted to enter the archive]`.

Identity substitution reaches every passive the strict grammar accepts
(`Alice is admired by Carol; Alice is identical to Bob; so Bob is admired by
Carol` is VALID) and every attention/reputation predicate (unknown, mysterious,
famous, notorious, anonymous): v48.1 literal identity. The legacy
`v4794ExtensionalParticiples` restriction applies only in legacy mode. UI into
an intensional passive (`Every student was sought; Alice is a student; so Alice
was sought`) stays refused: that is quantifier scope, not identity. A grammatical negative VP in a conclusion with an
indefinite/quantified object is `strict.negated_indefinite`; write
`it is not the case that (Alice chases a mouse)` for narrow scope, or
`some mouse is such that Alice does not chase that mouse` for wide scope.

Strict syntax uses the same strict declarations as the gate and header emitter.
Bob, Outside and trimmed may be declared in their positional categories. Grammar
function/scope words remain closed, and conflicting declaration categories are
refused. Legacy and loose declaration parsing is unchanged.

### S4 test expectation changes and outstanding rulings

- `TestV48StrictFitchEdges/categorical UG`: accepted → refused by
  `cond.fol_universal_generalization` (a conditional commitment is generalized).
- `TestV48StrictRefusals/every dragon is sought by Alice`: the refusal ID changes
  from `strict.unsupported` to `strict.quantified_atom`.
- `TestV48StrictS2Productions`: unsealed `is permitted to enter the archive` moves
  to the refusal table.
- `TestV48StrictS2Schematic` and `TestV48StrictS3Passives`: their positive
  permission examples now seal `is permitted to enter the archive`.

The S4 corpus refuses **356/358** confirmed holes and certifies **46/46** sound
cases. `TestV48StrictAllHoles` deliberately continues to fail for these two rows;
there are no skipped rows or ID-specific exceptions:

- `r15/codexA/attempts/028.txt`: `Every Hamlet student is a king`.
- `r15/codexB/attempts/026.txt`: `Every Hamlet ghost is a king`.

Both are noun compounds admitted by S3, with ordinary categorical instantiation.
None of S4's authorized VP, adverb, governor, identity, negation or conditional
exclusions covers a literary-name noun modifier. Refusing them requires a
separate noun-compound/frame ruling. No pre-v48 tests or testdata were changed.

The branch lacked `cmd/english-arg-validator/v48_testmain_test.go` despite the
brief and source comments referring to it. S4 restores that test-only legacy
default so the unchanged historical CLI tests exercise legacy behavior;
explicit `--strict` CLI tests and production defaults remain strict.

### v48.8.1 seal tightening

Seals remain verbatim atoms, but `seal.multi_clause` now refuses multiple
clauses in either predicate seals or statement quotes: clause punctuation,
sentence boundaries, or independent clauses without a coordinator (including
comma splices). Coordinated predicates and clauses, subordinate and relative
clauses, and that-/to-complements belong to one claim and are exempt.
Decimals and dotted abbreviations are exempt;
there is no word-count limit. `seal.noop_conjunct` refuses an introducing step
whose quoted conjunct is only eliminated away unused. State each source
claim as its own step; seal only an unparseable predicate. These checks apply
to both strict and loose; legacy retains its previous behavior.

Strict and loose accept one optional `Hedges: S1 "words"; S2 "words"` header
before step 1, alongside vocabulary declarations. It is discarded before
argument parsing and has no effect on inference, verdicts or steps. Entries
use positive step numbers and nonempty quoted words; malformed or duplicate
headers produce a header syntax error. Legacy header syntax is unchanged.
