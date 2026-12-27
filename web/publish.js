'use strict';
/* Getting a mod ready to be published (publish.go): a form that is mostly filled in already, what is wrong with it
   as it is written, and then the zip with the steps that are left to the author. */
const Pub = {id: '', draft: null, seq: 0};
const pubForm = () => {
  const p = {...Pub.draft.info};
  $$('#modalCard [data-pub]').forEach(e => { p[e.dataset.pub] = e.value; });
  return p;
};
function pubChecks() {
  const c = Pub.draft.checks, bad = c.some(x => x.level === 'err');
  $('#pubChecks').innerHTML = c.length ? c.map(x => `<li class="${x.level}">${ic('alert')}<span>${esc(x.text)}</span>${x.dep ? `<button type="button" class="btn btn-secondary btn-sm" data-pubskip="${esc(x.dep)}">${esc(t('pub.skip'))}</button>` : ''}</li>`).join('')
    : `<li class="ok">${ic('checkCircle')}<span>${esc(t('pub.good'))}</span></li>`;
  $('#pubDeps').innerHTML = Pub.draft.deps.map(d => `<span class="pub-dep">${esc(d)}<button type="button" data-pubskip="${esc(isHK() ? d : d.slice(0, d.lastIndexOf('-')))}" aria-label="${esc(t('pub.skip'))}" title="${esc(t('pub.skip'))}">${ic('x')}</button></span>`).join('') || `<span class="muted small">${esc(t('pub.depsNone'))}</span>`;
  const im = $('#pubIcon'); if (im) im.innerHTML = Pub.draft.iconData ? `<img src="${Pub.draft.iconData}" alt="">` : ic('image');
  const v = $('#pubLatest'); if (v) v.textContent = Pub.draft.latest ? t('pub.latest', {version: Pub.draft.latest}) : '';
  const go = $('#pubMake'); go.setAttribute('aria-disabled', String(bad)); go.classList.toggle('is-off', bad);
}
async function pubSend(p = pubForm()) {
  const n = ++Pub.seq;
  try { const d = await api.post('/api/dev/pub', {name: Pub.id, pub: p}); if (n === Pub.seq && $('#pubChecks')) { Pub.draft = {...d, info: {...d.info, ...p}}; pubChecks(); } }
  catch (e) { toast(e.message, 'err'); }
}
const pubLater = debounce(() => $('#pubChecks') && pubSend(), 350);
const pubField = (k, label, extra = '', hint = '') => `<label class="pub-f"><span>${esc(label)}${extra}</span><input data-pub="${k}" value="${esc(Pub.draft.info[k] || '')}" spellcheck="${k === 'description'}" autocomplete="off">${hint ? `<small>${esc(hint)}</small>` : ''}</label>`;

