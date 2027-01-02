#!/bin/sh
# Local-only clean-room sanity check. NOT for CI. NOT to be run in networked CI.
# Compares identifiers and string literals found in a local reference checkout
# against the GTG tree. The allowlist holds facts about Telegram (schema TL
# names/methods, Bot API spec keys and values) and the Go language. Anything
# else that collides is printed and fails the check.
#
# Usage: REFERENCE_PATH=/path/to/reference-checkout sh scripts/clean-room-check.sh
set -eu
GY=${REFERENCE_PATH:-}
[ -n "$GY" ] || { echo "REFERENCE_PATH required" >&2; exit 2; }
ROOT=$(git rev-parse --show-toplevel)
[ -d "$GY" ] || { echo "clean-room-check: set REFERENCE_PATH to a reference source checkout" >&2; exit 2; }
TMP=$(mktemp -d); trap 'rm -rf "$TMP"' EXIT

python3 - "$GY" "$ROOT" "$TMP" <<'PY'
import os, re, sys, json, subprocess
gy_root, root, tmp = sys.argv[1:4]

ident = re.compile(r'\b[A-Za-z_][A-Za-z0-9_]{4,}\b')
strlit = re.compile(r'"(?:[^"\\\n]|\\.){6,160}"')

gg_ids, gg_strs = set(), set()
files_read = 0
for base, dirs, files in os.walk(gy_root):
    dirs[:] = [d for d in dirs if d not in ('.git', 'venv', 'node_modules', 'target')]
    for f in files:
        if f.endswith(('.py', '.pyi', '.rs')):
            files_read += 1
            p = os.path.join(base, f)
            try:
                text = open(p, encoding='utf-8', errors='ignore').read()
            except OSError:
                continue
            gg_ids.update(m.group(0).lower() for m in ident.finditer(text))
            gg_strs.update(m.group(0)[1:-1].lower() for m in strlit.finditer(text))

allow = set()

def add_tokens(text):
    allow.update(t.lower() for t in re.findall(r'[A-Za-z][A-Za-z0-9_]{2,}', text))

for d in [os.path.join(root, 'schema', 'testdata'), os.path.join(root, 'tl'), os.path.join(root, 'schema')]:
    for base, dirs, files in os.walk(d):
        for f in files:
            if f.endswith(('.tl', '.lock.json')):
                try:
                    add_tokens(open(os.path.join(base, f), encoding='utf-8', errors='ignore').read())
                except OSError:
                    pass

spec = os.path.join(root, 'botapi', 'spec.json')
if os.path.exists(spec):
    try:
        data = json.load(open(spec, encoding='utf-8'))
        def walk(o, depth=0):
            if depth > 12:
                return
            if isinstance(o, dict):
                for k, v in o.items():
                    add_tokens(k)
                    walk(v, depth + 1)
            elif isinstance(o, list):
                for v in o[:4000]:
                    walk(v, depth + 1)
            elif isinstance(o, str):
                add_tokens(o)
        walk(data)
    except Exception:
        pass

EXTRA = os.environ.get('REFERENCE_ALLOW_EXTRA', '/home/user/private/reference-allow-reviewed.txt')
extra = 0
if os.path.isfile(EXTRA):
    for line in open(EXTRA, encoding='utf-8'):
        line = line.rstrip('\n\r').lower()
        if line and not line.startswith('#'):
            allow.add(line)
            extra += 1
print("extra allowlist (private): %d entries" % extra)

GO_KEYWORDS = set("break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var true false nil iota".split())
GO_BUILTINS = set("append cap clear close complex copy delete imag len make max min new panic print println real recover bool byte rune int int8 int16 int32 int64 uint uint8 uint16 uint32 uint64 float32 float64 string error any comparable python3 python".split())
GENERIC = set("aes ige gcm sha sha256 gost checksum hmac kdf iv key nonce salt cipher tag encrypt decrypt checksum digest padding pkcs http https tcp udp websocket ws url uri host port proxy mtproto json".split())
allow |= GO_KEYWORDS | GO_BUILTINS | GENERIC

ours = subprocess.check_output(['git', 'ls-files'], cwd=root).decode().splitlines()
ours_text = []
for f in ours:
    if f.endswith(('.go', '.md', '.sh', '.yml', '.txt', '.json', '.csv')):
        if f.endswith('clean-room-check.sh'):
            continue  # the checker is a python-machinery tool, not library code
        try:
            ours_text.append(open(os.path.join(root, f), encoding='utf-8', errors='ignore').read())
        except OSError:
            pass
ours_blob = '\n'.join(ours_text).lower()
our_ids = set(m.group(0) for m in ident.finditer(ours_blob))
our_strs = set(m.group(0)[1:-1].lower() for m in strlit.finditer(ours_blob))

# a string built from allowed dotted TL method/constructor path (e.g. account.resetpassword) is a fact
def dotted_ok(s):
    parts = s.split('.')
    return len(parts) >= 2 and all(p in allow or p.isdigit() for p in parts)

hit_ids = sorted(i for i in (gg_ids & our_ids) if i not in allow)
hit_strs = sorted(s for s in (gg_strs & our_strs) if s not in allow and not dotted_ok(s))

print("reference sources read: %d files" % files_read)
print("reference identifiers: %d, string literals: %d" % (len(gg_ids), len(gg_strs)))
print("allowlist (facts/schema/go): %d" % len(allow))
print("non-allowlisted identifier collisions: %d" % len(hit_ids))
for h in hit_ids:
    print("  id:", h)
print("non-allowlisted string-literal collisions: %d" % len(hit_strs))
for h in hit_strs:
    print("  str:", h)
sys.exit(1 if (hit_ids or hit_strs) else 0)
PY
