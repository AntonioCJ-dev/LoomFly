'use strict';
/* Loomfly front-end. Talks to the local Go backend over /api. All text goes through t(). */

const TOKEN = new URLSearchParams(location.search).get('t') || '';
const $ = (s, el = document) => el.querySelector(s);
const $$ = (s, el = document) => [...el.querySelectorAll(s)];
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({'&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'}[c]));
const debounce = (fn, ms) => { let tm; return (...a) => { clearTimeout(tm); tm = setTimeout(() => fn(...a), ms); }; };

/* ---------------------------------------------------------------- icons (Lucide, ISC) */
const ICONS = {
  gamepad: '<path d="M6 11h4M8 9v4M15 12h.01M18 10h.01"/><path d="M17.3 5H6.7a4 4 0 0 0-4 3.6C2.6 9.4 2 14.5 2 16a3 3 0 0 0 3 3c1 0 1.5-.5 2-1l1.4-1.4A2 2 0 0 1 9.8 16h4.4a2 2 0 0 1 1.4.6L17 18c.5.5 1 1 2 1a3 3 0 0 0 3-3c0-1.5-.6-6.6-.7-7.3A4 4 0 0 0 17.3 5z"/>',
  menu: '<path d="M4 7h16M4 12h16M4 17h16"/>',
  pin: '<path d="M12 17v5"/><path d="M9 10.76a2 2 0 0 1-1.11 1.79l-1.78.9A2 2 0 0 0 5 15.24V16a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1v-.76a2 2 0 0 0-1.11-1.79l-1.78-.9A2 2 0 0 1 15 10.76V7a1 1 0 0 1 1-1 2 2 0 0 0 0-4H8a2 2 0 0 0 0 4 1 1 0 0 1 1 1z"/>',
  sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2.5v2M12 19.5v2M2.5 12h2M19.5 12h2M5.3 5.3l1.4 1.4M17.3 17.3l1.4 1.4M5.3 18.7l1.4-1.4M17.3 6.7l1.4-1.4"/>',
  moon: '<path d="M20.5 14.3A8.7 8.7 0 1 1 9.7 3.5a6.9 6.9 0 0 0 10.8 10.8z"/>',
  palette: '<path d="M12 3a9 9 0 1 0 0 18c1.2 0 1.9-.8 1.9-1.8 0-1.3-1.2-1.5-1.2-2.6 0-.9.7-1.6 1.7-1.6H17a4 4 0 0 0 4-4C21 6.6 17 3 12 3z"/><path d="M7.5 11h.01M10.5 7.2h.01M15.2 7.6h.01" stroke-width="3"/>',
  monitor: '<rect width="20" height="14" x="2" y="3" rx="2"/><path d="M8 21h8M12 17v4"/>',
  undo: '<path d="M9 14 4 9l5-5"/><path d="M4 9h10.5a5.5 5.5 0 0 1 0 11H11"/>',
  gift: '<path d="M12 3v12"/><path d="m7 10 5 5 5-5"/><path d="M20 21H4"/>',
  compass: '<circle cx="12" cy="12" r="10"/><path d="m16.24 7.76-2.12 6.36-6.36 2.12 2.12-6.36z"/>',
  package: '<path d="M11 21.73a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73z"/><path d="M12 22V12"/><path d="m3.3 7 8.7 5 8.7-5"/><path d="m7.5 4.27 9 5.15"/>',
  arrowUp: '<circle cx="12" cy="12" r="10"/><path d="m16 12-4-4-4 4"/><path d="M12 16V8"/>',
  layers: '<path d="m12 2 10 5-10 5L2 7z"/><path d="m2 17 10 5 10-5"/><path d="m2 12 10 5 10-5"/>',
  sliders: '<path d="M4 21v-7M4 10V3M12 21v-9M12 8V3M20 21v-5M20 12V3M2 14h4M10 8h4M18 16h4"/>',
  terminal: '<path d="m4 17 6-6-6-6"/><path d="M12 19h8"/>',
  settings: '<path d="M20 7h-9M14 17H5"/><circle cx="17" cy="17" r="3"/><circle cx="7" cy="7" r="3"/>',
  search: '<circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>',
  download: '<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="m7 10 5 5 5-5"/><path d="M12 15V3"/>',
  heart: '<path d="M19 14c1.49-1.46 3-3.21 3-5.5A5.5 5.5 0 0 0 16.5 3c-1.76 0-3 .5-4.5 2-1.5-1.5-2.74-2-4.5-2A5.5 5.5 0 0 0 2 8.5c0 2.3 1.5 4.05 3 5.5l7 7Z"/>',
  chevronUp: '<path d="m18 15-6-6-6 6"/>',
  folder: '<path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>',
  trash: '<path d="M3 6h18"/><path d="M19 6v14c0 1-1 2-2 2H7c-1 0-2-1-2-2V6"/><path d="M8 6V4c0-1 1-2 2-2h4c1 0 2 1 2 2v2"/>',
  refresh: '<path d="M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/><path d="M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16"/><path d="M8 16H3v5"/>',
  play: '<path d="M6 3.9v16.2a1 1 0 0 0 1.5.86l13.5-8.1a1 1 0 0 0 0-1.72L7.5 3.04A1 1 0 0 0 6 3.9z"/>',
  more: '<circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/><circle cx="5" cy="12" r="1"/>',
  image: '<rect x="3" y="3" width="18" height="18" rx="3"/><circle cx="9" cy="9" r="1.8"/><path d="m21 15-4.5-4.5L6 21"/>',
  check: '<path d="M20 6 9 17l-5-5"/>',
  checkCheck: '<path d="M18 6 7 17l-5-5"/><path d="m22 10-7.5 7.5L13 16"/>',
  checkCircle: '<circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/>',
  x: '<path d="M18 6 6 18"/><path d="m6 6 12 12"/>',
  external: '<path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/>',
  upload: '<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="m17 8-5-5-5 5"/><path d="M12 3v12"/>',
  share: '<circle cx="18" cy="5" r="3"/><circle cx="6" cy="12" r="3"/><circle cx="18" cy="19" r="3"/><path d="m8.59 13.51 6.83 3.98"/><path d="m15.41 6.51-6.82 3.98"/>',
  pencil: '<path d="M17 3a2.85 2.83 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5Z"/>',
  plus: '<path d="M5 12h14"/><path d="M12 5v14"/>',
  alert: '<path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3"/><path d="M12 9v4"/><path d="M12 17h.01"/>',
  file: '<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/>',
  fileCode: '<path d="M10 12.5 8 15l2 2.5"/><path d="m14 12.5 2 2.5-2 2.5"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7z"/>',
  copy: '<rect width="14" height="14" x="8" y="8" rx="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/>',
  link: '<path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/>',
  power: '<path d="M12 2v10"/><path d="M18.4 6.6a9 9 0 1 1-12.77.04"/>',
  globe: '<circle cx="12" cy="12" r="10"/><path d="M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20"/><path d="M2 12h20"/>',
  keyboard: '<rect width="20" height="16" x="2" y="4" rx="2"/><path d="M6 8h.01M10 8h.01M14 8h.01M18 8h.01M8 12h.01M12 12h.01M16 12h.01M7 16h10"/>',
  box: '<path d="M21 8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16Z"/><path d="m3.3 7 8.7 5 8.7-5"/><path d="M12 22V12"/>',
  history: '<path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/><path d="M12 7v5l4 2"/>',
  gitBranch: '<path d="M6 3v12"/><circle cx="18" cy="6" r="3"/><circle cx="6" cy="18" r="3"/><path d="M18 9a9 9 0 0 1-9 9"/>',
  fileText: '<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="M10 9H8M16 13H8M16 17H8"/>',
  silk: '<path d="M7 3h10M7 21h10"/><path d="M8 3v18M16 3v18"/><path d="M8 8c3 1.5 5-1.5 8 0M8 12.5c3 1.5 5-1.5 8 0M8 17c3 1.5 5-1.5 8 0"/>',
  void: '<circle cx="12" cy="12" r="9"/><path d="M12 3a6 6 0 0 0 0 12 3 3 0 0 1 0 6"/><circle cx="12" cy="9" r="1"/>',
  save: '<path d="M15.2 3a2 2 0 0 1 1.4.6l3.8 3.8a2 2 0 0 1 .6 1.4V19a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2z"/><path d="M17 21v-7a1 1 0 0 0-1-1H8a1 1 0 0 0-1 1v7"/><path d="M7 3v4a1 1 0 0 0 1 1h7"/>',
};
const ic = (name, cls = '') => `<svg class="ic ${cls}" viewBox="0 0 24 24" aria-hidden="true">${ICONS[name] || ''}</svg>`;
function hydrateIcons(root = document) { $$('i[data-ic]', root).forEach(el => { el.outerHTML = ic(el.dataset.ic); }); }

/* ---------------------------------------------------------------- ambience: canvas */
const Ambient = (() => {
  const c = document.getElementById('ambient');
  const ctx = c.getContext('2d');
  let mode = document.documentElement.dataset.theme || 'void', w = 0, h = 0, parts = [], threads = [], last = 0, paused = false;
  const R = Math.random;
  // The canvas is allocated once at screen size and only its visible part is drawn, so resizing the
  // window never reallocates or stretches it: the scene simply follows the new size frame by frame.
  let bw = 0, bh = 0;
  function measure() {
    w = Math.max(1, innerWidth - c.getBoundingClientRect().left); h = Math.max(1, innerHeight);
    for (const th of threads) th.y0 = h * th.fy;
  }
  function resize() {
    const needW = Math.max(innerWidth, screen.width || 0), needH = Math.max(innerHeight, screen.height || 0);
    if (needW > bw || needH > bh) {
      bw = needW; bh = needH;
      c.width = bw; c.height = bh; c.style.width = bw + 'px'; c.style.height = bh + 'px';
    }
    measure();
    if (!parts.length) {
      parts = Array.from({length: Math.min(70, Math.round(w * h / 22000))}, () => ({x: R() * w, y: R() * h, r: .4 + R() * 1.7, vy: -(.06 + R() * .28), vx: (R() - .5) * .12, ph: R() * 6.28, red: R() < .09}));
      threads = Array.from({length: 7}, (_, i) => ({fy: .1 + i * .13, y0: h * (.1 + i * .13), amp: 18 + R() * 50, f: .6 + R() * 1.1, sp: .08 + R() * .18, ph: R() * 6.28, red: i === 3}));
    }
  }
  // The clock only advances while running, so a pause (theme change) never makes the scene jump.
  let clock = 0, tick = performance.now(), stepK = 1, asleep = false;
  // Loomfly in the background (the game has focus): stop drawing entirely until it comes back.
  addEventListener('blur', () => { asleep = true; document.documentElement.classList.add('asleep'); });
  addEventListener('focus', () => { asleep = false; document.documentElement.classList.remove('asleep'); wake(); });
  document.addEventListener('visibilitychange', () => wake());
  // The loop stops completely when there is nothing to draw (an idle rAF loop still costs a frame per vsync).
  let running = false;
  const idle = () => paused || document.hidden || asleep || document.documentElement.classList.contains('calm');
  // While a page is being scrolled the scene holds still (the clock does not advance either), so every
  // frame goes to the scroll itself; hover effects are also switched off until the wheel stops.
  let scrolling = false, sT;
  document.addEventListener('scroll', e => {
    // past the header the picture steps back, as on the other pages, so text stays readable over it
    if (e.target.id === 'main') document.documentElement.classList.toggle('scrolled', e.target.scrollTop > 170);
    if (!scrolling) { scrolling = true; document.documentElement.classList.add('scrolling'); }
    clearTimeout(sT);
    sT = setTimeout(() => { scrolling = false; document.documentElement.classList.remove('scrolling'); tick = last = performance.now(); }, 220);
  }, {passive: true, capture: true}); // every scroller (main page and inner lists)
  function wake() { if (!running && !idle()) { running = true; tick = last = performance.now(); requestAnimationFrame(frame); } }
  function frame(now) {
    if (idle()) { running = false; return; }
    requestAnimationFrame(frame);
    if (scrolling) { tick = now; return; }
    const dt = Math.min(100, now - tick); tick = now;
    clock += dt;
    if (now - last < 48) return; // ~20 fps is plenty for slow drifting motes
    stepK = Math.min(3, (now - last) / 33); last = now;
    draw(clock / 1000, true);
  }
  // Corsair/Silk: the swell is drawn on the sea layer's own small canvas (styles.js builds it next to
  // the ship), and the ship rides the first wave. Both live on one composited layer.
  // Pointed crests in broken pen strokes, like an old chart; the breaks travel with the water.
  const WAVE = {len: 56, v: 13, A: 6.5};
  function drawSea(t) {
    const sh = Deco.ship(); if (!sh) return;
    const c2 = sh.cv.getContext('2d'), W2 = sh.w, k = sh.k, x0 = 0, y0 = sh.y;
    const wave = row => ({len: (WAVE.len + row * 11) * k, off: (row * 23 + t * WAVE.v * (1 - row * .14)) * k, A: (WAVE.A - row * .7) * k});
    const wy = (x, row, w = wave(row)) => y0 + row * 9.5 * k - w.A * (1 - Math.abs(Math.sin(Math.PI * (x + w.off) / w.len)));
    c2.clearRect(0, 0, W2, sh.h);
    c2.beginPath(); c2.moveTo(x0, wy(x0, 0));
    for (let x = x0, w = wave(0); x <= W2 + 8; x += 4) c2.lineTo(x, wy(x, 0, w));
    c2.lineTo(W2 + 8, sh.h); c2.lineTo(x0, sh.h); c2.closePath();
    const body = c2.createLinearGradient(0, y0, 0, sh.h);
    body.addColorStop(0, 'rgba(241,237,230,.96)'); body.addColorStop(.6, 'rgba(241,237,230,.85)'); body.addColorStop(1, 'rgba(241,237,230,0)');
    const side = c2.createLinearGradient(0, 0, 120, 0); // fade the water in from the left edge of the layer
    c2.save(); c2.fillStyle = body; c2.fill(); c2.globalCompositeOperation = 'destination-out'; c2.fillStyle = side;
    side.addColorStop(0, 'rgba(0,0,0,1)'); side.addColorStop(1, 'rgba(0,0,0,0)'); c2.fillRect(0, 0, 120, sh.h); c2.restore();
    for (let row = 0; row < 5; row++) {
      const w = wave(row), g = c2.createLinearGradient(x0, 0, x0 + 200 * k, 0); g.addColorStop(0, 'rgba(31,53,80,0)'); g.addColorStop(1, `rgba(31,53,80,${(.88 - row * .14).toFixed(2)})`);
      c2.beginPath();
      for (let x = x0; x <= W2 + 4; x += 3) { const y = wy(x, row, w); x === x0 ? c2.moveTo(x, y) : c2.lineTo(x, y); }
      c2.setLineDash([w.len * 2.1, 12 * k, w.len * 1.2, 20 * k, w.len * 3.1, 9 * k]); c2.lineDashOffset = w.off * 1.06;
      c2.lineCap = 'round'; c2.strokeStyle = g; c2.lineWidth = (1.5 - row * .14) * Math.max(.8, k); c2.stroke();
    }
    c2.setLineDash([]);
    const dy = Math.sin(t * 1.05) * 2.4 * k, ang = Math.sin(t * .8 + 1) * 1.1; // a gentle heave and roll
    sh.ship.style.transform = `translate3d(0,${dy.toFixed(2)}px,0) rotate(${ang.toFixed(2)}deg)`;
  }
  // What moves in each painting, on top of it. Points are in the picture's own 1028×800 space.
  //   glow: a light that breathes (or flickers) · flow: specks that go in, out, up or down · star: glints that
  //   come and go · run: a glint that travels along a line now and then.
  const SCENES = {
    flor: {silk: {flow: ['in', 770, 126, '60,52,60', 20]}, void: {glow: [770, 126, 210, '185,165,255', .3], flow: ['out', 770, 126, '225,215,255', 24]}},
    abismo: {silk: {star: [[660, 176], [884, 64], [938, 206], [772, 34]], tint: '255,255,255'}, void: {glow: [800, 132, 230, '125,80,235', .3], flow: ['out', 800, 132, '175,145,255', 16]}},
    aguja: {silk: {run: [[884, 28], [770, 92], [660, 154], [560, 209]], tint: '255,255,255'}, void: {glow: [780, 170, 230, '235,215,165', .16], flow: ['up', 780, 320, '240,225,180', 16, 260, 280]}},
    encaje: {silk: {run: [[520, 70], [620, 150], [730, 176], [850, 146], [960, 60]], tint: '255,255,255'}, void: {run: [[520, 70], [575, 116], [620, 150], [730, 176]], tint: '255,225,228', flow: ['down', 800, 190, '200,70,90', 7, 150, 200]}},
    sangreazul: {void: {glow: [765, 131, 190, '80,185,255', .26], flow: ['out', 765, 131, '170,225,255', 16]}},
    grimm: {silk: {flow: ['down', 800, 60, '181,22,32', 12, 380, 270]}, void: {glow: [836, 316, 190, '255,105,40', .34, 1], flow: ['up', 836, 330, '255,165,80', 26, 170, 300]}},
    eclipse: {silk: {glow: [758, 122, 170, '255,246,214', .5], flow: ['out', 758, 122, '30,24,34', 20]}, void: {glow: [772, 126, 150, '255,195,90', .34], flow: ['down', 766, 170, '245,190,80', 18, 110, 210]}},
    capullo: {silk: {glow: [742, 174, 260, '255,255,255', .22], flow: ['down', 760, 10, '255,255,255', 18, 460, 380]}, void: {glow: [745, 250, 280, '95,125,235', .26], flow: ['up', 745, 380, '185,200,255', 18, 420, 360]}},
    acero: {silk: {star: [[868, 172], [776, 238]], tint: '255,255,255', flow: ['down', 800, 200, '90,105,120', 12, 260, 190]}, void: {star: [[868, 172], [776, 238]], tint: '215,235,255', flow: ['down', 800, 200, '170,200,230', 14, 260, 190]}},
  };
  const noise1 = n => { const s = Math.sin(n * 127.1) * 43758.5453; return s - Math.floor(s); };
  function star(x, y, r, tint, a) {
    if (a < .02) return;
    const g = ctx.createRadialGradient(x, y, 0, x, y, r * .7); g.addColorStop(0, `rgba(${tint},${a})`); g.addColorStop(1, `rgba(${tint},0)`);
    ctx.fillStyle = g; ctx.beginPath(); ctx.arc(x, y, r * .7, 0, 6.283); ctx.fill();
    ctx.fillStyle = `rgba(255,255,255,${a})`; ctx.beginPath();
    for (const [dx, dy] of [[r, 1], [1, r * .75]]) { ctx.moveTo(x - dx, y); ctx.lineTo(x, y - dy); ctx.lineTo(x + dx, y); ctx.lineTo(x, y + dy); ctx.closePath(); }
    ctx.fill();
  }
  function drawScene(t) {
    const root = document.documentElement, sc = SCENES[root.dataset.style]?.[mode]; if (!sc) return;
    // same size and place as .style-art in styles.css
    const narrow = innerWidth <= 1000, k = (narrow ? 640 : Math.min(920, Math.max(720, innerHeight))) / 800, X = x => w + (narrow ? 170 : 0) - (1028 - x) * k, Y = y => y * k;
    ctx.save(); ctx.globalAlpha = root.dataset.page === 'explore' && !root.classList.contains('scrolled') ? 1 : .32;
    if (sc.glow) {
      const [x, y, r, col, a, fire] = sc.glow, b = fire ? .62 + .2 * Math.sin(t * 7.3) * Math.sin(t * 3.1) + .18 * Math.sin(t * 1.7) : .5 + .5 * Math.sin(t * .9), R = r * k * (.92 + .1 * b);
      const g = ctx.createRadialGradient(X(x), Y(y), 0, X(x), Y(y), R); g.addColorStop(0, `rgba(${col},${(a * b).toFixed(3)})`); g.addColorStop(.5, `rgba(${col},${(a * b * .35).toFixed(3)})`); g.addColorStop(1, `rgba(${col},0)`);
      ctx.fillStyle = g; ctx.fillRect(X(x) - R, Y(y) - R, R * 2, R * 2);
    }
    if (sc.flow) {
      const [kind, cx, cy, col, n, wide = 0, tall = 0] = sc.flow;
      for (let i = 0; i < n; i++) {
        const s1 = noise1(i + 1), s2 = noise1(i + 40), s3 = noise1(i + 90), u = (t * (.035 + .045 * s1) + s2) % 1, a = Math.sin(Math.PI * u) * (.45 + .5 * s3), r = (.7 + 1.5 * s3) * k;
        let x, y, tx = 0, ty = 0;
        if (kind === 'in' || kind === 'out') {
          const q = kind === 'in' ? 235 - 175 * Math.pow(u, 1.5) : 95 + 210 * u, b = s1 * 6.283 + (kind === 'in' ? 1.7 * u * u : .25 * u);
          x = cx + Math.cos(b) * q; y = cy + Math.sin(b) * q * .9;
          if (kind === 'in') { tx = Math.sin(b) * 5 + Math.cos(b) * 5; ty = -Math.cos(b) * 5 + Math.sin(b) * 5; } // a short stroke, already turning
        } else {
          x = cx + (s1 - .5) * wide * (kind === 'up' ? .5 + u : 1) + Math.sin(t * .8 + i) * 7; y = kind === 'up' ? cy - u * tall : cy + u * tall;
        }
        if (tx) { ctx.strokeStyle = `rgba(${col},${(a * .7).toFixed(3)})`; ctx.lineWidth = r * .8; ctx.lineCap = 'round'; ctx.beginPath(); ctx.moveTo(X(x), Y(y)); ctx.lineTo(X(x + tx), Y(y + ty)); ctx.stroke(); }
        else { ctx.fillStyle = `rgba(${col},${a.toFixed(3)})`; ctx.beginPath(); ctx.arc(X(x), Y(y), r, 0, 6.283); ctx.fill(); }
      }
    }
    if (sc.star) sc.star.forEach(([x, y], i) => star(X(x), Y(y), 20 * k, sc.tint, .9 * Math.pow(Math.max(0, Math.sin(t * .75 + i * 2.1)), 6)));
    if (sc.run) {
      const u = (t % 8) / 2.4; // 2.4 s of light every 8
      if (u < 1) { const p = sc.run, f = u * (p.length - 1), i = Math.min(p.length - 2, f | 0), v = f - i; star(X(p[i][0] + (p[i + 1][0] - p[i][0]) * v), Y(p[i][1] + (p[i + 1][1] - p[i][1]) * v), 17 * k, sc.tint, .95 * Math.sin(Math.PI * u)); }
    }
    ctx.restore();
  }
  // step=false redraws the current instant without moving particles (used while paused)
  function draw(t, step) {
    if (Deco.ship()) drawSea(t);
    ctx.clearRect(0, 0, w, h);
    const cs = getComputedStyle(document.documentElement);
    const cMain = hexToRgbStr(cs.getPropertyValue('--t-c'), '179,20,47');
    const cHi = hexToRgbStr(cs.getPropertyValue('--t-hi'), '207,36,64');
    const sea = document.documentElement.dataset.style === 'sangreazul';
    drawScene(t);
    if (mode === 'void') {
      for (const p of parts) {
        if (step) { p.y += p.vy * stepK; p.x += (p.vx + Math.sin(t * .6 + p.ph) * .08) * stepK; }
        if (p.y < -6) { p.y = h + 6; p.x = R() * w; }
        const a = .12 + .5 * Math.sin(t * .7 + p.ph) ** 2;
        ctx.beginPath(); ctx.arc(p.x, p.y, p.r, 0, 6.283);
        ctx.fillStyle = p.red ? `rgba(${cHi},${a})` : sea ? `rgba(150,230,255,${a * .6})` : `rgba(215,205,235,${a * .45})`;
        ctx.fill();
      }
    } else {
      const noThreads = sea && Deco.ship(); // that style has its own waves
      if (!noThreads) for (const th of threads) {
        ctx.beginPath();
        for (let x = -20; x <= w + 20; x += 18) {
          const y = th.y0 + Math.sin(x / w * Math.PI * 2 * th.f + t * th.sp + th.ph) * th.amp + Math.sin(x / 140 + t * .4) * 4;
          x === -20 ? ctx.moveTo(x, y) : ctx.lineTo(x, y);
        }
        ctx.strokeStyle = th.red ? `rgba(${cMain},.30)` : `rgba(${cMain},.11)`;
        ctx.lineWidth = th.red ? 1.45 : 1;
        ctx.stroke();
      }
      for (const p of parts.slice(0, 26)) {
        if (step) { p.y += p.vy * .5 * stepK; p.x += Math.sin(t * .5 + p.ph) * .15 * stepK; }
        if (p.y < -6) { p.y = h + 6; p.x = R() * w; }
        ctx.beginPath(); ctx.arc(p.x, p.y, p.r * .9, 0, 6.283);
        ctx.fillStyle = `rgba(255,255,255,${.35 + .4 * Math.sin(t + p.ph) ** 2})`;
        ctx.fill();
      }
    }
  }
  return {
    init() {
      resize();
      // While the window is being resized: no CSS transitions and off-screen list items skip layout
      // (html.resizing), and the scene is redrawn at the new size every frame instead of pausing.
      let rt, rf = 0;
      addEventListener('resize', () => {
        document.documentElement.classList.add('resizing');
        if (!rf) rf = requestAnimationFrame(() => { rf = 0; resize(); if (!running) draw(clock / 1000, false); });
        clearTimeout(rt);
        rt = setTimeout(() => document.documentElement.classList.remove('resizing'), 200);
      });
      wake();
    },
    // Draw the new mode at once, so the View Transition captures it and nothing pops in afterwards.
    setMode(m) { mode = m; if (w && !document.documentElement.classList.contains('calm')) draw(clock / 1000, false); },
    pause(p) { paused = p; if (!p) wake(); },
    wake,
  };
})();

