#!/bin/sh
set -eu
root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT HUP INT TERM
mkdir "$tmp/repository"
(
    cd "$tmp/repository"
    git init -q
    cp "$root/.gitignore" .
    mkdir -p cmd/gtgctl gtg-cache schema
    touch gtgctl gtg-cache/api.tl tdlib-lock.json cmd/gtgctl/main.go schema/runtime.lock.json
    git add -A
    expected=$(printf '.gitignore\ncmd/gtgctl/main.go\nschema/runtime.lock.json')
    [ "$(git diff --cached --name-only)" = "$expected" ] || exit 1
)
(
    cd "$root"
    grep -Fxq 'go build -buildvcs=false -mod=readonly -o ./gtgctl ./cmd/gtg' README.md
    GOWORK=off GOPROXY=off go build -buildvcs=false -mod=readonly -o "$tmp/gtgctl" ./cmd/gtg
)
"$tmp/gtgctl" schema use -cache "$tmp/standalone cache" pinned
[ "$(cat "$tmp/standalone cache/mode")" = pinned ]
mkdir "$tmp/consumer module"
cd "$tmp/consumer module"
awk 'active && /^```$/ { complete=1; exit } active {print} /^```go$/ {active=1} END {if(!complete) exit 1}' "$root/README.md" >main.go
cp "$root/scripts/testdata/readme-quickstart/main_test.go" "$root/go.sum" .
export GOWORK=off
go mod init example.invalid/gtg-quickstart
go mod edit -require=github.com/i-execute/GTG@v0.0.0 "-replace=github.com/i-execute/GTG=$root"
GOPROXY=off go test -p 1 -mod=mod -count=1 .
