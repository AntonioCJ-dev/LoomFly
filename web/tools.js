'use strict';
/* The keys of the mods, the text for asking for help, copies of profiles and launch options, and which mods are
   from before the game's last big version. Loaded after features.js. */

/* ---------------------------------------------------------------- the game's last big version */
const milestone = () => gameInfo().milestone || null;
const sinceDay = d => (d || '').slice(0, 10);
const isRecent = p => { const m = milestone(); return !!m && sinceDay(p.released) >= m.date; };
const recentPill = p => isRecent(p) ? `<span class="pill sea" title="${esc(t('since.pillTip', {name: milestone().name}))}">${ic('check')}${esc(t('since.pill', {name: milestone().name}))}</span>` : '';
// How a mod's date compares with the game's: new (after its last update), mid (after the last big one) or old.
const ageOf = date => {
  const u = S.st?.gameDate, m = milestone();
  if (!date) return '';
  if (!u) return m ? (sinceDay(date) >= m.date ? 'mid' : 'old') : '';
  return Date.parse(date) >= Date.parse(u.when) ? 'new' : m && sinceDay(date) >= m.date ? 'mid' : 'old';
};
const AGE_ICON = {new: 'checkCheck', mid: 'check', old: 'history'};
function ageTip(date, name) {
  const age = ageOf(date), u = S.st.gameDate, when = I18N.date(date), m = milestone();
  const vals = {when, date: u ? I18N.date(u.when) : m ? I18N.date(m.date) : '', name: m?.name || ''};
  if (age !== 'new' && S.fine.has(name)) return t('age.fine', vals);
  return age === 'new' ? t('age.new', vals) : age === 'mid' ? (u ? t('age.mid', vals) : t('since.pillTip', {name: vals.name})) : t('age.old', vals);
}
// The icon alone; with an installed mod's name, what is known about its files counts too.
const ageIcon = (date, name) => { const a = ageOf(date); return a && !(name && S.broken[name]) ? `<span class="age ${a}${S.fine.has(name) ? ' fine' : ''}" title="${esc(ageTip(date, name))}">${ic(AGE_ICON[a])}</span>` : ''; };
// In a mod's details, where there is room to say what it means.
function agePill(released, name) {
  const a = ageOf(released), m = milestone();
  if (!a) return '';
  const text = a === 'new' ? t('age.newPill') : a === 'mid' ? m.name : m ? t('since.older', {name: m.name}) : t('age.oldPill');
  return `<span class="pill ${a === 'old' ? 'ghost' : 'sea'}" title="${esc(ageTip(released, name))}">${ic(AGE_ICON[a])}${esc(text)}</span>`;
}
const gameDateText = () => S.st?.gameDate ? ' · ' + t('age.game', {name: gameInfo().shortName, date: I18N.date(S.st.gameDate.when)}) : '';
// Dates that have to be asked for: the game's if Steam doesn't have it, and those of Hollow Knight's mods in sight.
const asked = new Set();
async function lookDates() {
  const game = S.st.activeGame, again = () => { if (S.st.activeGame !== game) return; if (S.view === 'explore') { S.soft = true; renderExplore(); S.soft = false; } else if (S.view === 'installed') renderInstalled(); };
  if (!S.st.gameDate && !asked.has(game)) {
    asked.add(game);
    const d = (await api.get('/api/game-date').catch(() => null))?.date;
    if (d && S.st.activeGame === game) { S.st.gameDate = d; again(); }
  }
  if (!isHK()) return;
  const seen = $$('#exploreList .card, #installedTable .tr, .feat').map(el => el.dataset.open).filter(n => n && !asked.has(n) && !S.byName.get(n.toLowerCase())?.released);
  const names = [...new Set(seen)].slice(0, 60);
  if (!names.length) return;
  names.forEach(n => asked.add(n));
  const got = await api.post('/api/mod-dates', {names}).catch(() => ({}));
  if (S.st.activeGame !== game || !Object.keys(got).length) return;
  for (const [n, d] of Object.entries(got)) {
    const p = S.byName.get(n.toLowerCase()), r = S.st.installed.find(x => x.fullName === n);
    if (p) p.released = d;
    if (r && p && r.version === p.version) S.st.modDates[n] = d;
  }
  again();
}
const lookDatesSoon = debounce(() => lookDates().catch(() => {}), 250);
function renderRecentFilter() {
  const m = milestone(), box = $('#fltRecent');
  box.closest('label').classList.toggle('hidden', !m);
  if (!m) S.onlyRecent = false;
  else $('span', box.closest('label')).textContent = t('since.filter', {name: m.name});
  box.checked = !!S.onlyRecent;
}
$('#fltRecent').onchange = e => { S.onlyRecent = e.target.checked; S.page = 1; renderExplore(); };

/* ---------------------------------------------------------------- asking for help */
async function helpDialog() {
  let text;
  try { text = (await api.get('/api/report')).text; } catch (e) { toast(e.message, 'err'); return; }
  const v = await modal({title: t('help.title'), wide: true,
    body: `<p>${esc(t('help.text'))}</p><textarea id="helpText" class="raw help-text" readonly spellcheck="false">${esc(text)}</textarea>`,
    actions: [{label: t('common.close'), value: null}, {label: t('help.copy'), value: 'copy', primary: true}]});
  if (v !== 'copy') return;
  try { await navigator.clipboard.writeText(text); toast(t('help.copied')); }
  catch { toast(t('logs.copyFailed'), 'err'); }
}
$('#askHelp').onclick = helpDialog;

