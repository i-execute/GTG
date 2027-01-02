#!/bin/sh
set -eu
case "$#:${1:-}" in
    2:changed|2:stage) tree= ;;
    3:id) tree=$3 ;;
    *) printf 'usage: %s changed|stage KIND, or id KIND GIT_TREE\n' "$0" >&2; exit 2 ;;
esac
action=$1
case "$2" in
    readme) set -- README.md docs/assets/gtg-status.svg ;;
    mtproto) set -- schema/builtin_api.tl schema/builtin_mtproto.tl schema/builtin_bundle.dat schema/runtime.lock.json schema/provenance/Version.h ;;
    botapi) set -- botapi/spec.json botapi/catalog_generated.go botapi/botapi.lock.json botapi/source.html.gz ;;
    *) printf 'unknown snapshot type\n' >&2; exit 2 ;;
esac
cd "$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)"
git ls-files --error-unmatch -- "$@" >/dev/null
for path do
    if [ ! -f "$path" ] || [ -L "$path" ]; then
        printf 'missing or non-regular snapshot file: %s\n' "$path" >&2
        exit 1
    fi
done
case "$action" in
    changed)
        if git diff --quiet HEAD -- "$@"; then
            printf '%s\n' changed=false
        else
            rc=$?
            [ "$rc" = 1 ] || exit "$rc"
            printf '%s\n' changed=true
        fi ;;
    stage) git add -- "$@" ;;
    id)
        git rev-parse --verify "${tree}^{tree}" >/dev/null
        records=$(git ls-tree -r "$tree" -- "$@")
        [ "$(printf '%s\n' "$records" | wc -l)" -eq "$#" ] || exit 1
        printf '%s\n' "$records" | git hash-object --stdin ;;
    *) printf 'unknown snapshot action\n' >&2; exit 2 ;;
esac
