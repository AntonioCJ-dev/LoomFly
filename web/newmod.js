'use strict';
/* A new mod from a template (newmod.go): what to start from, a name and where. Then it is built and ready to be tried. */
const NewMod = {info: null, form: {kind: 'blank'}};
const KIND_ICON = {blank: 'fileCode', patch: 'sliders', key: 'keyboard', text: 'fileText', enemy: 'heart'};
const KIND_TEXT = {blank: ['newmod.blank', 'newmod.blankText'], patch: ['newmod.patch', 'newmod.patchText'], key: ['newmod.key', 'newmod.keyText'], text: ['newmod.text', 'newmod.textText'], enemy: ['newmod.enemy', 'newmod.enemyText']};
const newModKeep = () => $$('#modalCard [data-nm]').forEach(e => { NewMod.form[e.dataset.nm] = e.value; });

async function openNewMod() {
  try { NewMod.info = await api.get('/api/dev/new'); } catch (e) { toast(e.message, 'err'); return; }
  NewMod.form = {kind: NewMod.form.kind, author: NewMod.form.author || '', folder: NewMod.form.folder || NewMod.info.folder, name: '', text: ''};
  newModForm();
}
function newModForm() {
  const f = NewMod.form, field = (k, label, hint = '') => `<label class="pub-f"><span>${esc(label)}</span><input data-nm="${k}" value="${esc(f[k] || '')}" autocomplete="off" spellcheck="false">${hint ? `<small>${esc(hint)}</small>` : ''}</label>`;
  const kinds = NewMod.info.kinds.map(k => `<button type="button" class="nm-kind" role="radio" data-nmkind="${k}" aria-checked="${k === f.kind}">${ic(KIND_ICON[k])}<strong>${esc(t(KIND_TEXT[k][0]))}</strong><small>${esc(t(KIND_TEXT[k][1]))}</small></button>`).join('');
  modal({title: t('newmod.title', {game: gameInfo().name}), wide: true, body: `<div class="pub-form">
    <div class="pub-f"><span>${esc(t('newmod.start'))}</span><div class="nm-kinds" role="radiogroup" aria-label="${esc(t('newmod.start'))}">${kinds}</div></div>
    <div class="pub-two">${field('name', t('newmod.name'))}${field('author', t('newmod.author'))}</div>
    ${field('text', t('newmod.about'))}
    <div class="pub-f"><span id="nmWhere">${esc(t('newmod.folder'))}</span><div class="nm-where"><input data-nm="folder" value="${esc(f.folder)}" aria-labelledby="nmWhere" autocomplete="off" spellcheck="false"><button type="button" class="btn btn-secondary btn-sm" data-nmgo="folder">${ic('folder')} ${esc(t('newmod.choose'))}</button></div><small>${esc(t('newmod.folderHint'))}</small></div>
    ${NewMod.info.sdk ? '' : `<ul class="dev-notes"><li class="warn">${ic('alert')}<span>${esc(t('newmod.noSDK'))}</span><button type="button" class="btn btn-secondary btn-sm" data-nmgo="sdk">${esc(t('newmod.getSDK'))}</button></li></ul>`}</div>
    <div class="modal-actions"><button type="button" class="btn btn-secondary" data-pubclose>${esc(t('common.cancel'))}</button><button type="button" class="btn btn-primary" data-nmgo="create">${esc(t('newmod.create'))}</button></div>`});
  $('#modalCard [data-nm=name]').focus();
}
const newModGo = {
  folder: async () => {
    newModKeep();
    const p = await browseFolder(S.st.activeGame, 'dir', NewMod.form.folder.replace(/[\\/][^\\/]*$/, ''));
    if (p) { NewMod.form.folder = p; const e = $('#modalCard [data-nm=folder]'); if (e) e.value = p; }
  },
  sdk: () => featureActs.devSDK(),
  create: async b => {
    newModKeep(); b.disabled = true;
    let r; try { r = await api.post('/api/dev/new', NewMod.form); } catch (e) { b.disabled = false; toast(e.message, 'err', 6000); $('#modalCard [data-nm=name]')?.focus(); return; }
    S.closeModal(null);
    const id = r.path.split(/[\\/]/).pop().replace(/\.csproj$/, '');
    Dev.id = id; Dev.sdk = NewMod.info.sdk; delete Dev.build[id];
    await renderDev();
    if (NewMod.info.sdk && await buildDev(id)) toast(t('newmod.made', {name: NewMod.form.name.trim()}), 'ok', 6000);
  },
};
featureActs.devNew = openNewMod;
document.addEventListener('click', e => {
  const k = e.target.closest('[data-nmkind]'), g = e.target.closest('[data-nmgo]');
  if (k) { NewMod.form.kind = k.dataset.nmkind; $$('[data-nmkind]').forEach(x => x.setAttribute('aria-checked', String(x === k))); }
  if (g) newModGo[g.dataset.nmgo](g);
});
document.addEventListener('keydown', e => {
  if (!e.target.matches?.('.nm-kind') || !/^Arrow/.test(e.key)) return;
  const l = $$('.nm-kind'), i = l.indexOf(e.target) + (/Right|Down/.test(e.key) ? 1 : -1), n = l[(i + l.length) % l.length];
  e.preventDefault(); n.focus(); n.click();
});
