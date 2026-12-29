import {THEMES, mix} from '../../web/theme.js';
import {icon} from '../../web/dial.js';

const $ = id => document.getElementById(id), make = (t, c, s) => { const e = document.createElement(t); if (c) e.className = c; if (s) e.textContent = s; return e; };
const Phone = window.Phone;
const COLORS = {...THEMES, plain: ['Black', '#000000', '#1c1c1c', '#ffffff', '#9ecbff', '#ffe27a'], paper: ['Paper', '#f6f1e6', '#e7dfcd', '#1c1a16', '#23568f', '#a2560b']};
const LETTERS = {literata: ['Literata', 'Literata,serif'], inter: ['Inter', 'Inter,sans-serif'], phone: ['The phone’s own', 'sans-serif']};
let set = {theme: 'pallas', size: 38, letters: 'literata', bold: false, auto: true, keep: true};
try { Object.assign(set, JSON.parse(Phone.get('settings') || '{}')); } catch {}
if (!COLORS[set.theme]) set.theme = 'pallas'; if (!LETTERS[set.letters]) set.letters = 'literata';

function put(k, v) { set[k] = v; Phone.set('settings', JSON.stringify(set)); apply(); }
function apply() {
  const [, night, panel, ink, ice, sun] = COLORS[set.theme], day = set.theme === 'paper', st = document.documentElement.style, low = atEnd();
  for (const [k, v] of Object.entries({night, panel, ink, ice, sun, soft: mix(ink, night, .3), 'on-ice': day ? '#ffffff' : '#0b131c', letters: LETTERS[set.letters][1], size: set.size + 'px', weight: set.bold ? 600 : 400})) st.setProperty('--' + k, v);
  st.colorScheme = day ? 'light' : 'dark'; Phone.color(night, day); $('s-size').value = set.size; if (low) toEnd();
}

// The words. A long stretch without a pause is divided after a sentence, so that it stays easy to read.
export function divide(t) {
  const out = []; let p = '';
  for (const s of t.match(/.*?[.?!]+(?=\s|$)|.+$/g) || []) { p += s; if (p.length > 110) { out.push(p.trim()); p = ''; } }
  if (p.trim()) out.push(p.trim()); return out;
}
const page = $('page'), words = $('words'); let lines = [], liveNow = [], id = '', state = 'stopped', follow = true;
const atEnd = () => page.scrollHeight - page.scrollTop - page.clientHeight < 60, toEnd = () => { follow = true; page.scrollTop = page.scrollHeight; $('newest').hidden = true; };
page.addEventListener('scroll', () => { follow = atEnd(); if (follow) $('newest').hidden = true; });
addEventListener('resize', () => { foot(); if (follow) toEnd(); });
const foot = () => document.documentElement.style.setProperty('--foot', document.querySelector('footer').offsetHeight + 'px');

function show(t) { // t is the line being said now
  const parts = divide(t), was = follow; $('hello').hidden = true;
  parts.forEach((s, i) => { let p = liveNow[i]; if (!p) { p = make('p', 'new'); words.append(p); liveNow.push(p); } if (p.textContent !== s) p.textContent = s; });
  liveNow.splice(parts.length).forEach(p => p.remove());
  words.querySelectorAll('.live').forEach(p => p.classList.remove('live')); liveNow.at(-1)?.classList.add('live');
  const fresh = [...words.children]; fresh.slice(-6, -3).forEach(p => p.classList.toggle('new', liveNow.includes(p)));
  if (was) toEnd(); else $('newest').hidden = false;
}
window.live = t => show(t);
window.line = t => {
  if (state === 'checking') { checked = true; show(t); return; }
  show(t); liveNow.forEach(p => p.classList.remove('live')); liveNow = []; lines.push(...divide(t));
  while (words.children.length > 600) words.firstChild.remove();
  if (set.keep) { if (!id) id = String(Date.now()); if (!Phone.keep(id, lines.join('\n'))) notice('The phone has no room to keep these words.'); }
};
window.loud = v => { document.querySelector('.loud').setAttribute('stroke-dasharray', state === 'listening' ? `${(v * 100).toFixed(0)} 100` : '0 100'); };
window.state = s => {
  state = s; const on = s === 'listening' || s === 'waking' || s === 'checking'; $('listen').setAttribute('aria-pressed', on); $('listen').setAttribute('aria-label', on ? 'Stop listening' : 'Listen'); document.querySelector('.pic').innerHTML = icon(on ? 'pause' : 'mic', 40);
  if (s === 'waking') hinted = ''; $('say').textContent = s === 'listening' ? 'Listening' : s === 'waking' ? 'Waking up' : s === 'checking' ? 'Hearing a recorded voice' : 'Tap to listen'; if (!on) { loud(0); if (Phone.get('greeted') && !words.children.length) $('hello').hidden = false; }
  if (s === 'refused') notice('Pallas needs the microphone to hear what people say. Tap Pallas to be asked again.'); else if (s === 'blocked') notice('The microphone is switched off for Pallas. Open its settings, then Permissions, Microphone, and choose Allow only while using the app.', true); else if (s === 'checked') notice(checked ? 'The speech engine works: it wrote down the recorded voice. Tap Pallas to listen with the microphone.' : 'The speech engine ran, but wrote nothing down. Please copy the details in Settings and send them to Claude.'); else notice(on || s === 'stopped' ? '' : s + ' The details in Settings can be copied for Claude.');
  if (s === 'checking') { checked = false; fresh(); }
};
let checked = false, hinted = '';
window.hint = h => { if (h === hinted || state !== 'listening') return; hinted = h; notice(h === 'silence' ? 'The phone gives Pallas only silence. Another app may be using the microphone, or Microphone access is off in the quick settings.' : h === 'slow' ? 'This device is falling behind, so the words come late.' : ''); };
function notice(t, open) { const n = $('notice'); n.hidden = !t; n.firstElementChild.textContent = t; n.lastElementChild.hidden = !open; }
$('notice').lastElementChild.onclick = () => Phone.permission();
$('listen').onclick = () => { const on = $('listen').getAttribute('aria-pressed') !== 'true'; Phone.set('greeted', '1'); if (state === 'checked') fresh(); if (on && lines.length && Date.now() - ended > 30 * 60e3) fresh(); if (!on) ended = Date.now(); Phone.listen(on); };
let ended = Date.now(); function fresh() { id = ''; lines = []; liveNow = []; words.replaceChildren(); }
$('newest').onclick = toEnd;

