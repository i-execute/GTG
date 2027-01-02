#!/bin/sh
set -eu
cd "$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd -P)"
GOWORK=off GOPROXY=off go run -p 1 ./scripts/testdata/catalog-cron-probe ./botapi/source.html.gz 1
