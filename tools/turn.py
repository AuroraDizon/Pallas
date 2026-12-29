#!/usr/bin/env python3
"""Makes web/pallas-relief.webp from the same stone as pallas.py, for the Pallas that can be turned:
    python3 tools/turn.py FOLDER_WITH_PALLAS_PY WORK web/pallas-relief.webp
Six faces of a cube across. Down: the slope along the face's own two directions, then the height.
web/stone.js puts them together again."""
import sys, importlib, numpy as np
from PIL import Image
where, work, to = sys.argv[1:4]
sys.path.insert(0, where); sys.argv = ['pallas.py', work]
p = importlib.import_module('pallas')
S, SLOPE, LOW, HIGH = 1024, .95, -.06, .1
t = (np.arange(S) + .5) / S * 2 - 1
s, t = np.meshgrid(t.astype('f4'), t.astype('f4')); o = np.ones_like(s)
# the order and directions that OpenGL uses: +x -x +y -y +z -z
FACES = [(o, -t, -s), (-o, -t, s), (s, o, t), (s, -o, -t), (s, -t, o), (-s, -t, -o)]
OWN = [(1, 2), (1, 2), (0, 2), (0, 2), (0, 1), (0, 1)]
sheet = np.zeros((3 * S, 6 * S), 'u1')
for f, d in enumerate(FACES):
    n = np.stack(d) / np.sqrt(d[0] ** 2 + d[1] ** 2 + d[2] ** 2)
    e = 1.6 / S; g = []
    for k in range(3):
        a = n.copy(); a[k] += e; b = n.copy(); b[k] -= e
        g.append((p.height(*a) - p.height(*b)) / (2 * e))
    g = np.stack(g); g -= (g * n).sum(0) * n
    h = p.height(*n); print(f, 'height', h.min(), h.max(), 'slope 99.9%', np.quantile(abs(g), .999))
    for row, v in ((0, g[OWN[f][0]] / SLOPE * .5 + .5), (1, g[OWN[f][1]] / SLOPE * .5 + .5), (2, (h - LOW) / (HIGH - LOW))):
        sheet[row * S:(row + 1) * S, f * S:(f + 1) * S] = np.clip(v * 255 + .5, 0, 255).astype('u1')
im = Image.fromarray(sheet); im.save(work + '/relief.png')
im.convert('RGB').save(to, 'webp', quality=86, method=6)