// Letter size: the two buttons, two fingers, or the slider.
const size = v => put('size', Math.max(18, Math.min(110, Math.round(v))));
$('smaller').onclick = () => size(set.size / 1.15); $('bigger').onclick = () => size(set.size * 1.15);
let pinch = 0, from = 0; const wide = e => Math.hypot(e.touches[0].clientX - e.touches[1].clientX, e.touches[0].clientY - e.touches[1].clientY);
page.addEventListener('touchstart', e => { if (e.touches.length === 2) { pinch = wide(e); from = set.size; } }, {passive: true});
page.addEventListener('touchmove', e => { if (pinch && e.touches.length === 2) { e.preventDefault(); const v = from * wide(e) / pinch; if (Math.abs(v - set.size) > 1) size(v); } }, {passive: false});
page.addEventListener('touchend', () => { pinch = 0; });

// The other screens.
const shut = s => { s.hidden = true; }; document.querySelectorAll('.shut').forEach(b => { const s = b.closest('.sheet'); b.innerHTML = s.id === 'talk' ? '<span style="rotate:90deg">' + icon('down', 26) + '</span>' : icon('close', 24); b.onclick = () => shut(s); });
window.back = () => { const s = [$('talk'), $('looks'), $('talks')].find(s => !s.hidden); if (s) shut(s); return !!s; };
$('to-talks').innerHTML = icon('notes', 26); $('to-looks').innerHTML = icon('settings', 26);
const when = i => new Date(+i).toLocaleString([], {weekday: 'short', month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit'});
function listTalks() {
  const all = Phone.talks().split(',').filter(Boolean); $('list').replaceChildren(...all.map(i => { const b = make('button', 'was'); b.append(make('b', '', when(i)), make('span', '', Phone.talk(i))); b.onclick = () => openTalk(i); return b; }));
  if (!all.length) $('list').append(make('p', 'small', 'What Pallas writes down is kept here, so that you can read it again.'));
}
$('to-talks').onclick = () => { listTalks(); $('talks').hidden = false; }; $('to-looks').onclick = () => { looks(); $('looks').hidden = false; };
function openTalk(i) {
  const t = Phone.talk(i), f = $('t-forget'); $('talk').querySelector('h2').textContent = when(i); $('said').replaceChildren(...t.split('\n').map(s => make('p', '', s))); $('said').scrollTop = 0; $('talk').hidden = false;
  $('t-share').onclick = () => Phone.share(t); $('t-copy').onclick = () => { Phone.copy(t); $('t-copy').textContent = 'Copied'; setTimeout(() => { $('t-copy').textContent = 'Copy'; }, 1500); };
  f.className = ''; f.textContent = 'Delete'; f.onclick = () => { if (!f.className) { f.className = 'sure'; f.textContent = 'Really delete'; return; } Phone.forget(i); if (i === id) fresh(); shut($('talk')); listTalks(); };
}
function looks() {
  $('skies').replaceChildren(...Object.entries(COLORS).map(([k, [name, night, panel, ink, ice]]) => { const b = make('button', 'sky'), i = make('i'); b.style.background = `linear-gradient(${night},${panel})`; b.style.color = ink; i.style.background = `radial-gradient(circle at 32% 30%,${mix(ice, '#ffffff', .35)},${ice} 45%,${mix(ice, '#000000', .7)})`; b.append(i, make('span', '', name)); b.setAttribute('aria-pressed', set.theme === k); b.onclick = () => { put('theme', k); looks(); }; return b; }));
}
for (const [k, [n]] of Object.entries(LETTERS)) $('s-letters').append(new Option(n, k));
$('s-letters').value = set.letters; $('s-letters').onchange = e => put('letters', e.target.value); $('s-size').oninput = e => size(+e.target.value);
for (const k of ['bold', 'auto', 'keep']) { $('s-' + k).checked = set[k]; $('s-' + k).onchange = e => put(k, e.target.checked); }
$('to-licenses').onclick = () => { const l = $('licenses'); if (!l.textContent) l.textContent = Phone.licenses(); l.hidden = !l.hidden; }; $('version').textContent = Phone.version();
$('to-check').onclick = () => { shut($('looks')); Phone.set('greeted', '1'); Phone.check(); };
$('to-details').onclick = () => { Phone.copy(Phone.details()); $('to-details').textContent = 'Copied'; setTimeout(() => { $('to-details').textContent = 'Copy the details'; }, 1500); };

apply(); window.state('stopped'); foot();
// The first time, the greeting explains itself; after that Pallas can listen at once.
if (set.auto && Phone.get('greeted')) Phone.listen(true);
