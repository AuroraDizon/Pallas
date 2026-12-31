import {belt} from './belt.js';
import {stone} from './stone.js';
import {dial, bars, icon, clock} from './dial.js';
import {player} from './player.js';
import {look, mix} from './theme.js';

const VERSION = '0.4.0', $ = id => document.getElementById(id), text = $('text'), body = document.body;
const make = (tag, cls, s) => { const e = document.createElement(tag); if (cls) e.className = cls; if (s !== undefined) e.textContent = s; return e; };
const keep = (k, v) => { try { if (v === undefined) return localStorage.getItem('pallas.' + k); localStorage.setItem('pallas.' + k, v); } catch { return null; } };
const send = (path, method = 'POST', data) => fetch(path, {method, body: data === undefined ? undefined : data instanceof Blob || data instanceof ArrayBuffer ? data : JSON.stringify(data)});

let phase = '', notes = [], note, words = [], busy = '' /* '', 'talk', 'ending', 'file', 'say' */, begun = 0, total = 0, sub = '', queue = [], tail = null, spans = new Map(), saving, page = 'write';

const sky = belt($('belt')), pallas = stone($('stone'), [$('rock'), $('lit')]);
const ring = dial($('dial'), k => ({new: () => fresh(true), talk: toggle, open: () => idle() && $('file').click()})[k]());
const light = bars($('bars'));

// ---- little messages
let hush; function toast(s, label, fn, long) { const t = $('toast'); t.replaceChildren(make('span', '', s)); if (label) { const b = make('button', '', label); b.onclick = () => { t.classList.remove('on'); fn(); }; t.append(b); } t.classList.add('on'); clearTimeout(hush); hush = setTimeout(() => t.classList.remove('on'), long ? 15000 : label ? 8000 : 4000); }
function idle() { if (!busy) return true; toast(busy === 'file' ? 'Pallas is still writing down a recording.' : 'Stop the recording first.'); return false; }

// ---- notes
const newID = () => Array.from(crypto.getRandomValues(new Uint8Array(12)), b => b.toString(16).padStart(2, '0')).join('');
const plain = () => text.textContent.replace(/\u00a0/g, ' ');
const blank = n => !n.text.trim() && !n.title.trim();
const nameOf = n => n.title.trim() || n.text.replace(/^Speaker \d+: /, '').trim().split(/\s+/).slice(0, 7).join(' ').slice(0, 60) || 'New note';
const day = ms => { const d = new Date(ms), t = new Date(); return d.toDateString() === t.toDateString() ? d.toLocaleTimeString([], {hour: 'numeric', minute: '2-digit'}) : d.toLocaleDateString([], {month: 'short', day: 'numeric', year: d.getFullYear() === t.getFullYear() ? undefined : 'numeric'}); };

function show(n) {
  flush(); play.close(); shutFind(); note = n; spans.clear(); tail = null; text.textContent = n.text; $('title').value = n.title; keep('open', n.id); $('scroll').scrollTop = 0; face(); changed(false);
}
function fresh(focus) { if (!idle()) return; go('write'); if (!note || !blank(note)) show({id: newID(), title: '', text: '', created: Date.now(), changed: Date.now(), names: {}}); if (focus) text.focus(); }
function changed(save = true) {
  const s = plain(); text.classList.toggle('blank', !s); const n = (s.match(/\S+/g) || []).length;
  $('count').textContent = n ? n.toLocaleString() + (n === 1 ? ' word' : ' words') : ''; $('copy').disabled = $('save').disabled = $('read').disabled = !s.trim(); $('play').hidden = !note?.sound; if (!$('finder').hidden) seek(false); paintNames(s);
  if (!save || !note) return;
  note.text = s; note.title = $('title').value; note.changed = Date.now(); clearTimeout(saving); saving = setTimeout(flush, 700); ring.text(nameOf(note), sub);
}
async function flush() {
  clearTimeout(saving); if (!saving || !note) return; saving = null; const n = note; if (!notes.includes(n)) { if (blank(n)) return; notes.unshift(n); }
  try { const r = await send('/_notes', 'PUT', n); if (!r.ok) throw 0; } catch { toast('This note couldn’t be saved. Copy the text to be safe.', 'Copy', copy, true); }
}
text.addEventListener('input', () => changed()); $('title').addEventListener('input', () => changed()); $('title').addEventListener('keydown', e => { if (e.key === 'Enter') text.focus(); });
$('scroll').addEventListener('mousedown', e => { if (e.target === $('scroll')) { e.preventDefault(); text.focus(); getSelection().selectAllChildren(text); getSelection().collapseToEnd(); } });
addEventListener('pagehide', () => { if (saving && note && !blank(note)) navigator.sendBeacon ? fetch('/_notes', {method: 'PUT', body: JSON.stringify(note), keepalive: note.text.length < 60000}) : 0; });
async function copy() { try { await navigator.clipboard.writeText(plain().trim()); toast('Copied.'); } catch { toast('Windows didn’t allow copying. Select the text and press Ctrl C.'); } }
$('copy').onclick = copy;
const kinds = $('kinds'); $('save').onclick = () => { kinds.hidden = !kinds.hidden; for (const k of ['sound', 'nosound']) kinds.querySelector(`[data-k=${k}]`).hidden = !note?.sound || !!busy; if (!kinds.hidden) kinds.firstChild.focus(); }; const shut = back => { if (!kinds.hidden) { kinds.hidden = true; if (back) $('save').focus(); } };
document.addEventListener('mousedown', e => { if (!kinds.contains(e.target) && e.target !== $('save')) shut(); }); kinds.onkeydown = e => { const l = [...kinds.children].filter(x => !x.hidden), i = l.indexOf(document.activeElement); if (e.key === 'Escape') shut(true); if (e.key === 'ArrowDown' || e.key === 'ArrowUp') { e.preventDefault(); l[(i + (e.key === 'ArrowDown' ? 1 : l.length - 1)) % l.length].focus(); } };
const forFile = n => ({title: nameOf(n), text: n.text.trim(), who: [...Array.from(speakers(n.text), k => 'Speaker ' + k), ...Object.values(n.names || {}).filter(Boolean)]});
kinds.onclick = async e => { const kind = e.target.dataset.k; if (!kind) return; shut(true); flush(); if (kind === 'sound') return saveSound(); if (kind === 'nosound') return dropSound(); const r = await send('/_export', 'POST', {...asKind(kind), notes: [{...forFile(note), text: plain().trim()}]}); if (r.ok) toast(`Saved in Documents › Pallas as “${(await r.json()).name}”.`, 'Show it', () => send('/_show')); else toast('It couldn’t be saved: ' + await r.text()); };

