#!/usr/bin/env bash
set -euo pipefail

root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"
go run ./cmd/botapigen -fetch -output botapi/spec.json -generated botapi/catalog_generated.go
go test -p 1 ./cmd/botapigen ./botapi -count=1
