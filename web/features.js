'use strict';
/* Loomfly's own updates, copies of the saves, adopting mods, desktop shortcuts and play time, favourites,
   pinned versions, and finding out which mod is failing. Loaded after app.js. */

/* ---------------------------------------------------------------- a newer Loomfly */
const AppUpdate = {
  info: null,
  async check(force = false) {
    if (!force && S.st?.settings.checkUpdates === false) { this.info = null; this.render(); return null; }
    try { this.info = await api.get('/api/app-update' + (force ? '?force=1' : '')); }
    catch (e) { if (force) toast(e.message, 'err'); return null; }
    this.render();
    return this.info;
  },
  render() {
    const b = $('#appUpdate'), i = this.info;
    const show = !!i?.available && S.st?.settings.checkUpdates !== false && S.st?.settings.skipVersion !== i.version;
    b.classList.toggle('hidden', !show);
    if (show) { $('span', b).textContent = t('appUpdate.nav', {v: i.version}); b.title = t('appUpdate.title', {v: i.version}); }
  },
  async open() {
    const i = this.info;
    if (!i?.available) return;
    const v = await modal({title: t('appUpdate.title', {v: i.version}), wide: true,
      body: `<p>${esc(t('appUpdate.have', {v: S.st.version}))} <span class="muted">${esc(t('appUpdate.published', {when: I18N.ago(i.published)}))}</span></p>
        ${i.notes ? `<h4 class="sub-h">${esc(t('appUpdate.notes'))}</h4><div class="md release-notes">${sanitizeMarkdown(i.notes)}</div>` : ''}`,
      actions: [{label: t('appUpdate.skip'), value: 'skip'}, {label: t('setup.later'), value: null}, i.canInstall ? {label: t('appUpdate.install'), value: 'install', primary: true} : {label: t('appUpdate.download'), value: 'go', primary: true}]});
    if (v === 'install') await this.install();
    if (v === 'go') this.page();
    if (v === 'skip') { await saveSetting({skipVersion: i.version}); this.render(); }
  },
  page() { api.post('/api/open', {what: 'url', url: this.info.url}).catch(e => toast(e.message, 'err')); },
  async install() {
    if (S.cfgDirty && !confirm(t('config.discardConfirm'))) return;
    S.ownAction = true; // the poll shows the download's progress, but not its result
    try {
      await api.post('/api/app-update/install');
      S.cfgDirty = false; S.restarting = true;
      showTask({running: true, title: t('appUpdate.restarting'), detail: ' ', progress: -1}); // stays until the window closes
      return;
    } catch (e) {
      S.ownAction = false; lastRunning = false; showTask({running: false});
      const go = await modal({title: t('appUpdate.title', {v: this.info.version}), body: `<p>${esc(e.message)}</p>`,
        actions: [{label: t('common.close'), value: null}, {label: t('appUpdate.byHand'), value: 'go', primary: true}]});
      if (go === 'go') this.page();
    }
  },
  // The first page after an update says how it went.
  greet() {
    const u = S.updated;
    if (u === 'ok') toast(t('appUpdate.done', {v: S.st.version}));
    if (u === 'failed') toast(t('appUpdate.undone'), 'warn', 8000);
  },
};