/* ---------------------------------------------------------------- telling a mod's author */
async function tellAuthor(name) {
  let a, doing = '', seq = 0;
  const ask = async () => { const n = ++seq, r = await api.post('/api/report/author', {name, content: doing}); if (n === seq) a = r; };
  try { await ask(); } catch (e) { toast(e.message, 'err'); return; }
  const note = x => `<li class="warn">${ic('alert')}<span>${esc(x)}</span></li>`;
  const notes = (a.latest ? note(t('author.newer', {version: a.latest})) : '') + (a.stale ? note(t('author.stale')) : '');
  const actions = [{label: t('common.close'), value: null}, ...(a.url && a.where === 'github' ? [{label: t('help.copy'), value: 'copy'}] : []),
    {label: t(!a.url ? 'help.copy' : a.where === 'github' ? 'author.github' : 'author.page'), value: a.url ? 'go' : 'copy', primary: true}];
  const shown = modal({title: t('author.title', {name: modName(name)}), wide: true, actions,
    body: `${notes ? `<ul class="dev-notes author-notes">${notes}</ul>` : ''}<label class="pub-f"><span>${esc(t('author.doing'))}</span><textarea id="authorDoing" class="raw" rows="3"></textarea><small>${esc(t('author.doingHint'))}</small></label>
      <p class="author-sent">${esc(t('author.sent'))}</p><textarea id="authorText" class="raw help-text" readonly spellcheck="false">${esc(a.text)}</textarea>`});
  const box = $('#authorDoing'); box.focus();
  const later = debounce(async () => { await ask().catch(() => {}); const e = $('#authorText'); if (e) e.value = a.text; }, 300);
  box.oninput = () => { doing = box.value; later(); };
  const v = await shown;
  if (!v) return;
  await ask().catch(() => {}); // with the last letters
  const copied = v === 'copy' || a.paste ? await navigator.clipboard.writeText(a.text).then(() => true, () => false) : true;
  if (!copied) { toast(t('logs.copyFailed'), 'err'); return; }
  toast(v === 'copy' ? t('help.copied') : a.paste ? t('author.copied') : t('author.filled'), 'ok', 7000);
  if (v === 'go') api.post('/api/open', {what: 'url', url: a.url}).catch(e => toast(e.message, 'err'));
}
featureActs.tellAuthor = el => tellAuthor(el.dataset.name);

/* ---------------------------------------------------------------- the mods' keys */
const KEY_TEXT = {LeftControl: 'Ctrl', RightControl: 'Ctrl R', LeftShift: 'Shift', RightShift: 'Shift R', LeftAlt: 'Alt', RightAlt: 'Alt R', AltGr: 'AltGr', LeftCommand: 'Cmd', RightCommand: 'Cmd R', LeftMeta: 'Cmd', RightMeta: 'Cmd R', LeftApple: 'Cmd', RightApple: 'Cmd R', LeftWindows: 'Win', RightWindows: 'Win R',
  UpArrow: '↑', DownArrow: '↓', LeftArrow: '←', RightArrow: '→', Return: 'Enter', Escape: 'Esc', PageUp: 'Page Up', PageDown: 'Page Down', CapsLock: 'Caps Lock', Numlock: 'Num Lock', ScrollLock: 'Scroll Lock',
  BackQuote: '`', Minus: '-', Equals: '=', LeftBracket: '[', RightBracket: ']', Backslash: '\\', Semicolon: ';', Quote: "'", Comma: ',', Period: '.', Slash: '/', Less: '<', Greater: '>',
  KeypadPlus: 'Num +', KeypadMinus: 'Num -', KeypadMultiply: 'Num *', KeypadDivide: 'Num /', KeypadPeriod: 'Num .', KeypadEnter: 'Num Enter', KeypadEquals: 'Num ='};
const keyText = k => KEY_TEXT[k] || k.replace(/^Alpha(\d)$/, '$1').replace(/^Keypad(\d)$/, 'Num $1').replace(/^Mouse(\d)$/, (_, n) => 'Mouse ' + (+n + 1)).replace(/^JoystickButton(\d+)$/, 'Pad $1');
// What the browser calls each key, in Unity's words.
const CODE = {Space: 'Space', Enter: 'Return', Tab: 'Tab', Backspace: 'Backspace', Delete: 'Delete', Insert: 'Insert', Home: 'Home', End: 'End', PageUp: 'PageUp', PageDown: 'PageDown', Pause: 'Pause', CapsLock: 'CapsLock', NumLock: 'Numlock', ScrollLock: 'ScrollLock', PrintScreen: 'Print', ContextMenu: 'Menu',
  ArrowUp: 'UpArrow', ArrowDown: 'DownArrow', ArrowLeft: 'LeftArrow', ArrowRight: 'RightArrow', Backquote: 'BackQuote', Minus: 'Minus', Equal: 'Equals', BracketLeft: 'LeftBracket', BracketRight: 'RightBracket', Backslash: 'Backslash', IntlBackslash: 'Less', Semicolon: 'Semicolon', Quote: 'Quote', Comma: 'Comma', Period: 'Period', Slash: 'Slash',
  NumpadAdd: 'KeypadPlus', NumpadSubtract: 'KeypadMinus', NumpadMultiply: 'KeypadMultiply', NumpadDivide: 'KeypadDivide', NumpadDecimal: 'KeypadPeriod', NumpadEnter: 'KeypadEnter', NumpadEqual: 'KeypadEquals',
  ControlLeft: 'LeftControl', ControlRight: 'RightControl', ShiftLeft: 'LeftShift', ShiftRight: 'RightShift', AltLeft: 'LeftAlt', AltRight: 'RightAlt', MetaLeft: 'LeftWindows', MetaRight: 'RightWindows'};