// a recording: a copy in Documents, or gone
async function saveSound() { const r = await send('/_savesound?' + new URLSearchParams({note: note.id, title: nameOf(note)})); if (r.ok) toast(`Saved in Documents › Pallas as “${(await r.json()).name}”.`, 'Show it', () => send('/_show')); else toast('It couldn’t be saved: ' + await r.text()); }
const box = (title, words, l) => { const d = make('dialog', 'box'), r = make('div', 'r'); d.append(make('h2', '', title), ...[].concat(words).map(w => typeof w === 'string' ? make('p', '', w) : w), r); for (const [t, f, main] of l) { const b = make('button', 'btn' + (main ? ' main' : ''), t); b.onclick = () => { d.close(); f?.(); }; r.append(b); } d.onclose = () => d.remove(); body.append(d); d.showModal(); return d; };
function dropSound() { const n = note; box('Delete the recording?', 'The text stays. The sound can’t be brought back.', [['Keep it'], ['Delete it', async () => { play.close(); const r = await send('/_sound/' + n.id, 'DELETE'); if (!r.ok) return toast('It couldn’t be deleted.'); n.sound = false; if (n === note) { changed(); face(); } toast('The recording is gone.'); }, true]]); }
$('bug').onclick = () => { const t = make('input'), w = make('textarea'), a = make('label', '', 'In a few words'), b = make('label', '', 'What happened'); t.type = 'text'; t.maxLength = 100; w.rows = 5; a.append(t); b.append(w); box('Report a bug', [a, b, make('p', '', 'This opens GitHub in your browser with it filled in. Nothing is sent until you press Create there, and you need a free GitHub account. Reports are public, so leave out names and what you dictated.')], [['Cancel'], ['Open on GitHub', () => (t.value.trim() || w.value.trim()) && send('/_bug?' + new URLSearchParams({title: t.value.trim(), body: w.value.trim().slice(0, 3000) + `\n\nPallas ${VERSION} for Windows`})), true]]); t.focus(); };

