#!/usr/bin/env bash
set -euo pipefail

tool=$1
shift
if [ "${GTG_COMPILER_RSS_FILE:-}" = "" ] || [ "$(basename "$tool")" != "compile" ]; then
  exec "$tool" "$@"
fi
package=
previous=
for argument in "$@"; do
  if [ "$previous" = "-p" ]; then
    package=$argument
    break
  fi
  previous=$argument
done
"$tool" "$@" &
pid=$!
peak=0
while kill -0 "$pid" 2>/dev/null; do
  if [ -r "/proc/$pid/status" ]; then
    value=$(awk '/VmHWM:/{print $2}' "/proc/$pid/status" 2>/dev/null || true)
    if [ "${value:-0}" -gt "$peak" ]; then
      peak=$value
    fi
  fi
  sleep 0.002
done
wait "$pid"
printf '%s\t%s\n' "$package" "$peak" >> "$GTG_COMPILER_RSS_FILE"