/* ---------------------------------------------------------------- theme switching */
const reducedMotion = () => matchMedia('(prefers-reduced-motion: reduce)').matches || document.documentElement.classList.contains('calm');
const FX_DUR = 780;
// Same curve as the CSS reveal: cubic-bezier(.65,0,.35,1)
function bezier(p1x, p1y, p2x, p2y) {
  const cx = 3 * p1x, bx = 3 * (p2x - p1x) - cx, ax = 1 - cx - bx;
  const cy = 3 * p1y, by = 3 * (p2y - p1y) - cy, ay = 1 - cy - by;
  const sx = t => ((ax * t + bx) * t + cx) * t, sy = t => ((ay * t + by) * t + cy) * t, dx = t => (3 * ax * t + 2 * bx) * t + cx;
  return x => {
    let t = x;
    for (let i = 0; i < 6; i++) { const e = sx(t) - x, d = dx(t); if (Math.abs(e) < 1e-4 || !d) break; t -= e / d; }
    return sy(Math.min(1, Math.max(0, t)));
  };
}
const easeReveal = bezier(.65, 0, .35, 1);
const easeOut = t => 1 - Math.pow(1 - t, 3);

function applyContrast(high) {
  if (high) document.documentElement.dataset.contrast = 'high'; else delete document.documentElement.dataset.contrast;
  try { localStorage.setItem('loomfly-contrast', high ? '1' : '0'); } catch { /* not kept */ }
}
function applyTheme(t) {
  document.documentElement.dataset.theme = t;
  try { localStorage.setItem('loomfly-theme', t); } catch { /* */ }
  Deco.render();      // first: the ambient canvas reads the new ship anchor when it redraws
  Ambient.setMode(t);
  renderLight();
}
// Light or dark: the button next to the logo, which offers the other one, and the choice in Themes.
const LIGHTS = [['silk', 'sun'], ['void', 'moon'], ['auto', 'monitor']];
function renderLight() {
  const dark = document.documentElement.dataset.theme === 'void', now = S.st?.settings.themeAuto ? 'auto' : dark ? 'void' : 'silk';
  const b = $('#lightBtn'), tip = t(dark ? 'theme.toLight' : 'theme.toDark');
  b.innerHTML = ic(dark ? 'sun' : 'moon'); b.title = tip; b.setAttribute('aria-label', tip);
  const name = {silk: t('theme.silk'), void: t('theme.void'), auto: t('theme.auto')}, hint = {silk: t('theme.silkTip'), void: t('theme.voidTip'), auto: t('theme.autoTip')};
  $('#lightPick').innerHTML = LIGHTS.map(([k, i]) => `<button role="radio" data-light="${k}" class="${k === now ? 'on' : ''}" aria-checked="${k === now}">${ic(i)}<span><strong>${esc(name[k])}</strong><small>${esc(hint[k])}</small></span></button>`).join('');
}

// Effect layer: one canvas, redrawn per frame. Only strokes and small dots (no filters).
// Canvas is sized ahead of time (boot / resize) so no allocation happens mid-transition.
const FX = {c: null, ctx: null, W: 0, H: 0};
function sizeFx() {
  FX.c = FX.c || $('#themeFx');
  const dpr = Math.min(devicePixelRatio || 1, 1.5);
  FX.W = innerWidth; FX.H = innerHeight;
  FX.c.width = FX.W * dpr; FX.c.height = FX.H * dpr;
  FX.ctx = FX.c.getContext('2d');
  FX.ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
}
function hexToRgbStr(hex, fallback) {
  const m = String(hex || '').trim().match(/^#?([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2})$/i);
  if (!m) return fallback;
  return `${parseInt(m[1], 16)},${parseInt(m[2], 16)},${parseInt(m[3], 16)}`;
}
function startFx(next, x, y, Rmax) {
  if (!FX.ctx || FX.W !== innerWidth || FX.H !== innerHeight) sizeFx();
  const {ctx, W, H} = FX;
  const cs = getComputedStyle(document.documentElement);
  const cMain = hexToRgbStr(cs.getPropertyValue('--t-c'), '207,36,64');
  const cHi = hexToRgbStr(cs.getPropertyValue('--t-hi'), '222,48,76');
  const rnd = Math.random;
  const motes = Array.from({length: next === 'void' ? 34 : 22}, () => {
    const a = rnd() * Math.PI * 2;
    return {a, d: Rmax * (.18 + rnd() * .5), r: 1 + rnd() * 2, delay: rnd() * .25, red: rnd() < .2};
  });
  // Silk threads: long enough to leave the window, so none of them ends in mid-air.
  const threads = next === 'silk' ? Array.from({length: 7}, (_, i) => {
    const a = (i / 7) * Math.PI * 2 + rnd() * .5, len = Rmax * 1.35, bend = (rnd() < .5 ? 1 : -1) * (.35 + rnd() * .3);
    return {p: [x, y, x + Math.cos(a + bend) * len * .33, y + Math.sin(a + bend) * len * .33, x + Math.cos(a - bend * .6) * len * .66, y + Math.sin(a - bend * .6) * len * .66, x + Math.cos(a) * len, y + Math.sin(a) * len], delay: i * .03, w: i % 3 ? 1.3 : 2};
  }) : [];
  const bez = (p, t) => {
    const u = 1 - t;
    return [u * u * u * p[0] + 3 * u * u * t * p[2] + 3 * u * t * t * p[4] + t * t * t * p[6], u * u * u * p[1] + 3 * u * u * t * p[3] + 3 * u * t * t * p[5] + t * t * t * p[7]];
  };
  const total = FX_DUR + 260;
  const t0 = performance.now();
  return new Promise(resolve => {
    let stopped = false;
    FX.stop = () => { if (!stopped) { stopped = true; ctx.clearRect(0, 0, W, H); resolve(); } };
    function draw(now) {
      if (stopped) return;
      const el = now - t0, k = Math.min(1, el / FX_DUR);
      ctx.clearRect(0, 0, W, H);
      const R = easeReveal(k) * Rmax;
      const fade = el > FX_DUR ? 1 - (el - FX_DUR) / (total - FX_DUR) : 1;
      // echo rings (lagging)
      for (let i = 1; i <= 2; i++) {
        const ke = Math.min(1, Math.max(0, (el - i * 70) / FX_DUR));
        const re = easeReveal(ke) * Rmax * (1 - i * .04);
        if (re <= 1) continue;
        ctx.beginPath(); ctx.arc(x, y, re, 0, 6.2832);
        ctx.lineWidth = 1.2;
        ctx.strokeStyle = next === 'void' ? `rgba(${cHi},${.52 * fade * (1 - ke * .6)})` : `rgba(255,250,242,${.9 * fade * (1 - ke * .5)})`;
        ctx.stroke();
      }
      // accent ring: wide soft stroke + crisp core in the target style's color
      if (R > 1) {
        ctx.beginPath(); ctx.arc(x, y, R, 0, 6.2832);
        ctx.lineWidth = 10; ctx.strokeStyle = `rgba(${cMain},${.20 * fade})`; ctx.stroke();
        ctx.lineWidth = 2.5; ctx.strokeStyle = `rgba(${cHi},${fade})`; ctx.stroke();
      }
      // silk threads unfurling from the switch in the target style's color
      for (const th of threads) {
        const kt = Math.min(1, Math.max(0, (el / FX_DUR) - th.delay) / .8);
        if (kt <= 0) continue;
        const head = easeOut(kt), N = 28;
        const life = el < FX_DUR * .7 ? 1 : Math.max(0, 1 - (el - FX_DUR * .7) / (total - FX_DUR * .7));
        let [px, py] = bez(th.p, 0);
        for (let k = 1; k <= N; k++) {
          const s2 = head * k / N, [qx, qy] = bez(th.p, s2);
          ctx.beginPath(); ctx.moveTo(px, py); ctx.lineTo(qx, qy);
          ctx.lineWidth = th.w * (1 - s2 * .5);
          ctx.strokeStyle = `rgba(${cMain},${.88 * life * (1 - s2 * .55)})`;
          ctx.stroke();
          px = qx; py = qy;
        }
      }
      // motes / sparks
      for (const m of motes) {
        const km = Math.min(1, Math.max(0, (el / total) - m.delay) / .8);
        if (km <= 0) continue;
        const e = easeOut(km), a = km < .2 ? km / .2 : 1 - (km - .2) / .8;
        ctx.beginPath(); ctx.arc(x + Math.cos(m.a) * m.d * e, y + Math.sin(m.a) * m.d * e, m.r, 0, 6.2832);
        ctx.fillStyle = m.red ? `rgba(${cHi},${a})` : next === 'void' ? `rgba(205,195,225,${a * .8})` : `rgba(255,255,255,${a})`;
        ctx.fill();
      }
      if (el < total) requestAnimationFrame(draw);
      else FX.stop();
    }
    requestAnimationFrame(draw);
  });
}

// The first errors of the page go to loomfly.log, to understand what happened on someone else's computer.
let pageErrors = 0;
function pageError(text) { if (pageErrors++ < 10) api.post('/api/page/error', {content: String(text)}).catch(() => {}); }
addEventListener('error', e => e.message && pageError(`${e.message} ${e.filename?.split('/').pop() || ''}:${e.lineno}`));
addEventListener('unhandledrejection', e => pageError('promise: ' + (e.reason?.stack || e.reason)));
let themeBusy = false;
// One after another: sent at the same time, the last choice might not be the last one saved.
let lookSaves = Promise.resolve();
const saveLook = body => { lookSaves = lookSaves.then(() => api.post('/api/settings', body)).catch(() => {}); return lookSaves; };
async function switchTheme(next, origin) {
  if (document.documentElement.dataset.theme === next) { // already so, but perhaps only because the system is
    if (S.st?.settings.themeAuto) { S.st.settings.themeAuto = false; saveLook({theme: next, themeAuto: false}); renderLight(); }
    return;
  }
  const auto = S.st?.settings.themeAuto; // choosing by hand ends following the system
  if (S.st) Object.assign(S.st.settings, {theme: next, themeAuto: false});
  saveLook(auto ? {theme: next, themeAuto: false} : {theme: next});
  renderLight();
  await reveal(() => applyTheme(next), origin, next);
}
async function switchStyle(next, origin) {
  if (Deco.current() === next) return;
  saveStyle(next);
  await reveal(() => applyStyle(next), origin, document.documentElement.dataset.theme);
}
// Circular reveal of the new look from the control that was clicked (View Transitions + fx canvas).
// Clicking faster than the reveals can be drawn doesn't pile them up: the one on screen is dropped and the last
// choice is applied at once.
let themeVT = null, themeAt = -1e9;
async function reveal(apply, origin, fxTheme) {
  const hurried = themeBusy || performance.now() - themeAt < 500;
  themeAt = performance.now();
  if (themeBusy && themeVT) { themeVT.now(); FX.stop?.(); try { themeVT.vt.skipTransition(); } catch { /* it had just ended */ } }
  const root = document.documentElement;
  // Capturing the page while the window is still changing size can bring the renderer down: switch at once then.
  if (!document.startViewTransition || reducedMotion() || root.classList.contains('resizing') || hurried) { apply(); return; }
  themeBusy = true;
  const r = origin?.getBoundingClientRect();
  const x = r ? r.left + r.width / 2 : innerWidth / 2, y = r ? r.top + r.height / 2 : 0;
  const Rmax = Math.ceil(Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y))) + 8;
  root.style.setProperty('--fx-x', x + 'px');
  root.style.setProperty('--fx-y', y + 'px');
  root.style.setProperty('--fx-r', Rmax + 'px');
  root.style.setProperty('--fx-dur', FX_DUR + 'ms');
  root.classList.add('theming');           // freezes CSS decoration + transitions before the "old" capture
  // The ambient canvas keeps running: the new view is live, so it animates inside the circle.
  // The ship stays inside #decoBg/root so the circular reveal wipes it in/out cleanly behind the UI.
  Deco.keepSea(false);
  let done = false;
  const now = () => { if (!done) { done = true; apply(); } }; // once, and before any newer choice
  const vt = document.startViewTransition(now);
  themeVT = {vt, now};
  // A capture that never comes would leave the page frozen under its picture.
  const late = setTimeout(() => { pageError('theme reveal stuck'); now(); FX.stop?.(); vt.skipTransition(); }, 4000);
  try {
    await vt.ready;
    await startFx(fxTheme, x, y, Rmax);
    await vt.finished;
  } catch { /* the transition was skipped: the new state is already applied */ }
  finally {
    root.classList.remove('theming', 'sea-out');
    clearTimeout(late); themeAt = performance.now();
    themeBusy = false; themeVT = null;
  }
}
// Will the current style+theme show the Corsair sea once the reveal is over?
const willHaveSea = () => Deco.current() === 'sangreazul' && document.documentElement.dataset.theme === 'silk';
function applyStyle(st) {
  Deco.set(st);
  Ambient.setMode(document.documentElement.dataset.theme);
  $$('#stylePick [data-style-set]').forEach(b => b.setAttribute('aria-checked', String(b.dataset.styleSet === Deco.current())));
}
const STYLE_TEXT = {flor: ['style.flor'], abismo: ['style.abismo'], aguja: ['style.aguja'], encaje: ['style.encaje'], sangreazul: ['style.sangreazul'], grimm: ['style.grimm'], eclipse: ['style.eclipse'], capullo: ['style.capullo'], acero: ['style.acero']};
const _stylePreviewCache = new Map();
function buildStylePreviewImg(st) {
  if (_stylePreviewCache.has(st)) return _stylePreviewCache.get(st);
  const pic = Deco.previewSrc(st);
  if (pic) {
    const img = Object.assign(document.createElement('img'), {alt: '', width: 320, height: 100, decoding: 'async', src: pic});
    _stylePreviewCache.set(st, img);
    return img;
  }
  let raw = Deco.preview(st);
  if (!/xmlns=/.test(raw)) raw = raw.replace('<svg ', '<svg xmlns="http://www.w3.org/2000/svg" ');
  const uri = 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(raw);
  const img = document.createElement('img');
  img.alt = '';
  img.width = 320;
  img.height = 100;
  img.decoding = 'async';
  img.src = uri;
  // Pre-rasterize into a lightweight 320×100 PNG bitmap in memory so opening Settings is literally 0 ms.
  const ready = new Image();
  ready.onload = () => {
    try {
      const cv = document.createElement('canvas');
      cv.width = 320; cv.height = 100;
      cv.getContext('2d').drawImage(ready, 0, 0, 320, 100);
      img.src = cv.toDataURL('image/png');
    } catch { /* keep SVG data-uri fallback */ }
  };
  ready.src = uri;
  _stylePreviewCache.set(st, img);
  return img;
}
function renderStylePick() {
  const box = $('#stylePick');
  if (!box) return;
  const cur = Deco.current();
  if (box.dataset.built === '1') {
    $$('[data-style-set]', box).forEach(b => {
      b.setAttribute('aria-checked', String(b.dataset.styleSet === cur));
      const lbl = b.querySelector('b');
      if (lbl) lbl.textContent = t(STYLE_TEXT[b.dataset.styleSet][0]);
    });
    return;
  }
  box.dataset.built = '1';
  box.innerHTML = '';
  for (const st of Deco.STYLES) {
    const b = document.createElement('button');
    b.type = 'button';
    b.className = 'style-opt';
    b.setAttribute('role', 'radio');
    b.dataset.styleSet = st;
    b.setAttribute('aria-checked', String(st === cur));
    b.appendChild(buildStylePreviewImg(st));
    const lbl = document.createElement('b');
    lbl.textContent = t(STYLE_TEXT[st][0]);
    b.appendChild(lbl);
    b.onclick = () => switchStyle(st, b);
    box.appendChild(b);
  }
}