// ---- searching
const fold = s => { let o = ''; for (const c of s) { const k = c.normalize('NFD')[0].toLowerCase(); o += k.length === c.length ? k : c; } return o.replace(/[\u2018\u2019]/g, "'").replace(/[\u201c\u201d]/g, '"'); };
const terms = q => fold(q).trim().split(/\s+/).filter(Boolean);
const spots = (s, t) => { const l = []; for (let i = s.indexOf(t); i >= 0 && t; i = s.indexOf(t, i + t.length)) l.push(i); return l; };
function marked(cls, s, l) { const e = make('span', cls), f = fold(s), hits = l.flatMap(t => spots(f, t).map(i => [i, i + t.length])).sort((a, b) => a[0] - b[0]); let p = 0; for (const [a, b] of hits) if (a >= p) { e.append(s.slice(p, a), make('mark', '', s.slice(a, b))); p = b; } e.append(s.slice(p)); return e; }
function find(n, q) { // the whole phrase counts most, then all of its words
  const t = terms(q), body = fold(n.text), title = fold(nameOf(n)), whole = fold(q).trim().replace(/\s+/g, ' '); if (!t.every(w => body.includes(w) || title.includes(w))) return null;
  const phrase = spots(body, whole), l = phrase.length ? [whole] : t, first = phrase.length ? phrase[0] : Math.min(...t.map(w => { const i = body.indexOf(w); return i < 0 ? 1e9 : i; }));
  return {n, l, first: first < 1e9 ? first : -1, many: phrase.length || Math.max(...t.map(w => spots(body, w).length)), score: (title.includes(whole) ? 4 : 0) + (phrase.length ? 2 : 0)};
}
const picked = new Set(); let shown = [];
function pickBar() { for (const n of picked) if (!notes.includes(n)) picked.delete(n); const here = shown.filter(n => picked.has(n)).length, k = picked.size, full = shown.length && here === shown.length; $('pick').hidden = !notes.length; $('all').checked = !!full; $('all').indeterminate = !!here && !full; $('all').disabled = !shown.length; $('alln').textContent = k ? `${k} selected` : $('find').value.trim() ? 'Select all found' : 'Select all'; $('exmany').disabled = $('exone').disabled = !k; }
$('all').onchange = () => { const full = shown.every(n => picked.has(n)); for (const n of shown) full ? picked.delete(n) : picked.add(n); listNotes(); };
const asKind = k => ({kind: k.replace('dark', ''), dark: k === 'pdfdark'});
async function exportThem(one) { flush(); const l = notes.filter(n => picked.has(n)).sort((a, b) => a.created - b.created), r = await send('/_export', 'POST', {one, ...asKind($('kind').value), notes: l.map(forFile)}); if (!r.ok) return toast('It couldn’t be exported: ' + await r.text()); toast(`${l.length === 1 ? 'One note is' : l.length + ' notes are'} in Documents › Pallas › “${(await r.json()).name}”.`, 'Show it', () => send('/_show')); picked.clear(); listNotes(); }
$('kind').value = keep('kind') || 'docx'; $('kind').onchange = () => keep('kind', $('kind').value);
$('exmany').onclick = () => exportThem(false); $('exone').onclick = () => exportThem(true);
function listNotes() {
  const q = $('find').value.trim(), box = $('list'); box.replaceChildren();
  const l = q ? notes.map(n => find(n, q)).filter(Boolean).sort((a, b) => b.score - a.score || b.n.changed - a.n.changed) : [...notes].sort((a, b) => b.changed - a.changed).map(n => ({n}));
  shown = l.map(x => x.n); pickBar();
  if (!l.length) box.append(make('p', 'empty', q ? 'No note has that in it.' : 'Nothing yet. What you dictate is kept here.'));
  for (const {n, l: t, first, many} of l) {
    const row = make('div', 'note' + (n === note ? ' on' : '')), o = make('button', 'open'), x = make('button', 'icon'), b = make('b');
    if (q) b.append(marked('', nameOf(n), t)); else b.textContent = nameOf(n); o.append(b, make('span', '', day(n.changed) + (n.secs ? ' · ' + clock(n.secs) + (n.sound ? ' recording' : ' dictated') : '') + (q ? many > 1 ? ` · found ${many} times` : '' : ' · ' + n.text.replace(/\s+/g, ' ').slice(0, 120))));
    if (q && first >= 0) { const a = first > 60 ? n.text.indexOf(' ', first - 60) + 1 : 0; o.append(marked('hit', (a ? '… ' : '') + (n.text.length > first + 150 ? n.text.slice(a, first + 150).replace(/\s+\S*$/, '') : n.text.slice(a)).replace(/\s+/g, ' ') + (n.text.length > first + 150 ? ' …' : ''), t)); }
    o.onclick = () => { if (n !== note) { if (!idle()) return; show(n); } go('write'); if (q && first >= 0) openFind(t.length === 1 ? n.text.slice(first, first + t[0].length) : n.text.slice(first).match(/\S+/)?.[0].replace(/[^\p{L}\p{N}]+$/u, '') || q); };
    x.innerHTML = icon('bin', 18); x.setAttribute('aria-label', 'Delete ' + nameOf(n)); x.title = 'Delete';
    x.onclick = async () => { if (n === note && !idle()) return; const r = await send('/_notes/' + n.id, 'DELETE'); if (!r.ok) return toast('It couldn’t be deleted.'); notes = notes.filter(k => k !== n); if (n === note) { saving = null; note = null; const p = page; fresh(); go(p); } listNotes(); toast('Deleted.', 'Undo', async () => { notes.push(n); await send('/_notes', 'PUT', n); listNotes(); }); };
    const c = make('input', 'tick'); c.type = 'checkbox'; c.checked = picked.has(n); c.setAttribute('aria-label', 'Select ' + nameOf(n)); c.onchange = () => { c.checked ? picked.add(n) : picked.delete(n); pickBar(); };
    row.append(c, o, x); box.append(row);
  }
}
$('find').oninput = listNotes;
let hits = [], hit = 0;
function seek(move) { const q = fold($('fq').value); hits = q ? spots(fold(plain()), q) : []; hit = Math.min(hit, Math.max(0, hits.length - 1)); $('fn').textContent = !q ? '' : hits.length ? `${hit + 1} of ${hits.length}` : 'Not found'; if (!window.Highlight) return; CSS.highlights.set('find', new Highlight(...hits.slice(0, 2000).map(i => play.rangeOf(i, i + q.length)).filter(Boolean))); const r = hits.length ? play.paint('here', hits[hit], hits[hit] + q.length) : play.paint('here', -1); if (r && move) { const s = $('scroll'), a = r.getBoundingClientRect(), b = s.getBoundingClientRect(); if (a.top < b.top + 20 || a.bottom > b.bottom - 30) s.scrollTop += a.top - b.top - b.height * .35; } }
function openFind(q) { go('write'); $('finder').hidden = false; const sel = getSelection().toString().trim(); if (q !== undefined) $('fq').value = q; else if (sel && sel.length < 60 && !sel.includes('\n')) $('fq').value = sel; hit = 0; seek(true); $('fq').focus(); $('fq').select(); }
function shutFind() { if ($('finder').hidden) return; $('finder').hidden = true; CSS.highlights?.delete('find'); CSS.highlights?.delete('here'); }
const step = d => { if (hits.length) { hit = (hit + d + hits.length) % hits.length; seek(true); } };
$('fup').innerHTML = icon('up'); $('fdown').innerHTML = icon('down'); $('fx').innerHTML = icon('close'); $('fup').onclick = () => step(-1); $('fx').onclick = shutFind; $('look').onclick = () => $('finder').hidden ? openFind() : shutFind(); $('finder').onsubmit = e => { e.preventDefault(); step(1); };
$('fq').oninput = () => { hit = 0; seek(true); }; $('fq').onkeydown = e => { if (e.key === 'Escape') { shutFind(); text.focus(); } if (e.key === 'Enter' && e.shiftKey) { e.preventDefault(); step(-1); } };

