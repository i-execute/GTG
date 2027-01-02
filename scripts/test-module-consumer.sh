#!/bin/sh
set -eu
[ "$#" -le 1 ] || { printf 'usage: %s [git-commit-or-tree]\n' "$0" >&2; exit 2; }
root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd -P)
tree=$(git -C "$root" rev-parse --verify "${1:-HEAD}^{tree}")
module=github.com/i-execute/GTG
tag=v0.0.0-gtgcheck
cache=$(go env GOMODCACHE)
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT HUP INT TERM
export GOFLAGS=-modcacherw GOWORK=off GOTOOLCHAIN=local GIT_ALLOW_PROTOCOL=file GIT_TERMINAL_PROMPT=0 GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
mkdir -p "$tmp/module" "$tmp/go-cache"
git init --bare -q "$tmp/origin.git"
git -C "$root" rev-parse --path-format=absolute --git-path objects > "$tmp/origin.git/objects/info/alternates"
commit=$(git -C "$tmp/origin.git" -c user.name=Fixture -c user.email=fixture@example.invalid -c commit.gpgsign=false commit-tree "$tree" -m 'Local module packaging test')
git -C "$tmp/origin.git" update-ref "refs/tags/$tag" "$commit"
url() { python3 -c 'from pathlib import Path; import sys; print(Path(sys.argv[1]).resolve().as_uri())' "$1"; }
export GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0="url.$(url "$tmp/origin.git").insteadOf" GIT_CONFIG_VALUE_0="https://$module"
export GOMODCACHE="$tmp/go-cache" GONOSUMDB="$module" GONOPROXY="$module" GOVCS="$module:git,*:off" GOSUMDB=off GOPROXY="$(url "$cache/cache/download")" GTG_SCHEMA_REFRESH_DISABLE=1
cd "$tmp/module"
go mod init example.invalid/standalone
go mod edit "-require=$module@$tag"
git -C "$root" show "$tree:go.sum" >go.sum
git -C "$root" show "$tree:scripts/testdata/release-consumer/main.go" >main.go
go mod download -json "$module@$tag" > "$tmp/module.json"
python3 -I - "$tmp/module.json" "$commit" <<'PY'
import json,sys,zipfile
from pathlib import Path
m=json.loads(Path(sys.argv[1]).read_bytes()); assert m['Origin']['Hash']==sys.argv[2] and m['Sum'].startswith('h1:');
with zipfile.ZipFile(m['Zip']) as z:
    files={p.split('/',3)[-1] for p in z.namelist()}; assert 'schema/builtin_bundle.dat' in files and 'botapi/catalog_generated.go' in files
    assert not any(p.startswith(('scripts/external-check/templates/bot/', 'scripts/external-check/templates/userbot/', '.git/')) for p in files)
    for needed in ('botapi/spec.json','botapi/source.html.gz','schema/runtime.lock.json','schema/provenance/Version.h','schema/provenance/LICENSE_1_0.txt'):
        assert needed in files, 'native Go module missing required metadata: '+needed
print('native Go module ZIP:',m['Sum'])
PY
go build -buildvcs=false -p 1 -mod=mod -o "$tmp/consumer" .
git -C "$root" show "$tree:botapi/source.html.gz" >"$tmp/reference-page.gz"
python3 -I - "$tmp" <<'PY'
from pathlib import Path
import gzip,hashlib,json,struct,sys,uuid,zlib
p=Path(sys.argv[1]); binary=(p/'consumer').read_bytes(); (p/'binary.sha256').write_text(hashlib.sha256(binary).hexdigest());
source=gzip.decompress((p/'reference-page.gz').read_bytes()).decode(); assert source.count('</body>')==1
for i in (1,2):
    n=uuid.uuid4().hex; ctor='qaValue'+n;method='qa.read'+n; bot='getItem'+n; value='local '+str(i)
    decl=ctor+' value:string = QaValue'; fn=method+' value:string = QaValue'; cid=zlib.crc32(decl.encode());mid=zlib.crc32(fn.encode());
    def wire(k):
        data=value.encode();raw=bytes([len(data)])+data;return (struct.pack('<I',k)+raw+b'\0'*(-len(raw)%4)).hex()
    spec={'source_url':'https://core.telegram.org/bots/api','sha256':'a'*64,'revision':'local','types':[{'name':'Result','fields':[]}],'methods':[{'name':bot,'parameters':[{'name':'note','type':'String','optional':False}]}]}
    entry='<h4><a name="'+bot.lower()+'"></a>'+bot+'</h4><table><tr><th>Parameter</th><th>Type</th><th>Required</th><th>Description</th></tr><tr><td>note</td><td>String</td><td>Yes</td><td>Value</td></tr></table>'
    page=source.replace('</body>',entry+'</body>',1) if i==2 else ''
    assert all(x.encode() not in binary for x in (ctor,method,bot)); scenario=dict(TL=f'{ctor}#{cid:08x} value:string = QaValue;\n---functions---\n{method}#{mid:08x} value:string = QaValue;\n',Constructor=ctor,Method=method,Value=value,Wire=wire(cid),MethodWire=wire(mid),BotMethod=bot,Catalog=spec,SourcePage=page)
    (p/f'phase{i}.json').write_text(json.dumps(scenario))
PY
"$tmp/consumer" "$tmp/phase1.json" "$tmp/phase2.json"
python3 -I - "$tmp" "$tree" <<'PY'
from pathlib import Path
import hashlib,sys
p=Path(sys.argv[1]);sha=hashlib.sha256((p/'consumer').read_bytes()).hexdigest();assert sha==(p/'binary.sha256').read_text();print('unchanged binary:',sha,'tree:',sys.argv[2]);
PY
