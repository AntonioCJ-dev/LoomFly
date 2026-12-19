'use strict';
/* Custom dropdowns. Native <select> popups on Windows can't be styled, so each <select>
   is kept (hidden) as the source of truth and a styled button + popover is drawn on top.
   Existing code keeps reading/writing select.value and listening to "change". */
const CSelect = (() => {
  const CHEVRON = '<svg class="ic cs-chev" viewBox="0 0 24 24" aria-hidden="true"><path d="m6 9 6 6 6-6"/></svg>';
  const CHECK = '<svg class="ic cs-check" viewBox="0 0 24 24" aria-hidden="true"><path d="M20 6 9 17l-5-5"/></svg>';
  const escH = s => String(s ?? '').replace(/[&<>"']/g, c => ({'&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'}[c]));
  let pop = null, openFor = null, active = -1, typed = '', typedAt = 0, uid = 0;

  function ensurePop() {
    if (pop) return pop;
    pop = document.createElement('div');
    pop.className = 'cs-pop';
    pop.id = 'cs-pop';
    pop.setAttribute('role', 'listbox');
    pop.hidden = true;
    document.body.append(pop);
    pop.addEventListener('mousedown', e => e.preventDefault()); // keep focus on the button
    pop.addEventListener('click', e => {
      const o = e.target.closest('.cs-opt');
      if (o && !o.classList.contains('disabled')) choose(+o.dataset.i);
    });
    pop.addEventListener('mousemove', e => {
      const o = e.target.closest('.cs-opt');
      if (o && +o.dataset.i !== active) setActive(+o.dataset.i, false);
    });
    return pop;
  }
  const textOf = sel => sel.options[sel.selectedIndex]?.textContent ?? '';

  function sync(sel) {
    const b = sel._cs;
    if (!b) return;
    b.querySelector('.cs-label').textContent = textOf(sel);
    b.disabled = sel.disabled;
    const aria = sel.getAttribute('aria-label');
    if (aria) b.setAttribute('aria-label', aria);
    if (openFor === sel) render();
  }

  function enhance(sel) {
    if (sel._cs) return;
    const b = document.createElement('button');
    b.type = 'button';
    b.className = 'cs-btn';
    b.id = sel.id ? sel.id + '-cs' : 'cs-' + (++uid);
    b.setAttribute('aria-haspopup', 'listbox');
    b.setAttribute('aria-expanded', 'false');
    b.innerHTML = `<span class="cs-label"></span>${CHEVRON}`;
    sel.after(b);
    sel.classList.add('cs-native');
    sel.tabIndex = -1;
    sel.setAttribute('aria-hidden', 'true');
    sel._cs = b;
    // a <label for=…> pointing at the select should focus the button instead
    if (sel.id) document.querySelectorAll(`label[for="${CSS.escape(sel.id)}"]`).forEach(l => { l.htmlFor = b.id; });
    b.addEventListener('click', () => (openFor === sel ? close() : open(sel)));
    b.addEventListener('keydown', e => onKey(e, sel));
    new MutationObserver(() => sync(sel)).observe(sel, {childList: true, subtree: true, attributes: true, characterData: true});
    sync(sel);
  }

  function render() {
    const sel = openFor;
    pop.innerHTML = [...sel.options].map((o, i) => {
      const on = i === sel.selectedIndex;
      return `<div class="cs-opt${on ? ' sel' : ''}${o.disabled ? ' disabled' : ''}" role="option" id="cs-opt-${i}" aria-selected="${on}" data-i="${i}"><span class="cs-text">${escH(o.textContent)}</span>${on ? CHECK : ''}</div>`;
    }).join('');
    setActive(active, false);
  }

  function position() {
    const r = openFor._cs.getBoundingClientRect();
    pop.style.minWidth = Math.round(r.width) + 'px';
    pop.style.maxWidth = Math.max(r.width, Math.min(380, innerWidth - 16)) + 'px';
    pop.style.maxHeight = 'none';
    const natural = Math.min(pop.scrollHeight, 340);
    const below = innerHeight - r.bottom - 10, above = r.top - 10;
    const up = below < natural && above > below;
    pop.style.maxHeight = Math.max(96, Math.min(340, up ? above : below)) + 'px';
    const left = Math.max(8, Math.min(r.left, innerWidth - pop.offsetWidth - 8));
    pop.style.left = left + 'px';
    if (up) { pop.style.top = ''; pop.style.bottom = (innerHeight - r.top + 6) + 'px'; }
    else { pop.style.bottom = ''; pop.style.top = (r.bottom + 6) + 'px'; }
    pop.dataset.dir = up ? 'up' : 'down';
  }

  function open(sel) {
    ensurePop();
    close();
    openFor = sel;
    active = sel.selectedIndex;
    render();
    pop.hidden = false;
    position();
    pop.classList.remove('in'); void pop.offsetWidth; pop.classList.add('in');
    sel._cs.classList.add('open');
    sel._cs.setAttribute('aria-expanded', 'true');
    sel._cs.setAttribute('aria-controls', 'cs-pop');
    pop.querySelector('.cs-opt.sel')?.scrollIntoView({block: 'nearest'});
  }
  function close() {
    if (!openFor) return;
    openFor._cs.classList.remove('open');
    openFor._cs.setAttribute('aria-expanded', 'false');
    openFor._cs.removeAttribute('aria-activedescendant');
    openFor = null;
    pop.hidden = true;
  }
  function choose(i) {
    const sel = openFor;
    if (!sel) return;
    close();
    sel._cs.focus({preventScroll: true});
    if (sel.selectedIndex !== i) {
      sel.selectedIndex = i;
      sel.dispatchEvent(new Event('input', {bubbles: true}));
      sel.dispatchEvent(new Event('change', {bubbles: true}));
    }
  }
  function setActive(i, scroll = true) {
    active = i;
    pop.querySelectorAll('.cs-opt').forEach(o => o.classList.toggle('active', +o.dataset.i === i));
    if (openFor && i >= 0) openFor._cs.setAttribute('aria-activedescendant', 'cs-opt-' + i);
    if (scroll) pop.querySelector('.cs-opt.active')?.scrollIntoView({block: 'nearest'});
  }
  function move(sel, from, dir) {
    const n = sel.options.length;
    for (let i = from + dir; i >= 0 && i < n; i += dir) if (!sel.options[i].disabled) return i;
    return from;
  }
  function onKey(e, sel) {
    if (!openFor) {
      if (['ArrowDown', 'ArrowUp', 'Enter', ' '].includes(e.key)) { e.preventDefault(); open(sel); }
      return;
    }
    switch (e.key) {
      case 'Escape': e.preventDefault(); e.stopPropagation(); close(); return;
      case 'ArrowDown': e.preventDefault(); setActive(move(sel, active, 1)); return;
      case 'ArrowUp': e.preventDefault(); setActive(move(sel, active, -1)); return;
      case 'Home': e.preventDefault(); setActive(move(sel, -1, 1)); return;
      case 'End': e.preventDefault(); setActive(move(sel, sel.options.length, -1)); return;
      case 'Enter': case ' ': e.preventDefault(); if (active >= 0) choose(active); return;
      case 'Tab': close(); return;
    }
    if (e.key.length === 1) {
      const now = Date.now();
      typed = (now - typedAt < 700 ? typed : '') + e.key.toLowerCase();
      typedAt = now;
      const i = [...sel.options].findIndex(o => o.textContent.toLowerCase().startsWith(typed));
      if (i >= 0) setActive(i);
    }
  }

  // Keep the button label right when code assigns select.value / selectedIndex.
  for (const prop of ['value', 'selectedIndex']) {
    const d = Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype, prop);
    Object.defineProperty(HTMLSelectElement.prototype, prop, {
      configurable: true, enumerable: d.enumerable,
      get() { return d.get.call(this); },
      set(v) { d.set.call(this, v); if (this._cs) sync(this); },
    });
  }
  document.addEventListener('mousedown', e => {
    if (openFor && !e.target.closest('.cs-pop') && e.target.closest('.cs-btn') !== openFor._cs) close();
  }, true);
  addEventListener('resize', () => close());
  addEventListener('blur', () => close());
  document.addEventListener('scroll', e => { if (openFor && !pop.contains(e.target)) close(); }, true);

  const enhanceAll = (root = document) => root.querySelectorAll('select:not(.cs-native)').forEach(enhance);
  // New selects rendered later (config editor, modals…) are picked up automatically.
  function watch(root) {
    new MutationObserver(muts => {
      for (const m of muts) for (const n of m.addedNodes) {
        if (n.nodeType !== 1) continue;
        if (n.tagName === 'SELECT') enhance(n);
        else if (n.querySelector?.('select')) enhanceAll(n);
      }
    }).observe(root, {childList: true, subtree: true});
  }
  return {enhance, enhanceAll, watch, close};
})();
