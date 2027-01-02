#!/bin/sh
set -eu
cd "$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd -P)"
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT HUP INT TERM
case "${1:-}" in
    mtproto)
        sh scripts/test-tdlib-runtime-proof.sh
        cp schema/builtin_bundle.dat "$tmp/bundle"
        go generate ./schema
        cmp "$tmp/bundle" schema/builtin_bundle.dat ;;
    botapi)
        for f in spec.json catalog_generated.go botapi.lock.json source.html.gz; do cp "botapi/$f" "$tmp/$f"; done
        go run ./cmd/botapigen -from-snapshot
        for f in spec.json catalog_generated.go botapi.lock.json source.html.gz; do cmp "$tmp/$f" "botapi/$f"; done ;;
    *) exit 2 ;;
esac
