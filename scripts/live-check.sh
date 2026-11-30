#!/usr/bin/env bash
set -euo pipefail
required=(GTG_BOT_TOKEN GTG_CHAT_ID GTG_API_ID GTG_API_HASH)
for name in "${required[@]}"; do
  if [[ -z "${!name:-}" ]]; then
    printf 'live check skipped: required environment is incomplete\n'
    exit 0
  fi
done
go test -tags=integration -p 1 ./core ./internal/bootstrap ./client -count=1
