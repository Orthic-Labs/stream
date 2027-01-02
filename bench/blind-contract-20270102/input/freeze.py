"""Make the blind copy: production source and design docs only. argv: repo rev outdir"""
import hashlib, io, json, os, re, subprocess, sys, tarfile

repo, rev, out = sys.argv[1:4]
EXCLUDE = re.compile(
    r'(^|/)(tests?|__tests__|fixtures|testdata)/|_test\.go$|\.(test|spec)\.[tj]sx?$'
    r'|^qa/|^ci/|^\.github/|^\.gate\.toml$|^\.claude/|^journeys\.toml$|^regressions\.json$'
    r'|^docs/(reports|archive|compatibility)/|(^|/)\.gitignore$|^docs/(REGRESSION-COVERAGE|HANDOFF|BENCHMARK-COMPARISON)\.md$'
    r'|^rightkit-lint\.json$|^rightkit-mandatory\.json$')
MARK = re.compile(r'#\[\s*(cfg\s*\(\s*(all\s*\(\s*)?test\b[^\]]*|test|tokio::test[^\]]*)\]')
LEAK = re.compile(r'\bJ-0\d\d\b|service_page|all_ok|qa/go|journeys|tests/')
TOKEN = re.compile(r'//[^\n]*|/\*.*?\*/|r(#*)".*?"\1|"(?:\\.|[^"\\])*"|\'(?:\\.[^\']*|[^\\\'])\'|[{};]', re.S)


def strip_rust(text):
    removed = 0
    while True:
        m = MARK.search(text)
        if not m:
            return text, removed
        depth, end = 0, None
        for t in TOKEN.finditer(text, m.end()):
            s = t.group(0)
            if s == '{':
                depth += 1
            elif s == '}':
                depth -= 1
                if depth == 0:
                    end = t.end()
                    break
            elif s == ';' and depth == 0:
                end = t.end()
                break
        if end is None:
            raise SystemExit('unbalanced test item')
        text = text[:m.start()] + text[end:]
        removed += 1


tar = subprocess.run(['git', '-C', repo, 'archive', rev], capture_output=True, check=True).stdout
files, excluded, stripped, redacted = {}, [], {}, {}
with tarfile.open(fileobj=io.BytesIO(tar)) as t:
    for member in t.getmembers():
        if not member.isfile():
            continue
        name, data = member.name, t.extractfile(member).read()
        if EXCLUDE.search(name):
            excluded.append(name)
            continue
        if name.endswith('.rs'):
            text, n = strip_rust(data.decode('utf-8'))
            if n:
                stripped[name], data = n, text.encode('utf-8')
        if name == 'package.json':
            pkg = json.loads(data)
            pkg['scripts'] = {k: v for k, v in pkg.get('scripts', {}).items() if not re.search('test|qa|check', k + v)}
            data = (json.dumps(pkg, indent=2) + '\n').encode()
        if name.endswith(('.md', '.ts')):
            kept = [l for l in data.decode('utf-8').splitlines(True) if not LEAK.search(l)]
            if len(kept) != len(data.decode('utf-8').splitlines()):
                redacted[name] = len(data.decode('utf-8').splitlines()) - len(kept)
                data = ''.join(kept).encode('utf-8')
        dest = os.path.join(out, name)
        os.makedirs(os.path.dirname(dest), exist_ok=True)
        with open(dest, 'wb') as f:
            f.write(data)
        files[name] = hashlib.sha256(data).hexdigest()
snapshot = hashlib.sha256(''.join(f'{files[n]}  {n}\n' for n in sorted(files)).encode()).hexdigest()
print(json.dumps({'revision': rev, 'snapshot_sha256': snapshot, 'files': len(files),
                  'excluded': sorted(excluded), 'rust_test_items_removed': stripped, 'lines_redacted': redacted}, indent=1))
