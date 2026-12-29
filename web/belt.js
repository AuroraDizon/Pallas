// The asteroid belt behind everything: natural stars, a band of dust, and tumbled rocks drifting along it.
const dice = s => () => (s = s * 16807 % 2147483647) / 2147483647;
const TILT = -.42, LIGHT = ['255,255,255', '214,228,255', '236,241,255', '255,240,220', '255,222,190'];
const still = matchMedia('(prefers-reduced-motion: reduce)');

const sprite = (w, h, f) => { const c = document.createElement('canvas'); c.width = w; c.height = h; const g = c.getContext('2d'), m = g.createImageData(w, h); for (let y = 0, i = 0; y < h; y++) for (let x = 0; x < w; x++, i += 4) { const [r, gr, b, a] = f(x, y), v = a * 255 + Math.random() - .5; m.data[i] = r; m.data[i + 1] = gr; m.data[i + 2] = b; m.data[i + 3] = v; } g.putImageData(m, 0, 0); return c; };
const SPARKS = LIGHT.map(l => { const c = l.split(',').map(Number); return sprite(48, 48, (x, y) => { const r = Math.hypot(x - 23.5, y - 23.5) / 24; return [...c, Math.max(0, Math.min(1, Math.exp(-((r / .13) ** 2)) + .16 * Math.exp(-r * 6.5) - .001))]; }); });
const TAIL = sprite(1320, 360, (px, py) => {
  const x = (px - 120) / 1200, y = (py - 180) / 180, r = Math.hypot(px - 120, py - 180), up = Math.max(0, x), end = Math.max(0, 1 - up) ** 1.5;
  const head = Math.exp(-((r / 3.6) ** 2)) + .55 * Math.exp(-r / 11) + .2 * Math.exp(-r / 34), bend = y - .62 * up ** 1.5, wide = .035 + .36 * up ** .8;
  const dust = x > 0 ? .44 * end * Math.exp(-((bend / wide) ** 2)) / (1 + 4.5 * up) * Math.min(1, x * 40) : 0, gas = x > 0 ? .42 * end * Math.exp(-(((y + .16 * up) / (.014 + .05 * up)) ** 2)) * (.8 + .2 * Math.sin(up * 38 + Math.sin(up * 11) * 3)) / (1 + 3 * up) * Math.min(1, x * 40) : 0;
  const a = Math.min(1, head + dust + gas), k = gas / (dust + gas + head + 1e-6), n = dust / (dust + gas + head + 1e-6); return [236 - 130 * k + 14 * n, 244 - 50 * k - 6 * n, 255 - 40 * n, a * Math.min(1, (1320 - px) / 80, px / 60, (180 - Math.abs(py - 180)) / 20)];
});

