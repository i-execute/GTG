#!/usr/bin/env bash
# External live checks that the sandbox cannot reach. Run on a machine with
# internet. Prints PASS/FAIL/SKIP per item and a summary at the end.
#
#   ./scripts/live-check-external.sh [env-file]
#
# env-file defaults to ../pack/.env then ./.env; it must define the GTG_*
# variables used by the live battery (GTG_API_ID, GTG_API_HASH, ...). Live
# work happens only in the owner's private chat and only when GTG_LIVE=1 is
# set by this script for the child processes.

set -u

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/.." && pwd)
cd "$root"

env_file="${1:-}"
if [ -z "$env_file" ]; then
	if [ -f "$root/../pack/.env" ]; then
		env_file="$root/../pack/.env"
	elif [ -f "$root/.env" ]; then
		env_file="$root/.env"
	fi
fi

set -a
if [ -n "$env_file" ] && [ -f "$env_file" ]; then
	. "$env_file"
	echo "env: $env_file"
else
	echo "env: none found (set GTG_* variables manually)"
fi
set +a
export GTG_LIVE=1

pass_count=0
fail_count=0
skip_count=0

verdict() {
	case "$1" in
	PASS) pass_count=$((pass_count + 1)) ;;
	FAIL) fail_count=$((fail_count + 1)) ;;
	*) skip_count=$((skip_count + 1)) ;;
	esac
	printf '=== %s: %s\n' "$2" "$1"
}

step_line() {
	grep -E "^$1 " | tail -1 | awk '{print $2}'
}

echo "== A. live WebSocket transport to Telegram DCs =="
ws_out=$(go run ./cmd/gtg-live -steps W1 -ws-dc "${GTG_WS_DC:-2}" -ws-transport intermediate 2>&1)
echo "$ws_out" | tail -25
ws_verdict=$(echo "$ws_out" | step_line W1)
case "$ws_verdict" in
PASS) verdict PASS "A websocket-intermediate" ;;
SKIP) verdict SKIP "A websocket-intermediate" ;;
*) verdict FAIL "A websocket-intermediate" ;;
esac
ws_out=$(go run ./cmd/gtg-live -steps W1 -ws-dc "${GTG_WS_DC:-2}" -ws-transport abridged 2>&1)
echo "$ws_out" | tail -25
ws_verdict=$(echo "$ws_out" | step_line W1)
case "$ws_verdict" in
PASS) verdict PASS "A websocket-abridged" ;;
SKIP) verdict SKIP "A websocket-abridged" ;;
*) verdict FAIL "A websocket-abridged" ;;
esac

echo "== B. hardened Windows PE build via gtg-build =="
mkdir -p dist
if go run ./cmd/gtg-build build -os windows -no-verify "-seed=${GTG_BUILD_SEED:-random}" -o dist/gtg-live-pe.exe ./cmd/gtg-live >/tmp/gtg-pe-build.log 2>&1; then
	if [ "$(head -c 2 dist/gtg-live-pe.exe)" = "MZ" ]; then
		verdict PASS "B pe-build"
	else
		verdict FAIL "B pe-build (not a PE image)"
	fi
else
	tail -5 /tmp/gtg-pe-build.log
	verdict FAIL "B pe-build"
fi
if [ "${OS:-}" = "Windows_NT" ]; then
	pe_out=$(./dist/gtg-live-pe.exe -steps S1 2>&1)
	echo "$pe_out" | tail -10
	case "$(echo "$pe_out" | step_line S1)" in
	PASS) verdict PASS "B pe-run" ;;
	*) verdict FAIL "B pe-run" ;;
	esac
else
	verdict SKIP "B pe-run (execute scripts/live-check-external.ps1 on Windows)"
fi

echo "== C. docker bot/userbot templates =="
if ! command -v docker >/dev/null 2>&1; then
	verdict SKIP "C docker (docker not installed)"
elif ! docker info >/dev/null 2>&1; then
	verdict SKIP "C docker (daemon not reachable)"
else
	for svc in bot userbot; do
		container_port=8080
		port=18080
		if [ "$svc" = userbot ]; then
			container_port=8081
			port=18081
		fi
		if docker build -t "gtg-check-$svc" "$here/external-check/templates/$svc" >/tmp/gtg-docker-$svc.log 2>&1; then
			docker rm -f "gtg-check-$svc-run" >/dev/null 2>&1
			if docker run -d --name "gtg-check-$svc-run" -p "$port:$container_port" "gtg-check-$svc" >/dev/null 2>&1; then
				code=000
				for _ in 1 2 3 4 5 6 7 8 9 10; do
					code=$(curl -sS -o /dev/null -w '%{http_code}' --max-time 2 "http://127.0.0.1:$port/" 2>/dev/null || echo 000)
					[ "$code" != "000" ] && break
					sleep 1
				done
				docker logs "gtg-check-$svc-run" 2>&1 | tail -3
				if [ "$code" != "000" ]; then
					verdict PASS "C docker-$svc (http $code on :$port)"
				else
					verdict FAIL "C docker-$svc (no http response on :$port)"
				fi
				docker rm -f "gtg-check-$svc-run" >/dev/null 2>&1
			else
				tail -5 /tmp/gtg-docker-$svc.log
				verdict FAIL "C docker-$svc (container did not start)"
			fi
		else
			tail -8 /tmp/gtg-docker-$svc.log
			verdict FAIL "C docker-$svc (image build failed)"
		fi
	done
fi

echo
echo "== SUMMARY =="
echo "PASS=$pass_count FAIL=$fail_count SKIP=$skip_count"
if [ "$fail_count" -gt 0 ]; then
	echo "RESULT: FAIL"
	exit 1
fi
echo "RESULT: OK"
