/* Visual styles ("Flower" and "Abyss"). Each style draws the same decoration in two ways,
   one for the Silk theme and one for the Void theme; Hornet red is the thread shared by all.
   Output is static SVG regenerated only when the style or theme changes. */
const Deco = (() => {
  const STYLES = ['flor', 'abismo', 'aguja', 'encaje', 'sangreazul', 'grimm', 'eclipse', 'capullo', 'acero'];
  const DEFAULT = 'aguja';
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
    <radialGradient id="${id}silkhalo"><stop offset="0" stop-color="#0a0810" stop-opacity=".22"/><stop offset=".55" stop-color="#1d1828" stop-opacity=".09"/><stop offset="1" stop-color="#000" stop-opacity="0"/></radialGradient>
    <radialGradient id="${id}voidp" fx=".5" fy="1"><stop offset="0" stop-color="#050408"/><stop offset=".65" stop-color="#15121f"/><stop offset="1" stop-color="#2c263b"/></radialGradient>
    <radialGradient id="${id}halo"><stop offset="0" stop-color="#8f7be0" stop-opacity=".32"/><stop offset="1" stop-color="#8f7be0" stop-opacity="0"/></radialGradient></defs>`;
  // Void: pale glowing flower (original). Silk: black Void flower with subtle dark aura & crisp embroidery.
  // Helper: feathered Hollow Knight Void Tendril along a cubic bezier curve
  function voidTendril(p0, p1, p2, p3, maxW, barbs, seed = 1, side = 0, gloss = true) {
    const bez = t => {
      const u = 1 - t;
      return [
        u * u * u * p0[0] + 3 * u * u * t * p1[0] + 3 * u * t * t * p2[0] + t * t * t * p3[0],
        u * u * u * p0[1] + 3 * u * u * t * p1[1] + 3 * u * t * t * p2[1] + t * t * t * p3[1],
      ];
    };
    const tan = t => {
      const u = 1 - t;
      const dx = 3 * u * u * (p1[0] - p0[0]) + 6 * u * t * (p2[0] - p1[0]) + 3 * t * t * (p3[0] - p2[0]);
      const dy = 3 * u * u * (p1[1] - p0[1]) + 6 * u * t * (p2[1] - p1[1]) + 3 * t * t * (p3[1] - p2[1]);
      const l = Math.hypot(dx, dy) || 1;
      return [dx / l, dy / l];
    };
    const N = 26, L = [], R = [];
    for (let i = 0; i <= N; i++) {
      const t = i / N, [x, y] = bez(t), [tx, ty] = tan(t), nx = -ty, ny = tx;
      const w = maxW * Math.sin(Math.PI * Math.pow(t, .72));
      L.push(`${f1(x + nx * w)} ${f1(y + ny * w)}`);
      R.push(`${f1(x - nx * w)} ${f1(y - ny * w)}`);
    }
    let out = `<path d="M${L.join('L')}L${R.reverse().join('L')}Z" fill="#050408"/>`;
    for (let b = 0; b < barbs; b++) {
      const t = .12 + (b / barbs) * .78, [x, y] = bez(t), [tx, ty] = tan(t), nx = -ty, ny = tx;
      const sgn = side === 0 ? (b % 2 === 0 ? 1 : -1) : side;
      const env = Math.sin(Math.PI * t);
      const len = maxW * (1.7 + (((b + seed) * 7) % 5) * .25) * (.45 + .55 * env);
      const base = Math.max(1.5, maxW * .42 * env);
      const bx1 = x - tx * base, by1 = y - ty * base, bx2 = x + tx * base * .6, by2 = y + ty * base * .6;
      const tipX = x - tx * len * .85 + nx * sgn * len * .95, tipY = y - ty * len * .85 + ny * sgn * len * .95;
      out += `<path d="M${f1(bx1)} ${f1(by1)} Q${f1(x - tx * len * .2 + nx * sgn * len * .65)} ${f1(y - ty * len * .2 + ny * sgn * len * .65)} ${f1(tipX)} ${f1(tipY)} L${f1(bx2)} ${f1(by2)}Z" fill="#050408"/>`;
    }
    if (gloss) {
      for (const gt of [.28, .35, .42]) {
        const [gx, gy] = bez(gt), [tx, ty] = tan(gt), ang = f1(Math.atan2(ty, tx) * 180 / Math.PI);
        out += `<ellipse cx="${f1(gx)}" cy="${f1(gy)}" rx="${f1(gt === .35 ? maxW * .48 : maxW * .32)}" ry="${f1(maxW * .16)}" transform="rotate(${ang} ${f1(gx)} ${f1(gy)})" fill="#e8e4f0" opacity=".42"/>`;
      }
    }
    return out;
  }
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
    const sat = (len, w, a, k, tip = 0, isInner = false) => {
      return `<g ${at(a)}><path d="${petal(len, w, tip)}" fill="${isInner ? '#030205' : '#09070d'}" stroke="#f2ece3" stroke-width="${isInner ? '1.3' : '1.1'}"/></g>`;
    };
    const halo = glow ? [[1.28, .055], [1.16, .085], [1.07, .12]].map(([k, o]) => `<g fill="#0b0912" opacity="${o}" transform="translate(${cx} ${cy}) scale(${k}) translate(${-cx} ${-cy})">${[...Array(6)].map((_, i) => `<path d="${outer(i)}" ${at(rot + i * 60)}/>`).join('')}</g>`).join('') : '';
    return halo +
      [...Array(6)].map((_, i) => sat(100 * s, 34 * s, rot + i * 60, 'o' + i, (i % 2 ? 4 : -4) * s, false)).join('') +
      `<g opacity=".98">${[...Array(6)].map((_, i) => sat(62 * s, 22 * s, rot + 30 + i * 60, 'i' + i, 0, true)).join('')}</g>` +
      `<circle cx="${cx}" cy="${cy}" r="${f1(10 * s)}" fill="#f2ece3" stroke="#09070d" stroke-width="1.4"/>` +
      [...Array(10)].map((_, i) => { const a = i * 36 * Math.PI / 180; return `<circle cx="${f1(cx + Math.cos(a) * 5 * s)}" cy="${f1(cy + Math.sin(a) * 5 * s)}" r="${f1(1.6 * s)}" fill="#09070d"/>`; }).join('');
  }
  function florHero(t, id = 'fh') {
    const stem = t === 'void' ? '#efe9ff' : '#120e18';
    const tendrils = t === 'silk'
      ? voidTendril([275, 193], [238, 81], [352, 11], [492, 57], 8.5, 15, 2, 1, true) +
        voidTendril([522, 87], [558, 201], [442, 267], [302, 219], 7.8, 14, 5, -1, true)
      : '';
    return `${florDefs(id)}
      ${t === 'void' ? `<circle cx="400" cy="140" r="150" fill="url(#${id}halo)"/>` : `<circle cx="400" cy="140" r="155" fill="url(#${id}silkhalo)"/>`}
      ${t === 'void' ? `<path d="M60 300C150 230 210 300 270 235S350 175 400 140" fill="none" stroke="#e9e2ff" stroke-width="11" stroke-linecap="round" opacity=".08"/><path d="M60 300C150 230 210 300 270 235S350 175 400 140" fill="none" stroke="#e9e2ff" stroke-width="5.5" stroke-linecap="round" opacity=".16"/><path d="M400 140C460 95 500 155 545 115S590 70 640 76" fill="none" stroke="#e9e2ff" stroke-width="6" stroke-linecap="round" opacity=".11"/>` : ''}<path d="M60 300C150 230 210 300 270 235S350 175 400 140" fill="none" stroke="${stem}" stroke-width="${t === 'void' ? 2.1 : 1.9}" stroke-linecap="round"/>
      <path d="M400 140C460 95 500 155 545 115S590 70 640 76" fill="none" stroke="${stem}" stroke-width="1.4" opacity=".82" stroke-linecap="round"/>
      ${tendrils}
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
      if (thread) s += `<path d="${thread}" fill="none" stroke="#8b63df" stroke-width="5" opacity=".16"/><path d="${thread}" fill="none" stroke="#9e78f0" stroke-width="1.5" opacity=".88"/>`;
    } else {
      T.forEach(p => { s += `<path d="${tendril(...p)}" fill="#5a2a2a" opacity=".06" transform="translate(0 9)"/><path d="${tendril(...p)}" fill="url(#${id}rib)" stroke="rgba(150,90,90,.18)"/><path d="${tendril(p[0], p[1], p[2], p[3], p[4] * .18, 0)}" fill="#fff" opacity=".8"/>`; });
      EYES.forEach(([x, y, k = 1]) => { s += `<circle cx="${x - 10 * k}" cy="${y}" r="${f1(7 * k)}" fill="url(#${id}pearl)" stroke="rgba(120,80,80,.25)" stroke-width=".6"/><circle cx="${x + 9 * k}" cy="${y + 2 * k}" r="${f1(5 * k)}" fill="url(#${id}pearl)"/>`; });
      if (thread) s += `<path d="${thread}" fill="none" stroke="#523199" stroke-width="1.5" opacity=".85"/>`;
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
    if (st === 'aguja') return t === 'void'
      ? `<g fill="none" stroke-linecap="round" stroke-linejoin="round">
          <path d="M6 48 Q20 20, 34 28 T56 10" stroke="#f0ebe4" stroke-width="2"/>
          <path d="M14.2 35.4 C7.8 29.8, 9.2 21.0, 16.0 19.2 C19.8 24.0, 18.6 31.2, 14.2 35.4Z" fill="#18141e" stroke="#f0ebe4" stroke-width="1"/>
          <path d="M15.0 32.8 L15.6 22.0" stroke="#b9b0a6" stroke-width=".75"/>
          <path d="M24.2 27.0 C23.6 18.2, 29.2 13.0, 35.4 15.6 C34.8 21.4, 29.8 26.4, 24.2 27.0Z" fill="#18141e" stroke="#f0ebe4" stroke-width="1"/>
          <path d="M26.2 25.0 L32.6 17.6" stroke="#b9b0a6" stroke-width=".75"/>
          <path d="M39.4 29.8 C46.8 34.4, 53.6 32.4, 55.2 26.6 C49.4 23.0, 43.8 25.0, 39.4 29.8Z" fill="#18141e" stroke="#f0ebe4" stroke-width="1"/>
          <path d="M41.6 29.2 L52.0 27.8" stroke="#b9b0a6" stroke-width=".75"/>
          <path d="M11.0 39.2 L16.4 42.2 L12.2 37.3Z" fill="#f0ebe4" stroke="#cfc6bc" stroke-width=".5"/>
          <path d="M20.2 28.8 L25.0 34.4 L22.6 27.5Z" fill="#f0ebe4" stroke="#cfc6bc" stroke-width=".5"/>
          <path d="M30.0 26.4 L28.9 34.2 L32.3 27.2Z" fill="#f0ebe4" stroke="#cfc6bc" stroke-width=".5"/>
          <path d="M49.5 24.4 L44.2 18.8 L51.1 21.9Z" fill="#f0ebe4" stroke="#cfc6bc" stroke-width=".5"/>
          <path d="M54.4 14.5 L58.6 17.6 L53.5 17.0Z" fill="#f0ebe4" stroke="#cfc6bc" stroke-width=".5"/>
          <circle cx="56" cy="10" r="2.1" fill="#f0ebe4"/>
          <circle cx="6" cy="48" r="1.4" fill="#d9d1c7"/>
        </g>`
      : needle(8, 50, 52, 10, 5, RED, '#fbf6ee');
    if (st === 'encaje') return enDefs(id) + [[16, 34, 5, false], [30, 30, 7.5, true], [44, 34, 5, false]].map(([x, y, q, big]) => `<circle cx="${x}" cy="${y}" r="${q}" fill="url(#${id}${big ? (t === 'silk' ? 'ros' : 'rosv') : (t === 'silk' ? 'rosred' : 'rosredv')})" stroke="${big ? (t === 'silk' ? '#b9967a' : '#4a3a46') : (t === 'silk' ? '#8c3138' : '#571e26')}" stroke-width=".7"/>`).join('') + `<path d="M8 30Q30 44 52 30" fill="none" stroke="${t === 'silk' ? '#a07e60' : '#6d5a66'}" stroke-width=".8"/>`;
    if (st === 'sangreazul') return t === 'void' ? saDefs(id) + lifeblood(id, 30, 30, 15, .95, rng(4)) : helm(30, 30, 14, '#6b4a26', '#b8893b');
    if (st === 'grimm') { const q = rng(9); return `<path d="${flameD(30, 50, 40, 12, 3, q)}" fill="${t === 'void' ? '#e01f3d' : '#c8102e'}"/><path d="${flameD(30, 50, 22, 6, 2, q)}" fill="${t === 'void' ? '#ff9a5a' : '#140b0d'}"/>`; }
    if (st === 'eclipse') return t === 'void' ? `<circle cx="30" cy="30" r="20" fill="none" stroke="#b7a8ff" stroke-width="3" opacity=".45"/><circle cx="30" cy="30" r="15" fill="#000" stroke="#f4f0ff" stroke-width="1.4"/>` : `${[...Array(12)].map((_, i) => { const a = i * Math.PI / 6; return `<path d="M${f1(30 + Math.cos(a) * 15)} ${f1(30 + Math.sin(a) * 15)}L${f1(30 + Math.cos(a) * 26)} ${f1(30 + Math.sin(a) * 26)}" stroke="#d4af5f" stroke-width="2" stroke-linecap="round"/>`; }).join('')}<circle cx="30" cy="30" r="11" fill="#ffe9a8" stroke="#d4af5f" stroke-width="1.4"/>`;
    if (st === 'capullo') return cocoonMark(t);
    if (st === 'acero') return steelMark(t);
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


  /* ------------------------------------------------------------------ Needle (Hornet / the Knight) */
  function needle(x1, y1, x2, y2, w, col, eye) { const a = Math.atan2(y2 - y1, x2 - x1) * 180 / Math.PI, L = Math.hypot(x2 - x1, y2 - y1);
    return `<g transform="translate(${f1(x1)} ${f1(y1)}) rotate(${f1(a)})"><path d="M0 0L${f1(L * .1)} ${f1(-w / 2)}L${f1(L)} ${f1(-w * .3)}Q${f1(L + w)} 0 ${f1(L)} ${f1(w * .3)}L${f1(L * .1)} ${f1(w / 2)}Z" fill="${col}"/><ellipse cx="${f1(L - w * 1.4)}" rx="${f1(w * .9)}" ry="${f1(w * .22)}" fill="${eye}"/></g>`; }
  function nail(x1, y1, x2, y2, w, id) { const a = Math.atan2(y2 - y1, x2 - x1) * 180 / Math.PI, L = Math.hypot(x2 - x1, y2 - y1), h = w / 2, g = L * .26;
    return `<g transform="translate(${f1(x1)} ${f1(y1)}) rotate(${f1(a)})"><path d="M0 ${f1(-h * .92)}L${f1(L * .8)} ${f1(-h)}Q${f1(L)} ${f1(-h * .55)} ${f1(L + 4)} 0Q${f1(L)} ${f1(h * .55)} ${f1(L * .8)} ${f1(h)}L0 ${f1(h * .92)}Z" fill="url(#${id}blade)" stroke="#5c5867" stroke-width="1.5"/>
      <path d="M6 0L${f1(L * .86)} 0" stroke="rgba(255,255,255,.75)" stroke-width="2"/><path d="M6 ${f1(h * .45)}L${f1(L * .8)} ${f1(h * .5)}" stroke="rgba(60,55,70,.35)" stroke-width="1.5"/>
      <rect x="-8" y="${f1(-h * 1.05)}" width="10" height="${f1(w * 1.05)}" rx="3" fill="#3a3844"/><rect x="${f1(-g - 8)}" y="${f1(-h * .42)}" width="${f1(g)}" height="${f1(h * .84)}" rx="4" fill="#2b2a33"/>
      ${[...Array(5)].map((_, i) => `<path d="M${f1(-g - 4 + i * g / 5)} ${f1(-h * .42)}l${f1(g / 7)} ${f1(h * .84)}" stroke="#57545f" stroke-width="3"/>`).join('')}<circle cx="${f1(-g - 13)}" r="${f1(h * .5)}" fill="#3a3844" stroke="#57545f" stroke-width="2"/></g>`; }
  const agDefs = id => `<defs><linearGradient id="${id}blade" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#fff"/><stop offset=".5" stop-color="#cfcbd8"/><stop offset="1" stop-color="#8e8a99"/></linearGradient>
    <linearGradient id="${id}cloth" x1="0" y1="0" x2="1" y2="0"><stop offset="0" stop-color="#7d0c20"/><stop offset=".3" stop-color="#b3142f"/><stop offset=".55" stop-color="#d9304b"/><stop offset=".75" stop-color="#9b1028"/><stop offset="1" stop-color="#6a0a1b"/></linearGradient>
    <radialGradient id="${id}orb"><stop offset="0" stop-color="#fff"/><stop offset=".4" stop-color="#fff" stop-opacity=".55"/><stop offset="1" stop-color="#fff" stop-opacity="0"/></radialGradient></defs>`;
  function agujaBg(t, W, H) {
    const r = rng(5); let s = agDefs('ag');
    if (t === 'silk') {
      s += `<path d="${tendril([W + 40, -40], [W - 170, H * .2], [W - 40, H * .5], [W - 330, H + 80], 240, 120, 40)}" fill="url(#agcloth)" opacity=".92"/><path d="${tendril([W + 60, 60], [W - 90, H * .3], [W + 20, H * .6], [W - 150, H + 80], 150, 80, 40)}" fill="url(#agcloth)" opacity=".75"/>`;
      s += `<g stroke="rgba(255,255,255,.18)" fill="none">${[0, 1, 2].map(i => `<path d="M${W - 40 - i * 40} -20C${W - 200 - i * 30} ${H * .2} ${W - 70 - i * 30} ${H * .5} ${W - 330 - i * 20} ${H + 60}"/>`).join('')}</g>`;
      s += `<path d="M${W - 175} 66C${W - 120} 40 ${W - 300} 20 ${W - 420} 60S${W - 560} 130 ${W - 640} 60S${W - 760} -10 ${W - 820} 30" fill="none" stroke="${RED}" stroke-width="1.6"/>`;
      s += needle(W - 500, 235, W - 160, 70, 8, '#3b2a2c', '#f7f1e8');
    } else s += palace(W, H);
    return s;
  }


  /* Needle · Void: the White Palace. An empty throne on its dais, pale and gilded, overgrown
     by white thorned vines. Inked by hand like the galleon: wandering lines, hatching. */
  function thornVine(pts, r, opt = {}) {
    const IV = opt.col || '#ece6d6', LEAF = opt.leaf || '#d7d2c2', INK = '#15120e', w0 = opt.w || 5;
    // smooth the stem (two Chaikin passes) so it bends instead of kinking, then sample it
    for (let pass = 0; pass < 2; pass++) { const Q = [pts[0]]; for (let i = 0; i < pts.length - 1; i++) { const a = pts[i], b = pts[i + 1]; Q.push([a[0] * .75 + b[0] * .25, a[1] * .75 + b[1] * .25], [a[0] * .25 + b[0] * .75, a[1] * .25 + b[1] * .75]); } Q.push(pts[pts.length - 1]); pts = Q; }
    const S = []; for (let i = 0; i < pts.length - 1; i++) for (let k = 0; k < 2; k++) { const t = k / 2; S.push([pts[i][0] + (pts[i + 1][0] - pts[i][0]) * t, pts[i][1] + (pts[i + 1][1] - pts[i][1]) * t]); }
    S.push(pts[pts.length - 1]);
    const at = i => { const p = S[Math.max(0, Math.min(S.length - 1, i))], q = S[Math.max(0, Math.min(S.length - 1, i + 1))], o = S[Math.max(0, i - 1)]; const a = Math.atan2(q[1] - o[1], q[0] - o[0]); return [p, a]; };
    let back = '', front = '';
    // stem: a tapering filled band, outlined
    const L = [], R2 = []; S.forEach((p, i) => { const [, a] = at(i), w = w0 * (1 - i / S.length * .8) / 2 + rr(-.3, .3, r); L.push([p[0] + Math.cos(a + 1.57) * w, p[1] + Math.sin(a + 1.57) * w]); R2.push([p[0] - Math.cos(a + 1.57) * w, p[1] - Math.sin(a + 1.57) * w]); });
    const band = 'M' + L.concat(R2.reverse()).map(q => f1(q[0]) + ' ' + f1(q[1])).join('L') + 'Z';
    front += `<path d="${band}" fill="${IV}" stroke="${INK}" stroke-width=".9" stroke-linejoin="round"/>`;
    for (let i = 3; i < S.length - 2; i += 1) {
      const [p, a] = at(i), side = (i % 2 ? 1 : -1), wHere = w0 * (1 - i / S.length * .8) / 2;
      // thorns: curved, hooked back along the stem, uneven sizes
      if (r() < .55) {
        const len = rr(9, 17, r) * (1 - i / S.length * .45), n = a + side * rr(1.0, 1.35, r), bk = a + Math.PI;
        const b1 = [p[0] + Math.cos(a) * 3 + Math.cos(a + side * 1.57) * wHere, p[1] + Math.sin(a) * 3 + Math.sin(a + side * 1.57) * wHere];
        const b2 = [p[0] - Math.cos(a) * 3 + Math.cos(a + side * 1.57) * wHere, p[1] - Math.sin(a) * 3 + Math.sin(a + side * 1.57) * wHere];
        const tip = [p[0] + Math.cos(n) * len + Math.cos(bk) * len * .35, p[1] + Math.sin(n) * len + Math.sin(bk) * len * .35];
        const c = [p[0] + Math.cos(n) * len * .55, p[1] + Math.sin(n) * len * .55];
        front += `<path d="M${f1(b1[0])} ${f1(b1[1])}Q${f1(c[0] + Math.cos(a) * 2)} ${f1(c[1] + Math.sin(a) * 2)} ${f1(tip[0])} ${f1(tip[1])}Q${f1(c[0] - Math.cos(a) * 1)} ${f1(c[1] - Math.sin(a) * 1)} ${f1(b2[0])} ${f1(b2[1])}Z" fill="${IV}" stroke="${INK}" stroke-width=".8" stroke-linejoin="round"/>`;
      }
      // leaves: pointed, on a short stalk, with a midrib and a couple of veins
      if (i % 3 === 1 && r() < .8) {
        const la = a + side * rr(.6, 1.1, r), ll = rr(22, 34, r) * (1 - i / S.length * .35), lw = ll * rr(.32, .42, r);
        const st = [p[0] + Math.cos(la) * 5, p[1] + Math.sin(la) * 5], tip = [st[0] + Math.cos(la) * ll, st[1] + Math.sin(la) * ll];
        const nx = Math.cos(la + 1.57), ny = Math.sin(la + 1.57), m1 = [st[0] + Math.cos(la) * ll * .45, st[1] + Math.sin(la) * ll * .45];
        const curl = rr(-.25, .25, r) * ll;
        back += `<path d="M${f1(p[0])} ${f1(p[1])}L${f1(st[0])} ${f1(st[1])}" stroke="${INK}" stroke-width="1"/>`;
        back += `<path d="M${f1(st[0])} ${f1(st[1])}Q${f1(m1[0] + nx * lw + nx * curl)} ${f1(m1[1] + ny * lw + ny * curl)} ${f1(tip[0])} ${f1(tip[1])}Q${f1(m1[0] - nx * lw + nx * curl)} ${f1(m1[1] - ny * lw + ny * curl)} ${f1(st[0])} ${f1(st[1])}Z" fill="${LEAF}" stroke="${INK}" stroke-width=".9" stroke-linejoin="round"/>`;
        back += `<path d="M${f1(st[0])} ${f1(st[1])}Q${f1(m1[0] + nx * curl * .6)} ${f1(m1[1] + ny * curl * .6)} ${f1(tip[0])} ${f1(tip[1])}" fill="none" stroke="${INK}" stroke-width=".6" opacity=".7"/>`;
        for (const f of [.35, .6]) { const vp = [st[0] + Math.cos(la) * ll * f, st[1] + Math.sin(la) * ll * f]; back += `<path d="M${f1(vp[0])} ${f1(vp[1])}l${f1(Math.cos(la + .7) * lw * .7)} ${f1(Math.sin(la + .7) * lw * .7)}M${f1(vp[0])} ${f1(vp[1])}l${f1(Math.cos(la - .7) * lw * .7)} ${f1(Math.sin(la - .7) * lw * .7)}" stroke="${INK}" stroke-width=".45" opacity=".55"/>`; }
      }
      // the odd curling tendril
      if (i % 9 === 4) { const ta = a + side * 1.2, c0 = [p[0] + Math.cos(ta) * 10, p[1] + Math.sin(ta) * 10]; let d = `M${f1(p[0])} ${f1(p[1])}Q${f1(c0[0])} ${f1(c0[1])} `; const cs = []; for (let k = 0; k <= 10; k++) { const aa = ta + side * k * .55, rad = 9 - k * .7; cs.push([c0[0] + Math.cos(aa) * rad + Math.cos(ta) * 6, c0[1] + Math.sin(aa) * rad + Math.sin(ta) * 6]); } d += cs.map(q => f1(q[0]) + ' ' + f1(q[1])).join(' '); back += `<path d="${d}" fill="none" stroke="${IV}" stroke-width="1.3" stroke-linecap="round"/>`; }
    }
    return back + front;
  }
  function palace(W, H) {
    const r = rng(41), IV = '#ece6d6', GOLD = '#c9a45c', INK = '#15120e', tx = W - 300, base = 404;
    let s = `<defs><radialGradient id="pg"><stop offset="0" stop-color="#f4e7c4" stop-opacity=".34"/><stop offset="1" stop-color="#f4e7c4" stop-opacity="0"/></radialGradient>
      <radialGradient id="pm"><stop offset="0" stop-color="#fff4d8" stop-opacity=".9"/><stop offset="1" stop-color="#fff4d8" stop-opacity="0"/></radialGradient>
      <linearGradient id="iv" x1="0" x2="1"><stop offset="0" stop-color="#bdb6a5"/><stop offset=".35" stop-color="#f4efe3"/><stop offset=".7" stop-color="#e4dece"/><stop offset="1" stop-color="#a59e8e"/></linearGradient>
      <linearGradient id="cush" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#d22b47"/><stop offset="1" stop-color="#7e0d21"/></linearGradient></defs>`;
    s += `<ellipse cx="${tx}" cy="190" rx="470" ry="330" fill="url(#pg)"/>`;
    s += `<g transform="translate(${tx} 18) scale(.74) translate(${-tx} -18)">`;
    // dais: three worn steps
    for (let k = 2; k >= 0; k--) { const w = 150 + k * 26, y = base + k * 15; s += `<path d="${poly([[tx - w, y], [tx + w, y], [tx + w + 4, y + 15], [tx - w - 4, y + 15]], r, .6)}" fill="url(#iv)" stroke="${INK}" stroke-width="1"/>` + ink([[tx - w + 4, y + 4], [tx + w - 4, y + 4]], r, GOLD, .9, .6); }
    for (let i = 0; i < 26; i++) { const hx = tx - 170 + i * 13 + rr(-2, 2, r); s += `<path d="M${f1(hx)} ${base + 32}l${f1(rr(4, 7, r))} ${f1(rr(10, 13, r))}" stroke="${INK}" stroke-width=".6" opacity=".35"/>`; }
    // the high back: rounded shoulders rising to a pointed crest
    const back = [[tx - 74, 300], [tx - 78, 170], [tx - 70, 116], [tx - 46, 92], [tx - 30, 70], [tx - 14, 44], [tx, 18], [tx + 14, 44], [tx + 30, 70], [tx + 46, 92], [tx + 70, 116], [tx + 78, 170], [tx + 74, 300]];
    s += `<path d="${inkPath(back, r, .6, true)}" fill="url(#iv)"/>` + ink(back, r, INK, 1.4, .95, true);
    const inner = back.slice(1, -1).map(([x, y]) => [tx + (x - tx) * .74, y + 22]);
    s += ink(inner.concat([[tx + 54, 296], [tx - 54, 296]]), r, GOLD, 1.5, .9, true);
    // carved rays fanning from an empty oval
    s += `<ellipse cx="${tx}" cy="150" rx="18" ry="26" fill="none" stroke="${GOLD}" stroke-width="1.6"/>`;
    for (let i = 0; i < 11; i++) { const a = -Math.PI + .25 + i * (Math.PI - .5) / 10; s += ink([[tx + Math.cos(a) * 26, 150 + Math.sin(a) * 34], [tx + Math.cos(a) * 44, 150 + Math.sin(a) * 58]], r, GOLD, .9, .7); }
    for (let i = 0; i < 18; i++) { const hy = 130 + i * 9; s += `<path d="M${tx + 58} ${hy}l10 6" stroke="${INK}" stroke-width=".6" opacity=".35"/>`; }
    // arms ending in scrolls
    for (const sd of [-1, 1]) {
      const arm = [[tx + sd * 74, 262], [tx + sd * 98, 256], [tx + sd * 112, 270], [tx + sd * 104, 284], [tx + sd * 92, 280]];
      s += `<path d="${inkPath([[tx + sd * 74, 252], [tx + sd * 104, 248], [tx + sd * 118, 270], [tx + sd * 106, 292], [tx + sd * 74, 300]], r, .5, true)}" fill="url(#iv)"/>` + ink([[tx + sd * 74, 252], [tx + sd * 104, 248], [tx + sd * 118, 270], [tx + sd * 106, 292], [tx + sd * 74, 300]], r, INK, 1.2, .9, true) + ink(arm, r, GOLD, 1.2, .9);
    }
    // seat, red cushion, legs with ball feet
    s += `<path d="${poly([[tx - 92, 300], [tx + 92, 300], [tx + 98, 322], [tx - 98, 322]], r, .6)}" fill="url(#iv)" stroke="${INK}" stroke-width="1.2"/>`;
    s += `<path d="${inkPath([[tx - 78, 300], [tx - 60, 284], [tx, 280], [tx + 60, 284], [tx + 78, 300], [tx, 306]], r, .6, true)}" fill="url(#cush)" stroke="${INK}" stroke-width="1"/>` + ink([[tx - 40, 292], [tx + 30, 290]], r, '#ff8a9c', .7, .6);
    for (const sd of [-1, 1]) { s += `<path d="${poly([[tx + sd * 82, 322], [tx + sd * 96, 322], [tx + sd * 92, base - 8], [tx + sd * 84, base - 8]], r, .5)}" fill="url(#iv)" stroke="${INK}" stroke-width="1"/><circle cx="${tx + sd * 88}" cy="${base - 4}" r="7" fill="${GOLD}" stroke="${INK}" stroke-width="1"/>`; }
    s += ink([[tx - 96, 330], [tx + 96, 330]], r, GOLD, 1.2, .8);
    // finials: a small crown of points on the crest, gilded balls on the shoulders
    s += `<path d="${poly([[tx - 10, 26], [tx - 16, 2], [tx - 5, 14], [tx, -10], [tx + 5, 14], [tx + 16, 2], [tx + 10, 26]], r, .5)}" fill="${GOLD}" stroke="${INK}" stroke-width="1"/>`;
    for (const sd of [-1, 1]) s += `<circle cx="${tx + sd * 72}" cy="110" r="8" fill="${GOLD}" stroke="${INK}" stroke-width="1"/><path d="M${tx + sd * 72} 102l${sd * 2} -12" stroke="${GOLD}" stroke-width="2.4" stroke-linecap="round"/>`;
    s += '</g>';
    // vines: one hangs from the top edge and wraps the throne's right shoulder, one climbs the dais, one trails along the top
    const T = (x, y) => [tx + (x - tx) * .74, 18 + (y - 18) * .74];
    s += thornVine([[W + 10, 6], [W - 70, 46], T(tx + 130, 70), T(tx + 96, 140), T(tx + 118, 210), T(tx + 80, 262), T(tx + 128, 330), T(tx + 190, 400)], r, {w: 8});
    s += thornVine([T(tx - 210, 452), T(tx - 176, 380), T(tx - 118, 340), T(tx - 140, 278), T(tx - 96, 232), T(tx - 124, 180), T(tx - 76, 140)], r, {w: 7});
    s += thornVine([[W - 660, -8], [W - 580, 34], [W - 530, 22], [W - 480, 54], [W - 440, 44]], r, {w: 5});
    for (let i = 0; i < 26; i++) { const x = f1(rr(W * .38, W, r)), y = f1(rr(0, H * .7, r)), k = rr(.8, 2.2, r); s += `<circle cx="${x}" cy="${y}" r="${f1(k * 3.5)}" fill="url(#pm)" opacity="${f1(rr(.2, .5, r) * 100) / 100}"/><circle cx="${x}" cy="${y}" r="${f1(k * .7)}" fill="#fff2cf"/>`; }
    s += `<path d="M${tx - 150} 318C${tx - 230} 342 ${tx - 320} 296 ${tx - 420} 320S${tx - 500} 330 ${tx - 540} 306" fill="none" stroke="${RED}" stroke-width="1.4"/>`;
    return s;
  }

  /* ------------------------------------------------------------------ Lace (Lace / Lost Lace) */
  function fan(t, cx, cy, Rr, torn, seed = 21) {
    const r = rng(seed), col = t === 'silk' ? '#c49aa3' : '#8e7189', fill = t === 'silk' ? '#fff' : '#1a1019';
    const a0 = Math.PI * .5, a1 = Math.PI * 1.02, spokes = 13, rings = [.22, .4, .58, .76, .92];
    const P = (q, a) => f1(cx + Math.cos(a) * q) + ' ' + f1(cy + Math.sin(a) * q), Pa = (q, a) => [cx + Math.cos(a) * q, cy + Math.sin(a) * q];
    let s = `<g fill="none" stroke="${col}" stroke-linecap="round">`, ichor = '';
    for (let k = 0; k < rings.length; k++) for (let i = 0; i < spokes; i++) {
      if (torn && k > 1 && r() < .32) { const m = Pa(Rr * (rings[k] - .05), a0 + (i + .5) / spokes * (a1 - a0)); ichor += `<path d="${tendril(m, [m[0] + rr(-10, 10, r), m[1] + 40], [m[0] + rr(-20, 20, r), m[1] + 90], [m[0] + rr(-30, 30, r), m[1] + rr(120, 220, r)], rr(10, 22, r), 0)}" fill="#000"/>`; continue; }
      const aa = a0 + i / spokes * (a1 - a0), ab = a0 + (i + 1) / spokes * (a1 - a0), am = (aa + ab) / 2, ri = Rr * (k ? rings[k - 1] : .05), ro = Rr * rings[k];
      s += `<path d="M${P(ri, aa)}L${P(ro, aa)}Q${P(ro * 1.08, am)} ${P(ro, ab)}L${P(ri, ab)}" stroke-width="${k === rings.length - 1 ? 1.6 : 1}" opacity="${f1(.55 + k * .1)}"/>`;
      const h = Pa((ri + ro) / 2, am); s += `<circle cx="${f1(h[0])}" cy="${f1(h[1])}" r="${f1((ro - ri) * .16)}"/>`;
      if (k % 2) s += `<path d="M${P(ri + (ro - ri) * .2, aa)}Q${P((ri + ro) / 2, am)} ${P(ri + (ro - ri) * .2, ab)}" stroke-width=".8" opacity=".6"/>`;
    }
    for (let i = 0; i <= spokes * 3; i++) { const a = a0 + i / (spokes * 3) * (a1 - a0), p = Pa(Rr * .99, a); if (torn && r() < .3) continue; s += `<circle cx="${f1(p[0])}" cy="${f1(p[1])}" r="4"/>`; }
    return `<path d="M${cx} ${cy}L${P(Rr, a0)}A${Rr} ${Rr} 0 0 1 ${P(Rr, a1)}Z" fill="${fill}" opacity="${t === 'silk' ? .7 : .6}"/>` + s + '</g>' + ichor;
  }
  function rapier(x1, y1, x2, y2, broken, t) { const a = Math.atan2(y2 - y1, x2 - x1) * 180 / Math.PI, L = Math.hypot(x2 - x1, y2 - y1), Lb = broken ? L * .62 : L, metal = t === 'silk' ? '#9a8f95' : '#cfc6d0', red = t === 'silk' ? RED : '#d63452';
    return `<g transform="translate(${f1(x1)} ${f1(y1)}) rotate(${f1(a)})"><path d="M0-2L${f1(Lb)}-1${broken ? `L${f1(Lb + 6)} 3L${f1(Lb - 4)} 2` : `L${f1(Lb + 10)} 0`}L${f1(Lb)} 1L0 2Z" fill="${metal}"/><path d="M-6-16Q-22 0-6 16" fill="none" stroke="${red}" stroke-width="2.4"/><rect x="-34" y="-3" width="28" height="6" rx="3" fill="${t === 'silk' ? '#5a3a40' : '#2a1b28'}"/><circle cx="-38" r="5" fill="${red}"/></g>`; }
  const enDefs = id => `<defs><radialGradient id="${id}ros" cx=".35" cy=".3"><stop offset="0" stop-color="#fffdf6"/><stop offset=".6" stop-color="#efe2c8"/><stop offset="1" stop-color="#c9ad86"/></radialGradient>
    <radialGradient id="${id}rosv" cx=".35" cy=".3"><stop offset="0" stop-color="#f1e8dc"/><stop offset=".6" stop-color="#9c8a79"/><stop offset="1" stop-color="#3d3029"/></radialGradient>
    <radialGradient id="${id}rosred" cx=".35" cy=".3"><stop offset="0" stop-color="#e89a95"/><stop offset=".55" stop-color="#b84a4f"/><stop offset="1" stop-color="#6e2329"/></radialGradient>
    <radialGradient id="${id}rosredv" cx=".35" cy=".3"><stop offset="0" stop-color="#d67876"/><stop offset=".55" stop-color="#8c2e34"/><stop offset="1" stop-color="#3b1116"/></radialGradient></defs>`;
  function encajeBg(t, W, H) {
    let s = enDefs('en') + fan(t, W + 10, -20, Math.min(400, W * .34), t === 'void');
    const q = u => { const a = [W - 700, -16], b = [W - 400, 440], c = [W + 30, -16], v = 1 - u; return [v * v * a[0] + 2 * v * u * b[0] + u * u * c[0], v * v * a[1] + 2 * v * u * b[1] + u * u * c[1]]; };
    const N = 56, gap = t === 'void' ? [30, 34] : null, cord = t === 'silk' ? '#a07e60' : '#6d5a66'; let d1 = '', d2 = '';
    for (let i = 0; i <= N; i++) { const [x, y] = q(i / N), pt = f1(x) + ' ' + f1(y); if (gap && i > gap[0]) { if (i >= gap[1]) d2 += (d2 ? 'L' : 'M') + pt; } else d1 += (d1 ? 'L' : 'M') + pt; }
    s += `<path d="${d1}" fill="none" stroke="${cord}" stroke-width="1.2"/>${d2 ? `<path d="${d2}" fill="none" stroke="${cord}" stroke-width="1.2"/>` : ''}`;
    for (let i = 0; i <= N; i++) { let [x, y] = q(i / N); if (gap && i > gap[0] && i < gap[1]) { y += 60 + (i - gap[0]) * 40; x += (i - gap[0]) * 6; }
      const big = i % 7 === 0; s += `<circle cx="${f1(x)}" cy="${f1(y)}" r="${big ? 7 : 4.2}" fill="url(#${big ? (t === 'silk' ? 'enros' : 'enrosv') : (t === 'silk' ? 'enrosred' : 'enrosredv')})" stroke="${big ? (t === 'silk' ? '#b9967a' : '#4a3a46') : (t === 'silk' ? '#8c3138' : '#571e26')}" stroke-width=".7"/>${big ? `<circle cx="${f1(x - 2)}" cy="${f1(y - 2.4)}" r="1.8" fill="#fff" opacity=".8"/>` : ''}`; }
    s += rapier(W - 600, 250, W - 150, 50, t === 'void', t);
    return s;
  }

  /* ------------------------------------------------------------------ Corsair (Captain Blueblood / Plasmidia) */
  function compass(cx, cy, q, col) { let s = `<g fill="none" stroke="${col}"><circle cx="${cx}" cy="${cy}" r="${q}" stroke-width="1.2"/><circle cx="${cx}" cy="${cy}" r="${f1(q * .82)}" stroke-width=".8" stroke-dasharray="2 4"/></g>`;
    for (let i = 0; i < 8; i++) { const a = i * Math.PI / 4, l = i % 2 ? q * .55 : q * .95, w = q * .1; s += `<path d="M${cx} ${cy}L${f1(cx + Math.cos(a + 1.57) * w)} ${f1(cy + Math.sin(a + 1.57) * w)}L${f1(cx + Math.cos(a) * l)} ${f1(cy + Math.sin(a) * l)}Z" fill="${col}" opacity="${i % 2 ? .45 : .8}"/>`; } return s; }
  /* Hand-inked helpers: lines wander a little and strokes are drawn twice, slightly offset,
     the way a pen line is never perfectly clean. Seeded, so every render is identical. */
  function inkPath(pts, r, amp = 1.2, closed = false) {
    const P = pts.map(([x, y]) => [x + rr(-amp, amp, r), y + rr(-amp, amp, r)]);
    if (closed) P.push(P[0], P[1]);
    let d = `M${f1(P[0][0])} ${f1(P[0][1])}`;
    for (let i = 1; i < P.length - (closed ? 1 : 0); i++) {
      const p0 = P[i - 1], p1 = P[i], p2 = P[i + 1] || p1, m = [(p1[0] + p2[0]) / 2, (p1[1] + p2[1]) / 2];
      d += i === P.length - 1 ? `L${f1(p1[0])} ${f1(p1[1])}` : `Q${f1(p1[0])} ${f1(p1[1])} ${f1(m[0])} ${f1(m[1])}`;
    }
    return d + (closed ? 'Z' : '');
  }
  const poly = (pts, r, amp = .8) => 'M' + pts.map(([x, y]) => f1(x + rr(-amp, amp, r)) + ' ' + f1(y + rr(-amp, amp, r))).join('L') + 'Z';
  const ink = (pts, r, col, w, op = 1, closed = false) => `<path d="${inkPath(pts, r, 1, closed)}" fill="none" stroke="${col}" stroke-width="${w}" stroke-linecap="round" stroke-linejoin="round" opacity="${op}"/><path d="${inkPath(pts, r, 1.4, closed)}" fill="none" stroke="${col}" stroke-width="${f1(w * .45)}" stroke-linecap="round" opacity="${f1(op * .55 * 100) / 100}"/>`;
  const sag = (a, b, depth, n = 8) => [...Array(n + 1)].map((_, i) => { const t = i / n; return [a[0] + (b[0] - a[0]) * t, a[1] + (b[1] - a[1]) * t + Math.sin(t * Math.PI) * depth]; });
  // A small two-masted ship in pen and flat wash, bow to the left. Few strokes on purpose.
  function ship(x, y, k, seed = 31) {
    const r = rng(seed), INK = '#2b2620', WOOD = '#4a3426', SAIL = '#f3ebdb';
    let g = `<g transform="translate(${f1(x)} ${f1(y)}) scale(${k})" stroke-linecap="round" stroke-linejoin="round">`;
    // hull
    const hull = [[-150, -26], [-110, -6], [-20, 4], [80, 0], [130, -10], [146, -44], [118, -40], [60, -30], [-60, -28], [-130, -34]];
    g += `<path d="${inkPath(hull, r, .7, true)}" fill="${WOOD}" stroke="${INK}" stroke-width="1.6"/>`;
    g += ink([[-120, -16], [-20, -8], [90, -12], [134, -24]], r, '#2a1d15', 1, .6);
    [-60, -20, 20, 60].forEach(gx => { g += `<rect x="${gx}" y="-22" width="7" height="6" rx="1" fill="#e8d9b8" opacity=".8"/>`; });
    // two masts, a bowsprit
    const m1 = [-40, -28, -42, -170], m2 = [50, -28, 52, -150];
    for (const m of [m1, m2]) g += ink([[m[0], m[1]], [m[2], m[3]]], r, '#241b14', 2.6, 1);
    g += ink([[-140, -32], [-190, -60]], r, '#241b14', 2, 1);
    // sails: one square sail per mast plus a jib, flat colour, single seam
    const sq = (cx, top, w, h) => { const P = [[cx - w, top], [cx + w, top + 2], [cx + w + 8, top + h * .5], [cx + w, top + h], [cx - w, top + h - 2], [cx - w + 6, top + h * .5]];
      return `<path d="${inkPath(P, r, .9, true)}" fill="${SAIL}" stroke="${INK}" stroke-width="1.3"/>` + ink([[cx + 3, top + 4], [cx + 7, top + h * .5], [cx + 3, top + h - 4]], r, '#9c8b70', .7, .7); };
    g += `<path d="M-186 -58L-90 -124L-108 -38Z" fill="${SAIL}" stroke="${INK}" stroke-width="1.2"/>`;
    g += sq(-41, -150, 34, 52) + sq(-41, -92, 40, 52) + sq(51, -132, 30, 46) + sq(51, -80, 36, 44);
    // a single stay from bowsprit to masthead to masthead
    g += ink(sag([-190, -60], [m1[2], m1[3]], 5, 6), r, INK, .7, .7) + ink(sag([m1[2], m1[3]], [m2[2], m2[3]], 4, 6), r, INK, .7, .7);
    // red pennant streaming from the main
    g += `<path d="${inkPath([[m1[2], m1[3]], [m1[2] + 26, m1[3] - 5], [m1[2] + 52, m1[3] + 1], [m1[2] + 26, m1[3] + 7], [m1[2], m1[3] + 8]], r, .5, true)}" fill="${RED}"/>`;
    return g + '</g>';
  }
  // Old-chart sea: a few long, thin, slightly wavering lines that fade out to the sides.
  function sea(cx, y, width, rows, seed, col) {
    const r = rng(seed); let s = '';
    for (let k = 0; k < rows; k++) { const w = width * (1 - k * .16) * rr(.85, 1.05, r), x0 = cx - w / 2 + rr(-20, 20, r), yy = y + k * 7;
      const pts = []; for (let i = 0; i <= 8; i++) pts.push([x0 + w * i / 8, yy + rr(-.8, .8, r)]);
      s += `<path d="${inkPath(pts, r, .4)}" fill="none" stroke="${col}" stroke-width="${f1(1.1 - k * .12)}" opacity="${f1((.55 - k * .08) * 100) / 100}"/>`; }
    return s;
  }
  function helm(cx, cy, q, wood, brass) { let g = `<g transform="translate(${cx} ${cy})">`;
    for (let i = 0; i < 8; i++) { const a = i * Math.PI / 4; g += `<line x1="0" y1="0" x2="${f1(Math.cos(a) * q * 1.32)}" y2="${f1(Math.sin(a) * q * 1.32)}" stroke="${wood}" stroke-width="${f1(q * .1)}" stroke-linecap="round"/><circle cx="${f1(Math.cos(a) * q * 1.36)}" cy="${f1(Math.sin(a) * q * 1.36)}" r="${f1(q * .08)}" fill="${wood}"/>`; }
    return g + `<circle r="${q}" fill="none" stroke="${wood}" stroke-width="${f1(q * .16)}"/><circle r="${f1(q * .82)}" fill="none" stroke="${brass}" stroke-width="${f1(q * .03)}"/><circle r="${f1(q * .22)}" fill="${wood}"/><circle r="${f1(q * .12)}" fill="${brass}"/></g>`; }
  const saDefs = id => `<defs><radialGradient id="${id}cell"><stop offset="0" stop-color="#fff"/><stop offset=".25" stop-color="#bff3ff" stop-opacity=".95"/><stop offset=".55" stop-color="#36c2ff" stop-opacity=".55"/><stop offset=".8" stop-color="#1477c4" stop-opacity=".18"/><stop offset="1" stop-color="#0a3d5c" stop-opacity="0"/></radialGradient>
    <linearGradient id="${id}fade" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#f1ede6" stop-opacity=".9"/><stop offset="1" stop-color="#f1ede6" stop-opacity="0"/></linearGradient>
    <radialGradient id="${id}glow"><stop offset="0" stop-color="#2fb6ff" stop-opacity=".5"/><stop offset=".5" stop-color="#1062a8" stop-opacity=".2"/><stop offset="1" stop-color="#021025" stop-opacity="0"/></radialGradient></defs>`;
  function lifeblood(id, x, y, q, op, r) { const pts = [...Array(8)].map((_, k) => { const a = k / 8 * Math.PI * 2, m = q * rr(.82, 1.15, r); return [Math.cos(a) * m, Math.sin(a) * m]; });
    const mid = (a, b) => f1((a[0] + b[0]) / 2) + ' ' + f1((a[1] + b[1]) / 2);
    const d = 'M' + mid(pts[7], pts[0]) + pts.map((p, k) => `Q${f1(p[0])} ${f1(p[1])} ${mid(p, pts[(k + 1) % 8])}`).join('') + 'Z';
    return `<g transform="translate(${f1(x)} ${f1(y)})"><path d="${d}" fill="url(#${id}cell)" stroke="#8fe6ff" stroke-opacity=".55" opacity="${f1(op * 100) / 100}"/><circle cx="${f1(q * .12)}" cy="${f1(-q * .1)}" r="${f1(q * .2)}" fill="#fff" opacity=".85"/></g>`; }
  function sangreBg(t, W, H) {
    const r = rng(13); let s = saDefs('sa');
    if (t === 'silk') {
      s += `<g stroke="#7a6a52" stroke-width=".6" opacity=".14">${[...Array(Math.ceil(W / 90) + 1)].map((_, i) => `<line x1="${i * 90}" y1="0" x2="${i * 90}" y2="${H}"/>`).join('')}${[...Array(Math.ceil(H / 90) + 1)].map((_, i) => `<line x1="0" y1="${i * 90}" x2="${W}" y2="${i * 90}"/>`).join('')}</g>`;
      s += `<g stroke="#7a6a52" stroke-width=".7" opacity=".18">${[...Array(16)].map((_, i) => { const a = i * Math.PI / 8; return `<line x1="${W - 300}" y1="${H - 220}" x2="${f1(W - 300 + Math.cos(a) * 1400)}" y2="${f1(H - 220 + Math.sin(a) * 1400)}"/>`; }).join('')}</g>`;
      s += compass(W - 300, H - 220, 70, '#a9813f');
      s += `<path d="M${f1(W * .38)} ${H - 60}C${f1(W * .5)} ${H - 180} ${f1(W * .6)} ${H - 40} ${f1(W * .7)} ${H - 150}S${W - 420} ${H - 330} ${W - 520} ${H - 380}" fill="none" stroke="${RED}" stroke-width="2" stroke-dasharray="2 7" stroke-linecap="round" opacity=".6"/>`;
      s += `<g stroke="${RED}" stroke-width="3.5" stroke-linecap="round" opacity=".7"><line x1="${W - 535}" y1="${H - 395}" x2="${W - 505}" y2="${H - 365}"/><line x1="${W - 505}" y1="${H - 395}" x2="${W - 535}" y2="${H - 365}"/></g>`;
      s += `<g opacity=".3">${helm(W - 70, 70, 120, '#6b4a26', '#b8893b')}</g>`;
      s += `<g class="static-sea">${ship(W - 300, 236, .9)}${sea(W - 300, 242, 420, 5, 9, '#1f3550')}</g>`;
      s += `<g stroke="#8f6a31" stroke-width="1.6" fill="none" opacity=".5">${[...Array(6)].map((_, i) => `<path d="M${W - 10 - i * 26} -5Q${W - 40 - i * 30} ${60 + i * 8} ${W - 10 - i * 40} ${120 + i * 10}"/>`).join('')}${[...Array(4)].map((_, i) => `<path d="M${W - 170} ${30 + i * 26}Q${W - 90} ${50 + i * 30} ${W - 5} ${24 + i * 26}"/>`).join('')}</g>`;
      s += sea(W - 300, H - 150, 420, 6, 12, '#1f3550');
    } else {
      // Concept 3 refined: subtle Plasmalax / Lifeblood Creature glowing eyes top-right (no tentacles),
      // plus truly glowing Design-5 "Doble Ala Etérea" Lifeblood butterflies using real feGaussianBlur bloom.
      const ex = W - 260, ey = 132;
      s += `<defs>
        <filter id="sabloomW" x="-150%" y="-150%" width="400%" height="400%"><feGaussianBlur stdDeviation="11" result="b"/><feMerge><feMergeNode in="b"/><feMergeNode in="b"/><feMergeNode in="SourceGraphic"/></feMerge></filter>
        <filter id="sabloomT" x="-120%" y="-120%" width="340%" height="340%"><feGaussianBlur stdDeviation="3.8" result="b"/><feMerge><feMergeNode in="b"/><feMergeNode in="SourceGraphic"/></feMerge></filter>
        <radialGradient id="sawg1" cx=".5" cy=".45" r=".6"><stop offset="0" stop-color="#ffffff"/><stop offset=".35" stop-color="#c4f6ff"/><stop offset=".75" stop-color="#35c4ff"/><stop offset="1" stop-color="#0d6ec9" stop-opacity=".85"/></radialGradient>
        <linearGradient id="sawg2" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#f2feff"/><stop offset=".45" stop-color="#6ce0ff"/><stop offset="1" stop-color="#1478dc"/></linearGradient>
      </defs>`;
      const eye = (x, y, rx, ry, rot = 0, op = .95) => `<g opacity="${op}">
        <ellipse cx="${f1(x)}" cy="${f1(y)}" rx="${f1(rx * 1.1)}" ry="${f1(ry * 1.1)}" transform="rotate(${rot} ${f1(x)} ${f1(y)})" fill="#3ac8ff" filter="url(#sabloomW)" opacity=".8"/>
        <ellipse cx="${f1(x)}" cy="${f1(y)}" rx="${f1(rx)}" ry="${f1(ry)}" transform="rotate(${rot} ${f1(x)} ${f1(y)})" fill="#dff9ff" filter="url(#sabloomT)"/>
        <ellipse cx="${f1(x - rx * .2)}" cy="${f1(y - ry * .2)}" rx="${f1(rx * .42)}" ry="${f1(ry * .38)}" transform="rotate(${rot} ${f1(x - rx * .2)} ${f1(y - ry * .2)})" fill="#ffffff"/>
      </g>`;
      const bfly = (x, y, k, rot = 0, op = .95) => `<g transform="translate(${f1(x)} ${f1(y)}) rotate(${rot}) scale(${k})" opacity="${op}">
        <g filter="url(#sabloomW)" opacity=".88">
          <path d="M0 -1 C-12 -16, -28 -8, -22 6 C-16 14, -6 10, 0 4Z" fill="#29c2ff"/>
          <path d="M0 -1 C12 -16, 28 -8, 22 6 C16 14, 6 10, 0 4Z" fill="#29c2ff"/>
          <path d="M0 3 C-7 10, -14 19, -5 21 C0 22, 0 12, 0 5Z" fill="#1788e6"/>
          <path d="M0 3 C7 10, 14 19, 5 21 C0 22, 0 12, 0 5Z" fill="#1788e6"/>
        </g>
        <g filter="url(#sabloomT)">
          <path d="M0 -1 C-12 -16, -28 -8, -22 6 C-16 14, -6 10, 0 4Z" fill="url(#sawg1)" stroke="#e6fcff" stroke-width=".6"/>
          <path d="M0 -1 C12 -16, 28 -8, 22 6 C16 14, 6 10, 0 4Z" fill="url(#sawg1)" stroke="#e6fcff" stroke-width=".6"/>
          <path d="M0 3 C-7 10, -14 19, -5 21 C0 22, 0 12, 0 5Z" fill="url(#sawg2)"/>
          <path d="M0 3 C7 10, 14 19, 5 21 C0 22, 0 12, 0 5Z" fill="url(#sawg2)"/>
          <ellipse cx="-11" cy="-2" rx="3.4" ry="2.2" transform="rotate(-24 -11 -2)" fill="#fff" opacity=".9"/>
          <ellipse cx="11" cy="-2" rx="3.4" ry="2.2" transform="rotate(24 11 -2)" fill="#fff" opacity=".9"/>
          <ellipse cx="0" cy="4" rx="1.7" ry="5.4" fill="#fff"/>
        </g>
        <g fill="#dff9ff" filter="url(#sabloomT)">
          <circle cx="-22" cy="14" r="1.2"/><circle cx="-27" cy="6" r=".8"/><circle cx="24" cy="13" r="1"/><circle cx="6" cy="25" r="1.1"/>
        </g>
      </g>`;
      // Large atmospheric blue glow top-right & soft secondary bottom-right bloom
      s += `<ellipse cx="${ex}" cy="${ey}" rx="540" ry="310" fill="url(#saglow)"/>`;
      s += `<ellipse cx="${W - 140}" cy="${H - 120}" rx="340" ry="220" fill="url(#saglow)" opacity=".45"/>`;
      // Subtle Plasmalax / Lifeblood Creature dome shadow & asymmetric cluster of many glowing eyes (inspired by reference)
      s += `<path d="M${ex - 190} 360 C${ex - 165} 185, ${ex - 95} 88, ${ex} 88 C${ex + 95} 88, ${ex + 165} 185, ${ex + 190} 360Z" fill="#04101f" opacity=".56"/>`;
      // Main large eyes + cascading smaller glowing eyes
      s += eye(ex - 42, ey + 6, 13.5, 19.5, -10, .98) +
        eye(ex + 22, ey - 2, 10.5, 14.5, 8, .94) +
        eye(ex + 62, ey + 14, 7.8, 10.2, 14, .88) +
        eye(ex - 8, ey + 36, 7.2, 9.2, -4, .86) +
        eye(ex - 72, ey + 42, 6.2, 8.0, -16, .82) +
        eye(ex + 34, ey + 46, 5.8, 7.4, 10, .82) +
        eye(ex + 88, ey + 48, 4.8, 6.2, 18, .76) +
        eye(ex - 36, ey + 68, 5.0, 6.4, -8, .78) +
        eye(ex + 14, ey + 74, 4.4, 5.6, 6, .74) +
        eye(ex + 64, ey + 78, 4.0, 5.0, 12, .72) +
        eye(ex - 12, ey - 24, 5.5, 7.0, -6, .76) +
        eye(ex + 46, ey - 22, 4.2, 5.2, 12, .68) +
        eye(ex - 58, ey - 16, 4.0, 5.0, -14, .66) +
        eye(ex + 18, ey + 108, 3.6, 4.6, 4, .62);
      // Scattered glowing Lifeblood butterflies (kept clear of left text)
      const B = [
        [W - 470, 96, 1.15, -18, .92],
        [W - 110, 94, 0.92, 16, .88],
        [W - 390, 232, 0.95, 12, .82],
        [W - 160, 290, 1.08, -22, .84],
        [W - 580, 340, 0.78, -10, .68],
        [W - 280, 445, 0.9, 18, .76],
        [W - 105, 535, 1.02, -14, .8],
        [W - 460, 580, 0.82, 14, .68],
        [W - 220, 690, 0.88, -18, .72],
      ];
      // Delicate glowing cyan veins/vines linking the butterflies together
      const links = [
        [0, 2], [2, 3], [1, 3], [2, 4], [3, 5], [4, 5], [5, 6], [5, 7], [6, 8], [7, 8]
      ];
      s += `<g fill="none" stroke-linecap="round">`;
      for (const [i, j] of links) {
        const a = B[i], b = B[j];
        const mx = (a[0] + b[0]) / 2 + (i % 2 ? 26 : -26);
        const my = (a[1] + b[1]) / 2 - 18;
        s += `<path d="M${a[0]} ${a[1]} Q${f1(mx)} ${f1(my)} ${b[0]} ${b[1]}" stroke="#1d8be0" stroke-width="4" opacity=".14"/>`;
        s += `<path d="M${a[0]} ${a[1]} Q${f1(mx)} ${f1(my)} ${b[0]} ${b[1]}" stroke="#6cd8ff" stroke-width="1.15" opacity=".48"/>`;
      }
      s += `</g>`;
      // Subtle ambient spores
      for (let i = 0; i < 32; i++) s += `<circle cx="${f1(rr(W * .38, W, r))}" cy="${f1(rr(0, H, r))}" r="${f1(rr(1, 2.8, r))}" fill="#b8f2ff" opacity="${f1(rr(.18, .58, r) * 100) / 100}"/>`;
      // Draw glowing butterflies on top of the veins
      for (const [x, y, k, rot, op] of B) s += bfly(x, y, k, rot, op);
    }
    return s;
  }


  /* ------------------------------------------------------------------ shared bits for Grimm / Eclipse */
  const gradR = (id, stops) => `<radialGradient id="${id}">${stops.map(([o, c, a]) => `<stop offset="${o}" stop-color="${c}" stop-opacity="${a}"/>`).join('')}</radialGradient>`;
  const gradL = (id, x2, y2, stops) => `<linearGradient id="${id}" x1="0" y1="0" x2="${x2}" y2="${y2}">${stops.map(([o, c]) => `<stop offset="${o}" stop-color="${c}"/>`).join('')}</linearGradient>`;
  const flameD = (x, y, h, w, sw, r) => { const a = rr(-.3, .3, r); return `M${f1(x - w)} ${f1(y)}C${f1(x - w)} ${f1(y - h * .45)} ${f1(x + sw - w * .2)} ${f1(y - h * .6)} ${f1(x + sw)} ${f1(y - h)}C${f1(x + sw * .4 + w * .5)} ${f1(y - h * .55 + a * 10)} ${f1(x + w)} ${f1(y - h * .35)} ${f1(x + w)} ${f1(y)}Z`; };
  const glints = (r, W, H, n, col, id) => { let s = ''; for (let i = 0; i < n; i++) { const x = f1(rr(W * .4, W, r)), y = f1(rr(0, H * .75, r)), k = rr(.6, 2, r); s += `<circle cx="${x}" cy="${y}" r="${f1(k * 3.5)}" fill="url(#${id})" opacity="${f1(rr(.25, .6, r) * 100) / 100}"/><circle cx="${x}" cy="${y}" r="${f1(k * .7)}" fill="${col}"/>`; } return s; };

  /* ------------------------------------------------------------------ Grimm: the scarlet cloak */
  // Silk: layered red-and-black drapery with the troupe master's spiky hem sweeping in from the corner.
  // Void: the same drapery catches fire and pairs of red eyes open in its folds.
  function grimmBg(t, W, H) {
    const r = rng(222), SCAR = '#e01f3d', BLK = '#140b0d';
    let s = `<defs>${gradR('gsp' + t, [[0, '#ff6a3d', .9], [1, '#ff6a3d', 0]])}${gradR('gglow' + t, [[0, SCAR, .5], [1, SCAR, 0]])}
      ${gradL('gc1' + t, 1, 1, t === 'silk' ? [[0, '#7a0a1c'], [.5, '#c8102e'], [1, '#6a0918']] : [[0, '#2a050b'], [.5, '#7e0b1d'], [1, '#22040a']])}${gradL('gc2' + t, 1, 1, [[0, '#0c0607'], [1, '#241316']])}</defs>`;
    // each layer: a sweeping band whose lower edge is cut into uneven points
    const tips = [];
    const layer = (x0, y0, x1, y1, depth, fill, seed) => { const q = rng(seed), n = 16, P = [[W + 30, -20], [x0, -20]];
      for (let i = 0; i <= n; i++) { const u = i / n, x = x0 + (x1 - x0) * u, y = y0 + (y1 - y0) * u + Math.sin(u * Math.PI) * 60, tip = i % 2;
        P.push([x + (tip ? rr(-5, 5, q) : 0), y + (tip ? depth * rr(.7, 1.25, q) : rr(-4, 4, q))]); if (tip && seed !== 3) tips.push(P[P.length - 1]); }
      P.push([W + 30, y1 + 40]); return `<path d="${poly(P, q, .6)}" fill="${fill}" stroke="${t === 'silk' ? BLK : SCAR}" stroke-width="1"/>`; };
    if (t === 'void') s += `<ellipse cx="${W - 300}" cy="160" rx="300" ry="190" fill="url(#gglow${t})"/>`;
    s += layer(W - 720, 40, W + 20, 420, 42, `url(#gc2${t})`, 1) + layer(W - 600, 20, W + 20, 330, 46, `url(#gc1${t})`, 2) + layer(W - 420, -10, W + 20, 220, 38, `url(#gc2${t})`, 3);
    // a few fold lines so the cloth reads as cloth
    for (let k = 0; k < 4; k++) s += ink([[W - 120 - k * 70, -10], [W - 170 - k * 80, 120], [W - 140 - k * 90, 260]], r, t === 'silk' ? '#e2566c' : '#ff3a4f', .8, t === 'silk' ? .3 : .45);
    if (t === 'void') {
      for (const [x, y] of tips) { if (x > W) continue; const h = rr(50, 110, r), w = rr(9, 15, r), sw = rr(-14, 14, r); s += `<path d="${flameD(x, y + 4, h, w, sw, r)}" fill="${SCAR}" opacity=".85"/><path d="${flameD(x, y + 4, h * .55, w * .5, sw * .6, r)}" fill="#ff8a4a" opacity=".9"/>`; }
      for (const [x, y] of [[W - 330, 140], [W - 120, 260], [W - 480, 230]]) s += `<path d="M${x - 14} ${y}Q${x - 7} ${y - 6} ${x - 1} ${y}Q${x - 7} ${y + 2} ${x - 14} ${y}ZM${x + 1} ${y}Q${x + 7} ${y - 6} ${x + 14} ${y}Q${x + 7} ${y + 2} ${x + 1} ${y}Z" fill="#ff3a4f"/>`;
      s += glints(r, W, H, 30, '#ffb27a', 'gsp' + t);
    } else s += glints(r, W, H, 10, '#ffe2b0', 'gsp' + t);
    return s;
  }

  /* ------------------------------------------------------------------ Eclipse: the sun and its shadow */
  // Silk: a great radiant burst with long rays, halo rings and motes of light.
  // Void: an eclipse — a black disc with a pale corona, its rays become reaching tendrils of void.
  function eclipseBg(t, W, H) {
    const r = rng(505), cx = W - 280, cy = 150;
    let s = `<defs>${gradR('esp' + t, [[0, t === 'silk' ? '#fff1c2' : '#ffffff', .9], [1, '#fff', 0]])}${gradR('esun' + t, [[0, '#ffffff', 1], [.25, '#fff4cf', .95], [.55, '#ffd97a', .45], [1, '#ffd97a', 0]])}${gradR('ecor' + t, [[.55, '#000', 1], [.6, '#f4f0ff', .9], [.68, '#b7a8ff', .35], [1, '#000', 0]])}</defs>`;
    if (t === 'silk') {
      for (let i = 0; i < 28; i++) { const a = i / 28 * Math.PI * 2 + rr(-.04, .04, r), L = i % 2 ? rr(260, 380, r) : rr(420, 620, r); s += `<path d="M${cx} ${cy}L${f1(cx + Math.cos(a - .02) * L)} ${f1(cy + Math.sin(a - .02) * L)}L${f1(cx + Math.cos(a + .02) * L)} ${f1(cy + Math.sin(a + .02) * L)}Z" fill="#ffe9a8" opacity="${i % 2 ? .35 : .5}"/>`; }
      s += `<circle cx="${cx}" cy="${cy}" r="240" fill="url(#esun${t})"/>`;
      for (const R of [96, 130, 176]) s += ink([...Array(41)].map((_, i) => { const a = i / 40 * Math.PI * 2; return [cx + Math.cos(a) * R, cy + Math.sin(a) * R]; }), r, '#d4af5f', R === 130 ? 1.4 : .9, .7);
      s += glints(r, W, H, 40, '#fff1c2', 'esp' + t);
    } else {
      for (let i = 0; i < 18; i++) { const a = i / 18 * Math.PI * 2 + rr(-.1, .1, r), L = rr(220, 460, r), P = [];
        for (let k = 0; k <= 8; k++) { const u = k / 8, ww = Math.sin(u * 7 + i) * 18 * u; P.push([cx + Math.cos(a) * (110 + L * u) + Math.cos(a + 1.57) * ww, cy + Math.sin(a) * (110 + L * u) + Math.sin(a + 1.57) * ww]); }
        s += `<path d="${inkPath(P, r, 1.5)}" fill="none" stroke="#000" stroke-width="${f1(rr(10, 22, r))}" stroke-linecap="round"/><path d="${inkPath(P, r, 1)}" fill="none" stroke="#b7a8ff" stroke-width=".8" opacity=".35"/>`; }
      s += `<circle cx="${cx}" cy="${cy}" r="200" fill="url(#ecor${t})"/><circle cx="${cx}" cy="${cy}" r="112" fill="#000" stroke="#f4f0ff" stroke-width="1.4"/>`;
      s += glints(r, W, H, 26, '#ffffff', 'esp' + t);
    }
    return s;
  }

  /* ------------------------------------------------------------------ Painted styles */
  // Their scenes are pictures (web/art/<name>-silk|void|preview.webp) instead of generated SVG.
  // Both themes stay in the page, stacked, so switching between them is instant.
  const ART = {capullo: 'cocoon', acero: 'steel'};
  const artBg = st => ['silk', 'void'].map(t => `<img class="style-art ${t}" src="art/${ART[st]}-${t}.webp" alt="" draggable="false">`).join('');
  // Steel: a snapped blade and its splinters.
  function steelMark(t) {
    const v = t === 'void', lit = v ? '#eaf4ff' : '#ffffff', mid = v ? '#3d4f62' : '#8d9aa4', dark = v ? '#10161e' : '#4e5c67', line = v ? '#c3ced8' : '#3a444d';
    return `<g stroke="${line}" stroke-width="1" stroke-linejoin="round"><path d="M27 3L35 3 29 30 24 34 17 41Z" fill="${lit}"/><path d="M35 3L44 3 39 26 34 25 32 31 29 30Z" fill="${mid}"/><path d="M34 34L43 47 35 42Z" fill="${mid}"/><path d="M27 41L25 56 21 48Z" fill="${dark}"/><path d="M45 33L54 37 46 37Z" fill="${lit}"/><path d="M13 47L7 54 8 48Z" fill="${mid}"/></g>`;
  }
  // Cocoon: an egg of silk, an egg of void.
  function cocoonMark(t) {
    const v = t === 'void', line = v ? '#a9b8fb' : '#6c8792';
    return `<path d="M30 13V2M13 33Q6 38 1 33M47 33Q54 38 59 32" fill="none" stroke="${line}" stroke-width="1.6" stroke-linecap="round"/><ellipse cx="30" cy="32" rx="17" ry="19.5" fill="${v ? '#080a16' : '#fffdf8'}" stroke="${line}" stroke-width="1.5"/><path d="M15.5 23Q30 28 44 21M13.4 30Q30 36 46.6 28M14 37Q30 43 46 35M18.5 44.5Q31 48 42.5 42.5" fill="none" stroke="${line}" stroke-width="1.2" stroke-linecap="round" opacity=".8"/>`;
  }

  /* ------------------------------------------------------------------ public */
  const cur = () => STYLES.includes(document.documentElement.dataset.style) ? document.documentElement.dataset.style : DEFAULT;
  let lastKey = '', shipAnchor = null, keepSea = false;
  const REF_W = 1440, REF_H = 900;
  function layoutShip(bg, resizeCanvas = true) {
    if (!shipAnchor || !bg) return;
    const cw = bg.clientWidth || innerWidth, ch = bg.clientHeight || innerHeight;
    const sc = Math.max(cw / REF_W, ch / REF_H), ox = cw - REF_W * sc;
    const k = .9 * sc, ax = ox + (REF_W - 300) * sc, ay = 236 * sc;
    const left = Math.max(0, Math.round(ax - 380 * k)), top = Math.round(ay - 180 * k), lw = Math.max(1, cw - left), lh = Math.max(1, Math.round(260 * k));
    const el = shipAnchor.el, sh = shipAnchor.ship, cv = shipAnchor.cv;
    el.style.left = left + 'px'; el.style.top = top + 'px'; el.style.width = lw + 'px'; el.style.height = lh + 'px';
    sh.style.left = (ax - left - 200 * k).toFixed(1) + 'px'; sh.style.width = (400 * k).toFixed(1) + 'px'; sh.style.height = (200 * k).toFixed(1) + 'px';
    if (resizeCanvas && (cv.width !== lw || cv.height !== lh)) { cv.width = lw; cv.height = lh; }
    shipAnchor.x = ax - left; shipAnchor.y = ay - top; shipAnchor.k = k; shipAnchor.w = lw; shipAnchor.h = lh;
  }
  function render(force) {
    const root = document.documentElement, st = cur(), t = root.dataset.theme === 'silk' ? 'silk' : 'void';
    const bg = document.getElementById('decoBg'), hero = document.getElementById('heroArt');
    const key = ART[st] ? st : st + t;
    if (ART[st] && key === lastKey && bg && bg.querySelector('.style-art')) { decorateChrome(st, t); return; }
    if (!force && key === lastKey) {
      layoutShip(bg);
      return;
    }
    lastKey = key;
    const BG = {flor: florBg, abismo: abismoBg, aguja: agujaBg, encaje: encajeBg, sangreazul: sangreBg, grimm: grimmBg, eclipse: eclipseBg};
    if (bg && ART[st]) bg.innerHTML = artBg(st);
    else if (bg) bg.innerHTML = `<svg viewBox="0 0 ${REF_W} ${REF_H}" preserveAspectRatio="xMaxYMin slice">${BG[st](t, REF_W, REF_H)}</svg>`;
    // Corsair/Silk: the ship sails on waves drawn by the ambient canvas, so it lives on its own
    // composited layer that the canvas can rock every frame without repainting the background.
    const kept = keepSea && shipAnchor ? shipAnchor : null;
    shipAnchor = null;
    if (kept && bg) { bg.appendChild(kept.el); shipAnchor = kept; layoutShip(bg); }
    else if (bg && st === 'sangreazul' && t === 'silk') {
      const el = document.createElement('div');
      el.className = 'ship-layer';
      el.innerHTML = `<svg class="ship" viewBox="-200 -180 400 200">${ship(0, 0, 1)}</svg><canvas class="swell" width="1" height="1"></canvas>`;
      bg.appendChild(el);
      shipAnchor = {x: 0, y: 0, k: 1, el, ship: el.querySelector('.ship'), cv: el.querySelector('.swell'), w: 1, h: 1};
      layoutShip(bg);
    }
    if (hero) hero.innerHTML = st === 'flor' ? florHero(t) : '';
    decorateChrome(st, t);
  }
  // Styles whose preview is a ready-made picture instead of generated SVG.
  const previewSrc = st => ART[st] ? `art/${ART[st]}-preview.webp` : '';
  // Small preview for the style picker: left half Void, right half Silk.
  function preview(st) {
    const BG = {aguja: agujaBg, encaje: encajeBg, sangreazul: sangreBg, grimm: grimmBg, eclipse: eclipseBg};
    if (BG[st]) {
      const half = (t, x) => `<svg x="${x}" width="160" height="100" viewBox="${1200 - 680} 0 640 400" preserveAspectRatio="xMidYMid slice"><rect x="0" y="0" width="1200" height="800" fill="${{aguja: ['#060608', '#f7f1e8'], encaje: ['#0b070b', '#fbf6f5'], sangreazul: ['#020812', '#f1ede6'], grimm: ['#0b0405', '#f7efe6'], eclipse: ['#030304', '#fbf7ec']}[st][t === 'void' ? 0 : 1]}"/>${BG[st](t, 1200, 800).replace(/filter="url\([^)]+\)"/g, '').replace(/id="(\w+)"/g, 'id="pv$1"').replace(/url\(#(\w+)\)/g, 'url(#pv$1)')}</svg>`;
      return `<svg viewBox="0 0 320 100" aria-hidden="true">${half('void', 0)}${half('silk', 160)}<line x1="160" y1="0" x2="160" y2="100" stroke="${RED}" stroke-width="2"/></svg>`;
    }
    const half = (t, x) => `<svg x="${x}" width="160" height="100" viewBox="${st === 'flor' ? '240 20 320 200' : '300 20 320 200'}" preserveAspectRatio="xMidYMid slice"><rect x="0" y="0" width="700" height="300" fill="${t === 'void' ? '#0b0a10' : '#f8f2e8'}"/>${st === 'flor' ? florHero(t, 'pv' + st + t) : abismoHero(t, 'pv' + st + t)}</svg>`;
    return `<svg viewBox="0 0 320 100" aria-hidden="true">${half('void', 0)}${half('silk', 160)}<line x1="160" y1="0" x2="160" y2="100" stroke="${RED}" stroke-width="2"/></svg>`;
  }
  function set(st) {
    if (!STYLES.includes(st)) st = DEFAULT;
    document.documentElement.dataset.style = st;
    try { localStorage.setItem('loomfly-style', st); } catch { /* */ }
    render(true);
  }
  function updateDecoOpacity() {
    const ar = innerWidth / Math.max(1, innerHeight);
    const t = Math.max(0, Math.min(1, (ar - 0.80) / (1.45 - 0.80)));
    const smooth = t * t * (3 - 2 * t);
    const op = 0.35 + smooth * 0.65;
    document.documentElement.style.setProperty('--deco-op', op.toFixed(3));
  }
  updateDecoOpacity();
  let raf = 0, stRt;
  addEventListener('resize', () => {
    if (!raf) raf = requestAnimationFrame(() => {
      raf = 0;
      updateDecoOpacity();
      layoutShip(document.getElementById('decoBg'), false);
    });
    clearTimeout(stRt);
    stRt = setTimeout(() => layoutShip(document.getElementById('decoBg'), true), 180);
  });
  return {STYLES, DEFAULT, render, preview, previewSrc, set, current: cur, ship: () => shipAnchor, keepSea(v) { keepSea = v; }};
})();