/* ---------------------------------------------------------------- copies of the saves */
const whenText = d => new Intl.DateTimeFormat(I18N.lang, {day: 'numeric', month: 'long', hour: '2-digit', minute: '2-digit', ...(new Date(d).getFullYear() === new Date().getFullYear() ? {} : {year: 'numeric'})}).format(new Date(d));
async function savesDialog() {
  let data;
  const load = async () => { data = await api.get('/api/saves'); };
  try { await load(); } catch (e) { toast(e.message, 'err'); return; }
  const kinds = {auto: t('saves.auto'), manual: t('saves.manual'), restore: t('saves.restore')};
  const rows = () => data.backups.length ? data.backups.map(b => `<div class="list-row"><div class="grow">${esc(whenText(b.when))}<small>${esc(kinds[b.kind])}${b.of ? ` · ${esc(t('saves.of', {name: b.of}))}` : ''}${b.slots.length ? ` · ${esc(t('saves.slots', {count: b.slots.length, list: I18N.list(b.slots)}))}` : ''} · ${esc(bytes(b.size))}</small></div>
      <button class="btn btn-secondary btn-sm" data-save-restore="${esc(b.id)}">${esc(t('saves.restoreBtn'))}</button>
      <button class="btn btn-ghost btn-sm btn-icon" data-save-delete="${esc(b.id)}" title="${esc(t('common.delete'))}">${ic('trash')}</button></div>`).join('')
    : `<p class="muted small">${esc(t('saves.none'))}</p>`;
  const draw = () => { const el = $('#savesList'); if (el) el.innerHTML = rows(); };
  const onClick = async e => {
    const b = e.target.closest('[data-save-now],[data-save-restore],[data-save-delete]');
    if (!b) return;
    const id = b.dataset.saveRestore || b.dataset.saveDelete, item = data.backups.find(x => x.id === id);
    if ('saveNow' in b.dataset) {
      b.disabled = true;
      try { await api.post('/api/saves/backup'); await load(); draw(); toast(t('saves.copied')); } catch (err) { toast(err.message, 'err'); }
      b.disabled = false;
      return;
    }
    // the question takes the dialog's place; afterwards the list comes back
    S.closeModal?.('swap');
    const when = whenText(item.when);
    if (b.dataset.saveRestore) {
      if (await confirmBox(t('saves.restoreTitle'), t('saves.restoreText', {when}), t('saves.restoreBtn'))) {
        try { await api.post('/api/saves/restore', {name: id}); toast(t('saves.restored')); } catch (err) { toast(err.message, 'err', 6000); }
      }
    } else if (await confirmBox(t('saves.deleteTitle'), t('saves.deleteText', {when}), t('common.delete'), true)) {
      try { await api.post('/api/saves/delete', {name: id}); } catch (err) { toast(err.message, 'err'); }
    }
    savesDialog();
  };
  const p = modal({title: t('saves.title'), wide: true,
    body: `<div class="row-gap saves-bar"><button class="btn btn-secondary btn-sm" data-save-now ${data.files ? '' : 'disabled'}>${ic('save')}${esc(t('saves.copyNow'))}</button><button class="btn btn-ghost btn-sm" data-act="openBackups">${ic('folder')}${esc(t('common.openFolder'))}</button></div><div id="savesList" class="scroll-list">${rows()}</div>`,
    actions: [{label: t('common.close'), value: null}]});
  const card = $('#modalCard');
  card.addEventListener('click', onClick);
  await p;
  card.removeEventListener('click', onClick);
}

/* ---------------------------------------------------------------- mods installed outside Loomfly */
async function adoptDialog() {
  let list;
  try { list = (await api.get('/api/adoptable')).mods || []; } catch (e) { toast(e.message, 'err'); return; }
  if (!list.length) { toast(t('adopt.nothing'), 'warn'); return; }
  const row = a => `<label class="list-row adopt-row"><input type="checkbox" checked data-entry="${esc(a.entry)}">${thumb(a.icon, a.name, 'thumb-sm')}
    <div class="grow">${esc(pretty(a.name))}${a.version ? ` <span class="ver">${esc(a.version)}</span>` : ''}<small>${esc(a.fullName ? t('adopt.known', {name: `${a.owner} · ${pretty(a.name)}`}) : t('adopt.unknown'))}</small></div>
    ${a.enabled ? '' : `<span class="pill">${esc(t('badge.disabled'))}</span>`}</label>`;
  const p = modal({title: t('adopt.title'), wide: true, body: `<p>${esc(t('adopt.text'))}</p><div class="scroll-list" id="adoptList">${list.map(row).join('')}</div>`,
    actions: [{label: t('common.cancel'), value: null}, {label: t('adopt.add'), value: 'ok', primary: true}]});
  if (await p !== 'ok') return;
  const names = $$('#adoptList input:checked').map(i => i.dataset.entry);
  if (!names.length) return;
  await act(() => api.post('/api/adopt', {names}), r => t('adopt.done', {count: r.count})).catch(() => {});
}