// ---- playing and reading aloud
let voiceList = [], sayState = '';
const labelsOf = () => { const names = note?.names || {}, l = [...speakers(plain())].map(n => 'Speaker ' + n + ':'); for (const n in names) if (names[n]) l.push(names[n] + ':'); return l; };
const play = player({$, text, plain, labels: labelsOf, bars: light, ring, toast, state: s => { if (busy) return; sub = s; face(); }, voices: () => ({ready: sayState === 'ready', name: id => voiceList.find(v => v.id === id)?.name || ''})});
window.pallas = play; // for test/t.js
$('play').onclick = () => { if (!busy) play.record(note.id); };
$('read').onmousedown = e => e.preventDefault(); // keep what is selected
$('read').onclick = () => {
  if (busy) return; if (play.mode === 'voice') return play.close(); if (sayState !== 'ready') { go('settings'); $('voicenote').scrollIntoView({block: 'center'}); return; }
  const s = getSelection(); let a = 0, b; if (s.rangeCount && text.contains(s.anchorNode) && !s.isCollapsed) { const r = s.getRangeAt(0), q = document.createRange(); q.setStart(text, 0); q.setEnd(r.startContainer, r.startOffset); a = q.toString().length; b = a + r.toString().length; } play.read(a, b);
};
$('ps').value = keep('speed') || '1'; $('ps').addEventListener('change', () => keep('speed', $('ps').value));
function pickVoice(id) { $('pv').value = id; keep('voice', id); for (const r of document.querySelectorAll('#voices input')) r.checked = r.value === id; } $('pv').addEventListener('change', () => pickVoice($('pv').value));
let trial; async function tryVoice(v) { trial?.pause(); play.close(); const a = trial = new Audio('/_read?' + new URLSearchParams({voice: v.id, speed: $('ps').value, text: `Hello, I'm ${v.name}. The asteroid turns slowly, and the sun is just coming up over the rim.`})); try { await a.play(); } catch { if (trial === a) toast('The voice couldn’t be started.'); } }
function voicePage(s) {
  const box = $('voices'), p = $('voicenote'), mb = n => Math.round(n / 1e6); if (box.dataset.p !== s.say + (s.sayErr || '')) {
    box.dataset.p = s.say + (s.sayErr || ''); box.replaceChildren();
    if (s.say === 'need') { p.textContent = `Pallas can read to you in natural voices. They’re a download of ${mb(s.sayTotal)} MB from Hugging Face, once, and then work without the internet.` + (s.sayErr ? ' ' + s.sayErr : ''); const b = make('button', 'btn main', s.sayErr ? 'Try again' : 'Get the voices'); b.style.marginTop = '12px'; b.onclick = () => send('/_voices'); box.append(b); }
    if (s.say === 'ready') { p.textContent = 'Choose who reads to you. To hear only a part of a note, select it first.'; for (const v of voiceList) { const d = make('div', 'voice'), l = make('label'), r = make('input'), b = make('button', 'btn', 'Listen'); r.type = 'radio'; r.name = 'voice'; r.value = v.id; r.checked = $('pv').value === v.id; r.onchange = () => pickVoice(v.id); l.append(r, make('b', '', v.name), make('span', '', v.about)); b.setAttribute('aria-label', 'Listen to ' + v.name); b.onclick = () => tryVoice(v); d.append(l, b); box.append(d); } if (sayState && sayState !== 'ready') toast('The voices are here. “Read aloud” is ready.'); }
  }
  if (s.say === 'getting') p.textContent = `Getting the voices: ${mb(s.sayHave)} of ${mb(s.sayTotal)} MB. You can go on using Pallas.`; sayState = s.say;
}

// ---- pages
const TABS = [['write', 'Writing', 'write'], ['notes', 'Notes', 'notes'], ['words', 'My words', 'words'], ['settings', 'Settings', 'settings']];
for (const [id, name, pic] of TABS) { const b = make('button'); b.id = 't-' + id; b.innerHTML = icon(pic, 22); b.append(name); b.onclick = () => go(id); $('tabs').append(b); }
function go(p) { page = p; for (const [id] of TABS) { $(id).hidden = id !== p; $('t-' + id).classList.toggle('on', id === p); if (id === p) $('t-' + id).setAttribute('aria-current', 'page'); else $('t-' + id).removeAttribute('aria-current'); } hideTeach(); if (p === 'notes') { flush(); listNotes(); } if (p === 'words') listWords(); if (p === 'settings') micList(); }

// ---- the dial
function face() {
  const on = busy === 'talk'; body.classList.toggle('listening', on || busy === 'say'); pallas?.listening(on || busy === 'say'); ring.talk(on);
  if (!busy && !play.mode) { sub = phase === 'ready' ? 'Ready when you are' : phase === 'waking' ? 'Waking up…' : phase === 'getting' ? 'Getting its hearing' : ''; ring.run(0); ring.time(note?.secs ? clock(note.secs) : '', ''); }
  if (note) ring.text(phase === 'need' || phase === 'getting' ? 'Pallas' : nameOf(note), sub);
  const no = phase !== 'ready'; ring.off('talk', no || busy === 'ending' || busy === 'file' || busy === 'say'); ring.off('open', no || !!busy); ring.off('new', !!busy); $('play').disabled = !!busy; $('read').disabled = !!busy || !note?.text.trim();
  $('who').disabled = $('many').disabled = !!busy; $('many').hidden = !$('who').checked; $('rec').disabled = !!busy; text.contentEditable = busy === 'file' ? 'false' : 'plaintext-only';
  text.dataset.hint = no ? '' : busy === 'talk' ? 'Listening…' : busy === 'file' ? '' : 'Press the microphone and start talking, or drop a recording anywhere in this window.';
}
setInterval(() => { if (busy === 'talk') ring.time(clock((note.before || 0) + (Date.now() - begun) / 1000), ''); }, 250);

const people = () => $('who').checked ? $('many').value : '';
const speakers = s => new Set(Array.from(s.matchAll(/(?:^|\n)Speaker (\d+): /g), m => +m[1]));
const named = s => s.replace(/(^|\n)Speaker (\d+): /g, (m, a, n) => note.names?.[n] ? `${a}${note.names[n]}: ` : m);

async function toggle() {
  if (busy === 'talk') { busy = 'ending'; sub = 'Listening once more…'; light(null); face(); send('/_hush'); return; }
  if (busy || phase !== 'ready') return; play.close(); go('write');
  const sel = getSelection(), inside = sel.rangeCount && text.contains(sel.getRangeAt(0).startContainer), r = inside ? sel.getRangeAt(0).cloneRange() : null;
  const known = Math.max(0, ...speakers(note.text), ...Object.keys(note.names || {}).map(Number));
  busy = 'talk'; begun = Date.now(); note.before = note.secs || 0; sub = $('rec').checked ? 'Listening and recording' : 'Listening'; body.classList.toggle('recording', $('rec').checked); face();
  // the words go where the cursor is
  tail = make('span'); if (r) { r.collapse(false); r.insertNode(tail); } else text.append(tail);
  const a = await send('/_talk?' + new URLSearchParams({mic: keep('mic') || '', people: people(), note: note.id, known, rec: $('rec').checked ? '1' : ''}));
  if (!a.ok) { const why = (await a.text()).trim(); busy = ''; tail.remove(); tail = null; text.normalize(); face(); return micTrouble(why); }
}
function micTrouble(why) { why === 'blocked' ? toast('Windows doesn’t let Pallas use the microphone.', 'Open that setting', () => send('/_privacy'), true) : why === 'none' ? toast('No microphone was found. Plug one in and try again.') : toast('The microphone couldn’t be opened. Another program may be using it, or choose a different one.', 'Settings', () => go('settings'), true); }

