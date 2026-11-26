// Usage: node scripts/gen-places.cjs DIRECTORY_OF_PINNED_GEOJSON
// Natural Earth data are public domain; see validation/lexicon/LICENSE-places.txt.
const fs = require('fs');
const path = require('path');
const dir = process.argv[2];
if (!dir) throw Error('Supply the directory of pinned Natural Earth GeoJSON files');
const names = new Set();
const political = new Set();
const add = (value, isPolitical) => {
  if (typeof value !== 'string') return;
  const name = value.trim().normalize('NFC').toLowerCase();
  // Only full alphabetic names; no abbreviations, punctuation or annotations.
  if (/^\p{L}+(?:[ '-]\p{L}+)*$/u.test(name)) {
    names.add(name);
    if (isPolitical) political.add(name);
  }
};
const sources = {
  ne_110m_admin_0_countries: ['NAME_EN', 'NAME_LONG', 'CONTINENT'],
  ne_50m_populated_places: ['NAME', 'NAME_EN', 'NAMEASCII'],
  ne_110m_geography_marine_polys: ['name', 'name_en'],
  ne_110m_rivers_lake_centerlines: ['name', 'name_en'],
  ne_110m_geography_regions_polys: ['NAME', 'NAME_EN'],
};
for (const [file, fields] of Object.entries(sources)) {
  const data = JSON.parse(fs.readFileSync(path.join(dir, file + '.geojson'), 'utf8'));
  for (const {properties: p} of data.features) {
    if (file.endsWith('regions_polys') && !['Continent', 'Range/mtn'].includes(p.FEATURECLA) && !(p.FEATURECLA === 'Desert' && p.NAME_EN === 'Sahara')) continue;
    for (const field of fields) add(p[field], file.endsWith('populated_places') || file.endsWith('countries') && field !== 'CONTINENT');
  }
}
// v4797-c O explicitly admits the conventional short Atlantic name.
if (names.has('atlantic ocean')) names.add('atlantic');
const sorted = [...names].sort();
fs.writeFileSync('validation/lexicon/places.txt', sorted.join('\n') + '\n');
fs.writeFileSync('validation/lexicon/political-places.txt', [...political].sort().join('\n') + '\n');
console.log(sorted.length + ' places');