/* ---------------------------------------------------------------- play time and desktop shortcuts */
function duration(sec) {
  const h = sec / 3600, unit = h >= 1 ? 'hour' : 'minute', n = h >= 1 ? (h < 10 ? Math.round(h * 10) / 10 : Math.round(h)) : Math.max(1, Math.round(sec / 60));
  return new Intl.NumberFormat(I18N.lang, {style: 'unit', unit, unitDisplay: 'short'}).format(n);
}
const playStat = key => { const s = S.st?.playtime?.[key]; return s && s.seconds >= 60 ? s : null; };
function playText(key, last = true) {
  const s = playStat(key);
  if (!s) return '';
  return t('playtime.played', {time: duration(s.seconds)}) + (last ? ` · ${I18N.ago(s.last)}` : '');
}
function renderPlaytime() {
  const el = $('#launchPlayed'), st = S.st;
  const key = !st.modsActive ? '~vanilla' : st.settings.activeProfile || '~none';
  const txt = playText(key);
  el.textContent = txt;
  el.classList.toggle('hidden', !txt);
}
// A game was opened or closed: only what depends on it is drawn again, so nothing being typed is lost.
async function refreshPlaytime() {
  let st;
  try { st = await api.get('/api/state'); } catch { return; }
  if (!S.st || st.activeGame !== S.st.activeGame) return;
  S.st.playtime = st.playtime; S.st.playing = st.playing;
  renderPlaytime();
  if (S.view === 'profiles' || S.view === 'logs') renderView();
}
async function makeShortcut(name) {
  try { await api.post('/api/shortcut', {name}); toast(t('shortcut.done')); } catch (e) { toast(e.message, 'err'); }
}
// A desktop shortcut asked for a game and a profile: do what the user would do by hand, in sight.
async function runShortcut(req) {
  while (S.booting || !S.st) await new Promise(r => setTimeout(r, 150));
  if (req.game !== S.st.activeGame) await switchGame(req.game);
  if (S.st.activeGame !== req.game) return;
  if (req.profile) {
    const p = S.st.profiles.find(x => x.name.toLowerCase() === req.profile.toLowerCase());
    if (!p) { toast(t('shortcut.missing', {name: req.profile}), 'warn', 7000); return; }
    if (S.st.settings.activeProfile !== p.name) {
      try { await act(() => api.post('/api/profile/apply', {name: p.name})); } catch { return; }
    }
  }
  if (!S.st.modsActive) { try { await act(() => api.post('/api/mods-active', {active: true})); } catch { return; } }
  if (await launch()) setTimeout(() => api.post('/api/minimize').catch(() => {}), 2500);
}

/* ---------------------------------------------------------------- profiles with their own saves and settings */
const ownPills = p => p.ownSaves || p.ownConfig || p.args ? `<div class="own-pills">${p.ownSaves ? `<span class="pill ghost">${ic('save')}${esc(t('own.savesPill'))}</span>` : ''}${p.ownConfig ? `<span class="pill ghost">${ic('sliders')}${esc(t('own.configPill'))}</span>` : ''}${p.args ? `<span class="pill ghost" title="${esc(p.args)}">${ic('terminal')}${esc(t('args.pill'))}</span>` : ''}</div>` : '';
async function toggleOwn(name, what) {
  const p = S.st.profiles.find(x => x.name === name);
  if (!p) return;
  const saves = what === 'saves', on = !(saves ? p.ownSaves : p.ownConfig), k = saves ? 'saves' : 'config';
  if (S.cfgDirty && !saves && !confirm(t('config.discardConfirm'))) return;
  let empty = false;
  if (on && saves) {
    const v = await modal({title: t('own.savesTitle', {name}), body: `<p>${esc(t('own.savesText'))}</p><p class="muted small">${esc(t('own.steam'))}${S.st.run?.steamLine && S.st.run.wine ? ' ' + esc(t('own.proton')) : ''}</p>`,
      actions: [{label: t('common.cancel'), value: null}, {label: t('own.empty'), value: 'empty'}, {label: t('own.copy'), value: 'copy', primary: true}]});
    if (!v) return;
    empty = v === 'empty';
  } else if (!await confirmBox(t(`own.${k}${on ? '' : 'Off'}Title`, {name}), t(`own.${k}${on ? '' : 'Off'}Text`, {name}), t(on ? 'own.use' : `own.${k}Off`))) return;
  S.cfgDirty = false; S.cfgPath = null;
  await act(() => api.post('/api/profile/own', {name, what, on, empty}), t(on ? `own.${k}Done` : 'own.offDone', {name})).then(() => on && saves && steamStep()).catch(() => {});
}

