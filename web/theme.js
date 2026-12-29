// The look: ready-made themes, and any color of your own on top. The other Solless apps know the same planets.
export const THEMES = {
  pallas: ['Pallas', '#030916', '#10294a', '#e9f3fe', '#78b6ff', '#ffd9a0'], mercury: ['Mercury', '#040509', '#161b29', '#e3e7f0', '#c9d3e6', '#ffd7a1'], sol: ['Sol gold', '#080603', '#241b10', '#f0ebe0', '#d9a441', '#ffe6b8'], venus: ['Venus', '#120a10', '#331d2c', '#f7e6ec', '#f0a6bf', '#ffd9a8'], earth: ['Earth', '#040b12', '#12293a', '#e0f0f5', '#6fc7df', '#ffe0a3'], mars: ['Mars', '#0f0504', '#331813', '#f5e5e0', '#ec8160', '#ffd9a1'],
  jupiter: ['Jupiter', '#0d0906', '#2f2218', '#f3e9dc', '#dfb088', '#ffd48f'], saturn: ['Saturn', '#0c0a05', '#2b2516', '#f3edd9', '#e6cf8b', '#ffc98a'], uranus: ['Uranus', '#030d0e', '#102e30', '#def3f1', '#84dfd4', '#ffe3a6'], neptune: ['Neptune', '#04061a', '#161e47', '#e2e7fb', '#8aa4ff', '#ffd7a1'], pluto: ['Pluto', '#0d0815', '#271a3a', '#ebe4f6', '#bb9cf0', '#ffcfa6'],
};
const PARTS = [['night', 'Space'], ['panel', 'Glass'], ['ink', 'Lettering'], ['ice', 'Ring and buttons'], ['sun', 'Lit words and names'], ['stone', 'The asteroid']], STONE = '#cbe4ff', LETTERS = {literata: ['Literata', 'Literata,Georgia,serif'], inter: ['Inter', 'Inter,"Segoe UI",sans-serif'], georgia: ['Georgia', 'Georgia,serif'], verdana: ['Verdana', 'Verdana,sans-serif'], cambria: ['Cambria', 'Cambria,Georgia,serif']};
const FIRST = {theme: 'pallas', own: {}, letters: 'literata', glass: 80, dark: false, rocks: true, stars: true, comets: true, turns: true};

const rgb = h => { const n = parseInt(h.slice(1), 16); return [n >> 16 & 255, n >> 8 & 255, n & 255]; };
export const mix = (a, b, k) => { const x = rgb(a), y = rgb(b); return '#' + x.map((v, i) => Math.round(v + (y[i] - v) * k).toString(16).padStart(2, '0')).join(''); };
const light = h => { const [r, g, b] = rgb(h); return (.299 * r + .587 * g + .114 * b) / 255; };

