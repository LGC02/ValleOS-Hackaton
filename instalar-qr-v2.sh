#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
python3 - <<'PY'
from pathlib import Path
p=Path('frontend/web/index.html')
s=p.read_text()
if '</head>' not in s.lower() or '</body>' not in s.lower():
    raise SystemExit('index.html no tiene head/body: no se ha modificado. Abra /qr-demo.html directamente.')
import re
if 'qr-demo-link.js' not in s:
    s=re.sub(r'</head>', '<link rel="stylesheet" href="/qr-demo-link.css"><script defer src="/qr-demo-link.js"></script></head>',s,count=1,flags=re.I)
if 'valle-qr-fallback' not in s:
    s=re.sub(r'</body>', '<a class="valle-qr-link valle-qr-fallback" href="/qr-demo.html">QR demo · Caja</a></body>',s,count=1,flags=re.I)
p.write_text(s)
print('Acceso QR añadido a index.html. No se modifica app.js ni PostgreSQL.')
PY