/* ---------------------------------------------------------------- a look before playing */
async function readyToPlay() {
  if (!S.st?.modsActive || !S.st.settings.checkBeforePlay) return true;
  let r;
  try { r = await api.get('/api/preflight'); } catch { return true; } // never a reason not to play
  const g = r.game;
  const bad = r.broken || [];
  if (!r.needs.length && !bad.length && !g) return true;
  const names = l => I18N.list(l.slice(0, 4).map(modName)) + (l.length > 4 ? '…' : '');
  const what = n => t(`check.${n.kind}`, {name: modName(n.name), have: n.have || '', v: n.version || ''});
  const fixable = r.needs.some(n => n.canFix);
  const body = `${g ? `<p><strong>${esc(t('check.gameTitle', {game: gameInfo().shortName}))}</strong> ${esc(t('check.gameText', {when: I18N.ago(g.when)}))}</p>${g.old.length ? `<p class="muted small">${esc(t('check.gameOld', {count: g.old.length, list: names(g.old)}).replace(/…[.。]/, '…'))}</p>` : ''}` : ''}
    ${r.needs.length || bad.length ? `<div class="scroll-list">${bad.map(b => `<div class="list-row">${thumb(S.byName.get(b.name.toLowerCase())?.icon, modName(b.name), 'thumb-sm')}<div class="grow">${esc(t('check.broken', {name: modName(b.name)}))}<small>${esc(t('check.brokenTip', {list: b.missing.slice(0, 3).join(', ') + (b.missing.length > 3 ? '…' : '')}))}</small></div>
      <button class="btn btn-secondary btn-sm" data-broken="${b.update ? 'update' : 'off'}" data-name="${esc(b.name)}">${esc(b.update ? t('check.update') : t('common.disable'))}</button></div>`).join('')}${r.needs.map(n => `<div class="list-row">${thumb(S.byName.get(n.name.toLowerCase())?.icon, modName(n.name), 'thumb-sm')}<div class="grow">${esc(what(n))}<small>${esc(t('check.by', {list: names(n.by)}))}${n.canFix ? '' : ` · ${esc(t('check.noFix'))}`}</small></div></div>`).join('')}</div>
    <label class="check check-flush"><input type="checkbox" id="checkIgnore"><span>${esc(t('check.ignore'))}</span></label>` : ''}`;
  const asked = modal({title: t('check.title'), body, wide: true, actions: [{label: t('common.cancel'), value: null},
    ...(g ? [{label: t('check.vanilla'), value: 'vanilla'}] : []),
    {label: t('check.anyway'), value: 'play', primary: !fixable},
    ...(fixable ? [{label: t('check.fix'), value: 'fix', primary: true}] : [])]});
  $$('#modalCard [data-broken]').forEach(b => b.onclick = () => S.closeModal(b)); // one mod: then another look
  const v = await asked;
  if (!v) return false;
  if (v.dataset) {
    const {broken, name} = v.dataset;
    try { await act(() => broken === 'update' ? api.post('/api/install', {name, version: ''}) : api.post('/api/enable', {name, enabled: false, cascade: true})); } catch { return false; }
    return readyToPlay();
  }
  if ($('#checkIgnore')?.checked && v === 'play') await api.post('/api/preflight/ignore').catch(() => {});
  try {
    if (v === 'vanilla') await act(() => api.post('/api/mods-active', {active: false}));
    if (v === 'fix') await act(() => api.post('/api/preflight/fix'));
  } catch { return false; }
  return true;
}

