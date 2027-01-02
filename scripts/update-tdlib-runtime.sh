#!/bin/sh
set -eu
root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd -P)
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT HUP INT TERM
proof=$root/scripts/tdlib-runtime-proof.py
case "$#:${1:-}" in
  0:|1:*)
    rev=${1:-latest}; cd "$root"; cache=$tmp/cache; lock=$tmp/runtime.lock.json; version=$tmp/Version.h
    go run ./cmd/gtg schema fetch -source tdlib -revision "$rev" -cache "$cache" -lock "$lock" -timeout 120s
    url=$(python3 "$proof" version-url "$lock")
    curl --fail --silent --show-error --location --proto '=https' --proto-redir '=https' --retry 2 --max-time 60 "$url" -o "$version"
    ;;
  4:--from-cache) cache=$2; lock=$3; version=$4 ;;
  *) printf 'usage: %s [latest|COMMIT] | --from-cache CACHE LOCK VERSION_H\n' "$0" >&2; exit 2 ;;
esac
repo=$root/schema
mkdir "$tmp/stage"
cp "$cache/api.tl" "$tmp/stage/builtin_api.tl"
cp "$cache/mtproto.tl" "$tmp/stage/builtin_mtproto.tl"
cp "$version" "$tmp/stage/Version.h"
cp "$lock" "$tmp/stage/runtime.lock.json"
cp "$repo/builtin_wire.tl" "$tmp/stage/builtin_wire.tl"
lock=$tmp/stage/runtime.lock.json
version=$tmp/stage/Version.h
python3 "$proof" verify "$lock" "$tmp/stage/builtin_api.tl" "$tmp/stage/builtin_mtproto.tl" "$version"
python3 "$proof" no-downgrade "$lock" "$repo/builtin_api.tl"
(cd "$tmp/stage" && GOWORK=off go run "$repo/pack_gen.go")
if cmp -s "$repo/builtin_api.tl" "$tmp/stage/builtin_api.tl" && cmp -s "$repo/builtin_mtproto.tl" "$tmp/stage/builtin_mtproto.tl" && python3 "$proof" verify "$repo/runtime.lock.json" "$repo/builtin_api.tl" "$repo/builtin_mtproto.tl" "$repo/provenance/Version.h" >/dev/null 2>&1; then
  if ! cmp -s "$tmp/stage/builtin_bundle.dat" "$repo/builtin_bundle.dat"; then
    cp "$tmp/stage/builtin_bundle.dat" "$repo/builtin_bundle.dat"
  fi
  printf '%s\n' 'unchanged upstream bytes; preserving verified original TDLib pin'
  exit 0
fi
mkdir -p "$repo/provenance"
cp "$tmp/stage/builtin_api.tl" "$tmp/stage/builtin_mtproto.tl" "$tmp/stage/builtin_bundle.dat" "$repo/"
cp "$version" "$repo/provenance/Version.h"
cp "$lock" "$repo/runtime.lock.json"
python3 "$proof" verify "$repo/runtime.lock.json" "$repo/builtin_api.tl" "$repo/builtin_mtproto.tl" "$repo/provenance/Version.h"