const before = node => { const r = document.createRange(); r.setStart(text, 0); r.setEndBefore(node); return r.toString(); };
function spaced(node, s) { if (!s) return s; const b = before(node); if (!b.trim()) return s.replace(/^\n+/, ''); if (/\s$/.test(b)) return s.replace(/^\n+/, m => b.endsWith('\n\n') ? '' : b.endsWith('\n') ? m.slice(1) : m); return /^\n/.test(s) ? s : ' ' + s; }
const near = () => { const s = $('scroll'); return s.scrollHeight - s.scrollTop - s.clientHeight < 160; };
const follow = yes => { if (yes) $('scroll').scrollTop = 1e9; };

function hear(e) { // a passage as it stands now
  const low = near(); let s = spans.get(e.id);
  if (!s || !s.isConnected) { s = make('span', 'live'); s.contentEditable = 'false'; s.append(make('span'), make('span', 'loose')); if (tail?.isConnected) tail.after(s); else text.append(s); if (tail && !tail.textContent && tail.isConnected && tail.nodeType === 1 && !tail.classList.contains('live')) tail.remove(); tail = s; spans.set(e.id, s); }
  const firm = named(e.firm || ''), loose = e.loose || ''; s.firstChild.textContent = spaced(s, firm); s.lastChild.textContent = !loose ? '' : firm ? (/\s$/.test(firm) ? '' : ' ') + loose : spaced(s, loose); follow(low); changed();
}
function settle(e) { // the passage is finished
  const low = near(); let s = spans.get(e.id); if (!s || !s.isConnected) { hear({id: e.id, firm: e.text || ''}); s = spans.get(e.id); }
  let t = spaced(s, named(e.text || '')); const next = s.nextSibling; if (t && next?.nodeType === 3 && /^[\p{L}\p{N}]/u.test(next.data)) t += ' ';
  const n = document.createTextNode(t); s.replaceWith(n); if (tail === s) tail = n; spans.delete(e.id); follow(low); changed();
}

// ---- recordings
$('file').onchange = () => { take([...$('file').files]); $('file').value = ''; };
function take(files) { if (phase !== 'ready') return toast('Pallas isn’t ready to listen yet.'); if (busy && busy !== 'file') return idle(); queue.push(...files); if (busy !== 'file') nextFile(); else toast(`Waiting in line: ${queue.length}.`); }
async function nextFile() {
  const f = queue.shift(); if (!f) return; go('write'); busy = ''; fresh(); note.from = f.name; note.title = f.name.replace(/\.[^.]+$/, ''); $('title').value = note.title; changed();
  busy = 'file'; total = 0; sub = 'Opening the recording'; face(); toast('Writing it down.', 'Stop', () => { queue = []; send('/_file', 'DELETE'); }, true);
  const at = raw => '/_file?' + new URLSearchParams({people: people(), raw, note: note.id});
  try {
    let r = await fetch(at(''), {method: 'POST', body: f, headers: {'X-Name': encodeURIComponent(f.name)}});
    if (r.status === 415) { // a kind of file only the browser can read, such as m4a
      let a; try { a = await new OfflineAudioContext(1, 1, 16000).decodeAudioData(await f.arrayBuffer()); } catch { throw Error('Pallas can’t read this kind of file. MP3, WAV, FLAC and M4A work.'); }
      const out = new Int16Array(a.length), ch = Array.from({length: a.numberOfChannels}, (_, i) => a.getChannelData(i)); for (let i = 0; i < out.length; i++) { let v = 0; for (const c of ch) v += c[i]; out[i] = Math.max(-1, Math.min(1, v / ch.length)) * 32767; }
      r = await fetch(at('1'), {method: 'POST', body: out.buffer});
    }
    if (!r.ok) throw Error('The recording couldn’t be opened: ' + await r.text());
  } catch (e) { busy = ''; face(); toast(e.message, null, null, true); nextFile(); }
}