export function look({box, make, icon, keep, changed}) {
  let set; try { set = {...FIRST, ...JSON.parse(keep('look') || '{}')}; } catch { set = {...FIRST}; } if (!THEMES[set.theme]) set.theme = 'pallas'; if (!LETTERS[set.letters]) set.letters = 'literata';
  const colors = () => ({...Object.fromEntries(PARTS.map(([k], i) => [k, THEMES[set.theme][i + 1] || STONE])), ...set.own});
  // Dark mode, on top of any theme: the space and the glass nearly black, the writing nearly white, the picture dimmed.
  const seen = () => {
    const c = colors(); if (!set.dark) return c; const lift = h => light(h) < .45 ? mix(h, '#ffffff', .55) : h;
    return {...c, night: mix(c.night, '#000000', light(c.night) > .3 ? .94 : .75), panel: mix(c.panel, '#000000', light(c.panel) > .3 ? .93 : .72), ink: light(c.ink) < .5 ? '#f6f8fb' : mix(c.ink, '#ffffff', .7), ice: lift(c.ice), sun: lift(c.sun)};
  };
  function apply() {
    const c = seen(), st = document.documentElement.style, day = light(c.panel) > .5, hi = day ? '#000000' : '#ffffff';
    for (const [k, v] of Object.entries({...c, hi, soft: mix(c.ink, c.panel, set.dark ? .2 : .33), faint: mix(c.ink, c.panel, set.dark ? .36 : .5), 'panel-lo': mix(c.panel, c.night, .72), 'on-ice': light(c.ice) > .5 ? '#0b131c' : '#ffffff', 'on-sun': light(c.sun) > .5 ? '#241503' : '#ffffff', glass: (set.dark ? Math.max(92, set.glass) : set.glass) + '%', letters: LETTERS[set.letters][1]})) st.setProperty('--' + k, v);
    document.documentElement.classList.toggle('dark', set.dark); st.colorScheme = day ? 'light' : 'dark'; document.querySelector('meta[name=theme-color]').content = c.night; changed({night: c.night, ice: c.ice, sun: c.sun, rocks: set.rocks, stars: set.stars, comets: set.comets, turns: set.turns, stone: c.stone, ownStone: 'stone' in set.own});
  }
  function put(k, v) { set[k] = v; keep('look', JSON.stringify(set)); apply(); }
  const own = (k, v) => { const o = {...set.own}; if (v) o[k] = v; else delete o[k]; put('own', o); };
  const row = (name, el) => { const l = make('label', 'opt'); l.append(make('span', '', name), el); return l; };
  const onoff = (k, name) => { const i = make('input'); i.type = 'checkbox'; i.checked = set[k]; i.onchange = () => put(k, i.checked); const l = make('label', 'sw2'); l.append(i, document.createTextNode(' ' + name)); return l; };
  function draw() {
    const c = colors(), mine = Object.keys(set.own).length, sky = make('div', 'skies'), cols = make('div', 'cols');
    for (const [k, [name, night, panel, ink, ice]] of Object.entries(THEMES)) {
      const b = make('button', 'sky', ''), i = make('i'); i.style.background = `radial-gradient(circle at 32% 30%,${mix(ice, '#ffffff', .35)},${ice} 45%,${mix(ice, '#000000', .7)})`; b.style.background = `radial-gradient(circle at 30% 10%,${mix(panel, ice, .16)},${night} 78%)`; b.style.color = ink;
      b.append(i, make('span', '', name)); b.setAttribute('aria-pressed', set.theme === k && !mine); b.onclick = () => { set.own = {}; put('theme', k); draw(); }; sky.append(b);
    }
    for (const [k, name] of PARTS) {
      const d = make('div', 'col'), l = make('label'), i = make('input'); i.type = 'color'; i.value = c[k]; i.oninput = () => own(k, i.value); i.onchange = draw; l.append(i, make('span', '', name)); d.append(l);
      if (k in set.own) { const x = make('button', 'icon'); x.innerHTML = icon('close', 15); x.title = 'Back to the theme’s color'; x.setAttribute('aria-label', x.title + ': ' + name); x.onclick = () => { own(k); draw(); }; d.append(x); } cols.append(d);
    }
    const f = make('select'), g = make('input'); for (const [k, [n]] of Object.entries(LETTERS)) f.append(new Option(n, k)); f.value = set.letters; f.onchange = () => put('letters', f.value);
    g.type = 'range'; g.min = 30; g.max = 100; g.value = set.glass; g.oninput = () => put('glass', +g.value);
    const all = make('button', 'btn', 'Back to how Pallas came'); all.onclick = () => { set = {...FIRST, own: {}}; keep('look', JSON.stringify(set)); apply(); draw(); };
    const dark = onoff('dark', 'Dark mode: a darker picture behind, and lighter text. Works with every theme.'); dark.id = 'darkmode'; box.replaceChildren(dark, sky, make('h3', '', 'Your own colors'), cols, row('Letters you write with', f), row('Glass: clear to solid', g), onoff('turns', 'Pallas turns slowly by itself. You can always turn it with the mouse.'), onoff('rocks', 'Drifting rocks'), onoff('stars', 'Twinkling stars'), onoff('comets', 'A comet now and then'), all);
  }
  apply(); draw();
}