/* ---------------------------------------------------------------- api */
const api = {
  async req(method, path, body, raw) {
    const opt = {method, headers: {'X-Token': TOKEN}};
    if (body !== undefined) {
      if (raw) opt.body = body;
      else { opt.body = JSON.stringify(body); opt.headers['Content-Type'] = 'application/json'; }
    }
    const r = await fetch(path, opt);
    let data = null;
    try { data = await r.json(); } catch { /* empty */ }
    if (!r.ok) throw Object.assign(new Error((data && data.error) || `HTTP ${r.status}`), {data});
    return data;
  },
  get(p) { return this.req('GET', p); },
  post(p, b = {}) { return this.req('POST', p, b); },
  upload(p, blob) { return this.req('POST', p, blob, true); },
};

const S = {
  st: null, catalog: [], categories: [], byName: new Map(),
  view: 'explore', cat: '', sort: 'downloads', q: '', qi: '', instFilter: 'all', hideInstalled: false,
  page: 1, perPage: 50, selected: null, ownAction: false, logKind: 'bepinex', logLevel: 'all',
  cfgPath: null, cfgRaw: false, cfgText: '', cfgDirty: false,
};

/* ---------------------------------------------------------------- helpers */
const pretty = n => String(n || '').replace(/_/g, ' ');
const modName = full => pretty(String(full).split('-').slice(1).join('-'));
const catName = c => { const k = 'cat.' + c.replace(/[^A-Za-z]/g, ''); const v = t(k); return v === k ? c : v; };
function bytes(n) {
  if (!n) return '—';
  const mb = n / (1 << 20);
  const unit = mb >= 1 ? 'megabyte' : 'kilobyte';
  const val = mb >= 1 ? mb : Math.max(1, n / 1024);
  try { return new Intl.NumberFormat(I18N.lang, {style: 'unit', unit, unitDisplay: 'short', maximumFractionDigits: mb >= 1 ? 1 : 0}).format(val); }
  catch { return val.toFixed(1) + (mb >= 1 ? ' MB' : ' KB'); }
}
function thumbHue(name) {
  const s = String(name || '');
  let h = 0;
  for (let i = 0; i < s.length; i++) h = ((h << 5) - h + s.charCodeAt(i)) | 0;
  return Math.abs(h) % 360;
}
function thumb(src, name, cls = '') {
  const letter = esc((pretty(name) || '?').trim()[0] || '?').toUpperCase();
  const hue = thumbHue(name);
  if (src) return `<img class="thumb ${cls}" src="${esc(src)}" alt="" loading="lazy" decoding="async" data-letter="${letter}" data-hue="${hue}">`;
  return `<div class="thumb ph ph-crest ${cls}" style="--ph-h:${hue}">${letter}</div>`;
}
document.addEventListener('error', e => {
  const el = e.target;
  if (el.tagName === 'IMG' && el.classList.contains('thumb')) {
    const d = document.createElement('div');
    d.className = el.className + ' ph ph-crest';
    d.style.setProperty('--ph-h', el.dataset.hue || thumbHue(el.dataset.letter));
    d.textContent = el.dataset.letter || '?';
    el.replaceWith(d);
  }
}, true);

function toast(msg, kind = 'ok', ms = 4200, kicker = '') {
  const el = document.createElement('div');
  const cls = kind === 'ok' ? 'ok' : kind;
  el.className = 'toast crest ' + cls;
  el.style.setProperty('--toast-ms', ms + 'ms');
  const iconName = (kind === 'launch' || kind === 'vanilla') ? 'play' : kind === 'ok' ? 'checkCircle' : 'alert';
  el.innerHTML = `<svg class="toast-svg" viewBox="0 0 150 92" fill="none" aria-hidden="true">
      <path d="M10 18 C 55 8, 95 50, 155 26" stroke="var(--toast-thread)" stroke-width="1.2"/>
      <path d="M25 50 C 70 25, 110 72, 155 44" stroke="var(--t-c)" stroke-width="1.5" opacity=".62"/>
      <path d="M0 78 C 60 58, 105 90, 155 70" stroke="var(--toast-thread)" stroke-width="1"/>
    </svg>
    <div class="toast-inner">
      <div class="toast-seal">${ic(iconName)}</div>
      <div class="toast-body">
        ${kicker ? `<span class="toast-kicker">${esc(kicker)}</span>` : ''}
        <span class="toast-msg">${esc(msg)}</span>
      </div>
    </div>
    <div class="toast-bar"></div>`;
  $('#toasts').append(el);
  setTimeout(() => { el.style.transition = 'opacity .22s, transform .22s'; el.style.opacity = '0'; el.style.transform = 'translateY(6px)'; setTimeout(() => el.remove(), 220); }, ms);
}

function modal({title, body = '', actions = [], wide = false}) {
  return new Promise(resolve => {
    const card = $('#modalCard');
    card.classList.toggle('wide', wide);
    card.innerHTML = `<h2>${esc(title)}</h2><div class="modal-body">${body}</div>${actions.length ? '<div class="modal-actions"></div>' : ''}`;
    const bar = $('.modal-actions', card);
    const close = v => { $('#modal').classList.add('hidden'); document.removeEventListener('keydown', onKey); resolve(v); };
    const onKey = e => {
      if (e.key === 'Escape') close(null);
      if (e.key === 'Enter' && e.target.tagName === 'INPUT' && e.target.type !== 'checkbox') { const p = actions.find(a => a.primary); if (p) close(p.value); }
    };
    for (const a of actions) {
      const b = document.createElement('button');
      b.textContent = a.label;
      b.className = 'btn ' + (a.primary ? 'btn-primary' : a.danger ? 'btn-danger' : 'btn-secondary');
      b.onclick = () => close(a.value);
      bar.append(b);
    }
    $('#modal').classList.remove('hidden');
    document.addEventListener('keydown', onKey);
    const inp = $('input:not([type=checkbox])', card);
    (inp || (bar && (bar.querySelector('.btn-primary,.btn-danger') || bar.lastChild)))?.focus();
    $('#modal').onclick = e => { if (e.target.id === 'modal' && actions.length) close(null); };
    S.closeModal = close;
  });
}
async function confirmBox(title, text, okLabel, danger = false) {
  return !!await modal({title, body: `<p>${esc(text)}</p>`, actions: [{label: t('common.cancel'), value: false}, {label: okLabel, value: true, primary: !danger, danger}]});
}
async function promptBox(title, label, value = '', okLabel = t('common.save'), extra = '') {
  const v = await modal({title, body: `<p>${esc(label)}</p><input id="promptInput" value="${esc(value)}" spellcheck="false">${extra}`,
    actions: [{label: t('common.cancel'), value: null}, {label: okLabel, value: 'ok', primary: true}]});
  return v === 'ok';
}
const depList = arr => `<ul>${arr.map(d => `<li>${esc(modName(d))}</li>`).join('')}</ul>`;

/* ---------------------------------------------------------------- actions with progress */
async function act(fn, okMsg) {
  S.ownAction = true;
  showTask({running: true, title: t('ops.working'), progress: -1});
  try {
    const r = await fn();
    if (okMsg) toast(typeof okMsg === 'function' ? okMsg(r) : okMsg);
    return r;
  } catch (e) {
    if (!e.data?.broken) toast(e.message, 'err', 7000); // that one is a question
    throw e;
  } finally {
    lastRunning = false; // the result was just shown: the progress poll must not show it again
    S.ownAction = false;
    await refreshState();
    pollTask();
  }
}
function showTask(tk) {
  const el = $('#task');
  if (!tk.running) { el.classList.add('hidden'); return; }
  el.classList.remove('hidden');
  $('#taskTitle').textContent = tk.title || t('ops.working');
  $('#taskDetail').textContent = tk.detail || t('ops.preparing');
  $('.progress', el).classList.toggle('indet', !(tk.progress >= 0));
  $('#taskFill').style.width = tk.progress >= 0 ? (tk.progress * 100).toFixed(1) + '%' : '';
}
let lastRunning = false, lastWarnLen = 0, lastPlays = -1;
async function pollTask() {
  if (S.restarting) return;
  let tk;
  try { tk = await api.get('/api/task'); } catch { return; }
  if (tk.play) runShortcut(tk.play);
  if (tk.plays !== lastPlays) { if (lastPlays >= 0) refreshPlaytime(); lastPlays = tk.plays; }
  if (tk.running || !S.opening) showTask(tk);
  const warn = tk.warn || [];
  if (warn.length > lastWarnLen) warn.slice(lastWarnLen).forEach(w => toast(w, 'warn', 6000));
  lastWarnLen = tk.running ? warn.length : 0;
  if (lastRunning && !tk.running && !S.ownAction) {
    if (tk.error) toast(tk.error, 'err', 7000);
    else if (tk.log && tk.log.length) toast(tk.log[tk.log.length - 1]);
    refreshState();
  }
  lastRunning = tk.running;
}
(function taskLoop() {
  const busy = lastRunning || S.ownAction;
  setTimeout(async () => { if (!document.hidden || busy) await pollTask(); taskLoop(); }, busy ? 400 : 1500);
})();

/* ---------------------------------------------------------------- data */
async function refreshState() {
  try { S.st = await api.get('/api/state'); } catch (e) { toast(e.message, 'err'); return; }
  if (S.st.updated) S.updated = S.st.updated; // said once, by the first answer after an update
  for (const k of ['installed', 'updates', 'orphans', 'profiles', 'unmanaged']) S.st[k] = S.st[k] || [];
  S.st.profiles.forEach(p => { p.mods = p.mods || []; });
  S.st.installed.forEach(r => { r.dependencies = r.dependencies || []; r.files = r.files || []; });
  if (!S.prefsSynced) {
    S.prefsSynced = true;
    const th = S.st.settings.theme;
    if (S.st.settings.themeAuto) followSystem(false);
    else if ((th === 'silk' || th === 'void') && th !== document.documentElement.dataset.theme) applyTheme(th);
    applyContrast(S.st.settings.highContrast);
    const sty = styleFor(S.st.activeGame);
    if (Deco.STYLES.includes(sty) && sty !== Deco.current()) applyStyle(sty);
    const lg = S.st.settings.language;
    if (lg && lg !== I18N.lang) setLanguage(lg, false);
  }
  syncGameTerms();
  renderChrome();
  renderView();
  if (S.st.gameValid && S.st.installed.length) lookBroken();
  if (S.listFrom && S.st.catalogFetched !== S.listFrom && !List.busy && !S.booting) loadCatalog(false, true).catch(() => {}); // installing downloaded a newer one
}
// Translations are written for Silksong (Thunderstore + BepInEx); other games swap in their own words.
let termsFor = null;
function syncGameTerms() {
  const gi = gameInfo();
  if (termsFor === gi.id) return;
  termsFor = gi.id;
  I18N.setTerms(gi.backend === 'modlinks' ? [
    ['BepInExPack_Silksong', gi.loaderName], ['BepInEx/plugins', 'Mods'], ['BepInEx 5', gi.loaderName],
    ['BepInEx', gi.loaderName], ['.cfg', '.json'], ['Thunderstore', gi.sourceName], ['Hollow Knight: Silksong', gi.name],
  ] : null, ['profiles.uploading', 'profiles.codeText', 'profiles.codePlaceholder', 'profiles.codeTextLoomfly', 'settings.protocol', 'settings.protocolHint']);
  I18N.apply();
  const ic = $('#importCode');
  if (ic) ic.dataset.i18nPlaceholder = gi.backend === 'modlinks' ? 'profiles.codePlaceholderLoomfly' : 'profiles.codePlaceholder', ic.placeholder = t(ic.dataset.i18nPlaceholder);
}
// The list of mods: one download at a time, how the last one went, and when to try again on its own.
const List = {
  OLD: 6 * 3600e3, EVERY: 3600e3, WAITS: [15e3, 60e3, 5 * 60e3, 15 * 60e3],
  busy: null, game: '', error: '', fails: 0, next: 0,
  age: () => S.st?.catalogFetched ? Date.now() - new Date(S.st.catalogFetched) : Infinity,
  state() { return this.busy ? 'run' : this.error ? 'err' : this.age() > this.OLD ? 'old' : 'ok'; },
  // Resolves to whether there is a new list.
  download(soft) {
    const game = S.st?.activeGame;
    if (this.busy && this.game === game) return this.busy;
    this.game = game;
    const mine = this.busy = (async () => {
      let error = '';
      try { await api.post('/api/catalog/refresh'); } catch (e) { error = e.message || '?'; }
      if (this.busy !== mine) return false; // the game was changed meanwhile
      this.busy = null;
      this.error = error;
      this.fails = error ? this.fails + 1 : 0;
      this.next = Date.now() + (error ? this.WAITS[Math.min(this.fails, this.WAITS.length) - 1] : this.EVERY);
      if (error && !soft) toast(error, 'err', 7000);
      return !error;
    })();
    this.render();
    return mine;
  },
  reset() { this.busy = null; this.error = ''; this.fails = 0; this.next = 0; },
  render() {
    const b = $('#refreshCatalog'), st = this.state(), none = !S.catalog.length;
    if (!b || !S.st) return;
    const when = I18N.ago(S.st.catalogFetched);
    const [icon, title, text] = {
      run: ['refresh', t('explore.downloading'), ''],
      err: ['alert', t('explore.listFailed'), none ? '' : t('explore.listFailedHint', {when})],
      old: ['alert', none ? '' : t('explore.listOld', {when}), none ? '' : t('explore.listOldHint')],
      ok: ['check', t('explore.listOk'), t('explore.listChecked', {when})],
    }[st];
    b.classList.toggle('btn-primary', st === 'err' || st === 'old');
    b.classList.toggle('btn-secondary', st === 'ok' || st === 'run');
    b.classList.toggle('spin', st === 'run');
    b.disabled = st === 'run';
    $('span', b).textContent = t(st === 'run' ? 'explore.listUpdating' : st === 'err' ? 'explore.listRetry' : 'explore.listUpdate');
    const box = $('#listState'), html = title ? `${ic(icon)}<span><b>${esc(title.replace('Thunderstore', gameInfo().sourceName))}</b> ${esc(text)}</span>` : '';
    box.dataset.state = st;
    box.title = this.error;
    if (box._html !== html) box.innerHTML = box._html = html;
  },
  // Every little while: the time on screen, a list that is getting old, or one that couldn't be downloaded.
  tick() {
    if (!S.st || S.booting || document.hidden) return;
    if (S.view === 'explore') this.render();
    const quiet = ['explore', 'installed', 'updates', 'profiles'].includes(S.view) && $('#modal').classList.contains('hidden') && !lastRunning && !S.ownAction;
    if (this.busy || !quiet || Date.now() < this.next) return;
    if (!S.catalog.length || S.st.settings.autoRefresh && (this.error || this.age() > this.EVERY)) loadCatalog(true, true);
  },
};
setInterval(() => List.tick(), 15e3);
addEventListener('online', () => { if (List.error) { List.next = 0; List.tick(); } });
document.addEventListener('visibilitychange', () => List.tick());

async function loadCatalog(refresh, soft = false) {
  const ok = refresh ? await List.download(soft) : true;
  const c = await api.get('/api/catalog');
  S.listFrom = c.fetched;
  S.catalog = (c.packages || []).map(p => ({...p, categories: p.categories || [], deps: p.deps || []}));
  S.categories = c.categories || [];
  S.byName = new Map(S.catalog.map(p => [p.fullName.toLowerCase(), p]));
  loadNews();
  if (!refresh) { S.soft = soft && S.view === 'explore'; try { renderView(); } finally { S.soft = false; } return ok; }
  S.soft = soft && S.view === 'explore';
  try { await refreshState(); } finally { S.soft = false; }
  return ok;
}
const installedMap = () => new Map((S.st?.installed || []).map(r => [r.fullName.toLowerCase(), r]));
const updateMap = () => new Map((S.st?.updates || []).map(u => [u.fullName.toLowerCase(), u]));

