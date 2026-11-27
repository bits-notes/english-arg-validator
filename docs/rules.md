# Inference Rule Catalog (`v47.9.10`)

`english-arg-validator` checks each conclusion step against the 122 inference forms in gate catalog `v47.9.10` (`english-arg-validator --forms`). Clauses are matched verbatim after normalizing case, whitespace, contractions (including `it's (not) the case that` for `it is (not) the case that`), and edge punctuation; synonyms, paraphrases, and unstated domain assumptions are rejected.

The checker certifies the catalog’s controlled-English fragment. Ordinary English conditionals are not material implications; v47.1 deliberately refuses material-only transformations. Factual propositional and extensional quantifier rules remain available. Bounded model tests check the classical fragment; they do not establish completeness or validate an unrestricted ordinary-if semantics.

Every `argcheck-accept`, `argcheck-reject`, and `argcheck-refused` fenced block in this document is executed by `validation/docs_rules_test.go`.

## Writing examples

Executable fences use these exact info strings (replace the uppercase fields):

- `argcheck-accept FORM`: syntax and the gate must pass, and a certified step
  must actually use `FORM`.
- `argcheck-reject FORM`: syntax or the gate must reject the argument. This is a
  negative example, not a claim that a particular refusal rule fires.
- `argcheck-refused RULE | HINT | FORM`: the gate must refuse the argument with
  a structured `StepRefusal.Rule` (or an entry in its `AlsoRefuses`) equal to
  `RULE`. The diagnostic message must also contain `HINT`, ignoring case.

`FORM` is mandatory for all three kinds and must exactly match a name returned
by `EntailmentGateForms()` (`argcheck --forms`). `RULE` must be a real rule ID
from the live catalogs or emission sites, not an abbreviation of a diagnostic.
Use the literal separator ` | ` and a nonempty, single-line hint substring.
For a refused or rejected example, the form labels the intended inference;
only an accept fence asserts a certified form. Keep examples small and use
admitted names/nouns; include declarations when required.

Every catalog form needs an accept **or** refused fence, plus a reject fence,
in this document. Every refusal rule needs a refused fence here. The test reads
`strictNotes`, the ambiguity family catalog consumed by `v47_ambiguity.go`, and
production declaration, conditional, and other refusal emission sites. Explicit
exceptions for internal, masked, or pre-step rules, with individual reasons,
live in [docs_rules_catalog_test.go](../validation/docs_rules_catalog_test.go).
A newly added rule without an example or a reasoned exception fails the check.

Run the check from the repository root:

```sh
go test -vet=off ./validation/ -run 'TestDocsRules' -count=1
```

After changing a detector, show and update stale refused-fence rule IDs with:

```sh
go test -vet=off ./validation/ -run '^TestDocsRulesExamples$' -count=1 -v -update-docs-examples
```

This rewrites only `RULE`, preserving the body, hint, and form. An example now
accepted, an unstructured rejection, a stale hint, or a coverage gap is reported
as a failure for manual review; regeneration never silently changes a refused
fence to an accept fence. Review the diff and the surrounding explanation, then
rerun the check. Both commands also check any executable fences in
[coverage.md](coverage.md); that document currently has none, and its ordinary
text fences are explanatory rather than verdict assertions.

## Numbered format

Premises have the form `1. Statement.`. Derived steps end with a period and
terminal citations: `3. Statement. [1,2]`. An optional leading `Therefore`,
`So`, `Thus`, or `Hence` is case-insensitive and may have a comma. A marker
without valid terminal citations is a syntax error. Markers match whole words;
ordinary words beginning with the same letters are unaffected. Degree phrases
such as `So many` without a comma remain statement content.

Only terminal citations identify a derived step. Inline references such as
`If [1,2], then P.` and `P if [1].` remain bridge premises. Re-rendered derived
steps use canonical `Therefore,`.

```argcheck-accept modus ponens
1. If rain falls, then the ground is wet.
2. Rain falls.
3. So, the ground is wet. [1,2]
```

```argcheck-accept modus ponens
1. If rain falls, then the ground is wet.
2. Rain falls.
3. The ground is wet. [1,2]
```

```argcheck-reject modus ponens
1. If it rains, then the ground is wet.
2. It rains.
3. So, the ground is wet.
```

## Step references

A premise may name earlier steps by number in one place only: a bridge premise whose whole antecedent, whole consequent, or both are step references.

- Syntax: `If [1], then C.`, `If [1] and [2], then C.`, `If [1], and [2], then C.` or `If [1,2], then C.` for the antecedent; `If A, then [1].` or `If A, then [1,2].` for the consequent; `If [1], then [2].` for both. A comma before `then` or `and` is optional.
- Expansion: each reference becomes `it is the case that <the step's text>`, copied verbatim, and several references are joined by `, and`, on either side of the conditional. So `If [1,2], then C.` is checked as `If it is the case that S1, and it is the case that S2, then C.`, and the step that uses it must still cite steps 1 and 2.
- What can be referenced: any earlier step at depth 0 or in a still-open enclosing subproof, including intermediate conclusions and discharged conditionals. A step inside a closed subproof cannot be referenced, and neither can a later step.
- Where references are rejected (syntax error "inline bracket references outside an explicit bridge premise"): under negation (`It is not the case that [1].`), in a disjunction (`Either [1] or [2].`), and mixed with other text on the same side (`If [1] and the sky is grey, then C.`, `If A, then [1] and the sky is grey.`). A bridge is a premise, so it cannot appear inside a subproof.
- Parenthesized numbers such as `(1)` are ordinary text. When a failing step uses one that names an earlier step, the failure message adds a hint: `to refer to step 1, write [1]`.
- The bridge caveat: a bridge premise asserts that the referenced steps yield C. The gate checks that the step follows from the bridge. It does not check that the bridge itself is true, so an ad hoc bridge carries the step's weight.

```argcheck-accept modus ponens
1. The street is wet.
2. If [1], then rain fell.
3. Therefore, rain fell. [1,2]
```

```argcheck-accept conjunctive modus ponens
1. The street is wet.
2. The sky is grey.
3. If [1,2], then rain fell.
4. Therefore, rain fell. [1,2,3]
```

A consequent reference lets the bridge feed modus tollens:

```argcheck-accept modus tollens
1. The street is wet.
2. If rain fell, then [1].
3. It is not the case that the street is wet.
4. Therefore, it is not the case that rain fell. [2,3]
```

## `schematic conjunctive modus ponens`

- **Schema:** `If Φ(U..Z) and ... and Ψ(U..Z), then Ω(U..Z)`; `Φ(t_U..t_Z)`; ...; `Ψ(t_U..t_Z)` ⊢ `Ω(t_U..t_Z)` (up to 10 antecedent conjuncts under one consistent substitution for uppercase placeholders `U`, `V`, `W`, `X`, `Y`, `Z`).
- **Valid form, refused by v44 strict grammar (`slot.value_singular`):**

```argcheck-refused slot.value_singular | Name the thing | schematic conjunctive modus ponens
1. If X is Y's mother and Z is X's brother, then Z is Y's uncle.
2. Dana is Pat's mother.
3. Lee is Dana's brother.
4. Therefore, Lee is Pat's uncle. [1,2,3]
```

- **Rejected near-miss:**

```argcheck-reject schematic conjunctive modus ponens
1. If X is Y's mother and Z is X's brother, then Z is Y's uncle.
2. Dana is Pat's mother.
3. Lee is Pat's brother.
4. Therefore, Lee is Pat's uncle. [1,2,3]
```

- **What it does not cover:** Inconsistent bindings across conjuncts, unbound placeholders in the consequent, lowercase letters (`x`, `y`) used as schematic placeholders, more than 10 unscaffolded `and`-conjuncts, or extra cited premises that do not match an antecedent conjunct.

---

## `conjunctive modus ponens`

- **Schema:** `If P_1 and ... and P_n, then Q`; `P_1`; ...; `P_n` ⊢ `Q`.
- **Valid form, refused by v44 strict grammar (`scope.clause_start`):**

```argcheck-refused scope.clause_start | move the operator into each clause | conjunctive modus ponens
1. Rain falls.
2. Wind blows.
3. Snow melts.
4. If rain falls and wind blows and snow melts, then rivers rise.
5. Therefore, rivers rise. [1,2,3,4]
```

- **Rejected near-miss:**

```argcheck-reject conjunctive modus ponens
1. Rain falls.
2. Wind blows.
3. If rain falls and wind blows and snow melts, then rivers rise.
4. Therefore, rivers rise. [1,2,3]
```

- **What it does not cover:** Unestablished antecedent conjuncts, affirming the consequent, wording drift between a cited premise and its antecedent conjunct, or more than 12 plain `and` boundaries in the conditional antecedent.

---

## `modus ponens`

- **Schema:** `If P, then Q`; `P` ⊢ `Q` (also accepts `When P, Q`, `Whenever P, Q`, and `Q if P`).
- **Accepted:**

```argcheck-accept modus ponens
1. If rain falls, then streets get wet.
2. Rain falls.
3. Therefore, streets get wet. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject modus ponens
1. If rain falls, then streets get wet.
2. Rain falls.
3. Therefore, streets get damp. [1,2]
```

- **Postposed conditionals (v31.2):** `Y if X.` and `Y, if X.` read exactly as `If X, then Y.` wherever a conditional premise is accepted (modus ponens, modus tollens, conjunctive antecedents `Y if X and Z`, and step references `C if [1]`). The rewrite is skipped for `only if`, `even if`, `as if`, `if and only if`, any `unless`, embedded questions (including intervening objects/adverbs, progressive or perfect verbs, and preposition-final complements: `asks the robot if`, `wonders aloud if`, `is checking if`, `has forgotten if`, `is curious about if`), a consequent that reports or attributes (`says`, `thinks`, `that`, ...), a consequent containing `and`/`or`/`either` or a comma, an antecedent containing `or`, and statements with more than one `if`. The rewrite applies to whole numbered statements, not to clauses inside another statement, and only when the argument as written fails, so it never turns a passing argument into a failing one.

```argcheck-accept modus ponens
1. Steve will wear a raincoat tomorrow if rain falls.
2. Rain falls.
3. Therefore, Steve will wear a raincoat tomorrow. [1,2]
```

- **What it does not cover:** Synonym substitution (`wet` to `damp`), affirming the consequent, `"only if"` treated as `"if"`, causal/temporal connectives (`because`, `since`, `after`, `unless`), or counterfactual detachment to indicative mood (see `counterfactual modus ponens`).


Indicative modal phrases are verbatim atoms in v31:

```argcheck-accept modus ponens
1. If the system is misaligned, then the system might seek power.
2. The system is misaligned.
3. Therefore, the system might seek power. [1,2]
```

```argcheck-reject modus ponens
1. If the system is misaligned, then the system might seek power.
2. The system is misaligned.
3. Therefore, the system seeks power. [1,2]
```

The modal cannot be dropped, introduced, or replaced with another modal. This also applies to modus tollens, conjunctive modus ponens, and schematic forms.

---

## `modus tollens`

- **Schema:** `If P, then Q`; `It is not the case that Q` ⊢ `It is not the case that P`.
- **Accepted:**

```argcheck-accept modus tollens
1. If rain falls, then streets get wet.
2. It is not the case that streets get wet.
3. Therefore, it is not the case that rain falls. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject modus tollens
1. If rain falls, then streets get wet.
2. It is not the case that rain falls.
3. Therefore, it is not the case that streets get wet. [1,2]
```

- **What it does not cover:** Denying the antecedent, lexical antonyms in place of explicit negation, or indicative negation applied to a counterfactual conditional (see `counterfactual modus tollens`).

---

## `hypothetical syllogism`

- **Schema:** `If P, then Q`; `If Q, then R` ⊢ `If P, then R`.
- **Refused since v47.1:**

```argcheck-refused cond.hypothetical_syllogism | cond.hypothetical_syllogism | hypothetical syllogism
1. If rain falls, then streets get wet.
2. If streets get wet, then traffic slows.
3. Therefore, if rain falls, then traffic slows. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject hypothetical syllogism
1. If rain falls, then streets get wet.
2. If streets get wet, then traffic slows.
3. Therefore, if rain falls, then traffic stops. [1,2]
```

- **What it does not cover:** Non-verbatim middle clauses, wording drift in the antecedent or consequent, or chaining counterfactual `would` conditionals (which is invalid for counterfactuals).

---

## `biconditional introduction`

- **Schema:** `If P, then Q`; `If Q, then P` ⊢ `P if and only if Q`.
- **Accepted:**

```argcheck-accept biconditional introduction
1. If the switch is up, then the lamp is lit.
2. If the lamp is lit, then the switch is up.
3. Therefore, the switch is up if and only if the lamp is lit. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject biconditional introduction
1. If the switch is up, then the lamp is lit.
2. If it is not the case that the lamp is lit, then it is not the case that the switch is up.
3. Therefore, the switch is up if and only if the lamp is lit. [1,2]
```

- **What it does not cover:** Supplying a contrapositive in place of the reverse conditional without first contraposing it, `"only if"` conclusions, or unparenthesized compound sides around `if and only if`.

---

## `biconditional elimination`

- **Schema:** `P if and only if Q` ⊢ `If P, then Q` (or `If Q, then P`).
- **Accepted:**

```argcheck-accept biconditional elimination
1. The switch is up if and only if the lamp is lit.
2. Therefore, if the switch is up, then the lamp is lit. [1]
```

- **Rejected near-miss:**

```argcheck-reject biconditional elimination
1. The switch is up only if the lamp is lit.
2. Therefore, if the switch is up, then the lamp is lit. [1]
```

- **What it does not cover:** `"only if"` premises, biconditionals embedded inside attitude or attribution prefixes (`According to the theorem, ...`), or counterfactual mood inside the biconditional sides.

---

## `biconditional modus ponens`

- **Schema:** `P if and only if Q`; `P` ⊢ `Q` (and symmetrically `P if and only if Q`; `Q` ⊢ `P`).
- **Accepted:**

```argcheck-accept biconditional modus ponens
1. The switch is up if and only if the lamp is lit.
2. The lamp is lit.
3. Therefore, the switch is up. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject biconditional modus ponens
1. The switch is up if and only if the lamp is lit.
2. The switch is raised.
3. Therefore, the lamp is lit. [1,2]
```

- **What it does not cover:** Wording drift (`up` vs `raised`), `"only if"` premises, embedded biconditionals, or negated premises (use `biconditional modus tollens`).

---

## `conjunction introduction`

- **Schema:** `P`; `Q` ⊢ `P and Q` (or `It is the case both that P, and that Q`).
- **Valid form, refused by v44 strict grammar (`scope.clause_start`):**

```argcheck-refused scope.clause_start | move the operator into each clause | conjunction introduction
1. Rain falls.
2. Wind blows.
3. Therefore, rain falls and wind blows. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject conjunction introduction
1. Rain falls.
2. Wind blows.
3. Therefore, rain falls and snow falls. [1,2]
```

- **What it does not cover:** Combining three or more premises in one step (handled by `n-ary conjunction introduction`), reworded conjuncts, or uncited premises.

---

## `n-ary conjunction introduction`

- **Schema:** `P_1`; `P_2`; ...; `P_n` ⊢ `P_1, P_2, ..., and P_n` (or `P_1 and P_2 and ... and P_n`, for `3 <= n <= 6`).
- **Valid form, refused by v44 strict grammar (`scope.clause_start`):**

```argcheck-refused scope.clause_start | move the operator into each clause | n-ary conjunction introduction
1. Rain falls.
2. Wind blows.
3. Snow melts.
4. Therefore, rain falls, wind blows, and snow melts. [1,2,3]
```

- **Rejected near-miss:**

```argcheck-reject n-ary conjunction introduction
1. Rain falls.
2. Wind blows.
3. Snow melts.
4. Therefore, rain falls, wind blows, and the snow melts. [1,2,3]
```

- **What it does not cover:** More than 6 premises in one step (chain binary or smaller conjunction steps instead), dropped or added conjuncts, or article/wording drift.

---

## `conjunction elimination`

- **Schema:** `P and Q` ⊢ `P` (or `Q`).
- **Valid form, refused by v44 strict grammar (`scope.clause_start`):**

```argcheck-refused scope.clause_start | move the operator into each clause | conjunction elimination
1. Rain falls and wind blows.
2. Therefore, wind blows. [1]
```

- **Rejected near-miss:**

```argcheck-reject conjunction elimination
1. Rain falls and wind blows.
2. Therefore, snow falls. [1]
```

- **What it does not cover:** Conjunctions buried under negation, conditionals, or attitude verbs, or extracting a noun phrase from a coordinated subject (`Ada and Ben met`).

---

## `disjunction introduction`

- **Schema:** `P` ⊢ `Either P or Q` (or `P or Q`, in either disjunct position).
- **Valid form, refused by v44 strict grammar (`scope.clause_start`):**

```argcheck-refused scope.clause_start | move the operator into each clause | disjunction introduction
1. Rain falls.
2. Therefore, either rain falls or snow falls. [1]
```

- **Rejected near-miss:**

```argcheck-reject disjunction introduction
1. Rain falls.
2. Therefore, either wind blows or snow falls. [1]
```

- **What it does not cover:** Disjunctions where neither disjunct matches the cited premise verbatim, or introducing disjunctions inside opaque or modal scopes without a modal rule.

---

## `disjunctive syllogism`

- **Schema:** `Either P or Q` (or `P or Q`); `It is not the case that P` ⊢ `Q` (and symmetrically when `Q` is negated).
- **Valid form, refused by v44 strict grammar (`scope.clause_start`):**

```argcheck-refused scope.clause_start | move the operator into each clause | disjunctive syllogism
1. Rain falls or snow falls.
2. It is not the case that rain falls.
3. Therefore, snow falls. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject disjunctive syllogism
1. Rain falls or snow falls.
2. It is not the case that rain falls.
3. Therefore, hail falls. [1,2]
```

- **What it does not cover:** Exclusive-or inferences (affirming `P` to conclude `not Q`), three-way disjunction elimination in a single step without intermediate grouping, or elided disjunctions with quantified or ambiguous subjects.

---

## `double negation`

- **Schema:** `It is not the case that it is not the case that P` ⊢ `P`.
- **Accepted:**

```argcheck-accept double negation
1. It is not the case that it is not the case that rain falls.
2. Therefore, rain falls. [1]
```

- **Rejected near-miss:**

```argcheck-reject double negation
1. It is not the case that it is not the case that rain falls.
2. Therefore, snow falls. [1]
```

- **What it does not cover:** Lexical double negatives (`not uncommon` to `common`), or stripping double negation inside a subclause rather than at the outer sentence level.

---

## `self-entailment`

- **Schema:** `P` ⊢ `P` (reiteration up to case, whitespace, contraction, wrapper `it is the case that`, and supported conditional/elision surface variants).
- **Accepted:**

```argcheck-accept self-entailment
1. Rain falls.
2. Therefore, rain falls. [1]
```

- **Rejected near-miss:**

```argcheck-reject self-entailment
1. Rain falls.
2. Therefore, snow falls. [1]
```

- **What it does not cover:** Paraphrase, active/passive rewrites, or `"it holds that"` treated as a transparent wrapper.

---

## `identity transitivity`

- **Schema:** `a is identical to b`; `b is identical to c` ⊢ `a is identical to c` (also accepts `is identical with`).
- **Valid form, refused by v44 strict grammar (`identity.constant_sides`):**

```argcheck-refused identity.constant_sides | name the thing | identity transitivity
1. Alpha is identical to beta.
2. Beta is identical to gamma.
3. Therefore, alpha is identical to gamma. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject identity transitivity
1. Alpha is identical to beta.
2. Beta is identical to gamma.
3. Therefore, alpha is identical to delta. [1,2]
```

- **What it does not cover:** Bare copular `"is"` (`Alpha is beta`), negated identities, or chaining three or more identity premises in a single step, or quantifier phrases as terms: since v28.2 `Tom is identical to some cat` and `Some cat is identical to Felix` do not chain, and neither do `a`, `no`, `every` or `nobody` terms.

---

## `universal syllogism`

- **Schema:** `Every A is B` (or `All As are Bs`); `Every B is C` ⊢ `Every A is C` (Barbara).
- **Valid form, currently refused with structured rule `term.inflection_verbatim`:**

```argcheck-refused term.inflection_verbatim | singular 'every N' | universal syllogism
1. All humans are mammals.
2. Every mammal is mortal.
3. Therefore, all humans are mortal. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject universal syllogism
1. All artists are creative.
2. All scientists are creative.
3. Therefore, all scientists are artists. [1,2]
```

- **What it does not cover:** Undistributed middle (`All A are C; All B are C`), existential import from universals (`Every A is B` to `Some A is B`), or non-copular verb predicates.

---

## `universal negative syllogism`

- **Schema:** `Every A is B`; `No B is C` (or `No C is B`) ⊢ `No A is C` (Celarent / Cesare).
- **Valid form, currently refused with structured rule `term.inflection_verbatim`:**

```argcheck-refused term.inflection_verbatim | singular 'every N' | universal negative syllogism
1. All whales are mammals.
2. No mammal is a fish.
3. Therefore, no whale is a fish. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject universal negative syllogism
1. All whales are mammals.
2. No whale is a fish.
3. Therefore, no mammal is a fish. [1,2]
```

- **What it does not cover:** Illicit major/minor generalizations (`All A are B; No A is C` ⊢ `No B is C`), two negative premises, or particular premises (see `existential negative syllogism`).

---

## `universal negative instantiation`

- **Schema:** `No A is B` (or `No B is A`); `c is A` ⊢ `c is not B` / `It is not the case that c is B`.
- **Accepted:**

This historical inference example is refused in v47 by `amb.quantifier-order`; choose an explicit reading using that rule’s rewrites below.

```argcheck-refused amb.quantifier-order | amb.quantifier-order | universal negative instantiation
1. I am aware of something.
2. No physical thing is aware of something.
3. Therefore, I am not a physical thing. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject universal negative instantiation
1. The mind is invisible.
2. No physical thing is visible.
3. Therefore, the mind is not a physical thing. [1,2]
```

- **What it does not cover:** Morphological contraries (`invisible` vs `visible`) without a bridging premise, downward-entailing or quantified subjects (`no cat`, `few cats`, `at most one cat`) treated as individual witnesses, or non-copular relational verbs (see `relational universal negative instantiation`).

---

## `schematic instantiation`

- **Schema:** `If Φ(U..Z), then Ψ(U..Z)`; `Φ(t_U..t_Z)` ⊢ `Ψ(t_U..t_Z)` (consistent substitution for standalone uppercase `U`, `V`, `W`, `X`, `Y`, `Z` across a single antecedent).
- **Accepted:**

```argcheck-accept schematic instantiation
1. If X admires Y, then Y trusts X.
2. Alice admires Bob.
3. Therefore, Bob trusts Alice. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject schematic instantiation
1. If x is conceivable, then x is metaphysically possible.
2. A cube is conceivable.
3. Therefore, a cube is metaphysically possible. [1,2]
```

```argcheck-reject schematic instantiation
1. It is not the case that Socrates is wise.
2. If X is wise, then X is happy.
3. Therefore, it is not the case that Socrates is happy. [1,2]
```

- **What it does not cover:** Lowercase variables (`x` is reserved for explicit `is such that` binders), letters embedded inside words (`Xylophone`), unbound placeholders in the consequent, or empty substitutions. Since v28.1 a placeholder also may not bind text that carries a scope operator: a binding that opens with negation, a non-upward quantifier or a falsity wrapper (`not every`, `no`, `nobody`, `at most`, `it is not`, `it is false`), or one that ends inside an attitude complement before its verb (`Plato denies that Socrates`). This applies to every schematic form. Since v30 a placeholder that occurs more than once in the antecedent may not bind an indefinite, existential or disjunctive term (`some philosopher`, `a cat`, `someone`, `two dogs`, `Socrates or Plato`): separate occurrences, matched against separate premises, could concern different witnesses. Names, definite descriptions and `every`/`each`/`all` phrases still bind there. A placeholder that occurs more than once in the consequent may not bind a universal or disjunctive term (`If X is wise, then X admires X` does not give `every philosopher admires every philosopher`).

---

## `non-copular universal instantiation`

- **Schema:** `Every A V` (or `All As V`); `c is an A` ⊢ `c V` (where `V` is a non-copular verb phrase).
- **Accepted:**

```argcheck-accept non-copular universal instantiation
1. Every cat purrs.
2. Felix is a cat.
3. Therefore, Felix purrs. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject non-copular universal instantiation
1. All men die.
2. Socrates is a man.
3. Therefore, Socrates dies. [1,2]
```

- **What it does not cover:** Irregular or inflected verb changes between plural and singular (`die` vs `dies`; write `Every man dies` so the verb phrase matches verbatim), attitude-embedded memberships (`Ada believes whales are mammals`), or dropping a relative-clause restrictor. Since v47.6 even a singular every/each subject must preserve the verb form verbatim: `Every student cut the paper` licenses `Alice cut the paper`, never `Alice cuts the paper`. The former v29.1 agreement fallback is disabled under `term.inflection_verbatim`. Keep the verb exactly as in the premise (`Alice cut the paper`).

---

## `universal instantiation`

- **Schema:** `Every A is B` (or `All As are B`); `c is an A` ⊢ `c is B`.
- **Valid form, currently refused with structured rule `term.inflection_verbatim`:**

```argcheck-refused term.inflection_verbatim | singular 'every N' | universal instantiation
1. All humans are mortal.
2. Socrates is a human.
3. Therefore, Socrates is mortal. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject universal instantiation
1. All humans are mortal.
2. Socrates is mortal.
3. Therefore, Socrates is a human. [1,2]
```

- **What it does not cover:** Affirming the predicate (`Socrates is mortal` ⊢ `Socrates is a human`), instantiating from `Some` or `Few` or `No`, or non-copular predicates (handled by `non-copular universal instantiation`).

---

## `existential generalization`

- **Schema:** `c is P` ⊢ `Something is P` / `There is something that is P` / `There exists something that is P`.
- **Valid form, refused by v44 strict grammar (`eg.name_witness`):**

```argcheck-refused eg.name_witness | state the existential claim as its own premise | existential generalization
1. Sample R is defective.
2. Therefore, there exists something that is defective. [1]
```

- **Rejected near-miss:**

```argcheck-reject existential generalization
1. Every sample is defective.
2. Therefore, there exists something that is defective. [1]
```

- **What it does not cover:** Importing existence from a universal claim without a witness, generalizing out of negated, modal, or belief-embedded clauses, or introducing a restricted class without a membership premise (use `existential introduction`).

---

## `existential introduction`

- **Schema:** `c is an A`; `c is P_1`; ...; `c is P_k` ⊢ `Some A is P_1 and ... and P_k` (or `There exist As that are ...`).
- **Valid form, refused by v44 strict grammar (`eg.name_witness`):**

```argcheck-refused eg.name_witness | state the existential claim as its own premise | existential introduction
1. Rex is a dog.
2. Rex is friendly.
3. Therefore, some dog is friendly. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject existential introduction
1. Rex is a dog.
2. Tom is friendly.
3. Therefore, some dog is friendly. [1,2]
```

- **What it does not cover:** Distinct witnesses across the cited premises (`Rex` vs `Tom`), universal premises without an individual witness (`Every cat is a mammal; Every cat is furry`), or extra cited premises not reflected in the existential predicate.

---

## `existential counterexample`

- **Schema:** `There exist As that are not B` (or `There exist As that are R and not B`) ⊢ `It is not the case that every A (that is R) is B`.
- **Valid form, refused by v44 strict grammar (`term.inflection_verbatim`):**

```argcheck-refused term.inflection_verbatim | singular 'every N' | existential counterexample
1. There exist cats that are not asleep.
2. Therefore, it is not the case that every cat is asleep. [1]
```

- **Rejected near-miss:**

```argcheck-reject existential counterexample
1. There exist healthy adults that are sleep-deprived and not impaired.
2. Therefore, it is not the case that every healthy child that is sleep-deprived is impaired. [1]
```

- **What it does not cover:** Class or restrictor drift (`adult` vs `child`), affirmative smuggling (`There exist cats that are furry` ⊢ `Every cat is furry`), or concluding a universal negative (`No cat is asleep`).

---

## `necessity elimination`

- **Schema:** `Necessarily, P` ⊢ `P` (modal axiom **T**).
- **Accepted:**

```argcheck-accept necessity elimination
1. Necessarily, rain falls.
2. Therefore, rain falls. [1]
```

- **Rejected near-miss:**

```argcheck-reject necessity elimination
1. Rain falls.
2. Therefore, necessarily, rain falls. [1]
```

- **What it does not cover:** Inferring necessity from actuality (`P` ⊢ `Necessarily, P`), inferring actuality from possibility (`Possibly, P` ⊢ `P`), or S4/S5 iteration principles.

---

## `existential syllogism`

- **Schema:** `Some A is B`; `Every B is C` ⊢ `Some A is C` (Darii).
- **Accepted:**

```argcheck-accept existential syllogism
1. Some cat is a hunter.
2. Every hunter is alert.
3. Therefore, some cat is alert. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject existential syllogism
1. Some cat is a hunter.
2. Some hunter is alert.
3. Therefore, some cat is alert. [1,2]
```

- **What it does not cover:** Two existential premises (`Some A is B; Some B is C`), undistributed middle (`Every B is C; Some A is C`), or strengthening the conclusion to `Every A is C`.

---

## `existential negative syllogism`

- **Schema:** `Some A is B`; `No B is C` (or `No C is B`) ⊢ `Some A is not C` (Ferio / Festino).
- **Accepted:**

This historical inference example is refused in v47 by `amb.quantifier-negation`; choose an explicit reading using that rule’s rewrites below.

```argcheck-refused amb.quantifier-negation | amb.quantifier-negation | existential negative syllogism
1. Some cat is a hunter.
2. No hunter is lazy.
3. Therefore, some cat is not lazy. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject existential negative syllogism
1. Some cat is a hunter.
2. No hunter is lazy.
3. Therefore, no cat is lazy. [1,2]
```

- **What it does not cover:** Strengthening the conclusion to `No A is C`, converting a particular negative (`Some C is not A`), or starting from `Some A is not B` plus `Every B is C`.

---

## `schematic existential introduction`

- **Schema:** `Φ(a)` ⊢ `There is an X such that Φ(X)` (replacing every whole-term occurrence of ground individual `a` with uppercase placeholder `X`..`Z` or `U`..`W`).
- **Valid form, currently refused with structured rule `slot.indefinite_value`:**

```argcheck-refused slot.indefinite_value | state the existential claim as its own premise | schematic existential introduction
1. Ada solved the puzzle.
2. Therefore, there is an X such that X solved the puzzle. [1]
```

- **Rejected near-miss:**

```argcheck-reject schematic existential introduction
1. Ada admires Ada's teacher.
2. Therefore, there is an X such that X admires Ada's teacher. [1]
```

- **What it does not cover:** Partial replacement of a repeated name (for selective replacement, use explicit-variable `FOL existential introduction`), generalizing from pronouns or quantifier phrases (`Nothing`, `Every dog`), opaque/modal/existence-predicate contexts, or chaining a second schematic quantifier over an already-schematic sentence.

---

## `identity substitution`

- **Schema:** `a is identical to b` (or `a is identical with b`); `Φ(a)` ⊢ `Φ(b)` (or `Φ(b)` ⊢ `Φ(a)`), replacing every whole-term occurrence of the ground term.
- **Valid form, refused by v44 strict grammar (`identity.constant_sides`):**

```argcheck-refused identity.constant_sides | name the thing | identity substitution
1. Hesperus is identical to Phosphorus.
2. Hesperus is visible at dusk.
3. Therefore, Phosphorus is visible at dusk. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject identity substitution
1. Hesperus is Phosphorus.
2. Hesperus is visible at dusk.
3. Therefore, Phosphorus is visible at dusk. [1,2]
```

- **What it does not cover:** Bare `"is"` (`Hesperus is Phosphorus`; for Russellian `"The F is a"` substitution, see `description substitution`), partial replacement of only some occurrences (supported in explicit-variable `FOL identity substitution`), attitude/modal/deontic opaque contexts, or substituting predicates/indefinites (`Ada is identical to a doctor`). Since v28.2 this also holds when the quantifier phrase is capitalized or opens the sentence (`Nobody is identical to Felix`, `A cat is identical to Felix`), in the readable and the explicit-variable forms. Identity substitution is also blocked under `is looking for`, `looks for`, `seeks`, `wants`, `needs`, `is searching for`, `hopes for`, `fears`, `believes`, `imagines`, and `worships`. Extensional predicates such as `painted`, `met`, `kicked`, and `is near` remain substitutable.

---

## `constructive dilemma`

- **Schema:** `Either P_1 or ... or P_n`; `If P_1, then Q_1`; ...; `If P_n, then Q_n` ⊢ `Either Q_1 or ... or Q_n` (`n = 2` or `3`).
- **Accepted:**

```argcheck-accept constructive dilemma
1. Either the rain falls or the snow falls.
2. If the rain falls, then the road is wet.
3. If the snow falls, then the road is icy.
4. Therefore, either the road is wet or the road is icy. [1,2,3]
```

- **Rejected near-miss:**

```argcheck-reject constructive dilemma
1. Either the road is wet or the road is icy.
2. If it rains, then the road is wet.
3. If it snows, then the road is icy.
4. Therefore, either it rains or it snows. [1,2,3]
```

- **What it does not cover:** Affirming the consequents, missing a branch conditional, collapsing identical consequents into a single non-disjunctive claim (use `simple dilemma`), or more than three disjuncts.

---

## `simple dilemma`

- **Schema:** `Either P_1 or ... or P_n`; `If P_1, then Q`; ...; `If P_n, then Q` ⊢ `Q` (`n = 2` or `3`).
- **Accepted:**

```argcheck-accept simple dilemma
1. Either the rain falls or the snow falls.
2. If the rain falls, then the game is cancelled.
3. If the snow falls, then the game is cancelled.
4. Therefore, the game is cancelled. [1,2,3]
```

- **Rejected near-miss:**

```argcheck-reject simple dilemma
1. Either it rains or it snows.
2. If it rains, then the game is cancelled.
3. If it snows, then the game is postponed.
4. Therefore, the game is cancelled. [1,2,3]
```

- **What it does not cover:** Branches with non-identical consequents, missing a conditional for one of the disjuncts, or multi-step case reasoning without material conditionals (use Fitch `proof by cases`).

---

## `destructive dilemma`

- **Schema:** `If P_1, then Q_1`; ...; `If P_n, then Q_n`; `Either it is not the case that Q_1 or ... or it is not the case that Q_n` ⊢ `Either it is not the case that P_1 or ... or it is not the case that P_n` (`n = 2` or `3`).
- **Accepted:**

```argcheck-accept destructive dilemma
1. If the rain falls, then the road is wet.
2. If the snow falls, then the road is icy.
3. Either it is not the case that the road is wet or it is not the case that the road is icy.
4. Therefore, either it is not the case that the rain falls or it is not the case that the snow falls. [1,2,3]
```

- **Rejected near-miss:**

```argcheck-reject destructive dilemma
1. If it rains, then the road is wet.
2. If it snows, then the road is icy.
3. Either it is not the case that it rains or it is not the case that it snows.
4. Therefore, either it is not the case that the road is wet or it is not the case that the road is icy. [1,2,3]
```

- **What it does not cover:** Denying the antecedents, unnegated disjuncts in the disjunctive premise, or missing a conditional branch.

---

## `contraposition`

- **Schema:** `If P, then Q` ⊢ `If it is not the case that Q, then it is not the case that P` (and the reverse direction).
- **Refused since v47.1:**

```argcheck-refused cond.contraposition | cond.contraposition | contraposition
1. If rain falls, then snow falls.
2. Therefore, if it is not the case that snow falls, then it is not the case that rain falls. [1]
```

- **Rejected near-miss:**

```argcheck-reject contraposition
1. If it rains, then it snows.
2. Therefore, if it is not the case that it rains, then it is not the case that it snows. [1]
```

- **What it does not cover:** Negating both sides without reversing antecedent and consequent (inverse fallacy), or contraposing counterfactual `had`/`would` conditionals (`If the match had not lit, then the match would not have been struck`).

---

## `De Morgan`

- **Schema:** `It is not the case that (P and Q)` ⊣⊢ `Either (not P) or (not Q)` and `It is not the case that (either P or Q)` ⊣⊢ `(not P) and (not Q)`.
- **Accepted:**

```argcheck-accept De Morgan
1. It is not the case that it is the case both that the rain falls, and that the snow falls.
2. Therefore, either it is not the case that the rain falls or it is not the case that the snow falls. [1]
```

- **Rejected near-miss:**

```argcheck-reject De Morgan
1. It is not the case that it is the case both that it rains, and that it snows.
2. Therefore, it is the case both that it is not the case that it rains, and that it is not the case that it snows. [1]
```

- **What it does not cover:** Preserving the same connective instead of flipping `and`/`or`, dropping one of the inner negations, or unscaffolded ambiguous scope under negation.

---

## `commutation`

- **Schema:** `P and Q` ⊢ `Q and P` and `Either P or Q` ⊢ `Either Q or P`.
- **Accepted:**

```argcheck-accept commutation
1. Either the rain falls or the snow falls.
2. Therefore, either the snow falls or the rain falls. [1]
```

- **Rejected near-miss:**

```argcheck-reject commutation
1. Either it rains or it snows.
2. Therefore, either the street is wet or it rains. [1]
```

- **What it does not cover:** Commuting a conditional (`If P, then Q` to `If Q, then P`), commuting inside a negated scope without applying De Morgan, or commuting biconditionals (reported under `biconditional commutation`).

---

## `exportation`

- **Schema:** `If (P and Q), then R` ⊢ `If P, then if Q, then R`.
- **Refused since v47.1:**

```argcheck-refused cond.exportation | cond.exportation | exportation
1. If it is the case both that the rain falls, and that the snow falls, then the street is wet.
2. Therefore, if the rain falls, then if the snow falls, then the street is wet. [1]
```

- **Rejected near-miss:**

```argcheck-reject exportation
1. If either it rains or it snows, then the street is wet.
2. Therefore, if it rains, then if it snows, then the street is wet. [1]
```

- **What it does not cover:** Exporting a disjunctive antecedent, or exporting counterfactual conditionals.

---

## `importation`

- **Schema:** `If P, then if Q, then R` ⊢ `If (P and Q), then R`.
- **Refused since v47.1:**

```argcheck-refused cond.importation | cond.importation | importation
1. If the rain falls, then if the snow falls, then the street is wet.
2. Therefore, if it is the case both that the rain falls, and that the snow falls, then the street is wet. [1]
```

- **Rejected near-miss:**

```argcheck-reject importation
1. If it rains, then if it snows, then the street is wet.
2. Therefore, if either it rains or it snows, then the street is wet. [1]
```

- **What it does not cover:** Importing into a disjunctive antecedent, or importing nested counterfactual conditionals.

---

## `material implication`

- **Schema:** `If P, then Q` ⊣⊢ `Either it is not the case that P or Q`.
- **Accepted:**

```argcheck-accept material implication
1. If the rain falls, then the snow falls.
2. Therefore, either it is not the case that the rain falls or the snow falls. [1]
```

- **Rejected near-miss:**

```argcheck-reject material implication
1. If it rains, then it snows.
2. Therefore, either it rains or it snows. [1]
```

- **What it does not cover:** Omitting the negation on the antecedent, or turning a disjunction (`Either not P or Q`) into a counterfactual conditional (`If P had ..., then Q would ...`).

---

## `distribution`

- **Schema:** `P and (either Q or R)` ⊣⊢ `Either (P and Q) or (P and R)` and `Either P or (Q and R)` ⊣⊢ `(Either P or Q) and (Either P or R)`.
- **Accepted:**

```argcheck-accept distribution
1. It is the case both that the rain falls, and that either the snow falls or the street is wet.
2. Therefore, either it is the case both that the rain falls, and that the snow falls or it is the case both that the rain falls, and that the street is wet. [1]
```

- **Rejected near-miss:**

```argcheck-reject distribution
1. Either it rains or it is the case both that it snows, and that the street is wet.
2. Therefore, it is the case both that it rains, and that either it snows or the street is wet. [1]
```

- **What it does not cover:** Unscaffolded nested `and`/`or` sentences whose grouping is ambiguous, or swapping outer `and` and `or` without duplicating `P`.

---

## `absorption`

- **Schema:** `If P, then Q` ⊢ `If P, then (P and Q)` and `Either P or (P and Q)` ⊢ `P`.
- **Accepted:**

```argcheck-accept absorption
1. If the rain falls, then the snow falls.
2. Therefore, if the rain falls, then it is the case both that the rain falls, and that the snow falls. [1]
```

- **Rejected near-miss:**

```argcheck-reject absorption
1. Either it rains or it is the case both that it rains, and that it snows.
2. Therefore, it snows. [1]
```

- **What it does not cover:** Extracting the non-repeated conjunct `Q` from `Either P or (P and Q)`, or applying conditional absorption to counterfactuals.

---

## `double negation introduction`

- **Schema:** `P` ⊢ `It is not the case that it is not the case that P`.
- **Accepted:**

```argcheck-accept double negation introduction
1. Rain falls.
2. Therefore, it is not the case that it is not the case that rain falls. [1]
```

- **Rejected near-miss:**

```argcheck-reject double negation introduction
1. It rains.
2. Therefore, it is not the case that it rains. [1]
```

- **What it does not cover:** Single negation, lexical antonyms, or inserting double negation inside a subclause rather than around the whole claim.

---

## `biconditional modus tollens`

- **Schema:** `P if and only if Q`; `It is not the case that Q` ⊢ `It is not the case that P` (and symmetrically when `P` is negated).
- **Accepted:**

```argcheck-accept biconditional modus tollens
1. Rain falls if and only if snow falls.
2. It is not the case that snow falls.
3. Therefore, it is not the case that rain falls. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject biconditional modus tollens
1. It rains if and only if it snows.
2. It is not the case that it snows.
3. Therefore, it rains. [1,2]
```

- **What it does not cover:** Concluding the positive side instead of its negation, `"only if"` premises, or denying an unrelated clause.

---

## `biconditional chaining`

- **Schema:** `P if and only if Q`; `Q if and only if R` ⊢ `P if and only if R`.
- **Refused branch:**

Chaining is refused by the ordinary-if policy. Use actual-antecedent MP steps or an extensional quantified claim.

```argcheck-refused cond.biconditional_chaining | cond.biconditional_chaining | biconditional chaining
1. The rain falls if and only if the snow falls.
2. The snow falls if and only if the street is wet.
3. Therefore, the rain falls if and only if the street is wet. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject biconditional chaining
1. It rains if and only if it snows.
2. Ada sings if and only if the street is wet.
3. Therefore, it rains if and only if the street is wet. [1,2]
```

- **What it does not cover:** Non-matching middle clauses, chaining three or more biconditionals in one step, or mixing `if and only if` with one-way conditionals without first eliminating or introducing.

---

## `biconditional commutation`

- **Schema:** `P if and only if Q` ⊢ `Q if and only if P`.
- **Accepted:**

```argcheck-accept biconditional commutation
1. Rain falls if and only if snow falls.
2. Therefore, snow falls if and only if rain falls. [1]
```

- **Rejected near-miss:**

```argcheck-reject biconditional commutation
1. It rains if and only if it snows.
2. Therefore, the street is wet if and only if it rains. [1]
```

- **What it does not cover:** Wording drift on either side, or unparenthesized compound clauses whose outer operator is not `if and only if`.

---

## `negated conditional`

- **Schema:** `It is not the case that if P, then Q` ⊢ `P` and `It is not the case that if P, then Q` ⊢ `It is not the case that Q`.
- **Refused since v47.1:**

```argcheck-refused cond.negated_conditional | cond.negated_conditional | negated conditional
1. It is not the case that if rain falls, then snow falls.
2. Therefore, rain falls. [1]
```

- **Rejected near-miss:**

```argcheck-reject negated conditional
1. It is not the case that if it rains, then it snows.
2. Therefore, it is not the case that it rains. [1]
```

- **What it does not cover:** Concluding `not P` or `Q`, or applying material conditional negation to a counterfactual (`It is not the case that if P had ..., then Q would ...` does not entail `P` was true).

---

## `identity symmetry`

- **Schema:** `a is identical to b` ⊢ `b is identical to a` (also accepts `is identical with`).
- **Accepted:**

```argcheck-accept identity symmetry
1. Ada is identical to Ben.
2. Therefore, Ben is identical to Ada. [1]
```

- **Rejected near-miss:**

```argcheck-reject identity symmetry
1. Ada is identical to Ben.
2. Therefore, Cy is identical to Ada. [1]
```

- **What it does not cover:** Bare `"is"` (`Ada is Ben`), identities embedded inside belief or modal prefixes, or negated identities.

---

## `quantifier negation`

- **Schema:** `It is not the case that every A is B` ⊢ `Some A is not B` and `It is not the case that some A is B` ⊢ `No A is B`.
- **Accepted:**

This historical inference example is refused in v47 by `amb.quantifier-negation`; choose an explicit reading using that rule’s rewrites below.

```argcheck-refused amb.quantifier-negation | amb.quantifier-negation | quantifier negation
1. It is not the case that every man is mortal.
2. Therefore, some man is not mortal. [1]
```

- **Rejected near-miss:**

```argcheck-reject quantifier negation
1. It is not the case that every man is mortal.
2. Therefore, some man is mortal. [1]
```

- **What it does not cover:** Dropping the predicate negation (`Some A is B`), class/predicate drift, or non-copular relational quantifier negation (handled by `relational scope conversion`).

---

## `conversion`

- **Schema:** `Some A is a B` ⊢ `Some B is an A` and `No A is a B` ⊢ `No B is an A`.
- **Accepted:**

```argcheck-accept conversion
1. Some poet is a sailor.
2. Therefore, some sailor is a poet. [1]
```

- **Rejected near-miss:**

```argcheck-reject conversion
1. Every poet is a sailor.
2. Therefore, every sailor is a poet. [1]
```

- **What it does not cover:** Converting universal affirmatives (`Every A is a B`) or particular negatives (`Some A is not a B`), which are invalid.

---

## `universal modus tollens`

- **Schema:** `Every A is B`; `It is not the case that c is B` ⊢ `It is not the case that c is an A` (Camestres / Baroco instance).
- **Accepted:**

```argcheck-accept universal modus tollens
1. Every man is mortal.
2. It is not the case that Zeus is mortal.
3. Therefore, it is not the case that Zeus is a man. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject universal modus tollens
1. Every man is mortal.
2. It is not the case that Zeus is mortal.
3. Therefore, it is not the case that Zeus is a poet. [1,2]
```

- **What it does not cover:** Denying the subject class to deny the predicate (`Every man is mortal; Zeus is not a man` ⊢ `Zeus is not mortal`), or class/instance drift.

---

## `possibility introduction`

- **Schema:** `P` ⊢ `Possibly, P` and `Necessarily, P` ⊢ `Possibly, P`.
- **Accepted:**

```argcheck-accept possibility introduction
1. Rain falls.
2. Therefore, possibly, rain falls. [1]
```

- **Rejected near-miss:**

```argcheck-reject possibility introduction
1. Possibly, it rains.
2. Therefore, necessarily, it rains. [1]
```

- **What it does not cover:** Strengthening possibility to actuality or necessity, or substituting identicals / generalizing witnesses inside `Possibly, ...`.

---

## `contradiction introduction`

- **Schema:** `P`; `It is not the case that P` ⊢ `contradiction`.
- **Accepted:**

```argcheck-accept contradiction introduction
1. Rain falls.
2. It is not the case that rain falls.
3. Therefore, contradiction. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject contradiction introduction
1. It rains.
2. It is not the case that it snows.
3. Therefore, contradiction. [1,2]
```

- **What it does not cover:** Unmatched clauses, lexical contraries (`hot` and `cold` without a bridging premise), or cardinality clashes (`At least 4 ...; At most 2 ...`, handled by `counting contradiction`).

---

## `identity reflexivity`

- **Schema:** `Φ(a)` ⊢ `a is identical to a` (where `a` occurs as a whole term in a cited premise or in-scope step).
- **Accepted:**

```argcheck-accept identity reflexivity
1. Socrates is a man.
2. Therefore, Socrates is identical to Socrates. [1]
```

- **Rejected near-miss:**

```argcheck-reject identity reflexivity
1. Plato is a man.
2. Therefore, Socrates is identical to Socrates. [1]
```

- **What it does not cover:** Introducing `a is identical to a` when `a` does not appear as a whole word/phrase in the cited line (substrings like `Socratesian` do not count), or compound clauses in term position.

---

## `modal duality`

- **Schema:** `It is not the case that possibly, it is not the case that P` ⊣⊢ `Necessarily, P` and `It is not the case that necessarily, it is not the case that P` ⊣⊢ `Possibly, P`.
- **Accepted:**

```argcheck-accept modal duality
1. It is not the case that possibly, it is not the case that rain falls.
2. Therefore, necessarily, rain falls. [1]
```

- **Rejected near-miss:**

```argcheck-reject modal duality
1. It is not the case that possibly, it rains.
2. Therefore, necessarily, it rains. [1]
```

- **What it does not cover:** Missing either the outer or inner negation (`not possibly P` is `necessarily not P`, not `necessarily P`).

---

## `modal distribution`

The conditional branch is refused in v47.1. The conditional-free conjunction branch is semantically retained, but its historical surface examples already fail the legacy `scope.clause_start` guard; this release preserves that refusal.

- **Schema:** `Necessarily, if P, then Q` ⊢ `If necessarily, P, then necessarily, Q` (axiom **K**), `Necessarily, if P, then Q` ⊢ `If possibly, P, then possibly, Q`, and `Necessarily, (P and Q)` ⊣⊢ `(Necessarily, P) and (Necessarily, Q)`.
- **Refused branch:**

```argcheck-refused cond.modal_distribution | cond.modal_distribution | modal distribution
1. Necessarily, if the rain falls, then the snow falls.
2. Therefore, if necessarily, the rain falls, then necessarily, the snow falls. [1]
```

- **Rejected near-miss:**

```argcheck-reject modal distribution
1. If necessarily, it rains, then necessarily, it snows.
2. Therefore, necessarily, if it rains, then it snows. [1]
```

- **What it does not cover:** Converse **K**, distributing `Possibly` over a conditional or conjunction, or mixed modalities (`If possibly P, then necessarily Q`).

---

## `relational universal instantiation`

- **Schema:** `R(..., every C_i, ...)`; `a_i is a C_i`; ... ⊢ `R(..., a_i, ...)` across binary through 5-place relational clauses (up to 4 quantifiers per sentence).
- **Accepted:**

```argcheck-accept relational universal instantiation
1. Every lab sells every model to every government.
2. Acme is a lab.
3. Japan is a government.
4. Therefore, Acme sells every model to Japan. [1,2,3]
```

- **Rejected near-miss:**

```argcheck-reject relational universal instantiation
1. Alice sends some package to every recipient.
2. Parcel is a package.
3. Bob is a recipient.
4. Therefore, Alice sends Parcel to Bob. [1,2,3]
```

- **What it does not cover:** Instantiating an existential (`some`) slot with a chosen constant, swapping argument roles or prepositions (`to` vs `from`), active-to-passive conversion, `"any"` or bare plural `"all Xs"` in relational object slots, sentences with more than 4 quantifiers (use explicit-variable `FOL universal instantiation`), or an object of a verb that is not on the closed extensional allowlist (v38.0; `seeks`, `awaits`, `admires` may be intensional, so state the instance as a premise). Note: single-membership subject instantiation on non-copular verbs may be reported as `non-copular universal instantiation`.

---

## `relational existential generalization`

- **Schema:** `R(..., a, ...)`; `a is a C` ⊢ `R(..., some C, ...)`.
- **Valid form, refused by v44 strict grammar (`eg.subject_only`):**

```argcheck-refused eg.subject_only | state the existential claim as its own premise | relational existential generalization
1. Alice greets Bob.
2. Bob is a teacher.
3. Therefore, Alice greets some teacher. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject relational existential generalization
1. Alice greets Bob.
2. Bob is a student.
3. Therefore, Alice greets some teacher. [1,2]
```

- **What it does not cover:** Class mismatch (`student` vs `teacher`), swapping subject and object positions, verb changes, or extra unused membership premises.

---

## `relational universal negative instantiation`

- **Schema:** `R(..., no C, ...)`; `a is a C` ⊢ `It is not the case that R(..., a, ...)`.
- **Accepted:**

```argcheck-accept relational universal negative instantiation
1. Alice greets no tyrant.
2. Bob is a tyrant.
3. Therefore, it is not the case that Alice greets Bob. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject relational universal negative instantiation
1. Alice greets no tyrant.
2. Bob is a tyrant.
3. Therefore, it is not the case that Bob greets Alice. [1,2]
```

- **What it does not cover:** Reversing argument positions (`Bob greets Alice`), omitting the outer negation in the conclusion, or nested noun-phrase quantifiers (`every student of some school`).

---

## `relational scope conversion`

- **Schema:** Scope-preserving relational rewrites that hold on **every** reading of the premise, including commuting like quantifiers, weakening `Some B is such that every A ...` to `Every A is such that ... some B`, relational quantifier negation (`It is not the case that some A R b` ⊣⊢ `No A R b`), `is such that` scaffold introduction/elimination, and ditransitive alternation (`Alice gave Bob a book` ⊣⊢ `Alice gave a book to Bob`).
- **Accepted:**

```argcheck-accept relational scope conversion
1. Every student admires every teacher.
2. Therefore, every teacher is such that every student admires that teacher. [1]
```

- **Rejected near-miss:**

```argcheck-reject relational scope conversion
1. Every student admires some teacher.
2. Therefore, some teacher is such that every student admires that teacher. [1]
```

- **What it does not cover:** Quantifier-shift fallacies from a scope-ambiguous surface sentence (`Every student admires some teacher`) to its strong wide-existential reading; write the intended scope explicitly with `is such that`.

---

## `counterfactual modus ponens`

- **Schema:** `If P_cf, then Q_cf`; `P_ind` ⊢ `Q_ind` (detaching a subjunctive `had`/`were` ... `would have`/`would be` conditional via its indicative antecedent).
- **Accepted:**

```argcheck-accept counterfactual modus ponens
1. If the match had been struck, then the match would have lit.
2. The match was struck.
3. Therefore, the match lit. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject counterfactual modus ponens
1. If the match had been struck, then the match would light.
2. The match was struck.
3. Therefore, the match lights. [1,2]
```

- **What it does not cover:** Bare `would <verb>` or irregular past-participle shifts (`had gone` vs `went`) where indicative mood cannot be recovered purely from auxiliaries (add a visible bridging premise), `might have` / `could have` conditionals, or `would` embedded inside an attitude report. Indicative `might`/`could`/`may`/`can` atoms instead use ordinary forms verbatim; they do not receive counterfactual mood rewriting. Bare `might` with an antecedent carrying the existing `had`/`were` mood markers remains conservatively counterfactual.

---

## `counterfactual modus tollens`

- **Schema:** `If P_cf, then Q_cf`; `It is not the case that Q_ind` ⊢ `It is not the case that P_ind`.
- **Accepted:**

```argcheck-accept counterfactual modus tollens
1. If the match had been struck, then the match would have lit.
2. It is not the case that the match lit.
3. Therefore, it is not the case that the match was struck. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject counterfactual modus tollens
1. If Alice had gone home, then Bob would have lit a fire.
2. It is not the case that Bob lit a fire.
3. Therefore, it is not the case that Alice went home. [1,2]
```

- **What it does not cover:** Irregular verb stem rewrites (`had gone` to `went`) without a bridging premise, or concluding a counterfactual contrapositive (`If not Q_cf, then not P_cf`).

---

## `counterfactual to material`

- **Schema:** `If P_cf, then Q_cf` ⊢ `Either it is not the case that P_ind or Q_ind`, by weak centering. An indicative-if conclusion is refused.
- **Accepted:**

```argcheck-accept counterfactual to material
1. If the match had been struck, then the match would have lit.
2. Therefore, either it is not the case that the match was struck or the match lit. [1]
```

- **Rejected near-miss:**

```argcheck-reject counterfactual to material
1. If the match was struck, then the match lit.
2. Therefore, if the match had been struck, then the match would have lit. [1]
```

- **What it does not cover:** Strengthening an indicative conditional (or `P_ind; Q_ind` via strong centering) into a counterfactual conditional.

---

## `counterfactual consequent conjunction`

- **Schema:** `If P_cf, then Q_cf`; `If P_cf, then R_cf` ⊢ `If P_cf, then Q_cf and R_cf` (agglomeration under a verbatim shared antecedent).
- **Accepted:**

```argcheck-accept counterfactual consequent conjunction
1. If the match had been struck, then the match would have lit.
2. If the match had been struck, then the room would have warmed.
3. Therefore, if the match had been struck, then the match would have lit and the room would have warmed. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject counterfactual consequent conjunction
1. If the match had been struck, then the match would have lit.
2. If the lighter had been lit, then the room would have warmed.
3. Therefore, if the match had been struck, then the match would have lit and the room would have warmed. [1,2]
```

- **What it does not cover:** Different antecedents, antecedent strengthening (`If P had ... and R had ..., then Q would ...`), or counterfactual transitivity.

---

## `counterfactual consequent conjunction elimination`

- **Schema:** `If P_cf, then Q_cf and R_cf` ⊢ `If P_cf, then Q_cf` (or `If P_cf, then R_cf`).
- **Accepted:**

```argcheck-accept counterfactual consequent conjunction elimination
1. If the match had been struck, then the match would have lit and the room would have warmed.
2. Therefore, if the match had been struck, then the match would have lit. [1]
```

- **Rejected near-miss:**

```argcheck-reject counterfactual consequent conjunction elimination
1. If either the match had been struck or the lighter had been lit, then the room would have warmed.
2. Therefore, if the match had been struck, then the room would have warmed. [1]
```

- **What it does not cover:** Simplifying a disjunctive counterfactual antecedent (which is invalid in **VW** counterfactual logic), or extracting from an unscaffolded attitude report.

---

## `counterfactual consequent disjunction introduction`

- **Schema:** `If P_cf, then Q_cf` ⊢ `If P_cf, then either Q_cf or R_cf` (in either disjunct order, when both disjuncts carry `would` counterfactual mood).
- **Accepted:**

```argcheck-accept counterfactual consequent disjunction introduction
1. If the match had been struck, then the match would have lit.
2. Therefore, if the match had been struck, then either the match would have lit or the room would have warmed. [1]
```

- **Rejected near-miss:**

```argcheck-reject counterfactual consequent disjunction introduction
1. If the match had been struck, then the match might have lit.
2. Therefore, if the match had been struck, then either the match would have lit or the room would have warmed. [1]
```

- **What it does not cover:** Upgrading counterfactual `might have` or `could have` to `would have` (v31 permits indicative modal atoms only in ordinary forms, without such an upgrade), or conditional excluded middle (`Either (if P_cf, then Q_cf) or (if P_cf, then not Q_cf)`).

---

## `counterfactual dilemma`

- **Schema:** Constructive, simple, or destructive dilemma combining an indicative disjunction with counterfactual conditionals via weak centering (e.g., `Either P_1_ind or P_2_ind`; `If P_1_cf, then Q_cf`; `If P_2_cf, then Q_cf` ⊢ `Q_ind`).
- **Accepted:**

```argcheck-accept counterfactual dilemma
1. Either the match was struck or the lighter was lit.
2. If the match had been struck, then the room would have warmed.
3. If the lighter had been lit, then the room would have warmed.
4. Therefore, the room warmed. [1,2,3]
```

- **Rejected near-miss:**

```argcheck-reject counterfactual dilemma
1. Either the match was struck or the lighter was lit.
2. If the match had been struck, then the match would have lit.
3. If the lighter had been lit, then the room would have warmed.
4. Therefore, the room warmed. [1,2,3]
```

- **What it does not cover:** Non-matching consequents in a simple dilemma, missing a branch conditional, or irregular verb stems without a bridging premise.

---

## `counterfactual reflexivity`

- **Schema:** `Φ(P_ind)` ⊢ `If P_cf, then P_would` (where `P_cf` and `P_would` map to the same indicative clause occurring in the cited step).
- **Accepted:**

```argcheck-accept counterfactual reflexivity
1. The match was struck.
2. Therefore, if the match had been struck, then the match would have been struck. [1]
```

- **Rejected near-miss:**

```argcheck-reject counterfactual reflexivity
1. The lighter was lit.
2. Therefore, if the match had been struck, then the match would have been struck. [1]
```

- **What it does not cover:** Introducing a reflexive counterfactual whose indicative clause does not occur in a cited premise, or non-matching antecedent and consequent clauses.

---

## `conditional proof`

- **Schema:** Subproof `i..j` starting with `Suppose P.` and ending with `Q.` ⊢ `If P, then Q. [i-j]`.
- **Accepted:**

```argcheck-accept conditional proof
1. If the rain falls, then the street is wet.
2. If the rain falls, then the room is warm.
| 3. Suppose the rain falls.
| 4. Therefore, the street is wet. [1,3]
| 5. Therefore, the room is warm. [2,3]
| 6. Therefore, the street is wet and the room is warm. [4,5]
7. Therefore, if the rain falls, then (the street is wet and the room is warm). [3-6]
```

- **Rejected near-miss:**

```argcheck-reject conditional proof
1. If it rains, then the street is wet.
2. If the street is wet, then the room is warm.
| 3. Suppose it rains.
| 4. Therefore, the street is wet. [1,3]
| 5. Therefore, the room is warm. [2,4]
6. Therefore, if it rains, then it snows. [3-5]
```

- **What it does not cover:** Discharging a subproof into a counterfactual `would` conditional (antecedent strengthening fails for counterfactuals), citing individual lines inside a closed subproof, or citing a partial range instead of the whole open-to-close block `[i-j]`.

---

## `reductio`

- **Schema:** Subproof `i..j` starting with `Suppose P.` and ending with `contradiction.` ⊢ `It is not the case that P. [i-j]` (and classical `Suppose it is not the case that P.` ... `contradiction.` ⊢ `P. [i-j]`).
- **Accepted:**

```argcheck-accept reductio
1. It is not the case that rain falls.
| 2. Suppose rain falls.
| 3. Therefore, contradiction. [1,2]
4. Therefore, it is not the case that rain falls. [2-3]
```

- **Rejected near-miss:**

```argcheck-reject reductio
| 1. Suppose it rains.
| 2. Therefore, it rains. [1]
3. Therefore, it is not the case that it rains. [1-2]
```

- **What it does not cover:** Subproofs whose final line is not `contradiction`, or extra uncited ranges/premises attached to the discharge step.

---

## `proof by cases`

- **Schema:** `Either P_1 or ... or P_n`; subproofs `i_1..j_1` (`Suppose P_1.` ... `R.`) through `i_n..j_n` (`Suppose P_n.` ... `R.`) ⊢ `R. [d,i_1-j_1,...,i_n-j_n]`.
- **Accepted:**

```argcheck-accept proof by cases
1. Either the rain falls or the snow falls.
2. If the rain falls, then the street is wet.
3. If the snow falls, then the street is wet.
| 4. Suppose the rain falls.
| 5. Therefore, the street is wet. [2,4]
| 6. Suppose the snow falls.
| 7. Therefore, the street is wet. [3,6]
8. Therefore, the street is wet. [1,4-5,6-7]
```

- **Rejected near-miss:**

```argcheck-reject proof by cases
1. Either it rains or it snows.
2. If it rains, then the street is wet.
3. If it snows, then the road is icy.
| 4. Suppose it rains.
| 5. Therefore, the street is wet. [2,4]
| 6. Suppose it snows.
| 7. Therefore, the road is icy. [3,6]
8. Therefore, the street is wet. [1,4-5,6-7]
```

- **What it does not cover:** Branches ending in different conclusions, omitting a disjunct's subproof, or citing a step inside a sibling subproof.

---

## `universal generalization`

- **Schema:** Subproof `i..j` starting with `Let c be an arbitrary A.` (for fresh `c`) and ending with `c is B.` ⊢ `Every A is B. [i-j]`.
- **Accepted:**

This example is accepted by the narrowed v47 ambiguity boundaries.

```argcheck-accept universal generalization
1. Every man is mortal.
| 2. Let a be an arbitrary man.
| 3. Therefore, a is mortal. [1,2]
4. Therefore, every man is mortal. [2-3]
```

- **Rejected near-miss:**

```argcheck-reject universal generalization
1. Every man is mortal.
| 2. Let a be an arbitrary man.
| 3. Therefore, a is mortal. [1,2]
4. Therefore, a is mortal. [2-3]
```

- **What it does not cover:** Eigenname `c` occurring in any outer in-scope premise/assumption or escaping into the discharged conclusion, case mismatch (`a` vs `A`), or relational conclusions (handled by `relational universal generalization` or `FOL universal generalization`).

---

## `existential elimination`

- **Schema:** `Some A is B`; subproof `i..j` starting with `Suppose c is an A and c is B.` (for fresh `c`) and ending with `c`-free `Q.` ⊢ `Q. [k,i-j]`.
- **Valid form, refused by v44 strict grammar (`eg.name_witness`):**

```argcheck-refused eg.name_witness | state the existential claim as its own premise | existential elimination
1. Some man is mortal.
| 2. Suppose a is a man and a is mortal.
| 3. Therefore, a is mortal. [2]
| 4. Therefore, something is mortal. [3]
5. Therefore, something is mortal. [1,2-4]
```

- **Rejected near-miss:**

```argcheck-reject existential elimination
1. Some man is mortal.
| 2. Suppose a is a man and a is mortal.
| 3. Therefore, a is mortal. [2]
4. Therefore, a is mortal. [1,2-3]
```

- **What it does not cover:** Witness name `c` escaping into the conclusion `Q`, reusing a non-fresh name already in scope, or assuming extra facts about `c` beyond the existential premise.

---

## `relational universal generalization`

- **Schema:** Subproof `i..j` starting with `Let c be an arbitrary A.` (for fresh `c`) and ending with relational `R(..., c, ...).` ⊢ `R(..., every A, ...). [i-j]`.
- **Accepted:**

```argcheck-accept relational universal generalization
1. Every student admires every teacher.
| 2. Let b be an arbitrary student.
| 3. Therefore, b admires every teacher. [1,2]
4. Therefore, every student admires every teacher. [2-3]
```

- **Rejected near-miss:**

```argcheck-reject relational universal generalization
1. b admires every teacher.
| 2. Let b be an arbitrary student.
| 3. Therefore, b admires every teacher. [1]
4. Therefore, every student admires every teacher. [2-3]
```

- **What it does not cover:** Non-fresh eigennames, case changes on the eigenname inside the subproof, or strengthening scope so an inner existential improperly takes wide scope over `every A`.

---

## `relational existential elimination`

- **Schema:** `R(..., some A, ...)`; subproof `i..j` starting with `Suppose c is an A and R(..., c, ...).` (for fresh `c`) and ending with `c`-free `Q.` ⊢ `Q. [k,i-j]`.
- **Valid form, refused by v44 strict grammar (`scope.clause_start`):**

```argcheck-refused scope.clause_start | move the operator into each clause | relational existential elimination
1. Some student admires Bob.
| 2. Suppose c is a student and c admires Bob.
| 3. Therefore, c is a student. [2]
| 4. Therefore, c admires Bob. [2]
| 5. Therefore, some student admires Bob. [4,3]
6. Therefore, some student admires Bob. [1,2-5]
```

- **Rejected near-miss:**

```argcheck-reject relational existential elimination
1. Some student admires Bob.
| 2. Suppose c is a student and c admires Bob.
| 3. Therefore, c admires Bob. [2]
4. Therefore, c admires Bob. [1,2-3]
```

- **What it does not cover:** Witness name `c` escaping into `Q`, non-fresh witness names, or eliminating an inner existential that sits beneath a universal quantifier without first instantiating the outer universal.

---

## `property abstraction`

- **Schema:** `a is F` ⊢ `a has the property of being F` (and under outer `It is not the case that ...`).
- **Accepted:**

```argcheck-accept property abstraction
1. Socrates is wise.
2. Therefore, Socrates has the property of being wise. [1]
```

- **Rejected near-miss:**

```argcheck-reject property abstraction
1. Socrates is wise.
2. Therefore, Socrates has the property of being intelligent. [1]
```

- **What it does not cover:** Predicate paraphrase, non-copular verb predicates (`Superman flies` to `being flying`), quantified or higher-order bearers (`Every man`, `The property of being wise`), or rewriting inside conditionals, modals, or belief reports.

---

## `property concretion`

- **Schema:** `a has the property of being F` ⊢ `a is F` (and under outer `It is not the case that ...`).
- **Accepted:**

```argcheck-accept property concretion
1. Socrates has the property of being wise.
2. Therefore, Socrates is wise. [1]
```

- **Rejected near-miss:**

```argcheck-reject property concretion
1. Socrates has the property of being wise.
2. Therefore, Plato is wise. [1]
```

- **What it does not cover:** Changing the bearer, paraphrasing `F`, quantified bearers, or concreting below modal, conditional, or attitude operators.

---

## `property instantiation`

- **Schema:** `a has every property that b has`; `b has the property of being F` ⊢ `a has the property of being F`.
- **Accepted:**

```argcheck-accept property instantiation
1. Socrates has every property that Plato has.
2. Plato has the property of being wise.
3. Therefore, Socrates has the property of being wise. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject property instantiation
1. Socrates has every property that Plato has.
2. Socrates has the property of being wise.
3. Therefore, Plato has the property of being wise. [1,2]
```

- **What it does not cover:** Reversing the inclusion direction (`Socrates` to `Plato`), unabstracted `Plato is wise` without `the property of being ...`, or substituting names inside an opaque `such that ... believes that ...` predicate.

---

## `property existential`

- **Schema:** `a has the property of being F` ⊢ `a has some property`.
- **Accepted:**

```argcheck-accept property existential
1. Socrates has the property of being wise.
2. Therefore, Socrates has some property. [1]
```

- **Rejected near-miss:**

```argcheck-reject property existential
1. It is not the case that Socrates has the property of being wise.
2. Therefore, Socrates has some property. [1]
```

- **What it does not cover:** Negated property possession, changing the bearer, or quantified subjects (`Every man`).

---

## `shared property`

- **Schema:** `a has the property of being F`; `b has the property of being F` ⊢ `a shares some property with b`.
- **Accepted:**

```argcheck-accept shared property
1. Socrates has the property of being wise.
2. Plato has the property of being wise.
3. Therefore, Socrates shares some property with Plato. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject shared property
1. Socrates has the property of being wise.
2. Plato has the property of being just.
3. Therefore, Socrates shares some property with Plato. [1,2]
```

- **What it does not cover:** Non-identical predicates (`wise` vs `just`), quantified bearers, or unabstracted copular premises (`Socrates is wise`).

---

## `indiscernibility of identicals`

- **Schema:** `a is identical to b` ⊢ `a has every property that b has` (Leibniz's law).
- **Accepted:**

```argcheck-accept indiscernibility of identicals
1. Socrates is identical to Plato.
2. Therefore, Socrates has every property that Plato has. [1]
```

- **Rejected near-miss:**

```argcheck-reject indiscernibility of identicals
1. It is not the case that Socrates is identical to Plato.
2. Therefore, Socrates has every property that Plato has. [1]
```

- **What it does not cover:** Negated identity, bare `"is"` in place of `is identical to`, or quantified/higher-order terms as bearers. (Note: the converse — identity of indiscernibles — is derivable in multiple steps via `identity reflexivity`, `property abstraction`, `property instantiation`, and `property concretion`, not assumed as a primitive one-step rule.)

---

## `property generalization`

- **Schema:** Subproof `i..j` starting with `Let P be an arbitrary property that b has.` (for fresh `P`) and ending with `a has P.` ⊢ `a has every property that b has. [i-j]`.
- **Valid form, refused by v44 strict grammar (`identity.constant_sides`):**

```argcheck-refused identity.constant_sides | name the thing | property generalization
1. Zorvan is identical to Plato.
| 2. Let P be an arbitrary property that Plato has.
| 3. Therefore, Zorvan has P. [1,2]
4. Therefore, Zorvan has every property that Plato has. [2-3]
```

- **Rejected near-miss:**

```argcheck-reject property generalization
1. Socrates is identical to Plato.
| 2. Let P be an arbitrary property that Plato has.
| 3. Therefore, Socrates has P. [1,2]
4. Therefore, Aristotle has every property that Plato has. [2-3]
```

- **What it does not cover:** Non-fresh property eigennames, `P` escaping into the conclusion, case changes (`P` vs `p`), or general mathematical induction.

---

## `property instantiation (arbitrary property)`

- **Schema:** `a has every property that b has`; `b has P` (or `Let P be an arbitrary property that b has`) ⊢ `a has P` (inside the open scope of `Let P be an arbitrary property ...`).
- **Accepted:**

```argcheck-accept property instantiation (arbitrary property)
1. Plato has every property that Socrates has.
2. Aristotle has every property that Plato has.
| 3. Let P be an arbitrary property that Socrates has.
| 4. Therefore, Plato has P. [1,3]
| 5. Therefore, Aristotle has P. [2,4]
6. Therefore, Aristotle has every property that Socrates has. [3-5]
```

- **Rejected near-miss:**

```argcheck-reject property instantiation (arbitrary property)
1. Plato has every property that Socrates has.
2. Socrates has P.
3. Therefore, Plato has P. [1,2]
```

- **What it does not cover:** Untyped nouns (`Socrates has courage`) or property letters `P` used outside an open `Let P be an arbitrary property ...` subproof.

---

## `distinguishing property`

- **Schema:** `a has the property of being F` (or in-scope arbitrary property `P`); `It is not the case that b has the property of being F` (or `P`) ⊢ `a has some property that b lacks`.
- **Accepted:**

```argcheck-accept distinguishing property
1. Socrates has the property of being wise.
2. It is not the case that Plato has the property of being wise.
3. Therefore, Socrates has some property that Plato lacks. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject distinguishing property
1. Socrates has the property of being wise.
2. It is not the case that Plato has the property of being wise.
3. Therefore, Plato has some property that Socrates lacks. [1,2]
```

- **What it does not cover:** Reversing who has and who lacks the property, alternate phrasings such as `that Plato does not have`, mismatched predicates, or untyped nouns.

---

## `distinguishing property nonidentity`

- **Schema:** `a has some property that b lacks` ⊢ `It is not the case that a is identical to b`.
- **Accepted example:**

```argcheck-accept distinguishing property nonidentity
1. Socrates has some property that Plato lacks.
2. Therefore, it is not the case that Socrates is identical to Plato. [1]
```

- **Rejected near-miss:**

```argcheck-reject distinguishing property nonidentity
1. Socrates has some property that Plato lacks.
2. Therefore, it is not the case that Socrates is identical to Aristotle. [1]
```

- **What it does not cover:** Concluding positive identity, changing either individual bearer, or modal lifting (`Necessarily, ...`).

---

## `distinguishing property non-inclusion`

- **Schema:** `a has some property that b lacks` ⊢ `It is not the case that b has every property that a has`.
- **Accepted:**

```argcheck-accept distinguishing property non-inclusion
1. Socrates has some property that Plato lacks.
2. Therefore, it is not the case that Plato has every property that Socrates has. [1]
```

- **Rejected near-miss:**

```argcheck-reject distinguishing property non-inclusion
1. Socrates has some property that Plato lacks.
2. Therefore, it is not the case that Socrates has every property that Plato has. [1]
```

- **What it does not cover:** Reversing the inclusion direction (`Socrates` may still have every property that `Plato` has), or quantified bearers.

---

## `relative clause inference`

- **Schema:** Single-level `that` / `who` / `which` relative-clause introduction, elimination, universal instantiation, existential introduction, and negative instantiation (e.g., `Every A who R b is P`; `c is an A`; `c R b` ⊢ `c is P`, and `c is an A that b R` ⊣⊢ `c is an A` + `b R c`).
- **Accepted:**

```argcheck-accept relative clause inference
1. Every reader who admires Pat is active.
2. Robin is a reader.
3. Robin admires Pat.
4. Therefore, Robin is active. [1,2,3]
```

- **Rejected near-miss:**

```argcheck-reject relative clause inference
1. Every reader who admires Pat is active.
2. Robin is a reader.
3. Pat admires Robin.
4. Therefore, Robin is active. [1,2,3]
```

- **What it does not cover:** Swapped subject/object gaps (`Pat admires Robin` vs `Robin admires Pat`), omitting either the class premise or the relation premise, or unexpanded nested relative clauses (`a reader who visits a hero that Sam admires`; decompose with `is such that` or explicit FOL).

---

## `FOL reiteration`

- **Schema:** `Φ` ⊢ `Φ'` (up to bound-variable alpha-equivalence in explicit-variable first-order logic).
- **Accepted:**

```argcheck-accept FOL reiteration
1. every x is such that (x is red).
2. Therefore, every y is such that (y is red). [1]
```

- **Rejected near-miss:**

```argcheck-reject FOL reiteration
1. every x is such that (x is red).
2. Therefore, every x is such that (x is blue). [1]
```

- **What it does not cover:** Changing predicate symbols, unbound single-letter variables (`every x1 is such that (x2 is red)`), or shadowing an outer variable with the same binder name.

---

## `FOL conjunction introduction`

- **Schema:** `Φ`; `Ψ` ⊢ `(Φ) and (Ψ)` (when explicit-variable FOL is active).
- **Valid form, refused by v44 strict grammar (`scope.clause_start`; lowercase constant or letter eigenvariable is not name evidence):**

```argcheck-refused scope.clause_start | move the operator into each clause | FOL conjunction introduction
1. every x is such that (x is red).
2. alice is blue.
3. Therefore, (every x is such that (x is red)) and (alice is blue). [1,2]
```

- **Rejected near-miss:**

```argcheck-reject FOL conjunction introduction
1. every x is such that (x is red).
2. alice is blue.
3. Therefore, (every x is such that (x is red)) and (blair is blue). [1,2]
```

- **What it does not cover:** Three-or-more-premise conjunction in a single `FOL` step (chain binary steps), unparenthesized compound scopes, or mismatched conjuncts.

---

## `FOL conjunction elimination`

- **Schema:** `(Φ) and (Ψ)` ⊢ `Φ` (or `Ψ`).
- **Valid form, refused by v44 strict grammar (`scope.clause_start`; lowercase constant or letter eigenvariable is not name evidence):**

```argcheck-refused scope.clause_start | move the operator into each clause | FOL conjunction elimination
1. (every x is such that (x is red)) and (alice is blue).
2. Therefore, every x is such that (x is red). [1]
```

- **Rejected near-miss:**

```argcheck-reject FOL conjunction elimination
1. (every x is such that (x is red)) and (alice is blue).
2. Therefore, some x is such that (x is red). [1]
```

- **What it does not cover:** Weakening a conjunct while eliminating it (`every` to `some`), or extracting a conjunct from underneath an outer quantifier without first instantiating the quantifier.

---

## `FOL disjunction introduction`

- **Schema:** `Φ` ⊢ `either (Φ) or (Ψ)` (or `either (Ψ) or (Φ)`).
- **Valid form, refused by v44 strict grammar (`scope.clause_start`; lowercase constant or letter eigenvariable is not name evidence):**

```argcheck-refused scope.clause_start | move the operator into each clause | FOL disjunction introduction
1. every x is such that (x is red).
2. Therefore, either (every x is such that (x is red)) or (alice is blue). [1]
```

- **Rejected near-miss:**

```argcheck-reject FOL disjunction introduction
1. every x is such that (x is red).
2. Therefore, either (some x is such that (x is red)) or (alice is blue). [1]
```

- **What it does not cover:** Introducing a disjunction where neither disjunct is alpha-equivalent to the cited premise, or introducing an unbound variable in the added disjunct.

---

## `FOL modus ponens`

- **Schema:** `if (Φ) then (Ψ)`; `Φ` ⊢ `Ψ`.
- **Accepted:**

```argcheck-accept FOL modus ponens
1. if (every x is such that (x is red)) then (alice is blue).
2. every x is such that (x is red).
3. Therefore, alice is blue. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject FOL modus ponens
1. if (every x is such that (x is red)) then (alice is blue).
2. alice is blue.
3. Therefore, every x is such that (x is red). [1,2]
```

- **What it does not cover:** Affirming the consequent, modus tollens in one step on explicit-variable formulas (derive via `FOL reductio` + `FOL modus ponens`), or unparenthesized compound scopes.

---

## `FOL contradiction introduction`

- **Schema:** `Φ`; `it is not the case that (Φ)` ⊢ `contradiction`.
- **Accepted:**

```argcheck-accept FOL contradiction introduction
1. every x is such that (x is red).
2. it is not the case that (every x is such that (x is red)).
3. Therefore, contradiction. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject FOL contradiction introduction
1. every x is such that (x is red).
2. it is not the case that (some x is such that (x is red)).
3. Therefore, contradiction. [1,2]
```

- **What it does not cover:** Non-alpha-equivalent formulas (`every x` vs `some x`), or negating only the inner matrix instead of the whole formula without first instantiating.

---

## `FOL contradiction elimination`

- **Schema:** `contradiction` ⊢ `Φ` (ex falso quodlibet for any well-formed closed FOL formula `Φ`).
- **Accepted:**

```argcheck-accept FOL contradiction elimination
1. every x is such that (x is red).
2. it is not the case that (every x is such that (x is red)).
3. Therefore, contradiction. [1,2]
4. Therefore, some y is such that (y is blue). [3]
```

- **Rejected near-miss:**

```argcheck-reject FOL contradiction elimination
1. it is not the case that (every x is such that (x is red)).
2. Therefore, some y is such that (y is blue). [1]
```

- **What it does not cover:** Citing a negated formula rather than `contradiction`, or concluding an open formula with an unbound variable.

---

## `FOL double negation`

- **Schema:** `it is not the case that (it is not the case that (Φ))` ⊢ `Φ`.
- **Accepted:**

```argcheck-accept FOL double negation
1. it is not the case that (it is not the case that (every x is such that (x is red))).
2. Therefore, every x is such that (x is red). [1]
```

- **Rejected near-miss:**

```argcheck-reject FOL double negation
1. it is not the case that (every x is such that (x is red)).
2. Therefore, every x is such that (x is red). [1]
```

- **What it does not cover:** Removing a single negation, or eliminating double negation buried inside a quantifier body without instantiating and re-generalizing.

---

## `FOL double negation introduction`

- **Schema:** `Φ` ⊢ `it is not the case that (it is not the case that (Φ))`.
- **Accepted:**

```argcheck-accept FOL double negation introduction
1. every x is such that (x is red).
2. Therefore, it is not the case that (it is not the case that (every x is such that (x is red))). [1]
```

- **Rejected near-miss:**

```argcheck-reject FOL double negation introduction
1. every x is such that (x is red).
2. Therefore, it is not the case that (every x is such that (x is red)). [1]
```

- **What it does not cover:** Single negation, or wrapping only a subformula rather than the whole cited formula.

---

## `FOL biconditional introduction`

- **Schema:** `if (Φ) then (Ψ)`; `if (Ψ) then (Φ)` ⊢ `(Φ) if and only if (Ψ)`.
- **Accepted:**

```argcheck-accept FOL biconditional introduction
1. if (every x is such that (x is red)) then (alice is blue).
2. if (alice is blue) then (every x is such that (x is red)).
3. Therefore, (every x is such that (x is red)) if and only if (alice is blue). [1,2]
```

- **Rejected near-miss:**

```argcheck-reject FOL biconditional introduction
1. if (every x is such that (x is red)) then (alice is blue).
2. Therefore, (every x is such that (x is red)) if and only if (alice is blue). [1]
```

- **What it does not cover:** Supplying only one direction, or unparenthesized compound sides around `if and only if`.

---

## `FOL biconditional elimination`

- **Schema:** `(Φ) if and only if (Ψ)` ⊢ `if (Φ) then (Ψ)` (or `if (Ψ) then (Φ)`).
- **Accepted:**

```argcheck-accept FOL biconditional elimination
1. (every x is such that (x is red)) if and only if (alice is blue).
2. Therefore, if (every x is such that (x is red)) then (alice is blue). [1]
```

- **Rejected near-miss:**

```argcheck-reject FOL biconditional elimination
1. (every x is such that (x is red)) if and only if (alice is blue).
2. Therefore, (every x is such that (x is red)) and (alice is blue). [1]
```

- **What it does not cover:** Direct biconditional detachment in a single step on explicit-variable formulas (eliminate to `if (...) then (...)` first, then apply `FOL modus ponens`).

---

## `FOL universal instantiation`

- **Schema:** `every v is such that (Φ(v))` ⊢ `Φ(c)` (for any closed constant name `c`; note `no v is such that (Φ(v))` parses as `every v is such that (it is not the case that (Φ(v)))`).
- **Accepted:**

```argcheck-accept FOL universal instantiation
1. every x is such that (some y is such that (x admires y)).
2. Therefore, some y is such that (alice admires y). [1]
```

- **Rejected near-miss:**

```argcheck-reject FOL universal instantiation
1. every x is such that (x is red).
2. Therefore, x is red. [1]
```

- **What it does not cover:** Instantiating with a bare variable token (`x`, `y`, `x1` — write a multi-letter constant such as `alice` or `witness`, or `name{x}`), or instantiating two nested binders in a single step.

---

## `FOL existential introduction`

- **Schema:** `Φ(c)` ⊢ `some v is such that (Φ(v))` (where replacing `v` by `c` in `Φ(v)` yields `Φ(c)`, allowing selective replacement of some or all occurrences of `c`).
- **Valid form, currently refused with structured rule `eg.name_witness`:**

```argcheck-refused eg.name_witness | bind variables inside is such that | FOL existential introduction
1. alice admires alice.
2. Therefore, some x is such that (x admires alice). [1]
```

- **Rejected near-miss:**

```argcheck-reject FOL existential introduction
1. alice admires blair.
2. Therefore, every x is such that (x admires blair). [1]
```

- **What it does not cover:** Universal strengthening from a ground instance, introducing two existential binders in one step, or function symbols (`f(x)`).

---

## `FOL identity reflexivity`

- **Schema:** `Ψ(c)` ⊢ `c is identical to c` (when `c` occurs as a constant in the cited FOL premise).
- **Valid form, refused by v44 strict grammar (`identity.constant_sides`; lowercase constant or letter eigenvariable is not name evidence):**

```argcheck-refused identity.constant_sides | name the thing | FOL identity reflexivity
1. (every x is such that (x is red)) and (alice is red).
2. Therefore, alice is identical to alice. [1]
```

- **Rejected near-miss:**

```argcheck-reject FOL identity reflexivity
1. (every x is such that (x is red)) and (alice is red).
2. Therefore, blair is identical to blair. [1]
```

- **What it does not cover:** Reflexive identity for a constant absent from the cited step (unless inside an open `Let c be arbitrary.` subproof, where citing the declaration step supplies `c is identical to c`).

---

## `FOL identity substitution`

- **Schema:** `a is identical to b`; `Φ(a)` ⊢ `Φ(a/b)` (replacing one or more free occurrences of `a` with `b`, or `b` with `a`, including inside quantifier scopes), where every replaced occurrence is in a safe position (see "Identity substitution: safe positions" below).
- **Valid form, refused by v44 strict grammar (`identity.constant_sides`; lowercase constant or letter eigenvariable is not name evidence):**

```argcheck-refused identity.constant_sides | name the thing | FOL identity substitution
1. alice is identical to blair.
2. every x is such that (alice admires x).
3. Therefore, every x is such that (blair admires x). [1,2]
```

- **Rejected near-miss:**

```argcheck-reject FOL identity substitution
1. alice is identical to blair.
2. every x is such that (alice admires x).
3. Therefore, every x is such that (casey admires x). [1,2]
```

```argcheck-reject FOL identity substitution
1. alice is identical to blair.
2. every x is such that (x admires alice).
3. Therefore, every x is such that (x admires blair). [1,2]
```

- **What it does not cover:** Zero replacements (`Φ(a)` unchanged; use `FOL reiteration`), bare `"is"` instead of `is identical to`, or substituting non-identical constants.

### Identity substitution: safe positions (v35.0)

Identity substitution is certified only in known-safe positions, an allowlist
rather than a list of opaque verbs:

- in identity sentences (`A is identical to B`, so identity chains work);
- where every replaced occurrence is the grammatical subject of a plain clause:
  the start of the sentence, or of a clause after `if`, `then`, `and`, `or`,
  `it is (not) the case that`, `such that` or an opening parenthesis. A proper
  name stays substitutable as the subject of a modal sentence (`Superman can
  fly` gives `Clark can fly`).

Every other position is not certified: objects of verbs (`Lois is looking for
Superman`, `Lois admires Superman`, `Lois kissed Superman`), passives (`is
admired by`) and raising forms (`is believed to`, `is said to`), and anything
inside a that-clause. The message names the reason. If such a step is sound,
state it as a premise.

```argcheck-refused identity.constant_sides | name the thing | identity substitution
1. Superman can fly.
2. Superman is identical to Clark.
3. Therefore, Clark can fly. [1,2]
```

```argcheck-reject identity substitution
1. Lois is looking for Superman.
2. Superman is identical to Clark.
3. Therefore, Lois is looking for Clark. [1,2]
```

```argcheck-reject identity substitution
1. Superman is admired by Lois.
2. Superman is identical to Clark.
3. Therefore, Clark is admired by Lois. [1,2]
```

---

## `FOL conditional proof`

- **Schema:** Subproof `i..j` starting with `Suppose Φ.` and ending with `Ψ.` ⊢ `if (Φ) then (Ψ). [i-j]`.
- **Accepted:**

```argcheck-accept FOL conditional proof
| 1. Suppose every x is such that (x is red).
| 2. Therefore, alice is red. [1]
3. Therefore, if (every x is such that (x is red)) then (alice is red). [1-2]
```

- **Rejected near-miss:**

```argcheck-reject FOL conditional proof
| 1. Suppose every x is such that (x is red).
| 2. Therefore, alice is red. [1]
3. Therefore, if (every x is such that (x is red)) then (blair is red). [1-2]
```

- **What it does not cover:** Mismatched antecedent or consequent formulas, or extra cited steps alongside the `[i-j]` range.

---

## `FOL reductio`

- **Schema:** Subproof `i..j` starting with `Suppose Φ.` and ending with `contradiction.` ⊢ `it is not the case that (Φ). [i-j]` (and classical `Suppose it is not the case that (Φ).` ... `contradiction.` ⊢ `Φ. [i-j]`).
- **Accepted:**

```argcheck-accept FOL reductio
1. it is not the case that (every x is such that (x is red)).
| 2. Suppose every x is such that (x is red).
| 3. Therefore, contradiction. [1,2]
4. Therefore, it is not the case that (every x is such that (x is red)). [2-3]
```

- **Rejected near-miss:**

```argcheck-reject FOL reductio
| 1. Suppose every x is such that (x is red).
| 2. Therefore, alice is red. [1]
3. Therefore, it is not the case that (every x is such that (x is red)). [1-2]
```

- **What it does not cover:** Subproofs not ending in `contradiction`, or citing extra premises on the discharge line.

---

## `FOL universal generalization`

- **Schema:** Subproof `i..j` starting with unrestricted `Let c be arbitrary.` (for fresh `c`) and ending with `Φ(c).` ⊢ `every v is such that (Φ(v)). [i-j]`.
- **Accepted:**

```argcheck-accept FOL universal generalization
1. every x is such that (x is red).
| 2. Let witness be arbitrary.
| 3. Therefore, witness is red. [1]
4. Therefore, every x is such that (x is red). [2-3]
```

- **Rejected near-miss:**

```argcheck-reject FOL universal generalization
1. (every x is such that (x is blue)) and (witness is red).
| 2. Let witness be arbitrary.
| 3. Therefore, witness is red. [1]
4. Therefore, every x is such that (x is red). [2-3]
```

- **What it does not cover:** Non-fresh eigennames occurring in outer active steps or in the conclusion, or restricted `Let c be an arbitrary A.` declarations when discharging an unrestricted `every x is such that ...` quantifier.

---

## `FOL existential elimination`

- **Schema:** `some v is such that (Φ(v))`; subproof `i..j` starting with `Suppose Φ(c).` (for fresh `c`) and ending with `c`-free `Ψ.` ⊢ `Ψ. [k,i-j]`.
- **Valid form, refused by v44 strict grammar (`scope.clause_start`; lowercase constant or letter eigenvariable is not name evidence):**

```argcheck-refused scope.clause_start | move the operator into each clause | FOL existential elimination
1. some x is such that ((x is red) and (some y is such that (y is blue))).
| 2. Suppose (witness is red) and (some y is such that (y is blue)).
| 3. Therefore, some y is such that (y is blue). [2]
4. Therefore, some y is such that (y is blue). [1,2-3]
```

- **Rejected near-miss:**

```argcheck-reject FOL existential elimination
1. some x is such that (x is red).
| 2. Suppose witness is red.
| 3. Therefore, witness is red. [2]
4. Therefore, witness is red. [1,2-3]
```

- **What it does not cover:** Witness constant `c` escaping into the conclusion `Ψ`, reusing a constant already in scope, or assuming extra conjuncts about `c` not licensed by `Φ(v)`.

---

## `FOL proof by cases`

- **Schema:** `either (Φ) or (Ψ)`; subproof `i_1..j_1` (`Suppose Φ.` ... `Ω.`) and subproof `i_2..j_2` (`Suppose Ψ.` ... `Ω.`) ⊢ `Ω. [d,i_1-j_1,i_2-j_2]`.
- **Accepted:**

```argcheck-accept FOL proof by cases
1. either (every x is such that (x is red)) or (every x is such that (x is blue)).
2. if (every x is such that (x is red)) then (some y is such that (y is green)).
3. if (every x is such that (x is blue)) then (some y is such that (y is green)).
| 4. Suppose every x is such that (x is red).
| 5. Therefore, some y is such that (y is green). [2,4]
| 6. Suppose every x is such that (x is blue).
| 7. Therefore, some y is such that (y is green). [3,6]
8. Therefore, some y is such that (y is green). [1,4-5,6-7]
```

- **Rejected near-miss:**

```argcheck-reject FOL proof by cases
1. either (every x is such that (x is red)) or (every x is such that (x is blue)).
2. if (every x is such that (x is red)) then (some y is such that (y is green)).
3. if (every x is such that (x is blue)) then (some y is such that (y is yellow)).
| 4. Suppose every x is such that (x is red).
| 5. Therefore, some y is such that (y is green). [2,4]
| 6. Suppose every x is such that (x is blue).
| 7. Therefore, some y is such that (y is yellow). [3,6]
8. Therefore, some y is such that (y is green). [1,4-5,6-7]
```

- **What it does not cover:** Branches ending in non-equivalent formulas, or three-way disjunctions without nested binary `either (...) or (...)` elimination.

---

## `notation equivalence`

- **Schema:** `S_readable` ⊣⊢ `S_FOL` (one-step bidirectional conversion between a single-reading controlled-English sentence and its canonical explicit-variable FOL rendering).
- **Accepted:**

```argcheck-accept notation equivalence
1. Some student is red.
2. Therefore, some x is such that ((x is student) and (x is red)). [1]
```

- **Rejected near-miss:**

```argcheck-reject notation equivalence
1. Every student admires some teacher.
2. Therefore, every x is such that (if (x is student) then (some y is such that ((y is teacher) and (x admires y)))). [1]
```

- **What it does not cover:** Multi-reading scope-ambiguous sentences (`Every student admires some teacher`, `Every student is red and alice is blue` — disambiguate with `is such that` first), or modal, counterfactual, and typed-property sentences outside FOL.

---

## `counting definition`

- **Schema:** Definitional equivalences and direct FOL consequences of bounded cardinality expansions (`1`–`5` / `one`–`five`, `at least`, `at most`, `exactly`, `only a is F`, and `no F other than a ...`).
- **Accepted:**

This example is accepted by the narrowed v47 ambiguity boundaries.

```argcheck-accept counting definition
1. At least one lab is red.
2. Therefore, at least 1 lab is red. [1]
```

- **Rejected near-miss:**

```argcheck-reject counting definition
1. At least one lab is red.
2. Therefore, at most one lab is red. [1]
```

- **What it does not cover:** Counts outside `1`–`5` (`zero`, `0`, `6`, `six` and higher are rejected with a bound diagnostic), proportional quantifiers (`most`, `many`, `few`), or `at least n` entailing `at most n`.

---

## `counting introduction`

- **Schema:** `At least n F ...`; `At most n F ...` ⊢ `Exactly n F ...` (`1 <= n <= 5`, over matching counted predicates).
- **Accepted:**

This example is accepted by the narrowed v47 ambiguity boundaries.

```argcheck-accept counting introduction
1. At least 1 lab that visits Blair admires Casey.
2. At most 1 lab that visits Blair admires Casey.
3. Therefore, exactly 1 lab that admires Casey visits Blair. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject counting introduction
1. At least 1 lab is red.
2. At most 1 lab is red.
3. Therefore, exactly 2 labs are red. [1,2]
```

- **What it does not cover:** Mismatched bounds (`1` vs `2`), counts above `5`, or non-equivalent restrictor/predicate clauses. (Note: when the premise and conclusion bodies are already syntactically identical without conjunct reordering, the step may be certified directly as `counting definition`.)

---

## `counting elimination`

- **Schema:** `Exactly n F ...` ⊢ `At least n F ...` (or `At most n F ...`, for `1 <= n <= 5`).
- **Accepted:**

This example is accepted by the narrowed v47 ambiguity boundaries.

```argcheck-accept counting elimination
1. Exactly 1 lab that visits Blair admires Casey.
2. Therefore, at least 1 lab that admires Casey visits Blair. [1]
```

- **Rejected near-miss:**

```argcheck-reject counting elimination
1. Exactly 2 labs are red.
2. Therefore, at least 3 labs are red. [1]
```

- **What it does not cover:** Strengthening `Exactly n` to `At least (n+1)` or `At most (n-1)`, or counts above `5`. (As with `counting introduction`, identical-body projections may be reported as `counting definition`.)

---

## `counting contradiction`

- **Schema:** `At least m F ...`; `At most n F ...` ⊢ `contradiction` (where `1 <= n < m <= 5`).
- **Accepted:**

This historical inference example is refused in v47 by `amb.collective-plural`; choose an explicit reading using that rule’s rewrites below.

```argcheck-refused amb.collective-plural | amb.collective-plural | counting contradiction
1. At least 4 labs are red.
2. At most 2 labs are red.
3. Therefore, contradiction. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject counting contradiction
1. At least 1 lab is red.
2. At most 1 lab is red.
3. Therefore, contradiction. [1,2]
```

- **What it does not cover:** Compatible bounds (`m <= n`), mismatched counted predicates, or counts above `5`. (Note: adjacent `m = n + 1` clashes with identical bodies may be reported as `counting definition` because `At most n` expands directly to the negation of `At least (n+1)`.)

---

## `counting uniqueness`

- **Schema:** `Exactly one F P` (or `At most one F P`); `a is an F and a P` (or separate cited ground premises `a is an F`; `a P`) ⊢ `No F other than a P`.
- **Accepted:**

This example is accepted by the narrowed v47 ambiguity boundaries.

```argcheck-accept counting uniqueness
1. Exactly one student admires Blair.
2. Ada is a student and Ada admires Blair.
3. Therefore, no student other than Ada admires Blair. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject counting uniqueness
1. Exactly one person wrote Waverley.
2. Scott wrote Waverley.
3. Therefore, no person other than Scott wrote Waverley. [1,2]
```

- **What it does not cover:** Omitting the class-membership premise (`Scott is a person` is required alongside `Scott wrote Waverley`; otherwise `Scott` could be a non-person while some person also wrote Waverley), or counts greater than `1`.

---

## `counting subset`

- **Schema:** `At least m F R`; `At most n F that R is P` ⊢ `Some F that R is not P` (pigeonhole / subset difference for `1 <= n < m <= 5`).
- **Valid form, currently refused with structured rule `term.inflection_verbatim`:**

```argcheck-refused term.inflection_verbatim | state the existential claim as its own premise | counting subset
1. At least two labs signed the pledge.
2. At most one lab that signed the pledge is red.
3. Therefore, some lab that signed the pledge is not red. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject counting subset
1. At least two labs signed the pledge.
2. At most two labs that signed the pledge are red.
3. Therefore, some lab that signed the pledge is not red. [1,2]
```

- **What it does not cover:** `m <= n` (where every `F that R` could still be `P`), mismatched relative clauses, or counts above `5`.

---

## `description definition`

- **Schema:** Russellian expansion equivalences and direct FOL consequences of `The G P` (`some x (G(x) and P(x)) and at most 1 x G(x)`).
- **Accepted:**

```argcheck-accept description definition
1. The lab is red.
2. Therefore, some lab is red. [1]
```

- **Rejected near-miss:**

```argcheck-reject description definition
1. The author of Waverley wrote Ivanhoe.
2. Therefore, Scott wrote Ivanhoe. [1]
```

- **What it does not cover:** Naming a specific individual without an identity premise (`The author of Waverley is Scott`), non-verbatim restrictor rewrites (`who` vs `that`), or descriptions inside attitude, modal, or deontic operators.

---

## `description substitution`

- **Schema:** `The G is a`; `The G P` ⊢ `P(a)` (Russellian definite-description substitution for capitalized constant `a` and verbatim restrictor `G`).
- **Valid form, refused by v44 strict grammar (`identity.extensional_context`):**

```argcheck-refused identity.extensional_context | state the substituted claim as a premise | description substitution
1. The author of Waverley is Scott.
2. The author of Waverley wrote Ivanhoe.
3. Therefore, Scott wrote Ivanhoe. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject description substitution
1. An author of Waverley is Scott.
2. Some author of Waverley wrote Ivanhoe.
3. Therefore, Scott wrote Ivanhoe. [1,2]
```

- **What it does not cover:** Indefinite descriptions (`An author ...`), relative-pronoun changes between the two `The ...` phrases (`The courier who ...` vs `The courier that ...`), extra unrelated citations, or opaque contexts (`Ann believes that ...`, `It is necessary that ...`, `It is obligatory that ...`).

---

## `description introduction`

- **Schema:** `Some G P` + `At most one G` ⊢ `The G P`, or `a is a G` + `P(a)` + `At most one G` (or `Exactly one G`) ⊢ `The G P`.
- **Accepted:**

This example is accepted by the narrowed v47 ambiguity boundaries.

```argcheck-accept description introduction
1. Ada is a lab.
2. Ada is red.
3. At most one lab.
4. Therefore, the lab is red. [1,2,3]
```

- **Rejected near-miss:**

```argcheck-reject description introduction
1. Ada is a lab.
2. At most one lab.
3. Therefore, the lab is red. [1,2]
```

- **What it does not cover:** Missing uniqueness (`At most one G` / `Exactly one G`), missing existence or predication (`Ada is red`), or uncapitalized witness constants where a proper name is required.

---

## `description elimination`

- **Schema:** `The G is a` ⊢ `a is a G`, or `The G P` ⊢ `Some G` / `Exactly one G`.
- **Valid form, refused by v44 strict grammar (`identity.extensional_context`):**

```argcheck-refused identity.extensional_context | state the substituted claim as a premise | description elimination
1. The author of Waverley is Scott.
2. Therefore, Scott is an author of Waverley. [1]
```

- **Rejected near-miss:**

```argcheck-reject description elimination
1. At most one author of Waverley.
2. Scott wrote Ivanhoe.
3. Therefore, Scott is an author of Waverley. [1,2]
```

- **What it does not cover:** Concluding membership from `At most one G` without existence, or inferring wide-scope negated existence from an ambiguous `The G is not P` premise.

---

## `description uniqueness`

- **Schema:** `The G is a`; `b is a G` ⊢ `b is a` (identifying any member of `G` with the referent of `The G`).
- **Valid form, refused by v44 strict grammar (`identity.constant_sides`):**

```argcheck-refused identity.constant_sides | name the thing | description uniqueness
1. The author of Waverley is Scott.
2. Zorvan is an author of Waverley.
3. Therefore, Zorvan is Scott. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject description uniqueness
1. An author of Waverley is Scott.
2. Blair is an author of Waverley.
3. Therefore, Blair is Scott. [1,2]
```

- **What it does not cover:** Indefinite `An G is a`, mismatched restrictors (`author of Waverley` vs `author of Ivanhoe`), or uncapitalized predicates mistaken for proper names in `b is a`.

---

## `description negation`

- **Schema:** Scope-safe reasoning with negated definite descriptions, such as `The G is a`; `It is not the case that the G P` (or `The G is not P`) ⊢ `It is not the case that P(a)` (or `a is not P`).
- **Valid form, refused by v44 strict grammar (`identity.extensional_context`):**

```argcheck-refused identity.extensional_context | state the substituted claim as a premise | description negation
1. The author of Waverley is Scott.
2. It is not the case that the author of Waverley is red.
3. Therefore, it is not the case that Scott is red. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject description negation
1. The present king of France is not bald.
2. Therefore, some present king of France is not bald. [1]
```

- **What it does not cover:** Inferring existence (`Some G is not P`) from surface `The G is not P` (which has both a wide-scope Russellian reading and a narrow-scope `It is not the case that the G is P` reading that holds when no `G` exists), or inferring wide-scope `The G is not P` from narrow-scope `It is not the case that the G is P` plus `At most one G`.

---

## `unless elimination`

- **Schema:** `P unless Q` (or `Unless Q, P`); `It is not the case that Q` ⊢ `P`. "Unless" has its weak reading, `if it is not the case that Q, then P` (which entails `P or Q`, but is not equivalent to it).
- **Accepted:**

```argcheck-accept unless elimination
1. The alarm sounds unless the battery is dead.
2. It is not the case that the battery is dead.
3. Therefore, the alarm sounds. [1,2]
```

- **Rejected near-miss:**

```argcheck-reject unless elimination
1. The alarm sounds unless the battery is dead.
2. The battery is dead.
3. Therefore, it is not the case that the alarm sounds. [1,2]
```

- **What it does not cover:** The biconditional or exclusive reading (`P unless Q`, `Q` ⊢ `not P`; `P unless Q`, `P` ⊢ `not Q`), an unless-clause containing a personal pronoun (`Every student passes unless he fails the exam`, whose pronoun may point back into the main clause), or a compound unless-clause matched against one conjunct.

---

## `unless conversion`

- **Schema:** `P unless Q` ⊣⊢ `If it is not the case that Q, then P` (either direction).
- **Accepted:**

```argcheck-accept unless conversion
1. The alarm sounds unless the battery is dead.
2. Therefore, if it is not the case that the battery is dead, then the alarm sounds. [1]
```

- **Rejected near-miss:**

```argcheck-reject unless conversion
1. The alarm sounds unless the battery is dead.
2. Therefore, if the battery is dead, then it is not the case that the alarm sounds. [1]
```

- **What it does not cover:** The converse conditional `if Q, then not P` (the exclusive reading), or an unless-clause containing a personal pronoun.

## Grouping conjunctions and disjunctions

A clause cannot mix top-level `and` and `or` without visible scope. This is a
syntax failure, before entailment checking, on premises and conclusions alike,
including conditional antecedents/consequents and explicit quantified scopes.
The diagnostic names the line and quotes the original sentence, then says
`use either...or / both...and, or parentheses to group`.

Use whole-clause parentheses: `(Ann sings and Bob dances) or Cal reads` is a
disjunction; `Ann sings and (Bob dances or Cal reads)` is a conjunction.
Parentheses must balance and remain visible in statement echoes and mismatch
excerpts. Square brackets such as `[1]` still mean step references, not grouping.

Commas do not fix scope. Both `Ann sings and Bob dances, or Cal reads` and
`Ann sings, and Bob dances or Cal reads` are syntax refusals. Replace comma
grouping with whole-clause parentheses or an explicit `both...and` /
`either...or` scaffold. Plain lists containing only one kind of connective
retain their existing behavior.

A leading `either` or `both` selects its matching main connective, regardless
of a comma. `Either (Ann sings and Bob dances) or Cal reads` means
`(Ann sings and Bob dances) or Cal reads`. `Both Ann sings and either Bob dances or
Cal reads` means `Ann sings and (Bob dances or Cal reads)`.
To make the whole conjunction the left disjunct, write
`(Both Ann sings and Bob dances) or Cal reads`. Each operand must itself
have unambiguous scope; use parentheses for longer mixed scaffolds.

```argcheck-accept conjunction elimination
1. Ann sings and (Bob dances or Cal reads).
2. Therefore, Ann sings. [1]
```

```argcheck-accept conjunction elimination
1. Both Ann sings and either Bob dances or Cal reads.
2. Therefore, Ann sings. [1]
```

This historical inference example is refused in v47 by `amb.negative-coordination`; choose an explicit reading using that rule’s rewrites below.

```argcheck-refused amb.negative-coordination | amb.negative-coordination | disjunctive syllogism
1. (Ann sings and Bob dances) or Cal reads.
2. It is not the case that Ann sings and Bob dances.
3. Therefore, Cal reads. [1,2]
```

```argcheck-reject conjunction elimination
1. Ann sings and Bob dances or Cal reads.
2. Therefore, Ann sings. [1]
```

```argcheck-reject conjunction elimination
1. Ann sings and Bob dances, or Cal reads.
2. Therefore, Ann sings. [1]
```

```argcheck-reject conjunction elimination
1. (Both Ann sings and Bob dances) or Cal reads.
2. Therefore, Ann sings. [1]
```

```argcheck-reject conjunction elimination
1. Ann sings, and Bob dances, or Cal reads.
2. Therefore, Ann sings. [1]
```

Leading attitudes, impersonal `It is <adjective> that` reports, and sentence
adverbs now require explicit grouping when followed by whole-clause
coordination. For example, `Perhaps A and B` must be written `(Perhaps A) and B`
or `Perhaps (A and B)`, or with explicit `both...and` / `either...or`.
Since v44.0, relative clauses, quotations, lowercase names and single-letter terms cannot exempt a containing mixed connective sentence from the final extraction guard. An unchanged whole atom can still be reused. Explicit parentheses or both/either scaffolds must establish the grouping before its parts can be inspected.

Existing parenthetical identifiers such as `definition (a)`, `condition (b)`,
and `proposition (e)` remain atomic labels, not logical grouping. Parenthetical annotations
inside atomic clauses, such as `significant (p < 0.01)`, retain their old opaque
reading. Parentheses around words, such as `Ann (sings)`, do not create a
logical group. Only parentheses at whole-clause boundaries are interpreted as
logical grouping; all parentheses must still balance.

## English extraction and matching boundaries

Schematic X/Y/Z slots and universal-instantiation subjects cannot swallow a
clause-embedding operator. Existential witnesses have the same embedding guard.
Attitude/report verbs, including complements without `that`, impersonal
`It is <adjective> that` clauses, and leading sentence adverbs are guarded by
lexical recognition. Nominal relative clauses retain their internal negation;
whole attitude reports remain usable as atomic premises. This is a conservative
surface register, not a complete English noun-phrase parser.

Schematic bindings and universal-instantiation subjects reject `exactly N`,
`only`, `all but`, `almost every/all`, `nearly`, `at most`, `fewer than`, `few`,
`no`, `none`, and `neither`. Upward determiner forms remain available, including
`every`, `each`, `all`, `some`, `a`, `an`, `the`, `most`, `many`, `several`,
`more than N`, and `at least N`. Existential generalization has its own existence
requirements; for example, the accepted `almost every` witness form is preserved.

Plural matching does not strip suffixes from `clothes`, `species`, `means`,
`goods`, `news`, `odds`, `thanks`, `series`, `savings`, `earnings`, `belongings`,
`remains`, `surroundings`, `axes`, `arms`, `customs`, or `glasses`. These words
still match themselves. Ordinary `premises` / `premise` matching is unchanged.

Identity substitution also refuses intensional adverbs (`allegedly`,
`supposedly`, `reportedly`), attitude complements such as `dreams about`, and
naming predicates (`is called`, `is named`, `is known as`). These predications
must not acquire substitutable subject terms during readable FOL conversion.
Extensional predicates such as `painted`, `near`, `similar to`, `was`,
`almost red`, and `fake robot` retain their previous behavior.

A comma before `which`, `who`, `whom` or `whose` (a non-restrictive relative)
is significant for restatement and identity matching. Other commas are not,
so verb-list punctuation (`eats, shoots, and leaves`) is a known gap.
Non-restrictive to restrictive relative-clause weakening is directional, not
clause identity.

```argcheck-reject schematic instantiation
1. If X is red, then X is warm.
2. The observer imagines Alpha is red.
3. Therefore, The observer imagines Alpha is warm. [1,2]
```

```argcheck-refused scope.clause_start | move the operator into each clause | notation equivalence
1. Alpha eats, shoots, and leaves.
2. Therefore, Alpha eats, shoots and leaves. [1]
```

```argcheck-accept modus ponens
1. The ground is wet if rain falls.
2. Rain falls.
3. Therefore, The ground is wet. [1,2]
```

Leading concessive `Even if A, then B` supplies the ordinary conditional
commitment `If A, then B`, so modus ponens is accepted. This does not extend the
postposed `B even if A` register. `Only if A, then B` and `Unless A, then B`
still do not license the forward step from A to B.

### Accuracy boundaries for term instantiation and unless grouping

A schema letter immediately following a capitalized name component (for example,
`Plan X`) is literal. A conditional without real schema variables remains an
ordinary conditional. `If X is a man, then X is mortal` and `the theory of X`
retain their schematic readings.

Universal instantiation requires a whole top-level copula instance, with a proper
name, definite description (`the N ...`), or plain indefinite (`a/an N ...`)
subject (including single-letter arbitrary names in Fitch proofs). It cannot rewrite a copula embedded in a conditional, biconditional,
conjunction, or negation. Quantified phrases such as `almost no person`,
`just one senator`, `one of the planets`, and `someone in Athens` are not
individual terms or bare universal classes. Schematic slots also reject
`almost no`, `very few`, `just one`, `only one`, `one of`, `someone`, `something`,
`somebody`, and quantifying `few`. Upward-monotone `most` remains available in
schematic instantiation, but not as a UI subject. The existing upward-monotone
`most` and `more than` inferences from an every/all class inclusion are also
certified under the schematic form, preserving the entire quantified subject.
Long nominal and gerund bindings
remain supported. Plural matching preserves singular `princess`, `corps`,
`class`, `bus`, `glass`, `chaos`, `lens`, `series`, and `species`.

Mixing top-level `unless` with clause-level `and` or `or` requires parentheses
or `both`/`either` grouping. The syntax
reason is exactly `mixes top-level unless with and/or without explicit grouping`.
The existing `Either A or B and C` reading remains `A or (B and C)`.

This example is accepted by the narrowed v47 ambiguity boundaries.

```argcheck-accept unless conversion
1. (The alarm sounds and the lamp flashes) unless the battery is dead.
2. Therefore, if it is not the case that the battery is dead, then the alarm sounds and the lamp flashes. [1]
```

This example is accepted by the narrowed v47 ambiguity boundaries.

```argcheck-accept unless conversion
1. (The alarm sounds and the lamp flashes), unless the battery is dead.
2. Therefore, if it is not the case that the battery is dead, then the alarm sounds and the lamp flashes. [1]
```

```argcheck-reject unless conversion
1. The alarm sounds and the lamp flashes unless the battery is dead.
2. Therefore, if it is not the case that the battery is dead, then the alarm sounds and the lamp flashes. [1]
```

## Sentence-internal frames

A certificate that extracts or builds a conjunction/disjunction, substitutes
identicals, or instantiates a quantifier or schema refuses a sentence that opens
with something that may cover the whole sentence: a sentence adverb (any word
ending in `-ly`, such as `Arguably`, `Purportedly`, `Hypothetically`, and
`perhaps`, `maybe`, `sometimes`, `often`, `once`, `always`, `never`,
`yesterday`, `today`), or a fronted frame that starts with any preposition, single-word or complex
(`In the story`, `Under the law of likelihood`, `According to Bob`, `As per the
log`, `In view of ...`), with or without a comma. A capitalized word that
also appears capitalized mid-sentence in a term position, and never lowercase
anywhere in the argument, can supply contextual name evidence. Generated-name
membership supplies another route for capitalized tokens; neither route admits
quantity/closed words. The narrow degree-adverb exception described below
admits adjective modifiers such as `Purely deferential` without a comma. Since v44.0, initial -ing words are
refused even with a gerund-subject reading, and inspected clauses must use
controlled clause starts. The message suggests moving the adverb or
frame out, or rewording so the sentence starts with its subject (`Rationalist
notions that are deeply held ...` instead of `Deeply held rationalist notions
...`).
Whole-sentence reuse does not inspect the reused sentence.

```argcheck-reject conjunction elimination
1. Arguably the server crashed and the network failed.
2. Therefore, the network failed. [1]
```

Unmarked clause coordination requires a recognized complete left clause.
Copular predications and listed intransitive predicates support ordinary
`A and B`; other verbs require explicit whole-clause grouping. Parentheses
inside the complement of a verb do not assert that complement. Write
`Both ... and ...`, `Either ... or ...`, parenthesize whole operands, or split
assertions into numbered premises. A coordinated noun or verb phrase does not
by itself license clause extraction.

This example is accepted by the narrowed v47 ambiguity boundaries.

```argcheck-accept conjunction elimination
1. The server crashed and the network failed.
2. Therefore, the network failed. [1]
```

```argcheck-reject conjunction elimination
1. Bob reckons the server crashed and the network failed.
2. Therefore, the network failed. [1]
```

Commas in clause and term comparisons are significant. A structural parser may
consume the comma in `If A, then B`, a conclusion marker such as `Therefore,`,
or an explicitly recognized coordination boundary. Other commas, including
relative, appositive and vocative commas, remain part of the compared text.
Whitespace and a final period do not distinguish clauses.

```argcheck-reject self-entailment
1. Alpha eats shoots and leaves.
2. Therefore, Alpha eats, shoots, and leaves. [1]
```

## Strictness notes

A failed step can include up to three structured notes. A note appears only
when retrying that step with the named strictness rule disabled, and all other
rules enabled, certifies it. Rules that block a step together may produce no
note. Notes never change the verdict or the existing mismatch explanation.
Passing steps have no refusal diagnostics; v47.5 may attach the advisory
`note.every_wide_scope` independently of diagnostic retries. A suggested new premise supplies a claim rather
than proving it; replacing a quantified phrase with a name changes the claim.

The table is generated from `validation/strict_notes.go`. Regenerate it with
`go test ./validation -run '^TestDocsRulesStrictNotes$' -update-strict-notes`.
The same test without the update flag fails if the table differs from the Go
data. `TestStrictNotesExamples` checks every example and its concrete fix.

<!-- strictness-notes:start -->
| rule id | name | since | why | also refuses | fix |
| --- | --- | --- | --- | --- | --- |
| `opener.frame` | Fronted frame | v36.0 | A phrase before the subject may scope over the whole sentence: 'According to the report, A and B' attributes both claims, so A alone is not certified. | 1. If X is registered, then X is eligible.<br>2. In 2019 the firm is registered.<br>3. Therefore, in 2019 the firm is eligible. [1,2] | Move the time phrase after the predicate, including in the schema: "If X is registered in 2019, then X is eligible in 2019." |
| `opener.adverb` | Fronted adverb | v37.0 | A sentence adverb may weaken or qualify the whole claim: 'Arguably A and B' may assert only that A and B is arguable. | 1. If X is safe, then X is useful.<br>2. Arguably reliable machinery is safe.<br>3. Therefore, arguably reliable machinery is useful. [1,2] | Start with the subject: "The reliable machine is safe." Use the same wording in the conclusion. |
| `coordination.clause` | Clause coordination after a verb | v36.0 | In 'The observer saw A and B left', 'and' may join two objects or two whole clauses, so splitting off 'B left' is not certified. | 1. The pump malfunctioned.<br>2. The valve stuck.<br>3. Therefore, the pump malfunctioned and the valve stuck. [1,2] | Write "Both the pump malfunctioned and the valve stuck." |
| `comma.exact` | Commas must match | v36.0 | Commas do not group mixed and/or; use both...and, either...or or parentheses instead. Clauses must repeat their remaining punctuation exactly. | 1. Every device is small, light and portable.<br>2. Alpha is a device.<br>3. Therefore, Alpha is small, light, and portable. [1,2] | Repeat the clause with exactly the same commas wherever it is reused. |
| `identity.safe_position` | Identity substitution only in subjects | v35.0 | Substituting co-referring names inside an attitude or other opaque context can change truth. The catalog therefore permits identity substitution only in identity sentences and plain clause subjects. | 1. Alpha is identical to Beta.<br>2. The robot kicks Alpha.<br>3. Therefore, the robot kicks Beta. [1,2] | State the substituted sentence as a premise: "The robot kicks Beta." This supplies the missing claim; it does not prove it from the original premises. |
| `slot.indefinite_object` | Indefinite in an object position | v39.0 | An indefinite object need not pick anything out: 'The robot is looking for a unicorn' does not establish that a unicorn exists. | 1. If the robot admires X, then X is admirable.<br>2. The robot admires a hero.<br>3. Therefore, a hero is admirable. [1,2] | Use a name in the slot: "The robot admires Alpha." Conclude "Alpha is admirable." This changes the premise to identify a particular hero. |
| `slot.indefinite_written` | Indefinite written before a variable | v43.0 | When the rule writes 'a X', the instance need not be an article plus a noun: 'Bob greets a lot of people' would make X 'lot of people'. The catalog has no lexicon to tell that from 'a dog', so such a variable is refused in every position. | 1. If Rex is a X, then Fido is a X.<br>2. Rex is a dog.<br>3. Therefore, Fido is a dog. [1,2] | Write the phrase itself into the rule ("If Rex is a dog, then Fido is a dog"), or use a name or singular definite description. |
| `slot.indefinite_value` | Indefinite value that need not name one thing | v43.0 | The v43.0 shape check requires a lone indefinite pronoun or a/an, some or one plus modifiers and one noun with nothing after it. A quantity or complement phrase ('a lot of people', 'a friend of Bob', 'a few runners') need not be one thing. Since v44.0, slot.value_singular also refuses the remaining indefinite values. | 1. If X arrived, then X is someone who arrived.<br>2. A friend of Bob arrived.<br>3. Therefore, a friend of Bob is someone who arrived. [1,2] | Write the phrase itself into the rule: "If a lot of people arrived, then a lot of people is someone who arrived." The rule then claims exactly what it says; no variable is filled with the phrase. |
| `slot.value_singular` | Schematic value must be a singular term | v44.0 | A quantity, plural, group or indefinite phrase (a lot, most people, Bob and Carol, a dog) need not be one thing, so a rule about each thing does not apply to it. A bare plural or mass term (dogs, water) has no fixed quantity and its reading can shift between premise and conclusion. Since v46.1, these values are refused even when allowlisted. Evidenced proper names and singular definite descriptions fill term slots. Predicate-only positions after a copula accept any value; variables also used as terms still require singular values. | 1. If X arrived, then X was seen.<br>2. A dog arrived.<br>3. Therefore, a dog was seen. [1,2] | Name the thing (Rex arrived), with internal capitals or capitalization evidenced somewhere other than sentence start or after Therefore/So/Thus/Hence; or use a singular definite description (the dog). For a plural or mass claim, rewrite with an explicit quantifier (some dogs, every dog); do not substitute a quantified phrase as a singular value. Alternatively state existence as its own premise and then name it, or write the phrase itself into the rule instead of a variable. |
| `slot.modified_quantifier` | Modified quantifier in a term slot | v36.0 | A modified quantifier ('more than two robots', 'nearly all firms') is not an individual, so it cannot fill X or instantiate a universal. | 1. If X is red, then X is warm.<br>2. Nearly every robot is red.<br>3. Therefore, nearly every robot is warm. [1,2] | Use a singular definite description: "The robot is red." Conclude "The robot is warm." This certifies an individual instance rather than the quantified claim. |
| `slot.quantity` | Quantity expression in a term slot | v38.0 | A quantity phrase ('two robots', 'a minority of voters', 'zero cases') may mean exactly that many, so it is not an individual for X or for instantiation. Since v43.0 the rule refuses only readings that are ambiguous ('exactly two'); collective quantity phrases such as 'a group of robots' are refused by slot.indefinite_value instead, so no step valid on every reading is refused by this rule alone. |  | Name the group: "The team is registered." Conclude "The team is eligible." |
| `term.clause_inside` | Clause inside a term | v37.0 | A term that contains a finite verb with a complement may hide an attitude or embedded claim: 'the observer reckons Alpha is red' does not give that Alpha is red. | 1. If X are useful, then X are valuable.<br>2. Software exploits not known to humans are useful.<br>3. Therefore, software exploits not known to humans are valuable. [1,2] | Name the thing: "The exploit is useful." Conclude "The exploit is valuable." |
| `noun.pluralia_tantum` | Plural-only noun | v37.0 | Some -s nouns are not plurals of the stripped word ('tongs' is not more than one 'tong'), so singular/plural matching is refused for them. | 1. All glasses are fragile.<br>2. The cup is a glass.<br>3. Therefore, the cup is fragile. [1,2] | Use the singular noun consistently: "Every glass is fragile." |
| `conditional.postposed_if` | Postposed 'if' after a verb or adjective | v37.0 | A verb or adjective before 'if' can introduce a whether-question rather than a condition; postposed conditionals are recognized only in conservative surface forms. | 1. The machine vibrates if the motor runs.<br>2. The motor runs.<br>3. Therefore, the machine vibrates. [1,2] | Write "If the motor runs, then the machine vibrates." |
| `relation.object_extensional` | Instantiation into an object position | v38.0 | The object of an unlisted verb may be intensional: awaiting every guest does not license the same substitutions as greeting every guest. Object instantiation is restricted to a closed verb list. | 1. The robot admires every hero.<br>2. Alpha is a hero.<br>3. Therefore, the robot admires Alpha. [1,2] | State the instance as a premise: "The robot admires Alpha." This supplies the missing claim; it does not prove it from the original premises. |
| `unless.anaphor` | Pronoun across 'unless' | v38.0 | A pronoun after 'unless' may point back into the main clause, so 'A unless it is dead' cannot be split into independent clauses. | 1. The alarm sounds unless this battery is dead.<br>2. It is not the case that this battery is dead.<br>3. Therefore, the alarm sounds. [1,2] | Replace "this battery" with "the battery" in both premises. |
| `slot.description_shape` | Controlled definite descriptions | v45.0 | Description modifiers must be recognized adjectives or closed-list modifiers; names and finite clauses are refused. | 1. If X is red, then X is warm.<br>2. The Bob dog is red.<br>3. Therefore, the Bob dog is warm. [1,2] | Name it, or use 'the dog'. |
| `slot.one_type` | One type per rule variable | v44.0 | A clause-slot occurrence must not smuggle a clause into another occurrence used as a term. | 1. If when X is red bob smiles, then X is warm.<br>2. When the dog is red bob smiles.<br>3. Therefore, the dog is warm. [1,2] | Name the thing in every occurrence, or write the phrase into the rule. |
| `eg.subject_only` | Subject witnesses only | v44.0 | An object or passive subject may occur in an intensional position without asserting its existence. | 1. Lois greets Zeus.<br>2. Therefore, there is an X such that Lois greets X. [1] | State the existential claim as its own premise. |
| `eg.name_witness` | Named existential witnesses | v44.0 | A definite may covary with another quantifier; descriptions do not fix one witness. | 1. The dog is red.<br>2. Therefore, something is red. [1] | State the existential claim as its own premise, or use an evidenced proper name in an unquantified subject clause. |
| `term.numeral` | No numeral-led terms | v44.0 | A numeral phrase can state an exact quantity rather than identify one constant. | 1. All rodents are animals.<br>2. Six mice are rodents.<br>3. Therefore, six mice are animals. [1,2] | Name the thing, or use 'the mouse'. |
| `identity.constant_sides` | Constant identity sides | v44.0 | Pronouns can shift referent and quantities need not identify one object. | 1. He is identical to Alpha.<br>2. He is identical to Beta.<br>3. Therefore, Alpha is identical to Beta. [1,2] | Name the thing, or use 'the dog' on each side. |
| `identity.extensional_context` | Closed extensional identity contexts | v44.0 | An unlisted predicate may describe an intensional role under which co-referring names cannot be exchanged. | 1. The man is identical to Clark.<br>2. The man is popular as a hero.<br>3. Therefore, Clark is popular as a hero. [1,2] | State the substituted claim as a premise. |
| `slot.letter_in_name` | Letters adjacent to names | v44.0 | A schematic letter may be a literal component of Model U or Malcolm X. | 1. If Model U is red, then Model U is warm.<br>2. Model U is red.<br>3. Therefore, Model U is warm. [1,2] | Use a variable away from names, or write the name out. |
| `term.inflection_verbatim` | Verbatim noun and verb inflection | v44.0 | A plural surface may not denote instances of the stem guessed by deleting its suffix. Instantiation must also preserve the premise verb form; singular every/each subjects cannot use a bare base verb unless it is also a past form. All/all-the subjects (with any head noun) and conjoined subjects are plural, so use every for a singular instance. | 1. All dogs are wet.<br>2. The dog is a dog.<br>3. Therefore, the dog is wet. [1,2] | Write the rule with singular 'every N' (Every dog is wet).<br><br>Keep the verb exactly as in the premise (Alice cut the paper).<br><br>An every/each subject takes the singular verb (Every student walks the dog) or a past form (Every student walked the dog).<br><br>Write the rule with singular 'every N' (Every sheep sheds wool). |
| `scope.mixed_andor` | Mixed connective scope | v44.0 | A and B or C may mean A and (B or C) or (A and B) or C; relative clauses and lowercase names do not disambiguate it. | 1. Ann is a singer who dances and Bob is happy or Cal reads.<br>2. Therefore, Ann is a singer who dances. [1] | Use 'both … and' or 'either … or' to show the grouping. |
| `scope.clause_start` | Controlled clause starts | v44.0 | Each inspected clause must start with a determiner, proper name, pronoun or numeral. An unrecognized start may be an operator with wider scope. | 1. It is not the case that perhaps the lamp is lit and the door is open.<br>2. Therefore, either it is not the case that perhaps the lamp is lit or it is not the case that the door is open. [1] | Move the operator into each clause, or state the claim as an explicit premise. |
| `opener.ing_frame` | Initial -ing frame | v44.0 | Following the script may qualify the entire conjunction rather than name its subject. Even genuine gerund subjects are refused when inspected. | 1. It is not the case that it is not the case that swimming is healthy.<br>2. Therefore, swimming is healthy. [1] | Move the frame into each clause, or state the framed claim as its own premise.<br><br>A sentence-initial -ing frame is outside the inspected clause grammar. Restate it as a plain clause, for example 'Bob creates the map'. |
| `scope.elided_copula` | Closed copula elision | v44.0 | In Either the men are quiet or fish, fish may be a verb rather than a predicate with an omitted copula. Unknown predicates are not expanded. | 1. Either the men are quiet or fish.<br>2. Therefore, either the men are quiet or the men are fish. [1] | Repeat the subject and verb: 'or the men are fish'. |
| `scope.description_negation` | Description negation scope | v44.0 | Wide negation need not assert that a description denotes; narrow predicate negation can presuppose existence. Only proper names permit the conversion. | 1. It is not the case that the present king of France is bald.<br>2. Therefore, the present king of France is not bald. [1] | Add 'There is exactly one present king of France' and name it, or keep the wide negation. |
| `opener.ly_exception` | Adverb-capable noun exceptions | v44.0 | Daily, early and only can be adverbs with scope over an entire sentence, even when they also have nominal uses. | 1. It is not the case that it is not the case that daily the lamp is lit.<br>2. Therefore, daily the lamp is lit. [1] | Move the adverb into each clause, or state the framed claim as its own premise. |
| `slot.plural_witness` | No repeated plural or mass witness | v46.0 | Water is in the cup and water is in the bottle does not establish the same water. Repeated antecedent occurrences, multiple fact citations, and consequents containing same, both or together cannot reuse a bare plural or mass witness. | 1. If X is in the cup, then X is in both vessels.<br>2. Water is in the cup.<br>3. Therefore, water is in both vessels. [1,2] | Name each portion or state the conclusion as a premise. |
| `term.pronoun_cross_statement` | Personal pronouns across statements | v46.2 | a pronoun's referent depends on context and can differ between statements | 1. If it rains, then it is wet.<br>2. It rains.<br>3. Therefore, it is wet. [1,2] | replace the pronoun with the name or noun phrase it refers to, e.g. 'the card'; repeat that noun phrase in each statement, or declare its name with a Names: header |
| `term.possessive_cross_statement` | Possessive determiners across statements | v46.2 | a possessive determiner's referent depends on context and can differ between statements | 1. If John helps his wife, then the alarm sounds.<br>2. John helps his wife.<br>3. Therefore, the alarm sounds. [1,2] | replace 'his wife' with a name or a phrase that does not depend on a pronoun |
| `term.indefinite_singular` | No indefinite singular constants | v46.5 | "a/an N" can mean any N (generic) or some N (existential), and the step can depend on which | 1. Every guard is awake.<br>2. An officer is a guard.<br>3. Therefore, an officer is awake. [1,2] | use a name (Rex), "every N" for the generic reading, or "some N" / "there is an N that ..." for the existential reading |
| `term.verb_number` | Verbatim verb number | v47.2.1 | Changing is/are, was/were, has/have or does/do can change the number of the subject and hence the proposition. | 1. The dog is hungry.<br>2. Therefore, the dog are hungry. [1] | Keep the copula or auxiliary number verbatim in matched clauses. |
| `term.opaque_property` | Opaque property predicate | v47.9.2 | An opaque predicate cannot be carried through property abstraction or co-reference. | 1. Carol is sought.<br>2. Therefore, Carol has the property of being sought. [1] | An attitude, modal or naming word blocks substitution: X is believed to be a spy says nothing about co-referring names. Drop the property step. |
| `term.identity_unreviewed_word` | Unreviewed identity predicate word | v47.9.3 | A predicate transported through co-reference or property reasoning must use reviewed content words; only declared Names supply reviewed terms. | 1. Carol is zorbaceous.<br>2. Therefore, Carol has the property of being zorbaceous. [1] | There is no certified form for moving this predicate; state the claim about the other term as a premise. |
<!-- strictness-notes:end -->

## v44.0: singular schematic term values

`slot.value_singular` is enabled by default. Term slots admit only evidenced
proper names (1–4 tokens) or singular definite descriptions without
coordination or relative clauses; the bounded “the N of D” shape below is allowed. Indefinites are refused even
when they have the v43.0 article-plus-noun shape. Pure whole-clause variables retain their matching behavior; predicate positions
after a copula take any value. Variables also used as terms remain constrained. See the strict note above and the v44.0 coverage entry.

Partial noun-head slots such as `the X` remain refused when X alone is not
an allowed term; put the entire description in X or write it literally.

### v44.0 strict term and binding rules

- `slot.description_shape`: Description modifiers must be recognized adjectives or closed-list modifiers; names and finite clauses are refused. Name it, or use 'the dog'.
- `slot.one_type`: A clause-slot occurrence must not smuggle a clause into another occurrence used as a term. Name the thing in every occurrence, or write the phrase into the rule.
- `eg.subject_only`: An object or passive subject may occur in an intensional position without asserting its existence. State the existential claim as its own premise.
- `eg.name_witness`: A definite may covary with another quantifier; descriptions do not fix one witness. State the existential claim as its own premise, or use an evidenced proper name in an unquantified subject clause.
- `term.numeral`: A numeral phrase can state an exact quantity rather than identify one constant. Name the thing, or use 'the mouse'.
- `identity.constant_sides`: Pronouns can shift referent and quantities need not identify one object. Name the thing, or use 'the dog' on each side.
- `identity.extensional_context`: An unlisted predicate may describe an intensional role under which co-referring names cannot be exchanged. State the substituted claim as a premise.
- `slot.letter_in_name`: A schematic letter may be a literal component of Model U or Malcolm X. Use a variable away from names, or write the name out.
- `term.inflection_verbatim`: A plural surface may not denote instances of the stem guessed by deleting its suffix. Instantiation must also preserve the premise verb form; singular every/each subjects cannot use a bare base verb unless it is also a past form. Write the rule with singular 'every N' (Every dog is wet). Keep the verb exactly as in the premise (Alice cut the paper).

Since v45.0 descriptions admit any number of recognized modifiers plus a head (see below). Mixed subordinate-clause/term schemas are conservatively refused outright. EG uses a closed active-verb/copular grammar and refuses compound matrices and other quantified material. Noun inflection is verbatim in ordinary matching and counting classes; rewrite plural rules with singular “every N”. Ordinary initial-capital name evidence requires either membership in the generated name allowlist or a mid-sentence term-position occurrence with no lowercase occurrence anywhere in the argument. Quantity/closed words cannot establish either route. Internal capitals also count at sentence start. These intentional costs and the three inflection acceptance sites are detailed in the v44.0 coverage entry.
## v44.0: strict scope and connective rules

- **`scope.mixed_andor` — Mixed connective scope.** A and B or C may mean A and (B or C) or (A and B) or C; relative clauses and lowercase names do not disambiguate it. Use 'both … and' or 'either … or' to show the grouping. A frame marks only its own connective: `Both the lamp is lit and the door is open or the bell rings` is refused. Write `Both the lamp is lit and either the door is open or the bell rings`, or parenthesize the disjunction. Likewise, an `either ... or` frame needs `both ... and` or parentheses around an inner conjunction. This applies recursively, including premises, conclusions, conditionals, negations and modal scopes.
- **`scope.clause_start` — Controlled clause starts.** Each inspected clause must start with a determiner, proper name, pronoun or numeral. An unrecognized start may be an operator with wider scope. Move the operator into each clause, or state the claim as an explicit premise.
- **`opener.ing_frame` — Initial -ing frame.** Following the script may qualify the entire conjunction rather than name its subject. Even genuine gerund subjects are refused when inspected. Closed-class clause starters such as `something`, `anything`, `everything`, and `nothing` are not frames. Move the frame into each clause, or state the framed claim as its own premise.
- **`scope.elided_copula` — Closed copula elision.** In Either the men are quiet or fish, fish may be a verb rather than a predicate with an omitted copula. Unknown predicates are not expanded. Repeat the subject and verb: 'or the men are fish'.
- **`scope.description_negation` — Description negation scope.** Wide negation need not assert that a description denotes; narrow predicate negation can presuppose existence. Only proper names permit the conversion. Add 'There is exactly one present king of France' and name it, or keep the wide negation.
- **`opener.ly_exception` — Adverb-capable noun exceptions.** Daily, early and only can be adverbs with scope over an entire sentence, even when they also have nominal uses. Move the adverb into each clause, or state the framed claim as its own premise.

These final-boundary checks precede normalized equality and apply independently of the certificate name. Whole literal reiteration remains opaque to the legacy checks; the explicit-frame mixed-connective check also requires grouping in reiterated statements. The conservative scope scan may also refuse nominal coordination, quoted connectives, lowercase names, bare noun subjects, and genuine gerund subjects; use explicit grouping and full clauses. Copula elision requires one word from `singularPredicateHeads`.

### v44.0 refinements after round 2

Predicate positions after a copula accept any value, as in v43.0's
`afterCopula`: “If Rex is X, then Fido is X” admits “euphoric” and “a hero”.
A variable also used as a term still needs a singular value at that occurrence.
Internal capitals (AIXI, McCarthy) provide name evidence even at sentence
start. An ordinary initial capital needs either the generated name allowlist or a mid-sentence term-position occurrence with no lowercase occurrence anywhere in the argument; quantity and closed words are vetoed on both routes.

The antecedent and consequent of “If P, then Q” are checked separately for
scope. A compound parenthesised operand is checked part by part, so grouping
cannot hide an unsafe clause start. Expletive “there” followed by be or a
modal, and a possessive subject, open a clause. A verb contraction is not a
possessive: “John's dog” and “John's running” have different shapes.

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

## v45.0: bounded predicate and description loosenings

Historical v45 behavior follows; v46 replaces the adjective list and description
head policy below. The group/set example is now marked as a refusal.

A singular term may have a coordinated adjective predicate after `is`, `are`,
`was`, or `were`. Every member must be one adjective, optionally preceded by
one listed adverb. Only a uniform `and` or `or` is accepted; mixed coordination,
quantified/plural subjects, and clause continuations receive no new exemption.
The adjective allowlist is `reliable possible feasible risky safe unsafe aligned
causal informational dangerous useful happy red blue green warm cold wise rich
poor friendly mortal alive dead hungry tired valuable eligible registered ready
late early wet dry small large tall short round square honest kind brave light
portable`. The adverbs are `financially very quite extremely deeply highly`.
Unknown adjectives and suffix homographs remain refused: suffixes alone cannot
exclude nouns such as “criminal” or “general”.

```argcheck-accept schematic instantiation
1. If X is informational or causal, then X is a link.
2. The channel is informational or causal.
3. Therefore, the channel is a link. [1,2]
```

```argcheck-accept schematic instantiation
1. If X is possible and financially feasible, then X will be built.
2. The machine is possible and financially feasible.
3. Therefore, the machine will be built. [1,2]
```

Definite descriptions admit any number of recognized modifiers and one singular
head. Modifiers are the adjective list above plus `first second third fourth
fifth sixth seventh eighth ninth tenth ordinary ultraintelligent aps big red
small old young present former parking`. `APS` is an explicit attributive
acronym exception. Other names, determiners, quantifiers, cardinal numerals,
connectives, relatives, prepositions and finite verbs are excluded. Ordinals
are permitted only as modifiers, not as quantity heads. Unknown modifiers are
refused. Capitalized possessive owners supply evidence for that owner only;
they do not establish a bare name elsewhere.

A single `of` complement may be an existing allowed singular name/definite or
a bare singular phrase with the same modifier restrictions. The closed
collective heads `group` and `set` also permit bare plural complements.
Nested `of` remains refused.

```argcheck-accept schematic instantiation
1. If X is solved, then X is boring.
2. The game of ordinary chess is solved.
3. Therefore, the game of ordinary chess is boring. [1,2]
```

```argcheck-accept schematic instantiation
1. If X is a risk, then X deserves attention.
2. The first ultraintelligent machine is a risk.
3. Therefore, the first ultraintelligent machine deserves attention. [1,2]
```

```argcheck-accept schematic instantiation
1. If X is solved, then X is boring.
2. Carlsmith's APS concept is solved.
3. Therefore, Carlsmith's APS concept is boring. [1,2]
```

```argcheck-refused slot.value_singular | Name the thing | schematic instantiation
1. If X is solved, then X is boring.
2. The group of robots is solved.
3. Therefore, the group of robots is boring. [1,2]
```

The closed quantity/partitive exclusion is `majority minority rest remainder
bulk most half third quarter fraction part portion share percentage percent
proportion number amount quantity lot lots bunch plenty couple handful dozen
score plurality pair few several many all some none any each both either neither
whole balance residue`. These words remain refused as heads, including in
possessives; existing exclusions in other positions are retained.

```argcheck-refused slot.value_singular | Name the thing | schematic instantiation
1. If X is solved, then X is boring.
2. The majority of voters is solved.
3. Therefore, the majority of voters is boring. [1,2]
```

Predicate-only variables after `being`, `need/needs/have/has/had to be`, and
modal `be` use the same copula classifier for binding and whole-rule slot types.
A variable also used as a term still needs a singular term value.

```argcheck-accept schematic instantiation
1. If the machine needs to be X, then the channel is X.
2. The machine needs to be ultraparallel.
3. Therefore, the channel is ultraparallel. [1,2]
```

Bare plurals and mass values remain refused. An `is`/`are` mismatch in the
plural friction probe now reports `slot.value_singular` without certifying it.
Clause-start failures quote both the offending clause and its first token.

## Noun allowlist (v46 lexicon)

The `validation/lexicon` package embeds **9,002** plural/mass nouns, **14,000**
singular nouns, **5,007** adjectives and **303** reviewed mass nouns for agreement.
The v46.0 binding and description rules use these allowlists. Regenerate with:

```sh
python3 scripts/gen-noun-allowlist/generate.py
```

Sources are Princeton **WordNet 3.0** (Princeton WordNet license), pinned via
NLTK data commit `550b6625bcef1f2abff2ff770a5a0d272c9c6b2a`;
[English-word-frequencies](https://github.com/brekker23/English-word-frequencies/tree/815665f95ddab30520dff6df260ed3b6244b9638)
(**Apache-2.0**, public-domain books); and
[wikipedia-word-frequency](https://github.com/IlyaSemenov/wikipedia-word-frequency/tree/d11c4fab211156e96ab5943850dd6f98604707fb)
(**MIT**, English frequency table from the 2023-04-13 Wikipedia dump).
Exact URLs, commits and SHA256 checksums are in
`scripts/gen-noun-allowlist/sources.json`; upstream license notices accompany
the lexicon. The Wikipedia frequency repository's MIT license covers the
published table; it does not relicense Wikipedia article text.

Selection uses attested regular/WordNet-irregular noun plurals, reviewed
plural-only nouns and curated WordNet mass nouns. Rank words independently
in each corpus by descending count (alphabetical ties), take the better rank,
and break combined ties alphabetically. Keep the top 9,000 eligible forms plus
required vocabulary, including WordNet-derived `credences`. `subgoals` remains
the sole supplied count form absent from WordNet. Literary and encyclopedic
biases remain. WordNet lacks countability tags, so morphology and attestation
are an approximation, supplemented by mass-noun review.

The explicit quantity list and its plurals are excluded. It includes nouns
whose bare plural is a quantity idiom (`ages`, `eons`, `droves`, `hordes`,
`legions`, `swathes`). Semantic
quantity exclusion now uses only the first WordNet noun sense under
quantity.n.01 / measure.n.02 / amount.n.03, including unit and number descendants.
An inflection's own noun entry takes precedence over its base when available.
Later quantity senses no longer disqualify a word; `information` needs no
exception. The four validator closed-word sets, supplemental closed words and
pronoun compounds remain excluded. **Verb-dominant forms are excluded**: a
third-person verb form whose WordNet verb senses are tagged more than three
times as often as the noun senses it would pluralise (`says`, `does`, `means`,
`forecasts`), plus `is has does was says goes`. Other noun/verb overlaps
(`works`, `values`, `risks`, `costs`) stay in and are listed for review.

Core probe exceptions are `nuclear` (adjective), `forecasts` (verb-dominant), `datasets` and `qualia`
(no WordNet noun synsets), and `norms`, `money`, `probabilities` (first noun
senses still descend from quantity). See `scripts/gen-noun-allowlist/README.md`
for their ancestry and the selection procedure, and
`validation/lexicon/EXCLUDED.md` for counts, boundaries and verb-overlap reviews.


Singular heads use the same frequency ranking and all plural-list exclusions,
including partitives, and exclude plural-only entries. The best 14,000 eligible
WordNet noun lemmas plus required vocabulary are retained. Adjectives include
WordNet satellites and attested regular/-ed/-en exception participles of common
verbs; the best 5,000 plus required legacy vocabulary yield 5,007 entries.
Explicit quantity/determiner/identity and ordinal/cardinal exclusions override
legacy modifiers (`former` stays excluded). APS, ultraintelligent and parking
are documented in `adjective-supplement.txt`. Ordinals still have a separate
syntactic description rule. See the generator README for the full procedure.

`slot.plural_mass_value` (on in v46.0, off by default since v46.1) is a loosening switch: it admits a
bare allowlisted plural/mass head with zero to two allowlisted adjectives, subject
to agreement and `slot.plural_witness`. Turning it off restores singular-only
slot values; it does not supply a refusal note. Unknown heads are refused.
Description heads must be allowlisted even with one modifier. Coordinated
predicate conjuncts must be allowlisted adjectives with at most one recognized
adverb. Identity, existential witness and counting/description rules do not gain
bare plural witnesses. Quantity exclusions also remove `the group` and `the set`
from description heads, superseding those two v45 examples.


### Names (v46 lexicon)

`validation/lexicon/names.txt` has 22,369 lowercase entries generated by
`python3 scripts/gen-name-allowlist/generate.py`. Sources are Kantrowitz's NLTK
names corpus (attribution license), FiveThirtyEight's Census surname copy
(CC-BY-4.0, count >= 1,000), and the existing WordNet and English frequency
sources for exclusions. Exact pins/checksums are in the generator's
`sources.json`; licenses and attribution accompany the generated lexicon.
The generator README documents selection and `EXCLUDED-names.md` records
all overlapping exclusion counts.

A token must be written capitalized to use `lexicon.IsName`; possessives are
stripped first. Lowercase `leah` supplies no lexical name evidence. Without
lexical membership, ordinary initial capitals require a mid-sentence occurrence
in a term position (plain subject with a visible predicate, known verb object,
or nominal prepositional complement), and the base must never occur lowercase
anywhere in the argument. Sentence starts, Therefore/So/Thus/Hence, headings
and sentence adverbs supply no contextual evidence. Quantity/determiner/closed
words never qualify through either route, even when planted mid-sentence.
Internal capitals (AIXI, McCarthy) retain their separate existing treatment.

The list excludes all four noun/adjective lexicons, quantity/closed words,
all WordNet POS lemmas and inflections, and the top 10,000 frequency words.
Leah and Patel survive; Yudkowsky is absent and is not supplied manually.
These exclusions intentionally remove ambiguous first names and surnames.

### Degree-adverb openers

Under the existing `opener.adverb` policy, purely, entirely, wholly, fully,
highly, completely, totally and extremely may directly precede an allowlisted
adjective with no intervening punctuation. For scope admission the subject
must also have a noun head and visible predicate. For example, “Purely
deferential moral philosophy is unstable” qualifies. `deferential` is retained
as required WordNet adjective vocabulary. A comma after the adverb, a following
non-adjective, or a hedge/sentence adverb (Only, Likely, Probably, Arguably,
Clearly, Obviously, etc.) does not receive this exception.

## v46.5: indefinite singular terms refused

`term.indefinite_singular` refuses a noun phrase headed by “a” or “an” as an
individual constant shared across numbered statements. “A/an N” can mean any N
(generic) or some N (existential), and the step can depend on which.
Use a name (Rex), “every N” for the generic reading, or “some N” / “there is an N
that ...” for the existential reading. Predication remains allowed: “Rex is a
guard” and “Every guard is an officer”. Names, singular definite descriptions,
and verbatim whole-clause propositional reasoning retain their existing rules.

Explicit existential syntax (“there is a/an N ...”) and the closed n-place
object reading (“Alice gave Bob a book”) still introduce existential binders,
not individual constants. Indefinite subjects in the description and n-place
grammars are refused because they can be generic.

Refused: Every guard is awake; an officer is a guard; therefore an officer is awake.
Accepted: Every guard is awake; Rex is a guard; therefore Rex is awake.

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

### c6: bare plural schematic value

```argcheck-refused slot.value_singular | Name the thing | schematic instantiation
1. If X are dangerous, then X should be contained.
2. Subgoals are dangerous.
3. Therefore, subgoals should be contained. [1,2]
```

**NOT CERTIFIED** under `slot.value_singular` in v46.1. The bare plural
"subgoals" has no fixed quantity and its reading can shift. Rewrite the
claim and rule with an explicit quantifier ("some subgoals", "every subgoal"),
or use a singular definite description ("the subgoal") consistently with
singular agreement.

## v46.2: free pronouns across statements

Identical pronoun text does not guarantee identical reference. Matched terms,
conditions, consequents, and schema/slot values cannot carry a personal pronoun
across numbered statements: **he, she, it, they, him, her, them, himself, herself,
itself, themselves** (`term.pronoun_cross_statement`). Possessive determiners
**his, her, their, its** are likewise refused
(`term.possessive_cross_statement`). These closed lists match whole tokens,
case-insensitively; both policy flags default on. “Her” belongs to both lists.

Since v46.4, the closed dummy-it allowlist in [coverage.md](coverage.md#v464) is exempt: extraposition frames require “that”, and the listed weather verbs require a clause boundary. Only that initial “it” is exempt; later pronouns are checked separately. Other weather descriptions such as “it is wet” remain refused. There is no gender or sole-antecedent
exception. Use “the card” in place of “it”, and a name or pronoun-independent
phrase in place of “his wife”. Pronouns in unused clauses remain permitted, as
do within-statement matches. Canonical logical scaffolds consume their “it” as
syntax before clause matching.

A successful inference must survive assigning each pronoun a fresh spelling
local to its numbered statement. This check also covers direct comparisons and
schema bindings that do not call the shared clause comparator. A rule refusal
records `policy.hit` and participates in the usual disable-one-rule notes pass.

Schematic unification also rejects pronouns in completed slot bindings, including
a variable used only in the antecedent. That slot still links the concrete
statement to its schematic rule. The isolation replay rejects its private
spellings in slots too, so a variable cannot absorb a renamed pronoun.

## Paraphrase of the certified reading

Every passed entailment step includes `paraphrase` and `paraphrase_form` in
`entailment.details.steps[]` in CLI JSON. The validate/MCP entailment check
returns the same fields in its step details. JSON includes the fields by default;
`--paraphrase` adds `step N: <paraphrase>` lines to text output. Ordinary text
output is unchanged, apart from the catalog version. `--quiet` still prints
only the verdict.

The reading comes from the successful match: selected clause comparisons,
schema substitutions, pattern trees, or the FOL formula actually checked.
Rendering does not parse the source again and cannot influence certification.
Read the result against the source: certification establishes the displayed
formal reading, not fidelity to the author's intended meaning.

Core propositional readings use explicit if/then, both/and, either/or,
and “it is not the case that” scaffolds. Parentheses fix nested scope.
Categorical readings use “For every X1” and “there is an X1 such that”.
They are generated from the matched class, predicate, instance and middle-term
slots, not by repeating the source premise. A class label without an article
is displayed as membership in a quoted class, avoiding guessed inflection.

Clauses and bindings use plain double quotes, for example X = "the game of
ordinary chess". Quoted slots retain the matched spelling, including logical
scaffolds; words are never hidden with Unicode escapes. Because clauses are
matched case-insensitively, slots taken from the normalized comparison can
appear in lower case ("steve will wear a raincoat tomorrow"); the case of the
source is not part of the certified reading. Bound X1 is distinct
from the quoted constant "X1". A quoted name such as "i" is a recorded lexical
slot, not a new pronoun reference introduced by the renderer. The snapshot
check permits the same impersonal “it is (not) the case (both) that” scaffolds
as the gate.

The FOL route, counting, counterfactual, modal, property/abstraction and scoped
proof routes retain explicit `SEMI-FORMAL:` output. Formula renderings use
∀, ∃, ∧, ∨, ¬, ⇒, →, ↔ and ⊢. Here ⇒ denotes ordinary if; → is reserved for internal material categorical guards. Discharged ranges say “assume … (steps N-M); so …;
therefore …”. Legacy matcher paths without recorded structured slots also
retain a semi-formal rule application with the available equality witnesses;
the renderer does not invent an unrecorded parse.

Real examples copied from `validation/testdata/certified_readings.golden`:

```text
step 3: Premise: if "rain falls", then "the ground is wet". Premise: "rain falls". So: "the ground is wet".
```

```text
step 3: Bindings: {X = "alice"; Y = "bob"}. Premise: if "alice admires bob", then "bob trusts alice". Premise: "alice admires bob". So: "bob trusts alice".
```

```text
step 3: For every X1: if X1 is a man, then X1 is mortal. it is not the case that "zeus" is mortal. So: it is not the case that "zeus" is a man.
```

```text
step 2: SEMI-FORMAL: ∀X1 (∃X2 ("admires"(X1, X2))) ⊢ ∃X1 ("admires"("alice", X1))
```

A failed step instead includes `refusal`, with a rule ID (or nearest form),
an existing diagnostic fix, and a statement-relative span. The span identifies
a numbered statement, including a cited premise where appropriate; offsets
count Unicode code points, starting at zero, with an exclusive end. When the
old diagnostic gives no exact substring, the span covers the entire statement.
Grouping syntax errors occur before entailment checking and carry this metadata
in `syntax.details`, including a failed diagnostic step in `steps`.
The original notes, mismatch, and message are unchanged.

The refusal’s `rule_source` is `fired` for a rule recorded during the main
check, `nearest_form` for the fallback, or `syntax` for a syntax refusal.
A fired rule is not necessarily the sole cause. With `StrictNotes` enabled,
an available disable-one-rule proof takes precedence and the source is `note`.
Default refusal reporting uses recorded rules and static fix text only; notes
and their diagnostic retries remain opt-in.

A `necessitation` wrapper applies □ separately to every premise and to the
conclusion of the enclosed rule application; necessity is never silently
removed from the certified reading.

## v47.0: known ambiguity refusals

Every numbered statement is inspected, including unused premises, assumptions, supplied steps, conclusions, conditional operands and negated operands. An already refused argument retains its legacy primary verdict and message. Otherwise each detected family produces a structured refusal with span, rule, why, also_refuses, hint and rule_source. No reading is selected. Conditional candidates with unbalanced operand parentheses are discarded; explicit biconditionals and complete clause conjunctions/disjunctions are inspected operand by operand. Unresolved negative coordination remains intact for refusal.

### amb.quantifier-order

In each residual scope, v17/v22 relation candidates have both universal and existential term slots, or no plus another quantifier kind, or two no slots. Closed determiner projection maps a/an to some, all to every and quantified pronouns to person/thing slots. Do not count copular predicate nominals as relation binders.

**Why:** Mixed binders without a leading every/each/all subject do not state their scope order.

**Example:** Some teacher is greeted by every student.

**Also refuses:** Some student greets every teacher.

**Rewrites (choose the intended reading):**

- Every student is such that some teacher is such that that student greets that teacher.
- Some teacher is such that every student is such that that student greets that teacher.
- Every man is such that every dog is such that that man sees that dog.
- Every dog is such that every man is such that that man sees that dog.

**Allowlisted frames:** All-universal; all-existential; explicitly ordered is-such-that binders; separate parenthesized/Boolean/conditional scopes.

### amb.quantifier-negation

In a residual scope, every/each/all/some/any and not occur in either order.
Every/each/all-first scopes also refuse the closed negative-adverb allowlist:
`never`, `rarely`, `seldom`, `hardly`, `scarcely`, `barely`. This applies in
premises and conclusions across inference forms, including instantiation and
distribution. No suffix or general adverb category extends this list.
`hardly any N`, `scarcely any N` and `barely any N` are predicate-internal
quantity determiners, not negative adverbs. The every-first convention reads
them under the universal, so "Every student read hardly any books" stays VALID
with the scope advisory.

**Why:** The quantifier and denial can take different scopes.

**Example:** Every student is not ready.

**Also refuses:** Leah did not read every book.

**Rewrites (choose the intended reading):**

- Every student is such that that student never sleeps.
- No student is ready.
- Not every student is ready.
- Every book is such that it is not the case that Leah read that book.
- Some student is such that it is not the case that that student is ready.
- It is not the case that some student is ready.

**Allowlisted frames:** Not every / not all; canonical outer denial; a leading explicit binder fixes only that binder, with the residual body inspected.

### amb.negative-indefinite

In a residual scope, not/no/never/cannot or n’t precedes a/an/some/something/someone/somebody.

**Why:** An indefinite can outscope or fall inside negation.

**Example:** Alice does not insert a card.

**Also refuses:** No robot is watching something.

**Rewrites (choose the intended reading):**

- No card is such that Alice inserts that card.
- Some card is such that it is not the case that Alice inserts that card.
- No robot is such that some thing is such that that robot is watching that thing.
- Some thing is such that no robot is watching that thing.
- Every person is such that no robot is taller than that person.
- Some person is such that no robot is taller than that person.
- No robot is such that some dog is such that that robot is afraid of that dog.
- Some dog is such that no robot is afraid of that dog.

**Allowlisted frames:** Canonical outer denial; explicit binders; copular is/are/was/were/am not a/an predicate nominals, and no-subject copular a/an predicate nominals, ending in a lexicon singular noun with only uninterrupted prenominal modifiers (no binder, verb, relative, connective, preposition, negation or punctuation).

### amb.negative-adjunct

In a residual scope, a negative token and a P or D token co-occur; leading No is excluded.

**Why:** Negation may target the event or only its manner/location.

**Example:** Alice does not enter the card manually.

**Also refuses:** Rex is not happy at home.

**Rewrites (choose the intended reading):**

- Alice's manual entry of the card did not occur.
- Alice enters the card nonmanually.

**Allowlisted frames:** Canonical outer denial; leading No; parenthesized event/adjunct scopes; a binder alone does not fix a remaining not/adjunct ambiguity.

### amb.not-because

In a residual scope, not precedes because.

**Why:** Because can explain the negated event or lie inside the denial.

**Example:** Leah did not leave because the bell rang.

**Also refuses:** The guard did not run because the alarm sounded.

**Rewrites (choose the intended reading):**

- The ringing of the bell caused Leah's nondeparture.
- It is not the case that the ringing of the bell caused Leah to leave.

**Allowlisted frames:** Outer canonical denial; parentheses separating denial from its because operand; explicit binder alone does not exempt this construction.

### amb.such-that-disjunction

In a residual scope, or precedes such that.

**Why:** The suffix does not visibly identify which alternative it constrains.

**Example:** The card is green or the card is red such that the lamp is lit.

**Also refuses:** There is a green card or there is a red card such that Alice enters the card.

**Rewrites (choose the intended reading):**

- Either the card is green or (the card is red and the lamp is lit).
- (The card is green or the card is red) and the lamp is lit.

**Allowlisted frames:** Parenthesized disjunction or parenthesized local such-that operand; explicit binder with no preceding or.

### amb.pp-attachment

v22 candidate has subject + direct-object slot + PP slot(s), a PP separator actually present in the surface text (not a synthesized double-object to), and a nonauxiliary verb in V; OR stacked P tokens after a V; OR a relative marker followed by P with at least two nonauxiliary V tokens before P. Union candidates; never select one attachment.

**Why:** The surface PP does not name the event or entity it modifies.

**Example:** The detective saw the man with the telescope.

**Also refuses:** Alice gives the cat which gives the bone to Bob.

**Rewrites (choose the intended reading):**

- The detective's sighting of the man used the telescope.
- The detective saw the telescope-carrying man.
- Alice sees the garden-sleeping dog.
- Alice's sighting of the sleeping dog occurred inside the garden.
- Alice gives Bob the cat, and the cat gives the bone.
- Alice gives the cat, and the cat gives Bob the bone.

**Allowlisted frames:** Single copular X is/are/was/were/am P Y; single intransitive X V P Y with no direct object; single adjective/predicate X is Adj P Y; is permitted/able/required to V; explicitly parenthesized event or object; no trigger on a lone P without two sites. Stacked PPs and relative attachments override the single-site forms.

### amb.relative-head

Within a residual scope and before semicolon reset, of precedes a relative marker whose immediately preceding token is a lexicon singular/plural/mass noun.

**Why:** The relative can modify either nominal head.

**Example:** The assistant of the professor who is retired is present.

**Also refuses:** The portrait of the woman that is old is valuable.

**Rewrites (choose the intended reading):**

- The retired assistant of the professor is present.
- The assistant of the retired professor is present.

**Allowlisted frames:** No of; no nominal immediately before marker (e.g. implies that); explicit parentheses fixing the head.

### amb.relative-restriction

In a residual scope, the + lexicon singular or plural nonmass noun immediately precedes a relative marker.

**Why:** Relative restriction versus supplementary assertion should be stated explicitly.

**Example:** The nurses saw the patients who were tired.

**Also refuses:** The workers who were tired left.

**Rewrites (choose the intended reading):**

- The nurses individually saw the tired patients.
- The nurses individually saw the patients, and the patients individually were tired.

**Allowlisted frames:** Explicit comma-who / comma-which supplementary relative (local only); quantified heads; explicitly scoped relative. That immediately following claim, fact, idea, belief, hypothesis, thesis, proposition, statement, view or possibility introduces a content complement; only that frame is exempt.

### amb.relative-coordination

Relative marker precedes and/or, and the residual right side starts with a V predicate, allowing omitted subject sharing.

**Why:** The shared predicate has no explicit subject after the relative.

**Example:** Alice sees the dog that runs and sleeps.

**Also refuses:** Alice inserts a card that is valid and opens an account.

**Rewrites (choose the intended reading):**

- Both Alice sees the running dog and the dog sleeps.
- Alice sees the running dog, and Alice sleeps.

**Allowlisted frames:** Overt subject after coordinator; repeated relative marker; parenthesized relative/predicate operands.

### amb.adverb-attachment

A D token and at least two nonauxiliary V tokens in one residual scope.

**Why:** The adverb does not name the event it qualifies.

**Example:** The lawyer said the client left yesterday.

**Also refuses:** The customer who inserts the card manually enters the code.

**Rewrites (choose the intended reading):**

- The lawyer's statement that the client left occurred yesterday.
- The lawyer said that the client's departure occurred yesterday.
- It is the case both that the customer's card insertion was manual, and that the customer enters the code.
- It is the case both that the customer inserts the card, and that the customer's code entry was manual.

**Allowlisted frames:** One event verb with any auxiliaries; parenthesized event operands; explicitly named event rewrites.

### amb.connective-grouping

Existing numbered-line grouping diagnostic, or ungrouped and plus or in one residual scope.

**Why:** Connective precedence must be visible, not inferred from a comma.

**Example:** Ann sings, and Bob dances or Cal reads.

**Also refuses:** Ann sings and Bob dances, or Cal reads.

**Rewrites (choose the intended reading):**

- (Ann sings and Bob dances) or Cal reads.
- Ann sings and (Bob dances or Cal reads).

**Allowlisted frames:** Gate-recognized explicit Boolean plan; parentheses; both/either (only token cover, never override syntax errors).

### amb.negative-coordination

not precedes and/or in a residual scope without explicit both/either grouping. The and inside if and only if is part of that connective, not coordination.

**Why:** Negation's operand needs an explicit boundary.

**Example:** Rex is not happy or rich.

**Also refuses:** It is not the case that the lamp is lit, and the door is open.

**Rewrites (choose the intended reading):**

- It is not the case that (either Rex is happy or Rex is rich).
- (It is not the case that Rex is happy) or Rex is rich.
- It is not the case that (the lamp is lit and the door is open).
- (It is not the case that the lamp is lit) and the door is open.

**Allowlisted frames:** Canonical outer denial; parenthesized denial/Boolean operands; both/either.

### amb.collective-plural

Plural subject before a closed finite verb, without every/each or explicit individually/together. The counted branch requires a plural subject headed by exactly/at least/at most plus a frozen number; an object measure phrase or singular subject never triggers it.

**Why:** A plural predicate can describe the group or its members.

**Example:** The students lifted the piano.

**Also refuses:** The guards can lift the piano.

**Rewrites (choose the intended reading):**

- The students lifted the piano together.
- Each student lifted the piano.
- At least three labs individually carried the piano.
- At most two labs individually carried the piano.

**Allowlisted frames:** Every/each individual subject; explicit individually/together; named group/event rewrites. Explicit-count subjects with exactly one copular adjective from the positive closed list: happy, ready, awake, asleep, present, absent, tired, hungry, alive, dead, alert, ill, sick, healthy, conscious, unconscious. All other predicates remain refused, including weight, size, number, relation and comparison predicates.

### amb.collective-coordination

and before first V with nonempty subject spans, or and followed by the/a/an plus a nominal continuation in one residual scope. Separate complete clauses and proposition-letter operands are exempt.

**Why:** Nominal conjunction does not specify joint versus separate predication.

**Example:** Alice and Bob lift the piano.

**Also refuses:** Alice lifts the box and the crate.

**Rewrites (choose the intended reading):**

- It is the case both that the first lifter lifts the piano individually, and that the second lifter lifts the piano individually.
- The team consisting of Alice plus Bob lifts the piano together.
- It is the case both that the lifter lifts the box individually, and that the lifter lifts the crate individually.
- Alice lifts the combined box-and-crate load.

**Allowlisted frames:** Separate complete clauses recognized by the gate; explicit parentheses; named group/member rewrites.

### amb.indefinite-generic

Residual clause begins a/an, or a/an follows residual and/or, with a nonfinite nominal continuation. A bare proposition letter a or the subject in a is mortal is not an article.

**Why:** An indefinite subject does not specify generic versus existential force.

**Example:** A dog is friendly.

**Also refuses:** An officer is a guard.

**Rewrites (choose the intended reading):**

- Every dog is friendly.
- Some dog is friendly.
- The typical dog is friendly.

**Allowlisted frames:** Explicit every/some singular alternatives; third option the typical N is an opaque generic. Parentheses alone do not choose generic/existential force.

### amb.bare-plural

Lexicon plural nonmass head immediately before first V, without an initial determiner in the frozen list.

**Why:** A bare plural leaves generic versus existential force unstated.

**Example:** Dogs are dangerous.

**Also refuses:** Boxes are heavy.

**Rewrites (choose the intended reading):**

- Every dog is dangerous.
- Some dog is dangerous.
- The typical dog is dangerous.

**Allowlisted frames:** Explicit every/some singular alternatives; the typical N; any frozen determiner at subject start.

### amb.bare-cardinality

Number in frozen nums or digits immediately precedes lexicon plural/mass noun or listed measure unit, without preceding exactly/least/most/than.

**Why:** A bare count does not state whether it is exact or a lower bound.

**Example:** Two students are happy.

**Also refuses:** Alice carries two kilograms of apples.

**Rewrites (choose the intended reading):**

- Exactly two students are happy.
- At least two students are happy.
- Alice carries exactly two kilograms of apples.
- Alice carries at least two kilograms of apples.

**Allowlisted frames:** Exactly; at least; at most; comparative numerical bounds. Parentheses do not decide a bare cardinal’s meaning.

### amb.some-plural

some immediately precedes a lexicon plural nonmass noun, including explicit binder headers.

**Why:** Plural some does not state the intended minimum cardinality.

**Example:** Some students are happy.

**Also refuses:** Some cats purr.

**Rewrites (choose the intended reading):**

- At least one student is happy.
- At least two students are happy.

**Allowlisted frames:** Some singular or mass noun; at least one; at least two. Boolean/quantifier scope does not decide minimum cardinality.

### amb.modal-flavour

Case-insensitive whole tokens may/must/can (also cannot/can’t); no lexical frame exemption.

**Why:** The modal does not specify the kind of possibility or necessity.

**Example:** The guard may leave.

**Also refuses:** The guard must leave.

**Rewrites (choose the intended reading):**

- Necessarily, the guard leaves.
- Possibly, the guard leaves.
- The guard is permitted to leave.
- The guard is required to leave.
- The guard is able to leave.

**Allowlisted frames:** Only capitalized mid-node May AND names-lexicon membership; May is absent in this checkout. Possibly/necessarily and is permitted/able/required to are outside the token family. Parentheses do not settle flavour.

### amb.comparative-ellipsis

more/less/better/worse than with nonempty tail lacking a V token and not beginning a number.

**Why:** The omitted predicate/argument after than is not uniquely recoverable.

**Example:** Leah likes Patel more than Morgan.

**Also refuses:** Alice likes Bob better than Carol.

**Rewrites (choose the intended reading):**

- Leah likes Patel more than Leah likes Morgan.
- Leah likes Patel more than Morgan likes Patel.
- Leah's liking of Patel exceeds Leah's liking of Morgan.
- Leah's liking of Patel exceeds Morgan's liking of Patel.

**Allowlisted frames:** A complete second clause with an explicit V; numerical comparison; parenthesized full operands. Natural repeated-clause rewrites first.

### amb.conjunction-modifier

At the same parenthesis depth, two finite predicates joined by and require every inner conjunct boundary and the final conjunct to satisfy the positive endpoint grammar in `ambCompletePredicateTail` (frames listed in the v47.3 notes below). The earlier if/when/in/according to and comma-perhaps/allegedly checks also remain. Inspect postposed conditional nodes before decomposing them. A fronted if introduces explicit conditional scope; then resets the clause; if and only if owns its internal and.

**Why:** A conjunct boundary lacks a certified complete predicate endpoint, or a set-off modifier does not specify which conjuncts it qualifies.

**Example:** Leah is happy and Patel is rich if the lamp is lit.

**Also refuses:** Both Leah is happy and Patel is rich if the lamp is lit.

**Rewrites (choose the intended reading):**

- If the lamp is lit, then both Leah is happy and Patel is rich.
- Both Leah is happy and (Patel is rich if the lamp is lit).
- Both (Leah is happy when the lamp is lit) and (Patel is rich when the lamp is lit).
- Both Leah is happy and (Patel is rich when the lamp is lit).
- Both (Leah is happy according to the story) and (Patel is rich according to the story).
- Both Leah is happy and (Patel is rich according to the story).
- Both (Leah is happy in the photograph) and (Patel is rich in the photograph).
- Both Leah is happy and (Patel is rich in the photograph).
- It is the case that perhaps (Leah is happy and Patel is rich).
- Both Leah is happy and (Patel is rich, perhaps).
- The claim that Leah is happy and Patel is rich is alleged.
- Both Leah is happy and (Patel is rich, allegedly).
- The claim that (Leah is happy and Patel is rich) is true only in the story.
- Both Leah is happy and (Patel is rich only in the story).

**Allowlisted frames:** Fronted modifiers; modifier parenthesized with its own conjunct; named joint claim; nominal object coordination without a second predicate. Both alone is not an exemption.

### Known limits

Definite-reference uses one referent per argument. Mass-count, lexical-sense and lexical-category rely on stable repeated meanings, without sense disambiguation. Tense-context assumes one speaker, place and time; no tense conversion is licensed. Non-truth-functional if and gradable-adjective comparison class remain deferred. Pronouns retain the separate cross-statement guards; indexicals retain the same speaker/place/time contract. Unknown nouns and verbs, adjective-separated plural-some heads and unlisted relative shapes are outside the closed coverage. Scope traversal is bounded at 32 and conditional enumeration at 16. Every listed hint rewrite is tested against the full v47 gate; each active family also has a natural inference using a certified rewrite.

Deontic detachment remains certified on the narrow-scope reading by pb's ruling:
MP and MT through “If A, then B ought/should/must/has to/is required to C”.
The gate does not disambiguate three readings on which detachment fails:
(1) wide scope, Broome's ought(if A then B); (2) the information-sensitive or
restrictor reading, including Kolodny & MacFarlane's miners and Kratzer;
(3) the contrary-to-duty or dyadic reading, including Chisholm, Forrester's
gentle murder, and Hansson/Lewis dyadic deontic logic. Certification therefore
presupposes the narrow-scope reading; v47.3 adds no deontic refusal.

## v47.1: ordinary English conditional restrictions

Every surface “if … then,” including schematic variables, denotes an ordinary conditional commitment. “Every / all / no / each N …” remains extensional restricted quantification. Barbara is valid; schematic-if chaining is refused. Universal instantiation of a supplied conditional family followed by factual MP remains valid. The 121 historical form names remain diagnostic candidates; the rules below restrict their certificates. This is a conservative fragment, not a completeness claim for ordinary conditionals.

Legacy refusals retain priority, followed by v47 ambiguity refusals. Each new refusal supplies a source span, `rule`, `why`, `also_refuses`, `hint`, and `rule_source: conditional`. Guards run after every legacy fallback and surface retry, on expanded step references. A refused certificate cannot obtain a material alternative reading. Internal categorical guards retain a distinct tag through FOL substitution; encoding equivalences cannot erase it.

Plain MP and MT, if-to-material-or, factual dilemmas, absorption, and unless-to-not-Q⇒P remain available. MT/destructive dilemma exclude likely, possible, seems, might, must, and probably (including conservatively ambiguous must). A biconditional is a pair of conditional commitments; conjunction bundles and their projection/permutation are allowed. Negation/disjunction of such commitments needs additional semantics. Counterfactual rules remain separate; centering gives material disjunction, not an indicative conditional.

Conditional proof follows the endpoint’s actual dependency graph. A and C must be conditional-free, with no contradictory antecedent. Replace outside A⇒B imports by B, then replay the factual steps. Only exact normalized A matches qualify. Derived imports retain their certified derivations and external premise provenance. Unused lines do not affect discharge. Contingent facts, differing antecedents, hidden lemmas, nested conditional endpoints and bundled imports cannot be smuggled across discharge.

Chaining rewrite: If you mean that every F is H, state it as a quantified claim ('Every F is H'); otherwise give the chained conditional its own premise and support, or restate the argument as modus ponens steps on the actual antecedent.

The table lists every restricted/refused audit schema (FOL variants keep their own IDs). Examples are schematic, with factual A, B, C unless shown otherwise. Every conditional-bearing ` (necessitation)` variant also refuses under its base rule ID: modalized conditional commitments require separate semantics.

| Rule | Why / boundary | Example affected | Fix hint |
|---|---|---|---|
| `cond.schematic_conjunctive_modus_ponens` | MP: plain detachment; McGee/nesting outside common fragment | `If Φ(U..Z) and ... and Ψ(U..Z), then Ω(U..Z)`; `Φ(t_U..t_Z)`; ...; `Ψ(t_U..t_Z)` ⊢ `Ω(t_U..t_Z)` (up to 10 antecedent conjuncts under one consistent substitution for uppercase placeholders `U`, `V`, `W`, `X`, `Y`, `Z`). | Reject nested antecedent or consequent; preserve plain detachment and literal modals |
| `cond.conjunctive_modus_ponens` | MP: plain detachment; McGee/nesting outside common fragment | `If P_1 and ... and P_n, then Q`; `P_1`; ...; `P_n` ⊢ `Q`. | Reject nested antecedent or consequent; preserve plain detachment and literal modals |
| `cond.modus_ponens` | MP: plain detachment; McGee/nesting outside common fragment | `If P, then Q`; `P` ⊢ `Q` (also accepts `When P, Q`, `Whenever P, Q`, and `Q if P`). | Reject nested antecedent or consequent; preserve plain detachment and literal modals |
| `cond.modus_tollens` | MT: classical factual clauses; epistemic MT not licensed | `If P, then Q`; `It is not the case that Q` ⊢ `It is not the case that P`. | Reject modal/evidential A or B and conditional embedding |
| `cond.hypothetical_syllogism` | Valid only under material-if reasoning; ordinary English if is not material. Different conditioning events/selected worlds | `If P, then Q`; `If Q, then R` ⊢ `If P, then R`. | If you mean that every F is H, state it as a quantified claim ('Every F is H'); otherwise give the chained conditional its own premise and support, or restate the argument as modus ponens steps on the actual antecedent. |
| `cond.biconditional_introduction` | BI: biconditional is an explicit pair of conditionals | `If P, then Q`; `If Q, then P` ⊢ `P if and only if Q`. | Keep plain conditional pair; refuse nested conditional sides |
| `cond.biconditional_elimination` | BI: biconditional is an explicit pair of conditionals | `P if and only if Q` ⊢ `If P, then Q` (or `If Q, then P`). | Keep plain conditional pair; refuse nested conditional sides |
| `cond.biconditional_modus_ponens` | MP: plain detachment; McGee/nesting outside common fragment | `P if and only if Q`; `P` ⊢ `Q` (and symmetrically `P if and only if Q`; `Q` ⊢ `P`). | Reject nested antecedent or consequent; preserve plain detachment and literal modals |
| `cond.disjunction_introduction` | EMB: Adams basic language does not supply Boolean conditional propositions | `P` ⊢ `Either P or Q` (or `P or Q`, in either disjunct position). | Keep factual uses; refuse Boolean/disjunctive/negative conditional embedding pending semantics |
| `cond.disjunctive_syllogism` | EMB: Adams basic language does not supply Boolean conditional propositions | `Either P or Q` (or `P or Q`); `It is not the case that P` ⊢ `Q` (and symmetrically when `Q` is negated). | Keep factual uses; refuse Boolean/disjunctive/negative conditional embedding pending semantics |
| `cond.double_negation` | EMB: Adams basic language does not supply Boolean conditional propositions | `It is not the case that it is not the case that P` ⊢ `P`. | Keep factual uses; refuse Boolean/disjunctive/negative conditional embedding pending semantics |
| `cond.schematic_instantiation` | MP: plain detachment; McGee/nesting outside common fragment | `If Φ(U..Z), then Ψ(U..Z)`; `Φ(t_U..t_Z)` ⊢ `Ψ(t_U..t_Z)` (consistent substitution for standalone uppercase `U`, `V`, `W`, `X`, `Y`, `Z` across a single antecedent). | Reject nested antecedent or consequent; preserve plain detachment and literal modals |
| `cond.necessity_elimination` | MOD: modalized conditional probabilities need extra semantics | `Necessarily, P` ⊢ `P` (modal axiom **T**). | Keep conditional-free modal rules; refuse conditional under modal |
| `cond.schematic_existential_introduction` | Q: quantifying conditional commitments needs a budget semantics | `Φ(a)` ⊢ `There is an X such that Φ(X)` (replacing every whole-term occurrence of ground individual `a` with uppercase placeholder `X`..`Z` or `U`..`W`). | Keep factual uses; hold quantified/identity conditional transformations for explicit extension |
| `cond.identity_substitution` | Q: quantifying conditional commitments needs a budget semantics | `a is identical to b` (or `a is identical with b`); `Φ(a)` ⊢ `Φ(b)` (or `Φ(b)` ⊢ `Φ(a)`), replacing every whole-term occurrence of the ground term. | Keep factual uses; hold quantified/identity conditional transformations for explicit extension |
| `cond.constructive_dilemma` | DL: union bound plus factual MP/MT | `Either P_1 or ... or P_n`; `If P_1, then Q_1`; ...; `If P_n, then Q_n` ⊢ `Either Q_1 or ... or Q_n` (`n = 2` or `3`). | Reject nested conditional leaves; destructive case also epistemic leaves |
| `cond.simple_dilemma` | DL: union bound plus factual MP/MT | `Either P_1 or ... or P_n`; `If P_1, then Q`; ...; `If P_n, then Q` ⊢ `Q` (`n = 2` or `3`). | Reject nested conditional leaves; destructive case also epistemic leaves |
| `cond.destructive_dilemma` | DL: union bound plus factual MP/MT | `If P_1, then Q_1`; ...; `If P_n, then Q_n`; `Either it is not the case that Q_1 or ... or it is not the case that Q_n` ⊢ `Either it is not the case that P_1 or ... or it is not the case that P_n` (`n = 2` or `3`). | Reject nested conditional leaves; destructive case also epistemic leaves |
| `cond.contraposition` | Valid only under material-if reasoning; ordinary English if is not material. Different conditioning events/selected worlds | `If P, then Q` ⊢ `If it is not the case that Q, then it is not the case that P` (and the reverse direction). | Disable matcher and all fallback equivalents |
| `cond.de_morgan` | EMB: Adams basic language does not supply Boolean conditional propositions | `It is not the case that (P and Q)` ⊣⊢ `Either (not P) or (not Q)` and `It is not the case that (either P or Q)` ⊣⊢ `(not P) and (not Q)`. | Keep factual uses; refuse Boolean/disjunctive/negative conditional embedding pending semantics |
| `cond.commutation` | EMB: Adams basic language does not supply Boolean conditional propositions | `P and Q` ⊢ `Q and P` and `Either P or Q` ⊢ `Either Q or P`. | Keep conjunction-bundle permutation; refuse disjunction of conditional assertions |
| `cond.exportation` | Valid only under material-if reasoning; ordinary English if is not material. Nested selection/necessity is not conjunction of antecedents | `If (P and Q), then R` ⊢ `If P, then if Q, then R`. | Disable exportation |
| `cond.importation` | Valid only under material-if reasoning; ordinary English if is not material. Closest A-and-B worlds need not be closest A worlds | `If P, then if Q, then R` ⊢ `If (P and Q), then R`. | Disable importation |
| `cond.material_implication` | MI: conditional entails material disjunction, not conversely | `If P, then Q` ⊣⊢ `Either it is not the case that P or Q`. | Keep conditional-to-or; reject or-to-if |
| `cond.distribution` | EMB: Adams basic language does not supply Boolean conditional propositions | `P and (either Q or R)` ⊣⊢ `Either (P and Q) or (P and R)` and `Either P or (Q and R)` ⊣⊢ `(Either P or Q) and (Either P or R)`. | Keep factual uses; refuse Boolean/disjunctive/negative conditional embedding pending semantics |
| `cond.absorption` | A implies A-and-B iff A implies B; not strengthening antecedent | `If P, then Q` ⊢ `If P, then (P and Q)` and `Either P or (P and Q)` ⊢ `P`. | Keep plain same-antecedent absorption; refuse nested conditional leaves |
| `cond.double_negation_introduction` | EMB: Adams basic language does not supply Boolean conditional propositions | `P` ⊢ `It is not the case that it is not the case that P`. | Keep factual uses; refuse Boolean/disjunctive/negative conditional embedding pending semantics |
| `cond.biconditional_modus_tollens` | MT: classical factual clauses; epistemic MT not licensed | `P if and only if Q`; `It is not the case that Q` ⊢ `It is not the case that P` (and symmetrically when `P` is negated). | Reject modal/evidential A or B and conditional embedding |
| `cond.biconditional_chaining` | Valid only under material-if reasoning; ordinary English if is not material. Two-way premises do not fix selected-world transitivity | `P if and only if Q`; `Q if and only if R` ⊢ `P if and only if R`. | If you mean that every F is H, state it as a quantified claim ('Every F is H'); otherwise give the chained conditional its own premise and support, or restate the argument as modus ponens steps on the actual antecedent. |
| `cond.biconditional_commutation` | BI: biconditional is an explicit pair of conditionals | `P if and only if Q` ⊢ `Q if and only if P`. | Keep plain conditional pair; refuse nested conditional sides |
| `cond.negated_conditional` | Valid only under material-if reasoning; ordinary English if is not material. Negation does not assert actual antecedent or actual failure | `It is not the case that if P, then Q` ⊢ `P` and `It is not the case that if P, then Q` ⊢ `It is not the case that Q`. | Refuse both elimination conclusions |
| `cond.universal_modus_tollens` | MT: classical factual clauses; epistemic MT not licensed | `Every A is B`; `It is not the case that c is B` ⊢ `It is not the case that c is an A` (Camestres / Baroco instance). | Reject modal/evidential A or B and conditional embedding |
| `cond.possibility_introduction` | MOD: modalized conditional probabilities need extra semantics | `P` ⊢ `Possibly, P` and `Necessarily, P` ⊢ `Possibly, P`. | Keep conditional-free modal rules; refuse conditional under modal |
| `cond.contradiction_introduction` | EMB: Adams basic language does not supply Boolean conditional propositions | `P`; `It is not the case that P` ⊢ `contradiction`. | Keep factual uses; refuse Boolean/disjunctive/negative conditional embedding pending semantics |
| `cond.modal_duality` | MOD: modalized conditional probabilities need extra semantics | `It is not the case that possibly, it is not the case that P` ⊣⊢ `Necessarily, P` and `It is not the case that necessarily, it is not the case that P` ⊣⊢ `Possibly, P`. | Keep conditional-free modal rules; refuse conditional under modal |
| `cond.modal_distribution` | MOD: K for material implication does not transfer to arbitrary ⇒ | `Necessarily, if P, then Q` ⊢ `If necessarily, P, then necessarily, Q` (axiom **K**), `Necessarily, if P, then Q` ⊢ `If possibly, P, then possibly, Q`, and `Necessarily, (P and Q)` ⊣⊢ `(Necessarily, P) and (Necessarily, Q)`. | Keep conditional-free box/conjunction branch only |
| `cond.counterfactual_to_material` | CF: centering gives only actual not-A-or-B, not indicative ⇒ | `If P_cf, then Q_cf` ⊢ `If P_ind, then Q_ind` (or `Either it is not the case that P_ind or Q_ind`), by weak centering. | Keep or output; refuse indicative-if output |
| `cond.conditional_proof` | CP: outside facts permit strengthening and paradoxes | Subproof `i..j` starting with `Suppose P.` and ending with `Q.` ⊢ `If P, then Q. [i-j]`. | Enforce dependency replay CP below, including nested scopes |
| `cond.reductio` | EMB: Adams basic language does not supply Boolean conditional propositions | Subproof `i..j` starting with `Suppose P.` and ending with `contradiction.` ⊢ `It is not the case that P. [i-j]` (and classical `Suppose it is not the case that P.` ... `contradiction.` ⊢ `P. [i-j]`). | Keep factual uses; refuse Boolean/disjunctive/negative conditional embedding pending semantics |
| `cond.proof_by_cases` | EMB: Adams basic language does not supply Boolean conditional propositions | `Either P_1 or ... or P_n`; subproofs `i_1..j_1` (`Suppose P_1.` ... `R.`) through `i_n..j_n` (`Suppose P_n.` ... `R.`) ⊢ `R. [d,i_1-j_1,...,i_n-j_n]`. | Keep factual uses; refuse Boolean/disjunctive/negative conditional embedding pending semantics |
| `cond.existential_elimination` | EMB: Adams basic language does not supply Boolean conditional propositions | `Some A is B`; subproof `i..j` starting with `Suppose c is an A and c is B.` (for fresh `c`) and ending with `c`-free `Q.` ⊢ `Q. [k,i-j]`. | Keep factual uses; refuse Boolean/disjunctive/negative conditional embedding pending semantics |
| `cond.relational_existential_elimination` | EMB: Adams basic language does not supply Boolean conditional propositions | `R(..., some A, ...)`; subproof `i..j` starting with `Suppose c is an A and R(..., c, ...).` (for fresh `c`) and ending with `c`-free `Q.` ⊢ `Q. [k,i-j]`. | Keep factual uses; refuse Boolean/disjunctive/negative conditional embedding pending semantics |
| `cond.fol_disjunction_introduction` | EMB: Adams basic language does not supply Boolean conditional propositions | `Φ` ⊢ `either (Φ) or (Ψ)` (or `either (Ψ) or (Φ)`). | Keep factual uses; refuse Boolean/disjunctive/negative conditional embedding pending semantics |
| `cond.fol_modus_ponens` | MP: plain detachment; McGee/nesting outside common fragment | `if (Φ) then (Ψ)`; `Φ` ⊢ `Ψ`. | Reject nested antecedent or consequent; preserve plain detachment and literal modals |
| `cond.fol_contradiction_introduction` | EMB: Adams basic language does not supply Boolean conditional propositions | `Φ`; `it is not the case that (Φ)` ⊢ `contradiction`. | Keep factual uses; refuse Boolean/disjunctive/negative conditional embedding pending semantics |
| `cond.fol_double_negation` | EMB: Adams basic language does not supply Boolean conditional propositions | `it is not the case that (it is not the case that (Φ))` ⊢ `Φ`. | Keep factual uses; refuse Boolean/disjunctive/negative conditional embedding pending semantics |
| `cond.fol_double_negation_introduction` | EMB: Adams basic language does not supply Boolean conditional propositions | `Φ` ⊢ `it is not the case that (it is not the case that (Φ))`. | Keep factual uses; refuse Boolean/disjunctive/negative conditional embedding pending semantics |
| `cond.fol_biconditional_introduction` | BI: biconditional is an explicit pair of conditionals | `if (Φ) then (Ψ)`; `if (Ψ) then (Φ)` ⊢ `(Φ) if and only if (Ψ)`. | Keep plain conditional pair; refuse nested conditional sides |
| `cond.fol_biconditional_elimination` | BI: biconditional is an explicit pair of conditionals | `(Φ) if and only if (Ψ)` ⊢ `if (Φ) then (Ψ)` (or `if (Ψ) then (Φ)`). | Keep plain conditional pair; refuse nested conditional sides |
| `cond.fol_existential_introduction` | Q: quantifying conditional commitments needs a budget semantics | `Φ(c)` ⊢ `some v is such that (Φ(v))` (where replacing `v` by `c` in `Φ(v)` yields `Φ(c)`, allowing selective replacement of some or all occurrences of `c`). | Keep factual uses; hold quantified/identity conditional transformations for explicit extension |
| `cond.fol_identity_substitution` | Q: quantifying conditional commitments needs a budget semantics | `a is identical to b`; `Φ(a)` ⊢ `Φ(a/b)` (replacing one or more free occurrences of `a` with `b`, or `b` with `a`, including inside quantifier scopes), where every replaced occurrence is in a safe position (see "Identity substitution: safe positions" below). | Keep factual uses; hold quantified/identity conditional transformations for explicit extension |
| `cond.fol_conditional_proof` | CP: outside facts permit strengthening and paradoxes | Subproof `i..j` starting with `Suppose Φ.` and ending with `Ψ.` ⊢ `if (Φ) then (Ψ). [i-j]`. | Enforce dependency replay CP below, including nested scopes |
| `cond.fol_reductio` | EMB: Adams basic language does not supply Boolean conditional propositions | Subproof `i..j` starting with `Suppose Φ.` and ending with `contradiction.` ⊢ `it is not the case that (Φ). [i-j]` (and classical `Suppose it is not the case that (Φ).` ... `contradiction.` ⊢ `Φ. [i-j]`). | Keep factual uses; refuse Boolean/disjunctive/negative conditional embedding pending semantics |
| `cond.fol_universal_generalization` | Q: quantifying conditional commitments needs a budget semantics | Subproof `i..j` starting with unrestricted `Let c be arbitrary.` (for fresh `c`) and ending with `Φ(c).` ⊢ `every v is such that (Φ(v)). [i-j]`. | Keep factual uses; hold quantified/identity conditional transformations for explicit extension |
| `cond.fol_existential_elimination` | EMB: Adams basic language does not supply Boolean conditional propositions | `some v is such that (Φ(v))`; subproof `i..j` starting with `Suppose Φ(c).` (for fresh `c`) and ending with `c`-free `Ψ.` ⊢ `Ψ. [k,i-j]`. | Keep factual uses; refuse Boolean/disjunctive/negative conditional embedding pending semantics |
| `cond.fol_proof_by_cases` | EMB: Adams basic language does not supply Boolean conditional propositions | `either (Φ) or (Ψ)`; subproof `i_1..j_1` (`Suppose Φ.` ... `Ω.`) and subproof `i_2..j_2` (`Suppose Ψ.` ... `Ω.`) ⊢ `Ω. [d,i_1-j_1,i_2-j_2]`. | Keep factual uses; refuse Boolean/disjunctive/negative conditional embedding pending semantics |
| `cond.notation_equivalence` | ENC: current FOL implies erases indicative/material distinction | `S_readable` ⊣⊢ `S_FOL` (one-step bidirectional conversion between a single-reading controlled-English sentence and its canonical explicit-variable FOL rendering). | Keep same-kind AST rewrites; reject conversion between categorical guards and indicative if |
| `cond.counting_definition` | ENC: folRule fallback may detach or manufacture embedded implications | Definitional equivalences and direct FOL consequences of bounded cardinality expansions (`1`–`5` / `one`–`five`, `at least`, `at most`, `exactly`, `only a is F`, and `no F other than a ...`). | Tag internal material guards; apply conditional checks to user-authored if |
| `cond.description_definition` | ENC: folRule fallback may detach or manufacture embedded implications | Russellian expansion equivalences and direct FOL consequences of `The G P` (`some x (G(x) and P(x)) and at most 1 x G(x)`). | Tag internal material guards; apply conditional checks to user-authored if |
| `cond.unless_elimination` | MP: plain detachment; McGee/nesting outside common fragment | `P unless Q` (or `Unless Q, P`); `It is not the case that Q` ⊢ `P`. "Unless" has its weak reading, `if it is not the case that Q, then P` (which entails `P or Q`, but is not equivalent to it). | Reject nested antecedent or consequent; preserve plain detachment and literal modals |

## v47.2: writer-declared vocabulary

Writers can extend four lexical lists before numbered line 1:

```argcheck-accept schematic instantiation
Names: Schmingus, Flerbbus
1. If X sleeps, then X rests.
2. Schmingus Flerbbus sleeps.
3. Therefore, Schmingus Flerbbus rests. [1,2]
```

The keywords `Names:`, `Nouns:`, `Adjectives:` and `Plural nouns:` are
case-insensitive. Each comma-separated entry is one alphabetic token,
optionally joined by single hyphens; since v47.9.4, capitalized compound names
may also contain spaces (see the v47.9.4 section below). Names retain their capitalization; other
entries are lowercased. Repeated categories and repeated entries are unioned.
Name declarations supply lexical evidence but occurrences still need capitals.
Unknown headers, declarations after line 1, empty entries, spaces within an
entry outside that compound-name grammar, digits outside the Names label grammar, and malformed hyphens are refused. Existing blank-line and fence
options still govern the argument body.

`--name`, `--noun`, `--adjective` and `--plural-noun` are repeatable CLI flags;
each accepts comma lists and unions with the header. Put flags before the file
name. `argcheck --emit-header --name Schmingus,Flerbbus FILE` prints the merged
header once, followed by the numbered argument, for a self-contained copy.
`--emit-header` validates the declarations; it does not certify the inference.

`Nouns:` extends singular count description heads. `Adjectives:` extends the
general adjective list, including multi-modifier descriptions and coordinated
predicates. `Plural nouns:` supplies plural/mass detection only; it never adds
singular witnesses or opens a new positive parsing route. New plural/mass
entries conservatively receive plural detection (no inferred mass/count sense).
No inflection is generated for any declaration.

```argcheck-accept schematic instantiation
Nouns: quuxtron
Adjectives: glorpy
1. If X sleeps, then X rests.
2. The glorpy blue quuxtron sleeps.
3. The glorpy blue quuxtron rests. [1,2]
```

Every declaration-bearing verdict, including `--quiet` and `--paraphrase`,
shows the declared entries actually occurring in the argument. Unused entries
produce warnings, never a refusal by themselves. Unsafe declarations are
refused even if unused. Usage is whole-token, case-insensitive occurrence in
the body, not a claim that a declaration was necessary to certify the proof.

| Rule | Refusal and note |
| --- | --- |
| `decl.token` | An entry is not one alphabetic token, optionally hyphenated. |
| `decl.closed_word` | An entry (or hyphen component) is closed/veto vocabulary: quantities and partitives, collectives, determiners, quantifiers, pronouns/possessives, numerals/ordinals, connectives, negation, modals, expletive-frame words, or an existing generated noun/adjective exclusion. |
| `decl.singular_noun` | A singular noun is a known or declared plural/mass noun, or has the existing non-singular head shape. Collective exclusions are caught by `decl.closed_word`. |
| `decl.name_plural` | A name would override known count-plural or declared plural/mass detection. |
| `decl.name_collision` | A declared name also occurs in lowercase as a built-in or declared common noun/adjective in this argument. |

Each veto supplies a `decl.*` rule and a note with the word, reason and repair.
The shared veto lexicon is generated from the existing semantic exclusions,
not the frequency or vocabulary-size cutoffs. Existing pronoun, indefinite,
bare-plural, `amb.*` and `cond.*` rules remain active. Ambiguity checks union
existing refusals with refusals exposed by declared vocabulary.

```argcheck-reject schematic instantiation
Names: It
1. If it sleeps, then it rests.
2. It sleeps.
3. Therefore, it rests. [1,2]
```

The following semantic lists remain closed and have no flags: expletive-it
frames, distributive copular adjectives, extensional verbs, weather verbs,
content-noun complements and modal frames. In particular, declaring `glorpy`
as an adjective does not license distribution from “Alice and Bob are glorpy”.

Library callers receive header support through `CheckEntailmentGate`, the
`numbered_argument_syntax` and `entailment_gate` builtins, and the shared numbered
argument parsers. Programmatic declarations use
`EntailmentGateOptions{Declarations: Vocabulary{Names: []string{"Schmingus", "Flerbbus"}}}`;
builtin `Spec.Options` accepts the corresponding `declarations` object.
Evaluation-local state follows parsed steps through expansions and retries;
generated global lexicons and shared caches never acquire user entries.
`EmitDeclarationHeader` serializes validated merged settings for transport.

See [README JSON contract](../README.md#declaration-json-contract) for the
`declarations` fields. Without declarations, results retain the v47.1 contract
apart from the catalog version.

### Declaration refusals

A bad declaration fails before the numbered argument is checked, so no step is
certified. The structured rule ID is in `syntax.details.rule`.

Non-name entries must be one alphabetic token, optionally hyphenated:

```argcheck-refused decl.token | one alphabetic token | self-entailment
Nouns: flerb2
1. Alice is a flerb2.
2. Alice is a flerb2. [1]
```

Closed vocabulary (quantities, collectives, numerals, connectives, modals,
pronouns and expletive-frame words) cannot be declared:

```argcheck-refused decl.closed_word | cannot be declared | self-entailment
Nouns: majority
1. Every majority sleeps.
2. Every majority sleeps. [1]
```

A singular noun cannot also be a plural or mass noun:

```argcheck-refused decl.singular_noun | singular noun cannot be a plural | self-entailment
Nouns: glorp
Plural nouns: glorp
1. The glorp sleeps.
2. The glorp sleeps. [1]
```

A declared name cannot override plural detection:

```argcheck-refused decl.name_plural | cannot override plural detection | self-entailment
Names: Glorp
Plural nouns: glorp
1. Glorp sleeps.
2. Glorp sleeps. [1]
```

A name cannot also occur in lowercase as a common noun or adjective in the
same argument:

```argcheck-refused decl.name_collision | cannot also occur in lowercase | self-entailment
Names: Glorp
Nouns: glorp
1. Glorp sleeps.
2. The glorp sleeps.
3. Glorp sleeps. [1]
```

## `schematic instantiation of a premise`

- **Schema:** `Φ(U..Z)` ⊢ `Φ(t_U..t_Z)`, in any frame.
- Exactly one cited schematic premise supplies the uniform family.
  Each standalone uppercase variable U, V, W, X, Y or Z must be replaced at
  every occurrence by the same admissible singular term. Multiple variables
  are allowed; none may remain in the conclusion. Variables may occur anywhere
  allowed by the existing term-slot rules.
- Literal matching preserves quantifiers, frame words, if/then, and/or/not,
  grouping and clause order
  (ignoring case, whitespace and the terminal period). Existing slot checks,
  v46 allowlists, v47.2 declarations, and final `amb.*` and `cond.*` checks
  remain active on both lines. Indefinites, plurals, pronouns and nested
  conditionals remain refused. This schema outputs only the instance; it
  supplies neither chaining nor conditional proof. Descriptions embedding an
  indefinite or quantifier are refused. A real quantified object (such as
  "every hero") must remain unchanged: this schema cannot instantiate that
  object. Subsequent object instantiation still requires the existing
  `relation.object_extensional` check; schematic object slots are allowed.

The closed capture guard runs before term admissibility, so capture receives its
own rule even when another term check would also refuse the substitution.

| Rule | Why | Hint |
| --- | --- | --- |
| `instance.capture` | The substituted term refers to or could be bound by a quantifier in the premise, so the instance would not be an instance of the scheme. | use a term that stands alone (a name or a self-contained description). The guard is deliberately strict: it also refuses any substituted description with a relative clause (who/which/that) or a pronoun; name the thing, or state that instance as its own premise. |

The guard checks substituted terms, not unchanged frame words. It refuses
`that`, `this`, `those`, `these`, `such` (including `is such that`), personal,
possessive, reflexive, relative, interrogative and indefinite pronouns, `the same`,
and schematic U..Z variables recognized by the gate. These are whole-word,
case-insensitive checks (schematic recognition retains uppercase). In an explicit
`is such that` premise scaffold it also refuses introduced binders: `every`,
`all`, `some`, `any`, `no`, `each`, `either`, `neither`. This conservative closed
check does not attempt to resolve antecedents. Names and self-contained
singular descriptions still undergo the ordinary term checks.

```argcheck-accept schematic instantiation of a premise
1. If X is bad and X is cheaply preventable, then we ought to prevent X.
2. Therefore, if the death of the child is bad and the death of the child is cheaply preventable, then we ought to prevent the death of the child. [1]
```

```argcheck-accept schematic instantiation of a premise
1. If X admires Y, then Y trusts X.
2. Therefore, if Alice admires Bob, then Bob trusts Alice. [1]
```

```argcheck-accept schematic instantiation of a premise
Names: Schmingus
1. If X sleeps, then X rests.
2. Therefore, if Schmingus sleeps, then Schmingus rests. [1]
```

Rejected near-misses include partial replacement, inconsistent terms,
connective changes, dropping or adding conjuncts, swapping sides, adding
negation, reordering clauses, changing grouping, inadmissible values and
nested conditionals:

```argcheck-reject schematic instantiation of a premise
1. If X sleeps, then X rests.
2. Therefore, If Alice sleeps, then X rests. [1]
```

```argcheck-reject schematic instantiation of a premise
1. If X sleeps, then X rests.
2. Therefore, If the child sleeps, then the boy rests. [1]
```

```argcheck-reject schematic instantiation of a premise
1. If X sleeps and X eats, then X rests.
2. Therefore, If Alice sleeps or Alice eats, then Alice rests. [1]
```

```argcheck-reject schematic instantiation of a premise
1. If X sleeps and X eats, then X rests.
2. Therefore, If Alice sleeps, then Alice rests. [1]
```

```argcheck-reject schematic instantiation of a premise
1. If X sleeps, then X rests.
2. Therefore, If Alice rests, then Alice sleeps. [1]
```

```argcheck-reject schematic instantiation of a premise
1. If X sleeps, then X rests.
2. Therefore, If Alice sleeps, then Alice does not rest. [1]
```

```argcheck-reject schematic instantiation of a premise
1. If X sleeps, then X rests.
2. Therefore, If a child sleeps, then a child rests. [1]
```

```argcheck-reject schematic instantiation of a premise
1. If X sleeps, then X rests.
2. Therefore, If children sleeps, then children rests. [1]
```

```argcheck-reject schematic instantiation of a premise
1. If X sleeps, then X rests.
2. Therefore, If it sleeps, then it rests. [1]
```

```argcheck-reject schematic instantiation of a premise
1. If X sleeps, then if X eats, then X rests.
2. Therefore, If Alice sleeps, then if Alice eats, then Alice rests. [1]
```

```argcheck-reject schematic instantiation of a premise
1. If X sleeps and X eats, then X rests.
2. Therefore, If Alice eats and Alice sleeps, then Alice rests. [1]
```

```argcheck-reject schematic instantiation of a premise
1. If X sleeps, then X rests.
2. Therefore, If Alice sleeps and Alice eats, then Alice rests. [1]
```

```argcheck-reject schematic instantiation of a premise
1. If (X sleeps or X eats) and X sings, then X rests.
2. Therefore, If Alice sleeps or (Alice eats and Alice sings), then Alice rests. [1]
```

### Documented limit: conditional proof over a contingent premise

`B ⊢ if A then B` is refused under `cond.conditional_proof`: a contingent
fact B does not establish the ordinary conditional under the hypothetical A.
This probe is the reason for retaining the limit:

```argcheck-reject conditional proof
1. The street is wet.
| 2. Suppose the sun shines.
| 3. The street is wet. [1]
4. Therefore, if the sun shines, then the street is wet. [2-3]
```

To apply a general principle to a hypothetical case, instantiate the schematic
conditional; do not use conditional proof over contingent premises.

A situation frame is also a schematic premise:

```argcheck-accept schematic instantiation of a premise
1. Every situation in which X is bad is a situation in which we ought to prevent X.
2. Therefore, every situation in which the death of the child is bad is a situation in which we ought to prevent the death of the child. [1]
```

The frame, real quantifiers and connectives must remain literal; one citation
cannot be supplemented with another premise to perform a different inference:

```argcheck-reject schematic instantiation of a premise
1. Every situation in which X is bad is a situation in which we ought to prevent X.
2. Therefore, every situation in which the death of the child is bad is a situation in which we ought to prevent X. [1]
```

```argcheck-reject schematic instantiation of a premise
1. Every situation in which X is bad is a situation in which we ought to prevent X.
2. Therefore, every situation in which the death of the child is bad is a situation in which we ought to prevent the boy. [1]
```

```argcheck-reject schematic instantiation of a premise
1. Every situation in which X is bad is a situation in which we ought to prevent X.
2. Therefore, some situation in which the death of the child is bad is a situation in which we ought to prevent the death of the child. [1]
```

```argcheck-reject schematic instantiation of a premise
1. Every hero admires X.
2. Therefore, some hero admires Alice. [1]
```

```argcheck-reject schematic instantiation of a premise
1. X sleeps and X rests.
2. Therefore, Alice sleeps or Alice rests. [1]
```

```argcheck-reject schematic instantiation of a premise
1. Every situation in which X is bad is a situation in which we ought to prevent X.
2. The lamp is lit.
3. Therefore, every situation in which the death of the child is bad is a situation in which we ought to prevent the death of the child. [1,2]
```

```argcheck-reject schematic instantiation of a premise
1. X admires every hero.
2. Therefore, Alice admires Bob. [1]
```

```argcheck-reject schematic instantiation of a premise
1. X admires every hero.
2. Alice admires every hero. [1]
3. Bob is a hero.
4. Therefore, Alice admires Bob. [2,3]
```

### Capture near-misses for schematic premise instantiation

```argcheck-refused instance.capture | use a term that stands alone | schematic instantiation of a premise
1. Every situation in which X is bad is a situation in which we ought to prevent X.
2. Therefore, Every situation in which the death in that situation is bad is a situation in which we ought to prevent the death in that situation. [1]
```

```argcheck-refused instance.capture | use a term that stands alone | schematic instantiation of a premise
1. Every situation in which X is bad is a situation in which we ought to prevent X.
2. Therefore, Every situation in which the death of Y is bad is a situation in which we ought to prevent the death of Y. [1]
```

```argcheck-refused instance.capture | use a term that stands alone | schematic instantiation of a premise
1. Every situation in which X is bad is a situation in which we ought to prevent X.
2. Therefore, Every situation in which it is bad is a situation in which we ought to prevent it. [1]
```

```argcheck-refused instance.capture | use a term that stands alone | schematic instantiation of a premise
1. Every situation in which X is bad is a situation in which we ought to prevent X.
2. Therefore, Every situation in which the same death is bad is a situation in which we ought to prevent the same death. [1]
```

```argcheck-refused instance.capture | use a term that stands alone | schematic instantiation of a premise
1. Every situation in which X is bad is a situation in which we ought to prevent X.
2. Therefore, Every situation in which such a death is bad is a situation in which we ought to prevent such a death. [1]
```

```argcheck-refused instance.capture | use a term that stands alone | schematic instantiation of a premise
1. Every situation in which X is bad is a situation in which we ought to prevent X.
2. Therefore, Every situation in which the death of this child is bad is a situation in which we ought to prevent the death of this child. [1]
```

```argcheck-refused instance.capture | use a term that stands alone | schematic instantiation of a premise
1. Every death is such that if X causes that death, then X is guilty.
2. Therefore, Every death is such that if the cause of that death causes that death, then the cause of that death is guilty. [1]
```

## v47.2.1: instance value classes and verb number

Non-copular, copular, relational (including multiple slots), explicit FOL,
relative-clause, scope-conversion, existential-witness, counting and description
instantiation check the **value class** of an individual term. Quantity/partitive
heads such as **half**, **lots**, and **the majority**, plural/mass values, and
indefinites cannot fill an individual instance slot. The check shares the
existing quantity vocabulary and plural classification; there is no second
exclusion list. Existing indefinite-term diagnostics retain their priority.

These newly checked routes do not require schematic name evidence: arbitrary
names such as **a**, sentence-initial **Rex**, **Acme**, and **Robin**, and
lowercase FOL witnesses remain available. Schematic slots, schematic premise
instantiation (#3), and identity sides retain their full checks, including name
evidence. Predicate slots and internal bound variables retain their prior roles.

`term.verb_number` keeps copula/auxiliary number verbatim when matching clauses:
**The fish is hungry** does not reiterate **The fish are hungry**, in either
direction. The same distinction applies to **was/were**, **has/have**, and
**does/do**. Ground readable-to-FOL conversion retains **are** as a distinct
predicate spelling; other auxiliary spellings were already verbatim. Literal
reiteration of **The dog is hungry** remains valid.

Agreement conversion remains only in these schema-specific locations:

- The non-copular universal-instantiation schema can inflect a leading verb
  (`have` → `has`, `do` → `does`, `go` → `goes`, and regular forms) when both
  class and instance heads have unambiguous number and membership uses `is`.
- Readable-to-FOL conversion of universal, universal-negative, particular
  affirmative and particular-negative class predications retains the historical
  copular conversion for known, non-invariant class heads. Invariant or unknown
  heads retain `are` separately.
- Term/predicate comparison retains `am`/`is` tolerance (both singular); this
  is not permission to change the number of a matched clause.

Invariant noun spellings live in one lexicon list, including fish, sheep, deer,
series, species, aircraft and offspring. They never license the retained
agreement conversions. The docs examples and paraphrase golden are unchanged.

The compatibility inventory now records the intended individual-witness
refusals for **Whales are mammals** (V8 and V16 cases 20/21) and **These minds
are aware of something** (negative UI and V16 case 923). Singular controls
preserve the non-copular and bare-generic negative-rule coverage. These are
plural instance refusals, not changes to the corresponding class rules. The
strictness table also includes the existing `term.verb_number` example.

Notation equivalence and FOL reiteration do not instantiate their free
constants. Their scope-conversion checks apply to actual free individual
slots in quantified relation surfaces, not predicate fragments, counting
binders, or escaped literal symbols. Singular lexical heads and names such as
**Atlas**, **Socrates**, and **the Marine Corps** retain their prior behavior.
Numeral-led individual terms remain refused by `term.numeral`, which owns their
one-rule-off diagnostic; numerical counts retain their counting-rule role.

## Additional executable refusal examples

These isolate the recorded refusal; the form labels identify the intended inference
family, not a certificate (refused steps have no certified form).

### `Fitch discharge`

```argcheck-refused Fitch discharge | no cited premise matches conclusion step 3 under any entailment-gate schema | self-entailment
1. %s.
| 2. Suppose %s.
| 3. Therefore, contradiction. [1,2]
4. Therefore, %s. [2-3]
```

### `amb.adverb-attachment`

```argcheck-refused amb.adverb-attachment | amb.adverb-attachment | self-entailment
1. The lawyer said the client left yesterday.
2. Therefore, The lawyer said the client left yesterday. [1]
```

### `amb.bare-cardinality`

```argcheck-refused amb.bare-cardinality | step 1 failed entailment_gate: amb.collective-plural: A plural predicate can describe the group or its members. | self-entailment
1. Two students are happy.
2. Therefore, Two students are happy. [1]
```

### `amb.bare-plural`

```argcheck-refused amb.bare-plural | step 1 failed entailment_gate: amb.collective-plural: A plural predicate can describe the group or its members. | self-entailment
1. Robots sleep.
2. Robots sleep. [1]
```

### `amb.collective-coordination`

```argcheck-refused amb.collective-coordination | amb.collective-coordination | self-entailment
1. Alice and Bob are glorpy.
2. Alice and Bob are glorpy. [1]
```

### `amb.comparative-ellipsis`

```argcheck-refused amb.comparative-ellipsis | amb.comparative-ellipsis | self-entailment
1. Alice likes Bob better than Carol.
2. Therefore, Alice likes Bob better than Carol. [1]
```

### `amb.conjunction-modifier`

```argcheck-refused amb.conjunction-modifier | amb.conjunction-modifier | self-entailment
1. Leah is happy and Patel is rich if the lamp is lit.
2. Therefore, Leah is happy and Patel is rich if the lamp is lit. [1]
```

### `amb.indefinite-generic`

```argcheck-refused amb.indefinite-generic | amb.indefinite-generic | self-entailment
1. A dog is friendly.
2. Therefore, A dog is friendly. [1]
```

### `amb.modal-flavour`

```argcheck-refused amb.modal-flavour | amb.modal-flavour | self-entailment
1. The guard may leave.
2. Therefore, The guard may leave. [1]
```

### `amb.negative-adjunct`

```argcheck-refused amb.negative-adjunct | amb.negative-adjunct | self-entailment
1. Rex is not happy at home.
2. Therefore, Rex is not happy at home. [1]
```

### `amb.negative-indefinite`

```argcheck-refused amb.negative-indefinite | amb.negative-indefinite | self-entailment
1. Alice does not insert a card.
2. Therefore, Alice does not insert a card. [1]
```

### `amb.not-because`

```argcheck-refused amb.not-because | amb.not-because | self-entailment
1. Leah did not leave because the bell rang.
2. Therefore, Leah did not leave because the bell rang. [1]
```

### `amb.pp-attachment`

```argcheck-refused amb.pp-attachment | amb.pp-attachment | self-entailment
1. Every courier sends Parcel to Bob.
2. Alice is a courier.
3. Therefore, Alice sends Parcel to Bob. [1,2]

```

### `amb.relative-coordination`

```argcheck-refused amb.relative-coordination | step 1 failed entailment_gate: amb.relative-restriction: Relative restriction versus supplementary assertion should be stated explicitly. | self-entailment
1. Alice sees the dog that runs and sleeps.
2. Therefore, Alice sees the dog that runs and sleeps. [1]
```

### `amb.relative-head`

```argcheck-refused amb.relative-head | amb.relative-head | self-entailment
1. The portrait of the woman that is old is valuable.
2. Therefore, The portrait of the woman that is old is valuable. [1]
```

### `amb.relative-restriction`

```argcheck-refused amb.relative-restriction | amb.relative-restriction | self-entailment
1. The workers who were tired left.
2. Therefore, The workers who were tired left. [1]
```

### `amb.some-plural`

```argcheck-refused amb.some-plural | step 1 failed entailment_gate: amb.collective-plural: A plural predicate can describe the group or its members. | self-entailment
1. Some cats purr.
2. Therefore, Some cats purr. [1]
```

### `amb.such-that-disjunction`

```argcheck-refused amb.such-that-disjunction | amb.such-that-disjunction | self-entailment
1. The card is green or the card is red such that the lamp is lit.
2. Therefore, The card is green or the card is red such that the lamp is lit. [1]
```

### `comma.exact`

```argcheck-refused comma.exact | premise 3 consequent "d" does not match conclusion 4 "c" verbatim | conjunctive modus ponens
1. A.
2. B.
3. If A and B then D.
4. Therefore, C. [1,2,3]
```

### `cond.absorption`

```argcheck-refused cond.absorption | step 2 failed entailment_gate: amb.conjunction-modifier: A conjunct boundary lacks a certified complete predicate endpoint, or a set-off modifier does not specify which conjuncts it qualifies. | absorption
1. If the rain falls, then the cat sleeps if the bell rings.
2. Therefore, if the rain falls, then it is the case both that the rain falls, and that the cat sleeps if the bell rings. [1]
```

### `cond.biconditional_commutation`

```argcheck-refused cond.biconditional_commutation | cond.biconditional_commutation | biconditional commutation
1. the cat sleeps unless the bell rings if and only if snow falls.
2. Therefore, snow falls if and only if the cat sleeps unless the bell rings. [1]
```

### `cond.biconditional_elimination`

```argcheck-refused cond.biconditional_elimination | cond.biconditional_elimination | biconditional elimination
1. The switch is up if and only if the cat sleeps unless the bell rings.
2. Therefore, if the switch is up, then the cat sleeps unless the bell rings. [1]
```

### `cond.biconditional_introduction`

```argcheck-refused cond.biconditional_introduction | cond.biconditional_introduction | biconditional introduction
1. If the switch is up, then the cat sleeps unless the bell rings.
2. If the cat sleeps unless the bell rings, then the switch is up.
3. Therefore, the switch is up if and only if the cat sleeps unless the bell rings. [1,2]
```

### `cond.biconditional_modus_ponens`

```argcheck-refused cond.biconditional_modus_ponens | cond.biconditional_modus_ponens | biconditional modus ponens
1. The switch is up if and only if the cat sleeps unless the bell rings.
2. the cat sleeps unless the bell rings.
3. Therefore, the switch is up. [1,2]
```

### `cond.biconditional_modus_tollens`

```argcheck-refused cond.biconditional_modus_tollens | cond.biconditional_modus_tollens | biconditional modus tollens
1. the room is likely warm if and only if snow falls.
2. It is not the case that snow falls.
3. Therefore, it is not the case that the room is likely warm. [1,2]
```

### `cond.commutation`

```argcheck-refused cond.commutation | cond.commutation | commutation
1. Either the cat sleeps if the bell rings or the snow falls.
2. Therefore, either the snow falls or the cat sleeps if the bell rings. [1]
```

### `cond.conditional_proof`

```argcheck-refused cond.conditional_proof | cond.conditional_proof | conditional proof
1. The street is wet.
| 2. Suppose the sun shines.
| 3. The street is wet. [1]
4. Therefore, if the sun shines then the street is wet. [2-3]
```

### `cond.conjunctive_modus_ponens`

```argcheck-refused cond.conjunctive_modus_ponens | cond.conjunctive_modus_ponens | conjunctive modus ponens
1. (if the bell rings, then the cat sleeps).
2. Wind blows.
3. Snow melts.
4. If (if the bell rings, then the cat sleeps) and wind blows and snow melts, then rivers rise.
5. Therefore, rivers rise. [1,2,3,4]
```

### `cond.constructive_dilemma`

```argcheck-refused cond.constructive_dilemma | cond.constructive_dilemma | constructive dilemma
1. Either the rain falls or the snow falls.
2. If the rain falls then the cat sleeps if the bell rings.
3. If the snow falls then the road is icy.
4. Therefore, either the cat sleeps if the bell rings or the road is icy. [1,2,3]
```

### `cond.contradiction_introduction`

```argcheck-refused cond.contradiction_introduction | cond.contradiction_introduction | contradiction introduction
1. the cat sleeps if the bell rings.
2. It is not the case that the cat sleeps if the bell rings.
3. Therefore, contradiction. [1,2]
```

### `cond.counterfactual_to_material`

```argcheck-refused cond.counterfactual_to_material | cond.counterfactual_to_material | counterfactual to material
1. If Ben left at noon then Ben would arrive by three.
2. Ben left at noon.
3. Therefore, Ben would arrive by three. [1,2]
```

### `cond.de_morgan`

```argcheck-refused cond.de_morgan | cond.de_morgan | De Morgan
1. It is not the case that it is the case both that the cat sleeps if the bell rings, and that the snow falls.
2. Therefore, either it is not the case that the cat sleeps if the bell rings or it is not the case that the snow falls. [1]
```

### `cond.description_definition`

```argcheck-refused cond.description_definition | cond.description_definition | description definition
1. Some x is such that (x is red).
2. If (the lamp is lit) then (the room is warm).
| 3. Suppose witness is red.
| 4. Therefore, if (the lamp is lit) then (the room is warm). [2]
5. Therefore, if (the lamp is lit) then (the room is warm). [1,3-4]
```

### `cond.destructive_dilemma`

```argcheck-refused cond.destructive_dilemma | cond.destructive_dilemma | destructive dilemma
1. If the rain falls then the road is wet.
2. If the snow falls then the room is likely warm.
3. Either it is not the case that the road is wet or it is not the case that the room is likely warm.
4. Therefore, either it is not the case that the rain falls or it is not the case that the snow falls. [1,2,3]
```

### `cond.disjunction_introduction`

```argcheck-refused cond.disjunction_introduction | cond.disjunction_introduction | disjunction introduction
1. If the lamp is lit, then the room is warm.
2. Therefore, either if the lamp is lit, then the room is warm or the door is open. [1]
```

### `cond.disjunctive_syllogism`

```argcheck-refused cond.disjunctive_syllogism | cond.disjunctive_syllogism | disjunctive syllogism
1. Either (if the lamp is lit, then the room is warm) or the door is open.
2. It is not the case that the door is open.
3. Therefore, if the lamp is lit, then the room is warm. [1,2]
```

### `cond.distribution`

```argcheck-refused cond.distribution | step 1 failed entailment_gate: amb.conjunction-modifier: A conjunct boundary lacks a certified complete predicate endpoint, or a set-off modifier does not specify which conjuncts it qualifies. | distribution
1. It is the case both that the rain falls, and that either the cat sleeps if the bell rings or the street is wet.
2. Therefore, either it is the case both that the rain falls, and that the cat sleeps if the bell rings or it is the case both that the rain falls, and that the street is wet. [1]
```

### `cond.double_negation`

```argcheck-refused cond.double_negation | cond.double_negation | double negation
1. It is not the case that it is not the case that the cat sleeps if the bell rings.
2. Therefore, the cat sleeps if the bell rings. [1]
```

### `cond.double_negation_introduction`

```argcheck-refused cond.double_negation_introduction | cond.double_negation_introduction | double negation introduction
1. the cat sleeps if the bell rings.
2. Therefore, it is not the case that it is not the case that the cat sleeps if the bell rings. [1]
```

### `cond.existential_elimination`

```argcheck-refused cond.existential_elimination | cond.existential_elimination | existential elimination
1. Some dog that sleeps is happy.
2. If the lamp is lit, then the room is warm.
| 3. Suppose z is a dog that sleeps and z is happy.
| 4. Therefore, if the lamp is lit, then the room is warm. [2]
5. Therefore, if the lamp is lit, then the room is warm. [1,3-4]
```

### `cond.fol_biconditional_elimination`

```argcheck-refused cond.fol_biconditional_elimination | cond.fol_biconditional_elimination | FOL biconditional elimination
1. (every x is such that (x is red)) if and only if (if the bell rings then the cat sleeps).
2. Therefore, if (every x is such that (x is red)) then (if the bell rings then the cat sleeps). [1]
```

### `cond.fol_biconditional_introduction`

```argcheck-refused cond.fol_biconditional_introduction | cond.fol_biconditional_introduction | FOL biconditional introduction
1. if (every x is such that (x is red)) then (if the bell rings then the cat sleeps).
2. if (if the bell rings then the cat sleeps) then (every x is such that (x is red)).
3. Therefore, (every x is such that (x is red)) if and only if (if the bell rings then the cat sleeps). [1,2]
```

### `cond.fol_conditional_proof`

```argcheck-refused cond.fol_conditional_proof | cond.fol_conditional_proof | FOL conditional proof
1. atom{"warm"}.
| 2. Suppose atom{"lit"}.
| 3. Therefore, atom{"warm"}. [1]
4. Therefore, if (atom{"lit"}) then (atom{"warm"}). [2-3]
```

### `cond.fol_contradiction_introduction`

```argcheck-refused cond.fol_contradiction_introduction | cond.fol_contradiction_introduction | FOL contradiction introduction
1. every x is such that (if the bell rings then the cat sleeps).
2. it is not the case that (every x is such that (if the bell rings then the cat sleeps)).
3. Therefore, contradiction. [1,2]
```

### `cond.fol_disjunction_introduction`

```argcheck-refused cond.fol_disjunction_introduction | cond.fol_disjunction_introduction | FOL disjunction introduction
1. every x is such that (x is red).
2. Therefore, either (every x is such that (x is red)) or (if the bell rings, then the cat sleeps). [1]
```

### `cond.fol_double_negation`

```argcheck-refused cond.fol_double_negation | cond.fol_double_negation | FOL double negation
1. it is not the case that (it is not the case that (every x is such that (if the bell rings then the cat sleeps))).
2. Therefore, every x is such that (if the bell rings then the cat sleeps). [1]
```

### `cond.fol_double_negation_introduction`

```argcheck-refused cond.fol_double_negation_introduction | cond.fol_double_negation_introduction | FOL double negation introduction
1. every x is such that (if the bell rings then the cat sleeps).
2. Therefore, it is not the case that (it is not the case that (every x is such that (if the bell rings then the cat sleeps))). [1]
```

### `cond.fol_existential_elimination`

```argcheck-refused cond.fol_existential_elimination | cond.fol_existential_elimination | FOL existential elimination
1. Some x is such that (x is red).
2. If (alice is red) then (alice is warm).
| 3. Suppose witness is red.
| 4. Therefore, if (alice is red) then (alice is warm). [2]
5. Therefore, if (alice is red) then (alice is warm). [1,3-4]
```

### `cond.fol_modus_ponens`

```argcheck-refused cond.fol_modus_ponens | cond.fol_modus_ponens | FOL modus ponens
1. If (atom{"lit"}) then (if (atom{"open"}) then (atom{"warm"})).
2. atom{"lit"}.
3. Therefore, if (atom{"open"}) then (atom{"warm"}). [1,2]
```

### `cond.fol_proof_by_cases`

```argcheck-refused cond.fol_proof_by_cases | step 5 failed entailment_gate: cond.fol_modus_ponens: Conditional antecedents and consequents are outside the supported ordinary-if fragment. | FOL proof by cases
1. either (every x is such that (if the bell rings then the cat sleeps)) or (every x is such that (x is blue)).
2. if (every x is such that (if the bell rings then the cat sleeps)) then (some y is such that (y is green)).
3. if (every x is such that (x is blue)) then (some y is such that (y is green)).
| 4. Suppose every x is such that (if the bell rings then the cat sleeps).
| 5. Therefore, some y is such that (y is green). [2,4]
| 6. Suppose every x is such that (x is blue).
| 7. Therefore, some y is such that (y is green). [3,6]
8. Therefore, some y is such that (y is green). [1,4-5,6-7]
```

### `cond.fol_reductio`

```argcheck-refused cond.fol_reductio | step 3 failed entailment_gate: cond.fol_contradiction_introduction: Boolean or quantified transformations of conditional commitments require semantics beyond the supported ordinary-if fragment. | FOL reductio
1. it is not the case that (every x is such that (if the bell rings then the cat sleeps)).
| 2. Suppose every x is such that (if the bell rings then the cat sleeps).
| 3. Therefore, contradiction. [1,2]
4. Therefore, it is not the case that (every x is such that (if the bell rings then the cat sleeps)). [2-3]
```

### `cond.fol_universal_generalization`

```argcheck-refused cond.fol_universal_generalization | cond.fol_universal_generalization | FOL universal generalization
1. Every x is such that (if (x is red) then (x is warm)).
| 2. Let witness be arbitrary.
| 3. Therefore, if (witness is red) then (witness is warm). [1]
4. Therefore, every x is such that (if (x is red) then (x is warm)). [2-3]
```

### `cond.material_implication`

```argcheck-refused cond.material_implication | cond.material_implication | material implication
1. either it is not the case that the rain falls or the snow falls.
2. Therefore, if the rain falls then the snow falls. [1]
```

### `cond.modal_duality`

```argcheck-refused cond.modal_duality | cond.modal_duality | modal duality
1. It is not the case that possibly, it is not the case that the cat sleeps if the bell rings.
2. Therefore, necessarily, the cat sleeps if the bell rings. [1]
```

### `cond.modus_ponens`

```argcheck-refused cond.modus_ponens | cond.modus_ponens | modus ponens
1. Rain falls.
2. If [1] then streets get wet.
3. If [2] then traffic slows.
4. Therefore, traffic slows. [2,3]
```

### `cond.modus_tollens`

```argcheck-refused cond.modus_tollens | cond.modus_tollens | modus tollens
1. If the room is likely warm then streets get wet.
2. It is not the case that streets get wet.
3. Therefore, it is not the case that the room is likely warm. [1,2]
```

### `cond.necessity_elimination`

```argcheck-refused cond.necessity_elimination | cond.necessity_elimination | necessity elimination
1. Necessarily, the cat sleeps if the bell rings.
2. Therefore, the cat sleeps if the bell rings. [1]
```

### `cond.notation_equivalence`

```argcheck-refused cond.notation_equivalence | cond.notation_equivalence | notation equivalence
1. Every cat is a mammal.
2. Therefore, every x is such that (if (x is a cat) then (x is a mammal)). [1]
```

### `cond.possibility_introduction`

```argcheck-refused cond.possibility_introduction | cond.possibility_introduction | possibility introduction
1. the cat sleeps if the bell rings.
2. Therefore, possibly, the cat sleeps if the bell rings. [1]
```

### `cond.proof_by_cases`

```argcheck-refused cond.proof_by_cases | step 5 failed entailment_gate: cond.modus_ponens: Conditional antecedents and consequents are outside the supported ordinary-if fragment. | proof by cases
1. Either the cat sleeps if the bell rings or the snow falls.
2. If the cat sleeps if the bell rings then the street is wet.
3. If the snow falls then the street is wet.
| 4. Suppose the cat sleeps if the bell rings.
| 5. Therefore, the street is wet. [2,4]
| 6. Suppose the snow falls.
| 7. Therefore, the street is wet. [3,6]
8. Therefore, the street is wet. [1,4-5,6-7]
```

### `cond.reductio`

```argcheck-refused cond.reductio | step 3 failed entailment_gate: cond.contradiction_introduction: Boolean or quantified transformations of conditional commitments require semantics beyond the supported ordinary-if fragment. | reductio
1. It is not the case that the cat sleeps if the bell rings.
| 2. Suppose the cat sleeps if the bell rings.
| 3. Therefore, contradiction. [1,2]
4. Therefore, it is not the case that the cat sleeps if the bell rings. [2-3]
```

### `cond.relational_existential_elimination`

```argcheck-refused cond.relational_existential_elimination | cond.relational_existential_elimination | relational existential elimination
Names: Rex, Leah
1. Some dog admires Leah.
2. If the lamp is lit then the room is warm.
| 3. Suppose Rex is a dog and Rex admires Leah.
| 4. Therefore, if the lamp is lit then the room is warm. [2]
5. Therefore, if the lamp is lit then the room is warm. [1,3-4]
```

### `cond.schematic_conjunctive_modus_ponens`

```argcheck-refused cond.schematic_conjunctive_modus_ponens | cond.schematic_conjunctive_modus_ponens | schematic conjunctive modus ponens
1. If X is red and X is warm then if X is wet then X is slippery.
2. Rex is red.
3. Rex is warm.
4. Therefore, if Rex is wet then Rex is slippery. [1,2,3]
```

### `cond.schematic_instantiation`

```argcheck-refused cond.schematic_instantiation | cond.schematic_instantiation | schematic instantiation
1. Alice is ready.
2. If X is ready then if X had been struck then X would have lit.
3. Therefore, if Alice had been struck then Alice would have lit. [1,2]
```

### `cond.schematic_instantiation_of_a_premise`

```argcheck-refused cond.schematic_instantiation_of_a_premise | cond.schematic_instantiation_of_a_premise | schematic instantiation of a premise
1. If X sleeps then if X eats then X rests.
2. Therefore, If Alice sleeps then if Alice eats then Alice rests. [1]
```

### `cond.simple_dilemma`

```argcheck-refused cond.simple_dilemma | cond.simple_dilemma | simple dilemma
1. Either the cat sleeps if the bell rings or the snow falls.
2. If the cat sleeps if the bell rings then the game is cancelled.
3. If the snow falls then the game is cancelled.
4. Therefore, the game is cancelled. [1,2,3]
```

### `cond.universal_modus_tollens`

The conditional restriction still applies; v47.9 also refuses the predicate's
`likely` modifier, whose bare-predicate diagnostic is reported first.

```argcheck-refused cond.universal_modus_tollens | state the scope: "Every N is such that that N …" | universal modus tollens
1. Every man is likely mortal.
2. It is not the case that Zeus is likely mortal.
3. Therefore, it is not the case that Zeus is a man. [1,2]
```

### `cond.unless_elimination`

```argcheck-refused cond.unless_elimination | cond.unless_elimination | unless elimination
1. the cat sleeps if the bell rings unless the battery is dead.
2. It is not the case that the battery is dead.
3. Therefore, the cat sleeps if the bell rings. [1,2]
```

### `coordination.clause`

```argcheck-refused coordination.clause | write 'Both ... and ...', use parentheses, or split into two premises. | conjunction elimination
1. Ann believes both Bob sings and Cal dances.
2. Therefore, Cal dances. [1]

```

### `counting definition`

```argcheck-refused counting definition | counting definition | counting definition
1. Only Alpha is red.
2. Therefore, Something is red. [1]

```

### `explicit-variable FOL`

```argcheck-refused explicit-variable FOL | explicit-variable FOL | self-entailment
1. every x is such that x is red.
2. Therefore, x is red. [1]
```

### `identity.safe_position`

```argcheck-refused identity.safe_position | "a cat" here is not the subject of a plain clause (an object, passive or raising position). If the step is sound, state it as a premise | identity substitution
1. Tom admires a cat.
2. A cat is identical to Felix.
3. Therefore, Tom admires Felix. [1,2]
```

### `notation equivalence`

```argcheck-refused notation equivalence | notation equivalence | notation equivalence
1. Every student admires some teacher.
2. Therefore, every x is such that (if (x is student) then (some y is such that ((y is teacher) and (x admires y)))). [1]
```

### `opener.adverb`

```argcheck-refused opener.adverb | move it out, state the claim plainly, or reword the phrase so the sentence starts with its subject (e.g. 'Rationalist notions that are deeply held ...' instead of 'Deeply held rationalist notions ...'). | schematic instantiation
1. If X arrives then X wins.
2. Likely the team arrives.
3. Therefore, likely the team wins. [1,2]
```

### `opener.frame`

```argcheck-refused opener.frame | move it out, state the claim plainly, or reword the phrase so the sentence starts with its subject (e.g. 'Rationalist notions that are deeply held ...' instead of 'Deeply held rationalist notions ...'). | schematic instantiation
1. If X is registered then X is eligible.
2. In 2019 the firm is registered.
3. Therefore, in 2019 the firm is eligible. [1,2]
```

### `opener.ing_frame`

```argcheck-refused opener.ing_frame | move the frame into each clause, or state the framed claim as its own premise | conjunction elimination
1. Swimming is healthy and the lamp is lit.
2. Therefore, swimming is healthy. [1]
```

### `opener.ly_exception`

```argcheck-refused opener.ly_exception | move the adverb into each clause, or state the framed claim as its own premise | double negation
1. It is not the case that it is not the case that daily the lamp is lit.
2. Therefore, daily the lamp is lit. [1]
```

### `relation.object_extensional`

```argcheck-refused relation.object_extensional | "some hero" here is an object of "admires", which may be intensional (as in 'seeks', 'awaits'). If the step is sound, state the instance as a premise | relational existential generalization
1. Lois admires Bruce.
2. Bruce is a hero.
3. Therefore, Lois admires some hero. [1,2]

```

### `scope.description_negation`

```argcheck-refused scope.description_negation | add 'There is exactly one present king of France' and name it, or keep the wide negation | notation equivalence
1. It is not the case that the present king of France is bald.
2. Therefore, the present king of France is not bald. [1]
```

### `scope.elided_copula`

```argcheck-refused scope.elided_copula | repeat the subject and verb: 'or the men are fish' | self-entailment
1. Either the men are quiet or fish.
2. Therefore, either the men are quiet or the men are fish. [1]
```

### `scope.mixed_andor`

```argcheck-refused scope.mixed_andor | use either...or / both...and, or parentheses to group | self-entailment
1. Ann sings and Bob dances or Cal reads.
2. Therefore, Ann sings. [1]
```

### `slot.description_shape`

```argcheck-refused slot.description_shape | state the existential claim as its own premise | self-entailment
1. The robot that is red is red.
2. Therefore, Something is red. [1]

```

### `slot.indefinite_object`

```argcheck-refused slot.indefinite_object | an indefinite there need not pick anything out, so the schema cannot be instantiated with it. State the existence claim as its own premise, e.g. "There is a sloop that Lois wants." | schematic instantiation
1. If Lois wants X then X exists.
2. Lois wants a sloop.
3. Therefore, a sloop exists. [1,2]
```

### `slot.indefinite_written`

```argcheck-refused slot.indefinite_written | otherwise write the phrase itself into the rule | schematic instantiation
1. If Rex is a X then Fido is a X.
2. Rex is a dog.
3. Therefore, Fido is a dog. [1,2]
```

### `slot.letter_in_name`

```argcheck-refused slot.letter_in_name | slot.letter_in_name | modus ponens
1. If Model U is red then Model U is warm.
2. Model U is red.
3. Therefore, Model U is warm. [1,2]
```

### `slot.modified_quantifier`

```argcheck-refused slot.modified_quantifier | name any numeral-led term | self-entailment
1. Every poet is mortal.
2. Just one senator is a poet.
3. Therefore, just one senator is mortal. [1,2]
```

### `slot.one_type`

```argcheck-refused slot.one_type | premise 1 "if x sleeps then x rests" does not match conclusion 2 "if %s sleeps then %s rests" verbatim | self-entailment
1. If X sleeps then X rests.
2. Therefore, if %s sleeps then %s rests. [1]
```

### `slot.quantity`

```argcheck-refused slot.quantity | name any numeral-led term | self-entailment
1. Every red thing is warm.
2. A minority of robots is a red thing.
3. Therefore, A minority of robots is warm. [1,2]

```

### `syntax`

```argcheck-refused syntax | syntax | self-entailment
1. Perhaps Ann sings, and Bob dances.
2. Therefore, Bob dances. [1]
```

### `term.clause_inside`

```argcheck-refused term.clause_inside | state the existential claim as its own premise | self-entailment
1. It is alleged that Alpha is red.
2. Therefore, Something is red. [1]

```

### `term.indefinite_singular`

```argcheck-refused term.indefinite_singular | term.indefinite_singular | universal instantiation
1. Every guard is awake.
2. A guard is a guard.
3. Therefore, a guard is awake. [1,2]
```

### `term.numeral`

```argcheck-refused term.numeral | premise 1 "42 is divisible by six" does not match conclusion 2 "42 is divisible by three" verbatim | self-entailment
1. 42 is divisible by six.
2. Therefore, 42 is divisible by three. [1]
```

### `term.possessive_cross_statement`

```argcheck-refused term.possessive_cross_statement | term.possessive_cross_statement | modus ponens
1. If John helps his wife then the alarm sounds.
2. John helps his wife.
3. Therefore, the alarm sounds. [1,2]
```

### `term.pronoun_cross_statement`

```argcheck-refused term.pronoun_cross_statement | term.pronoun_cross_statement | self-entailment
1. They sing.
2. Therefore, they sing. [1]
```

### `term.verb_number`

```argcheck-refused term.verb_number | term.verb_number | self-entailment
1. The dog is hungry.
2. Therefore, the dog are hungry. [1]
```

### `unless.anaphor`

```argcheck-refused unless.anaphor | name any numeral-led term | biconditional modus tollens
1. Every student passes unless he fails the exam.
2. It is not the case that he fails the exam.
3. Therefore, every student passes. [1,2]
```

### v47.3: conjunction endpoint allowlist (M) and literal object domains

Removed `amb.object-domain` under pb’s 11/21 ruling: premises are read literally;
“every other” readings of a literal quantifier are false premises, not holes.

`amb.conjunction-modifier` now requires a recognized complete endpoint for
an unparenthesized final conjunct after two finite predicates. The positive
frames are: copula + one built-in adjective (or home/here/there); copula +
a/an/the + built-in adjective modifiers + singular noun; a closed
`frameIntransitives` verb with no complement; a closed `frameTransitives`
verb with a built-in name or determiner + adjective modifiers + singular
noun. Copular/verb negation may precede the complement. No trailing adjunct,
PP, or clause is admitted by these frames. Declarations do not enlarge them.
The older modifier checks remain as additional restrictions, so this change
cannot remove a previous refusal. This is deliberately conservative about
unrecognized predicates, not a claim that all excluded strings are ambiguous.

Parentheses around the modified conjunct explicitly restrict its scope;
fronted conditionals, nominal coordination, and opaque propositional letters
retain their existing handling. The existing catalog's parenthesized and
fronted rewrite hints are exercised by `TestV47Catalog`.

```argcheck-refused amb.conjunction-modifier | amb.conjunction-modifier | conjunction elimination
1. Alice is happy and Bob is rich on paper.
2. Therefore, Alice is happy. [1]
```

Additional closed endpoint frames preserve existing scoped controls: disjunctions
whose two endpoints pass the same test; `would have lit/warmed`; `is cheaply
preventable`; `give(s)` + a name + a nominal object; and `lift(s)` + a nominal
object + `individually`. `enter(s)`, `give(s)`, `lift(s)`, and `greet(s)` are also recognized locally by this
endpoint grammar; the shared transitive verb list is unchanged. Bob, Cal, Rex, Bill, John, and Tom supplement the frozen name list. The named joint
claim frame `The claim that ... is alleged` explicitly attributes the whole
claim. These narrow additions avoid the known cost of a stricter inversion on
the catalog's own examples; they do not admit arbitrary adjuncts.

Compatibility frames also admit `lifted` with a nominal object, bare `sounds`,
and possessive determiners his/her/its/their/my/your/our with the same
adjective + singular-noun object grammar. A comma immediately before an
explicit disjunction is grouping punctuation. The logical scaffolds “it is
the case that”, “it is not the case that”, and “it is the case both that”
are operators, not lexical copular predicates; their embedded predicates
still face the endpoint check. These boundaries preserve existing compatibility
controls without allowing trailing hedges through the wrappers.

### v47.4: inner conjunction boundaries, declarations and counting scope

`amb.conjunction-modifier` now checks each same-depth conjunct endpoint before
resetting at `and`. A comma-set-off segment or parenthetical adjunct at an inner
boundary cannot be silently dropped. The check is structural, independent of
hedge spelling and vocabulary declarations. A lone grouping comma before `and`
is allowed. Parentheses enclosing an entire conjunct fix its modifier scope;
parentheses enclosing only the adjunct do not. A hedge inside the first conjunct
before its predicate remains admissible.

The positive boundary frames are the v47.3 endpoint frames: copula plus a built-in
adjective or home/here/there; copula plus a/an/the and an adjective-modified
singular noun; closed intransitive without a complement; closed transitive with
a built-in name or determiner/adjectives/singular noun. Scoped compatibility
frames include disjunctions, would have lit/warmed, is cheaply preventable,
give(s) plus name plus nominal, lift(s) plus nominal plus individually, and
enter(s)/greet(s)/lifted/sounds. No arbitrary set-off segment is an allowlisted
frame. Fronted conditional and named joint-claim scopes retain their handling.

```argcheck-refused amb.conjunction-modifier | conjunct boundary | conjunction elimination
1. Alice is happy and Bob is rich, as far as Cal knows, and Dan is tall.
2. Therefore, Alice is happy. [1]
```

```argcheck-accept conjunction elimination
1. Alice is happy and (Bob is rich, as far as Cal knows) and Dan is tall.
2. Therefore, Alice is happy. [1]
```

v47.4 also made `decl.closed_word` veto built-in sentence adverbs/hedges, event
adverbs and modifier-frame words. **v47.5 removed that extension** (pb ruling,
"Declarations are trusted stipulations": declared words are read as declared and
shown in the output). The original closed-class vetoes (quantity, collective,
numeral, connective, modal, expletive-frame vocabulary and generated lexical
exclusions) remain. Declaration refusals expose a structured `refusal` in result
details, including a span naming the declaration token. A declared hedge does
not escape the boundary rule: `Names: Supposedly` with "Bob is rich,
Supposedly, and Dan is tall" is still refused by `amb.conjunction-modifier`.

```argcheck-refused decl.closed_word | cannot be declared | conjunction elimination
Names: every
1. Alice is happy and Bob is rich.
2. Therefore, Alice is happy. [1]
```

`amb.quantifier-order` counts exactly N, at least N, at most N, no, most, few,
several, many, more than N, fewer than N and bare numerals as noncommuting
binders in relation slots. N uses the closed counting numeral grammar (digits
or listed numeral words). Copular predicate nominals are not relation binders.
Same-type universals commute. Explicit `is such that` binders fix their own
scope; their residual bodies are still inspected.

```argcheck-accept non-copular universal instantiation
1. Every student read exactly one book.
2. Alice is a student.
3. Therefore, Alice read exactly one book. [1,2]
```

Under v47.5 the preceding every-first sentence is accepted with the for-each advisory.
These two explicit readings remain available. The narrow reading supports
instantiation; the wide reading is tested as a literal premise and reiteration.
It does not entail that Alice read only one book.

```argcheck-accept non-copular universal instantiation
1. Every student is such that that student read exactly one book.
2. Alice is a student.
3. Therefore, Alice read exactly one book. [1,2]
```

```argcheck-accept self-entailment
1. Exactly one book is such that every student read that book.
2. Therefore, exactly one book is such that every student read that book. [1]
```

`TestV474HintRewrites` checks both complete arguments. `TestV474R4Attempts`
checks the eleven original external r4 fixtures and their structured rule IDs.

### v47.5: declarations are trusted stipulations

v47.5 removes the v47.4 adverb/hedge extension of `decl.closed_word` (see the
v47.4 declarations note above).

### v47.5: every/each/all-first scope convention

“Every X is Y” means “for each X, that X is Y”. A leading every/each/all N
(including all the N) takes scope over its predicate's quantities, raising
frames and same/different language. Universal instantiation and distribution
use that reading across the existing copular, non-copular, relational,
prepositional, schematic and plural-all routes. This does not add inference
forms or license the inverse reading (one shared object for everyone).

Successful steps using such a premise with scope-sensitive predicate vocabulary
carry `note.every_wide_scope` in their text and JSON notes, independently of
`StrictNotes`. For example: Read as: for each student, that student read exactly
one book. For clarity, write "Each student read exactly one book" or "Every
student is such that that student read exactly one book". This is an advisory,
never a refusal. Plain "Every student read every book" needs no note.

Existential-first and other non-every/each/all-first mixed binders remain
refused by `amb.quantifier-order`. Quantifier negation, indefinite-singular
objects, counted plurals, class mismatches and all other refusal families stay
in force. Explicit `is such that` scaffolds retain their existing checks and
need no convention advisory.

The convention also applies inside explicit negation. In "It is not the case
that (every student greets some teacher)", the bracketed every-first sentence
has its one conventional reading (for each student, that student greets some
teacher), and the outer negation scopes over all of it, so the sentence is not
reported as `amb.quantifier-order`. "Every student does not greet some teacher"
(negation inside the every-first sentence) stays refused by
`amb.quantifier-negation`.

```argcheck-accept relative clause inference
1. Every student is such that that student is a friend of exactly one teacher.
2. Alice is a student.
3. Therefore, Alice is a friend of exactly one teacher. [1,2]
```

### v47.6: verb forms stay verbatim through instantiation

A singular every/each subject never licenses a verb-form change. The non-copular
universal instantiation route previously tried third-person singular inflection
of the premise verb. That fallback could change past `cut`, `put`, `hurt`,
`read` or `set` into present tense, and could repair ungrammatical `walk` to
`walks`. It is now refused with `term.inflection_verbatim`; no new rule ID is
introduced. Keep the verb exactly as in the premise ("Alice cut the paper").
The relational, each, plural-all and explicit-scaffold routes retain their
existing verb-alternation refusals. Verbatim every-first counting still carries
`note.every_wide_scope`.

```argcheck-refused term.inflection_verbatim | keep the verb exactly as in the premise | non-copular universal instantiation
1. Every student cut the paper.
2. Alice is a student.
3. Therefore, Alice cuts the paper. [1,2]
```

```argcheck-accept non-copular universal instantiation
1. Every student cut the paper.
2. Alice is a student.
3. Therefore, Alice cut the paper. [1,2]
```

#### v47.6 part b: singular-subject agreement

An every/each subject takes the singular verb ("Every student walks the dog")
or a past form ("Every student walked the dog"). Copying the malformed verb
verbatim does not rescue `Every student walk the dog`. Instantiation refuses
that premise under `term.inflection_verbatim`.

The bounded verb-form lexicon checks that the head token equals the base but
neither the singular nor the past form. Unknown verbs are not guessed from
suffixes. Base/past homographs (`cut`, `put`, `hurt`, `read`, `set`, `hit`)
remain usable verbatim. Modals and `do`/`does`/`did` are exempt from this check;
modal premises retain their independent `amb.modal-flavour` refusal.

The shared guard covers non-copular and relational instantiation, schematic
premise instances, and the original premise behind scope-expanded and counting
certificates. Opaque premise repetition does not instantiate the predicate.

### v47.7: lexical and subject-number tightenings

These four checks only remove certificates; they never create a new inference.

- `input.non_ascii_letter` checks every original numbered statement (including
  unused premises). The hole is Latin-confusable letters, not non-Latin scripts,
  so it is an allowlist of scripts. Each word token must be single-script, from:
  Latin (ASCII, or the explicit Latin-1 Supplement/Latin Extended-A string in
  `v477_lexical.go`); CJK (Han, Hiragana, Katakana, Hangul, plus ー and 々, as one
  group so 東京タワー is one script); Arabic; Hebrew; Thai; Lao; and the Indic
  scripts Devanagari, Bengali, Gurmukhi, Gujarati, Tamil, Telugu, Kannada and
  Malayalam. Greek, Cyrillic, Armenian, Cherokee, Coptic, other Latin letters and
  every unlisted script are refused in any token, and so is any mixed-script
  token (`nοt` with a Greek omicron, `Tok東京`). So `東京 is a city` is VALID and
  `Москва is a city` is refused. Symbols, curly punctuation and combining marks
  retain their existing handling. Repair: retype the word in plain letters
  ("not"); write a Greek or Cyrillic name in Latin letters (Moskva), or declare it.
- `input.function_word_typo` checks the same statements for unknown tokens one
  insertion, deletion, substitution or adjacent transposition from **not, never,
  no, none, every, each, all, some, any, only, if, then, or, and**. Repository
  lexical membership or an argument declaration exempts the token. Ties use this
  fixed word order. The hint names the candidate: `possible misspelling of "never"`.
  Digit-bearing tokens remain whole (`n3ver`).
- The historical every-first adverbial vocabulary is superseded by the v47.9
  bare-predicate check below. Its lexical restriction remains in force.
- `term.inflection_verbatim` now treats all/all-the plus a noun in both number
  lists (and the existing number-invariant noun catalog) as plural. Conjoined
  subjects are plural too. Instantiation/distribution cannot use these as a
  singular universal; write `Every sheep sheds wool`. Every/each sheep remains
  singular, including past `Every sheep shed wool`. This does not add a shed
  inflection to the verb conversion machinery.

The additional reviewed predicate spellings in `v477_lexical.go` fill lexical
classification gaps only; they grant no new inference or inflection conversion.
See [v47.7 validation](v47.7-validation.md) for the corpus cost and route audit.

### v47.8: whole-input characters, all-subject number and predicate PPs

Before parsing declarations or numbered statements, the syntax parser checks
the NFC spelling against the character allowlist. The entailment gate NFC-normalizes the
input and checks every code point. Printable ASCII, tab/LF/CR, the v47.7 Latin
letter and safe-script inventories, and the closed `v478Punctuation` inventory
are admitted. Safe-script tokens must remain single-script (the CJK group may
mix its scripts). Other letters retain `input.non_ascii_letter`; other code
points produce `input.disallowed_character`, naming the Unicode code point,
Unicode name and physical input line. No combining marks left after NFC,
format controls, full-width forms, private-use characters or unassigned code
points are admitted. NFC cannot create a new proof: when normalization changes
the text, a passing argument must also pass using its original spelling.

Every `all`/`all the` subject is plural, whatever its parsed head noun: regular
plurals, irregular plurals, undeclared invariant nouns, declared nouns, mass
nouns and nationality nouns all receive the same treatment. Instantiation and
distribution retain the verbatim-inflection refusal and the suggestion to use
singular `every N`. `Every` and `each` retain their existing number behavior.

The historical predicate-PP allowlist is superseded by the v47.9 bare-predicate
check below. Governed frames and their existing lexical checks remain.

### v47.8.1: declaration function-word lookalikes

`decl.function_word_lookalike` checks all four declaration categories (`Names:`,
`Nouns:`, `Adjectives:`, `Plural nouns:`), including the corresponding CLI flags
`--name`, `--noun`, `--adjective`, `--plural-noun` and library `Vocabulary` entries.
It decomposes each entry with NFD, removes Mn marks, and Unicode case-folds,
checking the whole entry and each hyphen/space/apostrophe part. Closed function
words of at most three letters match exactly; longer words also match one
insertion, deletion, substitution or adjacent transposition. The single inventory
is `declarationFunctionWords` in `validation/v4781_declarations.go`, assembled
from documented existing closed sets plus the required negation/frequency words.
Generated open-class noun/adjective exclusions are not fuzzy targets.

Existing `decl.closed_word` refusals retain their ID. The new refusal names the
matched function word, asks the author to choose another word, and reports the
physical declaration line in `details.line` and the diagnostic. Flag-only library
entries have no source line. Token syntax and all earlier gates remain enforced;
normalization is only a refusal key and never rewrites proof text or vocabulary.
See [v47.8.1 validation](v47.8.1-validation.md) for regressions and sweep costs.

```argcheck-refused decl.function_word_lookalike | choose another word | universal instantiation
Adjectives: ńot
1. Every student is ńot happy.
2. Alice is a student.
3. Therefore, Alice is ńot happy. [1,2]
```

### v47.9: bare predicates in every-first premises

Whenever a rule consumes an every/each/all/all-the-first premise's predicate,
that predicate must consist of the verb and its own arguments. This includes
universal syllogism, contraposition, distribution, relational/n-place and
schematic routes, not just universal instantiation. Whole-clause propositional
reuse and name-subject sentences are unchanged. See the complete route inventory
and measured costs in [v47.9 validation](v47.9-validation.md).

The closed argument grammar admits direct objects; copular adjectives or NPs;
NP-internal modifiers, PPs and checked relative clauses; passive by-agents; the governed
verb/recipient/adjective PP frames; and the already supported raising/control
infinitival complements. An infinitival VP must itself be bare: `fails to sleep`
is allowed, `fails to sleep in the garden` is not. The existing lexical guard
still applies: a listed PP frame does not independently certify an unregistered
verb (`relies on Bob` and `listens to the radio` remain refused).

Outside the closed complement shapes below, leftover predicate material, including frequency/manner adverbs,
locative/temporal PPs, hedges, or conditional clauses, receives
`amb.every_trailing_modifier` with the hint
`state the scope: "Every N is such that that N …"`. This replaces the old
adverbial/PP allowlists on these routes. Those lists remain available to other
checks, including conjunction-modifier frames. Negation and negative adverbs
retain `amb.quantifier-negation`; character, declaration and plural-all checks
are unchanged. Quantity determiners within object NPs remain supported.

```argcheck-refused amb.every_trailing_modifier | state the scope: "Every N is such that that N …" | non-copular universal instantiation
1. Every student sleeps in the garden.
2. Alice is a student.
3. Therefore, Alice sleeps in the garden. [1,2]
```

```argcheck-refused amb.every_trailing_modifier | state the scope: "Every N is such that that N …" | universal syllogism
1. Every student is a person.
2. Every person is happy in the main.
3. Therefore, every student is happy in the main. [1,2]
```

Explicit `is such that` fixes scope and bypasses the bare-predicate check.
As of the v47.9.2 scaffold addendum, this does not exempt trailing hedges:
`amb.scaffold_trailing_hedge` applies as described below; v47.9 item 15 is withdrawn.
The bound placeholder is now alphabetic, so no fabricated numeral triggers
`amb.bare-cardinality`. Other syntax, instance and ambiguity checks still apply.

```argcheck-accept non-copular universal instantiation
1. Every student is such that that student sleeps in the garden.
2. Alice is a student.
3. Therefore, Alice sleeps in the garden. [1,2]
```

```argcheck-accept non-copular universal instantiation
1. Every student was praised by the mayor.
2. Alice is a student.
3. Therefore, Alice was praised by the mayor. [1,2]
```

Predicate-NP relatives must themselves have a bare VP. The fix-pass ruling
supersedes the original addendum exemption for the following example.

```argcheck-refused amb.every_trailing_modifier | state the scope: "Every N is such that that N …" | universal syllogism
1. Every student is a person who is happy in the garden.
2. Every person who is happy in the garden is rich.
3. Therefore, every student is rich. [1,2]
```

Conditional scaffolds remain outside coverage: neither postposed `if` nor
fronted `if …, then` inside `is such that` currently supplies a reusable
conditional certificate. `term.clause_inside` and `comma.exact` are unchanged.
Write `If Bob is rich, then every student is happy`, establish Bob's richness,
and instantiate the resulting universal. Scaffold syllogisms that change
`that person` to `that student` also remain refused; instantiate instead.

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

Fix pass 3 (ruling 5c): a predicate-NP `P which/whom` relative may instead
have exactly one balanced parenthesized body ending the predicate. Its contents
are explicit-scope notation and are not rechecked by `v479Predicate`. A second
group or any text after the closing bracket refuses. Subject-restrictor parsing
and independent gate guards remain unchanged.

### v47.9.1: closed passive by-agent NPs

The passive `by` argument now requires an existing complete v479 NP plus one
of these shapes: a determiner-led NP (`the/a/an/every/some/each/this/that/these/
those/his/her/its/their/our/my/your`), a possessive name plus NP, a numeral plus
NP, a proper name supported by capitalisation/name/declaration evidence, or an
object-case pronoun (`me/you/him/her/it/us/them`). Proper-name agents exclude
weekdays, months, seasons, and the closed holiday list (Christmas, Easter,
Hanukkah, Ramadan, Diwali, Thanksgiving, Halloween, New Year).

Bare nouns such as `accident` and `default`, bare dates/numerals, and phrases
outside those shapes refuse with `amb.every_trailing_modifier` and its existing
scope hint. The corrected lead ruling also refuses `by the way` through the
closed head exclusion below. Independent pronoun refusals still apply to `by them`.
This is an intersection with the previous NP grammar, with no new acceptance
for another predicate shape.

Shape (a) additionally excludes these closed temporal and rate/manner heads
(design review ruling, task_17ceec84): deadline, end, start, beginning, middle, close,
time, moment, morning, afternoon, evening, night, noon, midnight, dawn, dusk,
weekend, day, week, month, year, decade, century, hour, minute, second, date,
season, term, semester, spring, summer, autumn, fall, winter, then, way, book,
dozen, letter, numbers, means, hand, chance, mistake, accident, default, design,
force, law, nature, heart, rule, rules. Match the lowercase head as written or
in singular form. Use the last noun, or the noun immediately before `of` for
an NP with an `of` complement. The exclusion applies even when the head is
absent from the noun lexicon, preventing future lexical additions from
reopening it. `by the friend of the mayor` stays supported; `by the end of the
day`, `by the dozen`, `by the book`, and `by the way` refuse with the same hint.
A real agent with an excluded head may be refused; this is the accepted safe
failure. Proper-name and object-pronoun shapes retain their existing behavior.

### v47.9.1 STOP ruling: restore the subject-restrictor guard

The 6f68987 subject-restrictor scan is restored: the legacy lexical guard starts
at the original `v477Subject` boundary, without advancing past subject PPs.
Its `amb.quantifier-negation` refusal now applies across all routes, including
syllogism, contraposition, distribution, schematic instantiation, and opaque
reuse. Neither the bare-predicate check nor the passive by-agent exception can
bypass a refused subject restrictor. The v47.9 bare-predicate check remains in
force in addition to this guard.

This ruling supersedes earlier promises to preserve the v47.9 subject-PP
acceptances. In particular, `Every friend of a teacher is happy` and
`Every friend of the mayor is happy` are both refused, as are the corresponding
non-copular cases. Do not treat definite, possessive, or named PP objects as a
new exemption: use the restored guard's decision. Simple `Every student is
happy` remains supported. All 25 by-agent brief/addendum fences retain their
020e7bc verdicts.

### v47.9.1 ruling 5d: indefinites in subject relatives

Every/each/all-first subject relatives (`who/that/which`, or a preposition plus
`which/whom`) refuse with `amb.quantifier-negation` when their body contains
`a/an/some` or a bare singular count noun. This check applies on every route.
One balanced parenthesized body directly after the relative word is the
explicit-scope escape; detect it in raw text before tokenization. Definite-only
bodies retain their prior verdict. Predicate-NP relatives are not this rule's
subject.

The restored direct subject-PP guard must not use the legacy helper's result
for a pied-piped relative: that helper switches to scanning the main predicate.
The original route-specific predicate guard remains active where it applied
before. Ruling 5d separately checks the relative restrictor, preserving the
explicitly bracketed Singer argument.

Ruling 5d's explicit-scope escape emits the advisory
`note.bracketed_restrictor_scope` on a successful step that uses a bracketed
relative body containing an indefinite. The note says:

> Read as: everything inside the brackets, indefinites included, takes scope inside the relative clause ("every situation in which (Alice sees a child)" = every situation in which Alice sees some child or other).

A definite-only body gets no note. This is a stipulated reading, never a
refusal or a change to the verdict. The exemption and advisory share the same
raw-text boundary check: one balanced group directly after the relative word,
closing the restrictor with the main verb following. A second group, a group
starting later, or words between the group and main verb get no exemption.

### v47.9.2: opaque property predicates and passive-agent heads

`term.opaque_property` refuses property abstraction, concretion, instantiation,
existential introduction, shared/distinguishing property, indiscernibility,
and property generalization when the concrete property predicate fails the
existing `transparentContext` guard. The guard reuses `opaqueContextWords` and
`identityOpaqueExtra`; it checks `is F` for the named predicate F, never the
bearer or the whole property statement. Restoring that copula preserves phrase
checks such as `is looking for`. The structural `that` in `has every property
that Carol has` is not an opaque predicate. Abstract eigenproperties and pure
property inclusions introduce no concrete predicate to inspect.

The fix hint is: “An attitude, modal or naming word blocks substitution: X is
believed to be a spy says nothing about co-referring names. Drop the property
step.” Transparent predicates such as `happy` and `a spy` remain supported.
This supersedes earlier acceptance of an opaque predicate merely because it
was named whole as a property. Whole-clause reiteration and explicit schematic
premises retain their existing meaning; the new rule does not ban saying an
opaque claim as a premise.

The passive by-agent head exclusion additionally covers report, account,
accounts, standard, standards, measure, definition, rule, rules, law, estimate,
estimates, view, lights, token, method, means, way, process, procedure, route,
mail, phone, email, letter, train, car, bus, plane, river, door, sea, fire,
window, road, lake, shore, wall, gate, side. The existing head extraction and
singular/as-written matching apply for every allowed determiner. `by the same
N` also refuses for any N, including an otherwise permitted agent such as
`the same teacher`. The rule and scope hint remain
`amb.every_trailing_modifier`.

```argcheck-refused term.opaque_property | An attitude, modal or naming word blocks substitution: X is believed to be a spy says nothing about co-referring names. Drop the property step. | property abstraction
1. Carol is sought.
2. Therefore, Carol has the property of being sought. [1]
```

### v47.9.2 scaffold trailing material (r10/060)

`amb.scaffold_trailing_hedge` checks `Every N is such that that N …` bodies.
After the verb's own arguments, exactly one trailing adjunct is permitted:
a v47.8 locative/temporal PP, a v47.7 manner/frequency adverb without hedge
or quantity meaning, or a strict-if clause subject to the existing checks.
PP objects must consume the entire remaining NP. Leading strict-if scaffolds
are unchanged. Existing refusals retain priority; this rule grants no acceptance.

The guard reuses `frameAdverbialPhrases` and rejects those frames, `in the main`,
`for the most part`, `on the whole`, `by and large`, quantity/frequency hedges
(mostly, generally, usually, typically, normally, largely, often, sometimes,
rarely), source PPs, epistemic adverbs, and non-if subordinate clauses.
Its hint is: “There is no certified form for a hedged universal; state the hedge
as a separate premise.” The former v47.9 item 15 acceptance, `is happy to the
best of Bob's knowledge`, is withdrawn.

```argcheck-refused amb.scaffold_trailing_hedge | There is no certified form for a hedged universal; state the hedge as a separate premise. | non-copular universal instantiation
1. Every student is such that that student sleeps in the main.
2. Alice is a student.
3. Therefore, Alice sleeps in the main. [1,2]
```

The tightening also refuses temporal subordinate clauses such as r10/048's
`sleeps until that teacher leaves`. A temporal PP such as `on Monday` remains
eligible; a subordinate clause is not a PP argument. `without exception` and
`only on Monday` are outside the new trailing allowlist as well.

The scaffold trailing check includes the predicate's negation: copular `is not`
(and other copulas), `do/does/did not`, and pre-verb `never` are not trailing
adjuncts. The boundary check removes those markers locally; inference matching
and `amb.negative-adjunct` still inspect the original clause. Thus `is not happy`
is allowed, while `is not happy in the garden` retains `amb.negative-adjunct`
and hedged endings still refuse.

Complement recognition remains the existing closed predicate grammar. Its
adjective-PP register is `fond:of`, `different:from`, and `happy:with`; it has
no `happy:about` entry or general adjective+PP argument/adjunct distinction.
The fix-pass fence 4 (`is happy about that teacher`) therefore remains refused
under the lead's fallback, without inventing new complement frames.

The pre-verbal scan also includes the existing `v477OtherAdverbs` register.
`Only occasionally sleeps` is inside the scaffold predicate: `only` was
already recognized, but `occasionally` belongs to this separate register and
is deliberately excluded from the positive manner-adverb helper. This change
applies before the verb only. Trailing `usually`, `mostly`, and `occasionally`
remain outside the trailing allowlist, and a pre-verbal adverb does not excuse
a trailing hedge such as `in the main`.

## v47.9.3: quantified scaffold tails and reviewed co-reference predicates

The scaffold trailing-material guard now refuses counting/quantity expressions
in trailing material, including locative PPs, and in copular PP complements.
This includes exactly, just, only, a single, numeral words/digits, every, all,
each, some, most, many, few, several, no, at least and at most. Object arguments
are not trailing material: `read exactly one book` and `gives Bob a book` retain
their verdicts. Negation and pre-verbal adverbs retain the v47.9.2 exemptions.

```argcheck-refused amb.scaffold_trailing_hedge | There is no certified form for a hedged universal; state the hedge as a separate premise. | relative clause inference
1. Every student is such that that student sleeps at exactly two places.
2. Alice is a student.
3. Therefore, Alice sleeps at exactly two places. [1,2]
```

`term.identity_unreviewed_word` refuses unreviewed content words in predicates
used by concrete property certificates or transported between co-referring
terms. Its hint is “There is no certified form for moving this predicate;
state the claim about the other term as a premise.” The source is `validation/lexicon`: `singular_nouns.txt`,
`plural_mass_nouns.txt`, `adjectives.txt`, and the explicit verb spellings in
`verb_forms.go`. Reviewed adverbs use `v477PositiveAdverbs`, `v477OtherAdverbs`,
`frameSentenceAdverbs`, and the existing `v477Manner` derivation from reviewed
adjectives with its excluded bases. Numerals, argument names, declared Names,
and the closed function-word list below are admitted. Nouns, Adjectives and
Plural nouns declarations do not supply reviewed content words. Declarations
never waive an intensional tag. Regular comparative and superlative forms
(-er/-est, y→i, final-e drop and consonant doubling) count as reviewed only
when their base is a reviewed, untagged adjective; better/best use good and
worse/worst use bad. More famous and most famous remain opaque.

```argcheck-refused term.identity_unreviewed_word | There is no certified form for moving this predicate; state the claim about the other term as a premise. | property abstraction
1. Carol is zorbaceous.
2. Therefore, Carol has the property of being zorbaceous. [1]
```

The single intensional tag register is `v4793IntensionalWords` plus its phrase
patterns in `v4793_intensional.go`. Both existing opacity regex objects derive
from that register, and property and universal-passive checks share it. Legacy
`that`/`whether` clause boundaries are separate syntactic checks, not new tags
on structural property inclusions. Predicate-only checking preserves the
structural `that` in `has every property that …`.

The register retains existing opaque terms and adds the specified attitude,
attention, reporting/naming, reputation and relational-attention vocabulary,
including explicitly listed irregular inflections. Multiword attention uses
(`look for`, `take … to be`, `regard … as`, `worry about`, `talk about`,
`on X's mind`, `in X's thoughts`) are phrase patterns.
Tagged predicates refuse as `term.opaque_property`. Universal routes also
refuse tagged passive participles such as sought, expected and awaited;
`feared` retains its previous verdict pending the lead ruling.

```argcheck-refused term.opaque_property | An attitude, modal or naming word blocks substitution: X is believed to be a spy says nothing about co-referring names. Drop the property step. | non-copular universal instantiation
1. Every student was sought by the mayor.
2. Alice is a student.
3. Therefore, Alice was sought by the mayor. [1,2]
```

Source frames now include `in the opinion of`, `in the view of`, `according to`,
and possessive `in X's eyes`, including copular complements. This is the lead's
provisional item 4; `in the long run` remains allowed.

```argcheck-refused amb.every_trailing_modifier | state the scope: "Every N is such that that N …" | universal instantiation
1. Every student is in the opinion of the mayor.
2. Alice is a student.
3. Therefore, Alice is in the opinion of the mayor. [1,2]
```

The exact closed function-word list for `term.identity_unreviewed_word` is:

```text
a an the this that these those such every each all some any no both either neither another other
of in on at to for from with without by about as into onto over under above below before after between among through during within beyond near beside behind inside outside across against around along upon since until than
is are was were am be been being do does did have has had having will shall can could may might must should would ought
i me my mine myself you your yours yourself yourselves he him his himself she her hers herself it its itself we us our ours ourselves they them their theirs themselves who whom whose which what where when whether
and or nor but if then not never only exactly just least most more less single once twice
```

Historical grammar/atom views are generated from metadata in the same tag
source. They preserve old parse multiplicity; the complete tag register, not
those representation flags, governs co-reference and passive transport.

The v47.9.3 declaration fix adds doubt, doubts, doubted, doubting, doubtable,
indubitable and undoubted to the shared intensional tag. The v20 Descartes
proof is now refused by `term.opaque_property`, with or without
`Adjectives: doubtable`. This is an accepted cost alongside the v20 opaque
predicate cases: author declarations cannot certify extensionality.

The v47.9.3 final pass (after counted round r11) closes the r11 holes:

- Universal instantiation into a passive is an allowlist. In "Every N was
  <participle> by M", the participle must be reviewed (lexicon adjective or verb,
  or a reviewed predicate verb) and untagged, or the instance is refused by
  `term.opaque_property`. Tagged participle phrases ("looked for", "longed for")
  count as tags.
- The shared intensional tag adds desired, anticipated, requested, promised,
  hunted, hunt, hunts, hunting, the discuss family, favorite and favourite, and the
  phrase "long(s|ed|ing) for". These refuse the remaining r11 identity-route hits
  (discussed at the meeting, longed for, the one Carol is hunting, Carol's
  favorite).
- Feared, believed, invented, recognized, described, worshipped and ordered are
  untagged; the judges rated them SOUND.
- Accepted cost: a stated "has every property that" premise followed by a tagged
  predicate (r11/130) is refused, as for 112–124.

## v47.9.4: compound names and singular PP descriptions

`Names:` accepts capitalized compound names such as `Local Expectations`,
`Action B`, and `Equal-and-Risky`. The first component has at least two letters;
components are separated by one space or hyphen. A declared compound is one
singular constant in term slots, substitution and lexical number/ambiguity
scans. Closed-word and function-word-lookalike checks apply to the whole
compound, not its components. Noun and adjective declarations retain their
component checks. Undeclared nominal coordination remains refused.

`Names:` also accepts a capital letter followed by letters and trailing digits,
with at least two characters (`C3`, `EWL1`, `Flerb2`). A declared label is one
singular constant; its digits are never a quantity. Other declaration groups
remain alphabetic. Bare numerals, single letters, closed words and undeclared
labels remain refused.

```argcheck-accept self-entailment
Names: Flerb2
1. Flerb2 sleeps.
2. Flerb2 sleeps. [1]
```

A definite description with a reviewed singular count head may contain an
`of` or `with` complement consisting of a bounded reviewed noun phrase. The
head determines the description's number; a plural complement does not make
that head plural. Examples include `the sequence of the devil's deals` and
`the six-month pilot of the four-day work week`. The same term grammar serves
schematic bindings and singular-description checks. This does not authorize
direct identity transport through an opaque recommendation context.
The existing one-PP limit and capitalized-name-component guard remain in force.
Indefinite heads, quantified complements, relative clauses and unreviewed
particles are not added to the schematic term grammar. Existing refusal of
embedded indefinite complements is preserved: the supplemental utility-theory
phrase still fails schematic binding, although the legacy UI route accepts it.
`the second way out` likewise retains its existing UI acceptance and schematic
refusal; no particle grammar was added.

An attached `non-` prefix is not a misspelling of `not`; `non-zero`, `non-empty`
and `non-negative` pass the input typo check. Bare `non` still triggers it.
The v47.9.1 subject-PP restrictor guard is unchanged.

## v47.9.4 r12: closed passive and scaffold registers

Universal passive certification uses a closed extensional participle list:
praised, greeted, admitted, seen, heard, hired, chased, courted, summoned, paid,
thanked, hit, helped, visited, called, met, taught, accredited, approved,
labelled, labeled, esteemed, envied, admired, recommended, missed, feared,
believed, invented, recognized, described, worshipped, worshiped, ordered,
and retracted. Existing tests also require permitted and regulated; the ruled finite-region
target requires bounded; red is retained because
the legacy participle detector treats its -ed ending as a participle. Other
participles refuse with `term.opaque_property`.
Pursued, coveted and craved join the shared intensional tag, as do celebrity,
legend, secret, mystery, icon, star, myth, enigma (and their plurals), and
household name(s). These tags block identity transport too.

Scaffold bodies and scaffold restrictors allow only these trailing adverbs:
quickly, slowly, quietly, loudly, early, late, well, badly, alone, together,
daily, weekly. A trailing locative/temporal PP needs a definite NP, name or
date as its object. Quantities, including collective quantities (a couple of,
a pair of, a few, a number of, a handful of, dozens of), refuse with
`amb.scaffold_trailing_hedge`.

Source/frame PPs refuse in every-first predicates, including after predicate
NPs, and in scaffold tails. Heads include eyes, judgment, opinion, estimation,
view, impression, illusion, average, case, assumption, authority, perspective,
standpoint, point of view and account. Possessive sources such as "in Bob's
opinion" also refuse, as do on paper, in name, at heart, in spirit, in principle,
in theory, in practice, in effect, under the law and on the books. Literal
locatives remain accepted. The ruled on the surface, in the abstract, in the
story, on occasion and in the long run cases retain their acceptance.

Passive by-agent exclusions additionally cover majority, minority, handful,
dozen, score, hundreds, thousands, lot, bunch, number, testimony, voice, word,
evidence, election, vote and means. These are head exclusions; ordinary agents
such as the mayor remain allowed. No inference rule changes.

## v47.9.4 r12: narrow subject-PP restrictors

This ruling supersedes the v47.9.1 STOP ruling only for every/each/all + noun
(with optional preceding adjectives) + exactly one PP. Its object must be a
definite NP, a name, or a bare mass noun, with no additional PPs or relative
clauses. Tagged vocabulary is excluded. Thus finite region of space, friend
of the mayor, and friends of Bob can be instantiated when the membership
premise repeats the restrictor. Space's mass reading is explicitly reviewed
here; it is recorded only as a count noun in the generated inventory.
For this shape, each is the lexical synonym of every, and all's plural head
and copula have the corresponding singular spelling. Inference schemas are
unchanged; the PP object and predicate remain verbatim.

The subject-PP refusal is now `amb.restrictor_pp`, with a hint spelling out
this permitted shape. Indefinite, bare-plural and quantified objects, stacked
PPs, and tagged words remain refused. Genuine quantifier-negation and the
indefinite-relative-clause guard retain `amb.quantifier-negation`.

## v47.9.5: grouped conjunctions

Conjunction introduction also accepts three to six verbatim cited clauses in
`both (A) and (B) and (C)` form, in any order. Parentheses group the clauses;
this extension does not admit conjuncts starting with `most` or `exactly`.

A fronted prepositional phrase inside a parenthesized conjunct belongs to that
conjunct, including `at every point, ...`. Clause-start checking still applies
to the clause after the PP. Unparenthesized fronted PPs retain their scope check.

`It is pretty clear that P` and `it seems pretty clear that P` use expletive
`it`, including inside `I think ...`. They may be repeated verbatim. The hedge
is opaque: it does not establish P, and later referring pronouns still need
an explicit referent.

Singular definite PP descriptions admit `about` alongside `of` ("the belief
about the book"). The head remains a singular count noun introduced by `the`;
the PP object must be a definite NP or an evidenced name. `with`, `on`, `for`,
`from`, `to` and `in` stay refused, because they can attach to a substituted
frame's verb ("sees [the man] [with the telescope]"). Indefinites, plural heads,
and nested PP attachment remain refused.

### v47.9.5 repair hints (no verdict changes)

- Conjunction-modifier hints include `If (A) and (B) and (C), then D`.
- Conditional proof names strict-if: chaining outer conditionals is hypothetical
  syllogism, and importing an outer fact gives `B, so if A then B`. State the
  chained conditional as its own premise.
- An embedded `if and only if` antecedent gets a biconditional grouping hint:
  restate the antecedent without that embedded biconditional.
- Singular-slot refusals for coordinated adjectives identify the possible
  two-things reading, rather than diagnosing only a bare plural.
- Disjunctive syllogism cannot eliminate a disjunct containing `if` or `only if`:
  an embedded conditional has no plain truth value. Restate the disjunct without
  the conditional.
- For a `would` consequent, drop `would` if the intended claim is indicative,
  or supply the conclusion with `would` as a premise. For a would-to-would
  chain, state the combined counterfactual as its own premise; transitivity
  fails because closest worlds can change. The existing refusal ID is retained.
- Cross-statement pronoun hints ask for a repeated noun phrase or a declared
  name. `we`/`our` already pass simple verbatim arguments. The expletive-`it`
  exemption (design review) covers `it is/seems [pretty] clear/obvious/evident/plain/
  apparent/certain/likely/true that P`. These frames are verbatim-only and never
  establish P.
- Inspected `how` clauses and sentence-initial -ing frames name the construction
  and suggest a plain clause (`the star is close`, `Bob creates the map`).
D7 (simultaneous inference and premise ambiguity reporting) is deferred. The
existing `checkInferenceGate` test helper deliberately panics on mixed legacy
and ambiguity failures; changing that contract is outside this hint-only pass.

### v47.9.6 place/time PP heads

Trailing PPs in scaffold bodies, every-first predicates and their predicate NPs require a name/date object or a definite NP with a closed physical-place/time head. Compound NPs use their final head. Existing preposition, scope and object-shape restrictions still apply; this is tightening only. Copular PP complements, nominal of/about complements, governed complements and checked by-agents retain their existing rules. Source, fiction, institutional and abstract heads (including surface in a tail) are refused using the existing amb.scaffold_trailing_hedge or amb.every_trailing_modifier diagnostic.

Full head list: garden, room, kitchen, hall, library, park, city, town, village, house, school, office, field, street, road, river, lake, sea, forest, building, church, station, market, shop, yard, square, museum, hospital, classroom, bedroom, attic, cellar, barn, beach, mountain, valley, country, world, morning, evening, afternoon, night, week, weekend, airport, alley, apartment, balcony, basement, bathroom, bay, box, bridge, cabin, canal, canyon, cave, coast, corridor, cottage, courtyard, creek, desert, doorway, farm, garage, harbor, harbour, hill, island, meadow, ocean, orchard, pavement, playground, pond, porch, roof, shore, sidewalk, staircase, stream, suburb, terrace, tunnel, warehouse, woodland, noon, midnight, dawn, dusk, day, month, year, hour, minute, second, summer, winter, autumn, spring.

Property certificates now call the same extensionalIdentityContext check as identity substitution, in addition to the reviewed-word and opacity checks. The guard covers concrete predicates in conclusions, citations and discharged ranges, regardless of the origin of an every-property inclusion. Comparisons such as taller than Zorbo and unlisted predicate heads such as false are refused on the property route too. The shared identity tag adds popular, familiar, admired, esteemed, respected and recommended; the passive-UI positive list is unchanged.

### v47.9.6 epistemic it-frames under cond.* (r13 ET)

"it is/seems [pretty] clear/obvious/evident/plain/apparent/certain that P" is an epistemic modal frame for the cond.* rules.
It joins the single `condEpistemic` list (likely, possible, possibly, seems, might, must, probably, necessarily), as a
phrase, so the ordinary adjectives "clear" and "plain" are unaffected. Modus tollens with such a frame in the consequent is
refused (r13 claude/020; Yalcin). The v47.9.5 pronoun exemption still allows verbatim reuse. "it is true that P" is equivalent
to P and is deliberately not on the list, so modus tollens through it stays VALID.

The v47.9.7 declaration collision guard refuses distinct Names/Places entries
with the same case-folded, NFD diacritic-stripped key. Identical repeated
entries retain the existing idempotent header/flag union.

```argcheck-refused decl.constant_collision | collide after case folding | self-entailment
Names: Alice, ALICE
1. Alice is happy.
2. ALICE is happy. [1]
```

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

`validation/lexicon/places.txt` contains **1,679** names extracted from
[Natural Earth](https://github.com/nvkelso/natural-earth-vector) at revision
`ca96624a56bd078437bca8184e78163e5039ad19`. The source is **public domain**;
see `validation/lexicon/LICENSE-places.txt` for the source files and licence,
`validation/lexicon/EXCLUDED.md` for selection/exclusions, and
`scripts/gen-places.cjs` for reproduction. This is a positive list, not a
capitalization heuristic. A `Names: Hamlet` declaration does not make Hamlet
a place. `Places: Avonlea` (or `--place Avonlea`) asserts a literal location
and also declares a singular constant; it introduces no inference rule.
`Places:` is for real locations the gazetteer lacks. Declaring a fiction or a
work as a place misuses it. Fiction/work refusals require stating the claim
inside the frame as its own premise.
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

```argcheck-accept non-copular universal instantiation
Places: Avonlea
1. Every student is such that that student sleeps in Avonlea.
2. Alice is a student.
3. Therefore, Alice sleeps in Avonlea. [1,2]
```

Identity substitution's shared opaque-property tags include the reputation nouns
**authority, expert, figure, personality** and their plurals. The existing
**name** tag includes “a big name”. **Character** is not added: the lexical
matcher cannot reliably separate reputation from a character in a play.

Copular predicate adjuncts (“is ADJ in P”, “is a N in P”) admit physical
places, not political or administrative jurisdictions. Country, nation, state,
province, county, city, town, village, district and suburb heads are excluded,
as are gazetteer countries and populated places. Time adjuncts retain their
existing contract. Non-copular “sleeps in Paris”, “lives in France” and “sleeps
in the city” remain admissible. The r14 “a voter in the country” (claude/004)
and “rich in the country” (codexB/003) VALID rulings are reversed by item F.

The plain-clause policy for modus tollens and related ET routes also checks
trailing PPs inside conditional antecedents, consequents and negated clauses.
They must satisfy the place/time allowlist, including the copular physical-place
restriction. “Bob is a duke in Hamlet” is not plain; “Bob sleeps in the garden”
is. Places declarations remain local to the argument during this check.

### Disjoint Names and Places declarations (v47.9.7 I)

A token cannot occur in both Names: and Places:, including across headers and
CLI flags. Comparison uses the same case-folding and NFD diacritic stripping
as the constant-collision guard. Distinct folded spellings retain the existing
`decl.constant_collision` diagnostic; an identical token in both categories
gets `decl.name_place_collision`. Repetition within one category is idempotent.

```argcheck-refused decl.name_place_collision | cannot be declared in both | non-copular universal instantiation
Names: Avonlea
Places: Avonlea
1. Every student is such that that student sleeps in Avonlea.
2. Alice is a student.
3. Therefore, Alice sleeps in Avonlea. [1,2]
```

The exact wrapper “it is the case both that A, and that B” is a transparent
conjunction for the plain-clause check, provided **both** operands are plain.
Negation and explicitly grouped nested conjunctions recurse into both operands;
modal, epistemic and embedded that-clauses are still refused. This restores the
13 historical biconditional MT cases over that wrapper (item J).

A capitalized prenominal name in an every-first restrictor or predicate NP
can introduce a fiction/work frame. It is refused unless the name is a
gazetteer or declared place. Relational `of Hamlet` remains supported.

```argcheck-refused amb.prenominal_frame | fiction/work frame: not supported yet; state the claim inside the frame as its own premise. | universal instantiation
1. Every Hamlet ghost is a king.
2. Alice is a Hamlet ghost.
3. Therefore, Alice is a king. [1,2]
```

The coordination-PP and conditional plain-clause checks admit temporal
before/after/during/until/since complements with admitted time objects,
dates, gerunds or the closed event heads; relational `of`/`about`; and
complements from the shared v47.8 governed-verb list (including `calls for`).
`for Carol`, `for all we know`, `with certainty` and `with high probability`
remain checked. Physical container/furniture heads now include desk, drawer,
pocket, box, bag, cupboard, shelf, table, car, closet, wardrobe, basket,
suitcase, envelope, jar, bottle, bucket, crate and chest. The closed modifier
list is unchanged: `the coat pocket` remains refused.

`the` followed by an exact gazetteer name is a place object. Copular adjuncts
still exclude political entities, with or without the article. Physical
examples include the Nile, the Atlantic, the Alps and the Sahara. The pinned
data generator includes Sahara and derives the short Atlantic name from
Atlantic Ocean; the gazetteer now has 1,679 entries.

## v47.9.8: plain predicates and grouped coordination

MT, biconditional/universal MT, destructive dilemma and DS require a positive
plain-clause parse: a subject and a complete bare predicate, with structural
negation and certified place/time tails. The exact truth/case wrappers remain
transparent, including `it is the case both that A, and that B`; weather `it`
remains ordinary. Closed degree modifiers such as `very` and `nearly` are
admitted. As of v47.9.9, `will`, `would`, and `shall` are not plain predicates:
`will` has a presumptive epistemic reading. Unparsed adverbs, modal auxiliaries, and passive raising
(`is supposed/known to be`) are refused. The epistemic fallback remains active.
Ordinary predicative particles (`up`, `down`, `on`, `off`) and change-of-state
copulas (`get`, `become`) retain their positive factual parses.

Third-party class attributives—alleged, suspected, reputed, so-called, presumed,
supposed, potential, presumptive and would-be—remain plain. Speaker-epistemic
attributives—likely, probable, possible, apparent, certain, sure, evident and
obvious—are refused on these ET routes.

Epistemic governors followed by `to` (likely, unlikely, liable, apt, bound,
sure, certain, set, due, expected) and predicate probability nouns (chance,
chances, bet, odds, probability, likelihood, possibility, prospect, shot) also
fail the plain-clause gate. Universal instantiation retains its bare-predicate
grammar, including `is unlikely to pass`.

Declared Places and `world` no longer license adjuncts after a copula. They
remain available after non-copular verbs. Existing elimination through literal
locatives retains its v47.9.7 behavior.

```argcheck-refused cond.modus_tollens | ET requires plain clauses | modus tollens
1. If Alice is happy, then Bob is evidently rich.
2. It is not the case that Bob is evidently rich.
3. Therefore, it is not the case that Alice is happy. [1,2]
```

```argcheck-accept modus tollens
1. If Alice is happy, then Bob is a suspected thief.
2. It is not the case that Bob is a suspected thief.
3. Therefore, it is not the case that Alice is happy. [1,2]
```

Conjunction introduction requires parentheses around an operand
with a trailing PP or adverbial, including literal times, gazetteer places and
Places declarations. A quantifier-first conjunct does not bypass this rule.
Disjunction introduction requires these parentheses only for a new, uncited
operand. A cited adjunct-bearing disjunct supports both narrow and wide readings:
`Bob dances in the morning` entails `Alice sleeps or Bob dances in the morning`.
Governed arguments and nominal complements keep their existing grammar.
Parentheses around the whole coordination alone do not group its operands.
Use `A and (B in the morning)`, `both (A) and (B in the morning)`, or
`either (A) or (B in the morning)`. Elimination through locatives is unchanged.

```argcheck-refused cond.coordination_grouping | Parenthesize the affected clause | conjunction introduction
1. Alice sleeps.
2. Bob dances in the morning.
3. Therefore, Alice sleeps and Bob dances in the morning. [1,2]
```

```argcheck-accept conjunction introduction
1. Alice sleeps.
2. Bob dances in the morning.
3. Therefore, both (Alice sleeps) and (Bob dances in the morning). [1,2]
```

As of v47.9.9, the first subject is an allowlist: evidenced or declared names,
definite NPs, personal pronouns, and expletive `it` (weather or transparent
frames). All quantified first subjects require grouping in introduction and
elimination, including `every`, `some`, `a/an`, `nobody`, `nothing`, `little`,
and numerals. A universal's wide reading can have an empty domain, so even
`Every student is happy and Bob is rich` does not certify `Bob is rich`.
The diagnostic remains `cond.coordination_grouping` with its existing hint.

```argcheck-refused cond.coordination_grouping | Parenthesize the affected clause | conjunction elimination
1. No student is happy and Bob is rich.
2. Therefore, Bob is rich. [1]
```

```argcheck-accept conjunction elimination
1. (No student is happy) and (Bob is rich).
2. Therefore, Bob is rich. [1]
```

## v47.9.9: quantified first subjects and epistemic future predicates

Explicit operand grouping permits quantified coordination. Parenthesizing the
other operand does not contain the last operand's trailing adjunct. The existing
whole-coordination refusal is retained; see `docs/v4799-validation.md` for the
conflicting wording in section 2 of the brief.

```argcheck-refused cond.coordination_grouping | Parenthesize the affected clause | conjunction elimination
1. Every student is happy and Bob is rich.
2. Therefore, Bob is rich. [1]
```

```argcheck-accept conjunction elimination
1. (Every student is happy) and (Bob is rich).
2. Therefore, Bob is rich. [1]
```

```argcheck-refused cond.coordination_grouping | Parenthesize the affected clause | conjunction introduction
1. Alice sleeps.
2. Bob dances in the morning.
3. Therefore, (Alice sleeps) and Bob dances in the morning. [1,2]
```

```argcheck-accept conjunction introduction
1. Alice sleeps.
2. Bob dances in the morning.
3. Therefore, Alice sleeps and (Bob dances in the morning). [1,2]
```

The plain-predicate gate used by MT, contraposition and DS refuses `will`,
`would`, and `shall`. This does not change universal instantiation or modus
ponens, or relax coordination's trailing-adjunct guard.

```argcheck-refused cond.modus_tollens | ET requires plain clauses | modus tollens
1. If Alice is home, then Bob will be home.
2. It is not the case that Bob will be home.
3. Therefore, it is not the case that Alice is home. [1,2]
```

```argcheck-accept modus ponens
1. If Alice sleeps, then Bob will be home.
2. Alice sleeps.
3. Therefore, Bob will be home. [1,2]
```

## v47.9.10: embedded operands and bare-tail boundaries

Every ungrouped operand must be free of embedded clauses: that-clauses,
whether/if/wh-complements, and infinitives with their own subjects require
operand grouping in conjunction and disjunction. Demonstrative `that` in
`Alice likes that book` remains ordinary. The first subject's entire NP,
including possessive owners and nominal complements, must be free of
quantifiers, negatives, and numerals. A definite or possessive prefix alone
cannot establish this.

The established exact truth/negation frames remain structural: `it is true
that`, `it is the case that`, `it is not the case that`, and paired `it is the
case both that …, and that …`. Their contents are still inspected. A postposed
ordinary conditional keeps its existing conditional-rule diagnostic.

```argcheck-refused cond.coordination_grouping | Parenthesize the affected clause | conjunction elimination
1. Alice's claim is that Carol sleeps and Bob dances.
2. Therefore, Bob dances. [1]
```

```argcheck-accept conjunction elimination
1. (Alice's claim is that Carol sleeps) and (Bob dances).
2. Therefore, Bob dances. [1]
```

The cited-disjunct place/time exception requires a bare tail. Focus, quantity,
frequency, degree, or count modifiers anywhere in the predicate prevent that
exception. Group the affected operand, including its modifier.

```argcheck-refused cond.coordination_grouping | Parenthesize the affected clause | disjunction introduction
1. Bob dances only in the garden.
2. Therefore, Alice sleeps or Bob dances only in the garden. [1]
```

```argcheck-accept disjunction introduction
1. Bob dances only in the garden.
2. Therefore, Alice sleeps or (Bob dances only in the garden). [1]
```

The plain-clause rules for MT, contraposition, destructive dilemma, and DS
exclude contracted `'ll`, `'d`, and `'ld` (including curly apostrophes), and
`tend/tends/tended to`. The shared predicate grammar remains unchanged for
other rules. Existing rule IDs and hints are preserved.

```argcheck-refused cond.modus_tollens | ET requires plain clauses | modus tollens
1. If Alice is happy, then Bob tends to sleep.
2. It is not the case that Bob tends to sleep.
3. Therefore, it is not the case that Alice is happy. [1,2]
```

## v48.1: loose-only refusals (subordinate clauses and printed readings)

These rules exist only in `--loose`. The fences in this document run in legacy mode, where the examples below are
still certified (legacy is the frozen v47.9.10 baseline), so they are fenced in `validation/v481_loose_l1_test.go`.

- `loose.subordinate_split`: loose will not split an ungrouped `and`/`or` out of a subordinate or complement clause.
  The triggers are adverbial subordinators (if, only if, even if, because, although, while, after, since, unless,
  provided, once, until, whenever, as, as long as, whereas, before, when), that/whether complements, and
  attitude/report/perception governors (knows, says, thinks, denies, doubts, sees, afraid, unlikely, ...). This holds
  with or without a comma. "Alice is happy because Carol sleeps and Bob dances. Therefore, Bob dances." is refused;
  "Both (Alice is happy because Carol sleeps) and (Bob dances)" is the grouped form that loose accepts. The same
  triggers also stop the coordination warning families (coordination.clause, cond.coordination_grouping, the
  operator-grouping retry, and amb.* coordination families) from being admitted as warnings. "doubts/wonders/asks/sees
  if" is a complement, never a postposed conditional.
  Scope (design review narrowing, 11/24): only a coordination that can straddle the clause's right edge counts, i.e. the
  trigger comes before the `and`/`or` and the clause is not closed around it. Closed: a fronted veridical
  subordinator (because, although, though, whereas, since, while, as) whose comma comes before the coordination
  ("Because C, A and B"); a fronted subordinator whose comma comes after it ("If A and B, C"); "then" after it ("If
  both A and B, then C"). (v48.2: "both"/"either" right after the trigger no longer closes it; "Alice believes both
  Carol sleeps and Bob dances" keeps the whole coordination inside the belief, so the split is refused.) A trailing trigger ("A and B, because C") never
  covers the coordination before it. Governors count only when they take a clause: not before "to", and/or or a
  comma; impersonal adjectives (true, false, likely, clear, possible, certain, doubtful, ...) only before
  that/whether/if; object-preferring verbs (show, prove, find, discover, confirm, report, explain, predict, announce,
  remember, forget, learn, check, notice) only before that/whether/if or when an inflected finite verb follows ("showed
  a controlled advantage and ..." is a noun-phrase object).
  v48.2 (design review, l2 11/24): the subordinator list is a positive closed list: if, unless, because, although, though,
  while, whilst, after, before, since, once, until, till, whenever, when, wherever, where, whereas, as, provided,
  providing, lest, whether, that, then, given, assuming, supposing, presuming, notwithstanding, considering, granted,
  granting, albeit, whereby, whereupon, inasmuch, insofar, modulo, and the bigrams "in case" and "subject to". Multiword subordinators are
  caught by their last word: provided that, seeing that, now that, so that (that); as long as, so long as, inasmuch as,
  insofar as (as); only if, even if (if). A that-less content complement of a noun also counts: "N is CLAUSE" where N
  is a content noun (suspicion, claim, belief, fear, hope, worry, view, thought, idea, assumption, conclusion,
  hypothesis, theory, finding, news, fact, truth, problem, reason, opinion, ...) and a finite verb follows the
  copula: "Alice's suspicion is Bob sleeps and Carol dances. Therefore, Carol dances." is refused; "Alice's idea is
  good and Bob sleeps" is a top-level coordination. Fenced in `validation/v482_loose_l2_test.go`.
  v48.2 (design review, l2 11/24): a fronted sentence adverb or frame (Allegedly, Reportedly, Presumably, Probably,
  Hypothetically, Arguably, Officially, According to X, …, as classified by opener.adverb/opener.frame) scopes over
  the whole line. An `and`/`or` after it is inside that scope: "Allegedly, Alice is happy and Bob is rich. So, Bob is
  rich." is refused, and so are UI and MP that use such a split. Opener warnings never certify a split out from under
  the opener, and an opener warning is placed on the line that has the opener. Fronted subordinators keep their own
  rules; the veridical "Because C, A and B" WARN is unchanged. Repeating an opener line unchanged is not a split
  and stays certified.
  v48.2 (design review, l2 WARN-MISS): a trailing sentence adverb (closed list: officially, allegedly, purportedly,
  reportedly, supposedly, apparently, presumably, probably, arguably, hypothetically, ostensibly, evidently, possibly,
  certainly, definitely, admittedly, undoubtedly, seemingly, technically, legally, theoretically, nominally, perhaps,
  maybe) and "only if" / "even if" / "unless" / "until" tails on "A and B" are read as tails: the warning offers the
  wide alternative "(A and B) officially" / "only if C, (A and B)".
- `scope.clause_start` (loose WARN, design review 11/24): a line opening with a veridical subordinator + clause + comma +
  a conjunctive main clause ("Because the pump failed, the valve stuck and the alarm rang") is certified with a
  warning: both readings assert the main clause. Conditional and temporal openers (if, unless, when, until, once,
  before, after), a disjunctive main clause, and every other clause-start refusal stay refused.
- Printed readings for amb.* families on a subordinate frame ("If A and B, then C") are rendered inside the clause
  that holds the coordination, never over the whole line.
- `loose.reading_check`: the printed reading of each line must keep every operator word of the source (if, then,
  only, unless, not, no, never, and, or, every, some, each, all, either, neither, nor, whether, because), must not
  insert a meaning-bearing one (only, unless, never, no, neither, nor, whether, because), and must keep a leading
  "if". An unfaithful warning reading is repaired by substituting the reading of a contained clause; otherwise the
  step is refused.
- `loose.inconsistent_reading`: one printed reading per repeated clause. If a line's text occurs inside another line
  of the same step, its printed reading must occur inside that line's printed reading.
- Warning text renders the user's own clause (design review 11/24). A family with no specific renderer prints the line's
  own clause, grouped by the certificate's evidence, as the certified reading (never the whole-step certificate
  paraphrase repeated on every line), and the user's clause "(read another way: <family>)" as the alternative (for amb.indefinite-generic: the clause "with an indefinite read generically in one occurrence and
  existentially in another"). A loose warning's hint is an instruction on the user's clause. No warning reading,
  alternative or hint contains a catalog example, also-refuses or rewrite sentence. Refusal hints are unchanged.

## v48.3: s3/l3 repairs (design review rulings 11/25)

Loose (fenced in `validation/v483_test.go`, incl. every judged l3 hole in `testdata/v483_bar_holes.json`):
- Complements are structural. "NP is CLAUSE" (a copula followed by a short subject and a finite verb before any
  `and`/`or`) is a complement whatever the head noun ("Alice's mantra is Carol sleeps and Bob dances"); a verb or
  adjective head immediately followed by such a clause opens one too ("Alice is confident Bob sleeps", "it seems Bob
  sleeps", "Alice is hoping Bob sleeps"), inside if-antecedents as well. The explicit governor lists remain extra
  triggers. A relative clause ("is a student who sleeps") and a predicate with no clause of its own ("is good") stay
  top level; an attributive adjective after a determiner ("the true cost exceeds …") is not a head.
- "A, for B and C" (comma-set causal "for") and a content noun before a colon ("Alice's prediction: A and B") open a
  clause.
- A tail set off by a comma after the last conjunct ("A and B, probably" / ", as far as Cal knows" / ", unless C")
  defaults to the wide reading: the tail-attachment warnings (amb.conjunction-modifier, amb.coordination_pp) refuse
  the narrow split. A veridical tail (", because C") and a comma-less tail still warn.
- Counting quantifiers (exactly, at least, at most, more/fewer than, most, few, many, several, numerals) are never
  relational terms: "Exactly one student admires every teacher ⊢ every teacher is such that exactly one student
  admires that teacher" is refused (it was read as a name admiring every teacher). Legacy refuses the argument on the
  premise's quantifier-order ambiguity and is unchanged.
- Exceptives (`loose.exceptive`): a step citing a line with except/other than/apart from/aside from/save for/excluding
  or "every N but …" is refused unless it repeats the line verbatim ("Every student is happy except Alice ⊢ Alice is
  happy except Alice").
- (Superseded in v48.5 by pb's unquoted-name rule: the v48.3 closed naming class is removed. A name is mentioned only
  in quotes or after "the word/name/term/string/label/nickname"; "is called Alice" and "Alice rhymes with malice" use
  the name, and identity reaches them.)
- Printed readings: "A only if B" prints as "(A) only if (B)"; mixed and/or grouping on a conditional line is applied
  inside the antecedent or consequent. The reading self-check also refuses a malformed reading (unbalanced
  parentheses, a group closing on a dangling operator word, or a conditional whose "then" is not at the top level).
  A single named subject gets no distributive "each of them" reading.

Strict (see also `docs/strict-grammar.md`):
- A negative binder ("no N is such that …", "it is not the case that … such that …") over an unsealed indefinite in
  its body is `strict.negated_indefinite`; explicit some-binders inside or outside the negation are the canonical
  forms.
- Seals are fully closed: no personal pronoun, schematic letter, "that N" anaphor or outer variable inside a seal
  (`strict.sealed_substitution`).
- "the N" inside the scope of an N-binder is `strict.ambiguous`.
- Moving negation across a definite or possessive description ("it is not the case that (the N is P)" ⊢ "the N is
  not P", and the converse) is `scope.description_negation`; only names permit it.
- A declared adverb in the VP of a bound or schematic subject is `strict.adverb_excluded`; only the closed manner
  set may end a scaffold body.

## v48.8: seals are trusted stipulations (pb ruling 11/25)

pb: "Trust the brackets. Whenever we find ourselves blacklisting words let me know". Seal content is the writer's
stipulation. The s8/l8 seal-content findings (conditional adjuncts such as "upon request", "Carol permitting",
"on Carol staying", and relational descriptions such as "the relevant person" under a bound subject) are therefore
not refused, and no new word list was added for them. The seal mechanics are unchanged: verbatim reuse, the input
allowlist (homoglyphs, zero-width), quote and contraction normalisation, and the v48.6 explicit condition-word and
inversion refusal in detached consequent seals. The remaining in-seal word lists from v48.3–v48.7 are inventoried for
pb, who decides which to keep. No rule changes in this release.

## v48.7: s7/l7 repairs, scoped seal allowlists (design review rulings 11/25)

Seals (both modes; fenced in `validation/v487_test.go`). Two scoped allowlists replace growing blocklists:
- (A) A sealed consequent detached by a conditional rule (`strict.sealed_consequent` / `loose.sealed_consequent`), and
- (B) a seal under a quantified, bound or schematic subject (`strict.sealed_substitution` /
  `loose.sealed_substitution`),
  may contain only reviewed tokens: lexicon words (with regular plurals, -ing/-ed/-able forms of lexicon verbs and
  productive prefixes such as pre-, re-, un-, non-), declared words, capitalized names, numerals, temporal deictics
  (today, tomorrow, …) and a closed set of function words. Seals under a named subject outside a detached consequent
  stay arbitrary.
- A detached consequent seal is conditional (does not detach) when it contains a clause-level comma (not one between
  coordinate adjectives), a semicolon or a dash, or an absolute or conditional phrase: weather/time/circumstances
  permitting, God willing, all else / other things (being) equal, ceteris paribus, barring X, failing that, absent X,
  but for, with luck, contingent on, conditional on, depending on, on the assumption, in the absence of, subject to,
  pending.
- Bound elements: contracted and clipped forms ('em, 'im, y'all; any token starting with an apostrophe or ending in one
  other than a plural possessive), theirself/hisself, "the N concerned", "respective"; "other"/"another" under a
  quantified subject.

Mention: every quotation style marks a mention (' ‘ ’ « » ‹ › ‚ „ " “ ”), and the name-noun class is closed: word,
name, term, string, label, nickname, surname, forename, first/last/given/family/middle/pen/stage name, spelling,
alias, moniker, handle, title, username.

Loose:
- `loose.pp_host` covers instantiation into a quantified object whose PP the printed reading attaches to the noun
  ("Alice greets every teacher in the garden; Bob is a teacher" does not give "Alice greets Bob in the garden"),
  unless another cited line states the instance under the same noun + PP.
- A comma-less trailing sentence adverb ("A and B probably") warns with the wide alternative; from/near/for are PP
  tails; a bare name subject gets no scaffold reading.
- Counterfactual modus ponens ("If A had been, B would have been; A ⊢ B") stays valid (design review: sound).

## v48.6: s6/l6 repairs (design review rulings 11/25)

Both modes (fenced in `validation/v486_test.go`):
- A sealed consequent is conditional, and does not detach by modus ponens, when it contains a conditional
  subordinator (if, unless, when, whenever, provided, providing, assuming, supposing, presuming, in case, in the event,
  given/granted/granting + clause, once + subject; not because, while, where, after, before, since, "that", "then" or
  comparative "as": "[is past the point where repair is economical]" detaches), one of the phrases as long as, so long as, as soon as, as if,
  as though, on condition, in the event, even if, only if, or a conditional inversion (should/were/had + subject:
  "[leaves should Carol stay]"). could have / might have / would've consequents are counterfactual, like would.

Loose:
- The counterfactual-to-material schema is refused (pb: counterfactual-to-material stays refused), whatever the
  conclusion: "If the match had been struck, then the match would have lit ⊢ either it is not the case that the match
  was struck or the match lit". Strict has no counterfactual grammar; legacy (the frozen baseline) is unchanged.
- `loose.pp_host`: identity does not substitute a description term ("the teacher", "Alice's teacher"; proper names
  keep literal identity) followed by a PP that the printed reading attaches to the
  noun ("Alice greets (the teacher in the garden)"); a VP-attached reading keeps it (the v48.4 strict rule, ported).
- "in the event (that)" is a subordinator; a dash-set tail ("A and B — allegedly") is set off like a comma-set one;
  an epistemic frame tail ("as far as Carol knows") warns with the wide alternative in the user's words.
- A capitalized word after "that" in a seal is a name ("[believes that Carol stays]"), not demonstrative + noun.

## v48.5: s5/l5 repairs, mention ruling, loose seals (design review rulings 11/25)

Mention (design ruling, 11/25: "Ada has 3 letters" is about Ada, not her name; "the name Ada has 3 letters" is about the name): an unquoted name always
refers to its bearer, so literal identity reaches every position, "is called Alice", "goes by Alice", "Alice rhymes
with malice" and "Alice has five letters" included. A name is mentioned only when explicitly marked: quotation, or a
name-noun before it ("the word/name/term/string/label/nickname Alice"). The v48.3 closed naming class is removed; the
narrowed `loose.mention_identity` check keeps explicit mentions out of every identity route.

Loose (fenced in `validation/v485_test.go`):
- `scope.description_negation` is refused, not warned: wide negation over a description gives no existence ("It is
  not the case that the student is happy ⊢ the student is not happy").
- Uniform readings (`loose.mixed_reading`): a warned reading choice is admitted only when the certificate reads every
  occurrence the same way. For amb.indefinite-generic, term.indefinite_singular, amb.collective-plural and
  amb.collective-coordination, a step is refused when an occurrence of the indefinite subject or plural subject does
  not recur verbatim in another line of the step ("A dog is red; a dog is round ⊢ both" stays valid: each clause is
  reused whole).
- `[brackets]` that are not step citations are sealed predicates with strict's semantics: never parsed inside, reused
  verbatim only (case and spacing significant), no identity, instantiation or generalization into them, and strict's
  closed-seal rules (below). A seal is a whole predicate after its subject ("Alice [has an entry pass]"; not
  "Alice is [happy]"). The v48.4 sealed-consequent rulings apply: a sealed would/were-to or if/unless/provided/whenever
  consequent does not detach.
- Printed readings: a relative clause stays in the restrictor ("Every student who greets Bob is such that that student
  is happy"); "used to" is the verb; the adverb reading applies only to a real adverb after the noun; fallback readings
  describe the user's own clause instead of printing a template.

Strict (see also `docs/strict-grammar.md`):
- The v47.8 input allowlist (NFC, then the code-point allowlist and single-script token rule) runs before the strict
  parser, so seal contents are covered: a Cyrillic letter or a zero-width character cannot disguise a pronoun.
- Seals are closed structurally and by a closed anaphor class. Under a quantified, bound or schematic subject a seal
  may not contain the binder's noun in any form ("the student", "this student", "the student in question", the
  plural). In any seal: reciprocals (each other, one another), this/these/those, that + noun, in question, the
  former/latter, said/aforementioned N, the same N, such N, respectively. A degree demonstrative ("this much ink",
  "these many pages") is deictic, not an anaphor, and is allowed.

## v48.4: s4/l4 repairs (design review rulings 11/25)

Loose (fenced in `validation/v484_test.go`):
- A quantified subject followed by a frequency or negative adverb binds its own noun, and the adverb stays inside the
  scaffold body: "Every student rarely sleeps" reads "Every student is such that that student rarely sleeps". The
  reading self-check refuses a stranded adverb before "is such that" as a malformed reading.
- A content noun (hunch, fact, condition, motto, …) followed by a bare clause opens a complement, like the v48.3
  content nouns before a colon.
- Mention: unchanged from v48.3 in this release (the closed class was removed in v48.5).

Strict (see also `docs/strict-grammar.md`):
- Seals may not contain a reflexive bound outside them, "oneself" and "self" included (`strict.sealed_substitution`).
- Frequency words (daily, weekly, often, rarely, …) are not scaffold tails; only the closed manner set may end a
  scaffold body. A frequency word on a named subject stays valid.
- An object followed by a PP ("Alice greets the teacher in the garden") is not extracted as a term for identity or
  existential introduction; verbatim reuse stays valid.
- Sealed consequents obey the strict-if rulings. condCheck runs on the strict syntax with seal contents blanked, so
  a seal could hide its mood. Under an unsealed "if", a sealed consequent containing "would" or "were to" is a
  counterfactual, and detaching it is `cond.counterfactual_to_material` (pb: counterfactual-to-material stays
  refused). A sealed consequent containing if/unless/provided/whenever is a conditional consequent, refused for modus
  ponens (pb: MP only with a non-conditional consequent, McGee). Seals in the antecedent stay valid, and verbatim
  transport of the conditional into or out of a conjunction stays valid.

## v48.1: literal identity (strict and loose)

pb's ruling (2026-11-24): "I think this is a case where the literal validity of the argument is correct, and we
should allow all three. The fact that weird conclusions seem to be drawn is an indication that the statements are not
precise enough to be useful, not that the arguments are invalid". Leibniz's law is read literally. In strict and loose,
`a is identical to b` licenses replacing a by b in ANY predicate and ANY position: attitude and report contexts
("is believed to be a spy", "Lois believes that Superman flies"), reputation and attitude adjectives (famous, admired,
beloved, popular, an idol, a household word) and role nouns (a character, a hero, a villain, a champion, a genius).
This covers direct substitution, the property route, descriptions and schematic instances. In loose,
`identity.safe_position`, `identity.extensional_context`, `term.identity_unreviewed_word` and the identity/property-route
use of `term.opaque_property` are off; in strict, `strict.opaque_identity` no longer exists.

Unchanged: `[sealed]` and `"quoted"` text is verbatim only (no substitution inside a seal or quotation); pronoun and
indexical reference rules; and universal instantiation into an intensional passive ("Every student was sought; Alice is
a student; therefore Alice was sought" stays refused: that is quantifier scope, not identity). v48.2 (design review, l2
codexB/032) excluded naming positions as mentions; v48.5 (pb's unquoted-name rule) narrows that to explicit mention
only: quotation, or "the word/name/term/string/label/nickname X" (`loose.mention_identity`, whichever identity route
certified the step, and strict). "Alice is identical to Bob. Alice is called Alice. Therefore, Bob is called Bob." is
VALID in loose: an unquoted name refers to its bearer. Legacy mode is the frozen
v47.9.10 baseline and keeps its identity refusals; the fences in this document run in legacy mode, so the literal
rows are fenced in `validation/v481_literal_identity_test.go`.

Names are read with literal reference, so in strict a NAME object of any verb, intensional verbs included, is a
relational argument: "Alice seeks Zeus. Zeus is a god. Therefore, some god is such that Alice seeks that god." is
VALID (consistent with pb's earlier "seeks X" ruling: the argument is valid; if Zeus does not exist, a premise is
false). Indefinite objects of intensional verbs are not names and keep their refusals. Forty identity rows left the strict hole fixtures
(`validation/testdata/v481_literal_identity_rows.json`).

## v48.8.1: single-claim seals and unused quoted conjuncts

In strict and loose modes, `seal.multi_clause` refuses predicate seals and
statement quotes containing sentence/clause delimiters or independent clauses
joined without a coordinator. Coordination (including comma lists ending in
and/or), subordinate and relative clauses, and that-/to-complements are exempt.
Decimals and dotted
abbreviations are not sentence boundaries. There is no word-count cap.
`seal.noop_conjunct` refuses the introducing step when a quoted conjunct is
only cited by conjunction elimination that drops the quote. Extracting or
otherwise using the quote preserves it. State each source claim as its own
step; seal only an unparseable predicate.

These mode-specific examples are exercised by `TestV4881MultiClause` and
`TestV4881Noop` (the historical executable-fence runner invokes legacy).

```text
1. Alice [sings and dances].
2. Therefore, Alice [sings and dances]. [1]
```

This is allowed: coordination counts as one claim. `Alice [sings; Carol dances]`
is refused by `seal.multi_clause`. A single predicate such as
`Alice [wants to sing]` remains admissible.

```text
1. ("Alice smiles") and (Alice is happy).
2. Therefore, Alice is happy. [1]
```

This is refused at step 1 by `seal.noop_conjunct`. Extracting `"Alice smiles"`
also uses the quote. Loose may independently refuse quoted conjunctions under
its existing clause-start restriction. Legacy semantics remain frozen.
