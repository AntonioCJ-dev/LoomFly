'use strict';
/* Minimal i18n: dictionaries per language, {param} interpolation, CLDR plurals via
   Intl.PluralRules, and locale-aware number/date helpers. English is the fallback. */
const I18N = (() => {
  const dicts = {};
  const LANGS = [
    {code: 'en', name: 'English'},
    {code: 'es', name: 'Español'},
    {code: 'fr', name: 'Français'},
    {code: 'de', name: 'Deutsch'},
    {code: 'it', name: 'Italiano'},
    {code: 'pt-BR', name: 'Português (Brasil)'},
    {code: 'ru', name: 'Русский'},
    {code: 'ja', name: '日本語'},
    {code: 'ko', name: '한국어'},
    {code: 'zh-CN', name: '简体中文'},
  ];
  let lang = 'en';
  let plural = new Intl.PluralRules('en');
  let nf = new Intl.NumberFormat('en');
  let cf = new Intl.NumberFormat('en', {notation: 'compact', maximumFractionDigits: 1});
  let rtf = new Intl.RelativeTimeFormat('en', {numeric: 'auto'});
  let df, tf = new Intl.DateTimeFormat('en', {day: 'numeric', month: 'short', year: 'numeric'});

  function lookup(key, l) {
    let v = dicts[l];
    for (const part of key.split('.')) { if (v == null) return undefined; v = v[part]; }
    return v;
  }
  // Game-specific words. Translations name Silksong's tools (Thunderstore, BepInEx); for another game the
  // same sentences are shown with that game's catalog and loader, in one place instead of per string.
  // Keys in `keep` really are about Thunderstore (profile codes, website links) and are left as written.
  let terms = null, keep = new Set();
  function setTerms(list, keepKeys) { terms = list && list.length ? list : null; keep = new Set(keepKeys || []); }
  function swap(key, s) {
    if (!terms || keep.has(key) || keep.has(key.split('.')[0] + '.*')) return s;
    for (const [from, to] of terms) s = s.split(from).join(to);
    return s;
  }
  function t(key, params = {}) {
    return swap(key, tr(key, params));
  }
  function tr(key, params) {
    let v = lookup(key, lang);
    if (v === undefined) v = lookup(key, 'en');
    if (v === undefined) return key;
    if (typeof v === 'object') { // plural forms
      const n = params.count ?? 0;
      v = v[plural.select(n)] ?? v.other;
      if (v === undefined) return key;
    }
    return String(v).replace(/\{(\w+)\}/g, (m, k) => {
      if (!(k in params)) return m;
      const p = params[k];
      return typeof p === 'number' ? nf.format(p) : p;
    });
  }
  function setLang(l) {
    if (!dicts[l]) l = 'en';
    lang = l;
    plural = new Intl.PluralRules(l);
    nf = new Intl.NumberFormat(l);
    cf = new Intl.NumberFormat(l, {notation: 'compact', maximumFractionDigits: 1});
    rtf = new Intl.RelativeTimeFormat(l, {numeric: 'auto'});
    df = new Intl.DateTimeFormat(l, {day: 'numeric', month: 'short', year: 'numeric'});
    tf = new Intl.DateTimeFormat(l, {weekday: 'short', day: 'numeric', month: 'short', hour: 'numeric', minute: '2-digit'});
    document.documentElement.lang = l;
    try { localStorage.setItem('loomfly-lang', l); } catch { /* */ }
  }
  // Apply translations to static markup.
  function apply(root = document) {
    root.querySelectorAll('[data-i18n]').forEach(el => { el.textContent = t(el.dataset.i18n); });
    root.querySelectorAll('[data-i18n-html]').forEach(el => { el.innerHTML = t(el.dataset.i18nHtml); });
    root.querySelectorAll('[data-i18n-title]').forEach(el => { el.title = t(el.dataset.i18nTitle); });
    root.querySelectorAll('[data-i18n-placeholder]').forEach(el => { el.placeholder = t(el.dataset.i18nPlaceholder); });
    root.querySelectorAll('[data-i18n-aria]').forEach(el => { el.setAttribute('aria-label', t(el.dataset.i18nAria)); });
  }
  return {
    add(code, dict) { dicts[code] = dict; },
    t, setLang, apply, setTerms, LANGS,
    get lang() { return lang; },
    num: n => nf.format(n),
    compact: n => cf.format(n),
    date: d => df.format(new Date(d)),
    when: d => tf.format(new Date(d)),
    ago(iso) {
      if (!iso) return '';
      const s = (new Date(iso) - Date.now()) / 1000;
      for (const [u, sec] of [['year', 31536000], ['month', 2592000], ['week', 604800], ['day', 86400], ['hour', 3600], ['minute', 60]])
        if (Math.abs(s) >= sec) return rtf.format(Math.round(s / sec), u);
      return t('time.justNow');
    },
    list(arr) { try { return new Intl.ListFormat(lang, {style: 'short', type: 'conjunction'}).format(arr); } catch { return arr.join(', '); } },
    // Pick the closest supported language for a BCP-47 tag (e.g. "pt-PT" -> "pt-BR", "zh-TW" -> "zh-CN").
    match(tag) {
      if (!tag) return 'en';
      const exact = LANGS.find(l => l.code.toLowerCase() === tag.toLowerCase());
      if (exact) return exact.code;
      const base = tag.split('-')[0].toLowerCase();
      return (LANGS.find(l => l.code.split('-')[0] === base) || {code: 'en'}).code;
    },
  };
})();
const t = I18N.t;