const unityKey = c => CODE[c] || (/^Key([A-Z])$/.exec(c) || [])[1] || (/^F([1-9]|1[0-5])$/.test(c) ? c : '') || c.replace(/^Digit(\d)$/, 'Alpha$1').replace(/^Numpad(\d)$/, 'Keypad$1').replace(/^(?!Alpha\d$|Keypad\d$).*$/, '');
const MODS = ['LeftControl', 'RightControl', 'LeftShift', 'RightShift', 'LeftAlt', 'RightAlt', 'LeftWindows', 'RightWindows'];
const comboHTML = keys => [...keys.slice(1), keys[0]].map(k => `<kbd>${esc(keyText(k))}</kbd>`).join('');

// "CameraDepthLessKey" is for programmers: "Camera Depth Less Key".
const words = s => pretty(s).replace(/([\p{Ll}\d])(?=\p{Lu}\p{Ll})/gu, '$1 ');
let keyBinds = [], stopCapture = null;
function keysRow(open) {
  return `<button class="file keys-row ${open ? 'on' : ''}" data-act="keys">${ic('keyboard')}<div class="t"><span>${esc(t('keys.title'))}</span><small>${esc(t('keys.sub'))}</small></div></button>`;
}
async function openKeys() {
  if (S.cfgDirty && !await discardConfig()) return;
  S.cfgPath = ''; S.cfgDirty = false; S.keysOpen = true;
  $$('.file').forEach(b => b.classList.toggle('on', b.dataset.act === 'keys'));
  await drawKeys();
}
async function drawKeys() {
  if (stopCapture) return; // waiting for a key
  try { keyBinds = (await api.get('/api/keys')).binds; } catch (e) { toast(e.message, 'err'); return; }
  if (!S.keysOpen || S.view !== 'config' || stopCapture) return;
  const ed = $('#configEditor'), set = keyBinds.filter(k => k.keys.length), clashes = new Set(set.filter(k => k.clash).map(k => k.keys[0])).size;
  let h = `<div class="ed-bar"><h3>${esc(t('keys.title'))}</h3>${set.length ? `<span class="muted small">${esc(t('keys.count', {count: set.length}))}</span>` : ''}${clashes ? `<span class="keys-warn">${ic('alert')}${esc(t('keys.clashes', {count: clashes}))}</span>` : ''}</div><div class="ed-body">`;
  if (!keyBinds.length) h += emptyState('keyboard', t('keys.none'), t('keys.noneText'));
  const groups = new Map();
  keyBinds.forEach((k, i) => { const g = k.fullName || k.mod; if (!groups.has(g)) groups.set(g, []); groups.get(g).push([k, i]); });
  // the mods with something to look at first
  const order = [...groups.values()].sort((a, b) => b.some(([k]) => k.clash) - a.some(([k]) => k.clash) || pretty(a[0][0].mod).localeCompare(pretty(b[0][0].mod), I18N.lang));
  const im = installedMap();
  for (const list of order) {
    const k0 = list[0][0], c = k0.fullName && (S.byName.get(k0.fullName.toLowerCase()) || im.get(k0.fullName.toLowerCase()));
    h += `<section class="keys-mod"><header>${thumb(c?.icon, k0.mod, 'thumb-sm')}<h4>${esc(pretty(k0.mod))}</h4><button class="btn btn-ghost btn-sm btn-icon" data-cfg="${esc(k0.file)}" title="${esc(t('keys.openFile'))}">${ic('sliders')}</button></header>`;
    for (const [k, i] of list) {
      const combo = k.keys.length ? comboHTML(k.keys) : `<span class="muted">${esc(t('keys.unset'))}</span>`;
      h += `<div class="key-row ${k.clash ? 'clash' : ''}"><div class="grow"><span title="${esc(k.desc || '')}">${esc(words(k.name))}</span>${k.clash ? `<small class="keys-warn">${ic('alert')}${esc(t('keys.clash', {list: I18N.list(k.clash.map(pretty))}))}</small>` : ''}</div>
        ${k.edit ? `<button class="key-btn" data-act="keyset" data-i="${i}" title="${esc(t('keys.change'))}">${combo}</button><button class="btn btn-ghost btn-sm btn-icon ${k.keys.length ? '' : 'invisible'}" data-act="keyclear" data-i="${i}" title="${esc(t('keys.clear'))}">${ic('x')}</button>` : `<span class="key-btn fixed">${combo}</span><span class="key-gap"></span>`}</div>`;
    }
    h += '</section>';
  }
  const top = $('.ed-body', ed)?.parentElement === ed && ed.dataset.keys ? ed.scrollTop : 0;
  ed.dataset.keys = '1'; ed.innerHTML = h + '</div>'; ed.scrollTop = top;
}
async function saveKey(k, keys) {
  try { await api.post('/api/keys', {path: k.file, section: k.section, name: k.name, content: keys.join(' + ')}); toast(t('keys.saved')); }
  catch (e) { toast(e.message, 'err'); }
  drawKeys();
}
function captureKey(btn) {
  if (stopCapture) stopCapture();
  const k = keyBinds[+btn.dataset.i], held = [];
  S.capturing = true; btn.classList.add('waiting'); btn.textContent = t('keys.press');
  const end = keys => {
    S.capturing = false;
    document.removeEventListener('keydown', down, true); document.removeEventListener('keyup', up, true); document.removeEventListener('mousedown', out, true); window.removeEventListener('blur', cancel);
    stopCapture = null;
    if (keys) saveKey(k, keys); else drawKeys();
  };
  const cancel = () => end(null);
  const down = e => {
    e.preventDefault(); e.stopImmediatePropagation();
    if (e.code === 'Escape') return cancel();
    const u = unityKey(e.code);
    if (!u || e.repeat) return;
    if (MODS.includes(u)) { if (!held.includes(u)) held.push(u); btn.innerHTML = held.map(x => `<kbd>${esc(keyText(x))}</kbd>`).join('') + '…'; return; }
    end(k.shortcut ? [u, ...held] : [u]);
  };
  const up = e => { // a modifier on its own
    e.preventDefault(); e.stopImmediatePropagation();
    const u = unityKey(e.code);
    if (held.length === 1 && held[0] === u) end([u]);
    else if (held.includes(u)) held.splice(held.indexOf(u), 1);
  };
  const out = e => { if (!btn.contains(e.target)) cancel(); };
  document.addEventListener('keydown', down, true); document.addEventListener('keyup', up, true); document.addEventListener('mousedown', out, true); window.addEventListener('blur', cancel);
  stopCapture = cancel;
}

