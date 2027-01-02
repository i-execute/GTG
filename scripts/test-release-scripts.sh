#!/bin/sh
set -eu
root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT HUP INT TERM
fixture="$tmp/project with spaces"
mkdir -p "$fixture/scripts" "$fixture/pkg/testdata" "$tmp/bin" "$tmp/runtime" "$tmp/vault-workdir"
cp "$root/scripts/restore-tests.sh" "$root/scripts/strip-tests.sh" "$root/scripts/test-essential.sh" "$fixture/scripts/"
cd "$fixture"
git init -q
printf 'canonical\n' >gtg_test.go
printf 'fixture\n' >pkg/testdata/record
printf '%s\n' gtg_test.go pkg/testdata/record tests-manifest.txt >tests-manifest.txt
git add -f .
printf 'uncommitted edit\n' >gtg_test.go
before=$(git diff | git hash-object --stdin)
sh scripts/restore-tests.sh
sh scripts/strip-tests.sh
[ "$(git diff | git hash-object --stdin)" = "$before" ]
[ -f tests-manifest.txt ]
mv pkg/testdata/record "$tmp/saved"
if sh scripts/restore-tests.sh; then exit 1; fi
mv "$tmp/saved" pkg/testdata/record
mv .git "$tmp/fixture-git"
sh scripts/restore-tests.sh
cat >"$tmp/bin/go" <<'END'
#!/bin/sh
printf '%s\n' "$@" >"$QA_ARGS"
exit "${QA_STATUS:-0}"
END
chmod +x "$tmp/bin/go"
QA_ARGS="$tmp/go-args"
export QA_ARGS
PATH="$tmp/bin:$PATH" sh scripts/test-essential.sh
printf '%s\n' test -p 1 -count=1 ./... >"$tmp/expect"
cmp "$tmp/expect" "$QA_ARGS"
PATH="$tmp/bin:$PATH" sh scripts/test-essential.sh -race
printf '%s\n' test -race -p 1 -count=1 ./... >"$tmp/expect"
cmp "$tmp/expect" "$QA_ARGS"
status=0
QA_STATUS=18 PATH="$tmp/bin:$PATH" sh scripts/test-essential.sh || status=$?
[ "$status" = 18 ]
status=0
PATH="$tmp/bin:$PATH" sh scripts/test-essential.sh --invalid || status=$?
[ "$status" = 2 ]
cd "$root"
go build -o "$tmp/vault-example" ./examples/vault
cd "$tmp/vault-workdir"
printf 'existing vault\n' >session.vault
printf 'existing lock\n' >session.vault.lock
cp session.vault "$tmp/original-vault"
cp session.vault.lock "$tmp/original-lock"
[ "$(TMPDIR="$tmp/runtime" "$tmp/vault-example")" = 1 ]
cmp session.vault "$tmp/original-vault"
cmp session.vault.lock "$tmp/original-lock"
[ -z "$(ls -A "$tmp/runtime")" ]
printf '%s\n' 'release scripts: safety and dispatch checks passed'
