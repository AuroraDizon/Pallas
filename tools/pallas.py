#!/usr/bin/env python3
"""Draws the asteroid 2 Pallas: a slightly squashed ball, battered all over with craters, in blue-gray stone.
    python3 tools/pallas.py OUT   makes OUT/body.png (as at rest) and OUT/full.png (lit up, while listening)
Needs numpy, scipy and Pillow."""
import sys, numpy as np
from scipy.ndimage import map_coordinates, gaussian_filter
from PIL import Image
out = sys.argv[1]
rng = np.random.default_rng(2)
W, H = 6144, 3072
lon = (np.arange(W) + .5) / W * 2 * np.pi
lat = (np.arange(H) + .5) / H * np.pi - np.pi / 2
cl, sl = np.cos(lat).astype('f4'), np.sin(lat).astype('f4')

def noise(P, f, seed):
    g = np.random.default_rng(seed).standard_normal((48, 48, 48)).astype('f4')
    q = (P * f + 7.3) % 48
    return map_coordinates(g, q, order=1, mode='grid-wrap')

P = np.stack([cl[:, None] * np.cos(lon)[None].astype('f4'), np.repeat(sl[:, None], W, 1), cl[:, None] * np.sin(lon)[None].astype('f4')])
import os
BAKED = out + '/relief.npy'
bake = not os.path.exists(BAKED)
h = np.zeros((H, W), 'f4') if bake else np.load(BAKED)
for i, (f, a) in enumerate([] if not bake else [(1.3, .030), (2.6, .016), (5.5, .007), (11, .0034), (22, .0019), (44, .0011), (90, .0006), (180, .00032)]):
    h += a * noise(P, f, i)

# craters: many small, a few huge, older ones worn down
n = 5200
r = .0075 * (rng.random(n)) ** (-1 / 1.75); r = np.clip(r, 0, .36)
r[:7] = [.36, .31, .27, .25, .23, .21, .2]
order = np.argsort(-r + rng.normal(0, .015, n))
c = rng.standard_normal((n, 3)); c /= np.linalg.norm(c, axis=1, keepdims=True)
fresh = rng.random(n) ** 1.6
tint = np.zeros((H, W), 'f4')
for k in order if bake else []:
    R = r[k]; reach = R * 1.9
    la = np.arcsin(c[k, 1]); lo = np.arctan2(c[k, 2], c[k, 0]) % (2 * np.pi)
    y0, y1 = [int(np.clip((la + s * reach + np.pi / 2) / np.pi * H, 0, H)) for s in (-1, 1)]
    if y1 <= y0: continue
    m = min(np.cos(np.clip(la - reach, -1.5707, 1.5707)), np.cos(np.clip(la + reach, -1.5707, 1.5707)))
    half = np.pi if m < reach * 1.02 else np.arcsin(min(1, np.sin(reach) / max(m, 1e-3))) * 1.05
    xs = np.arange(int((lo - half) / 2 / np.pi * W), int((lo + half) / 2 / np.pi * W) + 1)
    if len(xs) >= W: xs = np.arange(W)
    xs = xs % W
    if len(xs) == 0: continue
    ix = np.ix_(range(y0, y1), xs)
    dot = c[k, 0] * P[0][ix] + c[k, 1] * P[1][ix] + c[k, 2] * P[2][ix]
    d = np.arccos(np.clip(dot, -1, 1)) / R
    d = d * (1 + .05 * np.sin(5 * h[ix] * 60 + k))
    depth = R * (.19 if R < .12 else .105) * (.3 + .7 * fresh[k])
    bowl = np.where(d < 1, (d ** 2.4 - 1), 0) * depth
    rim = np.where(d < 1, np.exp(-(np.abs(1 - d) / .13) ** 2), np.exp(-(np.abs(d - 1) / .28) ** 1.3)) * depth * .30
    keep = np.clip(1 - d, 0, 1) * .55 * (1 if R > .03 else .3)      # a hit wipes some of what was there
    sub = h[ix]; flat = sub.mean()
    h[ix] = sub * (1 - keep) + flat * keep + bowl + rim
    if fresh[k] > .8 and R < .06: tint[ix] += np.where(d < 1.8, np.exp(-d * d) * .16, 0)
if bake: np.save(BAKED, h)
hw = np.concatenate([h, h[:, :8]], 1)

