// The asteroid belt behind everything: natural stars, a band of dust, and tumbled rocks drifting along it.
const dice = s => () => (s = s * 16807 % 2147483647) / 2147483647;
const TILT = -.42, LIGHT = ['255,255,255', '214,228,255', '236,241,255', '255,240,220', '255,222,190'];
const still = matchMedia('(prefers-reduced-motion: reduce)');

export function belt(canvas) {
  const g = canvas.getContext('2d'), sheet = new Image(); let night = '#05070b', tint = '132,148,168', some = {rocks: true, stars: true}, back, rocks = [], dust = [], w, h, d, L, timer;
  sheet.src = 'rocks.webp'; sheet.onload = () => draw(0);
  function star(c, x, y, r, a, col) { const f = c.createRadialGradient(x, y, 0, x, y, r * 2.6); f.addColorStop(0, `rgba(${col},${a})`); f.addColorStop(.35, `rgba(${col},${a * .42})`); f.addColorStop(1, `rgba(${col},0)`); c.fillStyle = f; c.fillRect(x - r * 2.6, y - r * 2.6, r * 5.2, r * 5.2); }
  function paint() {
    d = Math.min(2, devicePixelRatio || 1); w = innerWidth; h = innerHeight; if (!w || !h) return; L = Math.hypot(w, h) * 1.15;
    canvas.width = w * d; canvas.height = h * d; back = document.createElement('canvas'); back.width = w * d; back.height = h * d;
    const c = back.getContext('2d'), r = dice(77); c.scale(d, d); c.fillStyle = night; c.fillRect(0, 0, w, h);
    if (some.stars) for (let i = 0, n = w * h / 1500; i < n; i++) { const m = r() ** 11; star(c, r() * w, r() * h, .3 + .85 * m, Math.min(1, .1 + .4 * r() ** 2.6 + .5 * m), LIGHT[r() * 5 | 0]); }
    // sunlight scattered by the dust
    c.save(); c.translate(w * .42, h * .5); c.rotate(TILT);
    const haze = c.createLinearGradient(0, -h * .34, 0, h * .34); haze.addColorStop(0, `rgba(${tint},0)`); haze.addColorStop(.5, `rgba(${tint},.085)`); haze.addColorStop(1, `rgba(${tint},0)`); c.fillStyle = haze; c.fillRect(-L, -h * .34, 2 * L, h * .68);
    c.restore();
    const bell = () => (r() + r() + r() + r() - 2) / 2; rocks = []; dust = [];
    for (let i = 0; i < 1500; i++) { const z = r(); dust.push({u: r(), v: bell() * h * .42, s: .35 + .75 * z ** 3, a: .14 + .5 * r() ** 2, z: .25 + z * .5, c: r() < .5 ? '#b9c6d6' : '#cbbfae'}); }
    for (let i = 0; i < 120; i++) { const z = r() ** 3.6; rocks.push({u: r(), v: bell() * h * (.46 + .5 * z), s: 3 + 44 * z, z: .5 + z * 2.2, k: r() * 10 | 0, a: .45 + .5 * r()}); }
    rocks.sort((a, b) => a.s - b.s); draw(performance.now() / 1000);
  }
  function draw(t) {
    if (!back) return; g.setTransform(1, 0, 0, 1, 0, 0); g.globalAlpha = 1; g.drawImage(back, 0, 0); g.imageSmoothingQuality = 'high';
    const cos = Math.cos(TILT), sin = Math.sin(TILT), place = q => { const x = ((q.u + t * .00042 * q.z) % 1 - .5) * L; return [w * .42 + x * cos - q.v * sin, h * .5 + x * sin + q.v * cos]; };
    g.scale(d, d);
    for (const q of dust) { const [x, y] = place(q); g.globalAlpha = q.a; g.fillStyle = q.c; g.fillRect(x, y, q.s, q.s); }
    if (sheet.complete && some.rocks) for (const q of rocks) { const [x, y] = place(q); if (x < -60 || y < -60 || x > w + 60 || y > h + 60) continue; g.globalAlpha = x > w - 110 ? q.a * .35 : q.a; g.drawImage(sheet, q.k * 160, 0, 160, 160, x - q.s / 2, y - q.s / 2, q.s, q.s); }
  }
  addEventListener('resize', () => { clearTimeout(timer); timer = setTimeout(paint, 120); });
  setInterval(() => { if (!document.hidden && !still.matches) draw(performance.now() / 1000); }, 50);
  paint();
  return t => { if (t.night === night && t.haze === tint && t.rocks === some.rocks && t.stars === some.stars) return; night = t.night; tint = t.haze; some = t; clearTimeout(timer); timer = setTimeout(paint, 30); };
}
