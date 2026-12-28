// Playing along with the text: the recording a note came from, or one of Pallas's own voices.
import {icon, clock} from './dial.js';

const low = s => s.toLowerCase().normalize('NFKD').replace(/[^\p{L}\p{N}]+/gu, '');

/** The words of a text and where they are. Names of speakers at the start of a line aren't said. */
export function wordsOf(s, labels = []) {
  const out = []; let skip = -1;
  for (const m of s.matchAll(/[^\s\u2014]+/g)) {
    if (m.index < skip) continue; if (!m.index || s[m.index - 1] === '\n') { const l = labels.find(l => s.startsWith(l, m.index)); if (l) { skip = m.index + l.length; continue; } }
    const k = low(m[0]); if (k) out.push({at: m.index, to: m.index + m[0].length, k});
  }
  return out;
}

/** Gives each word of the text the time it was said. The text may have been edited since: what matches is
    lined up, and words in between get a time in between. */
export function lineUp(words, times) {
  const t = times.map(([at, w]) => ({at, k: low(w)})).filter(x => x.k), same = (i, j) => i < words.length && j < t.length && words[i].k === t[j].k; let i = 0, j = 0;
  for (const w of words) w.t = null;
  while (i < words.length && j < t.length) {
    if (same(i, j)) { words[i++].t = t[j++].at; continue; }
    let found = false;
    for (let d = 1; d < 60 && !found; d++) for (let a = 0; a <= d && !found; a++) { const b = d - a; if (same(i + a, j + b) && (words[i + a].k.length > 6 || same(i + a + 1, j + b + 1) || i + a + 1 >= words.length || j + b + 1 >= t.length)) { i += a; j += b; found = true; } }
    if (!found) { i++; j++; }
  }
  for (let a = 0; a < words.length; a++) if (words[a].t === null) {
    let b = a; while (b < words.length && words[b].t === null) b++;
    const from = a ? words[a - 1].t : null, to = b < words.length ? words[b].t : null;
    for (let c = a; c < b; c++) words[c].t = from !== null && to !== null ? from + (to - from) * (c - a + 1) / (b - a + 1) : from !== null ? from + .3 * (c - a + 1) : Math.max(0, to - .3 * (b - c));
    a = b;
  }
  return words;
}

/** Sentences short enough for one breath of the voice. */
export function sentences(s, labels = []) {
  const out = [];
  for (const x of new Intl.Segmenter('en', {granularity: 'sentence'}).segment(s)) {
    let at = x.index, rest = x.segment;
    while (rest) {
      let n = rest.indexOf('\n'); n = n < 0 ? rest.length : n + 1;
      if (n > 320) { const cut = Math.max(...[', ', '; ', ': ', ' \u2013 ', '\u2014'].map(c => rest.lastIndexOf(c, 300))); n = cut > 80 ? cut + 1 : Math.max(rest.lastIndexOf(' ', 300), 1); if (n < 80) n = 300; }
      let part = rest.slice(0, n), start = at; const l = labels.find(l => part.startsWith(l) && (!start || s[start - 1] === '\n')); if (l) { start += l.length; part = part.slice(l.length); }
      const lead = part.length - part.trimStart().length; part = part.trim(); const was = out[out.length - 1]; if (was && was.text.length < 28 && /[\p{L}\p{N}]/u.test(part) && !s.slice(was.at, start + lead).includes('\n')) { was.to = start + lead + part.length; was.text = s.slice(was.at, was.to); } else if (/[\p{L}\p{N}]/u.test(part)) out.push({at: start + lead, to: start + lead + part.length, text: part});
      at += n; rest = rest.slice(n);
    }
  }
  return out;
}