def height(X, Y, Z):
    L = np.sqrt(X * X + Y * Y + Z * Z)
    u = (np.arctan2(Z, X) % (2 * np.pi)) / 2 / np.pi * W - .5
    v = (np.arcsin(np.clip(Y / L, -1, 1)) + np.pi / 2) / np.pi * H - .5
    return map_coordinates(hw, [np.clip(v, 0, H - 1), u % W], order=1, mode='nearest')

ax = np.array([1.0, .93, .96])
def surface(X, Y, Z):   # distance-like value: below 0 is inside
    x, y, z = X / ax[0], Y / ax[1], Z / ax[2]
    return np.sqrt(x * x + y * y + z * z) - 1 - height(x, y, z)

def rot(X, Y, Z, a, b):
    X, Z = X * np.cos(a) + Z * np.sin(a), -X * np.sin(a) + Z * np.cos(a)
    Y, Z = Y * np.cos(b) - Z * np.sin(b), Y * np.sin(b) + Z * np.cos(b)
    return X, Y, Z

def look(x0, x1, y0, y1, w, hh, a, b):
    X, Y = np.meshgrid(np.linspace(x0, x1, w, dtype='f4'), np.linspace(y1, y0, hh, dtype='f4'))
    f = lambda Z: surface(*rot(X, Y, Z, a, b))
    Z = np.full_like(X, 1.35); hit = np.zeros(X.shape, bool)
    for _ in range(110):
        s = f(Z); hit |= s < .0006
        Z = np.where(hit | (Z < -.5), Z, Z - np.clip(s * .55, .0004, .1))
    mask = hit
    e = (x1 - x0) / w
    zz = np.where(mask, Z, np.nan)
    G = lambda dx, dy, dz: surface(*rot(X + dx, Y + dy, Z + dz, a, b))
    e *= 1.2
    N = np.stack([G(e, 0, 0) - G(-e, 0, 0), G(0, e, 0) - G(0, -e, 0), G(0, 0, e) - G(0, 0, -e)])
    N /= np.linalg.norm(N, axis=0) + 1e-9
    return X, Y, Z, N, mask, (x1 - x0) / w

def shadow(X, Y, Z, L, a, b):
    lit = np.ones_like(X); 
    for i in range(1, 46):
        t = .004 * i ** 1.35
        s = surface(*rot(X + L[0] * t, Y + L[1] * t, Z + L[2] * t, a, b))
        lit = np.minimum(lit, np.clip(1 + s / (.012 * t ** .5 + .001), 0, 1))
    return lit

STONE = np.array([.60, .78, 1.0])
def shade(X, Y, Z, N, mask, a, b, L, gain, fill):
    L = np.array(L, 'f4'); L /= np.linalg.norm(L)
    mu0 = np.clip((N * L[:, None, None]).sum(0), 0, 1); mu = np.clip(N[2], .02, 1)
    s = shadow(X, Y, Z, L, a, b)
    lum = (.55 * 2 * mu0 / (mu0 + mu + 1e-3) * mu0 ** .25 + .6 * mu0) * s
    q = np.stack(rot(X, Y, Z, a, b))
    alb = .82 + .10 * noise(q, 3.1, 90) * .6 + .05 * noise(q, 14, 91)
    lum = lum * alb * gain
    col = lum[..., None] * (STONE * .55 + np.array([1, .985, .96]) * .45) + fill * alb[..., None] * (.35 + .65 * mu[..., None]) * STONE
    col = 1 - np.exp(-col * 1.25)
    return np.clip(col, 0, 1) ** (1 / 2.2), alb

def save(col, m, size, name):
    al = gaussian_filter(m.astype('f4'), .8)
    im = Image.fromarray((np.dstack([col, al]) * 255).astype('u1'))
    im.resize((size, size), Image.LANCZOS).save(out + '/' + name)

if __name__ == '__main__':
    S = 2048; a, b = .9, .35
    X, Y, Z, N, m, e = look(-1.12, 1.12, -1.12, 1.12, S, S, a, b)
    col, _ = shade(X, Y, Z, N, m, a, b, (-.80, .46, .30), .62, .007)
    save(col, m, 1200, 'body.png')
    # the same stone just before sunrise and with the sun behind it: the window blends between them
    col, _ = shade(X, Y, Z, N, m, a, b, (-.62, .30, .80), .85, .01)
    save(col, m, 1200, 'full.png')
