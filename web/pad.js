'use strict';
/* Loomfly with a controller. The browser gives its buttons; on Linux Loomfly also reads them itself, because a
   browser inside a Flatpak may not see it. Directions move a ring from one control to the next one that way. */
const Pad = (() => {
  const TEXT = 'input:not([type=checkbox]):not([type=radio]):not([type=range]):not([type=file]),textarea';
  const CAN = 'button,a[href],input,textarea,[data-open]:not([data-open=""]),[role=link][data-url],[tabindex]:not([tabindex="-1"])';
  const DIRS = ['up', 'down', 'left', 'right'];
  const ORDER = ['explore', 'installed', 'updates', 'profiles', 'config', 'dev', 'logs', 'themes', 'settings'];
  let on = false, cur = null, curKey = '', curRect = null, scopeWas = null, held = {}, armed = false, server = {}, source = null, raf = 0, seen = '';
  const back = [];             // where the ring was, for when a dialog closes
  const deck = () => S.st?.deck || {};
  const ring = document.createElement('div'); ring.id = 'padRing'; ring.setAttribute('aria-hidden', 'true');
  const bar = document.createElement('div'); bar.id = 'padBar'; bar.setAttribute('aria-hidden', 'true');
  document.body.append(ring, bar);

  /* ---- where the ring can go */
  const shown = e => !!e && !e.hidden && e.isConnected && !e.classList.contains('hidden');
  function scope() {
    if (shown($('.fp-overlay'))) return $('.fp-overlay');
    if (shown($('#modal'))) return $('#modalCard');
    const menu = $('.menu.open'); if (menu) return menu;
    if ($('#detail').classList.contains('open')) return $('#detail');
    return $('#app');
  }
  const region = e => e.closest('.sidebar') || e.closest('main') || null;
  function usable(e) {
    if (e.disabled || e.classList.contains('cs-native') || e.type === 'file' || e.type === 'hidden' || e.closest('[aria-hidden=true]:not(#detail)')) return false;
    if (e.id === 'hkSortInfo') return false;
    const r = e.getBoundingClientRect();
    if (r.width < 4 || r.height < 4) return false;
    return e.checkVisibility ? e.checkVisibility({visibilityProperty: true}) : getComputedStyle(e).visibility !== 'hidden';
  }
  const all = (sc = scope()) => $$(CAN, sc).filter(usable);
  const keyOf = e => !e ? '' : e.id ? '#' + e.id : [e.tagName, e.dataset.act, e.dataset.name, e.dataset.open, e.dataset.view, e.dataset.path, e.dataset.style, e.dataset.tab, e.dataset.url].map(x => x || '').join('|');

  function pick(from, dir) {
    const c = from.getBoundingClientRect(), side = region(from), flat = scope().id !== 'app', horizontal = dir === 'left' || dir === 'right';
    const inner = from.parentElement?.closest('[data-open]:not([data-open=""])');
    let best = null, low = Infinity;
    for (const e of all()) {
      if (e === from) continue;
      const r = e.getBoundingClientRect(), holds = from.contains(e), held = e.contains(from);
      if (held) continue;
      if (holds) {                       // the buttons of a card: to the right, the first one
        if (dir === 'right' && r.left - c.left < low - 1e6) { low = r.left - c.left - 1e6; best = e; }
        continue;
      }
      if (!flat && region(e) !== side && !horizontal) continue;
      let gap, off;
      if (horizontal) {
        gap = dir === 'right' ? r.left - c.right : c.left - r.right;
        off = Math.max(0, r.top - c.bottom, c.top - r.bottom);
        if (gap < -6 || dir === 'right' && r.left <= c.left || dir === 'left' && r.right >= c.right) continue;
        off += Math.abs((r.top + r.bottom) / 2 - (c.top + c.bottom) / 2) * .15;
        if (off > 60 && region(e) === side && !flat) off *= 3;
      } else {
        gap = dir === 'down' ? r.top - c.bottom : c.top - r.bottom;
        if (gap < -6 || dir === 'down' && r.top <= c.top || dir === 'up' && r.bottom >= c.bottom) continue;
        off = Math.max(0, r.left - c.right, c.left - r.right) * 2 + Math.abs(r.left - c.left) * .08;
        const card = e.parentElement?.closest('[data-open]:not([data-open=""])');
        if (card && !inner && card !== from) gap += 400;   // from a card, to the next card and not to its buttons
        if (inner && e.matches('[data-open]')) gap += 60;  // and from a button, to the same one of the next card
      }
      const cost = Math.max(0, gap) + off * 2 + (region(e) !== side && !flat ? 40 : 0);
      if (cost < low) { low = cost; best = e; }
    }
    if (!best && dir === 'left' && inner) return inner;
    if (inner && dir === 'left' && best && !inner.contains(best)) return inner; // first out of the card's buttons
    return best;
  }

  function move(dir) {
    const sel = document.activeElement?.closest?.('.cs-btn.open');
    if (sel) { if (dir === 'up' || dir === 'down') key(sel, dir === 'up' ? 'ArrowUp' : 'ArrowDown'); return; }
    if (!valid()) { first(); return; }
    if (cur.type === 'range' && (dir === 'left' || dir === 'right')) {
      dir === 'left' ? cur.stepDown() : cur.stepUp();
      cur.dispatchEvent(new Event('input', {bubbles: true})); cur.dispatchEvent(new Event('change', {bubbles: true})); return;
    }
    let to = pick(cur, dir);
    if (to && region(to) !== region(cur) && scope().id === 'app') // into the menu: where it is now. Out of it: the page
      to = to.closest('.sidebar') ? $('.nav [data-view].on') || to : (mainFirst() || to);
    if (to) focus(to); else if (dir === 'up' || dir === 'down') scroller(cur).scrollBy({top: dir === 'up' ? -160 : 160, behavior: 'smooth'});
  }
  const mainFirst = () => { const m = $('#main').getBoundingClientRect(); return all().filter(e => e.closest('main')).find(e => e.getBoundingClientRect().top >= m.top - 4); };
  const valid = () => cur && cur.isConnected && scope().contains(cur) && usable(cur);

  function focus(e, quiet) {
    if (!e) return;
    cur = e; curKey = keyOf(e);
    if (!e.matches('button,a[href],input,textarea,[tabindex]')) e.tabIndex = -1;
    if (document.activeElement !== e) { if (e.matches(TEXT)) document.activeElement?.blur?.(); else e.focus({preventScroll: true}); }
    if (!quiet) reveal(e);
    draw(); hints();
  }
  function scroller(e) {
    for (let p = e?.parentElement; p; p = p.parentElement) if (p.scrollHeight > p.clientHeight + 4 && /auto|scroll/.test(getComputedStyle(p).overflowY)) return p;
    return $('#main');
  }
  function reveal(e) {
    const p = scroller(e), r = e.getBoundingClientRect(), b = p.getBoundingClientRect(), m = Math.min(90, b.height / 5);
    const over = r.top - m < b.top ? r.top - m - b.top : r.bottom + m > b.bottom ? Math.min(r.bottom + m - b.bottom, r.top - m - b.top) : 0;
    if (over && r.height < b.height) p.scrollBy({top: over, behavior: 'smooth'});
  }
  function first() {
    const sc = scope(), list = all(sc); if (!list.length) return;
    // the page was drawn again: the same control, or the one that is now in its place
    if (curKey) { const same = list.filter(e => keyOf(e) === curKey); if (same.length) return focus(near(same)); }
    if (sc === scopeWas && curRect) return focus(near(list.filter(e => !cur || !region(cur) || region(e) === region(cur))) || near(list), true);
    const a = document.activeElement;
    if (sc.id !== 'app') return focus((list.includes(a) && a) || list.find(e => e.matches('.btn-primary')) || list[0]);
    focus((list.includes(a) && a) || mainFirst() || list[0]);
  }
  const near = l => { let b = null, d = Infinity; for (const e of l) { const r = e.getBoundingClientRect(), x = curRect ? Math.hypot(r.left - curRect.left, r.top - curRect.top) : 0; if (x < d) { d = x; b = e; } } return b; };

  /* ---- what the buttons do */
  const key = (el, k) => el.dispatchEvent(new KeyboardEvent('keydown', {key: k, bubbles: true, cancelable: true}));
  function type(e) {
    e.focus(); e.select?.();
    if (deck().deck || deck().gameMode) api.post('/api/keyboard').catch(() => {});
  }
  function rowAction(e) {           // X: the thing one does most to a mod
    const row = e?.closest('.tr,.card,.feat,.pcard,label.list-row'); if (!row) return null;
    const b = $('.switch', row) || $('[data-act=install]', row) || $('[data-act=papply]', row);
    return b && usable(b) ? b : null;
  }
  function press(b) {
    const sel = document.activeElement?.closest?.('.cs-btn.open'), sc = scope(), page = sc.id === 'app';
    if (DIRS.includes(b)) return move(b);
    switch (b) {
      case 'a':
        if (sel) return key(sel, 'Enter');
        if (!valid()) return first();
        if (cur.matches(TEXT)) return type(cur);
        if (cur.matches('.cs-btn')) { cur.focus(); }
        cur.click(); return;
      case 'b':
        if (sel) return key(sel, 'Escape');
        if (document.activeElement?.matches?.(TEXT) && page) { document.activeElement.blur(); return; }
        if (sc.classList.contains('menu')) return closeMenus();
        if (sc.id === 'detail') return closeDetail();
        if (!page) return key(document.activeElement && sc.contains(document.activeElement) ? document.activeElement : sc, 'Escape');
        if (cur && !cur.closest('.sidebar')) return focus($('.nav [data-view].on'));
        if (deck().gameMode) return quit();
        return;
      case 'x': { if (page || sc.id === 'detail') rowAction(cur)?.click(); return; }
      case 'y': {
        if (!page) return;
        const id = S.view === 'installed' ? '#searchInstalled' : S.view === 'config' ? '#configFilter' : '#search';
        if (id === '#search' && S.view !== 'explore') setView('explore');
        const s = $(id); if (s) { focus(s); type(s); } return;
      }
      case 'lb': case 'rb': {
        const d = b === 'rb' ? 1 : -1;
        if (sc.id === 'detail') { const t = $$('[data-tab]', sc), i = t.findIndex(x => x.classList.contains('on')); const n = t[i + d]; if (n) { n.click(); focus(n); } return; }
        if (!page) return;
        const side = cur?.closest('.sidebar');
        const views = ORDER.filter(v => v !== 'dev' || S.st?.settings.devTools || S.st?.trial);
        setView(views[(views.indexOf(S.view) + d + views.length) % views.length]);
        curKey = ''; curRect = null; cur = null;
        setTimeout(() => side ? focus($('.nav [data-view].on')) : first(), 60); return;
      }
      case 'lt': case 'rt': scroller(valid() ? cur : null).scrollBy({top: (b === 'rt' ? .8 : -.8) * innerHeight, behavior: 'smooth'}); setTimeout(() => toView(), 260); return;
      case 'start': if (page && !$('#play').disabled) $('#play').click(); return;
      case 'back': if (page) switchGame(S.st.activeGame === 'silksong' ? 'hollowknight' : 'silksong'); return;
    }
  }
  function toView() {               // after scrolling, the ring goes to something that can be seen
    if (!valid()) return;
    const p = scroller(cur).getBoundingClientRect(), r = cur.getBoundingClientRect();
    if (r.bottom > p.top + 10 && r.top < p.bottom - 10) return;
    const l = all().filter(e => { const q = e.getBoundingClientRect(); return region(e) === region(cur) && q.top >= p.top && q.bottom <= p.bottom; });
    if (l.length) focus(r.top < p.top ? l[0] : l[l.length - 1], true);
  }
  async function quit() { if (await confirmBox(t('pad.quitTitle'), t('pad.quitText'), t('pad.quit'))) api.post('/api/quit').catch(() => {}); }

  /* ---- reading it */
  const STD = ['a', 'b', 'x', 'y', 'lb', 'rb', 'lt', 'rt', 'back', 'start', '', '', 'up', 'down', 'left', 'right'];
  // PlayStation's controllers have symbols where the others have letters. The one that was used last says it.
  let ps = false;
  function sony(id) { const v = /054c|playstation|dualsense|dualshock|^wireless controller/i.test(id); if (v !== ps) { ps = v; hintSig = ''; hints(); } }
  const SHAPE = {a: '<path d="M5 5l14 14M19 5 5 19"/>', b: '<circle cx="12" cy="12" r="8.5"/>', x: '<path d="M4.5 4.5h15v15h-15z"/>', y: '<path d="M12 3.5 21 19.5H3z"/>'};
  const face = k => `<i class="pb">${ps ? `<svg viewBox="0 0 24 24" aria-hidden="true">${SHAPE[k]}</svg>` : k.toUpperCase()}</i>`;
  function read() {
    const s = {...server}; let n = 0;
    for (const p of navigator.getGamepads?.() || []) {
      if (!p || !p.connected) continue;
      n++;
      if (p.buttons.some(b => b.pressed)) sony(p.id);
      p.buttons.forEach((b, i) => { if (STD[i] && (b.pressed || b.value > .4)) s[STD[i]] = 1; });
      ['lx', 'ly', 'rx', 'ry'].forEach((k, i) => { const v = p.axes[i] || 0; if (Math.abs(v) > .25 && Math.abs(v) > Math.abs(s[k] || 0)) s[k] = v; });
      const tag = 'browser: ' + p.id + ' ' + p.mapping; if (!seen.includes(p.id)) { seen += p.id; api.post('/api/pad/seen', {content: tag}).catch(() => {}); }
    }
    if (Math.abs(s.lx || 0) > .55 && Math.abs(s.lx) >= Math.abs(s.ly || 0)) s[s.lx < 0 ? 'left' : 'right'] = 1;
    else if (Math.abs(s.ly || 0) > .55) s[s.ly < 0 ? 'up' : 'down'] = 1;
    s.n = n; return s;
  }
  // Not while the game is open or the window is behind another: the same controller is being used there.
  const listening = () => S.st && !S.booting && !document.hidden && (document.hasFocus() || deck().gameMode) && !S.st.playing && !S.capturing;
  function step(now) {
    raf = 0;
    const s = read(), names = [...STD.filter(Boolean)];
    if (!listening()) { armed = false; held = {}; return again(s); }
    if (!armed) { if (names.some(k => s[k])) return again(s); armed = true; }
    for (const k of names) {
      if (!s[k]) { delete held[k]; continue; }
      const first_ = !held[k];
      if (first_) held[k] = now + 380;
      else if (!DIRS.includes(k) || now < held[k]) continue;
      else held[k] = now + 95;
      if (!on) { turn(true); if (first_ && DIRS.includes(k)) break; }
      press(k);
    }
    if (on) {
      if (s.ry) scroller(valid() ? cur : null).scrollTop += s.ry * 16;
      const sc = scope();
      if (sc !== scopeWas) {
        if (sc.id !== 'app' && cur) back.push({key: curKey, rect: curRect});
        const b = sc.id === 'app' && back.length ? back[0] : null;
        if (b) { curKey = b.key; curRect = b.rect; } else { curKey = ''; curRect = null; }
        if (sc.id === 'app') back.length = 0;
        scopeWas = b ? sc : null; first(); scopeWas = sc;
      } else if (!valid()) first();
      draw();
    }
    again(s);
  }
  const again = s => { if (!raf && (s.n || source || on)) raf = requestAnimationFrame(step); };
  const wake = () => { if (!raf) raf = requestAnimationFrame(step); };

  function draw() {
    if (!on || !cur?.isConnected) { ring.classList.remove('on'); return; }
    const e = cur.matches('.switch,.radio,input[type=checkbox]') ? cur.closest('label.field,label.list-row,label.check,label') || cur : cur.matches(TEXT) ? cur.closest('.search') || cur : cur;
    const r = e.getBoundingClientRect(); curRect = cur.getBoundingClientRect();
    ring.style.transform = `translate(${Math.round(r.left - 7)}px,${Math.round(r.top - 7)}px)`;
    ring.style.width = Math.round(r.width + 14) + 'px'; ring.style.height = Math.round(r.height + 14) + 'px';
    ring.style.borderRadius = Math.min(22, (parseFloat(getComputedStyle(e).borderTopLeftRadius) || 4) + 7) + 'px';
    ring.classList.add('on');
  }
  let hintSig = '';
  function hints() {
    const sc = scope(), page = sc.id === 'app', x = page && rowAction(cur);
    const xs = !x ? '' : x.matches('.switch') ? t(x.checked ? 'common.disable' : 'common.enable') : x.dataset.act === 'install' ? t('common.install') : t('profiles.use');
    const h = [['a', cur?.matches?.(TEXT) ? t('pad.type') : t('pad.choose')], ...(xs ? [['x', xs]] : []),
      ...(page && cur?.closest('.sidebar') && !deck().gameMode ? [] : [['b', page && cur?.closest('.sidebar') ? t('pad.quit') : t('pad.back')]]),
      ...(page ? [['y', t('pad.search')], ['lbrb', t('pad.section')], ['start', t('play')]] : sc.id === 'detail' ? [['lbrb', t('pad.tab')]] : [])];
    const sig = JSON.stringify(h); if (sig === hintSig) return; hintSig = sig;
    const g = {a: face('a'), b: face('b'), x: face('x'), y: face('y'), lbrb: `<i class="pb wide">${ps ? 'L1' : 'LB'}</i><i class="pb wide">${ps ? 'R1' : 'RB'}</i>`, start: `<i class="pb">${ic('menu')}</i>`};
    bar.innerHTML = h.map(([k, l]) => `<span>${g[k]}${esc(l)}</span>`).join('');
  }
  function turn(v) {
    if (on === v) return;
    on = v; document.documentElement.classList.toggle('pad', v || !!deck().gameMode);
    if (v) { hintSig = ''; hints(); scopeWas = null; wake(); } else draw();
  }
  addEventListener('mousemove', e => { if (on && Math.abs(e.movementX) + Math.abs(e.movementY) > 3) turn(false); }, {passive: true});
  addEventListener('pointerdown', () => { if (on) turn(false); }, {passive: true});
  addEventListener('gamepadconnected', wake);
  addEventListener('focus', wake); document.addEventListener('visibilitychange', wake);
  // On the Deck's desktop the controller types arrows; Enter and Escape already do what they should.
  addEventListener('keydown', e => {
    if (!e.isTrusted || !(deck().deck || deck().gameMode) || !e.key.startsWith('Arrow') || !listening()) return;
    if (document.activeElement?.matches?.(TEXT) && (e.key === 'ArrowLeft' || e.key === 'ArrowRight' || document.activeElement.tagName === 'TEXTAREA')) return;
    if (document.activeElement?.closest?.('.cs-btn')) { if (document.activeElement.matches('.open')) return; }
    e.preventDefault(); e.stopPropagation(); if (!on) { turn(true); first(); } else press(e.key.slice(5).toLowerCase());
  }, true);
  addEventListener('keydown', e => { if (on && e.isTrusted && e.key === 'Enter' && cur && document.activeElement === cur && !cur.matches('button,a,input,textarea')) cur.click(); });

  function start() {                // once the first state is here
    if (S.st.deck?.gameMode) { document.documentElement.classList.add('pad'); turn(true); first(); }
    if (S.st.platform === 'linux' && !source) {
      source = new EventSource('/api/pad?t=' + encodeURIComponent(TOKEN));
      source.onmessage = e => {
        const s = {}; for (const p of e.data.split(',')) { const [k, v] = p.split('='); if (k) s[k] = v ? +v : 1; }
        server = s; wake();
      };
    }
    if ([...(navigator.getGamepads?.() || [])].some(Boolean)) wake();
    api.post('/api/pad/seen', {content: `${innerWidth}×${innerHeight} @${devicePixelRatio} ${navigator.userAgent}`}).catch(() => {});
  }
  return {start, scope, get on() { return on; }, get cur() { return cur; }, press: b => { if (!on) { turn(true); first(); } press(b); hints(); }, refresh: () => { hintSig = ''; if (on) hints(); }};
})();