/* ---------------------------------------------------------------- language */
function setLanguage(code, persist = true) {
  I18N.setLang(code);
  I18N.apply();
  $('#setLang').value = I18N.lang;
  if (persist) api.post('/api/settings', {language: I18N.lang}).catch(() => {});
  renderChrome();
  renderView();
  if (S.selected && $('#detail').classList.contains('open')) openDetail(S.selected);
}

const gameInfo = () => S.st?.gameInfo || {id: 'silksong', name: 'Hollow Knight: Silksong', shortName: 'Silksong', subtitle: 'Silksong', backend: 'bepinex', loaderName: 'BepInEx', sourceName: 'Thunderstore'};
const isHK = () => gameInfo().backend === 'modlinks';

async function switchGame(gameId) {
  if (!S.st || S.st.activeGame === gameId) return;
  try {
    await api.post('/api/game/switch', {game: gameId});
  } catch (e) {
    toast(e.message, 'err');
    return;
  }
  S.cat = ''; S.q = ''; S.qi = ''; S.page = 1; S.selected = null; S.listFrom = null; List.reset();
  S.sort = gameId === 'hollowknight' ? 'dependants' : 'downloads';
  if ($('#sort')) $('#sort').value = S.sort;
  S.cfgPath = null; S.cfgDirty = false; S.cfgText = '';
  if ($('#search')) $('#search').value = '';
  if ($('#searchInstalled')) $('#searchInstalled').value = '';
  closeDetail();
  await refreshState();
  applyGameStyle($(`[data-game-set=${gameId}]`));
  if (!S.st.gameValid) findGames(true).catch(() => {});
  await loadCatalog(false);
  if (!S.catalog.length || S.st.settings.autoRefresh) {
    await loadCatalog(true, S.catalog.length > 0);
  }
}

/* ---------------------------------------------------------------- chrome */
function renderChrome() {
  const st = S.st;
  if (!st) return;
  const gi = gameInfo();
  const bs = $('#brandSub'); if (bs) bs.textContent = gi.subtitle || gi.shortName;
  const lt = $('#launchGameTitle'); if (lt) lt.textContent = gi.name;
  const lp = $('#logTabPrimary'); if (lp) lp.textContent = isHK() ? 'ModLog' : 'BepInEx';
  $$('[data-game-set]').forEach(b => {
    const on = b.dataset.gameSet === (st.activeGame || 'silksong');
    b.classList.toggle('on', on);
    b.setAttribute('aria-checked', on ? 'true' : 'false');
  });
  if (typeof paintDevNav === 'function') paintDevNav();
  $('#cntInstalled').textContent = st.installed.length || '';
  const nUp = st.updates.length + (st.loaderUpdate ? 1 : 0);
  $('#cntUpdates').textContent = nUp || '';
  $('#modeModded').classList.toggle('on', st.modsActive);
  $('#modeVanilla').classList.toggle('on', !st.modsActive);
  $('#play').disabled = !st.gameValid;
  const sel = $('#profileSelect');
  const cur = st.settings.activeProfile || '';
  sel.innerHTML = `<option value="">${esc(t('profiles.none'))}</option>` + st.profiles.map(p => `<option>${esc(p.name)}</option>`).join('');
  sel.value = cur;
  const gs = $('#gameStatus');
  const on = st.installed.filter(r => r.enabled).length;
  if (!st.gameValid) gs.innerHTML = `<span class="dot bad"></span>${esc(t('status.notFound'))}`;
  else if (!st.loader) gs.innerHTML = `<span class="dot warn"></span>${esc(isHK() ? t('status.noLoader').replace('BepInEx', gi.loaderName) : t('status.noLoader'))}`;
  else if (!st.modsActive) gs.innerHTML = `<span class="dot"></span>${esc(t('status.vanilla'))}`;
  else gs.innerHTML = `<span class="dot ok"></span>${esc(t('status.active', {count: on}))}`;
  gs.title = st.gamePath || '';
  renderPlaytime();
  renderBisect();
  AppUpdate.render();
  // badge shows the running version (major.minor); development builds keep the default
  const mv = /^v?(\d+\.\d+)/.exec(st.version || ''); if (mv) $('#brandVer').textContent = mv[1];
  renderPlatformNotes();
  renderDeck();
}

// Linux/macOS: what the user still has to set outside Loomfly for BepInEx mods to load.
function renderPlatformNotes() {
  const run = S.st?.run || {}, bep = gameInfo().backend === 'bepinex' && S.st?.gameValid;
  let text = '', code = '';
  if (bep && run.steamLine && !run.steamLineSet && !run.viaSteam) { text = t('platform.steam'); code = run.steamLine; }
  else if (bep && run.steamLine) text = '';
  else if (bep && run.wine && run.store === 'steam') { text = t('platform.proton'); code = 'WINEDLLOVERRIDES="winhttp=n,b" %command%'; }
  else if (bep && run.wine) { text = t('platform.wine'); code = 'WINEDLLOVERRIDES="winhttp=n,b"'; }
  else if (bep && run.native && run.store === 'steam' && !run.viaSteam) { text = t('platform.native'); code = './run_bepinex.sh %command%'; }
  $$('.platform-note').forEach(el => {
    el.classList.toggle('hidden', !text);
    if (text) el.innerHTML = `<span>${ic('alert')} ${esc(text)}</span><code class="pn-code">${esc(code)}</code><button class="btn btn-secondary btn-sm" data-act="copyText" data-text="${esc(code)}">${esc(t('common.copy'))}</button>${code === run.steamLine && S.st.deck?.canSetLine ? `<button class="btn btn-primary btn-sm" data-act="steamline">${esc(t('deck.lineDo'))}</button>` : ''}`;
  });
}
/* ---------------------------------------------------------------- views */
const VIEWS = ['explore', 'installed', 'updates', 'profiles', 'config', 'dev', 'logs', 'themes', 'settings'];
const discardConfig = () => confirmBox(t('config.discardTitle'), t('config.discardConfirm'), t('config.discard'), true);
function setView(v) {
  if (!VIEWS.includes(v) || v === 'dev' && !(S.st?.settings.devTools || S.st?.trial)) v = 'explore';
  if (S.view === 'config' && v !== 'config' && S.cfgDirty) { discardConfig().then(ok => { if (ok) { S.cfgDirty = false; setView(v); } }); return; }
  S.view = v;
  document.documentElement.dataset.page = v;
  CSelect.close();
  $$('.view').forEach(el => el.classList.toggle('on', el.id === 'view-' + v));
  $$('.nav [data-view]').forEach(el => { el.classList.toggle('on', el.dataset.view === v); el.setAttribute('aria-current', el.dataset.view === v ? 'page' : 'false'); });
  closeDetail();
  renderView();
  $('#main').scrollTop = 0;
}
function renderView() {
  if (!S.st || S.booting) return; // while starting, the page is drawn once, when everything has arrived
  ({explore: renderExplore, installed: renderInstalled, updates: renderUpdates, profiles: renderProfiles,
    config: renderConfigList, logs: loadLog, dev: renderDev, themes: renderThemes, settings: renderSettings})[S.view]?.();
}
function emptyState(icon, title, text, btn = '') {
  return `<div class="empty"><div class="empty-ic">${ic(icon)}</div><strong>${esc(title)}</strong><p>${esc(text)}</p>${btn}</div>`;
}

/* -------- explore */
const FAV = '\u2665'; // the favourites entry of the category list
function visibleCatalog() {
  const s = S.st.settings;
  return S.catalog.filter(p => (s.showNSFW || !p.nsfw) && (s.showDeprecated || !p.deprecated));
}
function renderCategories() {
  const base = visibleCatalog();
  const counts = {};
  base.forEach(p => p.categories.forEach(c => { counts[c] = (counts[c] || 0) + 1; }));
  const cats = S.categories.filter(c => counts[c]).sort((a, b) => counts[b] - counts[a]);
  const nFav = base.filter(p => isFav(p.fullName)).length;
  paint($('#categoryList'), [['', t('explore.all'), base.length], ...(nFav || S.cat === FAV ? [[FAV, t('explore.favorites'), nFav]] : []), ...cats.map(c => [c, catName(c), counts[c]])]
    .map(([v, label, n]) => `<button class="cat ${S.cat === v ? 'on' : ''}" data-cat="${esc(v)}"><span class="cat-name">${v === FAV ? ic('heart') : ''}${esc(label)}</span><span class="n">${I18N.num(n)}</span></button>`));
}
function syncSortOptions() {
  const sel = $('#sort');
  const info = $('#hkSortInfo');
  const hk = isHK();
  if (info) info.classList.toggle('hidden', !hk);
  if (!sel) return;
  for (const opt of sel.options) {
    if (['downloads', 'rating', 'updated', 'created'].includes(opt.value)) {
      opt.hidden = hk;
      opt.disabled = hk;
    } else if (opt.value === 'dependants') {
      opt.hidden = false;
      opt.disabled = false;
    }
  }
  if (hk && !['dependants', 'name'].includes(S.sort)) {
    S.sort = 'dependants';
    sel.value = S.sort;
  } else if (!hk && !['downloads', 'rating', 'updated', 'created', 'dependants', 'name'].includes(S.sort)) {
    S.sort = 'downloads';
    sel.value = S.sort;
  }
}
function filteredCatalog() {
  const q = S.q.trim().toLowerCase();
  const im = installedMap();
  const list = visibleCatalog().filter(p =>
    (!S.cat || (S.cat === FAV ? isFav(p.fullName) : p.categories.includes(S.cat))) &&
    (!S.hideInstalled || !im.has(p.fullName.toLowerCase())) &&
    (!S.onlyRecent || isRecent(p)) &&
    (!q || pretty(p.name).toLowerCase().includes(q) || p.owner.toLowerCase().includes(q) || p.description.toLowerCase().includes(q)));
  const byName = (a, b) => pretty(a.name).localeCompare(pretty(b.name), I18N.lang);
  const cmp = {
    downloads: (a, b) => (b.downloads - a.downloads) || (b.dependants - a.dependants) || byName(a, b),
    rating: (a, b) => (b.rating - a.rating) || (b.dependants - a.dependants) || byName(a, b),
    updated: (a, b) => (b.updated || '').localeCompare(a.updated || '') || byName(a, b),
    created: (a, b) => (b.created || '').localeCompare(a.created || '') || byName(a, b),
    dependants: (a, b) => (b.dependants - a.dependants) || byName(a, b),
    name: byName,
  }[S.sort] || byName;
  list.sort(cmp);
  if (q) list.sort((a, b) => (pretty(b.name).toLowerCase().startsWith(q) ? 1 : 0) - (pretty(a.name).toLowerCase().startsWith(q) ? 1 : 0));
  return list;
}
// Mods put in the folder by hand (or by another manager) are named after it.
const plain = s => s.toLowerCase().replace(/[^\p{L}\p{N}]/gu, '');
const isOutside = p => (S.st.unmanaged || []).some(u => isHK() ? plain(p.name) === plain(u) : u === p.fullName);
function cardAction(p, rec, up) {
  if (!rec) return `${isOutside(p) ? `<span class="pill ghost" title="${esc(t('explore.outsideTip'))}">${ic('folder')}${esc(t('badge.outside'))}</span>` : ''}<button class="btn btn-secondary btn-sm" data-act="install" data-name="${esc(p.fullName)}">${ic('download')}${esc(t('common.install'))}</button>`;
  if (up) return `<button class="btn btn-primary btn-sm" data-act="install" data-name="${esc(p.fullName)}">${ic('arrowUp')}${esc(t('common.update'))}</button>`;
  return rec.enabled ? `<span class="pill green">${ic('check')}${esc(t('badge.installed'))}</span>` : `<span class="pill">${esc(t('badge.disabled'))}</span>`;
}
function cardHTML(p, rec, up) {
  const tags = p.categories.slice(0, 3).map(c => `<span class="pill ghost">${esc(catName(c))}</span>`);
  if (p.deprecated) tags.unshift(`<span class="pill red">${esc(t('badge.deprecated'))}</span>`);
  if (isRecent(p)) tags.push(recentPill(p));
  if (p.deps.length) tags.push(`<span class="pill ghost" title="${esc(t('explore.depsTip', {count: p.deps.length}))}">${ic('gitBranch')}${I18N.num(p.deps.length)}</span>`);
  const statsHTML = isHK() && !p.downloads && !p.updated
    ? `<span title="${esc(t('detail.version'))}">${ic('package')}<strong>${esc(p.version || '—')}</strong></span>${ageOf(p.released) ? `<span class="age ${ageOf(p.released)}" title="${esc(ageTip(p.released))}">${ic(AGE_ICON[ageOf(p.released)])}${esc(I18N.ago(p.released))}</span>` : ''}${p.dependants ? `<span title="${esc(t('detail.usedBy', {count: p.dependants}))}">${ic('gitBranch')}${I18N.num(p.dependants)}</span>` : ''}`
    : `<span title="${esc(t('explore.downloadsTip'))}">${ic('download')}<strong>${I18N.compact(p.downloads)}</strong></span>
        ${ageOf(p.released) ? `<span class="age ${ageOf(p.released)}" title="${esc(ageTip(p.released))}">${ic(AGE_ICON[ageOf(p.released)])}${esc(I18N.ago(p.released))}</span>` : `<span title="${esc(t('explore.updatedTip'))}">${ic('history')}${esc(I18N.ago(p.updated))}</span>`}`;
  return `<article class="card ${S.selected === p.fullName ? 'sel' : ''}" data-open="${esc(p.fullName)}">
    ${thumb(p.icon, p.name)}
    <div class="card-body">
      <div class="card-title"><span class="name">${esc(pretty(p.name))}</span><span class="by">${esc(p.owner)}</span></div>
      <div class="card-desc">${esc(p.description)}</div>
      <div class="card-tags">${tags.join('')}</div>
    </div>
    <div class="card-side">
      <div class="stats">
        ${statsHTML}
      </div>
      <div class="card-act">${favBtn(p.fullName)}${cardAction(p, rec, up)}</div>
    </div>
  </article>`;
}
function onboardingHTML() {
  const st = S.st, gi = gameInfo();
  const step1 = st.gameValid, step2 = !!st.loader;
  const title = isHK() ? t('onboard.title').replace(/Silksong/g, gi.shortName) : t('onboard.title');
  const step2Title = isHK() ? t('onboard.step2').replace('BepInEx', gi.loaderName) : t('onboard.step2');
  const installBtn = isHK() ? t('onboard.installLoader').replace('BepInEx', gi.loaderName) : t('onboard.installLoader');
  return `<section class="onboard">
    <div class="onboard-intro"><h2>${esc(title)}</h2><p>${esc(t('onboard.text').replace('Thunderstore', gi.sourceName))}</p></div>
    <div class="onboard-steps">
      <div class="step ${step1 ? 'done' : 'current'}"><span class="step-n">${step1 ? ic('check') : '1'}</span><div>
        <strong>${esc(t('onboard.step1'))}</strong>
        <p>${step1 ? esc(st.gamePath) : esc(t('onboard.step1Missing'))}</p>
        ${step1 ? '' : `<div class="row-btns"><button class="btn btn-primary btn-sm" data-act="detect">${esc(t('onboard.searchAgain'))}</button><button class="btn btn-secondary btn-sm" data-act="pick">${esc(t('onboard.pickExe'))}</button></div><div class="detect" id="welcomeDetect"></div>`}
      </div></div>
      <div class="step ${step2 ? 'done' : step1 ? 'current' : ''}"><span class="step-n">${step2 ? ic('check') : '2'}</span><div>
        <strong>${esc(step2Title)}</strong>
        <p>${esc(t('onboard.step2Text'))}</p>
        ${step2 ? '' : `<div class="row-btns"><button class="btn ${step1 ? 'btn-primary' : 'btn-secondary'} btn-sm" data-act="loader" ${step1 ? '' : 'disabled'}>${esc(installBtn)}</button></div>`}
      </div></div>
    </div>
  </section>`;
}
function renderFeatured() {
  const el = $('#featured');
  document.documentElement.classList.toggle('narrowed', !!(S.q || S.cat)); // the list moves up under the painting
  if (S.q || S.cat) { paint(el, []); return; }
  const im = installedMap();
  const cutoff = Date.now() - 60 * 86400e3;
  // things to play with, not the libraries other mods are built on
  const dull = ['Libraries', 'Library', 'Modpacks'];
  let pool = visibleCatalog().filter(p => !p.deprecated && !p.categories.some(c => dull.includes(c)) && p.description);
  if (isHK()) {
    const fun = pool.filter(p => p.categories.some(c => ['Gameplay', 'Boss', 'Bosses', 'Cosmetic', 'Expansion', 'Expansions', 'Charm'].includes(c)));
    if (fun.length >= 4) pool = fun;
  }
  let picks;
  if (isHK()) {
    picks = [...pool].sort((a, b) => (b.dependants - a.dependants) || pretty(a.name).localeCompare(pretty(b.name), I18N.lang)).slice(0, 4);
  } else {
    picks = pool.filter(p => new Date(p.updated) > cutoff).sort((a, b) => b.rating - a.rating || b.downloads - a.downloads).slice(0, 4);
    if (picks.length < 4) picks = [...pool].sort((a, b) => b.rating - a.rating).slice(0, 4);
  }
  const labels = isHK()
    ? [t('explore.featuredPopular'), t('explore.featuredPick'), t('explore.featuredPick'), t('explore.featuredPick')] // ModLinks has no ratings
    : [t('explore.featuredTop'), t('explore.featuredRising'), t('explore.featuredPopular'), t('explore.featuredPick')];
  paint(el, [`<h2 class="section-title"><span class="ornament"></span>${esc(t('explore.featured'))}</h2>`, `<div class="feat-grid">${picks.map((p, i) => {
    const rec = im.get(p.fullName.toLowerCase());
    const byLine = isHK() && !p.downloads
      ? `${p.owner}${p.version ? ` · v${p.version}` : ''}`
      : t('explore.byDownloads', {owner: p.owner, downloads: I18N.compact(p.downloads)});
    return `<article class="feat" data-open="${esc(p.fullName)}">
      <div class="feat-bg" style="background-image:url('${esc(p.icon)}')"></div>
      <div class="feat-top">${thumb(p.icon, p.name)}<span class="rank">${esc(labels[i])}</span></div>
      <div><h3>${esc(pretty(p.name))}</h3><span class="by">${esc(byLine)}</span></div>
      <p>${esc(p.description)}</p>
      <div class="feat-act">${rec ? `<span class="pill green">${ic('check')}${esc(t('badge.installed'))}</span>` : `<button class="btn btn-primary btn-sm" data-act="install" data-name="${esc(p.fullName)}">${ic('download')}${esc(t('common.install'))}</button>`}</div>
    </article>`;
  }).join('')}</div>`]);
}
// Fills el with a list of HTML pieces. After the silent refresh at startup (S.soft) only the pieces that
// really changed are touched, so the page doesn't rebuild itself (and reload its icons) in front of the user.
function paint(el, parts) {
  const old = el._parts;
  if (S.soft && old && old.length === parts.length && el.children.length === parts.length) {
    parts.forEach((h, i) => { if (h !== old[i]) { const tpl = document.createElement('template'); tpl.innerHTML = h; el.children[i].replaceWith(tpl.content.firstElementChild); } });
  } else el.innerHTML = parts.join('');
  el._parts = parts;
}
function renderExplore() {
  const st = S.st;
  renderNews();
  syncSortOptions();
  $('#onboarding').innerHTML = (!st.gameValid || (!st.loader && !st.installed.length)) ? onboardingHTML() : '';
  $('#setDeprecated').checked = st.settings.showDeprecated;
  $('#setNSFW').checked = st.settings.showNSFW;
  $('#fltInstalled').checked = S.hideInstalled;
  renderRecentFilter();
  const list = $('#exploreList');
  List.render();
  if (!S.catalog.length) {
    $('#catalogInfo').textContent = '';
    paint($('#featured'), []);
    list._parts = null;
    if (List.error && !List.busy) { list.innerHTML = emptyState('alert', t('explore.listNone'), t('explore.listNoneHint')); return; }
    list.innerHTML = Array.from({length: 5}, () => `<div class="card" style="cursor:default"><div class="thumb"></div><div><div class="skeleton" style="width:40%"></div><div class="skeleton" style="width:85%"></div><div class="skeleton" style="width:60%"></div></div><div></div></div>`).join('');
    return;
  }
  renderCategories();
  const items = filteredCatalog();
  const gi = gameInfo();
  $('#catalogInfo').textContent = t('explore.catalogInfo')
    .replace('Thunderstore', gi.sourceName)
    .replace('Hollow Knight: Silksong', gi.name) + gameDateText();
  lookDatesSoon();
  const nUp = st.updates.length + (st.loaderUpdate ? 1 : 0);
  paint($('#heroStats'), [`<div><b>${I18N.num(visibleCatalog().length)}</b><span>${esc(t('explore.statMods'))}</span></div>`,
    `<div><b>${I18N.num(st.installed.length)}</b><span>${esc(t('explore.statInstalled'))}</span></div>`,
    `<div><b class="${nUp ? 'red' : ''}">${I18N.num(nUp)}</b><span>${esc(t('explore.statUpdates', {count: nUp}))}</span></div>`]);
  renderFeatured();
  const im = installedMap(), um = updateMap();
  const shown = items.slice(0, S.page * S.perPage);
  paint(list, shown.length ? shown.map(p => cardHTML(p, im.get(p.fullName.toLowerCase()), um.get(p.fullName.toLowerCase())))
    : [S.cat === FAV && !S.q ? emptyState('heart', t('explore.favorites'), t('explore.noFavorites')) : emptyState('search', t('explore.noResults'), S.q ? t('explore.noResultsQuery', {q: S.q}) : t('explore.noResultsFilters'),
      `<button class="btn btn-secondary" data-act="clearFilters">${esc(t('explore.clearFilters'))}</button>`)]);
  const lm = $('#loadMore');
  const rest = items.length - shown.length;
  lm.classList.toggle('hidden', rest <= 0);
  lm.textContent = t('explore.showMore', {n: Math.min(S.perPage, rest), total: rest});
}