/* ---------------------------------------------------------------- profiles: copies and launch options */
async function duplicateProfile(name) {
  if (!await promptBox(t('dup.title', {name}), t('dup.label'), t('dup.name', {name}), t('dup.menu'))) return;
  const as = $('#promptInput').value.trim() || t('dup.name', {name});
  await act(() => api.post('/api/profile/duplicate', {old: name, name: as}), r => t('dup.done', {name: r.name})).catch(() => {});
}
async function argsDialog(name) {
  const p = S.st.profiles.find(x => x.name === name);
  if (!p) return;
  const chips = [[t('args.window'), '-screen-fullscreen 0'], [t('args.borderless'), '-popupwindow'], [t('args.monitor'), '-monitor 2']].map(([k, a]) => `<button type="button" class="chip" data-arg="${esc(a)}">${esc(k)}</button>`).join('');
  const done = modal({title: t('args.title', {name}), body: `<p>${esc(t('args.text'))}${S.st.platform === 'windows' ? '' : ' ' + esc(t('args.sticky'))}</p><input id="argsInput" class="mono" value="${esc(p.args || '')}" spellcheck="false" maxlength="500" placeholder="-screen-width 1280 -screen-height 720"><div class="arg-chips">${chips}</div>`,
    actions: [{label: t('common.cancel'), value: null}, {label: t('common.save'), value: 'ok', primary: true}]});
  const inp = $('#argsInput'), words = () => ` ${inp.value.trim().replace(/\s+/g, ' ')} `;
  const mark = () => $$('.arg-chips .chip').forEach(b => { const on = words().includes(` ${b.dataset.arg} `); b.classList.toggle('on', on); b.setAttribute('aria-pressed', on); });
  $('.arg-chips').onclick = e => {
    const b = e.target.closest('.chip');
    if (!b) return;
    const a = ` ${b.dataset.arg} `;
    inp.value = (words().includes(a) ? words().replace(a, ' ') : words() + b.dataset.arg).trim();
    mark(); inp.focus();
  };
  inp.oninput = mark; mark();
  if (await done !== 'ok') return;
  await act(() => api.post('/api/profile/args', {name, content: inp.value}), t('args.saved')).catch(() => {});
}

Object.assign(featureActs, {
  history: () => historyDialog(),
  keys: () => openKeys(),
  keyset: el => captureKey(el),
  keyclear: el => saveKey(keyBinds[+el.dataset.i], []),
  pdup: el => duplicateProfile(el.dataset.name),
  pargs: el => argsDialog(el.dataset.name),
});

/* ---------------------------------------------------------------- mods made for another version of the game */
S.broken = {}; S.fine = new Set();
let brokenSeen = '';
const brokenPill = name => { const l = S.broken[name]; return l ? `<span class="pill warn" title="${esc(t('check.brokenTip', {list: l.slice(0, 12).join(', ') + (l.length > 12 ? '…' : '')}))}">${ic('alert')}${esc(t('check.brokenPill'))}</span>` : ''; };
let brokenSig = '', brokenGame = '';
// Asked for after drawing, and only when the mods change: the first time, reading them takes a moment.
async function lookBroken() { await readBroken(); await lookWaiting(); }
async function readBroken() {
  const sig = JSON.stringify([S.st.activeGame, S.st.gamePath, S.st.installed.map(r => r.fullName + r.version)]);
  if (sig === brokenSig) return;
  if (brokenGame !== S.st.activeGame) { S.broken = {}; S.fine = new Set(); brokenSeen = ''; brokenGame = S.st.activeGame; }
  brokenSig = sig;
  let r;
  try { r = await api.get('/api/modcheck'); } catch { brokenSig = ''; return; }
  if (sig !== brokenSig || JSON.stringify(r) === brokenSeen) return;
  S.broken = r.broken; S.fine = new Set(r.fine); brokenSeen = JSON.stringify(r);
  if (S.view === 'installed') renderInstalled();
}

