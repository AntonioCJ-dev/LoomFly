'use strict';
/* For those who make mods: the project that Loomfly follows, what is wrong with its last build and its part of the
   log. The page is only there when it is turned on in Settings. */
const Dev = {build: {}, busy: '', sdk: null, sure: false, mods: [], id: '', level: 'all', timer: 0, html: '', log: ''};
const devOn = () => !!(S.st?.settings.devTools || S.st?.trial); // a trial has to be ended somewhere
const paintDevNav = () => $('#navDev').classList.toggle('hidden', !devOn());

function devProblems(m) {
  const out = [], note = (text, btn = '', kind = 'warn') => out.push(`<li class="${kind}">${ic(kind === 'ok' ? 'checkCircle' : kind === 'wait' ? 'history' : 'alert')}<span>${esc(text)}</span>${btn}</li>`);
  const button = (act, label, name) => `<button class="btn btn-secondary btn-sm" data-act="${act}" data-name="${esc(name)}">${esc(label)}</button>`;
  const b = Dev.build[m.id];
  if (b && !b.ok) {
    for (const e of b.errors.slice(0, 4)) note(`${e.file ? t('dev.line', {file: e.file, line: e.line || 1}) + ': ' : ''}${e.text} (${e.code})`, '', 'err');
    if (b.errors.length > 4) note(t('dev.more', {count: b.errors.length - 4}), '', 'err');
    if (!b.errors.length) note(t('dev.buildFails'), button('devOutput', t('doctor.details'), m.id), 'err');
  }
  if (!m.dll) note(m.project && Dev.sdk === false ? t('newmod.noSDK') : t('dev.noBuild'), m.project && Dev.sdk === false ? button('devSDK', t('newmod.getSDK'), m.id) : '');
  else if (m.bad) note(t('dev.bad'));
  else if (m.waiting) note(t('dev.waiting'), '', 'wait');
  if (m.installed && !m.enabled) note(t('dev.off'), button('devOn', t('common.enable'), m.fullName));
  if (m.dll && !m.bad && !m.loads) note(t('dev.notLoads', {loader: gameInfo().loaderName, what: isHK() ? 'class … : Mod' : '[BepInPlugin]'}));
  for (const n of m.missing || []) {
    const have = n.mod && S.byName.get(n.mod.toLowerCase());
    note(t('dev.missing', {id: n.id}), have ? button('devGet', t('common.install'), have.fullName) : '');
  }
  if (m.lacks?.length) note(t('dev.lacks', {list: m.lacks.slice(0, 6).join(', ') + (m.lacks.length > 6 ? '…' : '')}).replace(/…[.。]/, '…'), button('devChanges', t('dev.changes'), m.id));
  if (m.clash) note(t('dev.clash', {name: modName(m.clash)}), button('devOff', t('common.disable'), m.clash));
  if (!out.length) note(t('dev.inGame'), '', 'ok');
  return out.join('');
}
function paintDev() {
  const m = Dev.mods.find(x => x.id === Dev.id) || Dev.mods[0];
  Dev.id = S.st.trial?.id || m?.id || '';
  $('#devTabs').classList.toggle('hidden', Dev.mods.length < 2);
  $('#devTabs .seg').innerHTML = Dev.mods.map(x => `<button data-devmod="${esc(x.id)}" class="${x.id === Dev.id ? 'on' : ''}">${esc(x.name || x.id)}</button>`).join('');
  $('#view-dev .page-head .actions').classList.toggle('hidden', !m); // the empty page has its own
  $('#devBar').classList.toggle('hidden', !m); $('#devView').classList.toggle('hidden', !m);
  const tr = S.st.trial;
  if (tr) { $('#view-dev .page-head .actions').classList.add('hidden'); $('#devTabs').classList.add('hidden'); }
  const html = tr ? `<div class="panel dev-card"><div class="dev-top"><div class="grow"><strong>${esc(tr.name)}</strong><p class="muted">${esc(t('trial.now', {name: tr.name}))}</p></div>
      <div class="dev-do"><button class="btn btn-secondary" data-act="trialEnd">${esc(t('trial.end'))}</button><button class="btn btn-primary" data-act="trialPlay">${ic('play')} ${esc(t('play'))}</button></div></div>
      ${tr.loose?.length ? `<ul class="dev-notes"><li class="warn">${ic('alert')}<span>${esc(t('trial.loose', {list: tr.loose.slice(0, 6).map(x => x.split('/').pop()).join(', ')}))}</span></li></ul>` : ''}</div>`
    : !m ? emptyState('fileCode', t('dev.startTitle'), t('dev.emptyBoth'), `<div class="dev-start"><button class="btn btn-primary" data-act="devNew">${ic('plus')} ${esc(t('newmod.button'))}</button><button class="btn btn-secondary" data-act="devLink">${ic('link')} ${esc(t('dev.link'))}</button></div>`)
    : `<div class="panel dev-card"><div class="dev-top"><div class="grow"><strong>${esc(m.name || m.id)}</strong> <span class="muted">${esc(m.version || '')}</span>
      <p class="muted small">${m.guid ? `<span class="mono-path">${esc(m.guid)}</span> · ` : ''}${m.dll ? esc(t('dev.built', {when: I18N.ago(m.built)})) : ''}</p>
      <p class="muted small mono-path dev-path" title="${esc(m.dll || m.path)}"><button class="dev-where" data-act="devFolder" data-name="${esc(m.id)}" title="${esc(t('dev.openFolder'))}" aria-label="${esc(t('dev.openFolder'))}">${ic('folder')}</button>${esc(m.dll || m.path)}</p></div>
      <div class="dev-do"><button class="btn btn-ghost" data-act="devUnlink" data-name="${esc(m.id)}">${esc(t('dev.unlink'))}</button><button class="btn btn-secondary" data-act="devPublish" data-name="${esc(m.id)}">${ic('upload')} ${esc(t('pub.button'))}</button>${m.project ? `<button class="btn btn-secondary" data-act="devBuild" data-name="${esc(m.id)}" ${Dev.busy ? 'disabled' : ''}>${ic('package')} ${esc(t(Dev.busy === m.id ? 'dev.building' : 'dev.build'))}</button>` : ''}<button class="btn btn-primary" data-act="${m.open ? 'devRestart' : 'devTry'}" data-name="${esc(m.id)}" ${Dev.busy ? 'disabled' : ''}>${ic(m.open ? 'refresh' : 'play')} ${esc(t(m.open ? 'dev.restart' : 'dev.tryIt'))}</button></div></div>
      <ul class="dev-notes">${devProblems(m)}</ul></div>`;
  if (html !== Dev.html) $('#devMod').innerHTML = Dev.html = html;
}
async function tryDev(id) {
  try { await api.post('/api/dev/sync', {name: id}); } catch (e) { toast(e.message, 'err', 6000); return; }
  if (!S.st.modsActive) { try { await act(() => api.post('/api/mods-active', {active: true})); } catch { return; } }
  await refreshState(); renderDev(); launch();
}
async function buildDev(id) { // true if it is ready to be tried
  if (Dev.busy) return false;
  if (isHK() && !S.st.modsActive) { try { await act(() => api.post('/api/mods-active', {active: true})); } catch { return false; } } // the Modding API is in the game's code only then
  Dev.busy = id; paintDev();
  let r = null;
  try { r = await api.post('/api/dev/build', {name: id}); } catch (e) { Dev.sdk = (await api.get('/api/dev/new').catch(() => ({}))).sdk; toast(e.message, 'err', 6000); }
  Dev.busy = '';
  if (r) { Dev.build[id] = r; Dev.sdk = true; }
  await refreshState(); await renderDev();
  if (r?.ok) toast(t(Dev.mods.find(m => m.id === id)?.open ? 'dev.built2Wait' : 'dev.built2'), 'ok'); else if (r) toast(t('dev.buildFails'), 'err');
  return !!r?.ok;
}
async function restartDev(id) {
  if (!Dev.sure && !await confirmBox(t('dev.restart'), t('dev.restartText'), t('dev.restart'))) return;
  Dev.sure = true; // once each time that Loomfly is opened: it is pressed many times
  Dev.busy = id; paintDev(); toast(t('dev.restarting'), '', 5000);
  try { await api.post('/api/dev/quit'); } catch (e) { Dev.busy = ''; toast(e.message, 'err', 6000); renderDev(); return; }
  Dev.busy = '';
  tryDev(id);
}
async function devChanges(id) {
  let list;
  try { list = await api.get('/api/dev/changes?id=' + encodeURIComponent(id)); } catch (e) { toast(e.message, 'err'); return; }
  if (!list.length) { toast(t('dev.changesNone'), 'ok'); return; }
  const says = c => t(c.kind === 'shape' ? 'dev.changesShape' : c.kind === 'name' ? 'dev.changesName' : 'dev.changesGone');
  const v = await modal({title: t('dev.changesTitle'), wide: true,
    body: `<p>${esc(t('dev.changesText'))}</p><div class="scroll-list dev-changes">${list.map(c => `<div class="dev-change"><strong>${esc(c.name)}</strong>${c.was ? `<code class="was">${esc(c.was)}</code>` : ''}<span class="muted">${esc(says(c))}</span>${(c.now || []).map(n => `<code>${esc(n)}</code>`).join('')}</div>`).join('')}</div>`,
    actions: [{label: t('help.copy'), value: 'copy'}, {label: t('common.close'), value: null, primary: true}]});
  if (v !== 'copy') return;
  const text = list.map(c => `${c.name}\n${c.was ? `  - ${c.was}\n` : ''}${(c.now || []).map(n => `  + ${n}`).join('\n') || '  ' + says(c)}`).join('\n\n');
  await navigator.clipboard.writeText(text).then(() => toast(t('profiles.codeCopied'), 'ok'), () => toast(t('logs.copyFailed'), 'err'));
}
async function paintDevLog() {
  const id = Dev.id, view = $('#devView');
  if (!id) { Dev.log = ''; return; }
  const r = await api.get('/api/dev/log?id=' + encodeURIComponent(id)).catch(() => null);
  if (!r || id !== Dev.id) return;
  const cls = l => ({Fatal: 'e', Error: 'e', Warning: 'w', Debug: 'dbg'})[l] || '';
  const keep = c => Dev.level === 'all' || c === 'e' || Dev.level === 'warn' && c === 'w';
  const html = r.lines.filter(l => keep(cls(l.level))).map(l => `<span class="${cls(l.level)}">${l.count > 1 ? `<b class="dev-times">×${l.count}</b> ` : ''}${esc(l.text)}</span>`).join('\n')
    || `<span class="empty-log">${esc(t(r.lines.length ? 'logs.empty' : 'dev.logEmpty'))}</span>`;
  $('#devOld').textContent = r.old && r.lines.length ? t('dev.logOld') : '';
  if (html === Dev.log) return;
  const atBottom = view.scrollTop + view.clientHeight >= view.scrollHeight - 30;
  view.innerHTML = Dev.log = html;
  if (atBottom) view.scrollTop = view.scrollHeight;
}
async function renderDev() {
  clearTimeout(Dev.timer);
  if (S.view !== 'dev') return;
  const game = S.st.activeGame, mods = await api.get('/api/dev').catch(() => null);
  if (S.view !== 'dev' || game !== S.st.activeGame) return;
  if (mods) { Dev.mods = mods; paintDev(); await paintDevLog(); }
  clearTimeout(Dev.timer);
  Dev.timer = setTimeout(renderDev, 2000);
}
async function linkDev() {
  let {path, browse} = await api.post('/api/dev/pick').catch(() => ({}));
  if (browse) path = await browseFolder(S.st.activeGame, true);
  if (!path) return;
  const had = new Set(Dev.mods.map(m => m.id));
  try { await act(() => api.post('/api/dev/link', {path})); } catch { return; }
  Dev.mods = await api.get('/api/dev').catch(() => Dev.mods);
  Dev.id = Dev.mods.find(m => !had.has(m.id))?.id || Dev.id;
  toast(t('dev.linked', {name: Dev.mods.find(m => m.id === Dev.id)?.name || ''}));
  renderDev();
}
Object.assign(featureActs, {
  trialPlay: () => launch(),
  trialEnd: async () => { try { await act(() => api.post('/api/dev/trial', {on: false}), t('trial.ended')); } catch { return; } await refreshState(); renderDev(); },
  devLink: linkDev,
  devTry: el => tryDev(el.dataset.name),
  devFolder: el => api.post('/api/open', {what: 'project', name: el.dataset.name}).catch(e => toast(e.message, 'err')),
  devBuild: el => buildDev(el.dataset.name),
  devRestart: el => restartDev(el.dataset.name),
  devSDK: () => api.post('/api/open', {what: 'url', url: 'https://dotnet.microsoft.com/download'}).catch(() => {}),
  devOutput: el => modal({title: t('dev.buildFails'), wide: true, body: `<pre class="pub-xml">${esc(Dev.build[el.dataset.name]?.output || '')}</pre>`}),
  devChanges: el => devChanges(el.dataset.name),
  devUnlink: async el => {
    if (!await confirmBox(t('dev.unlink'), t('dev.unlinkText'), t('dev.unlink'), true)) return;
    try { await act(() => api.post('/api/dev/unlink', {name: el.dataset.name})); } catch { return; }
    renderDev();
  },
  devOn: async el => { await act(() => api.post('/api/enable', {name: el.dataset.name, enabled: true})).catch(() => {}); renderDev(); },
  devOff: async el => { await act(() => api.post('/api/enable', {name: el.dataset.name, enabled: false})).catch(() => {}); renderDev(); },
  devGet: async el => { await act(() => api.post('/api/install', {name: el.dataset.name})).catch(() => {}); renderDev(); },
});
document.addEventListener('click', e => {
  const b = e.target.closest('[data-devmod],[data-devlevel]'); if (!b) return;
  if (b.dataset.devmod) { Dev.id = b.dataset.devmod; Dev.log = ''; paintDev(); paintDevLog(); return; }
  Dev.level = b.dataset.devlevel; $$('[data-devlevel]').forEach(x => x.classList.toggle('on', x === b)); paintDevLog();
});
$('#devCopy').onclick = async () => { try { await navigator.clipboard.writeText($('#devView').innerText); toast(t('logs.copied')); } catch { toast(t('logs.copyFailed'), 'err'); } };
$('#setDev').onchange = async e => { await saveSetting({devTools: e.target.checked}); paintDevNav(); };
