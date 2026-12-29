// Pallas itself, as a stone that can be turned: drag it, let go and it keeps going for a while. The sunlight stays where it is.
// Without a graphics card for it the two pictures in index.html stay, as they were.
const S = 1024, still = matchMedia('(prefers-reduced-motion: reduce)');
const VERT = `#version 300 es
in vec2 p; out vec2 at; void main() { at = p * 1.12; gl_Position = vec4(p, 0, 1); }`;
const FRAG = `#version 300 es
precision highp float; precision highp samplerCube;
in vec2 at; out vec4 color; uniform samplerCube relief; uniform mat3 turn; uniform vec3 stone; uniform float lit, px, much;
const vec3 AX = vec3(1., .93, .96);
float deep(vec3 v) { vec3 x = turn * v / AX; float l = length(x); return l - 1. - textureLod(relief, x / l, 0.).b * .16 + .06; }
float hash(vec3 p) { p = fract(p * .3183099 + .1); p *= 17.; return fract(p.x * p.y * p.z * (p.x + p.y + p.z)); }
float noise(vec3 x) { vec3 i = floor(x), f = fract(x); f = f * f * (3. - 2. * f); return mix(mix(mix(hash(i), hash(i + vec3(1,0,0)), f.x), mix(hash(i + vec3(0,1,0)), hash(i + vec3(1,1,0)), f.x), f.y), mix(mix(hash(i + vec3(0,0,1)), hash(i + vec3(1,0,1)), f.x), mix(hash(i + vec3(0,1,1)), hash(i + vec3(1,1,1)), f.x), f.y), f.z) * 2. - 1.; }
vec3 slope(vec3 n) { // two parts are in the picture; the third follows, because a slope lies flat on the ball
  vec2 g = (texture(relief, n, -.9).rg - .50196) * 2.15; vec3 a = abs(n);
  if (a.x >= a.y && a.x >= a.z) return vec3(-(g.x * n.y + g.y * n.z) / n.x, g);
  if (a.y >= a.z) return vec3(g.x, -(g.x * n.x + g.y * n.z) / n.y, g.y);
  return vec3(g, -(g.x * n.x + g.y * n.y) / n.z);
}
void main() {
  float r = dot(at, at); if (r > 1.21) { color = vec4(0); return; }
  float z = sqrt(max(0., 1.21 - r)), near = 1.; bool hit = false; vec3 v;
  for (int i = 0; i < 64; i++) { v = vec3(at, z); float s = deep(v); near = min(near, s); if (s < .0008) { hit = true; break; } z -= clamp(s * .6, .0008, .1); if (z < -.35) break; }
  float edge = hit ? 1. : clamp(1. - near / px, 0., 1.); if (edge <= 0.) { color = vec4(0); return; }
  if (!hit) v = vec3(at, max(z, 0.));
  vec3 x = turn * v / AX, n = normalize(x), N = normalize((n - slope(n)) / AX * turn); // times a rotation from the left: back to where we look from
  vec3 L = normalize(mix(vec3(-.80, .46, .30), vec3(-.62, .30, .80), lit)); float gain = mix(.62, .85, lit), fill = mix(.007, .01, lit);
  float m0 = clamp(dot(N, L), 0., 1.), m = clamp(N.z, .02, 1.), s = 1.;
  if (m0 > 0.) for (int i = 1; i <= 34; i++) { float t = .005 * pow(float(i), 1.42); s = min(s, clamp(1. + deep(v + L * t) / (.012 * sqrt(t) + .001), 0., 1.)); if (s <= 0.) break; }
  float alb = .82 + .07 * noise(n * 3.1) + .06 * noise(n * 14.);
  float lum = (1.1 * m0 / (m0 + m + .001) * pow(m0, .25) + .6 * m0) * s * alb * gain;
  vec3 c = lum * mix(vec3(1., .985, .96), stone, much) + fill * alb * (.35 + .65 * m) * stone;
  c = pow(1. - exp(-c * 1.25), vec3(1. / 2.2)); color = vec4(c * edge, edge);
}`;

