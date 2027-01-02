#!/bin/sh
set -eu
root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd -P)
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT HUP INT TERM
proof=$root/scripts/tdlib-runtime-proof.py
lock=$root/schema/runtime.lock.json
api=$root/schema/builtin_api.tl
mt=$root/schema/builtin_mtproto.tl
version=$root/schema/provenance/Version.h
python3 "$proof" verify "$lock" "$api" "$mt" "$version"
python3 "$proof" no-downgrade "$lock" "$api"
for field in api mt version; do
  case $field in
    api) cp "$api" "$tmp/corrupt"; a=$tmp/corrupt; b=$mt; c=$version ;;
    mt) cp "$mt" "$tmp/corrupt"; a=$api; b=$tmp/corrupt; c=$version ;;
    version) cp "$version" "$tmp/corrupt"; a=$api; b=$mt; c=$tmp/corrupt ;;
  esac
  printf '\n' >>"$tmp/corrupt"
  if python3 "$proof" verify "$lock" "$a" "$b" "$c" >/dev/null 2>&1; then exit 1; fi
done
python3 - "$lock" "$tmp" <<'PY'
from copy import deepcopy
import json,sys
from pathlib import Path
base=json.loads(Path(sys.argv[1]).read_bytes()); dest=Path(sys.argv[2])
for mode in ('host','path','sha','size','missing','layer','commit','duplicate'):
    data=deepcopy(base); f=data['files']['Version.h'];
    if mode=='host': f['url']=f['url'].replace('raw.githubusercontent.com','example.invalid')
    if mode=='path': f['url']=f['url'].replace('Version.h','Other.h')
    if mode=='sha': f['sha256']='x'*64
    if mode=='size': f['size']+=1
    if mode=='missing': del data['files']['mtproto_api.tl']
    if mode=='layer': data['layer']+=1
    if mode=='commit': data['commit']='a'*40
    text=json.dumps(data)
    if mode=='duplicate':text=text.replace('{','{"layer":1,',1)
    (dest/(mode+'.json')).write_text(text)
(dest/'higher.tl').write_text('// LAYER '+str(base['layer']+1)+'\n')
PY
for alt in "$tmp"/*.json; do
  if python3 "$proof" verify "$alt" "$api" "$mt" "$version" >/dev/null 2>&1; then exit 1; fi
done
if python3 "$proof" no-downgrade "$lock" "$tmp/higher.tl" >/dev/null 2>&1; then exit 1; fi
python3 - "$root" <<'PYCASES'
import copy
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile

root = Path(sys.argv[1])
proof = root / 'scripts/tdlib-runtime-proof.py'
schema = root / 'schema'
original = json.loads((schema / 'runtime.lock.json').read_bytes())
api = (schema / 'builtin_api.tl').read_bytes()
version = (schema / 'provenance/Version.h').read_bytes()
mt = schema / 'builtin_mtproto.tl'
layer = original['layer']
prefix = f'// LAYER {layer}\n'.encode()
declaration = f'constexpr int32 MTPROTO_LAYER = {layer};'.encode()
assert api.startswith(prefix)
cases = [
    ('comment-only', False, api, b'/*\n' + declaration + b'\n*/'),
    ('quoted-only', False, api, b'const char *demo = "' + declaration + b'";'),
    ('comment-and-constant', True, api, b'/*\nconstexpr int32 MTPROTO_LAYER = 7;\n*/\n' + declaration),
    ('decimal-macro', True, api, f'#define MTPROTO_LAYER {layer}\n'.encode()),
    ('octal-macro', False, api, b'#define MTPROTO_LAYER 0356'),
    ('conflicting-declarations', False, api, declaration + b'\n#define MTPROTO_LAYER 1'),
    ('conflicting-api-marker', False, prefix + b'// LAYER 17\n' + api[len(prefix):], version),
    ('equivalent-duplicate', True, prefix + api, version),
    ('ignored-block-comment', True, prefix + b'/*\n// LAYER 2\n*/\n' + api[len(prefix):], version),
]
with tempfile.TemporaryDirectory() as tmp:
    lock, source, header = [Path(tmp) / s for s in ('lock.json', 'api.tl', 'Version.h')]
    for name, expected, normalized, cxx in cases:
        manifest = copy.deepcopy(original)
        for key, data in [('telegram_api.tl', normalized[len(prefix):]), ('Version.h', cxx)]:
            manifest['files'][key].update(size=len(data), sha256=hashlib.sha256(data).hexdigest())
        lock.write_text(json.dumps(manifest))
        source.write_bytes(normalized)
        header.write_bytes(cxx)
        commands = [('verify', lock, source, mt, header)]
        if name in ('equivalent-duplicate', 'ignored-block-comment'):
            commands.append(('no-downgrade', lock, source))
        for command in commands:
            result = subprocess.run([sys.executable, proof, *command], capture_output=True, text=True)
            if (result.returncode == 0) != expected:
                sys.exit(f'{name} {command[0]} returned {result.returncode}: {result.stderr}')

PYCASES
printf '%s\n' 'offline TDLib proof: all three raw pins, layer semantics and cache markers checked'
