# Strict WordNet verb generator

Run `python3 scripts/gen-verb-allowlist/generate.py` from any directory. Sources,
licenses and pinned hashes come from the noun generator's `sources.json`.
Downloads are cached under `.cache/verb-allowlist`; cache hits are hash checked.
No other network sources are used.

The frequency rank is the better rank in the two independently sorted corpora;
alphabetical order breaks ties. Up to 9,000 frequency-attested alphabetic WordNet
base verbs are retained. Current output: 8,098 bases. Rows give base, third
person, comma-separated past alternatives, comma-separated participles.

WordNet `verb.exc` mixes tense forms and present participles. `irregular-tenses.txt`
records reviewed distinct past/participle pairs; existing legacy finite-past
annotations are read without changing that table. Remaining regular exceptions
are retained after dropping present participles. Regular consonant doubling
requires frequency attestation. Runtime finite recognition does not admit a
participle merely because it is present in the strict verb vocabulary.

The workspace adverb files are review artifacts, not parser inputs. Manner
candidates have a WordNet manner/fashion/way gloss; the exclusion candidates use
scope/frequency/modal/evidential gloss cues plus the reviewed seeds in
`adverb-scope-words.txt`, intersected with WordNet. Both require human review before
any future change to the closed runtime manner set.
