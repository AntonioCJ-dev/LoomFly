'use strict';
/* For those who make mods: the project that Loomfly follows, what is wrong with its last build and its part of the
   log. The page is only there when it is turned on in Settings. */
const Dev = {mods: [], id: '', level: 'all', timer: 0, html: '', log: ''};
const devOn = () => !!S.st?.settings.devTools;
const paintDevNav = () => $('#navDev').classList.toggle('hidden', !devOn());

function devProblems(m) {
  const out = [], note = (text, btn = '', kind = 'warn') => out.push(`<li class="${kind}">${ic(kind === 'ok' ? 'checkCircle' : kind === 'wait' ? 'history' : 'alert')}<span>${esc(text)}</span>${btn}</li>`);
  const button = (act, label, name) => `<button class="btn btn-secondary btn-sm" data-act="${act}" data-name="${esc(name)}">${esc(label)}</button>`;
  if (!m.dll) note(t('dev.noBuild'));
  else if (m.bad) note(t('dev.bad'));
  else if (m.waiting) note(t('dev.waiting'), '', 'wait');
  if (m.installed && !m.enabled) note(t('dev.off'), button('devOn', t('common.enable'), m.fullName));
  if (m.dll && !m.bad && !m.loads) note(t('dev.notLoads', {loader: gameInfo().loaderName, what: isHK() ? 'class … : Mod' : '[BepInPlugin]'}));
  for (const n of m.missing || []) {
    const have = n.mod && S.byName.get(n.mod.toLowerCase());
    note(t('dev.missing', {id: n.id}), have ? button('devGet', t('common.install'), have.fullName) : '');
  }
  if (m.lacks?.length) note(t('dev.lacks', {list: m.lacks.slice(0, 6).join(', ') + (m.lacks.length > 6 ? '…' : '')}).replace(/…[.。]/, '…'));
  if (m.clash) note(t('dev.clash', {name: modName(m.clash)}), button('devOff', t('common.disable'), m.clash));
  if (!out.length) note(t('dev.inGame'), '', 'ok');
  return out.join('');
}
function paintDev() {
  const m = Dev.mods.find(x => x.id === Dev.id) || Dev.mods[0];
  Dev.id = m?.id || '';
  $('#devTabs').classList.toggle('hidden', Dev.mods.length < 2);
  $('#devTabs .seg').innerHTML = Dev.mods.map(x => `<button data-devmod="${esc(x.id)}" class="${x.id === Dev.id ? 'on' : ''}">${esc(x.name || x.id)}</button>`).join('');
  $('#view-dev .page-head .btn').classList.toggle('hidden', !m); // the empty page has its own
  $('#devBar').classList.toggle('hidden', !m); $('#devView').classList.toggle('hidden', !m);
  const html = !m ? emptyState('fileCode', t('dev.emptyTitle'), t('dev.emptyText'), `<button class="btn btn-primary" data-act="devLink">${ic('link')} ${esc(t('dev.link'))}</button>`)
    : `<div class="panel dev-card"><div class="dev-top"><div class="grow"><strong>${esc(m.name || m.id)}</strong> <span class="muted">${esc(m.version || '')}</span>
      <p class="muted small">${m.guid ? `<span class="mono-path">${esc(m.guid)}</span> · ` : ''}${m.dll ? esc(t('dev.built', {when: I18N.ago(m.built)})) : ''}</p>
      <p class="muted small mono-path dev-path" title="${esc(m.dll || m.path)}">${esc(m.dll || m.path)}</p></div>
      <div class="dev-do"><button class="btn btn-ghost" data-act="devUnlink" data-name="${esc(m.id)}">${esc(t('dev.unlink'))}</button><button class="btn btn-primary" data-act="devTry" data-name="${esc(m.id)}">${ic('play')} ${esc(t('dev.tryIt'))}</button></div></div>
      <ul class="dev-notes">${devProblems(m)}</ul></div>`;
  if (html !== Dev.html) $('#devMod').innerHTML = Dev.html = html;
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
  devLink: linkDev,
  devTry: async el => {
    try { await api.post('/api/dev/sync', {name: el.dataset.name}); } catch (e) { toast(e.message, 'err', 6000); return; }
    if (!S.st.modsActive) { try { await act(() => api.post('/api/mods-active', {active: true})); } catch { return; } }
    await refreshState(); renderDev(); launch();
  },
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