// ---- who is talking
function paintNames(s) {
  const box = $('people'), all = [...speakers(s)]; const names = note?.names || {}; for (const n in names) if (names[n] && ('\n' + s).includes('\n' + names[n] + ': ') && !all.includes(+n)) all.push(+n);
  all.sort((a, b) => a - b); const key = note?.id + all.join(); if (box.dataset.key !== key) {
    box.dataset.key = key; box.hidden = !all.length; box.replaceChildren(...all.map(n => { const i = make('input'); i.type = 'text'; i.maxLength = 40; i.spellcheck = false; i.value = names[n] || 'Speaker ' + n; i.setAttribute('aria-label', 'Name of speaker ' + n); i.title = 'Type a name to use it everywhere in this note'; i.onchange = () => rename(n, i); i.onkeydown = e => { if (e.key === 'Enter') i.blur(); }; i.onfocus = () => i.select(); return i; }));
  }
  if (!window.Highlight) return; const h = new Highlight(), labels = all.map(n => (names[n] || 'Speaker ' + n) + ':'); const walk = document.createTreeWalker(text, 4); let t, line = true;
  while ((t = walk.nextNode())) { const re = /(^|\n)/g; let m; while ((m = re.exec(t.data))) { const p = m.index + m[0].length; if (m[0] || line) { const l = labels.find(l => t.data.startsWith(l, p)); if (l) h.add(new StaticRange({startContainer: t, startOffset: p, endContainer: t, endOffset: p + l.length})); } if (!m[0]) re.lastIndex++; } if (t.data) line = t.data.endsWith('\n'); }
  CSS.highlights.set('who', h);
}
function swap(from, to, whole) { let n = 0; const walk = document.createTreeWalker(text, 4), l = []; while (walk.nextNode()) if (!walk.currentNode.parentElement.closest('.live')) l.push(walk.currentNode); for (const t of l) { const s = t.data.replace(from, (...a) => { n++; return whole ? to(...a) : to; }); if (s !== t.data) t.data = s; } return n; }
const esc = s => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
function rename(n, i) { const old = note.names?.[n] || 'Speaker ' + n, now = i.value.replace(/[:\n]/g, ' ').trim() || 'Speaker ' + n; i.value = now; if (now === old) return; swap(new RegExp(`(^|\\n)${esc(old)}: `, 'g'), (m, a) => `${a}${now}: `, true); (note.names ||= {})[n] = now === 'Speaker ' + n ? '' : now; changed(); }
$('who').checked = keep('who') === '1'; $('many').value = keep('many') || '0'; $('who').onchange = () => { keep('who', $('who').checked ? '1' : '0'); face(); }; $('many').onchange = () => keep('many', $('many').value); $('rec').checked = keep('rec') === '1'; $('rec').onchange = () => { keep('rec', $('rec').checked ? '1' : '0'); if ($('rec').checked) toast('What you dictate from now on is also kept as sound, on this PC.'); };

// ---- my words
async function putWords() { const r = await send('/_words', 'PUT', words); if (!r.ok) { toast('Your words couldn’t be saved.'); return false; } words = await (await fetch('/_words')).json(); if (page === 'words') listWords(); return true; }
function learn(word, heard) { let w = words.find(w => w.word.toLowerCase() === word.toLowerCase()); if (!w) words.unshift(w = {word, heard: []}); w.word = word; if (heard) w.heard.push(heard); return putWords(); }
$('addword').onsubmit = e => { e.preventDefault(); const v = $('neww').value.trim(); if (!v) return; $('neww').value = ''; learn(v); };
function listWords() {
  const box = $('wlist'); box.replaceChildren(); if (!words.length) box.append(make('p', 'empty', 'No words yet. You can also select a wrong word in your text and teach Pallas the right one there.'));
  words.forEach((w, i) => {
    const d = make('div', 'word'), top = make('div', 'top'), say = make('button', 'btn', 'Say it'), x = make('button', 'icon'), chips = make('div', 'chips'), more = make('input');
    x.innerHTML = icon('bin', 18); x.title = 'Forget this word'; x.setAttribute('aria-label', 'Forget ' + w.word); x.onclick = () => { words.splice(i, 1); putWords(); };
    say.title = 'Say the word, and Pallas remembers how it hears you'; say.onclick = () => sayIt(w, say); top.append(make('b', '', w.word), say, x);
    for (const h of w.heard || []) { const c = make('span', 'chip', h), k = make('button'); k.innerHTML = icon('close', 14); k.setAttribute('aria-label', 'Stop correcting ' + h); k.onclick = () => { w.heard = w.heard.filter(q => q !== h); putWords(); }; c.append(k); chips.append(c); }
    more.type = 'text'; more.placeholder = 'Add a mishearing'; more.setAttribute('aria-label', 'What Pallas writes instead of ' + w.word); more.spellcheck = false; more.onkeydown = e => { if (e.key === 'Enter' && more.value.trim()) { w.heard.push(more.value.trim()); putWords(); } }; chips.append(more);
    d.append(top, make('small', '', w.heard?.length ? 'Pallas always changes these into ' + w.word + ':' : 'Press “Say it” and say the word, so Pallas learns how it sounds from you.'), chips); box.append(d);
  });
}
async function sayIt(w, b) {
  if (!idle()) return; play.close(); if (phase !== 'ready') return toast('Pallas isn’t ready to listen yet.'); busy = 'say'; sub = `Say “${w.word}”`; face(); b.textContent = 'Listening…';
  const r = await send('/_say?' + new URLSearchParams({mic: keep('mic') || ''})).catch(() => null); busy = ''; light(null); face(); b.textContent = 'Say it';
  if (!r?.ok) return micTrouble(r ? (await r.text()).trim() : ''); const h = (await r.json()).heard;
  if (!h) return toast('Pallas didn’t hear anything. Try again, a little closer.');
  if (h.split(/\s+/).length > w.word.split(/\s+/).length + 3 || h.length > 60) return toast(`Pallas heard “${h.slice(0, 60)}…”. Try again with only the word itself.`);
  if (h.toLowerCase() === w.word.toLowerCase()) return toast(`Pallas heard “${h}”. It knows this one already.`);
  if (w.heard.some(q => q.toLowerCase() === h.toLowerCase())) return toast(`Pallas heard “${h}”, as before.`);
  toast(`Pallas heard “${h}”. Always write ${w.word} instead?`, 'Yes', () => { w.heard.push(h); putWords(); }, true);
}
// select a wrong word in the text
function hideTeach() { $('teach').hidden = true; }
document.addEventListener('selectionchange', () => { if ($('teach').contains(document.activeElement)) return; hideTeach(); });
text.addEventListener('mouseup', () => setTimeout(offer)); text.addEventListener('keyup', e => { if (e.shiftKey) offer(); });
function offer() {
  if (play.mode) return; const s = getSelection(); if (!s.rangeCount || s.isCollapsed || !text.contains(s.anchorNode)) return; const got = s.toString(), w = got.trim().replace(/^[^\p{L}\p{N}]+|[^\p{L}\p{N}]+$/gu, ''); if (!w || w.length > 60 || w.includes('\n') || w.split(/\s+/).length > 4) return;
  const r = s.getRangeAt(0), q = r.getBoundingClientRect(), t = $('teach'), b = make('button', '', 'Teach Pallas this word'); t.replaceChildren(b); t.hidden = false; place(t, q); b.onmousedown = e => e.preventDefault(); b.onclick = () => teach(w, r.cloneRange(), q);
}
const place = (t, q) => { t.style.left = Math.max(8, Math.min(innerWidth - t.offsetWidth - 8, q.left + q.width / 2 - t.offsetWidth / 2)) + 'px'; t.style.top = (q.bottom + t.offsetHeight + 16 < innerHeight ? q.bottom + 8 : Math.max(8, q.top - t.offsetHeight - 8)) + 'px'; };
function teach(w, range, q) {
  const t = $('teach'), f = make('form'), p = make('p'), i = make('input'), l = make('label', 'c'), c = make('input'), row = make('div', 'r'), no = make('button', 'btn', 'Cancel'), ok = make('button', 'btn main', 'Remember');
  p.append('Instead of ', make('em', '', w), ', always write:'); i.type = 'text'; i.value = w; i.spellcheck = false; i.setAttribute('aria-label', 'The right word'); c.type = 'checkbox'; c.checked = true; l.append(c, 'Change it everywhere in this note'); no.type = 'button'; no.onclick = hideTeach; row.append(no, ok); f.append(p, i, l, row); t.replaceChildren(f); place(t, q); i.focus(); i.select();
  f.onkeydown = e => { if (e.key === 'Escape') hideTeach(); };
  f.onsubmit = async e => {
    e.preventDefault(); const v = i.value.trim(); if (!v) return; hideTeach(); if (v === w) return;
    if (c.checked) swap(new RegExp(`(?<![\\p{L}\\p{N}])${esc(w)}(?![\\p{L}\\p{N}])`, 'giu'), v); else { const s = range.toString(); if (s.includes(w)) { range.deleteContents(); range.insertNode(document.createTextNode(s.replace(w, () => v))); } }
    changed(); if (await learn(v, w)) toast(`Pallas will write ${v} from now on.`);
  };
}

