#!/bin/sh
set -eu
{ [ "$#" -eq 1 ] || [ "$#" -eq 2 ]; } || { printf 'usage: %s pinned|checkout [source-root]\n' "$0" >&2; exit 2; }
mode=$1
case "$mode" in pinned|checkout) ;; *) exit 2 ;; esac
root=$(CDPATH='' cd -- "${2:-$(dirname -- "$0")/..}" && pwd -P)
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT HUP INT TERM
export GOWORK=off GOTOOLCHAIN=local
for kind in bot userbot; do
    dir="$root/scripts/external-check/templates/$kind"
    modulefile="$tmp/$kind.mod"
    cp "$dir/go.mod" "$modulefile"
    cp "$dir/go.sum" "$tmp/$kind.sum"
    (
        cd "$dir"
        if [ "$mode" = checkout ]; then
            go mod edit "-modfile=$modulefile" "-replace=github.com/i-execute/GTG=$root"
        fi
        go build -p 1 -buildvcs=false -mod=mod "-modfile=$modulefile" -o "$tmp/$kind" "./cmd/$kind"
        go mod verify "-modfile=$modulefile"
        actual=$(go list -mod=mod "-modfile=$modulefile" -m -f '{{if .Replace}}{{.Replace.Dir}}{{else}}{{.Version}}{{end}}' github.com/i-execute/GTG)
        if [ "$mode" = checkout ]; then
            [ "$actual" = "$root" ]
        else
            [ "$actual" = "$(awk '$1 == "github.com/i-execute/GTG" {print $2; exit}' "$dir/go.mod")" ]
        fi
        GTG_RELEASECHECK_MODFILE="$modulefile" go test -buildvcs=false -p 1 -count=1 -mod=readonly "-modfile=$modulefile" ./internal/releasecheck
        printf '%s: full executable and release packaging checks used %s; bot not started\n' "$kind" "$actual"
    )
done
