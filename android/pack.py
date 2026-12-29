#!/usr/bin/env python3
"""Puts the screens into one page, out/assets/index.html, with everything it needs inside."""
import base64, os, re, sys
here = os.path.dirname(os.path.abspath(__file__)); up = here + '/../web/'
read = lambda p: open(p, encoding='utf-8').read()
data = lambda p, kind: f'data:{kind};base64,' + base64.b64encode(open(p, 'rb').read()).decode()
def plain(js):  # several files in one: no imports or exports left
    return re.sub(r'^import .*?;\n', '', re.sub(r'^export (?=const|function)', '', js, flags=re.M), flags=re.M)
theme, dial, app = (read(p) for p in (up + 'theme.js', up + 'dial.js', here + '/web/app.js'))
theme = '\n'.join(l for l in plain(theme).split('\nfunction look(')[0].split('\n') if re.match(r'const (THEMES|rgb|mix) |^  (pallas|jupiter):|^};', l))
dial = plain(dial).split('function dial(')[0]; dial = dial[dial.index('const ICONS'):]
fonts = ''.join(f"@font-face{{font-family:{n};font-weight:{w};src:url({data(up + 'fonts/' + f, 'font/woff2')})}}" for n, w, f in (
    ('Literata', '200 900', 'literata-latin-opsz-normal.woff2'), ('Inter', '400', 'inter-latin-400-normal.woff2'), ('Inter', '600', 'inter-latin-600-normal.woff2'), ('Marcellus', '400', 'marcellus-latin-400-normal.woff2')))
from io import BytesIO
from PIL import Image
o = BytesIO(); Image.open(up + 'pallas-lit.webp').resize((320, 320), Image.LANCZOS).save(o, 'webp', quality=88)
html = read(here + '/web/index.html').replace('src="pallas-lit.webp"', 'src="data:image/webp;base64,' + base64.b64encode(o.getvalue()).decode() + '"')
html = html.replace('/*STYLE*/', fonts + read(here + '/web/style.css')).replace('/*SCRIPT*/', '(() => {\n' + theme + '\n' + dial + '\n' + plain(app) + '})();')
os.makedirs(here + '/out/assets', exist_ok=True); open(here + '/out/assets/index.html', 'w', encoding='utf-8').write(html); print(len(html) // 1024, 'KB')