// ---- settings
async function micList() { const m = await (await fetch('/_mics')).json(), s = $('mic'), now = keep('mic') || '', all = m.names || []; s.replaceChildren(new Option('Windows’ own choice' + (m.standard ? ` (${m.standard})` : ''), ''), ...all.map(n => new Option(n, n))); if (now && !all.includes(now)) s.append(new Option(now + ' (not connected)', now)); s.value = now; }
$('mic').onchange = () => keep('mic', $('mic').value); $('privacy').onclick = () => send('/_privacy');
look({box: $('looks'), make, icon, keep, changed: c => { light.tone(c); const n = parseInt(mix(c.ice, '#8c8c8c', .55).slice(1), 16); pallas?.tone(c.stone, c.ownStone, c.turns); sky({night: c.night, rocks: c.rocks, stars: c.stars, comets: c.comets, haze: [n >> 16, n >> 8 & 255, n & 255].join()}); }});
function size(v) { document.documentElement.style.setProperty('--size', v + 'px'); for (const b of $('size').children) b.classList.toggle('on', b.dataset.v === v); } size(keep('size') || '18.5'); $('size').onclick = e => { const v = e.target.dataset.v; if (v) { keep('size', v); size(v); } };
let told = ''; function updates(u) {
  $('auto').checked = u.auto; $('upnow').hidden = u.stage !== 'ready'; $('uplook').hidden = u.stage === 'ready' || u.stage === 'getting'; $('uplook').disabled = u.stage === 'looking';
  $('upnote').textContent = u.stage === 'ready' ? `Pallas ${u.to} is here. It takes over the next time you close Pallas.` : u.stage === 'getting' ? `Getting Pallas ${u.to}: ${u.pct}%` : u.stage === 'looking' ? 'Looking…' : u.stage === 'error' ? u.err : `You have Pallas ${VERSION}. ` + (u.auto ? 'A new one is fetched quietly and takes over when you close Pallas.' : 'Pallas only looks for a new one when you press the button.');
  if (u.stage === 'ready' && told !== u.to) { told = u.to; offerNew(u.to); }
  $('newver').textContent = u.stage === 'ready' ? `Update to ${u.to}` : u.stage === 'getting' ? `Getting ${u.to}: ${u.pct}%` : u.stage === 'looking' ? 'Looking…' : 'Check for updates'; $('newver').classList.toggle('news', u.stage === 'ready'); $('newver').disabled = u.stage === 'looking' || u.stage === 'getting'; upNow = u;
}
let upNow = {}; function offerNew(v) { if (busy || document.querySelector('dialog[open]')) return setTimeout(() => offerNew(v), 3000); box(`Pallas ${v} is here`, 'It’s fetched and checked already. It takes over when you close Pallas, or right now: Pallas closes and opens again, and everything is saved first.', [['Later'], ['Update now', restart, true]]); }
$('newver').onclick = () => upNow.stage === 'ready' ? offerNew(upNow.to) : $('uplook').onclick();
async function restart() { flush(); const r = await send('/_update?do=now'); if (!r.ok) toast('Pallas is busy. It’ll update when you close it.'); }
$('auto').onchange = () => send('/_update?do=' + ($('auto').checked ? 'on' : 'off')); $('upnow').onclick = restart;
$('uplook').onclick = async () => { const r = await send('/_update?do=look'), u = r.ok && await r.json(); if (u && !u.stage) toast('You have the newest Pallas.'); };
$('about').textContent = `Pallas ${VERSION}, by Solless. Speech is understood by NVIDIA’s Nemotron Speech Streaming and Parakeet TDT, voices are told apart by pyannote and TitaNet, and Kokoro reads aloud, all through sherpa-onnx. English only for now. `; $('about').append(Object.assign(make('a', 'link2', 'Licenses'), {href: 'licenses.txt', target: '_blank'}));

