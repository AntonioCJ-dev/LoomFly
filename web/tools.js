'use strict';
/* The keys of the mods, the text for asking for help, copies of profiles and launch options, and which mods are
   from before the game's last big version. Loaded after features.js. */

/* ---------------------------------------------------------------- the game's last big version */
const milestone = () => gameInfo().milestone || null;
const sinceDay = d => (d || '').slice(0, 10);
const isRecent = p => { const m = milestone(); return !!m && sinceDay(p.released) >= m.date; };
const recentPill = p => isRecent(p) ? `<span class="pill sea" title="${esc(t('since.pillTip', {name: milestone().name}))}">${ic('check')}${esc(t('since.pill', {name: milestone().name}))}</span>` : '';
// In a mod's details, where there is room to say what it means.
function agePill(released) {
  const m = milestone();
  if (!m || !released) return '';
  return sinceDay(released) >= m.date ? recentPill({released}) : `<span class="pill ghost" title="${esc(t('since.olderTip', {name: m.name}))}">${ic('history')}${esc(t('since.older', {name: m.name}))}</span>`;
}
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
  if (S.cfgDirty && !confirm(t('config.discardConfirm'))) return;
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
  btn.classList.add('waiting'); btn.textContent = t('keys.press');
  const end = keys => {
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
  keys: () => openKeys(),
  keyset: el => captureKey(el),
  keyclear: el => saveKey(keyBinds[+el.dataset.i], []),
  pdup: el => duplicateProfile(el.dataset.name),
  pargs: el => argsDialog(el.dataset.name),
});

/* ---------------------------------------------------------------- back from Steam */
// The hint about Steam's launch options goes away by itself once they are set.
addEventListener('focus', () => { if ($('.platform-note:not(.hidden)') && S.st?.run?.native) refreshState().catch(() => {}); });