/* ---------------------------------------------------------------- those mods, waiting for a version that works */
S.waiting = new Map();
let waitSig = '', waitBusy = false;
const WAIT_ICON = {none: 'history', later: 'search', works: 'checkCheck', fails: 'alert', unknown: 'search'};
function waitNote(w) {
  if (!w) return '';
  const v = w.new, text = {none: () => t('waiting.none'), later: () => waitBusy ? t('waiting.looking', {v}) : t('waiting.out', {v}), works: () => t('waiting.works', {v}), fails: () => t('waiting.fails', {v}), unknown: () => t('waiting.unknown', {v})};
  return `<span class="wait-note ${esc(w.state)}">${ic(WAIT_ICON[w.state])}<span>${esc(text[w.state]())}</span></span>`;
}
// Newer versions are downloaded and looked at in the background, once for each version of the mods and the catalog.
async function lookWaiting() {
  const game = S.st.activeGame, sig = JSON.stringify([game, S.broken, S.st.installed.map(r => r.fullName + r.version + r.enabled + r.pinned), S.st.catalogFetched]);
  if (sig === waitSig) return;
  waitSig = sig;
  const show = list => { S.waiting = new Map(list.map(w => [w.fullName, w])); if (S.view === 'updates') renderUpdates(); };
  if (!Object.keys(S.broken).length) { if (S.waiting.size) show([]); return; }
  try {
    const first = (await api.get('/api/waiting')).mods;
    if (sig !== waitSig) return;
    waitBusy = first.some(w => w.state === 'later');
    show(first);
    if (!waitBusy) return;
    const now = (await api.get('/api/waiting?ask=1')).mods;
    if (sig !== waitSig) return;
    waitBusy = false;
    show(now);
    for (const w of now) if (w.state === 'works' && first.find(f => f.fullName === w.fullName)?.state === 'later') toast(t('waiting.ready', {name: pretty(w.name), v: w.new}), 'ok', 7000);
  } catch { if (sig === waitSig) { waitSig = ''; waitBusy = false; } }
}
// The ones with an update to offer are in the table of updates, with a note.
function renderWaiting() {
  const el = $('#waiting'), offered = new Set(S.st.updates.map(u => u.fullName));
  const list = [...S.waiting.values()].filter(w => !offered.has(w.fullName));
  el.classList.toggle('hidden', !list.length);
  el.innerHTML = list.length ? `<h2 class="section-title"><span class="ornament"></span>${esc(t('waiting.title'))}</h2><p class="muted small">${esc(t('waiting.text'))}</p><div class="table wait">${list.map(w => {
    const p = S.byName.get(w.fullName.toLowerCase()), r = installedMap().get(w.fullName.toLowerCase());
    return `<div class="tr" data-open="${esc(w.fullName)}"><div class="cell-mod">${thumb(r?.icon || p?.icon, w.name, 'thumb-sm')}<div class="t"><span class="name">${esc(pretty(w.name))}</span><span class="sub">${esc(verText(w.version))}${w.enabled ? '' : ` · ${esc(t('badge.disabled'))}`}</span></div></div>
      ${waitNote(w)}<div class="cell-end"><button class="btn btn-secondary btn-sm" data-act="toggleBtn" data-name="${esc(w.fullName)}" data-on="${w.enabled ? 0 : 1}">${esc(t(w.enabled ? 'common.disable' : 'common.enable'))}</button>${p?.website || p?.url ? `<button class="btn btn-ghost btn-sm btn-icon" data-url="${esc(p.website || p.url)}" title="${esc(t('detail.website'))}" aria-label="${esc(t('detail.website'))}">${ic('external')}</button>` : ''}</div></div>`;
  }).join('')}</div>` : '';
}
// Answers 'go', 'skip' (only with canSkip: without those mods) or null.
async function askBroken(list, canSkip) {
  return modal({title: t('waiting.askTitle'), body: `<p>${esc(t('waiting.askText'))}</p>${list.map(b => `<div class="list-row">${thumb(S.byName.get(b.name.toLowerCase())?.icon, modName(b.name), 'thumb-sm')}<div class="grow">${esc(modName(b.name))}<small>${esc(b.missing.slice(0, 6).join(', ') + (b.missing.length > 6 ? '…' : ''))}</small></div></div>`).join('')}`,
    actions: [{label: t('common.cancel'), value: null}, {label: t('waiting.askGo'), value: 'go', primary: !canSkip}, ...(canSkip ? [{label: t('waiting.askSkip'), value: 'skip', primary: true}] : [])]});
}

