#!/bin/sh
set -eu
root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT HUP INT TERM
mkdir -p "$tmp/repo with spaces/scripts" "$tmp/repo with spaces/schema/provenance" "$tmp/repo with spaces/botapi"
cd "$tmp/repo with spaces"
cp "$root/scripts/schema-snapshot-files.sh" scripts/
git init -q
mt='schema/builtin_api.tl schema/builtin_mtproto.tl schema/builtin_bundle.dat schema/runtime.lock.json schema/provenance/Version.h'
api='botapi/spec.json botapi/catalog_generated.go botapi/botapi.lock.json botapi/source.html.gz'
for f in $mt $api unrelated; do printf 'initial\n' >"$f"; done
git add -f .
git -c user.name=Fixture -c user.email=fixture@example.invalid -c commit.gpgsign=false commit -qm fixture
for kind in mtproto botapi; do
    case "$kind" in mtproto) files=$mt; other=botapi ;; *) files=$api; other=mtproto ;; esac
    [ "$(sh scripts/schema-snapshot-files.sh changed "$kind")" = changed=false ]
    for f in $files; do
        printf 'revision\n' >"$f"
        [ "$(sh scripts/schema-snapshot-files.sh changed "$kind")" = changed=true ]
        [ "$(sh scripts/schema-snapshot-files.sh changed "$other")" = changed=false ]
        sh scripts/schema-snapshot-files.sh stage "$kind"
        [ "$(git diff --cached --name-only)" = "$f" ]
        git restore --source=HEAD --staged --worktree -- "$f"
    done
    printf 'untouched\n' >unrelated
    sh scripts/schema-snapshot-files.sh stage "$kind"
    [ -z "$(git diff --cached --name-only)" ]
done
mv schema/builtin_bundle.dat "$tmp/saved-bundle"
sh scripts/schema-snapshot-files.sh stage mtproto >/dev/null 2>&1 && exit 1
[ -z "$(git diff --cached --name-only)" ]
mv "$tmp/saved-bundle" schema/builtin_bundle.dat
sh scripts/schema-snapshot-files.sh changed missing >/dev/null 2>&1 && exit 1
sh scripts/schema-snapshot-files.sh wrong mtproto >/dev/null 2>&1 && exit 1
mv .git "$tmp/saved-git"
sh scripts/schema-snapshot-files.sh changed botapi >/dev/null 2>&1 && exit 1
printf '%s\n' 'snapshot path isolation: all inputs and outputs round-trip'
