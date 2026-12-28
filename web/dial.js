// The controls, wrapped round Pallas.
const C = 320, rad = Math.PI / 180, FROM = 137, SPAN = 266, R = 206;
const at = (a, r) => [C + r * Math.cos(a * rad), C + r * Math.sin(a * rad)];
const arc = (a, b, r, back) => { const [x, y] = at(a, r), [u, v] = at(b, r); return `M${x.toFixed(2)} ${y.toFixed(2)}A${r} ${r} 0 ${Math.abs(b - a) > 180 ? 1 : 0} ${back ? 0 : 1} ${u.toFixed(2)} ${v.toFixed(2)}`; };
export const clock = s => { s = Math.max(0, Math.floor(s || 0)); const h = s / 3600 | 0, m = (s / 60 | 0) % 60; return (h ? h + ':' + String(m).padStart(2, '0') : m) + ':' + String(s % 60).padStart(2, '0'); };
export const ICONS = {
  mic: '<rect x="-3.6" y="-11" width="7.2" height="13" rx="3.6"/><path class="line" d="M-7.2-2.2a7.2 7.2 0 0 0 14.4 0M0 5.2V10M-3.8 10h7.6"/>', stop: '<rect x="-7" y="-7" width="14" height="14" rx="2"/>',
  plus: '<path class="line" d="M0-8V8M-8 0H8"/>', file: '<path class="line" d="M-9.5-2v4M-5.7-6V6M-1.9-9.5v19M1.9-4.5v9M5.7-7.5v15M9.5-2v4"/>',
  write: '<path class="line" d="M-8 8.5l1.2-4.6L4.6-7.5a2.3 2.3 0 0 1 3.4 3.2L-3.4 7.2zM2.5-5.5 6-2"/>', notes: '<path class="line" d="M-9-7H9M-9-2.3H9M-9 2.4H9M-9 7.1H3"/>',
  words: '<path class="line" d="M-9.5 7-4.8-7-.1 7M-8-.0 M-7.9 2.4h6.2M9.2-1.6V7M9.2 2.8a3.6 4.1 0 1 1-7.2 0 3.6 4.1 0 1 1 7.2 0"/>',
  settings: '<circle class="line" r="3.3"/><path class="line" d="M0-9.8v2.5M0 7.3v2.5M-9.8 0h2.5M7.3 0h2.5M-6.9-6.9l1.7 1.7M5.2 5.2l1.7 1.7M-6.9 6.9l1.7-1.7M5.2-5.2l1.7-1.7"/>',
  play: '<path d="M-5.5-8.5 9 0-5.5 8.5z"/>', pause: '<path d="M-7-8h4.8v16H-7zM2.2-8H7v16H2.2z"/>', up: '<path class="line" d="M-6 3 0-3l6 6"/>', down: '<path class="line" d="M-6-3 0 3l6-6"/>',
  close: '<path class="line" d="m-5-5 10 10m0-10-10 10"/>', bin: '<path class="line" d="M-8-6H8M-3-6v-2.5h6V-6M-6-6l.8 14.5H5.2L6-6"/>',
};
export const icon = (n, size = 20) => `<svg class="i" viewBox="-12 -12 24 24" width="${size}" height="${size}" aria-hidden="true">${ICONS[n]}</svg>`;