const mul = (a, b) => { const o = []; for (let i = 0; i < 3; i++) for (let j = 0; j < 3; j++) o.push(a[i * 3] * b[j] + a[i * 3 + 1] * b[3 + j] + a[i * 3 + 2] * b[6 + j]); return o; };
const about = (x, y, z, a) => { const l = Math.hypot(x, y, z) || 1, c = Math.cos(a), s = Math.sin(a), k = 1 - c; x /= l; y /= l; z /= l; return [c + x * x * k, x * y * k - z * s, x * z * k + y * s, y * x * k + z * s, c + y * y * k, y * z * k - x * s, z * x * k - y * s, z * y * k + x * s, c + z * z * k]; };
const tidy = m => { const [a, b, c] = [m.slice(0, 3), m.slice(3, 6)], n = v => { const l = Math.hypot(...v); return v.map(x => x / l); }, x = n(a), d = x[0] * b[0] + x[1] * b[1] + x[2] * b[2], y = n(b.map((v, i) => v - d * x[i])); return [...x, ...y, x[1] * y[2] - x[2] * y[1], x[2] * y[0] - x[0] * y[2], x[0] * y[1] - x[1] * y[0]]; };
const FIRST = mul(about(1, 0, 0, .35), about(0, 1, 0, .9)); // from where we look to the stone, as in the pictures
const POLE = [.34, .94, 0]; // what it turns about by itself

