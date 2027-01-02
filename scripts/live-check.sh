#!/usr/bin/env bash
set -euo pipefail
required=(GTG_LIVE GTG_BOT_TOKEN GTG_API_ID GTG_API_HASH)
for name in "${required[@]}"; do
  if [[ -z "${!name:-}" ]]; then
    printf 'live check skipped: required environment is incomplete\n'
    exit 0
  fi
done
if [[ "${GTG_LIVE}" != "1" ]]; then
  printf 'live check skipped: GTG_LIVE must equal 1\n'
  exit 0
fi
go test -tags=integration -p 1 ./botapi ./runtime ./core ./internal/bootstrap ./client -count=1
