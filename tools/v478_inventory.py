from pathlib import Path
import json,unicodedata,collections,os
root=Path(os.environ['ARGCHECK_CORPORA'])
base=root/'fol-check'
groups={}
for name in ['probes','aisafety','corpus','mutants','historical','pages']:
    lists=sorted((base/'v45/chunks').glob(name+'.part.*')) if name in ['probes','aisafety','corpus'] else sorted((base/'sweep-v45mut').glob('c300.??')) if name=='mutants' else [(root/'la2-launch/v47sweep')/(name+'.list')]
    paths=[]
    for li in lists:
        for line in li.read_text().splitlines():
            p=Path(line); p=p if p.is_absolute() else base/p
            if not p.is_file(): raise Exception(str(p))
            paths.append(str(p))
    groups[name]=list(dict.fromkeys(paths))
groups['r8']=sorted(str(p) for p in (root/'bar-rounds/r8').glob('*/attempts/*.txt'))
Path('workspace/v478-paths.json').write_text(json.dumps(groups))
counts=collections.defaultdict(collections.Counter)
for group,paths in list(groups.items())[:-1]+[('repo', [str(p) for root in ['validation','docs','cmd'] for p in Path(root).rglob('*') if p.is_file() and p.suffix in ['.go','.md','.json','.txt']]+['README.md'])]:
    for path in paths:
        for c in Path(path).read_text(errors='replace'):
            if ord(c)>127 and not unicodedata.category(c).startswith('L'): counts[c][group]+=1
Path('workspace/v478-codepoints.json').write_text(json.dumps({f'{ord(c):04X}':{'name':unicodedata.name(c,'UNNAMED'),'category':unicodedata.category(c),'counts':dict(n)} for c,n in sorted(counts.items())},indent=2))
print({k:len(v) for k,v in groups.items()})
print('codepoints',len(counts))
