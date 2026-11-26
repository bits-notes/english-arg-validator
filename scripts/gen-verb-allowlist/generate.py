#!/usr/bin/env python3
"""Strict-only WordNet verbs; pinned noun-generator sources, best corpus rank cap 9000.
WordNet verb.exc has no tense tags: retain all exceptional forms explicitly.
Regular doubled consonants require frequency attestation. No legacy files change.
"""
import hashlib, json, re, urllib.request, zipfile
from pathlib import Path
ROOT = Path(__file__).resolve().parents[2]
CACHE = ROOT / '.cache/verb-allowlist'
CACHE.mkdir(parents=True, exist_ok=True)
sources = json.loads((ROOT / 'scripts/gen-noun-allowlist/sources.json').read_text())
for s in sources:
    if s['file'] not in ('wordnet.zip', 'word_count.txt', 'enwiki-2023-04-13.txt'): continue
    p = CACHE / s['file']
    if not p.exists():
        with urllib.request.urlopen(s['url'], timeout=60) as r: p.write_bytes(r.read())
    assert hashlib.sha256(p.read_bytes()).hexdigest() == s['sha256']
ranks = {}
for file in ('word_count.txt', 'enwiki-2023-04-13.txt'):
    freq = {}
    for line in (CACHE / file).read_text().splitlines():
        w, n = line.split()
        if re.fullmatch('[a-z]+', w): freq[w] = int(n)
    for i, w in enumerate(sorted(freq, key=lambda w: (-freq[w], w)), 1):
        ranks[w] = min(ranks.get(w, i), i)
with zipfile.ZipFile(CACHE / 'wordnet.zip') as z:
    read = lambda f: z.read('wordnet/' + f).decode()
    bases = {l.split()[0] for l in read('index.verb').splitlines() if l and not l.startswith(' ') and re.fullmatch('[a-z]+', l.split()[0])}
    exc = {}
    for l in read('verb.exc').splitlines():
        form, *bs = l.split()
        for b in bs: exc.setdefault(b, set()).add(form)
    adv = {l.split()[0] for l in read('index.adv').splitlines() if l and not l.startswith(' ')}
    data = read('data.adv')
def third(b):
    if b == 'have': return 'has'
    if b == 'be': return 'is'
    if b.endswith('y') and b[-2] not in 'aeiou': return b[:-1]+'ies'
    return b + ('es' if b.endswith(('s','x','z','ch','sh','o')) else 's')
def past(b):
    if b.endswith('e'): return b+'d'
    if b.endswith('y') and b[-2] not in 'aeiou': return b[:-1]+'ied'
    doubled = b+b[-1]+'ed'
    if doubled in ranks and (b+'ed' not in ranks or ranks[doubled] < ranks[b+'ed']): return doubled
    return b+'ed'
chosen = sorted(bases & ranks.keys(), key=lambda w:(ranks[w],w))[:9000]
splits = {}
for line in (ROOT/'scripts/gen-verb-allowlist/irregular-tenses.txt').read_text().splitlines():
    if line and not line.startswith('#'):
        b, p, pp = line.split(); splits[b] = (p, pp)
# Existing manually reviewed finite past spellings are useful annotations;
# reading them does not modify or extend the legacy runtime vocabulary.
legacy = (ROOT/'validation/lexicon/verb_forms.go').read_text().split('const verbFormRows = `')[1].split('`')[0]
legacy_past = {w[0]:w[2] for l in legacy.splitlines() if len(w:=l.split())==3}
rows = []
for b in sorted(chosen):
    forms = {f for f in exc.get(b, set()) if not f.endswith('ing') and f not in ('am','are','is','has')}
    p = legacy_past.get(b)
    split = splits.get(b)
    if not split:
        for stem in sorted(splits, key=len, reverse=True):
            if len(stem)>2 and b.endswith(stem) and b!=stem:
                prefix=b[:-len(stem)]; x,y=splits[stem]
                if prefix+x in forms and prefix+y in forms: split=(prefix+x,prefix+y);break
    if split: pasts, pps = {split[0]}, {split[1]}
    elif p: pasts, pps = {p}, forms or {p}
    else: pasts = forms or {past(b)}; pps = pasts
    rows.append(' '.join([b,third(b),','.join(sorted(pasts)),','.join(sorted(pps))]))
(ROOT / 'validation/lexicon/verbs_strict.txt').write_text('# base third past participle; pinned WordNet + reviewed tense splits\n'+'\n'.join(rows)+'\n')
# Review artifacts only: conservatively classify glosses suggesting scope.
exclude = set()
manner = set()
for l in data.splitlines():
    if not l or not l[0].isdigit(): continue
    f, gloss = l.split('|',1)
    fs=f.split(); ws=fs[4:4+2*int(fs[3],16):2]
    if re.search(r'\b(manner|fashion|way)\b',gloss,re.I): manner.update(ws)
    if re.search(r'frequency|sentence|probab|possib|certain|speaker|degree|extent|only|also|again|time|usual|often|always|never|eviden|apparent|report|suppos',gloss,re.I): exclude.update(ws)
for line in (ROOT/'scripts/gen-verb-allowlist/adverb-scope-words.txt').read_text().splitlines():
    if not line.startswith('#'): exclude.update(line.split())
for name, words in [('v48-manner-adverbs.txt',(adv&manner)-exclude),('v48-adverb-exclusions.txt',adv&exclude)]:
    (ROOT/'workspace'/name).write_text('# WordNet review candidates; NOT wired into grammar\n'+'\n'.join(sorted(words))+'\n')
print(f'{len(chosen)} strict verb bases')