// ---- the first start
function wake(s) {
  const w = $('wake'); w.hidden = phase === 'ready' || phase === 'waking'; if (w.hidden) return; const gb = n => (n / 1e9).toFixed(n < 1e8 ? 2 : 1);
  if (w.dataset.p !== phase + (s.err || '')) {
    w.dataset.p = phase + (s.err || ''); w.replaceChildren();
    if (phase === 'need') { w.append(make('h1', '', 'First, Pallas needs its hearing'), make('p', '', `That’s a download of ${gb(s.total)} GB from Hugging Face, once. After that Pallas works without the internet, and everything you say stays on this PC.`)); if (s.err) w.append(make('p', 'bad', s.err + ' What arrived is kept, so it goes on from there.')); const b = make('button', 'btn main', s.err ? 'Try again' : 'Download'); b.onclick = () => send('/_get'); w.append(b); }
    if (phase === 'getting') { const p = make('p'); p.id = 'got'; w.append(make('h1', '', 'Getting Pallas’s hearing'), p, make('p', '', 'You can leave this window open and do something else.')); }
    if (phase === 'broken') w.append(make('h1', '', 'Pallas couldn’t wake up'), make('p', '', 'Its speech files couldn’t be opened. Close Pallas and open it again. If that doesn’t help, this PC may be short of memory: Pallas needs about 2 GB free.'));
  }
  if (phase === 'getting') { $('got').textContent = `${gb(s.have)} of ${gb(s.total)} GB`; ring.run(s.have / s.total); }
}

// ---- what the program says
function on(e) {
  switch (e.k) {
    case 'state': { const was = phase; phase = e.phase; if (was !== phase) face(); wake(e); voicePage(e); break; }
    case 'update': updates(e); break;
    case 'leave': flush(); setTimeout(() => { close(); setTimeout(() => toast('Close this window, and the new Pallas opens.', '', null, true), 1500); }, 500); break;
    case 'level': light(e.b && (busy === 'talk' || busy === 'say') ? e.b : null); break;
    case 'live': hear(e); break;
    case 'done': settle(e); break;
    case 'deaf': toast('Pallas hears complete silence. The microphone may be muted, or blocked by Windows.', 'Microphone settings', () => send('/_privacy'), true); break;
    case 'lost': toast('The microphone was disconnected. Everything until then is written down.', null, null, true); break;
    case 'hushed': if (busy !== 'talk' && busy !== 'ending') break; for (const s of spans.values()) s.replaceWith(s.textContent); spans.clear(); if (tail?.nodeType === 1) tail.remove(); tail = null; note.secs = Math.round((note.before || 0) + (Date.now() - begun) / 1000); delete note.before; busy = ''; light(null); text.normalize(); body.classList.remove('recording'); if (e.text === 'kept') note.sound = true; changed(); face();
      if (e.text === 'kept') toast('The recording is kept with this note. “Play recording” lights up each word as it’s said.', 'Save a copy', saveSound, true); if (e.text === 'other') toast('This note already has a recording that was opened, so what you said just now is only written down. Start a new note to record.', null, null, true); if (e.text === 'failed') toast('The sound couldn’t be kept. The disk may be full. The words are all here.', null, null, true); break;
    case 'file': { const low = near(); if (e.text) { const s = plain(); text.append((!s || /^\n/.test(e.text) || /\n$/.test(s) ? '' : e.para ? '\n\n' : ' ') + (s ? e.text : e.text.replace(/^\n+/, ''))); text.normalize(); } total = e.of; note.secs = Math.round(e.of); sub = 'Writing it down'; ring.run(e.at / e.of); ring.time(clock(e.at), clock(e.of)); follow(low); changed(); break; }
    case 'voices': sub = 'Telling the voices apart'; ring.text(nameOf(note), sub); break;
    case 'again': text.textContent = e.text; $('scroll').scrollTop = 0; changed(); break;
    case 'filed': if (busy !== 'file') break; busy = ''; note.sound = true; changed(); $('toast').classList.remove('on'); face(); if (e.text) toast('The recording broke off: ' + e.text); else if (!plain().trim()) toast('No speech was heard in this recording.'); if (queue.length) nextFile(); break;
  }
}
function live() {
  const s = new EventSource('/_live'); let bad = 0; s.onopen = () => bad = 0; s.onmessage = m => on(JSON.parse(m.data));
  s.onerror = () => { if (++bad === 3) { if (busy) { busy = ''; light(null); face(); } toast('Pallas has stopped. Close this window and open Pallas again. Your text is still here to copy.', 'Copy', copy, true); } };
}

// ---- keys and dropping
addEventListener('keydown', e => { if (e.ctrlKey && e.code === 'KeyF') { e.preventDefault(); if (e.shiftKey) { go('notes'); $('find').focus(); $('find').select(); } else openFind(); } if (e.ctrlKey && e.code === 'Space') { e.preventDefault(); if (!e.repeat) toggle(); } });
let over = 0; const hasFile = e => e.dataTransfer?.types.includes('Files');
addEventListener('dragenter', e => { if (hasFile(e)) { over++; $('drop').hidden = false; } }); addEventListener('dragleave', e => { if (hasFile(e) && --over <= 0) { over = 0; $('drop').hidden = true; } });
addEventListener('dragover', e => { if (hasFile(e)) e.preventDefault(); }); addEventListener('drop', e => { if (!hasFile(e)) return; e.preventDefault(); over = 0; $('drop').hidden = true; take([...e.dataTransfer.files]); });

try { [notes, words, voiceList] = await Promise.all(['/_notes', '/_words', '/_voices'].map(async p => (await fetch(p)).json())); } catch { notes = []; }
for (const n of notes) n.names ||= {};
$('pv').append(...voiceList.map(v => new Option(v.name, v.id))); $('pv').value = voiceList.some(v => v.id === keep('voice')) ? keep('voice') : 'heart';
const last = notes.find(n => n.id === keep('open')); if (last) show(last); else fresh(); go('write'); live();
