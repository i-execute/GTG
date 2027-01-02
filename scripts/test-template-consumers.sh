#!/bin/sh
set -eu
root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd -P)
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT HUP INT TERM
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local
for kind in bot userbot; do
    dir="$root/scripts/external-check/templates/$kind"
    module=$(awk '$1 == "module" { print $2; exit }' "$dir/go.mod")
    test -n "$module"
    mkdir -p "$tmp/$kind consumer/internal"
    cp -R "$dir/internal/rich" "$tmp/$kind consumer/internal/rich"
    cp -R "$dir/internal/schemasource" "$tmp/$kind consumer/internal/schemasource"
    cp "$root/scripts/testdata/template-schema/source_test.go" "$tmp/$kind consumer/internal/schemasource/"
    cp "$root/go.sum" "$tmp/$kind consumer/go.sum"
    (
        cd "$tmp/$kind consumer"
        go mod init "$module"
        go mod edit -require=github.com/i-execute/GTG@v0.0.0 "-replace=github.com/i-execute/GTG=$root"
        actual=$(go list -m -f '{{.Replace.Dir}}' github.com/i-execute/GTG)
        test "$actual" = "$root"
        if [ "$kind" = userbot ]; then
            cp -R "$dir/internal/vault" internal/vault
        fi
        GTG_TEST_SCHEMA_ORIGIN=tdlib go test -p 1 -mod=mod -count=1 ./...
    )
done
