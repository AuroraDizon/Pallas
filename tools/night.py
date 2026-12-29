"""Makes print/night.jpg, the picture behind the pages of a dark PDF.
python3 tools/night.py pallas.webp rocks.webp print/night.jpg   (the first two are Pallas' own artwork)"""
import sys
import numpy as np
from PIL import Image, ImageFilter

W, H = 1275, 1650  # Letter at 150 dots an inch
r = np.random.default_rng(2)
y, x = np.mgrid[0:H, 0:W].astype(float)
sky = np.array([5, 9, 18]) + np.exp(-(((x - W * .75) + (y - H * .8) * .6) / 620) ** 2)[..., None] * np.array([7, 13, 25])
for _ in range(620):  # pinpoints, most of them hardly there
    a, b, k = r.integers(W), r.integers(H), 14 + 150 * r.random() ** 9
    sky[b, a] += k * np.array([.88, .94, 1])
    if k > 80:
        sky[max(b - 1, 0):b + 2, a] += k * .16
        sky[b, max(a - 1, 0):a + 2] += k * .16


def lay(im, left, top, bright):
    global sky
    a = np.asarray(im).astype(float)
    x0, y0, x1, y1 = max(left, 0), max(top, 0), min(left + im.width, W), min(top + im.height, H)
    a = a[y0 - top:y1 - top, x0 - left:x1 - left]
    m = a[..., 3:] / 255
    sky[y0:y1, x0:x1] = sky[y0:y1, x0:x1] * (1 - m) + (a[..., :3] / 255) ** 1.25 * bright * np.array([.84, .94, 1.1]) * m


rocks = Image.open(sys.argv[2]).convert('RGBA')
for i in range(26):  # the belt, behind Pallas
    t, n = r.random(), rocks.width // rocks.height
    s, k = int(8 + 46 * r.random() ** 3), r.integers(n)
    q = rocks.crop((k * rocks.height, 0, (k + 1) * rocks.height, rocks.height)).rotate(r.random() * 360, Image.BICUBIC).resize((s, s), Image.LANCZOS)
    lay(q, int(W * (.12 + t) - s), int(H * (1.0 - t * .42) + r.normal() * 95 - s), 62)
lay(Image.open(sys.argv[1]).convert('RGBA').rotate(-14, Image.BICUBIC).resize((1180, 1180), Image.LANCZOS), 420, 860, 74)
sky += r.normal(size=(H, W, 1)) * .7  # no bands in the dark
Image.fromarray(sky.clip(0, 255).astype('uint8')).save(sys.argv[3], quality=84, optimize=True)
