/* Visual styles ("Flower" and "Abyss"). Each style draws the same decoration in two ways,
   one for the Silk theme and one for the Void theme; Hornet red is the thread shared by all.
   Output is static SVG regenerated only when the style or theme changes. */
const Deco = (() => {
  const STYLES = ['flor', 'abismo'];
  const DEFAULT = 'flor';
  const RED = '#b3142f', RED_DEEP = '#8d0f25', RED_HI = '#e0435c';

  // seeded RNG so the decoration is identical on every render
  function rng(seed) { return () => { seed |= 0; seed = seed + 0x6D2B79F5 | 0; let t = Math.imul(seed ^ seed >>> 15, 1 | seed); t = t + Math.imul(t ^ t >>> 7, 61 | t) ^ t; return ((t ^ t >>> 14) >>> 0) / 4294967296; }; }
  const rr = (a, b, r) => a + (b - a) * r();
  const f1 = v => Math.round(v * 10) / 10;
  // petal pointing up (negative y) from the origin
  const petal = (len, w, tip = 0) => `M0 0C${f1(w)} ${f1(-len * .22)} ${f1(w * .95)} ${f1(-len * .78)} ${f1(tip)} ${f1(-len)}C${f1(-w * .95)} ${f1(-len * .78)} ${f1(-w)} ${f1(-len * .22)} 0 0Z`;
  // tapered filled ribbon along a cubic bezier
  function tendril(p0, p1, p2, p3, w0, w1, steps = 26) {
    const pt = t => { const u = 1 - t; return [u*u*u*p0[0] + 3*u*u*t*p1[0] + 3*u*t*t*p2[0] + t*t*t*p3[0], u*u*u*p0[1] + 3*u*u*t*p1[1] + 3*u*t*t*p2[1] + t*t*t*p3[1]]; };
    const L = [], R = [];
    for (let i = 0; i <= steps; i++) {
      const t = i / steps, a = pt(Math.max(0, t - .01)), b = pt(Math.min(1, t + .01)), c = pt(t);
      let nx = -(b[1] - a[1]), ny = b[0] - a[0]; const l = Math.hypot(nx, ny) || 1; nx /= l; ny /= l;
      const w = (w0 + (w1 - w0) * t) / 2;
      L.push(f1(c[0] + nx * w) + ' ' + f1(c[1] + ny * w)); R.push(f1(c[0] - nx * w) + ' ' + f1(c[1] - ny * w));
    }
    return 'M' + L.join('L') + 'L' + R.reverse().join('L') + 'Z';
  }

  /* ------------------------------------------------------------------ Flower */
  const florDefs = id => `<defs>
    <radialGradient id="${id}pg" fx=".5" fy="1"><stop offset="0" stop-color="#fff" stop-opacity=".95"/><stop offset=".55" stop-color="#e6defc" stop-opacity=".55"/><stop offset="1" stop-color="#a493d8" stop-opacity=".15"/></radialGradient>
    <radialGradient id="${id}pg2" fx=".5" fy="1"><stop offset="0" stop-color="#fff"/><stop offset="1" stop-color="#d8cdfa" stop-opacity=".5"/></radialGradient>
    <radialGradient id="${id}silkhalo"><stop offset=".6" stop-color="${RED}" stop-opacity=".05"/><stop offset="1" stop-color="${RED}" stop-opacity="0"/></radialGradient>
    <radialGradient id="${id}halo"><stop offset="0" stop-color="#8f7be0" stop-opacity=".32"/><stop offset="1" stop-color="#8f7be0" stop-opacity="0"/></radialGradient></defs>`;
  // Void: a pale flower that glows. Silk: the same flower in satin-stitch embroidery.
  function flower(id, theme, cx, cy, s, rot = 0, glow = true) {
    const outer = i => petal(100 * s, 34 * s, (i % 2 ? 4 : -4) * s), inner = () => petal(62 * s, 22 * s);
    const at = a => `transform="translate(${cx} ${cy}) rotate(${a})"`;
    if (theme === 'void') {
      const stam = [...Array(9)].map((_, i) => { const a = (rot + i * 40) * Math.PI / 180, l = (18 + (i % 3) * 5) * s, x = f1(cx + Math.sin(a) * l), y = f1(cy - Math.cos(a) * l); return `<line x1="${cx}" y1="${cy}" x2="${x}" y2="${y}"/><circle cx="${x}" cy="${y}" r="${f1(2.2 * s)}"/>`; }).join('');
      const halo = glow ? [[1.4, .022], [1.31, .028], [1.23, .036], [1.16, .045], [1.1, .055], [1.05, .065]].map(([k, o]) => `<g fill="#e9e2ff" opacity="${o}" transform="translate(${cx} ${cy}) scale(${k}) translate(${-cx} ${-cy})">${[...Array(6)].map((_, i) => `<path d="${outer(i)}" ${at(rot + i * 60)}/>`).join('')}</g>`).join('') : '';
      return `${halo}<g><g fill="url(#${id}pg)" stroke="rgba(255,255,255,.55)" stroke-width=".6">${[...Array(6)].map((_, i) => `<path d="${outer(i)}" ${at(rot + i * 60)}/>`).join('')}</g>
        <g fill="url(#${id}pg2)" stroke="rgba(255,255,255,.7)" stroke-width=".6">${[...Array(6)].map((_, i) => `<path d="${inner()}" ${at(rot + 30 + i * 60)}/>`).join('')}</g></g>
        <g stroke="${RED_HI}" stroke-width="${f1(1.1 * s)}" fill="#ff5a73">${stam}</g>`;
    }
    const gap = s < .5 ? 3.2 : 2.4;
    const sat = (len, w, a, k, tip = 0) => {
      const n = Math.max(3, Math.ceil(w * 2 / gap));
      const lines = [...Array(n)].map((_, j) => { const x = f1(-w + j * gap); return `<path d="M${x} 2Q${f1(x * .55)} ${f1(-len * .55)} ${f1(x * .1)} ${f1(-len - 2)}"/>`; }).join('');
      return `<g ${at(a)}><clipPath id="${id}c${k}"><path d="${petal(len, w, tip)}"/></clipPath><g clip-path="url(#${id}c${k})" stroke="${RED}" stroke-width="1.1" fill="none">${lines}</g><path d="${petal(len, w, tip)}" fill="none" stroke="${RED_DEEP}" stroke-width="1.2"/></g>`;
    };
    return [...Array(6)].map((_, i) => sat(100 * s, 34 * s, rot + i * 60, 'o' + i, (i % 2 ? 4 : -4) * s)).join('') +
      `<g opacity=".9">${[...Array(6)].map((_, i) => sat(62 * s, 22 * s, rot + 30 + i * 60, 'i' + i)).join('')}</g>` +
      `<circle cx="${cx}" cy="${cy}" r="${f1(10 * s)}" fill="#fbf6ee" stroke="${RED}" stroke-width="1.4"/>` +
      [...Array(10)].map((_, i) => { const a = i * 36 * Math.PI / 180; return `<circle cx="${f1(cx + Math.cos(a) * 5 * s)}" cy="${f1(cy + Math.sin(a) * 5 * s)}" r="${f1(1.6 * s)}" fill="${RED}"/>`; }).join('');
  }
  function florHero(t, id = 'fh') {
    return `${florDefs(id)}
      ${t === 'void' ? `<circle cx="400" cy="140" r="150" fill="url(#${id}halo)"/>` : `<circle cx="400" cy="140" r="122" fill="url(#${id}silkhalo)"/>`}
      ${t === 'void' ? `<path d="M60 300C150 230 210 300 270 235S350 175 400 140" fill="none" stroke="${RED}" stroke-width="10" stroke-linecap="round" opacity=".07"/><path d="M60 300C150 230 210 300 270 235S350 175 400 140" fill="none" stroke="${RED}" stroke-width="5" stroke-linecap="round" opacity=".12"/>` : ''}<path d="M60 300C150 230 210 300 270 235S350 175 400 140" fill="none" stroke="${RED}" stroke-width="${t === 'void' ? 2.2 : 1.8}"/>
      <path d="M400 140C460 95 500 155 545 115S590 70 640 76" fill="none" stroke="${RED}" stroke-width="1.4" opacity=".85"/>
      ${flower(id, t, 400, 140, 1.05, 8)}
      ${t === 'void' ? flower(id + 'b', t, 250, 236, .36, 20) + flower(id + 'c', t, 520, 40, .28, 40) : ''}`;
  }
  function florBg(t, W, H) {
    const r = rng(7); let s = florDefs('fb');
    if (t === 'void') {
      for (let i = 0; i < 9; i++) s += `<path d="${petal(rr(12, 22, r), rr(4, 7, r))}" transform="translate(${f1(rr(W * .25, W, r))} ${f1(rr(H * .3, H, r))}) rotate(${f1(rr(0, 360, r))})" fill="#efeaff" opacity="${f1(rr(.12, .32, r) * 10) / 10}"/>`;
      s += `<circle cx="${W - 70}" cy="${H - 40}" r="260" fill="url(#fbhalo)"/>${florDefs('fbk')}<g opacity=".42">${flower('fbk', t, W - 70, H - 40, 1.6, 12)}</g>`;
      s += `<path d="M${W - 70} ${H - 40}C${W - 260} ${H - 120} ${W - 300} ${H - 300} ${W - 520} ${H - 330}" fill="none" stroke="${RED}" stroke-width="1.3" opacity=".5"/>`;
      s += `<path d="${tendril([0, H], [160, H - 100], [40, H - 200], [220, H - 260], 50, 0)}" fill="#000" opacity=".5"/>`;
    } else {
      for (let i = 0; i < 14; i++) s += `<path d="${petal(rr(12, 20, r), rr(4, 7, r))}" transform="translate(${f1(rr(W * .2, W, r))} ${f1(rr(0, H, r))}) rotate(${f1(rr(0, 360, r))})" fill="none" stroke="${RED}" stroke-width=".8" opacity="${f1(rr(.15, .38, r) * 10) / 10}"/>`;
      s += `<g opacity=".3">${flower('fbk', t, W - 70, H - 40, 1.6, 12)}</g><path d="M${W - 70} ${H - 40}C${W - 260} ${H - 120} ${W - 300} ${H - 300} ${W - 520} ${H - 330}" fill="none" stroke="${RED}" stroke-width="1.2" opacity=".35"/>`;
      s += `<g stroke="${RED}" fill="none" opacity=".045">${[...Array(34)].map((_, i) => `<path d="M${-200 + i * 50} ${H}Q${300 + i * 40} ${H * .45 - i * 5} ${W + 60} ${-100 + i * 20}"/>`).join('')}</g>`;
    }
    return s;
  }

  /* ------------------------------------------------------------------ Abyss */
  const abDefs = id => `<defs>
    <linearGradient id="${id}rib" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#fff"/><stop offset=".35" stop-color="#f1e2df"/><stop offset=".55" stop-color="#fffaf6"/><stop offset=".8" stop-color="#e8d3cf"/><stop offset="1" stop-color="#fff"/></linearGradient>
    <radialGradient id="${id}pearl" cx=".35" cy=".3"><stop offset="0" stop-color="#fff"/><stop offset=".6" stop-color="#efe5e6"/><stop offset="1" stop-color="#c9b4b6"/></radialGradient>
    <radialGradient id="${id}vg"><stop offset="0" stop-color="#3b2a5c" stop-opacity=".55"/><stop offset="1" stop-color="#000" stop-opacity="0"/></radialGradient>
    <radialGradient id="${id}eg"><stop offset="0" stop-color="#fff" stop-opacity=".3"/><stop offset="1" stop-color="#fff" stop-opacity="0"/></radialGradient></defs>`;
  // Void: living ink with pale eyes. Silk: the same shapes as draped ribbons, eyes as pearls.
  function abyss(id, t, T, EYES, thread) {
    let s = abDefs(id);
    if (t === 'void') {
      T.forEach(p => { const d = tendril(...p); s += [[26, .035], [18, .05], [11, .07], [5, .09]].map(([w, o]) => `<path d="${d}" fill="none" stroke="#8a64e0" stroke-width="${w}" stroke-linejoin="round" opacity="${o}"/>`).join(''); });
      T.forEach(p => { const d = tendril(...p); s += `<path d="${d}" fill="#000" stroke="rgba(185,155,255,.38)" stroke-width="1.2"/>`; });
      EYES.forEach(([x, y, k = 1], i) => { s += `<g transform="translate(${x} ${y}) rotate(${-12 + i * 9}) scale(${k})"><ellipse rx="34" ry="30" fill="#000"/><path d="M-20 0Q-11-9-3 0-11 5-20 0ZM3 0Q11-9 20 0 11 5 3 0Z" fill="#fff"/><ellipse cx="0" cy="-1" rx="30" ry="12" fill="url(#${id}eg)"/></g>`; });
      if (thread) s += `<path d="${thread}" fill="none" stroke="${RED}" stroke-width="1.5" opacity=".9"/>`;
    } else {
      T.forEach(p => { s += `<path d="${tendril(...p)}" fill="#5a2a2a" opacity=".06" transform="translate(0 9)"/><path d="${tendril(...p)}" fill="url(#${id}rib)" stroke="rgba(150,90,90,.18)"/><path d="${tendril(p[0], p[1], p[2], p[3], p[4] * .18, 0)}" fill="#fff" opacity=".8"/>`; });
      EYES.forEach(([x, y, k = 1]) => { s += `<circle cx="${x - 10 * k}" cy="${y}" r="${f1(7 * k)}" fill="url(#${id}pearl)" stroke="rgba(120,80,80,.25)" stroke-width=".6"/><circle cx="${x + 9 * k}" cy="${y + 2 * k}" r="${f1(5 * k)}" fill="url(#${id}pearl)"/>`; });
      if (thread) s += `<path d="${thread}" fill="none" stroke="${RED}" stroke-width="1.5"/>`;
    }
    return s;
  }
  function abismoBg(t, W, H) {
    const T = [
      [[W, H * .13], [W - 190, H * .16], [W - 180, H * .33], [W - 360, H * .37], 150, 4],
      [[W, H * .37], [W - 140, H * .4], [W - 210, H * .23], [W - 320, H * .21], 110, 3],
      [[W, H * .58], [W - 110, H * .58], [W - 60, H * .72], [W - 230, H * .78], 120, 3],
      [[W, H * .84], [W - 160, H * .8], [W - 140, H * .98], [W - 320, H * .96], 160, 4],
      [[W, H + 10], [W - 260, H], [W - 440, H * .91], [W - 560, H + 5], 180, 6],
      [[0, H], [90, H - 110], [190, H - 20], [290, H - 110], 110, 3],
    ];
    const E = [[W - 260, H * .27], [W - 140, H * .5], [W - 190, H * .88]];
    let s = '';
    if (t === 'void') s += `<ellipse cx="${W - 190}" cy="${H * .5}" rx="${Math.min(420, W * .4)}" ry="${H * .58}" fill="url(#abvg)"/>`;
    return abyss('ab', t, T, E, `M${W * .45} -10C${W * .5} ${H * .12} ${W * .66} ${H * .08} ${W * .72} ${H * .22}S${W * .9} ${H * .4} ${W} ${H * .34}`).replace('</defs>', '</defs>' + s);
  }
  function abismoHero(t, id = 'ah') {
    const T = [[[600, 30], [500, 40], [520, 140], [400, 170], 90, 3], [[600, 200], [520, 220], [470, 120], [380, 110], 70, 2], [[600, 290], [470, 300], [440, 220], [330, 250], 100, 3]];
    let glow = t === 'void' ? `<ellipse cx="500" cy="140" rx="230" ry="190" fill="url(#${id}vg)"/>` : '';
    return abyss(id, t, T, [[430, 150, .8]], 'M120 -10C200 90 300 60 360 150S470 280 600 250').replace('</defs>', '</defs>' + glow);
  }

  // Small ornament: a bloom (Flower) or a pair of eyes / pearls (Abyss), drawn in a 0..60 box.
  function ornament(st, t, id) {
    if (st === 'flor') return (t === 'void' ? florDefs(id) : '') + flower(id, t, 30, 30, .26, 10);
    return t === 'void'
      ? `<ellipse cx="30" cy="30" rx="24" ry="19" fill="#000" stroke="rgba(185,155,255,.45)"/><path d="M15 31Q22 23 28 31 22 35 15 31ZM32 31Q38 23 45 31 38 35 32 31Z" fill="#fff"/>`
      : `${abDefs(id)}<circle cx="24" cy="30" r="8" fill="url(#${id}pearl)" stroke="rgba(120,80,80,.3)" stroke-width=".6"/><circle cx="39" cy="32" r="5.5" fill="url(#${id}pearl)" stroke="rgba(120,80,80,.3)" stroke-width=".6"/>`;
  }
  function decorateChrome(st, t) {
    document.querySelectorAll('.page-head').forEach((h, i) => {
      let d = h.querySelector('.ph-deco');
      if (!d) { d = document.createElementNS('http://www.w3.org/2000/svg', 'svg'); d.setAttribute('class', 'ph-deco'); d.setAttribute('viewBox', '0 0 60 60'); d.setAttribute('aria-hidden', 'true'); h.appendChild(d); }
      d.innerHTML = ornament(st, t, 'ph' + i);
    });
    const side = document.querySelector('.sidebar');
    if (side) {
      let b = side.querySelector('.side-bloom');
      if (!b) { b = document.createElementNS('http://www.w3.org/2000/svg', 'svg'); b.setAttribute('class', 'side-bloom'); b.setAttribute('viewBox', '0 0 60 60'); b.setAttribute('aria-hidden', 'true'); side.querySelector('.side-deco')?.after(b); }
      b.innerHTML = ornament(st, t, 'sb');
    }
  }

  /* ------------------------------------------------------------------ public */
  const cur = () => STYLES.includes(document.documentElement.dataset.style) ? document.documentElement.dataset.style : DEFAULT;
  let lastKey = '', bgSize = '';
  function render(force) {
    const root = document.documentElement, st = cur(), t = root.dataset.theme === 'silk' ? 'silk' : 'void';
    const bg = document.getElementById('decoBg'), hero = document.getElementById('heroArt');
    const W = Math.max(640, Math.round((bg?.clientWidth || innerWidth) / 40) * 40), H = Math.max(400, Math.round((bg?.clientHeight || innerHeight) / 40) * 40);
    const key = st + t + W + 'x' + H;
    if (!force && key === lastKey) return;
    lastKey = key;
    if (bg) bg.innerHTML = `<svg viewBox="0 0 ${W} ${H}" preserveAspectRatio="xMaxYMid slice">${st === 'flor' ? florBg(t, W, H) : abismoBg(t, W, H)}</svg>`;
    if (hero) hero.innerHTML = st === 'flor' ? florHero(t) : '';
    decorateChrome(st, t);
  }
  // Small preview for the style picker: left half Void, right half Silk.
  function preview(st) {
    const half = (t, x) => `<svg x="${x}" width="160" height="100" viewBox="${st === 'flor' ? '240 20 320 200' : '300 20 320 200'}" preserveAspectRatio="xMidYMid slice"><rect x="0" y="0" width="700" height="300" fill="${t === 'void' ? '#0b0a10' : '#f8f2e8'}"/>${st === 'flor' ? florHero(t, 'pv' + st + t) : abismoHero(t, 'pv' + st + t)}</svg>`;
    return `<svg viewBox="0 0 320 100" aria-hidden="true">${half('void', 0)}${half('silk', 160)}<line x1="160" y1="0" x2="160" y2="100" stroke="${RED}" stroke-width="2"/></svg>`;
  }
  function set(st) {
    if (!STYLES.includes(st)) st = DEFAULT;
    document.documentElement.dataset.style = st;
    try { localStorage.setItem('loomfly-style', st); } catch { /* */ }
    render(true);
  }
  let rt;
  addEventListener('resize', () => { clearTimeout(rt); rt = setTimeout(() => render(), 200); });
  return {STYLES, DEFAULT, render, preview, set, current: cur};
})();
