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
[ ! -e session.vault ]
[ ! -e session.vault.lock ]