export function belt(canvas) {
  const g = canvas.getContext('2d'), sheet = new Image(); let night = '#05070b', tint = '132,148,168', some = {rocks: true, stars: true, comets: true}, back, bright = [], comet = null, due = 9, rocks = [], dust = [], w, h, d, L, timer;
  sheet.src = 'rocks.webp'; sheet.onload = () => draw(0);
  function star(c, x, y, r, a, col) { const f = c.createRadialGradient(x, y, 0, x, y, r * 2.6); f.addColorStop(0, `rgba(${col},${a})`); f.addColorStop(.35, `rgba(${col},${a * .42})`); f.addColorStop(1, `rgba(${col},0)`); c.fillStyle = f; c.fillRect(x - r * 2.6, y - r * 2.6, r * 5.2, r * 5.2); }
  function paint() {
    d = Math.min(2, devicePixelRatio || 1); w = innerWidth; h = innerHeight; if (!w || !h) return; L = Math.hypot(w, h) * 1.15;
    canvas.width = w * d; canvas.height = h * d; back = document.createElement('canvas'); back.width = w * d; back.height = h * d;
    const c = back.getContext('2d'), r = dice(77); c.scale(d, d); c.fillStyle = night; c.fillRect(0, 0, w, h);
    if (some.stars) for (let i = 0, n = w * h / 1500; i < n; i++) { const m = r() ** 11; star(c, r() * w, r() * h, .3 + .85 * m, Math.min(1, .1 + .4 * r() ** 2.6 + .5 * m), LIGHT[r() * 5 | 0]); }
    bright = []; if (some.stars) for (let i = 0, n = Math.min(260, w * h / 6500); i < n; i++) bright.push({x: r() * w, y: r() * h, s: .85 + 1.3 * r() ** 3, a: .6 + .4 * r(), c: r() * 5 | 0, f: .5 + 1.6 * r(), p: r() * 7, q: r() * 7, k: .55 + .45 * r()});
    // sunlight scattered by the dust
    c.save(); c.translate(w * .42, h * .5); c.rotate(TILT);
    const haze = c.createLinearGradient(0, -h * .34, 0, h * .34); haze.addColorStop(0, `rgba(${tint},0)`); haze.addColorStop(.5, `rgba(${tint},.085)`); haze.addColorStop(1, `rgba(${tint},0)`); c.fillStyle = haze; c.fillRect(-L, -h * .34, 2 * L, h * .68);
    c.restore();
    const bell = () => (r() + r() + r() + r() - 2) / 2; rocks = []; dust = [];
    for (let i = 0; i < 1500; i++) { const z = r(); dust.push({u: r(), v: bell() * h * .42, s: .35 + .75 * z ** 3, a: .14 + .5 * r() ** 2, z: .25 + z * .5, c: r() < .5 ? '#b9c6d6' : '#cbbfae'}); }
    for (let i = 0; i < 120; i++) { const z = r() ** 3.6; rocks.push({u: r(), v: bell() * h * (.46 + .5 * z), s: 3 + 44 * z, z: .5 + z * 2.2, k: r() * 10 | 0, a: .45 + .5 * r()}); }
    rocks.sort((a, b) => a.s - b.s); draw(performance.now() / 1000);
  }
  // A comet: a small glowing head, a broad pale tail of dust and a thin bluish one of gas, both blown away from the sun.
  function passing(t) {
    if (!some.comets) { comet = null; return; }
    if (!comet) { if (t < due) return; const far = Math.min(w, h), a = Math.random(); comet = {from: t, last: 15 + 9 * Math.random(), x: w * (.35 + .75 * a), y: h * (1.02 - .5 * Math.random()), dx: -w * (.42 + .3 * Math.random()), dy: -h * (.2 + .28 * Math.random()), size: far * (.34 + .3 * Math.random()), lean: (Math.random() - .5) * .3}; }
    const c = comet, k = (t - c.from) / c.last; if (k >= 1 || k < 0) { comet = null; due = t + 25 + 45 * Math.random(); return; }
    g.save(); g.globalAlpha = .95 * Math.sin(Math.PI * k) ** .8; g.translate(c.x + c.dx * k, c.y + c.dy * k); g.rotate(Math.atan2(-c.dy, -c.dx) + c.lean); const s = c.size / 600; g.drawImage(TAIL, -60 * s, -90 * s, 660 * s, 180 * s); g.restore();
  }
  function draw(t) {
    if (!back) return; g.setTransform(1, 0, 0, 1, 0, 0); g.globalAlpha = 1; g.imageSmoothingQuality = 'low'; g.drawImage(back, 0, 0);
    const cos = Math.cos(TILT), sin = Math.sin(TILT), place = q => { const x = ((q.u + t * .00042 * q.z) % 1 - .5) * L; return [w * .42 + x * cos - q.v * sin, h * .5 + x * sin + q.v * cos]; };
    g.scale(d, d); g.save(); g.globalCompositeOperation = 'lighter';
    for (const q of bright) { const v = Math.sin(t * q.f * 2.3 + q.p) * .5 + Math.sin(t * q.f * 3.7 + q.q) * .3 + Math.sin(t * q.f * 7.9 + q.p * 2) * .2; g.globalAlpha = Math.max(.04, q.a * (1 - q.k * (.5 - .5 * v) * 1.25)); const s = q.s * 9; g.drawImage(SPARKS[q.c], q.x - s / 2, q.y - s / 2, s, s); }
    passing(t); g.restore(); g.imageSmoothingQuality = 'high';
    for (const q of dust) { const [x, y] = place(q); g.globalAlpha = q.a; g.fillStyle = q.c; g.fillRect(x, y, q.s, q.s); }
    if (sheet.complete && some.rocks) for (const q of rocks) { const [x, y] = place(q); if (x < -60 || y < -60 || x > w + 60 || y > h + 60) continue; g.globalAlpha = x > w - 110 ? q.a * .35 : q.a; g.drawImage(sheet, q.k * 160, 0, 160, 160, x - q.s / 2, y - q.s / 2, q.s, q.s); }
  }
  addEventListener('resize', () => { clearTimeout(timer); timer = setTimeout(paint, 120); });
  setInterval(() => { if (!document.hidden && !still.matches) draw(performance.now() / 1000); }, 50);
  paint();
  canvas.comet = () => { due = 0; };
  return t => { if (t.night === night && t.haze === tint && t.rocks === some.rocks && t.stars === some.stars && t.comets === some.comets) return; night = t.night; tint = t.haze; some = t; clearTimeout(timer); timer = setTimeout(paint, 30); };
}
