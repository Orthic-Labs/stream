"""Make the binder's folder: the product's own UI source and the shared UI packages it renders, nothing else.

argv: blind source snapshot of the first benchmark (tests already stripped), product checkout, out
"""
import hashlib, json, os, re, shutil, sys

snapshot, product, out = sys.argv[1:4]
LEAK = re.compile(r'\bJ-\d\d\d\b|journey|right-?ctl|qa[-/]|\bQA\b|test profile', re.I)
files, dropped = {}, {}


def put(src, name):
    data = open(src, encoding='utf-8', errors='replace').read()
    kept = [l for l in data.splitlines(True) if not (LEAK.search(l) and re.match(r'\s*(//|\*|/\*)', l))]
    n = len(data.splitlines()) - len(kept)
    if n:
        dropped[name] = n
    dest = os.path.join(out, name)
    os.makedirs(os.path.dirname(dest), exist_ok=True)
    open(dest, 'w', encoding='utf-8', newline='').write(''.join(kept))
    files[name] = hashlib.sha256(''.join(kept).encode()).hexdigest()


for base, _, names in os.walk(os.path.join(snapshot, 'src')):
    for n in names:
        p = os.path.join(base, n)
        put(p, os.path.relpath(p, snapshot).replace('\\', '/'))
for pkg in ('onboarding', 'settings-ui', 'react-shell', 'legal-ui', 'platform-ui'):
    root = os.path.realpath(os.path.join(product, 'node_modules', '@rightkit', pkg))
    for base, dirs, names in os.walk(root):
        dirs[:] = [d for d in dirs if d not in ('node_modules', 'test', 'tests', '__tests__')]
        for n in names:
            if n.endswith(('.js', '.mjs', '.jsx', '.tsx', '.css', '.html')) and '.test.' not in n:
                p = os.path.join(base, n)
                put(p, 'rightkit/' + pkg + '/' + os.path.relpath(p, root).replace('\\', '/'))
total = hashlib.sha256(''.join(f'{files[n]}  {n}\n' for n in sorted(files)).encode()).hexdigest()
print(json.dumps({'files': len(files), 'snapshot_sha256': total, 'comment_lines_dropped': dropped}, indent=1))
