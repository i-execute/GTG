#!/usr/bin/env bash
set -euo pipefail

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"
packet=$(go run ./examples/packet)
case "$packet" in
  ''|*[!0-9]*) exit 1 ;;
esac
[ "$packet" -ge 56 ]
[ "$(go run ./examples/vault)" = "1" ]
[ "$(go run ./examples/local-fake)" = "local fake exchange ok" ]
[ "$(go run ./examples/echo-bot)" = "echo bot ok" ]
[ "$(go run ./examples/inline)" = "inline ok" ]
[ "$(go run ./examples/callback)" = "callback ok" ]
[ "$(go run ./examples/files)" = "files ok" ]
[ "$(go run ./examples/mtproxy)" = "mtproxy ok" ]
[ "$(go run ./examples/user-session)" = "user session ok" ]
[ "$(go run ./examples/fsm)" = "fsm ok" ]
[ "$(go run ./examples/webhook)" = "webhook ok" ]
[ ! -e session.vault ]
[ ! -e session.vault.lock ]
