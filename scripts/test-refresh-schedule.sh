#!/bin/sh
set -eu
cd "$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd -P)"
python3 -I - <<'PY'
from pathlib import Path
import re
root=Path('.github/workflows')
jobs={p.stem:p.read_text() for p in root.iterdir() if p.suffix in ('.yml','.yaml')}
assert set(jobs)=={'schema-update','botapi-update','readme'}
for name,kind,cron,refresh in (('schema-update','mtproto','17 4 * * *','scripts/update-tdlib-runtime.sh'),('botapi-update','botapi','17 7 * * *','scripts/update-botapi.sh')):
    body=jobs[name]
    assert re.findall(r"^\s*- cron: ['\"]([^'\"]+)['\"]$",body,re.M)==[cron]
    gates=(refresh,'scripts/verify-generated-snapshot.sh '+kind,'scripts/schema-snapshot-files.sh changed '+kind,'go test -p 1 -count=1 ./...','go vet -p 1 ./...','scripts/check-source-only.py','scripts/propose-schema-snapshot.sh '+kind)
    positions=[body.index(x) for x in gates]
    assert positions==sorted(positions) and body.count("if: steps.diff.outputs.changed == 'true'")==2
body=jobs['readme']
assert 'schedule:' not in body and 'branches: [main]' in body
for rel in ['README.md','docs/assets/gtg-status.svg','schema/runtime.lock.json','botapi/spec.json','botapi/botapi.lock.json','scripts/render-readme.mjs','scripts/test-render-readme.mjs']:
    assert f"'{rel}'" in body
gate=['node --test scripts/test-render-readme.mjs','node scripts/render-readme.mjs\n','node scripts/render-readme.mjs --check','schema-snapshot-files.sh changed readme','propose-schema-snapshot.sh readme']
assert [body.index(x) for x in gate]==sorted(body.index(x) for x in gate)
for body in jobs.values():
    assert 'workflow_dispatch:' in body and "github.ref == 'refs/heads/main'" in body and 'pull_request_target:' not in body
    assert not re.search(r'gh release (?:create|upload)|/action-gh-release@|/upload-release-asset@',body)
print('Exactly two daily snapshot jobs and one input-triggered README renderer; validation precedes each proposal.')
PY
