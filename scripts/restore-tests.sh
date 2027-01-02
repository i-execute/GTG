#!/bin/sh
set -eu
cd "$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)"
if [ ! -f gtg_test.go ]; then
    printf '%s\n' 'restore-tests: checkout or unpack the complete source revision, including its tests' >&2
    exit 1
fi
if [ -e .git ]; then
    missing=$(git ls-files --deleted -- '*_test.go' '*/testdata/*')
    if [ -n "$missing" ]; then
        printf 'restore-tests: tracked test files are missing:\n%s\n' "$missing" >&2
        exit 1
    fi
fi
printf '%s\n' 'restore-tests: using tests shipped with this revision; no files changed'
