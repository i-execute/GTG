#!/usr/bin/env bash
set -euo pipefail

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"
[ "$(go run ./examples/packet)" = "128" ]
[ "$(go run ./examples/vault)" = "1" ]
[ "$(go run ./examples/local-fake)" = "local fake exchange ok" ]
[ ! -e session.vault ]
[ ! -e session.vault.lock ]