/* ---------------------------------------------------------------- what an update brings */
S.changes = new Set(); // updates whose changes are open
const changeLogs = new Map(); // "name version" -> markdown, null while it loads
const cmpVer = (a, b) => { const x = String(a).split('.'), y = String(b).split('.'); for (let i = 0; i < Math.max(x.length, y.length); i++) { const d = (parseInt(x[i]) || 0) - (parseInt(y[i]) || 0); if (d) return d; } return 0; };
// Changelogs have a heading per version: keep the ones after the installed version.
function newerChanges(md, from) {
  const head = /^\s{0,3}(?:#{1,6}\s*|\*\*\s*|[-*]\s+(?=\**v?\d+\.\d+[\d.]*\**:?\s*$))?(?:version\s*|release\s*)?\[?\**v?(\d+\.\d+(?:\.\d+){0,2})\b/i;
  const out = []; let keep = false, seen = false;
  for (const line of md.split('\n')) {
    const m = head.exec(line);
    if (m && (/^\s{0,3}(#|\*\*|[-*]\s)/.test(line) || /^\s*v?[\d.]+\W*$/i.test(line))) { seen = true; keep = !from || from === '0' || cmpVer(m[1], from) > 0; }
    if (keep) out.push(line);
  }
  return seen ? out.join('\n').trim() : md.trim();
}
function changesHTML(u) {
  const md = changeLogs.get(`${u.fullName} ${u.to}`);
  if (md == null) return '<div class="skeleton" style="width:60%"></div><div class="skeleton"></div>';
  const part = md && newerChanges(md, u.from);
  return part ? `<div class="md">${sanitizeMarkdown(part.length > 6000 ? part.slice(0, 6000) + '\n\n…' : part)}</div>` : `<p class="muted small">${esc(t('updates.noChanges'))}</p>`;
}
function toggleChanges(name) { if (!S.changes.delete(name)) S.changes.add(name); renderUpdates(); }
function loadChanges() {
  const btn = $('#showChanges'), ups = S.st.updates;
  btn.classList.toggle('hidden', !ups.length);
  $('span', btn).textContent = t(ups.length && ups.every(u => S.changes.has(u.fullName)) ? 'updates.hideChanges' : 'updates.showChanges');
  for (const u of ups) {
    const k = `${u.fullName} ${u.to}`;
    if (!S.changes.has(u.fullName) || changeLogs.has(k)) continue;
    changeLogs.set(k, null);
    api.get(`/api/readme?kind=changelog&name=${encodeURIComponent(u.fullName)}&version=${encodeURIComponent(u.to)}`).then(r => r.markdown || '', () => '').then(md => {
      changeLogs.set(k, md);
      const el = $$('[data-changes]').find(e => e.dataset.changes === u.fullName);
      if (el) el.innerHTML = changesHTML(u);
    });
  }
}

/* ---------------------------------------------------------------- since the last visit */
async function loadNews() {
  const game = S.st?.activeGame;
  let n;
  try { n = await api.get('/api/news'); } catch { return; }
  if (S.st?.activeGame !== game) return;
  S.news = {...n, game};
  if (S.view === 'explore') renderNews();
}
async function dismissNews() { S.news = null; renderNews(); await api.get('/api/news?seen=1').catch(() => {}); }
function renderNews() {
  const el = $('#news'), n = S.news;
  if (!n || n.game !== S.st.activeGame || !S.st.settings.showNews || S.q || S.cat) { el.innerHTML = ''; return; }
  const shown = new Map(visibleCatalog().map(p => [p.fullName.toLowerCase(), p]));
  const items = [...n.favs.map(f => ({p: shown.get(f.name.toLowerCase()), tag: `${verText(f.from)} → ${f.to}`, fav: true})), ...n.new.map(x => ({p: shown.get(x.toLowerCase()), tag: t('news.new')}))].filter(x => x.p);
  if (!items.length) { el.innerHTML = ''; return; }
  const max = 8, more = items.length - max;
  el.innerHTML = `<div class="news-head"><h2 class="section-title"><span class="ornament"></span>${esc(t('news.title'))}<small>${esc(I18N.ago(n.since))}</small></h2>
    ${more > 0 && !isHK() ? `<button class="btn btn-ghost btn-sm" data-act="newsAll">${esc(t('news.all', {count: items.length}))}</button>` : ''}<button class="btn btn-ghost btn-sm" data-act="newsSeen">${ic('check')}${esc(t('news.seen'))}</button></div>
    <div class="news-grid">${items.slice(0, max).map(({p, tag, fav}) => `<button class="news-item" data-open="${esc(p.fullName)}">${thumb(p.icon, p.name, 'thumb-sm')}<span class="t"><strong>${esc(pretty(p.name))}</strong><small class="${fav ? 'fav-tag' : ''}">${fav ? ic('heart') : ''}${esc(tag)}</small></span></button>`).join('')}</div>`;
}

/* ---------------------------------------------------------------- favourites, pins and previous versions */
const isFav = name => (S.st?.settings.favorites?.[S.st.activeGame] || []).some(f => f.toLowerCase() === name.toLowerCase());
const favBtn = (name, cls = 'btn-sm') => { const on = isFav(name); return `<button class="btn btn-ghost ${cls} btn-icon fav ${on ? 'on' : ''}" data-act="fav" data-name="${esc(name)}" aria-pressed="${on}" title="${esc(on ? t('detail.unfav') : t('detail.fav'))}">${ic('heart')}</button>`; };
async function toggleFav(name) {
  const on = !isFav(name);
  // every heart of this mod changes at once; the page is not drawn again under the pointer
  const favs = S.st.settings.favorites = S.st.settings.favorites || {}, g = S.st.activeGame;
  favs[g] = (favs[g] || []).filter(f => f.toLowerCase() !== name.toLowerCase());
  if (on) favs[g].push(name);
  $$('.fav').filter(b => b.dataset.name === name).forEach(b => { b.classList.toggle('on', on); b.setAttribute('aria-pressed', on); b.title = on ? t('detail.unfav') : t('detail.fav'); });
  if (S.view === 'explore') { if (S.cat === FAV) renderExplore(); else renderCategories(); }
  try { await api.post('/api/favorite', {name, on}); } catch (e) { toast(e.message, 'err'); refreshState(); }
}
async function setPin(name, on, quiet) {
  try { await api.post('/api/pin', {name, on}); } catch (e) { toast(e.message, 'err'); return; }
  const r = S.st.installed.find(x => x.fullName === name);
  if (!quiet) toast(on ? t('detail.pinnedOn', {name: modName(name), v: r?.version || ''}) : t('detail.pinnedOff', {name: modName(name)}));
  await refreshState();
  refreshDetail();
}
async function goBack(name) {
  const to = S.st.previous?.[name];
  if (!to) return;
  if (!await confirmBox(t('detail.goBackTitle', {v: verText(to)}), t('detail.goBackText', {v: verText(to)}), t('detail.goBack', {v: verText(to)}))) return;
  await act(() => api.post('/api/rollback', {name}), t('detail.wentBack', {name: modName(name), v: verText(to)})).catch(() => {});
  refreshDetail();
}
const verText = v => !v || v === 'local' || v === '0' ? '—' : v;

/* ---------------------------------------------------------------- what is failing */
let doctorSeen = '';
async function renderDoctor(force) {
  const el = $('#doctor');
  if (S.view !== 'logs') return;
  let d;
  try { d = await api.get('/api/diagnose'); } catch { return; }
  const game = S.st.activeGame, sig = JSON.stringify([game, I18N.lang, d, S.st.bisect, S.st.installed.map(r => r.fullName + r.enabled)]);
  if (!force && sig === doctorSeen) return;
  doctorSeen = sig;
  const im = installedMap();
  const text = i => ({
    missing: () => t('doctor.missing', {name: pretty(i.name), needs: i.needsMod ? modName(i.needsMod) : i.needs}),
    load: () => t('doctor.load', {name: pretty(i.name)}),
    exception: () => t('doctor.exception', {name: pretty(i.name), count: i.count}),
    error: () => t('doctor.error', {name: pretty(i.name), count: i.count}),
  })[i.kind]();
  const issues = d.issues.slice(0, 12);
  let body;
  if (d.empty) body = `<p class="muted">${esc(t('doctor.none'))}</p>`;
  else if (!issues.length) body = `<p class="doctor-ok">${ic('checkCircle')}<span>${esc(t('doctor.clean'))}</span></p>`;
  else body = `<div class="scroll-list">${issues.map(i => {
    const r = i.fullName && im.get(i.fullName.toLowerCase()), c = r && S.byName.get(r.fullName.toLowerCase());
    const need = i.needsMod && im.get(i.needsMod.toLowerCase());
    const fix = !i.needsMod || need?.enabled ? '' : need ? `<button class="btn btn-primary btn-sm" data-act="toggleBtn" data-on="1" data-name="${esc(i.needsMod)}">${esc(t('doctor.enable', {name: modName(i.needsMod)}))}</button>`
      : `<button class="btn btn-primary btn-sm" data-act="install" data-name="${esc(i.needsMod)}">${esc(t('doctor.install', {name: modName(i.needsMod)}))}</button>`;
    return `<div class="issue ${i.kind}"><div class="list-row">${thumb(r?.icon || c?.icon, i.name, 'thumb-sm')}<div class="grow">${esc(text(i))}</div>
      <button class="btn btn-ghost btn-sm" data-act="issueMore">${esc(t('doctor.details'))}</button>
      ${fix}${r?.enabled ? `<button class="btn btn-secondary btn-sm" data-act="toggleBtn" data-on="0" data-name="${esc(r.fullName)}">${esc(t('common.disable'))}</button>` : r ? `<span class="pill">${esc(t('badge.disabled'))}</span>` : ''}</div>
      <pre class="issue-log hidden">${esc(i.sample)}</pre></div>`;
  }).join('')}</div>`;
  const on = S.st.installed.filter(r => r.enabled).length;
  el.innerHTML = `<div class="doctor-head"><div><h2>${esc(t('doctor.title'))}</h2>${d.empty ? '' : `<span class="muted small">${esc(t('doctor.when', {when: I18N.ago(d.when)}))}${d.stale ? ` · ${esc(t('doctor.stale'))}` : ''}</span>`}</div>
    <div class="row-gap"><button class="btn btn-ghost btn-sm" data-act="history">${ic('history')}${esc(t('history.menu'))}</button>${S.st.bisect || on < 2 ? '' : `<button class="btn btn-secondary btn-sm" data-act="bisectStart" title="${esc(t('doctor.searchHint'))}">${ic('search')}${esc(t('doctor.search'))}</button>`}</div></div>${body}`;
}
async function startBisect() {
  if (!await confirmBox(t('bisect.title'), `${t('doctor.searchHint')} ${t('bisect.startText')}`, t('bisect.start'))) return;
  await act(() => api.post('/api/bisect/start')).catch(() => {});
  $('#main').scrollTop = 0;
}
function renderBisect() {
  const el = $('#bisectBox'), b = S.st?.bisect;
  el.classList.toggle('hidden', !b);
  if (!b) { el.innerHTML = ''; return; }
  const names = l => I18N.list(l.map(modName));
  el.innerHTML = b.culprit
    ? `<div class="bisect-text"><strong>${esc(t('bisect.found', {name: modName(b.culprit)}))}</strong><span>${esc(t('bisect.foundText'))}</span></div>
       <div class="row-gap"><button class="btn btn-ghost btn-sm" data-act="bisectStop">${esc(t('bisect.keepOn'))}</button><button class="btn btn-primary btn-sm" data-act="bisectStop" data-name="${esc(b.culprit)}">${esc(t('bisect.keepOff'))}</button></div>`
    : `<div class="bisect-text"><strong>${esc(t('bisect.title'))} · ${esc(t('bisect.step', {n: b.step}))} · ${esc(t('bisect.left', {count: b.suspects.length}))}</strong><span>${esc(t('bisect.ask'))}</span><span class="muted small bisect-on">${esc(t('bisect.on', {list: names(b.testing)}))}</span></div>
       <div class="row-gap"><button class="btn btn-ghost btn-sm" data-act="bisectStop">${esc(t('bisect.cancel'))}</button><button class="btn btn-secondary btn-sm" data-act="bisectAnswer" data-fails="0">${esc(t('bisect.no'))}</button><button class="btn btn-primary btn-sm" data-act="bisectAnswer" data-fails="1">${esc(t('bisect.yes'))}</button></div>`;
}

/* ---------------------------------------------------------------- automatic look */
const sysDark = matchMedia('(prefers-color-scheme: dark)');
const sysTheme = () => sysDark.matches ? 'void' : 'silk';
async function followSystem(animate = true) {
  if (!S.st?.settings.themeAuto || document.documentElement.dataset.theme === sysTheme()) return;
  const next = sysTheme();
  api.post('/api/settings', {theme: next}).catch(() => {});
  S.st.settings.theme = next;
  if (animate) await reveal(() => applyTheme(next), $(`[data-theme-set=${next}]`), next); else applyTheme(next);
}
sysDark.addEventListener('change', () => followSystem());
const styleFor = game => { const s = S.st.settings; return s.stylePerGame && s.styles?.[game] || s.style; };
async function saveStyle(style) {
  const s = S.st.settings, patch = {style};
  if (s.stylePerGame) patch.styles = {...(s.styles || {}), [S.st.activeGame]: style};
  Object.assign(s, patch);
  await api.post('/api/settings', patch).catch(() => {});
}
async function applyGameStyle(origin) {
  const next = styleFor(S.st.activeGame);
  if (!Deco.STYLES.includes(next) || next === Deco.current()) return;
  if (S.st.settings.style !== next) { S.st.settings.style = next; api.post('/api/settings', {style: next}).catch(() => {}); }
  await reveal(() => applyStyle(next), origin, document.documentElement.dataset.theme);
}

/* ---------------------------------------------------------------- events */
const featureActs = {
  fav: el => toggleFav(el.dataset.name),
  pown: el => toggleOwn(el.dataset.name, el.dataset.what),
  changes: el => toggleChanges(el.dataset.name),
  newsSeen: () => dismissNews(),
  newsAll: () => { S.sort = 'created'; $('#sort').value = 'created'; $('#sort').dispatchEvent(new Event('change')); $('.toolbar-explore').scrollIntoView({behavior: 'smooth', block: 'start'}); },
  pin: el => setPin(el.dataset.name, el.dataset.on === '1'),
  goback: el => goBack(el.dataset.name),
  adopt: () => adoptDialog(),
  pshortcut: el => makeShortcut(el.dataset.name),
  openBackups: () => api.post('/api/open', {what: 'backups'}).catch(e => toast(e.message, 'err')),
  issueMore: el => $('.issue-log', el.closest('.issue')).classList.toggle('hidden'),
  bisectStart: () => startBisect(),
  bisectAnswer: el => act(() => api.post('/api/bisect/answer', {fails: el.dataset.fails === '1'})).catch(() => {}),
  bisectStop: el => act(() => api.post('/api/bisect/stop', {name: el.dataset.name || ''})).catch(() => {}),
};
$('#appUpdate').onclick = () => AppUpdate.open();
$('#savesCopies').onclick = savesDialog;
$('#setCheckPlay').onchange = e => saveSetting({checkBeforePlay: e.target.checked});
$('#setNews').onchange = async e => { await saveSetting({showNews: e.target.checked}); renderNews(); };
$('#showChanges').onclick = () => { const all = S.st.updates.map(u => u.fullName), open = !all.every(n => S.changes.has(n)); S.changes = new Set(open ? all : []); renderUpdates(); };
$('#setBackup').onchange = e => saveSetting({backupSaves: e.target.checked});
$('#setCheckUpdates').onchange = async e => { await saveSetting({checkUpdates: e.target.checked}); AppUpdate.check(); };
$('#checkApp').onclick = async e => {
  const b = e.currentTarget; b.disabled = true;
  const i = await AppUpdate.check(true); b.disabled = false;
  if (i?.available) AppUpdate.open(); else if (i) toast(t('appUpdate.latest'));
};
$('#setThemeAuto').onchange = async e => { await saveSetting({themeAuto: e.target.checked}); followSystem(); };
$('#setStylePerGame').onchange = async e => {
  const styles = {...(S.st.settings.styles || {}), [S.st.activeGame]: Deco.current()};
  await saveSetting({stylePerGame: e.target.checked, styles});
};