/* ---------------------------------------------------------------- what has changed, and going back */
const CHANGE_ICON = {installed: 'download', updated: 'refresh', older: 'undo', removed: 'trash', enabled: 'power', disabled: 'power'};
const olderNow = c => c.what === 'updated' && c.from.localeCompare(c.to, 'en', {numeric: true}) > 0;
// One line for each kind of change: "Updated: Map 1.0 → 1.1".
function changeLines(changes, max = 4) {
  const kinds = new Map();
  for (const c of changes) { const k = olderNow(c) ? 'older' : c.what; if (!kinds.has(k)) kinds.set(k, []); kinds.get(k).push(c); }
  const one = c => modName(c.name) + (c.what === 'updated' ? ` ${verText(c.from)} → ${verText(c.to)}` : '');
  const text = {installed: list => t('history.installed', {list}), updated: list => t('history.updated', {list}), older: list => t('history.older', {list}), removed: list => t('history.removed', {list}), enabled: list => t('history.enabled', {list}), disabled: list => t('history.disabled', {list})};
  return [...kinds].map(([k, l]) => `<div class="change ${k}">${ic(CHANGE_ICON[k])}<span title="${esc(I18N.list(l.map(one)))}">${esc(text[k](I18N.list(l.slice(0, max).map(one)) + (l.length > max ? `… (+${l.length - max})` : '')))}</span></div>`).join('');
}
async function historyDialog() {
  let list;
  try { list = (await api.get('/api/history')).entries; } catch (e) { toast(e.message, 'err'); return; }
  const rows = list.map((e, i) => `<div class="list-row history-row"><div class="grow">${changeLines(e.changes)}<small title="${esc(I18N.when(e.when))}">${esc(I18N.ago(e.when))} · ${esc(I18N.when(e.when))}${e.back ? ` · ${esc(t('history.wasBack'))}` : ''}</small></div>
    <button class="btn btn-secondary btn-sm" data-back="${esc(e.id)}">${i ? '' : ic('undo')}${esc(i ? t('history.before') : t('history.undo'))}</button></div>`).join('');
  const done = modal({title: t('history.title'), wide: true, body: list.length ? `<p>${esc(t('history.text'))}</p><div class="scroll-list">${rows}</div>` : `<p>${esc(t('history.none'))}</p>`, actions: [{label: t('common.close'), value: null}]});
  $('#modalCard').onclick = e => { const b = e.target.closest('[data-back]'); if (b) S.closeModal(b.dataset.back); };
  const id = await done;
  $('#modalCard').onclick = null;
  if (id) await goBackTo(list.find(e => e.id === id));
}
async function goBackTo(entry) {
  let p;
  try { p = await api.get('/api/history/plan?id=' + encodeURIComponent(entry.id)); } catch (e) { toast(e.message, 'err'); return; }
  const any = p.changes.length || p.profile;
  const v = await modal({title: t('history.planTitle'), wide: true, body: `<p class="muted small">${esc(I18N.when(entry.when))}</p>${any ? `<p>${esc(t('history.planText'))}</p><div class="scroll-list plan">${changeLines(p.changes, 40)}${p.profile ? `<div class="change">${ic('layers')}<span>${esc(t('history.planProfile', {name: p.profile}))}</span></div>` : ''}</div>` : `<p>${esc(t('history.planNone'))}</p>`}
    ${p.missing.length ? `<p class="keys-warn">${ic('alert')}<span>${esc(t('history.planMissing', {list: I18N.list(p.missing.map(modName))}))}</span></p>` : ''}`,
    actions: any ? [{label: t('common.cancel'), value: null}, {label: t('history.go'), value: 'go', primary: true}] : [{label: t('common.close'), value: null}]});
  if (v !== 'go') return historyDialog();
  await act(() => api.post('/api/history/back', {name: entry.id}), t('history.done')).catch(() => {});
}
$('#openHistory').onclick = historyDialog;

/* ---------------------------------------------------------------- Linux: Steam opens the game through Loomfly */
// A profile's own saves need Loomfly's line in the game's launch options. True if there is nothing left to do.
async function steamStep() {
  if (!S.st?.run?.steamLine) return true;
  const look = async () => (await api.get('/api/steam-line')).set;
  if (await look().catch(() => false)) return true;
  const line = S.st.run.steamLine, game = S.st.settings.activeGame;
  let set = false;
  const timer = setInterval(async () => {
    if (set || S.st.settings.activeGame !== game || !await look().catch(() => false) || set) return;
    set = true; S.closeModal('set');
  }, 1500);
  const wait = modal({title: t('own.stepTitle'), body: `<p>${esc(t('own.stepText'))}</p><code class="pn-code step-code">${esc(line)}</code><p class="muted small">${esc(t('own.stepWait'))}</p>`,
    actions: [{label: t('own.stepLater'), value: null}, {label: t('own.stepOpen'), value: 'open', primary: !S.st.deck?.canSetLine},
      ...(S.st.deck?.canSetLine ? [{label: t('deck.lineDo'), value: 'do', primary: true}] : [])]});
  [...$$('#modalCard .modal-actions button')][1].onclick = async () => { // it stays open: the line is there to be seen while pasting
    await navigator.clipboard.writeText(line).catch(() => {});
    api.post('/api/open', {what: 'steamgame'}).catch(e => toast(e.message, 'err'));
  };
  const v = await wait;
  clearInterval(timer);
  if (v === 'do' && !set) return putSteamLine();
  if (set) { toast(t('own.stepDone')); refreshState().catch(() => {}); }
  return set;
}

