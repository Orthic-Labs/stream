"""List every tool input of an agent transcript that names a path outside the blind folder. argv: transcript"""
import json,re,sys
n=0
for l in open(sys.argv[1],encoding='utf-8'):
    try: m=json.loads(l).get('message',{})
    except Exception: continue
    c=m.get('content')
    if not isinstance(c,list): continue
    for b in c:
        if b.get('type')=='tool_use':
            n+=1; s=json.dumps(b['input'])
            paths=[p for p in re.findall(r'(?:[A-Za-z]:[\\/]+|/[a-z]/)[^\s"\'`;|)]+',s)]
            bad=[p for p in paths if 'stream-blind2' not in p and 'pulse' not in p.lower()]
            if bad or re.search(r'git (log|show)|\.\./\.\./\.\.',s): print(b['name'],bad[:4],s[:200])
print('tool calls',n)