export function player({$, text, plain, labels, bars, ring, toast, state, voices}) {
  let ctx, tap, mode = '', words = [], times = null, cur = -1, frame, touched = 0, who = '';
  const audio = new Audio(); audio.preload = 'auto';
  let list = [], n = 0, made = new Map(), node = null, begun = 0, from = 0, paused = false, turn = 0, dur = 0, shifted = false;
  const speed = () => +$('ps').value, on = () => mode && (mode === 'sound' ? !audio.paused : !paused);

  function sound() { if (!ctx) { ctx = new AudioContext(); tap = ctx.createAnalyser(); tap.fftSize = 1024; tap.smoothingTimeConstant = .5; tap.connect(ctx.destination); ctx.createMediaElementSource(audio).connect(tap); } ctx.resume(); }
  const rangeOf = (a, b) => { const w = document.createTreeWalker(text, 4), r = document.createRange(); let p = 0, t, open = false; while ((t = w.nextNode())) { const e = p + t.length; if (!open && a < e) { r.setStart(t, a - p); open = true; } if (open && b <= e) { r.setEnd(t, b - p); return r; } p = e; } return null; };
  const paint = (name, a, b) => { if (!window.Highlight) return; const r = a >= 0 ? rangeOf(a, b) : null; if (r) CSS.highlights.set(name, new Highlight(r)); else CSS.highlights.delete(name); return r; };
  function follow(r) { if (!r || Date.now() - touched < 4000) return; const s = $('scroll'), a = r.getBoundingClientRect(), b = s.getBoundingClientRect(); if (a.top < b.top + 30 || a.bottom > b.bottom - 60) s.scrollBy({top: a.top - b.top - b.height * .35, behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth'}); }
  for (const e of ['wheel', 'pointerdown']) $('scroll').addEventListener(e, () => touched = Date.now());

  function mark(i) { if (i === cur) return; cur = i; follow(paint('now', i < 0 ? -1 : words[i].at, i < 0 ? -1 : words[i].to)); }
  const wordAt = t => { let a = 0, b = words.length; while (a < b) { const m = (a + b) >> 1; words[m].t <= t ? a = m + 1 : b = m; } return a - 1; };
  function tick() {
    cancelAnimationFrame(frame); if (!mode) return; frame = requestAnimationFrame(tick);
    if (on()) { const d = new Uint8Array(tap.frequencyBinCount), hz = ctx.sampleRate / tap.fftSize; tap.getByteFrequencyData(d); bars(Array.from({length: 24}, (_, k) => { const a = Math.floor(80 * 75 ** (k / 24) / hz), b = Math.max(a, Math.floor(80 * 75 ** ((k + 1) / 24) / hz)); let m = 0; for (let q = a; q <= b; q++) m = Math.max(m, d[q]); return Math.max(0, m / 255 - .15) * 1.1; })); }
    if (mode === 'sound') { const t = audio.currentTime, l = audio.duration || 0; if (times) mark(wordAt(t + .06)); $('pt').textContent = clock(t) + ' / ' + clock(l); if (document.activeElement !== $('pos') || on()) $('pos').value = l ? t / l * 1000 : 0; ring.run(l ? t / l : 0); }
    else if (node && !paused) { const t = ctx.currentTime - begun; mark(wordAt(t)); ring.run((n + Math.min(1, dur ? t / dur : 0)) / list.length); $('pos').value = n / Math.max(1, list.length - 1) * 1000; }
  }
  function face() { const o = on(); $('pp').innerHTML = icon(o ? 'pause' : 'play'); $('pp').title = o ? 'Pause' : 'Play'; $('pp').setAttribute('aria-label', o ? 'Pause' : 'Play'); $('player').hidden = !mode; $('pv').hidden = mode !== 'voice'; $('play').classList.toggle('on', mode === 'sound'); $('read').classList.toggle('on', mode === 'voice'); document.body.classList.toggle('playing', !!mode); if (!o) bars(null); if (mode === 'voice') $('pt').textContent = `${n + 1} of ${list.length}`; state(!mode ? '' : !o ? 'Paused' : mode === 'sound' ? 'Playing the recording' : `${who} is reading`); }

  function close() { if (!mode) return; mode = ''; turn++; audio.pause(); audio.removeAttribute('src'); audio.load(); drop(); made.clear(); cancelAnimationFrame(frame); paint('now', -1); paint('sentence', -1); cur = -1; times = null; ring.run(0); face(); }
  const drop = () => { if (node) { node.onended = null; try { node.stop(); } catch {} node = null; } };

  // ---- the recording
  const align = () => { shifted = false; words = times ? lineUp(wordsOf(plain(), labels()), times) : []; for (let i = 1; i < words.length; i++) words[i].t = Math.max(words[i].t, words[i - 1].t); cur = -1; };
  async function record(id) {
    if (mode === 'sound') return close(); close(); sound(); mode = 'sound'; const mine = ++turn; audio.src = '/_sound/' + id; audio.playbackRate = speed(); face(); tick();
    try { const r = await fetch('/_times/' + id); if (turn !== mine) return; if (r.ok) { times = await r.json(); align(); } } catch {}
    if (turn !== mine) return; try { await audio.play(); } catch { if (turn === mine) { close(); toast('This recording can’t be played here.'); } } face();
  }
  audio.onended = audio.onpause = audio.onplay = () => mode === 'sound' && face();

  // ---- the voice
  const get = i => { if (i >= list.length) return null; if (!made.has(i)) { const c = new AbortController(), v = $('pv').value; made.set(i, {c, p: fetch('/_read?' + new URLSearchParams({text: list[i].text, voice: v, speed: speed()}), {signal: c.signal}).then(async r => { if (!r.ok) throw Error(await r.text()); let w = []; try { w = JSON.parse(decodeURIComponent(r.headers.get('X-Words') || '[]')); } catch {} return {w, b: await ctx.decodeAudioData(await r.arrayBuffer())}; })}); made.get(i).p.catch(() => {}); } return made.get(i).p; };
  const forget = keep => { for (const [i, m] of made) if (i < keep || i > keep + 2) { m.c.abort(); made.delete(i); } };
  function read(at, upTo) {
    if (!voices().ready) return; const s = plain(); close(); sound(); list = sentences(s, labels()).filter(x => x.to > at && (upTo === undefined || x.at < upTo)); if (!list.length) return toast('There’s nothing to read here.');
    if (upTo !== undefined) { const l = list[list.length - 1]; if (l.to > upTo) { l.text = s.slice(l.at, upTo).trim() || l.text; l.to = l.at + l.text.length; } } if (list[0].at < at) { const k = s.slice(at, list[0].to).trimStart(); if (/[\p{L}\p{N}]/u.test(k)) list[0] = {at: list[0].to - k.length, to: list[0].to, text: k}; }
    mode = 'voice'; paused = false; n = 0; face(); tick(); say();
  }
  async function say(gap = 0) {
    const mine = ++turn; drop(); forget(n); paint('now', -1); cur = -1; words = []; who = voices().name($('pv').value); face(); let x;
    try { x = await get(n); } catch (e) { if (turn === mine && mode) { close(); toast('The voice stopped: ' + e.message); } return; }
    get(n + 1)?.catch(() => {}); get(n + 2)?.catch(() => {}); if (turn !== mine || !mode) return;
    place(list[n]); const q = list[n]; dur = x.b.duration; words = wordsOf(q.text).map(w => ({...w, at: w.at + q.at, to: w.to + q.at}));
    if (x.w.length) lineUp(words, x.w); else { const all = q.text.length; for (const w of words) w.t = .05 + (dur - .3) * (w.at - q.at) / all; }
    follow(paint('sentence', q.at, q.to)); node = ctx.createBufferSource(); node.buffer = x.b; node.connect(tap); node.onended = () => { if (turn !== mine) return; if (++n < list.length) say(plain().slice(q.to, list[n].at).includes('\n') ? .55 : .22); else close(); }; begun = ctx.currentTime + gap; node.start(begun); if (paused) ctx.suspend(); face();
  }
  // edited while reading: find the sentence again nearby
  function place(q) { if (!shifted) return; const s = plain(); let best = -1; for (let i = s.indexOf(q.text); i >= 0; i = s.indexOf(q.text, i + 1)) if (best < 0 || Math.abs(i - q.at) < Math.abs(best - q.at)) best = i; if (best >= 0) { const d = best - q.at; for (const k of list) if (k.at >= q.at) { k.at += d; k.to += d; } } }

  $('pp').innerHTML = icon('play'); $('px').innerHTML = icon('close'); $('px').onclick = close;
  const toggle = () => { if (mode === 'sound') audio.paused ? (sound(), audio.play()) : audio.pause(); else if (mode) { paused = !paused; paused ? ctx.suspend() : ctx.resume(); } face(); }; $('pp').onclick = toggle;
  $('pos').oninput = () => { const p = $('pos').value / 1000; if (mode === 'sound') { if (audio.duration) audio.currentTime = p * audio.duration; } else if (mode) $('pt').textContent = `${Math.round(p * (list.length - 1)) + 1} of ${list.length}`; };
  $('pos').onchange = () => { if (mode === 'voice') { n = Math.round($('pos').value / 1000 * (list.length - 1)); if (paused) { paused = false; ctx.resume(); } say(); } $('pos').blur(); };
  const again = () => { if (mode === 'voice') { for (const m of made.values()) m.c.abort(); made.clear(); say(); } };
  $('ps').addEventListener('change', () => { audio.playbackRate = speed(); again(); }); $('pv').addEventListener('change', again);
  text.addEventListener('input', () => { if (!mode) return; shifted = true; if (mode === 'sound' && times) align(); });
  text.addEventListener('click', e => { // jump to the word that was clicked
    if (!mode || !getSelection().isCollapsed) return; const c = document.caretRangeFromPoint(e.clientX, e.clientY); if (!c || !text.contains(c.startContainer)) return; const r = document.createRange(); r.setStart(text, 0); r.setEnd(c.startContainer, c.startOffset); const p = r.toString().length; touched = 0;
    if (mode === 'sound') { if (!times) return; const w = words.find(w => w.to >= p); if (w) audio.currentTime = Math.max(0, w.t - .02); }
    else { const i = list.findIndex(q => q.to >= p); if (i >= 0) { n = i; if (paused) { paused = false; ctx.resume(); } say(); } }
  });
  return {record, read, close, toggle, get mode() { return mode; }, paint, rangeOf, debug: () => ({mode, cur, word: cur >= 0 ? plain().slice(words[cur]?.at, words[cur]?.to) : '', n, t: audio.currentTime})};
}
