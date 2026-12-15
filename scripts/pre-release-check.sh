#!/bin/bash
# VERSION: 0.2.0
# AUTHORS: Ogekuri
# @brief Check the working tree and package a private copy without changing dist.
# @satisfies PRJ-008 DES-026 DES-027 DES-028 DES-029 DES-030 DES-031 DES-032 DES-033 DES-034 DES-035 DES-036 DES-037 DES-038 DES-039 DES-103 DES-104
set -euo pipefail
for tool in git go; do
    if ! command -v "$tool" >/dev/null; then
        echo "ERROR: Required tool not found: $tool" >&2
        exit 1
    fi
done
cd -- "$(dirname -- "$(readlink -f -- "$0")")/.."
root=$PWD
work=$(mktemp -d)
phase=baseline
finish() {
    local status=$?
    trap - EXIT
    if ! git status --porcelain --ignored > "$work/after" || ! cmp "$work/before" "$work/after"; then
        echo "ERROR: repository integrity check failed" >&2
        status=1
    fi
    rm -rf -- "$work" || status=1
    if (( status )); then
        echo "ERROR: pre-release check failed: $phase" >&2
    else
        echo "==> [SUMMARY] all pre-release checks passed; repository left clean."
    fi
    exit "$status"
}
trap finish EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP
git status --porcelain --ignored > "$work/before"

check() {
    phase=$1
    echo "==> [CHECK] $phase"
}
check static-source-check
command -v cli-usereq >/dev/null || { echo "ERROR: Required tool not found: cli-usereq" >&2; exit 1; }
mkdir "$work/project"
cp -R go.mod go.sum eslint.config.mjs cmd src tests scripts .github .gitignore .galias.conf README.md LICENSE "$work/project/"
git -C "$work/project" init -q
# The first cli-usereq invocation creates a configuration. Keep it in the
# private copy when verifying a fresh clone.
if [[ ! -e "$root/.usereq.conf" ]]; then
    root="$work/project"
fi
cli-usereq static-check --prj-base "$root" >/dev/null

check shell-script-syntax
git ls-files -z '*.sh' > "$work/scripts"
mapfile -d '' -t scripts < "$work/scripts"
for script in "${scripts[@]}"; do
    bash -n "$script"
done
if command -v shellcheck >/dev/null; then
    shellcheck "${scripts[@]}"
fi

check go-vet
go vet ./...
check unit-test-suite
go test ./...
check full-out-of-tree-build
"$work/project/scripts/build.sh"

check release-artifact-validation
(
    cd "$work/project/dist"
    sha256sum -c SHA256SUMS
    for archive in *.tar.gz; do
        tar -xzf "$archive" -C "$work"
    done
    for name in systemmonitor sysmon; do
        binary=("$work"/systemmonitor-*/bin/"$name")
        test -x "${binary[0]}"
        test -s "${binary[0]}"
    done
    test -s "$work"/systemmonitor-*-source/go.mod
)
