#!/bin/sh
set -eu
root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd -P)
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT HUP INT TERM
repo="$tmp/source with spaces"
mkdir -p "$repo/schema/provenance" "$repo/scripts" "$tmp/cache"
cp "$root/scripts/update-tdlib-runtime.sh" "$root/scripts/tdlib-runtime-proof.py" "$repo/scripts/"
for f in pack_gen.go builtin_api.tl builtin_mtproto.tl builtin_wire.tl builtin_bundle.dat runtime.lock.json; do cp "$root/schema/$f" "$repo/schema/$f"; done
cp "$root/schema/provenance/Version.h" "$repo/schema/provenance/Version.h"
cp "$repo/schema/builtin_api.tl" "$tmp/cache/api.tl"
cp "$repo/schema/builtin_mtproto.tl" "$tmp/cache/mtproto.tl"
cp "$repo/schema/provenance/Version.h" "$tmp/version"
python3 - "$repo/schema/runtime.lock.json" "$tmp/new-lock.json" <<'PY'
import json,sys
from pathlib import Path
src,dst=map(Path,sys.argv[1:]);m=json.loads(src.read_bytes());old=m['commit'];new=('0' if old[0]!='0' else '1')+old[1:];m['commit']=new
for f in m['files'].values(): f['url']=f['url'].replace(old,new)
dst.write_text(json.dumps(m))
PY
update() { sh "$repo/scripts/update-tdlib-runtime.sh" --from-cache "$tmp/cache" "$tmp/new-lock.json" "$tmp/version"; }
digest() { python3 - "$repo/schema" <<'PY'
from pathlib import Path
import hashlib,sys
h=hashlib.sha256()
for p in sorted(Path(sys.argv[1]).rglob('*')):
 if p.is_file(): h.update(p.read_bytes())
print(h.hexdigest())
PY
}
before=$(digest)
update
[ "$(digest)" = "$before" ]
printf 'broken packed file\n' >"$repo/schema/builtin_bundle.dat"
update
[ "$(digest)" = "$before" ]
printf 'corrupt input\n' >>"$tmp/cache/api.tl"
if update; then exit 1; fi
[ "$(digest)" = "$before" ]
cp "$repo/schema/builtin_api.tl" "$tmp/cache/api.tl"
printf '\n// revision A\n' >> "$tmp/cache/api.tl"
mkdir "$tmp/next" "$tmp/bin"
cp "$tmp/cache/api.tl" "$tmp/next/api.tl"
printf '\n// revision B\n' >> "$tmp/next/api.tl"
cp "$tmp/version" "$tmp/next/Version.h"
printf '\n// next header observation\n' >> "$tmp/next/Version.h"
python3 - "$tmp" <<'PYINPUT'
from pathlib import Path
import copy, hashlib, json, sys

root = Path(sys.argv[1])
template = json.loads((root / 'new-lock.json').read_bytes())
prefix = f"// LAYER {template['layer']}\n".encode()
for api, version, lock in [
    ('cache/api.tl', 'version', 'new-lock.json'),
    ('next/api.tl', 'next/Version.h', 'next/lock.json'),
]:
    data = copy.deepcopy(template)
    if lock.startswith('next/'):
        old = data['commit']
        data['commit'] = ('2' if old[0] != '2' else '3') + old[1:]
        for pin in data['files'].values():
            pin['url'] = pin['url'].replace(old, data['commit'])
    raw = (root / api).read_bytes()
    assert raw.startswith(prefix)
    for name, body in [('telegram_api.tl', raw[len(prefix):]), ('Version.h', (root / version).read_bytes())]:
        data['files'][name].update(size=len(body), sha256=hashlib.sha256(body).hexdigest())
    (root / lock).write_text(json.dumps(data))
PYINPUT
cp "$tmp/new-lock.json" "$tmp/wanted-lock.json"
cat > "$tmp/bin/go" <<'PYGOWRAP'
#!/bin/sh
set -eu
cp "$GTG_UPDATE_TEST/next/api.tl" "$GTG_UPDATE_TEST/cache/api.tl"
cp "$GTG_UPDATE_TEST/next/Version.h" "$GTG_UPDATE_TEST/version"
cp "$GTG_UPDATE_TEST/next/lock.json" "$GTG_UPDATE_TEST/new-lock.json"
exec "$REAL_GO" "$@"
PYGOWRAP
chmod +x "$tmp/bin/go"
REAL_GO=$(command -v go)
GTG_UPDATE_TEST=$tmp
export REAL_GO GTG_UPDATE_TEST
PATH="$tmp/bin:$PATH" update
cmp "$tmp/wanted-lock.json" "$repo/schema/runtime.lock.json"
python3 "$root/scripts/tdlib-runtime-proof.py" verify "$repo/schema/runtime.lock.json" "$repo/schema/builtin_api.tl" "$repo/schema/builtin_mtproto.tl" "$repo/schema/provenance/Version.h"
printf '%s\n' 'TDLib offline update: same inputs keep prior pin, derived bytes repaired, rejected inputs leave checkout untouched, and concurrent inputs cannot mix generations'