/* -------- installed */
function renderInstalled() {
  const st = S.st, um = updateMap();
  const all = st.installed;
  const counts = {all: all.length, on: all.filter(r => r.enabled).length, off: all.filter(r => !r.enabled).length, up: all.filter(r => um.has(r.fullName.toLowerCase())).length};
  const old = new Set(st.beforeMilestone), oldTab = old.size ? [['old', t('since.instOlder', {name: milestone().name})]] : [];
  counts.old = old.size;
  if (S.instFilter === 'old' && !old.size) S.instFilter = 'all';
  $('#instFilter').innerHTML = [['all', t('installed.filterAll')], ['on', t('installed.filterOn')], ['off', t('installed.filterOff')], ['up', t('installed.filterUpdates')], ...oldTab]
    .map(([k, l]) => `<button data-inst="${k}" class="${S.instFilter === k ? 'on' : ''}">${esc(l)}<span class="n">${I18N.num(counts[k])}</span></button>`).join('');
  $('#installedInfo').textContent = !all.length ? t('installed.infoEmpty')
    : st.settings.activeProfile ? t('installed.infoProfile', {on: counts.on, total: all.length, profile: st.settings.activeProfile})
    : t('installed.info', {on: counts.on, total: all.length});
  lookDatesSoon();
  const q = S.qi.trim().toLowerCase();
  const mods = all.filter(r => {
    if (S.instFilter === 'on' && !r.enabled) return false;
    if (S.instFilter === 'off' && r.enabled) return false;
    if (S.instFilter === 'up' && !um.has(r.fullName.toLowerCase())) return false;
    if (S.instFilter === 'old' && !old.has(r.fullName)) return false;
    return !q || pretty(r.name).toLowerCase().includes(q) || r.owner.toLowerCase().includes(q);
  });
  const tb = $('#installedTable');
  if (!all.length) {
    tb.innerHTML = emptyState('package', t('installed.emptyTitle'), t('installed.emptyText'),
      `<button class="btn btn-primary" data-go="explore">${ic('compass')}${esc(t('installed.browse'))}</button>`);
  } else if (!mods.length) {
    tb.innerHTML = emptyState('search', t('installed.noMatchTitle'), t('installed.noMatchText'));
  } else {
    tb.innerHTML = `<div class="thead"><span>${esc(t('installed.colMod'))}</span><span>${esc(t('installed.colVersion'))}</span><span>${esc(t('installed.colSource'))}</span><span class="end">${esc(t('installed.colEnabled'))}</span></div>` +
      mods.map(r => {
        const p = S.byName.get(r.fullName.toLowerCase());
        const up = um.get(r.fullName.toLowerCase());
        const origin = r.local ? `<span class="pill">${ic('file')}${esc(t('installed.srcFile'))}</span>`
          : r.dependency ? `<span class="pill ghost" title="${esc(t('installed.srcDependencyTip'))}">${ic('gitBranch')}${esc(t('installed.srcDependency'))}</span>`
          : `<span class="pill ghost">${ic('box')}${esc(gameInfo().sourceName)}</span>`;
        const ver = up ? `<span class="arrow"><span class="from">${esc(verText(up.from))}</span>→<span class="to">${esc(up.to)}</span></span>` : `<span class="ver">${esc(verText(r.version))}</span>${r.pinned ? `<span class="pin-mark" title="${esc(t('detail.pinnedTip'))}">${ic('pin')}</span>` : ''}`;
        const legacy = r.local && /^Instalado desde (.+)$/.exec(r.description || '');
        const desc = r.local && r.description?.startsWith('local:') ? t('installed.fromFile', {file: r.description.slice(6)}) : legacy ? t('installed.fromFile', {file: legacy[1]}) : (r.description || '');
        return `<div class="tr ${r.enabled ? '' : 'off'} ${S.selected === r.fullName ? 'sel' : ''}" data-open="${p ? esc(r.fullName) : ''}">
          <div class="cell-mod">${thumb(r.icon || p?.icon, r.name, 'thumb-sm')}<div class="t"><span class="name-row"><span class="name">${esc(pretty(r.name))}</span>${brokenPill(r.fullName)}</span><span class="sub">${esc(r.owner)} · ${esc(desc)}</span></div></div>
          <div class="cell-ver">${ageIcon(st.modDates?.[r.fullName], r.fullName)}${ver}</div>
          <div class="cell-src">${origin}</div>
          <div class="cell-end">
            ${up ? `<button class="btn btn-primary btn-sm btn-icon" data-act="install" data-name="${esc(r.fullName)}" title="${esc(t('detail.updateTo', {v: up.to}))}">${ic('arrowUp')}</button>` : ''}
            ${p ? favBtn(r.fullName) : ''}
            <button class="btn btn-ghost btn-sm btn-icon" data-act="openmod" data-name="${esc(r.fullName)}" title="${esc(t('common.openFolder'))}">${ic('folder')}</button>
            <button class="btn btn-ghost btn-sm btn-icon" data-act="uninstall" data-name="${esc(r.fullName)}" title="${esc(t('common.uninstall'))}">${ic('trash')}</button>
            <input type="checkbox" class="switch" data-act="toggle" data-name="${esc(r.fullName)}" ${r.enabled ? 'checked' : ''} aria-label="${esc(t('installed.enableAria', {name: pretty(r.name)}))}">
          </div></div>`;
      }).join('');
  }
  const on = $('#orphanNote');
  if (st.orphans.length) {
    on.classList.remove('hidden');
    on.innerHTML = `<span>${ic('alert')} ${esc(t('installed.orphans', {count: st.orphans.length, list: I18N.list(st.orphans.map(modName))}))}</span><button class="btn btn-secondary btn-sm" data-act="orphans">${esc(t('installed.removeOrphans'))}</button>`;
  } else on.classList.add('hidden');
  const un = $('#unmanagedNote');
  if (st.unmanaged.length) {
    un.classList.remove('hidden');
    un.innerHTML = `<span>${esc(t('installed.unmanaged', {count: st.unmanaged.length, list: I18N.list(st.unmanaged)}))}</span><button class="btn btn-secondary btn-sm" data-act="adopt">${esc(t('adopt.btn'))}</button>`;
  } else un.classList.add('hidden');
}

/* -------- updates */
function renderUpdates() {
  const st = S.st, ups = st.updates;
  const total = ups.length + (st.loaderUpdate ? 1 : 0);
  $('#updatesInfo').textContent = (total ? t('updates.available', {count: total}) : t('updates.checked', {when: I18N.ago(st.catalogFetched)})) + (List.error ? ' · ' + t('explore.listFailed') : '');
  $('#updateAll').disabled = !ups.length;
  $('#showChanges').classList.toggle('hidden', !ups.length); // there is nothing to show
  const pinned = st.installed.filter(r => r.pinned), pn = $('#pinnedNote');
  pn.classList.toggle('hidden', !pinned.length);
  pn.innerHTML = pinned.length ? `<span>${ic('pin')} ${esc(t('updates.pinned', {count: pinned.length, list: I18N.list(pinned.map(r => pretty(r.name)))}))}</span>` : '';
  const tb = $('#updatesTable');
  renderWaiting();
  if (!total) { tb.innerHTML = emptyState('checkCircle', t('updates.upToDateTitle'), t('updates.upToDateText')); return; }
  let h = `<div class="thead"><span>${esc(t('installed.colMod'))}</span><span>${esc(t('installed.colVersion'))}</span><span>${esc(t('updates.colReleased'))}</span><span></span></div>`;
  if (st.loaderUpdate) h += `<div class="tr"><div class="cell-mod"><div class="thumb thumb-sm ph">${esc(gameInfo().loaderName[0] || 'B')}</div><div class="t"><span class="name">${esc(gameInfo().loaderName)}</span><span class="sub">${esc(t('updates.loader'))}</span></div></div>
    <div class="cell-ver"><span class="arrow"><span class="from">${esc(st.loader.version)}</span>→<span class="to">${esc(st.loaderUpdate)}</span></span></div><div class="cell-src muted">—</div>
    <div class="cell-end"><button class="btn btn-primary btn-sm" data-act="loader">${esc(t('common.update'))}</button></div></div>`;
  h += ups.map(u => {
    const p = S.byName.get(u.fullName.toLowerCase());
    return `<div class="tr" data-open="${esc(u.fullName)}"><div class="cell-mod">${thumb(p?.icon, u.name, 'thumb-sm')}<div class="t"><span class="name">${esc(pretty(u.name))}</span><span class="sub">${esc(p?.owner || '')}</span>${waitNote(S.waiting.get(u.fullName))}</div></div>
      <div class="cell-ver"><span class="arrow"><span class="from">${esc(verText(u.from))}</span>→<span class="to">${esc(u.to)}</span></span></div>
      <div class="cell-src muted">${esc(I18N.ago(p?.updated))}</div>
      <div class="cell-end"><button class="btn btn-ghost btn-sm" data-act="changes" data-name="${esc(u.fullName)}" aria-expanded="${S.changes.has(u.fullName)}">${esc(t('updates.changes'))}</button><button class="btn btn-primary btn-sm" data-act="install" data-name="${esc(u.fullName)}">${esc(t('common.update'))}</button></div></div>${S.changes.has(u.fullName) ? `<div class="changes" data-changes="${esc(u.fullName)}">${changesHTML(u)}</div>` : ''}`;
  }).join('');
  tb.innerHTML = h;
  loadChanges();
}

/* -------- profiles */
function renderProfiles() {
  const st = S.st, cur = st.settings.activeProfile;
  const el = $('#profilesList');
  renderCollections();
  if (!st.profiles.length) {
    el.classList.add('is-empty');
    el.innerHTML = `<div class="table">${emptyState('layers', t('profiles.emptyTitle'), t('profiles.emptyText'),
      `<button class="btn btn-primary" data-act="newProfile">${ic('plus')}${esc(t('profiles.create'))}</button>`)}</div>`;
    return;
  }
  el.classList.remove('is-empty');
  const im = installedMap();
  el.innerHTML = st.profiles.map((p, idx) => {
    const active = p.name === cur;
    const icons = p.mods.slice(0, 6).map(m => { const c = S.byName.get(m.toLowerCase()) || im.get(m.toLowerCase()); return thumb(c?.icon, modName(m)); }).join('');
    return `<article class="pcard ${active ? 'active' : ''}">
      <div class="pcard-head">
        <div class="t"><h3>${esc(p.name)}</h3><div class="meta">${esc(t('profiles.meta', {count: p.mods.length, when: I18N.ago(p.created)}))}</div>${playText(p.name) ? `<div class="meta">${esc(playText(p.name))}</div>` : ''}${ownPills(p)}</div>
        ${active ? `<span class="pill green">${ic('check')}${esc(t('profiles.activeBadge'))}</span>` : ''}
        <div class="menu-wrap">
          <button class="btn btn-ghost btn-sm btn-icon" data-menu="pm-${idx}" title="${esc(t('common.moreActions'))}">${ic('more')}</button>
          <div class="menu" id="pm-${idx}">
            <button data-act="pdup" data-name="${esc(p.name)}">${ic('copy')}${esc(t('dup.menu'))}</button>
            <button data-act="pshortcut" data-name="${esc(p.name)}">${ic('monitor')}${esc(t('shortcut.menu'))}</button>
            ${st.ownSaves || p.ownSaves ? `<button data-act="pown" data-what="saves" data-name="${esc(p.name)}">${ic('save')}${esc(t(p.ownSaves ? 'own.savesOff' : 'own.savesOn'))}</button>` : ''}
            <button data-act="pown" data-what="config" data-name="${esc(p.name)}">${ic('sliders')}${esc(t(p.ownConfig ? 'own.configOff' : 'own.configOn'))}</button>
            ${st.run?.store === 'xbox' && !p.args ? '' : `<button data-act="pargs" data-name="${esc(p.name)}">${ic('terminal')}${esc(t('args.menu'))}</button>`}
            <button data-act="pshare" data-name="${esc(p.name)}">${ic('share')}${esc(t('profiles.share'))}</button>
            <button data-act="pexport" data-name="${esc(p.name)}">${ic('download')}${esc(t('profiles.export'))}</button>
            <button data-act="prename" data-name="${esc(p.name)}">${ic('pencil')}${esc(t('common.rename'))}</button>
            <hr><button class="danger" data-act="pdelete" data-name="${esc(p.name)}">${ic('trash')}${esc(t('common.delete'))}</button>
          </div>
        </div>
      </div>
      <div class="stack">${icons || `<span class="muted small">${esc(t('profiles.noMods'))}</span>`}${p.mods.length > 6 ? `<span class="more">+${I18N.num(p.mods.length - 6)}</span>` : ''}</div>
      <div class="pcard-foot">
        <span class="grow muted small" title="${esc(I18N.list(p.mods.map(modName)))}">${esc(I18N.list(p.mods.slice(0, 3).map(modName)))}${p.mods.length > 3 ? '…' : ''}</span>
        ${active ? '' : `<button class="btn btn-secondary btn-sm" data-act="papply" data-name="${esc(p.name)}">${esc(t('profiles.use'))}</button>`}
      </div>
    </article>`;
  }).join('');
}