/* ---------------------------------------------------------------- Steam Deck and Steam's Game Mode */
async function putSteamLine() {
  if (!await confirmBox(t('deck.lineTitle'), t('deck.lineText', {game: gameInfo().shortName}), t('deck.lineDo'))) return false;
  try { await act(() => api.post('/api/steam-line'), t('own.stepDone')); return true; } catch { return false; }
}
function renderDeck() {
  const d = S.st.deck || {}, note = $('#deckNote');
  $('#deckPanel').classList.toggle('hidden', !d.canPrepare && !d.gameMode);
  $('#deckPrepare').closest('.field').classList.toggle('hidden', !d.canPrepare);
  $('#deckQuit').classList.toggle('hidden', !d.gameMode);
  $('#deckHint').textContent = t(d.ready ? 'deck.ready' : 'deck.hint');
  $('#deckPrepare').textContent = t(d.ready ? 'deck.again' : 'deck.do');
  const show = d.deck && d.canPrepare && !d.ready;
  note.classList.toggle('hidden', !show);
  if (show) note.innerHTML = `<span>${ic('gamepad')} ${esc(t('deck.note'))}</span><button class="btn btn-primary btn-sm" data-act="deckprepare">${esc(t('deck.do'))}</button>`;
}
async function prepareDeck() {
  try { await act(() => api.post('/api/deck/prepare')); } catch { return; }
  await modal({title: t('deck.doneTitle'), body: `<p>${esc(t('deck.doneText'))}</p>`, actions: [{label: t('common.done'), value: true, primary: true}]});
}
$('#deckPrepare').onclick = prepareDeck;
$('#deckQuit button').onclick = () => api.post('/api/quit').catch(() => {});

/* ---------------------------------------------------------------- a game installed with Loomfly open */
let looked = 0;
async function findGames(force) {
  if (!S.st || S.booting || document.hidden || !S.st.games?.some(g => !g.gameValid) || !force && Date.now() - looked < 4000) return;
  looked = Date.now();
  const found = (await api.post('/api/game/find').catch(() => null))?.found || [];
  if (!found.length) return;
  await refreshState();
  if (S.view === 'settings') renderView();
  for (const id of found) toast(t('setup.found', {name: S.st.games.find(g => g.id === id)?.name || id}));
}
addEventListener('focus', () => { findGames().catch(() => {}); brokenSig = ''; if (S.st?.gameValid && S.st.installed.length) lookBroken(); }); // the game may have been updated
setInterval(() => { if (S.st && !S.st.gameValid) findGames().catch(() => {}); }, 15000);

/* ---------------------------------------------------------------- back from Steam */
// The hint about Steam's launch options goes away by itself once they are set.
addEventListener('focus', () => { if ($('.platform-note:not(.hidden)') && (S.st?.run?.native || S.st?.run?.steamLine)) refreshState().catch(() => {}); });

/* ---------------------------------------------------------------- a friend's code: compare before changing anything */
async function compareCode() {
  const code = $('#importCode').value.trim();
  if (!code) return $('#importCode').focus();
  const btn = $('#importCodeBtn');
  let c;
  btn.disabled = true;
  try { c = await api.post('/api/profile/compare', {code}); } catch (e) { toast(e.message, 'err', 7000); return; } finally { btn.disabled = false; }
  const of = what => c.changes.filter(x => x.what === what), names = l => I18N.list(l.map(x => modName(x.name || x)));
  const row = (icon, n, title, text, cls = '') => n ? `<div class="change ${cls}">${ic(icon)}<span class="wrap"><strong>${esc(title)}</strong>${text ? `<small>${esc(text)}</small>` : ''}</span></div>` : '';
  const ins = of('installed'), up = of('updated'), on = of('enabled'), off = of('disabled');
  const body = `${c.changes.length ? '' : c.cannot.length ? '' : `<p>${esc(t('match.equal'))}</p>`}<div class="scroll-list plan match">
    ${row('check', c.same.length, t('match.same', {count: c.same.length}), names(c.same), 'enabled')}
    ${row('download', ins.length, t('match.installed', {count: ins.length}), names(ins), 'installed')}
    ${row('refresh', up.length, t('match.updated', {count: up.length}), I18N.list(up.map(x => `${modName(x.name)} ${verText(x.from)} → ${verText(x.to)}`)), 'updated')}
    ${row('power', on.length, t('match.enabled', {count: on.length}), names(on), 'enabled')}
    ${row('power', off.length, t('match.disabled', {count: off.length}), names(off), 'disabled')}
    ${row('alert', c.cannot.length, t('match.cannot', {count: c.cannot.length}), I18N.list(c.cannot.map(x => x.have ? t('match.noVersion', {name: modName(x.name), want: x.want, have: verText(x.have)}) : t('match.notThere', {name: modName(x.name)}))), 'warn')}</div>
    ${c.byHand.length ? `<p class="muted small">${esc(t('match.byHand', {list: names(c.byHand)}))}</p>` : ''}${c.changes.length && c.profile ? `<p class="muted small">${esc(t('match.note', {name: c.profile}))}</p>` : ''}`;
  const v = await modal({title: t('match.title', {name: c.name}), wide: true, body, actions: [{label: t('common.cancel'), value: null}, {label: t('match.apart'), value: 'apart'}, ...(c.changes.length ? [{label: t('match.go'), value: 'go', primary: true}] : [])]});
  if (!v) return;
  await act(() => api.post(v === 'go' ? '/api/profile/match' : '/api/profile/import-code', {code}), v === 'go' ? c.cannot.length ? null : t('match.done', {name: c.name}) : r => t('profiles.imported', {name: r.name}))
    .then(() => { $('#importCode').value = ''; if (v === 'go' && c.cannot.length) toast(t('match.cannot', {count: c.cannot.length}), 'warn', 7000); }).catch(() => {});
}

