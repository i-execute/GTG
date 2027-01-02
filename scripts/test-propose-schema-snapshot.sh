#!/bin/sh
set -eu
root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd -P)
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT HUP INT TERM
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 GIT_ALLOW_PROTOCOL=file
export TEST_PR_STATE="$tmp/pr" TEST_PR_CALLS="$tmp/calls"
mkdir -p "$tmp/bin" "$tmp/repo/scripts" "$tmp/repo/schema/provenance" "$tmp/repo/botapi"
cat > "$tmp/bin/gh" <<'STUB'
#!/bin/sh
set -eu
case "$1:$2" in
    pr:list) [ ! -f "$TEST_PR_STATE" ] || cat "$TEST_PR_STATE" ;;
    pr:create) printf 'created\n' >>"$TEST_PR_CALLS"; [ "${TEST_PR_FAILURE:-0}" = 0 ] || exit 9; printf '42' >"$TEST_PR_STATE" ;;
    *) exit 2 ;;
esac
STUB
chmod +x "$tmp/bin/gh"
export PATH="$tmp/bin:$PATH"
git init -q --bare "$tmp/remote.git"
cd "$tmp/repo"
git init -q -b main
git config user.name Fixture; git config user.email fixture@example.invalid
git remote add origin "file://$tmp/remote.git"
mkdir -p docs/assets
cp "$root/scripts/schema-snapshot-files.sh" "$root/scripts/propose-schema-snapshot.sh" scripts/
for f in schema/builtin_api.tl schema/builtin_mtproto.tl schema/builtin_bundle.dat schema/runtime.lock.json schema/provenance/Version.h botapi/spec.json botapi/catalog_generated.go botapi/botapi.lock.json botapi/source.html.gz README.md docs/assets/gtg-status.svg unrelated; do
    printf 'base\n' >"$f"
done
git add -f .; git -c commit.gpgsign=false commit -qm base
initial=$(git rev-parse HEAD); initial_index=$(git write-tree)
run() { sh scripts/propose-schema-snapshot.sh "$1"; }
refs() { git --git-dir="$tmp/remote.git" for-each-ref --format='%(refname)' refs/heads/; }
run mtproto; [ -z "$(refs)" ]
printf 'dirty\n' >unrelated; git add unrelated
if run botapi; then exit 1; fi
git restore --staged -- unrelated
printf 'changed\n' >schema/builtin_api.tl
code=0; TEST_PR_FAILURE=1 run mtproto || code=$?
[ "$code" = 9 ]
[ "$(git rev-parse HEAD)" = "$initial" ]
[ "$(git write-tree)" = "$initial_index" ]
ref=$(refs); case "$ref" in refs/heads/schema-refresh/mtproto-*) ;; *) exit 1 ;; esac
commit=$(git --git-dir="$tmp/remote.git" rev-parse "$ref")
[ "$(git --git-dir="$tmp/remote.git" diff-tree --name-only -r "$commit" | tail -1)" = schema/builtin_api.tl ]
[ "$(git --git-dir="$tmp/remote.git" show "$commit:unrelated")" = base ]
run mtproto; [ "$commit" = "$(git --git-dir="$tmp/remote.git" rev-parse "$ref")" ]
run mtproto; [ "$(wc -l <"$TEST_PR_CALLS")" -eq 2 ]
mv "$TEST_PR_STATE" "$tmp/saved-pr"
git --git-dir="$tmp/remote.git" update-ref "$ref" "$initial"
if run mtproto; then exit 1; fi
[ "$(wc -l <"$TEST_PR_CALLS")" -eq 2 ]
printf 'bot-changed\n' >botapi/spec.json; run botapi
[ "$(refs | wc -l)" -eq 2 ]
[ "$(wc -l <"$TEST_PR_CALLS")" -eq 3 ]
[ "$(git rev-parse HEAD)" = "$initial" ]
[ "$(git write-tree)" = "$initial_index" ]
rm -f "$TEST_PR_STATE"
printf 'rendered\n' >README.md
printf '<svg/>\n' >docs/assets/gtg-status.svg
run readme
readme_ref=$(refs | grep 'refs/heads/readme-refresh/readme-')
[ "$(git --git-dir="$tmp/remote.git" diff-tree --no-commit-id --name-only -r "$readme_ref")" = "$(printf 'README.md\ndocs/assets/gtg-status.svg')" ]
[ "$(git --git-dir="$tmp/remote.git" show "$readme_ref:botapi/spec.json")" = base ]
[ "$(git --git-dir="$tmp/remote.git" show "$readme_ref:unrelated")" = base ]
run readme
[ "$(refs | wc -l)" -eq 3 ]
[ "$(wc -l <"$TEST_PR_CALLS")" -eq 4 ]
printf '%s\n' 'snapshot PR: local origin only, idempotent retry, conflicting branch rejected, caller HEAD and index unchanged'
