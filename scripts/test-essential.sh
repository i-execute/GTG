#!/bin/sh
set -eu
cd "$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)"
case "$#:$*" in
    0:) exec go test -p 1 -count=1 ./... ;;
    1:-race) exec go test -race -p 1 -count=1 ./... ;;
    *) printf 'usage: %s [-race]\n' "$0" >&2; exit 2 ;;
esac
