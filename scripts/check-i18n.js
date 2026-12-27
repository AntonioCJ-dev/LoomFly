#!/usr/bin/env node
// Validates the interface translations in web/locales:
//  - every key used in the scripts of web and in web/index.html exists in English
//  - every language has exactly the English keys
//  - {placeholders} match the English text
//  - plural entries provide the CLDR categories each language needs
// Exit code 1 if anything is wrong. Run: node scripts/check-i18n.js
'use strict';
const fs = require('fs'), path = require('path'), vm = require('vm');
const web = path.join(__dirname, '..', 'web');
const read = f => fs.readFileSync(path.join(web, f), 'utf8');

const ctx = {document: {documentElement: {}}, localStorage: {setItem() {}, getItem() {}}, Intl, console};
vm.createContext(ctx);
vm.runInContext(read('i18n.js').replace('const I18N =', 'var I18N =').replace('const t = I18N.t;', ''), ctx);
const dicts = {};
ctx.I18N.add = (code, d) => { dicts[code] = d; };
for (const f of fs.readdirSync(path.join(web, 'locales')).sort()) vm.runInContext(read('locales/' + f), ctx);

const isPlural = v => v && typeof v === 'object' && 'other' in v;
const flat = (o, p = '') => Object.entries(o).flatMap(([k, v]) => {
  const key = p ? `${p}.${k}` : k;
  return v && typeof v === 'object' && !isPlural(v) ? flat(v, key) : [[key, v]];
});
const ph = v => [...new Set(((isPlural(v) ? Object.values(v).join(' ') : String(v)).match(/\{\w+\}/g) || []))].sort().join(',');

const js = fs.readdirSync(web).filter(f => f.endsWith('.js')).map(read).join('\n'), html = read('index.html');
const isSection = s => dicts.en?.[s] && typeof dicts.en[s] === 'object' && !isPlural(dicts.en[s]);
const used = new Set([
  ...[...js.matchAll(/\bt\('([\w.]+)'/g)].map(m => m[1]),
  ...[...html.matchAll(/data-i18n(?:-html|-title|-placeholder|-aria)?="([\w.]+)"/g)].map(m => m[1]),
  // t(some ? 'a.b' : 'c.d'), and keys kept in a variable
  ...[...js.matchAll(/'([a-z]\w*)\.(\w+)'/gi)].filter(m => isSection(m[1])).map(m => m[1] + '.' + m[2]),
  'time.justNow',
]);

const problems = [];
const en = Object.fromEntries(flat(dicts.en || {}));
for (const k of used) if (!(k in en)) problems.push(`en: key used in code but missing: ${k}`);

// In es/fr/it/pt the CLDR "many" category only applies to millions; "other" is a correct fallback.
const optional = {many: ['es', 'fr', 'it', 'pt-BR', 'pt']};
for (const [lang, d] of Object.entries(dicts)) {
  const f = Object.fromEntries(flat(d));
  const cats = new Intl.PluralRules(lang).resolvedOptions().pluralCategories;
  for (const [k, ev] of Object.entries(en)) {
    if (!(k in f)) { problems.push(`${lang}: missing ${k}`); continue; }
    const v = f[k];
    if (isPlural(ev) !== isPlural(v)) { problems.push(`${lang}: ${k} plural/non-plural mismatch`); continue; }
    if (isPlural(v)) for (const c of cats) if (!(c in v) && c !== 'other' && !(optional[c] || []).includes(lang)) problems.push(`${lang}: ${k} lacks plural form "${c}"`);
    if (ph(v) !== ph(ev)) problems.push(`${lang}: ${k} placeholders ${ph(v) || '∅'} ≠ ${ph(ev) || '∅'}`);
  }
  for (const k of Object.keys(f)) if (!(k in en)) problems.push(`${lang}: unknown key ${k}`);
  console.log(`${lang.padEnd(6)} ${Object.keys(f).length} keys`);
}
if (problems.length) { console.error(problems.join('\n') + `\n\n${problems.length} problem(s)`); process.exit(1); }
console.log(`OK: ${Object.keys(dicts).length} languages, ${used.size} keys used`);
