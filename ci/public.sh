#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Public checks only. Run from the root of a clean full checkout.
set -euo pipefail
export GOPROXY=off GOTOOLCHAIN=local GOWORK=off GOENV=off GOFLAGS=
test "$(git rev-parse HEAD)" = "${EXPECTED_SHA:?set EXPECTED_SHA to the reviewed commit}"
state=$(git status --porcelain=v1 --untracked-files=all --ignored)
if [[ -n $state ]]; then
    echo 'A clean checkout including ignored files is required' >&2
    exit 1
fi

check() {
    case "$1" in
        integrity)
            go run ci/baseline.go integrity
            ;;
        tests)
            GO111MODULE=off go test -count=1 ./ci ./ci/stand
            GO111MODULE=off go vet ./ci ./ci/stand
            (cd experiments && go test -count=1 ./... && go vet ./...)
            ;;
        docs)
            GO111MODULE=off go test -count=1 ./ci/docs ./ci/catalog
            GO111MODULE=off go vet ./ci/docs ./ci/catalog
            go run ci/docs/main.go
            go run ci/catalog/main.go
            ;;
        dependencies)
            GO111MODULE=off go test -count=1 ./ci/bazelcache
            GO111MODULE=off go vet ./ci/bazelcache
            ;;
        *) echo "unknown public check: $1" >&2; exit 2 ;;
    esac
}

if (( $# == 0 )); then set -- integrity tests docs dependencies; fi
for group in "$@"; do
    start=$SECONDS
    check "$group"
    printf '%s %s passed in %ds\n' "$EXPECTED_SHA" "$group" "$((SECONDS - start))"
done