/* -------- config */
// "com.author.SomeMod.cfg" and "SomeMod.GlobalSettings.json" are both just "SomeMod" to a person.
function cfgTitle(name) {
  const base = name.replace(/\.(cfg|json)$/i, '').replace(/\.GlobalSettings$/i, ''), seg = base.split('.');
  return pretty(seg.length > 2 && /^[a-z]{2,8}$/.test(seg[0]) ? seg[seg.length - 1] : base);
}
async function renderConfigList() {
  let files = [];
  try { files = (await api.get('/api/configs')).files || []; } catch { /* */ }
  const q = $('#configFilter').value.trim().toLowerCase();
  const shown = files.filter(f => !q || f.path.toLowerCase().includes(q) || (f.owner || '').toLowerCase().includes(q));
  const keys = !files.length || q ? '' : keysRow(S.keysOpen && !S.cfgPath);
  $('#configList').innerHTML = keys + (shown.map(f => `<button class="file ${f.path === S.cfgPath ? 'on' : ''}" data-cfg="${esc(f.path)}">${ic('fileCode')}<div class="t"><span>${esc(cfgTitle(f.name))}</span><small>${esc(f.owner ? pretty(f.owner) : f.path)}</small></div></button>`).join('')
    || `<p class="muted small" style="padding:8px 10px">${esc(files.length ? t('config.noMatch') : t('config.noFiles'))}</p>`);
  if (!S.cfgPath && S.keysOpen && files.length) drawKeys();
  else if (!S.cfgPath) $('#configEditor').innerHTML = emptyState('sliders', t('config.pickTitle'), t('config.pickText'));
}
function parseCfg(text) {
  const lines = text.split(/\r?\n/);
  const sections = [];
  const fresh = () => ({desc: [], type: '', def: '', values: null, range: null});
  let sec = {name: '', entries: []}, pend = fresh();
  sections.push(sec);
  lines.forEach((line, i) => {
    const tr = line.trim();
    let m;
    if ((m = tr.match(/^\[(.+)\]$/))) { sec = {name: m[1], entries: []}; sections.push(sec); pend = fresh(); return; }
    if (tr.startsWith('## ')) { pend.desc.push(tr.slice(3)); return; }
    if ((m = tr.match(/^# Setting type:\s*(.+)$/))) { pend.type = m[1]; return; }
    if ((m = tr.match(/^# Default value:\s*(.*)$/))) { pend.def = m[1]; return; }
    if ((m = tr.match(/^# Acceptable values:\s*(.+)$/))) { pend.values = m[1].split(',').map(x => x.trim()); return; }
    if (/^# Multiple values can be set/.test(tr)) { pend.values = null; return; }
    if ((m = tr.match(/^# Acceptable value range:\s*From\s*(\S+)\s*to\s*(\S+)/))) { pend.range = [m[1], m[2]]; return; }
    if (tr.startsWith('#') || !tr) return;
    if ((m = line.match(/^(\s*)([^=]+?)\s*=\s?(.*)$/))) { sec.entries.push({line: i, key: m[2], value: m[3], ...pend}); pend = fresh(); }
  });
  return {lines, eol: text.includes('\r\n') ? '\r\n' : '\n', sections: sections.filter(x => x.entries.length)};
}
async function openConfig(path) {
  if (S.cfgDirty && path !== S.cfgPath && !await discardConfig()) return;
  try { S.cfgText = (await api.get('/api/config?path=' + encodeURIComponent(path))).content; }
  catch (e) { toast(e.message, 'err'); return; }
  S.cfgPath = path; S.cfgDirty = S.keysOpen = false; delete $('#configEditor').dataset.keys;
  S.cfgRaw = !path.toLowerCase().endsWith('.cfg');
  $$('.file').forEach(b => b.classList.toggle('on', b.dataset.cfg === path));
  drawConfigEditor();
}
function drawConfigEditor() {
  const ed = $('#configEditor');
  const isCfg = S.cfgPath.toLowerCase().endsWith('.cfg');
  const bar = `<div class="ed-bar"><h3 title="${esc(S.cfgPath)}">${esc(S.cfgPath)}</h3>
    <span class="dirty ${S.cfgDirty ? '' : 'hidden'}" id="cfgDirty"><span class="dot warn"></span>${esc(t('config.unsaved'))}</span>
    ${isCfg ? `<div class="seg"><button data-cfgmode="form" class="${S.cfgRaw ? '' : 'on'}">${esc(t('config.options'))}</button><button data-cfgmode="raw" class="${S.cfgRaw ? 'on' : ''}">${esc(t('config.text'))}</button></div>` : ''}
    <button class="btn btn-ghost btn-sm btn-icon" data-act="cfgopen" title="${esc(t('config.openExternal'))}">${ic('external')}</button>
    <button class="btn btn-primary btn-sm" id="cfgSave" ${S.cfgDirty ? '' : 'disabled'}>${ic('save')}${esc(t('common.save'))}</button></div>`;
  if (S.cfgRaw) {
    ed.innerHTML = bar + `<textarea class="raw" id="cfgRaw" spellcheck="false">${esc(S.cfgText)}</textarea>`;
    $('#cfgRaw').oninput = e => { S.cfgText = e.target.value; markDirty(); };
    return;
  }
  const cfg = parseCfg(S.cfgText);
  let h = bar + '<div class="ed-body">';
  if (!cfg.sections.length) h += emptyState('fileText', t('config.noOptionsTitle'), t('config.noOptionsText'));
  for (const sct of cfg.sections) {
    h += `<div class="cfg-section">${esc(sct.name)}</div>`;
    for (const e of sct.entries) {
      const id = 'cfg' + e.line;
      const isBool = /^bool/i.test(e.type) || (!e.type && /^(true|false)$/i.test(e.value));
      let ctl;
      if (isBool) ctl = `<input type="checkbox" class="switch" id="${id}" data-line="${e.line}" ${/^true$/i.test(e.value) ? 'checked' : ''}>`;
      else if (e.values) ctl = `<select id="${id}" data-line="${e.line}">${e.values.map(v => `<option ${v === e.value ? 'selected' : ''}>${esc(v)}</option>`).join('')}${e.values.includes(e.value) ? '' : `<option selected>${esc(e.value)}</option>`}</select>`;
      else if (e.range) ctl = `<input type="range" min="${esc(e.range[0])}" max="${esc(e.range[1])}" step="${/single|double|float|decimal/i.test(e.type) ? 'any' : '1'}" value="${esc(e.value)}" data-line="${e.line}" data-mirror="${id}"><input id="${id}" data-line="${e.line}" value="${esc(e.value)}" class="range-num">`;
      else ctl = `<input id="${id}" data-line="${e.line}" value="${esc(e.value)}" spellcheck="false">`;
      h += `<div class="cfg-entry"><label class="k" for="${id}">${esc(e.key)}</label><div class="ctl">${ctl}</div>
        ${e.desc.length ? `<div class="d">${esc(e.desc.join('\n'))}</div>` : ''}
        ${e.def !== '' ? `<div class="def">${esc(t('config.default'))} <code>${esc(e.def)}</code></div>` : ''}</div>`;
    }
  }
  ed.innerHTML = h + '</div>';
  const entries = cfg.sections.flatMap(x => x.entries);
  $$('[data-line]', ed).forEach(inp => {
    const ev = inp.type === 'checkbox' || inp.tagName === 'SELECT' ? 'change' : 'input';
    inp.addEventListener(ev, () => {
      const line = +inp.dataset.line;
      const entry = entries.find(x => x.line === line);
      const val = inp.type === 'checkbox' ? (inp.checked ? 'true' : 'false') : inp.value;
      if (inp.dataset.mirror) $('#' + inp.dataset.mirror).value = val;
      else if (inp.type !== 'range') { const r = $(`input[type=range][data-line="${line}"]`, ed); if (r) r.value = val; }
      cfg.lines[line] = `${cfg.lines[line].match(/^\s*/)[0]}${entry.key} = ${val}`;
      S.cfgText = cfg.lines.join(cfg.eol);
      inp.closest('.cfg-entry').classList.add('changed');
      markDirty();
    });
  });
}
function markDirty() { S.cfgDirty = true; if ($('#cfgSave')) $('#cfgSave').disabled = false; $('#cfgDirty')?.classList.remove('hidden'); }

/* -------- logs */
let logTimer = null;
async function loadLog() {
  clearTimeout(logTimer);
  if (S.view !== 'logs') return;
  const view = $('#logView');
  const atBottom = view.scrollTop + view.clientHeight >= view.scrollHeight - 30;
  let r;
  try { r = await api.get('/api/log?kind=' + S.logKind); } catch { return; }
  $('#logPath').textContent = r.path;
  if (!r.content) {
    view.innerHTML = `<span class="empty-log">${esc(t('logs.empty'))}</span>`;
  } else {
    const cls = l => /\[(Error|Fatal)|Exception|ERROR/.test(l) ? 'e' : /\[Warning|WARN/.test(l) ? 'w' : /\[Debug/.test(l) ? 'dbg' : '';
    const keep = c => S.logLevel === 'all' || (S.logLevel === 'warn' ? c === 'e' || c === 'w' : c === 'e');
    view.innerHTML = r.content.split('\n').map(l => [l, cls(l)]).filter(([, c]) => keep(c)).map(([l, c]) => c ? `<span class="${c}">${esc(l)}</span>` : esc(l)).join('\n');
    if (atBottom) view.scrollTop = view.scrollHeight;
  }
  renderDoctor();
  logTimer = setTimeout(loadLog, 3000);
}

const storeLabel = s => ({steam: 'Steam', xbox: 'Xbox / Game Pass', gog: 'GOG', other: 'Local'})[s] || '';

function renderGamesSetupList(games) {
  return (games || []).map(g => {
    const active = g.id === S.st?.activeGame;
    const statusDot = g.gameValid ? 'ok' : 'bad';
    const stTag = g.gameValid && g.store ? `<span class="pill store-${esc(g.store)}">${esc(storeLabel(g.store))}</span>` : '';
    const pathTxt = g.gamePath ? esc(g.gamePath) + (g.gameValid ? '' : ` ${esc(t('settings.invalid'))}`) : esc(t('settings.notSet'));
    return `<div class="game-cfg-card ${active ? 'active' : ''}">
      <div class="game-cfg-meta">
        <div class="game-cfg-title">
          <span class="dot ${statusDot}"></span>
          <strong>${esc(g.name)}</strong>
          ${stTag}
          <span class="pill ghost">${esc(g.sourceName)}</span>
          ${active ? `<span class="pill green">${ic('check')}${esc(t('profiles.activeBadge'))}</span>` : ''}
        </div>
        <span class="muted mono-path small">${pathTxt}</span>
      </div>
      <div class="game-cfg-actions">
        ${active ? '' : `<button class="btn btn-secondary btn-sm" data-act="switchGame" data-game="${esc(g.id)}">${esc(t('common.change'))}</button>`}
        <button class="btn btn-secondary btn-sm" data-act="pickGameFor" data-game="${esc(g.id)}">${esc(t('settings.choose'))}</button>
        <button class="btn btn-ghost btn-sm btn-icon" data-act="openGameFor" data-game="${esc(g.id)}" title="${esc(t('common.openFolder'))}">${ic('folder')}</button>
      </div>
    </div>`;
  }).join('');
}

async function maybeShowFirstRunSetup() {
  if (S.st?.settings?.setupDone) return;
  const games = S.st?.games || [];
  if (!games.length) return;
  const onPick = async e => {
    const btn = e.target.closest('[data-setup-pick]');
    if (!btn) return;
    const gid = btn.dataset.setupPick;
    try {
      const r = await pickGameFolder(gid);
      if (r && !r.cancelled) {
        await refreshState();
        const box = $('#setupGamesList');
        if (box) box.innerHTML = renderSetupModalCards(S.st?.games || []);
        toast(t('settings.gameSet'));
      }
    } catch (err) { toast(err.message, 'err'); }
  };
  const renderSetupModalCards = gs => gs.map(g => {
    const statusDot = g.gameValid ? 'ok' : 'bad';
    const stTag = g.gameValid && g.store ? `<span class="pill store-${esc(g.store)}">${esc(storeLabel(g.store))}</span>` : '';
    const pathTxt = g.gamePath ? esc(g.gamePath) + (g.gameValid ? '' : ` ${esc(t('settings.invalid'))}`) : esc(t('settings.notSet'));
    return `<div class="game-cfg-card">
      <div class="game-cfg-meta">
        <div class="game-cfg-title"><span class="dot ${statusDot}"></span><strong>${esc(g.name)}</strong>${stTag}</div>
        <span class="muted mono-path small">${pathTxt}</span>
      </div>
      <div class="game-cfg-actions">
        <button class="btn btn-secondary btn-sm" type="button" data-setup-pick="${esc(g.id)}">${esc(t('settings.choose'))}</button>
      </div>
    </div>`;
  }).join('');
  document.addEventListener('click', onPick);
  await modal({
    title: t('setup.title'),
    body: `<p class="muted small" style="margin-bottom:12px">${t('setup.body')}</p>
      <div id="setupGamesList" class="games-cfg-list">${renderSetupModalCards(games)}</div>`,
    actions: [{label: t('setup.later'), value: false}, {label: t('common.done'), value: true, primary: true}],
  });
  document.removeEventListener('click', onPick);
  await saveSetting({setupDone: true});
}

/* -------- settings */
function renderThemes() {
  renderStylePick(); renderLight();
  $('#setStylePerGame').checked = S.st.settings.stylePerGame;
  $('#setContrast').checked = S.st.settings.highContrast;
  $('#setFx').checked = !document.documentElement.classList.contains('calm');
}
function renderSettings() {
  const st = S.st, s = st.settings, gi = gameInfo();
  $('#setGamePath').textContent = st.gameValid ? st.gamePath : (st.gamePath ? `${st.gamePath} ${t('settings.invalid')}` : t('settings.notSet'));
  $('#setLaunch').value = (s.launchModes && s.launchModes[st.activeGame]) || s.launchMode || 'auto';
  const sln = $('#setLoaderName'); if (sln) sln.textContent = gi.loaderName;
  $('#setLoader').textContent = st.loader
    ? (st.loader.external ? t('settings.loaderExternal') : t('settings.loaderVersion', {v: st.loader.version, when: I18N.ago(st.loader.installedAt)}))
    : t('settings.loaderMissing');
  $('#setRemoveCfg').checked = s.removeConfigOnRemove;
  $('#setAutoRefresh').checked = s.autoRefresh;
  const xbox = st.run?.store === 'xbox' && st.gameValid;
  $('#setBackup').checked = s.backupSaves && !xbox; $('#setBackup').disabled = $('#savesCopies').disabled = xbox;
  $('#setBackup').closest('.field').querySelector('.muted').textContent = t(xbox ? 'settings.savesXbox' : 'settings.backupSavesHint');
  $('#setCheckPlay').checked = s.checkBeforePlay;
  $('#setNews').checked = s.showNews;
  $('#setDev').checked = s.devTools;
  $('#setCheckUpdates').checked = s.checkUpdates;
  $('#setProtocol').checked = s.protocolHandler && st.protocolIsUs;
  $('#setProtocol').closest('.field').classList.toggle('hidden', st.platform !== 'windows'); // only Windows can register them
  $('#setLang').value = I18N.lang;
  $('#appVersionText').textContent = t('settings.version', {v: st.version});
  $('#about').textContent = t('settings.about', {v: st.version});
  // Per-game cards in Settings
  const gl = $('#gamesConfigList');
  if (gl && Array.isArray(st.games)) {
    gl.innerHTML = renderGamesSetupList(st.games);
  }
  const ml = $('#setModLinksURL'); if (ml) ml.value = s.modLinksUrl || '';
  const al = $('#setApiLinksURL'); if (al) al.value = s.apiLinksUrl || '';
}
async function saveSetting(patch) {
  try { await api.post('/api/settings', patch); } catch (e) { toast(e.message, 'err'); }
  await refreshState();
}

/* ---------------------------------------------------------------- detail drawer */
async function openDetail(fullName) {
  if (!fullName) return;
  S.selected = fullName;
  $$('[data-open]').forEach(r => r.classList.toggle('sel', r.dataset.open === fullName));
  $('#detail').classList.add('open');
  $('#detail').setAttribute('aria-hidden', 'false');
  $('#scrim').classList.add('on');
  const body = $('#detailBody');
  body.innerHTML = `<div style="padding:24px"><div class="skeleton" style="width:50%;height:20px"></div><div class="skeleton" style="width:80%"></div><div class="skeleton" style="width:65%"></div></div>`;
  let d;
  try { d = await api.get('/api/package?name=' + encodeURIComponent(fullName)); } catch (e) { body.innerHTML = emptyState('alert', t('detail.loadFailed'), e.message); return; }
  if (S.selected !== fullName) return;
  const p = d.package, v = p.versions[0];
  v.dependencies = v.dependencies || [];
  const total = p.versions.reduce((a, x) => a + x.downloads, 0);
  const cached = S.byName.get(p.full_name.toLowerCase());
  if (cached && isHK()) {
    if (total > 0) cached.downloads = total;
    if (p.rating_score > 0) cached.rating = p.rating_score;
    if (v.file_size > 0) cached.size = v.file_size;
    if (v.date_created) cached.updated = v.date_created;
  }
  const rec = installedMap().get(p.full_name.toLowerCase());
  const up = updateMap().get(p.full_name.toLowerCase());
  const cats = (p.categories || []).filter(c => !c.startsWith('(Deprecated'));
  const deps = v.dependencies.filter(x => !/-BepInExPack/i.test(x));
  let actions;
  if (!rec) actions = `<button class="btn btn-primary" data-act="install" data-name="${esc(p.full_name)}">${ic('download')}${esc(t('common.install'))}</button>`;
  else {
    actions = up ? `<button class="btn btn-primary" data-act="install" data-name="${esc(p.full_name)}">${ic('arrowUp')}${esc(t('detail.updateTo', {v: up.to}))}</button>` : '';
    actions += `<button class="btn btn-secondary" data-act="toggleBtn" data-name="${esc(p.full_name)}" data-on="${rec.enabled ? 0 : 1}">${ic('power')}${esc(rec.enabled ? t('common.disable') : t('common.enable'))}</button>
      <button class="btn btn-secondary btn-icon" data-act="openmod" data-name="${esc(p.full_name)}" title="${esc(t('common.openFolder'))}">${ic('folder')}</button>
      ${rec.local ? '' : `<button class="btn btn-secondary btn-icon ${rec.pinned ? 'on' : ''}" data-act="pin" data-on="${rec.pinned ? 0 : 1}" data-name="${esc(rec.fullName)}" title="${esc(rec.pinned ? t('detail.unpin') : t('detail.pin'))}">${ic('pin')}</button>`}
      ${S.st.previous?.[rec.fullName] ? `<button class="btn btn-secondary" data-act="goback" data-name="${esc(rec.fullName)}">${ic('undo')}${esc(t('detail.goBack', {v: verText(S.st.previous[rec.fullName])}))}</button>` : ''}
      <button class="btn btn-danger btn-icon" data-act="uninstall" data-name="${esc(p.full_name)}" title="${esc(t('common.uninstall'))}">${ic('trash')}</button>`;
  }
  body.innerHTML = `
    <div class="d-cover"><div class="d-cover-bg" style="background-image:url('${esc(v.icon)}')"></div>
      <svg viewBox="0 0 400 120" preserveAspectRatio="xMaxYMid slice" aria-hidden="true"><g fill="none" stroke-linecap="round">
        <path d="M0 90 C 120 40, 220 130, 400 60" stroke="var(--deco-thread)" stroke-width="1.2"/>
        <path d="M0 70 C 140 30, 240 110, 400 40" stroke="var(--deco-thread)" stroke-width="1"/>
        <path d="M60 105 C 160 60, 250 120, 400 80" stroke="var(--hornet)" stroke-width="2" opacity=".7"/></g></svg>
      <div class="d-bar"><button class="btn btn-ghost btn-sm btn-icon" data-act="closeDetail" title="${esc(t('common.close'))}">${ic('x')}</button></div>
    </div>
    <div class="d-head">${thumb(v.icon, p.name, 'thumb-lg')}
      <div class="d-title"><h2>${esc(pretty(p.name))}</h2><div class="by">${esc(t('detail.by', {owner: p.owner}))}${rec ? ` · ${esc(t('detail.youHave', {v: verText(rec.version)}))}` : ''}</div>
      <div class="d-tags">${rec ? (rec.enabled ? `<span class="pill green">${ic('check')}${esc(t('badge.installed'))}</span>` : `<span class="pill">${esc(t('badge.disabled'))}</span>`) : ''}${p.is_deprecated ? `<span class="pill red">${esc(t('badge.deprecated'))}</span>` : ''}${rec ? brokenPill(rec.fullName) : ''}${agePill(v.date_created, rec?.version === v.version_number ? rec.fullName : '')}${cats.map(c => `<span class="pill ghost">${esc(catName(c))}</span>`).join('')}</div></div>
    </div>
    <p class="d-desc">${esc(v.description)}</p>
    <div class="d-actions">${actions}${favBtn(p.full_name, '')}</div>
    <div class="d-stats">
      <div><span>${esc(t('detail.downloads'))}</span><b>${isHK() && !total ? '—' : I18N.compact(total)}</b></div>
      <div><span>${esc(t('detail.rating'))}</span><b>${isHK() && !p.rating_score ? '—' : I18N.num(p.rating_score)}</b></div>
      <div><span>${esc(t('detail.version'))}</span><b>${esc(v.version_number)}</b></div>
      <div><span>${esc(t('detail.size'))}</span><b>${isHK() && !v.file_size ? '—' : esc(bytes(v.file_size))}</b></div>
    </div>
    <div class="d-links">
      ${p.package_url ? `<button class="btn btn-ghost btn-sm" data-url="${esc(p.package_url)}">${ic('external')}${esc(gameInfo().sourceName)}</button>` : ''}
      ${v.website_url && v.website_url !== p.package_url ? `<button class="btn btn-ghost btn-sm" data-url="${esc(v.website_url)}">${ic('globe')}${esc(t('detail.website'))}</button>` : ''}
      ${p.donation_link ? `<button class="btn btn-ghost btn-sm" data-url="${esc(p.donation_link)}">${ic('heart')}${esc(t('detail.support'))}</button>` : ''}
      ${v.date_created ? `<span class="muted small d-updated">${esc(t('detail.updated', {when: I18N.ago(v.date_created)}))}</span>` : ''}
    </div>
    <div class="tabs" role="tablist">
      <button class="on" data-tab="readme">${esc(t('detail.tabReadme'))}</button>
      <button data-tab="changelog">${esc(t('detail.tabChangelog'))}</button>
      <button data-tab="versions">${esc(t('detail.tabVersions'))} <span class="n">${I18N.num(p.versions.length)}</span></button>
      <button data-tab="deps">${esc(t('detail.tabDeps'))} <span class="n">${I18N.num(deps.length)}</span></button>
    </div>
    <div class="tab-body" id="tabBody"></div>`;
  body._pkg = p; body._deps = deps; body._dependants = d.dependants || [];
  showTab(S.openTab || 'readme');
  S.openTab = null;
}
// Markdown links become buttons-like spans opened externally (no href => no URL status bubble).
function sanitizeMarkdown(md) {
  const html = DOMPurify.sanitize(marked.parse(md));
  const tpl = document.createElement('template');
  tpl.innerHTML = html;
  tpl.content.querySelectorAll('a[href]').forEach(a => {
    const href = a.getAttribute('href');
    a.removeAttribute('href');
    if (/^https?:/i.test(href)) { a.dataset.url = href; a.setAttribute('role', 'link'); a.tabIndex = 0; a.title = href; }
  });
  return tpl.innerHTML;
}
async function showTab(tab) {
  const body = $('#detailBody'), p = body._pkg;
  if (!p) return;
  $$('.tabs button', body).forEach(b => b.classList.toggle('on', b.dataset.tab === tab));
  const el = $('#tabBody');
  const rec = installedMap().get(p.full_name.toLowerCase());
  if (tab === 'readme' || tab === 'changelog') {
    el.innerHTML = `<div class="skeleton" style="width:60%"></div><div class="skeleton"></div><div class="skeleton" style="width:80%"></div>`;
    try {
      const r = await api.get(`/api/readme?kind=${tab}&name=${encodeURIComponent(p.full_name)}&version=${encodeURIComponent(p.versions[0].version_number)}`);
      if (body._pkg !== p) return;
      el.innerHTML = r.markdown ? `<div class="md">${sanitizeMarkdown(r.markdown)}</div>`
        : emptyState(tab === 'readme' ? 'fileText' : 'history', tab === 'readme' ? t('detail.noReadme') : t('detail.noChangelog'), t('detail.notPublished'));
    } catch (e) { el.innerHTML = emptyState('alert', t('detail.loadFailed'), e.message); }
  } else if (tab === 'versions') {
    el.innerHTML = p.versions.map(v => `<div class="list-row"><span class="ver ver-strong">${esc(v.version_number)}</span>
      <span class="grow muted small">${esc(I18N.date(v.date_created))} · ${esc(t('detail.downloadsCount', {count: v.downloads}))}</span>
      ${rec && rec.version === v.version_number ? `<span class="pill green">${ic('check')}${esc(t('detail.installedVersion'))}</span>` : `<button class="btn btn-ghost btn-sm" data-act="installver" data-name="${esc(p.full_name)}" data-version="${esc(v.version_number)}">${esc(t('common.install'))}</button>`}</div>`).join('');
  } else {
    const im = installedMap();
    const row = (full, ver) => {
      const q = S.byName.get(full.toLowerCase()), r = im.get(full.toLowerCase());
      return `<div class="list-row ${q ? 'link' : ''}" data-open="${q ? esc(full) : ''}">${thumb(q?.icon, modName(full), 'thumb-sm')}
        <div class="grow">${esc(modName(full))}<small>${esc(full.split('-')[0])}${ver ? ` · ${esc(t('detail.minVersion', {v: ver}))}` : ''}</small></div>
        ${r ? (r.enabled ? `<span class="pill green">${ic('check')}${esc(t('badge.installed'))}</span>` : `<span class="pill">${esc(t('badge.disabled'))}</span>`) : ''}</div>`;
    };
    let h = `<h4 class="sub-h">${esc(t('detail.needs'))}</h4>`;
    h += body._deps.length ? body._deps.map(dep => { const i = dep.lastIndexOf('-'); return row(dep.slice(0, i), dep.slice(i + 1)); }).join('') : `<p class="muted small">${esc(t('detail.onlyLoader'))}</p>`;
    h += `<h4 class="sub-h sub-h-gap">${esc(t('detail.usedBy', {count: body._dependants.length}))}</h4>`;
    h += body._dependants.length ? body._dependants.slice(0, 80).map(x => row(x)).join('') : `<p class="muted small">${esc(t('detail.nobody'))}</p>`;
    el.innerHTML = h;
  }
}
function closeDetail() {
  $('#detail').classList.remove('open');
  $('#detail').setAttribute('aria-hidden', 'true');
  $('#scrim').classList.remove('on');
  S.selected = null;
  $$('.sel[data-open]').forEach(r => r.classList.remove('sel'));
}
function refreshDetail() { if (S.selected && $('#detail').classList.contains('open')) openDetail(S.selected); }

/* ---------------------------------------------------------------- mod operations */
async function doInstall(name, version) {
  if (!S.st?.gameValid) {
    toast(t('ops.setFolderFirst', {game: gameInfo().name}), 'warn', 5200, gameInfo().shortName);
    return;
  }
  const p = S.byName.get(name.toLowerCase());
  const label = pretty(p?.name || modName(name));
  const go = force => act(() => api.post('/api/install', {name, version: version || '', force}), t('ops.installed', {name: label}));
  let broken = null;
  await go(false).catch(e => { broken = e.data?.broken; });
  if (broken && await askBroken(broken)) await go(true).catch(() => {});
  // an older version chosen on purpose stays: otherwise it would be offered as an update at once
  const rec = installedMap().get(name.toLowerCase());
  if (version && p && version !== p.version && rec?.version === version && !rec.pinned) await setPin(rec.fullName, true);
  else if (rec?.pinned && rec.version === p?.version) await setPin(rec.fullName, false, true);
  refreshDetail();
}
async function doUninstall(name) {
  const dependents = (await api.get('/api/dependents?name=' + encodeURIComponent(name))).dependents || [];
  const label = modName(name);
  let cascade = false;
  if (dependents.length) {
    const v = await modal({title: t('ops.uninstallTitle', {name: label}), body: `<p>${esc(t('ops.uninstallNeeded'))}</p>${depList(dependents)}`,
      actions: [{label: t('common.cancel'), value: null}, {label: t('common.onlyThis'), value: 'one'}, {label: t('ops.uninstallAll'), value: 'all', danger: true}]});
    if (!v) return;
    cascade = v === 'all';
  } else if (!await confirmBox(t('ops.uninstallTitle', {name: label}), `${t('ops.uninstallText')} ${S.st.settings.removeConfigOnRemove ? t('ops.removeCfg') : t('ops.keepCfg')}`, t('common.uninstall'), true)) return;
  await act(() => api.post('/api/uninstall', {name, cascade}), t('ops.uninstalled', {name: label})).catch(() => {});
  refreshDetail();
}
async function doToggle(name, on, el) {
  let cascade = false;
  if (!on) {
    const dependents = (await api.get('/api/dependents?name=' + encodeURIComponent(name))).dependents || [];
    const im = installedMap();
    const active = dependents.filter(d => im.get(d.toLowerCase())?.enabled);
    if (active.length) {
      const v = await modal({title: t('ops.neededTitle'), body: `<p>${esc(t('ops.neededText', {name: modName(name)}))}</p>${depList(active)}`,
        actions: [{label: t('common.cancel'), value: null}, {label: t('common.onlyThis'), value: 'one'}, {label: t('ops.disableAll'), value: 'all', primary: true}]});
      if (!v) { if (el) el.checked = true; return; }
      cascade = v === 'all';
    }
  }
  await act(() => api.post('/api/enable', {name, enabled: on, cascade})).catch(() => { if (el) el.checked = !on; });
  refreshDetail();
}
async function uploadFiles(files) {
  for (const f of files) {
    const lower = f.name.toLowerCase();
    if (lower.endsWith('.r2z')) await act(() => api.upload('/api/profile/import-file?filename=' + encodeURIComponent(f.name), f), r => t('profiles.imported', {name: r.name})).catch(() => {});
    else if (lower.endsWith('.zip') || lower.endsWith('.dll')) await act(() => api.upload('/api/local-install?filename=' + encodeURIComponent(f.name), f), t('ops.installed', {name: f.name})).catch(() => {});
    else toast(t('ops.unsupportedFile', {name: f.name}), 'warn');
  }
}
async function detectGame(targetSel) {
  const box = $(targetSel);
  box.innerHTML = `<span class="muted small">${esc(t('settings.searching'))}</span>`;
  const paths = (await api.get('/api/game/detect')).paths || [];
  box.innerHTML = paths.length ? paths.map(p => `<button class="btn btn-secondary" data-act="usepath" data-path="${esc(p)}">${esc(p)}</button>`).join('')
    : `<span class="muted small">${esc(t('settings.notDetected'))}</span>`;
}
// Choose the game folder. Windows opens its own file dialog; macOS and Linux get this in-app browser.
async function pickGameFolder(gid) {
  const r = await api.post('/api/game/pick', gid ? {game: gid} : {});
  if (!r?.browse) return r;
  const path = await browseFolder(gid || S.st?.activeGame || 'silksong');
  if (!path) return {cancelled: true};
  await api.post('/api/game/path', gid ? {game: gid, path} : {path});
  await refreshState();
  return {ok: true};
}
function browseFolder(gid, dev, from = '') { // with dev, a mod's project or DLL is chosen instead of a game's folder; with 'dir', any folder
  return new Promise(resolve => {
    const game = (S.st?.games || []).find(g => g.id === gid)?.name || gameInfo().name;
    const el = document.createElement('div');
    el.className = 'fp-overlay';
    el.innerHTML = `<div class="fp" role="dialog" aria-modal="true" aria-labelledby="fpTitle">
      <h2 id="fpTitle">${esc(dev === 'icon' ? t('pub.icon') : dev === 'dir' ? t('newmod.folder') : dev ? t('dev.emptyTitle') : t('picker.title', {game}))}</h2><p class="muted small">${esc(dev === 'icon' ? 'PNG, JPG' : dev === 'dir' ? t('newmod.folderHint') : t(dev ? 'dev.emptyText' : 'picker.hint'))}</p>
      <div class="fp-bar"><button class="btn btn-secondary btn-sm" data-fp="up">${ic('chevronUp')} ${esc(t('picker.up'))}</button>
        <input class="fp-path" aria-label="${esc(t('picker.path'))}" spellcheck="false"></div>
      <div class="fp-places"></div><div class="fp-list" role="listbox"></div>
      <div class="fp-foot"><span class="fp-state small"></span><span class="grow"></span>
        <button class="btn btn-secondary" data-fp="cancel">${esc(t('common.cancel'))}</button>
        <button class="btn btn-primary${dev && dev !== 'dir' ? ' hidden' : ''}" data-fp="use">${esc(t('picker.use'))}</button></div></div>`;
    document.body.append(el);
    let cur = null;
    const done = v => { el.remove(); document.removeEventListener('keydown', onKey, true); resolve(v); };
    const onKey = e => { if (e.key === 'Escape') { e.stopPropagation(); done(null); } };
    document.addEventListener('keydown', onKey, true);
    const go = async path => {
      const d = await api.get('/api/fs?game=' + encodeURIComponent(gid) + (dev ? '&dev=' + (dev === 'icon' || dev === 'dir' ? dev : '1') : '') + '&path=' + encodeURIComponent(path || '')).catch(() => null);
      if (!d) return;
      cur = d;
      $('.fp-path', el).value = d.path;
      $('[data-fp=up]', el).disabled = !d.parent;
      $('.fp-places', el).innerHTML = (d.places || []).map(p => `<button class="pill" data-path="${esc(p.path)}" title="${esc(p.path)}">${esc(p.name)}</button>`).join('');
      $('.fp-list', el).innerHTML = d.dirs.length || d.files ? (d.files || []).map(x => `<button class="fp-item is-game" role="option" data-file="${esc(x.path)}" data-path="${esc(x.path)}">${ic('fileCode')}<span>${esc(x.name)}</span></button>`).join('') + d.dirs.map(x => `<button class="fp-item${x.game ? ' is-game' : ''}" role="option" data-path="${esc(x.path)}">${ic('folder')}<span>${esc(x.name)}</span>${x.game ? `<span class="pill">${esc(t('picker.gameTag'))}</span>` : ''}</button>`).join('')
        : `<p class="muted small">${esc(t('picker.empty'))}</p>`;
      $('.fp-state', el).textContent = d.isGame || dev ? '' : t('picker.notGame');
      $('[data-fp=use]', el).disabled = !d.isGame && dev !== 'dir';
    };
    el.addEventListener('click', e => {
      const b = e.target.closest('button'); if (!b) { if (e.target === el) done(null); return; }
      if (b.dataset.file) return done(b.dataset.file);
      if (b.dataset.path) return go(b.dataset.path);
      if (b.dataset.fp === 'up' && cur?.parent) return go(cur.parent);
      if (b.dataset.fp === 'cancel') return done(null);
      if (b.dataset.fp === 'use' && (cur?.isGame || dev === 'dir')) return done(cur.path);
    });
    $('.fp-path', el).addEventListener('keydown', e => { e.stopPropagation(); if (e.key === 'Enter') go(e.target.value.trim()); }); // keys stay out of a dialog underneath
    go(from).then(() => $('.fp-list button', el)?.focus());
  });
}
async function pickGame() {
  const r = await act(() => pickGameFolder()).catch(() => null);
  if (r && !r.cancelled) toast(t('settings.gameSet'));
}
async function shareProfile(name) {
  modal({title: t('profiles.shareTitle'), body: `<p class="row-gap"><span class="spinner"></span>${esc(t('profiles.uploading'))}</p>`});
  try {
    const {code} = await api.post('/api/profile/share', {name});
    S.closeModal?.(null);
    let copied = true;
    try { await navigator.clipboard.writeText(code); } catch { copied = false; }
    await modal({title: t('profiles.codeTitle'), body: `<p>${copied ? esc(t('profiles.codeCopied')) + ' ' : ''}${esc(t(isHK() ? 'profiles.codeTextLoomfly' : 'profiles.codeText'))}</p><div class="code-out"><span>${esc(code)}</span></div>`, actions: [{label: t('common.done'), value: true, primary: true}]});
  } catch (e) { S.closeModal?.(null); toast(e.message, 'err'); }
}
async function renameProfile(old) {
  if (!await promptBox(t('profiles.renameTitle'), t('profiles.renameLabel'), old)) return;
  try { await api.post('/api/profile/rename', {old, name: $('#promptInput').value}); } catch (e) { toast(e.message, 'err'); }
  refreshState();
}
async function newProfile() {
  if (!await promptBox(t('profiles.newTitle'), t('profiles.newLabel'), '', t('common.create'),
    `<label class="check check-flush"><input type="checkbox" id="promptEmpty"><span>${esc(t('profiles.startEmpty'))}</span></label>`)) return;
  const name = $('#promptInput').value, empty = $('#promptEmpty').checked;
  try {
    const r = await api.post('/api/profile/create', {name, empty});
    toast(t('profiles.createdToast', {name: r.name}));
    if (await confirmBox(t('profiles.switchTitle'), t('profiles.switchText', {name: r.name}), t('common.change'))) await act(() => api.post('/api/profile/apply', {name: r.name})).catch(() => {});
  } catch (e) { toast(e.message, 'err'); }
  refreshState();
}
/* A menu near the bottom of the window opens higher up, so that all of it can be seen. */
function fitMenu(m) {
  m.style.top = m.style.maxHeight = '';
  if (!m.classList.contains('open')) return;
  m.style.animation = 'none';
  const r = m.getBoundingClientRect(), over = r.bottom - (innerHeight - 8);
  m.style.animation = '';
  if (over <= 0) return;
  const up = Math.min(over, Math.max(0, r.top - 8));
  m.style.top = `calc(100% + 6px - ${up}px)`;
  if (up < over) m.style.maxHeight = innerHeight - 16 + 'px';
}
function closeMenus(except) { $$('.menu.open').forEach(m => { if (m !== except) m.classList.remove('open'); }); }

/* ---------------------------------------------------------------- events */
document.addEventListener('click', async e => {
  const urlEl = e.target.closest('[data-url]');
  if (urlEl) { e.preventDefault(); api.post('/api/open', {what: 'url', url: urlEl.dataset.url}).catch(() => {}); return; }
  const a = e.target.closest('a[href]');
  if (a) { e.preventDefault(); const h = a.getAttribute('href'); if (/^https?:/i.test(h)) api.post('/api/open', {what: 'url', url: a.href}).catch(() => {}); return; }
  const go = e.target.closest('[data-view],[data-go]');
  if (go) { setView(go.dataset.view || go.dataset.go); return; }

  const menuBtn = e.target.closest('[data-menu]');
  if (menuBtn) { const m = document.getElementById(menuBtn.dataset.menu); closeMenus(m); m.classList.toggle('open'); fitMenu(m); e.stopPropagation(); return; }
  if (!e.target.closest('.menu')) closeMenus();
  else setTimeout(closeMenus, 0);

  const tg = e.target.closest('[data-act]');
  if (tg) {
    if (tg.type === 'checkbox') return;
    e.stopPropagation();
    const n = tg.dataset.name;
    if (featureActs[tg.dataset.act]) return featureActs[tg.dataset.act](tg);
    switch (tg.dataset.act) {
      case 'install': return doInstall(n);
      case 'installver': return doInstall(n, tg.dataset.version);
      case 'uninstall': return doUninstall(n);
      case 'toggleBtn': return doToggle(n, tg.dataset.on === '1');
      case 'openmod': return api.post('/api/open', {what: 'mod', name: n}).catch(err => toast(err.message, 'err'));
      case 'changelog': S.openTab = 'changelog'; return openDetail(n);
      case 'closeDetail': return closeDetail();
      case 'clearFilters': S.q = ''; $('#search').value = ''; S.cat = ''; S.hideInstalled = S.onlyRecent = false; return renderExplore();
      case 'orphans': return act(() => api.post('/api/remove-orphans'), t('ops.orphansRemoved')).catch(() => {});
      case 'loader': return act(() => api.post('/api/loader/install'), t('ops.loaderInstalled')).catch(() => {});
      case 'detect': return detectGame('#welcomeDetect');
      case 'pick': return pickGame();
      case 'switchGame': return switchGame(tg.dataset.game);
      case 'steamline': return putSteamLine();
      case 'deckprepare': return prepareDeck();
      case 'copyText': return navigator.clipboard.writeText(tg.dataset.text).then(() => toast(t('platform.copied')), () => {});
      case 'pickGameFor': {
        const r = await act(() => pickGameFolder(tg.dataset.game)).catch(() => null);
        if (r && !r.cancelled) toast(t('settings.gameSet'));
        return;
      }
      case 'openGameFor': return api.post('/api/open', {what: 'game', game: tg.dataset.game}).catch(err => toast(err.message, 'err'));
      case 'usepath': return act(() => api.post('/api/game/path', {path: tg.dataset.path}), t('settings.gameSet')).then(() => { $('#detectResults').innerHTML = ''; }).catch(() => {});
      case 'newProfile': return newProfile();
      case 'papply': return act(() => api.post('/api/profile/apply', {name: n}), t('profiles.activated', {name: n})).catch(() => {});
      case 'pshare': return shareProfile(n);
      case 'pexport': {
        const l = document.createElement('a');
        l.href = `/api/profile/export-file?t=${encodeURIComponent(TOKEN)}&name=${encodeURIComponent(n)}`;
        l.download = n + '.r2z'; document.body.append(l); l.click(); l.remove();
        return toast(t('profiles.exporting'));
      }
      case 'prename': return renameProfile(n);
      case 'pdelete':
        if (await confirmBox(t('profiles.deleteTitle'), t('profiles.deleteText', {name: n}) + (S.st.profiles.some(p => p.name === n && p.ownSaves) ? ' ' + t('own.deleteNote') : ''), t('common.delete'), true)) await act(() => api.post('/api/profile/delete', {name: n})).catch(() => {});
        return;
      case 'cfgopen': return api.post('/api/open', {what: 'configfile', path: S.cfgPath}).catch(err => toast(err.message, 'err'));
    }
    return;
  }
  const cat = e.target.closest('[data-cat]');
  if (cat) { S.cat = cat.dataset.cat; S.page = 1; renderExplore(); return; }
  const inst = e.target.closest('[data-inst]');
  if (inst) { S.instFilter = inst.dataset.inst; renderInstalled(); return; }
  const tab = e.target.closest('[data-tab]');
  if (tab) return showTab(tab.dataset.tab);
  const cfg = e.target.closest('[data-cfg]');
  if (cfg) return openConfig(cfg.dataset.cfg);
  const mode = e.target.closest('[data-cfgmode]');
  if (mode) { S.cfgRaw = mode.dataset.cfgmode === 'raw'; drawConfigEditor(); return; }
  if (e.target.closest('#cfgSave')) {
    try { await api.post('/api/config', {path: S.cfgPath, content: S.cfgText}); S.cfgDirty = false; toast(t('config.saved')); drawConfigEditor(); }
    catch (err) { toast(err.message, 'err'); }
    return;
  }
  const lg = e.target.closest('[data-log]');
  if (lg) { S.logKind = lg.dataset.log; $$('[data-log]').forEach(b => b.classList.toggle('on', b === lg)); $('#logView').innerHTML = ''; return loadLog(); }
  const lv = e.target.closest('[data-level]');
  if (lv) { S.logLevel = lv.dataset.level; $$('[data-level]').forEach(b => b.classList.toggle('on', b === lv)); return loadLog(); }
  const row = e.target.closest('[data-open]');
  if (row && row.dataset.open && !e.target.closest('button,input,select,label')) return openDetail(row.dataset.open);
});
document.addEventListener('keydown', e => {
  // keyboard access for markdown links rendered without href
  if ((e.key === 'Enter' || e.key === ' ') && e.target.matches?.('[data-url][role=link]')) { e.preventDefault(); e.target.click(); }
});
document.addEventListener('change', e => { if (e.target.dataset.act === 'toggle') doToggle(e.target.dataset.name, e.target.checked, e.target); });

$('#scrim').onclick = closeDetail;
$$('[data-game-set]').forEach(b => b.onclick = () => switchGame(b.dataset.gameSet));
$('#lightBtn').onclick = e => switchTheme(document.documentElement.dataset.theme === 'void' ? 'silk' : 'void', e.currentTarget);
$('#lightPick').onclick = e => {
  const b = e.target.closest('[data-light]'); if (!b) return;
  if (b.dataset.light !== 'auto') return switchTheme(b.dataset.light, b);
  saveSetting({themeAuto: true}).then(() => { renderLight(); followSystem(); });
};

// Smart viewport-clamped positioning for the HK ModLinks info tooltip (never clips at any zoom/resolution).
(() => {
  const wrap = $('#hkSortInfo'), tip = wrap?.querySelector('.hk-info-tip');
  if (!wrap || !tip) return;
  const place = () => {
    const r = wrap.getBoundingClientRect();
    const tw = Math.min(320, innerWidth - 24);
    tip.style.width = tw + 'px';
    const th = tip.offsetHeight || 150;
    const gap = 10, pad = 12;
    let left = r.right - tw + 12;
    left = Math.max(pad, Math.min(left, innerWidth - tw - pad));
    let top = r.bottom + gap;
    if (top + th > innerHeight - pad) {
      top = Math.max(pad, r.top - th - gap);
    }
    tip.style.left = Math.round(left) + 'px';
    tip.style.top = Math.round(top) + 'px';
  };
  const show = () => { place(); tip.classList.add('open'); };
  const hide = () => { tip.classList.remove('open'); };
  wrap.addEventListener('mouseenter', show);
  wrap.addEventListener('mouseleave', hide);
  wrap.addEventListener('focusin', show);
  wrap.addEventListener('focusout', hide);
  addEventListener('scroll', hide, {passive: true, capture: true});
  addEventListener('resize', () => { if (tip.classList.contains('open')) place(); });
})();
$('#newProfile').onclick = newProfile;
$('#importCodeBtn').onclick = () => compareCode();
$('#importCode').addEventListener('keydown', e => { if (e.key === 'Enter') $('#importCodeBtn').click(); });
$('#importFile').onchange = e => { uploadFiles([...e.target.files]); e.target.value = ''; };
$('#localFile').onchange = e => { uploadFiles([...e.target.files]); e.target.value = ''; };
$('#profileSelect').onchange = async e => {
  const name = e.target.value;
  if (!name) { await saveSetting({activeProfile: ''}); toast(t('profiles.noneToast')); return; }
  await act(() => api.post('/api/profile/apply', {name}), t('profiles.activated', {name})).catch(() => {});
};
async function launch() {
  if (!await readyToPlay()) return false;
  const own = S.st.modsActive && S.st.profiles.some(p => p.name === S.st.settings.activeProfile && p.ownSaves);
  if (own && !await steamStep()) return false;
  if (own) { S.ownAction = S.opening = true; showTask({running: true, title: t('own.opening'), detail: ' ', progress: -1}); $('#play').disabled = true; }
  try {
    const r = await api.post('/api/launch');
    if (r?.warn) toast(r.warn, 'warn', 6000);
    const modded = !!S.st.modsActive;
    toast(modded ? t('ops.launchingModded') : t('ops.launchingVanilla'), modded ? 'launch' : 'vanilla', 4200, modded ? t('mode.modded') : t('mode.vanilla'));
    return true;
  } catch (e) { toast(e.message, 'err', own ? 9000 : 4200); return false; }
  finally { if (own) { S.ownAction = S.opening = false; showTask({running: false}); $('#play').disabled = false; } }
}
$('#play').onclick = launch;
$$('[data-mode]').forEach(b => b.onclick = () => {
  const on = b.dataset.mode === 'on';
  if (on === S.st.modsActive) return;
  act(() => api.post('/api/mods-active', {active: on}), on ? t('ops.modsOn') : t('ops.vanillaOn')).catch(() => {});
});
const renderExploreSoon = debounce(renderExplore, 120);
const renderInstalledSoon = debounce(renderInstalled, 100);
$('#search').addEventListener('input', e => { S.q = e.target.value; S.page = 1; renderExploreSoon(); });
$('#searchInstalled').addEventListener('input', e => { S.qi = e.target.value; renderInstalledSoon(); });
$('#fltInstalled').onchange = e => { S.hideInstalled = e.target.checked; S.page = 1; renderExplore(); };
document.addEventListener('keydown', e => {
  const k = e.key.toLowerCase();
  if ((e.ctrlKey || e.metaKey) && k === 'k') {
    e.preventDefault();
    if (S.view === 'installed') { $('#searchInstalled').focus(); return; }
    if (S.view !== 'explore') setView('explore');
    $('#search').focus(); $('#search').select();
  }
  if (e.key === 'Escape' && $('#modal').classList.contains('hidden')) { closeMenus(); closeDetail(); }
  if ((e.ctrlKey || e.metaKey) && k === 's' && S.view === 'config' && S.cfgDirty) { e.preventDefault(); $('#cfgSave')?.click(); }
});
$('#sort').onchange = e => { S.sort = e.target.value; S.page = 1; renderExplore(); };
$('#loadMore').onclick = () => { S.page++; renderExplore(); };
$('#refreshCatalog').onclick = () => loadCatalog(true).then(ok => { if (ok) toast(t('explore.catalogUpdated')); });
$('#checkUpdates').onclick = () => loadCatalog(true).then(ok => ok && toast(S.st.updates.length ? t('updates.found', {count: S.st.updates.length}) : t('updates.allUpToDate')));
$('#updateAll').onclick = () => act(() => api.post('/api/update-all'), t('ops.updatedAll')).catch(() => {});
$('#enableAll').onclick = () => act(() => api.post('/api/enable-all', {enabled: true}), t('ops.enabledAll')).catch(() => {});
$('#disableAll').onclick = () => act(() => api.post('/api/enable-all', {enabled: false}), t('ops.disabledAll')).catch(() => {});
$('#openPlugins').onclick = () => api.post('/api/open', {what: 'plugins'}).catch(e => toast(e.message, 'err'));
$('#openConfigDir').onclick = () => api.post('/api/open', {what: 'config'}).catch(e => toast(e.message, 'err'));
$('#configFilter').oninput = debounce(renderConfigList, 120);
$('#logRefresh').onclick = () => { loadLog(); renderDoctor(true); };
$('#logCopy').onclick = async () => { try { await navigator.clipboard.writeText($('#logView').innerText); toast(t('logs.copied')); } catch { toast(t('logs.copyFailed'), 'err'); } };
$('#detectGame').onclick = () => detectGame('#detectResults');
$('#pickGame').onclick = pickGame;
$('#openGame').onclick = () => api.post('/api/open', {what: 'game'}).catch(e => toast(e.message, 'err'));
$('#openSaves').onclick = () => api.post('/api/open', {what: 'saves'}).catch(e => toast(e.message, 'err'));
$('#openData').onclick = () => api.post('/api/open', {what: 'data'}).catch(e => toast(e.message, 'err'));
$('#clearCache').onclick = async () => { try { await api.post('/api/clear-cache'); toast(t('settings.cacheCleared')); } catch (e) { toast(e.message, 'err'); } };
$('#reinstallLoader').onclick = () => act(() => api.post('/api/loader/install'), t('settings.reinstalled')).catch(() => {});
$('#removeAll').onclick = async () => {
  // Items in the mods folder that Loomfly didn't install are deleted too: say so, by name.
  const un = S.st?.unmanaged || [];
  const extra = un.length ? ' ' + t('settings.removeAllUnmanaged', {count: un.length, list: I18N.list(un.slice(0, 6)) + (un.length > 6 ? '…' : '')}) : '';
  if (!await confirmBox(t('settings.removeAllTitle'), t('settings.removeAllConfirm') + extra, t('settings.removeAllBtn'), true)) return;
  act(() => api.post('/api/loader/remove-all'), t('settings.removeAllDone')).catch(() => {});
};
$('#setLang').onchange = e => setLanguage(e.target.value);
$('#setFx').onchange = e => {
  document.documentElement.classList.toggle('calm', !e.target.checked); Ambient.wake();
  try { localStorage.setItem('loomfly-calm', e.target.checked ? '0' : '1'); } catch { /* */ }
  toast(e.target.checked ? t('settings.effectsOn') : t('settings.effectsOff'));
};
$('#setLaunch').onchange = e => {
  const lm = {...(S.st.settings.launchModes || {}), [S.st.activeGame]: e.target.value};
  saveSetting({launchMode: e.target.value, launchModes: lm});
};
$('#saveHkSources')?.addEventListener('click', async () => {
  const modLinksUrl = $('#setModLinksURL').value.trim();
  const apiLinksUrl = $('#setApiLinksURL').value.trim();
  await saveSetting({modLinksUrl, apiLinksUrl});
  toast(t('settings.hkSourcesSaved'));
  if (isHK()) await loadCatalog(true);
});
$('#resetHkSources')?.addEventListener('click', async () => {
  await saveSetting({modLinksUrl: '', apiLinksUrl: ''});
  toast(t('settings.hkSourcesSaved'));
  if (isHK()) await loadCatalog(true);
});
$('#setDeprecated').onchange = e => saveSetting({showDeprecated: e.target.checked});
$('#setNSFW').onchange = e => saveSetting({showNSFW: e.target.checked});
$('#setRemoveCfg').onchange = e => saveSetting({removeConfigOnRemove: e.target.checked});
$('#setContrast').onchange = e => { applyContrast(e.target.checked); saveSetting({highContrast: e.target.checked}); };
$('#setAutoRefresh').onchange = e => saveSetting({autoRefresh: e.target.checked});
$('#setProtocol').onchange = e => saveSetting({protocolHandler: e.target.checked}).then(() => e.target.checked && toast(t('settings.protocolOn')));

let dragDepth = 0;
const hasFiles = e => [...(e.dataTransfer?.types || [])].includes('Files');
window.addEventListener('dragenter', e => { if (!hasFiles(e)) return; e.preventDefault(); dragDepth++; $('#dropOverlay').classList.remove('hidden'); });
window.addEventListener('dragover', e => { if (hasFiles(e)) e.preventDefault(); });
window.addEventListener('dragleave', e => { if (!hasFiles(e)) return; dragDepth = Math.max(0, dragDepth - 1); if (!dragDepth) $('#dropOverlay').classList.add('hidden'); });
window.addEventListener('drop', e => { if (!hasFiles(e)) return; e.preventDefault(); dragDepth = 0; $('#dropOverlay').classList.add('hidden'); uploadFiles([...e.dataTransfer.files]); });

/* ---------------------------------------------------------------- boot */
// After a window border drag the native side resizes the page once, on release: the content fades
// into its new layout instead of jumping (the background stays put).
window.loomflyRefit = () => {
  const root = document.documentElement;
  if (matchMedia('(prefers-reduced-motion: reduce)').matches || root.classList.contains('calm')) return;
  root.classList.remove('refit-in'); root.classList.add('refit');
  let done = false;
  const show = () => { if (done) return; done = true; removeEventListener('resize', onR);
    requestAnimationFrame(() => requestAnimationFrame(() => { root.classList.add('refit-in'); root.classList.remove('refit');
      setTimeout(() => root.classList.remove('refit-in'), 260); })); };
  const onR = () => show();
  addEventListener('resize', onR);
  setTimeout(show, 120); // in case the size didn't actually change
};
// Linux/macOS have no native window around the page: Loomfly quits when the page says goodbye
// (window closed) or stops pinging for a long while (crash). Reloads ping again at once.
if (!navigator.userAgent.includes('Windows')) {
  const ping = () => api.post('/api/ping').catch(() => {});
  ping(); setInterval(ping, 15000);
  addEventListener('pagehide', () => navigator.sendBeacon('/api/bye?t=' + encodeURIComponent(TOKEN)));
}
// The loading screen goes once the first view is drawn, its fonts and artwork are decoded and frames come
// evenly again, so its fade never stutters. It never stays longer than 5 s.
const nextFrame = () => new Promise(r => requestAnimationFrame(r));
async function settled() {
  const art = $$('#decoBg img').filter(i => getComputedStyle(i).visibility !== 'hidden');
  await Promise.race([Promise.allSettled([document.fonts?.ready, ...art.map(i => i.decode())]), new Promise(r => setTimeout(r, 800))]);
  let last = await nextFrame(), calm = 0;
  for (const end = last + 700; calm < 3 && last < end;) { const n = await nextFrame(); calm = n - last < 26 ? calm + 1 : 0; last = n; }
}
function hideSplash() {
  const sp = document.getElementById('splash'); if (!sp || sp.classList.contains('gone')) return;
  sp.classList.add('gone'); Ambient.pause(false); setTimeout(() => sp.remove(), 320);
}
// Settings' style previews are drawn ahead of time, one per idle moment, so that page opens at once.
function warmPreviews() {
  const idle = window.requestIdleCallback || (f => setTimeout(f, 60)), todo = [...Deco.STYLES];
  const step = () => { const st = todo.shift(); if (!st) { renderStylePick(); return; } buildStylePreviewImg(st); idle(step, {timeout: 1500}); };
  setTimeout(() => idle(step, {timeout: 1500}), 900);
}
setTimeout(() => { // the disk may be busy: say it instead of an endless bar
  const sp = $('#splash'); if (!sp || sp.classList.contains('gone')) return;
  sp.insertAdjacentHTML('beforeend', `<p>${esc(t('common.slowStart'))}</p>`);
}, 4000);
setTimeout(function show() { if (!S.st) { setTimeout(show, 500); return; } if (S.booting) { S.booting = false; setView('explore'); } hideSplash(); }, 5000); // slow disk or network: show what there is
(async function boot() {
  I18N.setLang(I18N.match(document.documentElement.lang));
  $('#setLang').innerHTML = I18N.LANGS.map(l => `<option value="${l.code}">${esc(l.name)}</option>`).join('');
  I18N.apply();
  hydrateIcons();
  CSelect.enhanceAll();
  CSelect.watch($('#app'));
  Ambient.init();
  Ambient.pause(true); // nothing moves behind the loading screen
  sizeFx();
  addEventListener('resize', debounce(sizeFx, 200));
  Deco.set(Deco.current());
  applyTheme(document.documentElement.dataset.theme || 'void');
  S.booting = true;
  if (document.readyState === 'loading') await new Promise(r => addEventListener('DOMContentLoaded', r, {once: true})); // features.js comes next
  await refreshState();
  const needFetch = !S.st?.catalogCount || S.st.settings.autoRefresh;
  if (S.st?.catalogCount) await loadCatalog(false).catch(e => toast(e.message, 'err'));
  S.booting = false;
  setView('explore');
  await settled();
  hideSplash();
  Pad.start();
  warmPreviews();
  AppUpdate.greet();
  AppUpdate.check();
  // behind the first-run questions too: nobody should answer them and find an old list, or none
  if (needFetch) setTimeout(() => loadCatalog(true, true).catch(() => {}), S.catalog.length ? 600 : 0); // let the page appear first
  await maybeShowFirstRunSetup();
})();