async function openPublish(id) {
  Pub.id = id;
  try { Pub.draft = await api.post('/api/dev/pub', {name: id}); } catch (e) { toast(e.message, 'err', 6000); return; }
  pubFormModal();
}
function pubFormModal() {
  const hk = isHK(), p = Pub.draft.info;
  const tags = hk ? `<div class="pub-f"><span>${esc(t('pub.tags'))}</span><div class="arg-chips">${['Accessibility', 'Boss', 'Charm', 'Cosmetic', 'Expansion', 'Gameplay', 'Joke', 'Library', 'LLM-Assisted', 'Optimization', 'Utility'].map(x => `<button type="button" class="chip" data-pubtag="${x}" aria-pressed="${(p.tags || []).includes(x)}">${esc(catName(x))}</button>`).join('')}</div></div>` : '';
  const body = `<div class="pub-form">
    <div class="pub-two">${pubField('author', t(hk ? 'pub.authors' : 'pub.team'), '', t(hk ? 'pub.authorsHint' : 'pub.teamHint'))}${pubField('name', t('pub.name'), '', t('pub.nameHint'))}</div>
    <div class="pub-two">${pubField('version', t('pub.version'), ' <em id="pubLatest" class="muted"></em>')}${pubField('website', t(hk ? 'pub.repo' : 'pub.web'))}</div>
    ${pubField('description', t('pub.text'))}
    ${hk ? pubField('link', t('pub.link')) + tags : `<div class="pub-f pub-icon"><span>${esc(t('pub.icon'))}</span><button type="button" id="pubIcon" title="${esc(t('common.change'))}" aria-label="${esc(t('pub.icon'))}"></button></div>`}
    <div class="pub-f"><span>${esc(t('pub.deps'))}</span><div id="pubDeps"></div></div>
    <ul class="dev-notes" id="pubChecks" aria-live="polite"></ul></div>
    <div class="modal-actions"><button type="button" class="btn btn-secondary" data-pubclose>${esc(t('common.close'))}</button><button type="button" class="btn btn-primary" id="pubMake">${esc(t('pub.make'))}</button></div>`;
  modal({title: t('pub.title'), body, wide: true});
  pubChecks();
}
async function pubMake() {
  if (Pub.draft.checks.some(x => x.level === 'err')) { $('#pubChecks .err')?.scrollIntoView({block: 'nearest'}); return; }
  let r; try { r = await api.post('/api/dev/pub/zip', {name: Pub.id, pub: pubForm()}); } catch (e) { toast(e.message, 'err', 6000); pubSend(); return; }
  Pub.made = r;
  const p = pubForm(), file = r.path.split(/[\\/]/).pop(), step = (html, btns) => `<li><div>${html}</div><div class="pub-btns">${btns}</div></li>`;
  const b = (k, label, icon, main) => `<button type="button" class="btn ${main ? 'btn-primary' : 'btn-secondary'} btn-sm" data-pubgo="${k}">${ic(icon)} ${esc(label)}</button>`;
  const tryStep = step(esc(t('trial.why')), b('trial', t('trial.button'), 'play'));
  const steps = isHK()
    ? tryStep + step(`${esc(t('pub.hkUpload'))}<br><code class="pub-link">${esc(p.link)}</code><p id="pubLinkSay" class="small" aria-live="polite"></p>`, b('zip', t('pub.seeZip'), 'folder') + b('check', t('pub.check'), 'check'))
      + step(`${esc(Pub.draft.known ? t('pub.hkUpdate', {name: p.name}) : t('pub.hkNew'))}<pre class="pub-xml">${esc(r.xml)}</pre>`, b('copy', t('common.copy'), 'copy') + b('links', t('pub.openLinks'), 'external', true))
    : tryStep + step(esc(t('pub.tsStep', {team: p.author})), b('zip', t('pub.seeZip'), 'folder') + b('ts', t('pub.openTs'), 'external', true));
  modal({title: t('pub.made'), body: `<p class="mono-path">${esc(file)}</p><ol class="pub-steps">${steps}</ol><div class="modal-actions"><button type="button" class="btn btn-ghost" data-pubback>${esc(t('pub.back'))}</button><button type="button" class="btn btn-secondary" data-pubclose>${esc(t('common.done'))}</button></div>`, wide: true});
}
const pubGo = {
  trial: async () => {
    const deps = Pub.draft.deps; S.closeModal(null);
    try { await act(() => api.post('/api/dev/trial', {on: true, name: Pub.id, names: deps})); } catch { return; }
    if (!S.st.modsActive) await api.post('/api/mods-active', {active: true}).catch(() => {});
    await refreshState(); renderDev(); launch();
  },
  zip: () => api.post('/api/open', {what: 'publish'}).catch(e => toast(e.message, 'err')),
  ts: () => api.post('/api/open', {what: 'url', url: 'https://thunderstore.io/package/create/'}).catch(() => {}),
  links: () => api.post('/api/open', {what: 'url', url: 'https://github.com/hk-modding/modlinks/edit/main/ModLinks.xml'}).catch(() => {}),
  copy: async () => { try { await navigator.clipboard.writeText(Pub.made.xml); toast(t('pub.copied')); } catch { toast(t('logs.copyFailed'), 'err'); } },
  check: async b => {
    const say = $('#pubLinkSay'); b.disabled = true; say.className = 'small muted'; say.textContent = t('ops.working');
    try { await api.post('/api/dev/pub/link', {url: Pub.draft.info.link, code: Pub.made.sha256}); say.className = 'small good'; say.textContent = t('pub.checked'); }
    catch (e) { say.className = 'small bad'; say.textContent = e.message; }
    b.disabled = false;
  },
};
$('#modalCard').addEventListener('input', e => { if (e.target.matches('[data-pub]')) { Pub.draft.info[e.target.dataset.pub] = e.target.value; pubLater(); } });
$('#modalCard').addEventListener('click', async e => {
  const b = e.target.closest('[data-pubclose],[data-pubback],[data-pubskip],[data-pubtag],[data-pubgo],#pubMake,#pubIcon'); if (!b) return;
  if ('pubclose' in b.dataset) return S.closeModal(null);
  if ('pubback' in b.dataset) return pubFormModal();
  if (b.id === 'pubMake') return pubMake();
  if (b.dataset.pubgo) return pubGo[b.dataset.pubgo](b);
  const p = Pub.draft.info;
  if (b.dataset.pubskip) p.skip = [...(p.skip || []), b.dataset.pubskip];
  if (b.dataset.pubtag) { const on = b.getAttribute('aria-pressed') !== 'true'; b.setAttribute('aria-pressed', String(on)); p.tags = [...(p.tags || []).filter(x => x !== b.dataset.pubtag), ...(on ? [b.dataset.pubtag] : [])]; }
  if (b.id === 'pubIcon') {
    let r = await api.post('/api/dev/pick', {what: 'icon'}).catch(() => ({})), path = r.path;
    if (r.browse) { path = await browseFolder(S.st.activeGame, 'icon'); if (path) p.icon = path; return void pubSend(p).then(() => $('#pubChecks') || pubFormModal()); }
    if (!path) return;
    p.icon = path;
  }
  pubSend(p);
});
featureActs.devPublish = el => openPublish(el.dataset.name);
