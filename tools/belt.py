#!/usr/bin/env python3
"""Grades the two pictures of Pallas for the window, and draws the smaller rocks of the belt and the icon.
    python3 tools/belt.py ART WEB     (ART holds body.png and full.png from pallas.py)"""
import sys, numpy as np
from scipy.ndimage import map_coordinates, gaussian_filter, binary_erosion, binary_closing, binary_fill_holes, distance_transform_edt
from PIL import Image
art, web = sys.argv[1:3]

def grade(im, lift=1.0, top=.93):
    a = np.asarray(im.convert('RGBA')).astype('f4') / 255
    solid = binary_fill_holes(binary_closing(np.pad(a[..., 3] > .9, 20), iterations=12))[20:-20, 20:-20]
    good = binary_erosion(a[..., 3] > .97, iterations=2)   # the outline has a few gaps: fill them from beside
    a = a[tuple(distance_transform_edt(~good, return_distances=False, return_indices=True))]
    l = a[..., :3].mean(-1, keepdims=True)
    c = l + (a[..., :3] - l) * 1.55
    k = np.clip(c * lift, 0, 1); k = k * k * (3 - 2 * k) * .55 + k * .45
    al = gaussian_filter(binary_erosion(solid, iterations=3).astype('f4'), 1.0)
    return Image.fromarray((np.dstack([np.clip(k * top, 0, 1), al]) * 255).astype('u1'))

body = grade(Image.open(art + '/body.png'), .93); body.save(web + '/pallas.webp', quality=90)
grade(Image.open(art + '/full.png'), .90, .97).save(web + '/pallas-lit.webp', quality=90)

L = np.array([-.80, .46, .38]); L /= np.linalg.norm(L)
def rock(seed, S=300):
    r = np.random.default_rng(seed); W, H = 900, 450
    lo = (np.arange(W) + .5) / W * 2 * np.pi; la = (np.arange(H) + .5) / H * np.pi - np.pi / 2
    P = np.stack([np.cos(la)[:, None] * np.cos(lo), np.repeat(np.sin(la)[:, None], W, 1), np.cos(la)[:, None] * np.sin(lo)])
    h = np.zeros((H, W))
    for f, a in [(1.1, .20), (2.3, .10), (5, .035), (11, .015), (24, .007), (50, .0035)]:
        g = r.standard_normal((24, 24, 24)); h += a * map_coordinates(g, (P * f + 9) % 24, order=1, mode='grid-wrap')
    for _ in range(90):
        c = r.standard_normal(3); c /= np.linalg.norm(c); R = min(.55, .05 * r.random() ** (-1 / 1.7))
        d = np.arccos(np.clip((c[:, None, None] * P).sum(0), -1, 1)) / R
        h += np.where(d < 1, d ** 2.2 - 1, 0) * R * .22 + np.exp(-(np.abs(d - 1) / .2) ** 1.5) * R * .05
    ax = np.array([1, r.uniform(.55, .85), r.uniform(.6, .9)]); t = r.uniform(0, np.pi); ct, st = np.cos(t), np.sin(t)
    def F(X, Y, Z):
        X, Y = X * ct + Y * st, -X * st + Y * ct
        x, y, z = X / ax[0], Y / ax[1], Z / ax[2]; q = np.sqrt(x * x + y * y + z * z) + 1e-9
        u = (np.arctan2(z, x) % (2 * np.pi)) / 2 / np.pi * W - .5; v = (np.arcsin(np.clip(y / q, -1, 1)) + np.pi / 2) / np.pi * H - .5
        return q - 1 - map_coordinates(h, [v, u], order=1, mode='nearest')
    s = np.linspace(-1.5, 1.5, S); X, Y = np.meshgrid(s, -s); Z = np.full_like(X, 1.6); hit = np.zeros(X.shape, bool)
    for _ in range(90):
        f = F(X, Y, Z); hit |= f < .004; Z = np.where(hit | (Z < -1), Z, Z - np.clip(f * .5, .003, .1))
    e = 3 / S; N = np.stack([F(X + e, Y, Z) - F(X - e, Y, Z), F(X, Y + e, Z) - F(X, Y - e, Z), F(X, Y, Z + e) - F(X, Y, Z - e)]); N /= np.linalg.norm(N, axis=0) + 1e-9
    lit = np.ones_like(X)
    for i in range(1, 26):
        k = .012 * i ** 1.3; lit = np.minimum(lit, np.clip(1 + F(X + L[0] * k, Y + L[1] * k, Z + L[2] * k) / .02, 0, 1))
    m = np.clip((N * L[:, None, None]).sum(0), 0, 1) * lit * .8 + .012
    warm = r.uniform(0, 1); tint = np.array([.72, .82, 1]) * (1 - warm) + np.array([1, .9, .78]) * warm
    col = np.clip(m[..., None] * tint, 0, 1) ** (1 / 2.0)
    al = gaussian_filter(binary_erosion(hit, iterations=1).astype(float), .8)
    im = Image.fromarray((np.dstack([col, al]) * 255).astype('u1')); return im.crop(im.getchannel('A').point(lambda v: 255 * (v > 8)).getbbox())

n = 10; sheet = Image.new('RGBA', (160 * n, 160))
for i in range(n):
    im = rock(100 + i); im.thumbnail((156, 156), Image.LANCZOS); sheet.paste(im, (i * 160 + (160 - im.width) // 2, (160 - im.height) // 2))
sheet.save(web + '/rocks.webp', quality=88)

# the icon: Pallas close up, filling the square; small sizes come from the same picture
b = body.crop(body.getbbox()); q = max(b.size); ic = Image.new('RGBA', (q, q)); ic.paste(b, ((q - b.width) // 2, (q - b.height) // 2))
ic = ic.resize((512, 512), Image.LANCZOS); a = np.asarray(ic).astype('f4'); a[..., :3] = np.clip(a[..., :3] * 1.12 + 6, 0, 255); ic = Image.fromarray(a.astype('u1'))
ic.resize((256, 256), Image.LANCZOS).save(web + '/icon.png')
ic.resize((256, 256), Image.LANCZOS).save('pallas.ico', sizes=[(s, s) for s in (16, 20, 24, 32, 40, 48, 64, 128, 256)])