export function stone(canvas, rest) {
  const g = canvas.getContext('webgl2', {premultipliedAlpha: true, alpha: true, antialias: false, powerPreference: 'low-power', failIfMajorPerformanceCaveat: !window.slowStone}); if (!g) return null;
  const card = g.getExtension('WEBGL_debug_renderer_info'); if (!window.slowStone && /swiftshader|llvmpipe|basic render|software/i.test(card ? g.getParameter(card.UNMASKED_RENDERER_WEBGL) : '')) return null; // the processor would have to draw it
  let dirtied = false, tired = false, fine = 1, late = 0, turn = FIRST, lit = 0, want = 0, tint = [.6, .78, 1], much = .85, slow = true, vx = 0, vy = 0, held = null, last = 0, ready = false, asked = false, dirty = true, u;
  const set = () => {
    const sh = (t, s) => { const x = g.createShader(t); g.shaderSource(x, s); g.compileShader(x); if (!g.getShaderParameter(x, g.COMPILE_STATUS)) throw Error(g.getShaderInfoLog(x)); return x; }, p = g.createProgram();
    g.attachShader(p, sh(g.VERTEX_SHADER, VERT)); g.attachShader(p, sh(g.FRAGMENT_SHADER, FRAG)); g.linkProgram(p); if (!g.getProgramParameter(p, g.LINK_STATUS)) throw Error(g.getProgramInfoLog(p)); g.useProgram(p);
    g.bindBuffer(g.ARRAY_BUFFER, g.createBuffer()); g.bufferData(g.ARRAY_BUFFER, new Float32Array([-1, -1, 3, -1, -1, 3]), g.STATIC_DRAW); const a = g.getAttribLocation(p, 'p'); g.enableVertexAttribArray(a); g.vertexAttribPointer(a, 2, g.FLOAT, false, 0, 0);
    u = Object.fromEntries(['turn', 'stone', 'lit', 'px', 'much'].map(n => [n, g.getUniformLocation(p, n)]));
    const c = new OffscreenCanvas(S, 3 * S), o = c.getContext('2d', {willReadFrequently: true}); g.bindTexture(g.TEXTURE_CUBE_MAP, g.createTexture()); g.pixelStorei(g.UNPACK_COLORSPACE_CONVERSION_WEBGL, g.NONE);
    for (let f = 0; f < 6; f++) { o.drawImage(sheet, -f * S, 0); const d = o.getImageData(0, 0, S, 3 * S).data, b = new Uint8Array(S * S * 4), n = S * S * 4; for (let i = 0; i < n; i += 4) { b[i] = d[i]; b[i + 1] = d[i + n]; b[i + 2] = d[i + 2 * n]; b[i + 3] = 255; } g.texImage2D(g.TEXTURE_CUBE_MAP_POSITIVE_X + f, 0, g.RGBA8, S, S, 0, g.RGBA, g.UNSIGNED_BYTE, b); }
    g.generateMipmap(g.TEXTURE_CUBE_MAP); g.texParameteri(g.TEXTURE_CUBE_MAP, g.TEXTURE_MIN_FILTER, g.LINEAR_MIPMAP_LINEAR); g.texParameteri(g.TEXTURE_CUBE_MAP, g.TEXTURE_MAG_FILTER, g.LINEAR);
    ready = dirty = true; rest.forEach(e => { e.style.visibility = 'hidden'; }); go();
  };
  const sheet = new Image(); sheet.src = 'pallas-relief.webp'; sheet.onload = () => { try { set(); } catch (e) { console.warn(e); } };
  canvas.addEventListener('webglcontextlost', e => { e.preventDefault(); ready = false; rest.forEach(e => { e.style.visibility = ''; }); }); canvas.addEventListener('webglcontextrestored', () => { try { set(); } catch {} });
  const spin = (dx, dy) => { const a = Math.hypot(dx, dy); if (a) { turn = tidy(mul(turn, about(-dy, -dx, 0, a))); dirty = true; } };
  function frame(now) {
    asked = false; if (!ready) return; const dt = Math.min(.1, (now - last) / 1000); if (dt < .014) return go(); last = now;
    late = dt > .07 && dirtied ? late + 1 : Math.max(0, late - .5); if (late > 25 && !window.slowStone) { late = 0; if (fine > .5) fine = .5; else tired = true; } dirtied = false; // a weak graphics card: coarser, then only by hand
    if (!held) { if (Math.hypot(vx, vy) > .02) { spin(vx * dt, vy * dt); const k = Math.exp(-dt * .9); vx *= k; vy *= k; } else { vx = vy = 0; if (slow && !tired && !still.matches) { const a = dt * 2 * Math.PI / 240; turn = tidy(mul(turn, about(...POLE, -a))); dirty = true; } } }
    if (lit !== want) { lit += (want - lit) * Math.min(1, dt * 2); if (Math.abs(want - lit) < .004 || still.matches) lit = want; dirty = true; }
    const w = Math.round(canvas.clientWidth * Math.min(2, devicePixelRatio || 1) * fine); if (w && canvas.width !== w) { canvas.width = canvas.height = w; dirty = true; }
    if (dirty && w) { dirty = false; dirtied = true; const s = lit * lit * (3 - 2 * lit); g.viewport(0, 0, w, w); g.uniformMatrix3fv(u.turn, true, turn); g.uniform3fv(u.stone, tint); g.uniform1f(u.much, much); g.uniform1f(u.lit, s); g.uniform1f(u.px, 2.24 / w * 1.2); g.drawArrays(g.TRIANGLES, 0, 3); }
    if (held || vx || vy || lit !== want) go(); else if (slow && !tired && !still.matches) setTimeout(go, 18);
  }
  function go() { if (!asked && ready) { asked = true; requestAnimationFrame(frame); } }
  const on = (x, y) => { const b = canvas.getBoundingClientRect(); return Math.hypot(x - b.left - b.width / 2, y - b.top - b.height / 2) < b.width * .46; };
  canvas.addEventListener('pointerdown', e => { if (e.button || !ready || !on(e.clientX, e.clientY)) return; held = {x: e.clientX, y: e.clientY, t: e.timeStamp}; vx = vy = 0; canvas.setPointerCapture(e.pointerId); canvas.classList.add('held'); go(); });
  canvas.addEventListener('pointermove', e => {
    if (!held) return; const k = 2 / (canvas.clientWidth * .86), dx = (e.clientX - held.x) * k, dy = (e.clientY - held.y) * k, dt = Math.max(.004, (e.timeStamp - held.t) / 1000); spin(dx, dy);
    vx += (dx / dt - vx) * .4; vy += (dy / dt - vy) * .4; held = {x: e.clientX, y: e.clientY, t: e.timeStamp}; go();
  });
  const drop = e => { if (!held) return; if (e.timeStamp - held.t > 90) vx = vy = 0; const l = Math.hypot(vx, vy); if (l > 9) { vx *= 9 / l; vy *= 9 / l; } held = null; canvas.classList.remove('held'); go(); }; canvas.addEventListener('pointerup', drop); canvas.addEventListener('pointercancel', drop);
  canvas.addEventListener('dblclick', () => { turn = FIRST; vx = vy = 0; dirty = true; go(); });
  addEventListener('resize', () => { dirty = true; go(); });
  Object.defineProperty(canvas, 'turn', {get: () => ready ? turn : null}); // for the tests
  return {listening(v) { want = v ? 1 : 0; go(); }, tone(hex, own, t) { const n = parseInt(hex.slice(1), 16), c = [n >> 16 & 255, n >> 8 & 255, n & 255].map(v => (v / 255) ** 2.2), l = Math.max(...c, .02); tint = c.map(v => v / l * (.55 + .45 * l)); much = own ? .92 : .85; slow = t; dirty = true; go(); }};
}