/* ---------------------------------------------------------------- collections of mods to start from */
S.collections = []; S.colFor = '';
async function lookCollections() {
  const sig = JSON.stringify([S.st.activeGame, I18N.lang, S.st.catalogFetched]);
  if (sig === S.colFor || !S.st.catalogCount && !S.catalog.length) return;
  S.colFor = sig;
  try {
    const l = (await api.get('/api/collections')).collections;
    if (sig !== S.colFor) return;
    S.collections = l;
    if (S.view === 'profiles') renderCollections();
  } catch { S.colFor = ''; }
}
const colIcon = n => thumb(S.byName.get(n.toLowerCase())?.icon, modName(n));
function renderCollections() {
  lookCollections();
  const el = $('#collections'), on = S.st.gameValid && S.collections.length && JSON.parse(S.colFor || '[0]')[0] === S.st.activeGame;
  el.classList.toggle('hidden', !on); $('#profilesTitle').classList.toggle('hidden', !on);
  if (!on) return;
  el.innerHTML = `<h2 class="section-title"><span class="ornament"></span>${esc(t('collections.title'))}</h2><div class="col-grid">${S.collections.map(c => `<article class="pcard col-card"><h3>${esc(c.name)}</h3><p>${esc(c.text)}</p><div class="stack">${c.mods.slice(0, 5).map(x => colIcon(x.name)).join('')}${c.mods.length > 5 ? `<span class="more">+${I18N.num(c.mods.length - 5)}</span>` : ''}</div>
    <div class="col-foot"><span class="muted small">${esc(t('collections.count', {count: c.mods.length}))}</span><button class="btn btn-secondary btn-sm" data-act="collection" data-name="${esc(c.id)}" aria-label="${esc(`${t('collections.see')}: ${c.name}`)}">${esc(t('collections.see'))}</button></div></article>`).join('')}</div>`;
}
async function openCollection(id) {
  const c = S.collections.find(x => x.id === id);
  if (!c) return;
  const row = (x, i) => `<label class="list-row link">${thumb(S.byName.get(x.name.toLowerCase())?.icon, modName(x.name), 'thumb-sm')}<div class="grow">${esc(modName(x.name))}<small>${esc(x.note)}</small></div>${x.pick ? `<input type="radio" class="radio" name="pick-${esc(x.pick)}" data-mod="${i}" ${x.on ? 'checked' : ''}>` : `<input type="checkbox" class="switch" data-mod="${i}" ${x.on ? 'checked' : ''}>`}</label>`;
  const picks = c.mods.filter(x => x.pick), rest = c.mods.filter(x => !x.pick), at = x => c.mods.indexOf(x), saves = S.st.ownSaves;
  const none = picks.length ? `<label class="list-row link"><div class="grow">${esc(t('collections.noneOf'))}</div><input type="radio" class="radio" name="pick-${esc(picks[0].pick)}"></label>` : '';
  const wait = modal({title: c.name, wide: true, body: `<p>${esc(t('collections.text'))}</p><div class="scroll-list col-list">${picks.length ? `<h4>${esc(t('collections.one'))}</h4>${picks.map(x => row(x, at(x))).join('')}${none}<h4>${esc(t('collections.add'))}</h4>` : ''}${rest.map(x => row(x, at(x))).join('')}</div>
    ${saves ? `<label class="field col-saves"><div class="grow"><strong>${esc(t('collections.saves'))}</strong><small>${esc(t(c.saves ? 'collections.savesWhy' : 'collections.savesText'))}</small></div><input type="checkbox" class="switch" id="colSaves" ${c.saves ? 'checked' : ''}></label>` : ''}`,
    actions: [{label: t('common.cancel'), value: null}, {label: t('profiles.create'), value: 'go', primary: true}]});
  const card = $('#modalCard'), go = $('.btn-primary', card);
  let chosen = [], own = false;
  const read = () => { chosen = $$('[data-mod]:checked', card).map(e => c.mods[+e.dataset.mod].name); own = !!$('#colSaves', card)?.checked; go.disabled = !chosen.length; };
  card.addEventListener('change', read); read();
  const v = await wait;
  card.removeEventListener('change', read);
  if (v !== 'go') return;
  let name = '', broken = null;
  const make = force => act(async () => { name = (await api.post('/api/collections/use', {code: c.id, name: c.name, names: chosen, force})).name; }, () => t('profiles.createdToast', {name}));
  await make(false).catch(e => { broken = e.data?.broken; });
  if (broken) {
    const bad = new Set(broken.map(b => b.name));
    const x = await askBroken(broken, chosen.some(n => !bad.has(n)) && broken.every(b => chosen.includes(b.name)));
    if (!x) return;
    if (x === 'skip') chosen = chosen.filter(n => !bad.has(n));
    await make(true).catch(() => {});
  }
  if (name && own) await act(() => api.post('/api/profile/own', {name, what: 'saves', on: true, empty: true}), t('own.savesDone', {name})).then(() => steamStep()).catch(() => {});
}
Object.assign(featureActs, {collection: el => openCollection(el.dataset.name)});
