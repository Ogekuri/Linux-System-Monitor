#!/bin/bash
# VERSION: 0.2.0
# AUTHORS: Ogekuri
# @brief Launch the Go CLI from any directory.
# @satisfies PRJ-002 CTN-003 CTN-012 CTN-013
set -euo pipefail

if ! command -v go >/dev/null; then
    echo "ERROR: Required tool not found: go" >&2
    exit 1
fi
cd -- "$(dirname -- "$(readlink -f -- "$0")")/.."
exec go run -mod=readonly ./cmd/githubtemplatego "$@"
