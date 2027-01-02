#!/usr/bin/env bash
set -euo pipefail

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"
export GTG_SCHEMA_REFRESH_DISABLE=1
packet=$(go run ./examples/packet)
case "$packet" in
  ''|*[!0-9]*)
    printf 'check-examples: unexpected packet length: %s\n' "$packet" >&2
    exit 1
    ;;
esac
# examples/packet seals a 32-byte payload; OpenInPlace strips the 24-byte outer header
# and returns plaintext + random 16..64-byte MTProto 2.0 padding (48, 64, 80, or 96 bytes).
if [ "$packet" -lt 48 ] || [ $((packet % 16)) -ne 0 ]; then
  printf 'check-examples: invalid decrypted packet length: %s (expected >=48 and multiple of 16)\n' "$packet" >&2
  exit 1
fi
[ "$(go run ./examples/vault)" = "1" ]
[ "$(go run ./examples/local-fake)" = "local fake exchange ok" ]
[ "$(go run ./examples/echo-bot)" = "echo bot ok" ]
[ "$(go run ./examples/media-bot)" = "media bot ok" ]
[ "$(go run ./examples/inline)" = "inline ok" ]
[ "$(go run ./examples/callback)" = "callback ok" ]
[ "$(go run ./examples/files)" = "files ok" ]
[ "$(go run ./examples/mtproxy)" = "mtproxy ok" ]
[ "$(go run ./examples/user-session)" = "user session ok" ]
[ "$(go run ./examples/fsm)" = "fsm ok" ]
[ "$(go run ./examples/webhook)" = "webhook ok" ]
printf '%s\n' '{"op":"status"}' | go run ./examples/schema-inspect | python3 -I -c 'import json,sys; r=json.load(sys.stdin); assert r["layer"]>0 and r["bot_methods"]>100'