export function dial(svg, act) {
  const btn = (id, a, r, size, name, pic, cls = '', cap = '') => { const [x, y] = at(a, r); return `<g class="b ${cls}" id="d-${id}" role="button" tabindex="0" aria-label="${name}" transform="translate(${x.toFixed(1)} ${y.toFixed(1)})"><title>${name}</title><circle class="hit" r="${size + 6}"/><circle class="disc" r="${size}"/><circle class="edge" r="${size}"/><g class="g" transform="scale(${(size / 19).toFixed(2)})">${ICONS[pic]}</g>${cap ? `<text class="cap" y="${size + 18}">${cap}</text>` : ''}</g>`; };
  svg.innerHTML = `<defs>
    <linearGradient id="metal" x1="0" y1="0" x2=".6" y2="1"><stop offset="0" stop-color="#fff" stop-opacity=".95"/><stop offset=".28" style="stop-color:var(--ice)" stop-opacity=".55"/><stop offset=".55" style="stop-color:color-mix(in srgb,var(--ice) 42%,var(--night))" stop-opacity=".8"/><stop offset=".8" style="stop-color:var(--night)" stop-opacity=".9"/><stop offset="1" style="stop-color:var(--ice)" stop-opacity=".7"/></linearGradient>
    <radialGradient id="glass" cx=".36" cy=".24" r=".95"><stop offset="0" style="stop-color:color-mix(in srgb,var(--ice) 62%,var(--night))"/><stop offset=".38" style="stop-color:color-mix(in srgb,var(--ice) 24%,var(--night))"/><stop offset="1" style="stop-color:color-mix(in srgb,var(--ice) 4%,var(--night))"/></radialGradient>
    <path id="p-title" d="${arc(205, 335, 266)}"/><path id="p-sub" d="${arc(207, 333, 242)}"/><path id="p-name" d="${arc(150, 30, 146, true)}"/></defs>
    <text class="name" aria-hidden="true"><textPath href="#p-name" startOffset="50%">PALLAS</textPath></text>
    <path class="track" d="${arc(FROM, FROM + SPAN, R)}"/><path id="d-run" class="run" d=""/>
    <text class="song" id="d-title"><textPath href="#p-title" startOffset="50%"></textPath></text><text class="whoo" id="d-sub"><textPath href="#p-sub" startOffset="50%"></textPath></text>
    <text class="time" id="d-now" x="${at(149, 240)[0]}" y="${at(149, 240)[1]}"></text><text class="time" id="d-end" x="${at(31, 240)[0]}" y="${at(31, 240)[1]}"></text>
    ${btn('new', 118, 238, 23, 'New note', 'plus', '', 'New note')}${btn('talk', 90, 226, 38, 'Start recording', 'mic', 'big')}${btn('open', 62, 238, 23, 'Open a recording', 'file', '', 'Open a file')}`;
  const $ = id => svg.querySelector('#d-' + id);
  for (const k of ['new', 'talk', 'open']) { $(k).addEventListener('click', () => act(k)); $(k).addEventListener('keydown', e => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); act(k); } }); }
  const fit = (t, s) => { const p = t.firstElementChild; if (t.said === s) return; t.said = s; const room = svg.querySelector(p.getAttribute('href')).getTotalLength() - 8; p.textContent = s; let r = [...s]; if (p.getComputedTextLength() <= room) return; r = r.slice(0, Math.max(1, Math.floor(r.length * room / p.getComputedTextLength()))); do { p.textContent = r.join('').trimEnd() + '…'; r.pop(); } while (r.length && p.getComputedTextLength() > room); };
  document.fonts.ready.then(() => { for (const k of ['title', 'sub']) { const t = $(k), s = t.said; t.said = null; if (s) fit(t, s); } });
  return {
    text(t, s) { fit($('title'), t); fit($('sub'), s); },
    run(p) { $('run').setAttribute('d', p > .001 ? arc(FROM, FROM + SPAN * Math.min(1, p), R) : ''); },
    time(a, b) { $('now').textContent = a; $('end').textContent = b; },
    talk(on) { const g = $('talk'), n = on ? 'Stop recording' : 'Start recording'; g.querySelector('.g').innerHTML = ICONS[on ? 'stop' : 'mic']; g.setAttribute('aria-label', n); g.querySelector('title').textContent = n + ' (Ctrl Space)'; },
    off(k, v) { $(k).classList.toggle('off', v); $(k).setAttribute('aria-disabled', v); $(k).tabIndex = v ? -1 : 0; },
  };
}

/** The voice, as fine marks round the ring: low tones at both ends, high ones over the top. */
export function bars(canvas) {
  const N = 132, tone = {ice: '#c2d8ee', sun: '#ffd7a1'}, now = new Float32Array(N); let want = null, going = false;
  const g = canvas.getContext('2d');
  function draw() {
    const b = canvas.clientWidth, d = Math.min(2, devicePixelRatio || 1); if (canvas.width !== Math.round(b * d)) canvas.width = canvas.height = Math.round(b * d);
    const k = canvas.width / 640; g.setTransform(k, 0, 0, k, 0, 0); g.clearRect(0, 0, 640, 640); g.lineCap = 'round'; let busy = !!want;
    for (let i = 0; i < N; i++) {
      const m = Math.abs(i - (N - 1) / 2) / (N / 2), p = (1 - m) * 23, q = Math.floor(p), v = want ? (want[q] * (1 - p + q) + (want[q + 1] || 0) * (p - q)) ** 1.6 : 0;
      now[i] += v > now[i] ? (v - now[i]) * .55 : (v - now[i]) * .14; if (now[i] > .005) busy = true;
      const a = FROM + 4 + (SPAN - 8) * i / (N - 1), [x, y] = at(a, 215), [u, w] = at(a, 216 + 20 * now[i]);
      g.globalAlpha = .16 + .75 * Math.min(1, now[i] * 1.6); g.strokeStyle = now[i] > .06 ? tone.sun : tone.ice; g.lineWidth = 1.5; g.beginPath(); g.moveTo(x, y); g.lineTo(u, w); g.stroke();
    }
    if (busy) requestAnimationFrame(draw); else going = false;
  }
  const go = () => { if (!going) { going = true; requestAnimationFrame(draw); } };
  addEventListener('resize', go); go();
  const f = v => { want = v; go(); }; f.tone = t => { Object.assign(tone, t); go(); }; return f;
}
