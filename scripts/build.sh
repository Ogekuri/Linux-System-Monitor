#!/bin/bash
# VERSION: 0.2.0
# AUTHORS: Ogekuri
# @brief Build and verify host binaries and source archives from this checkout.
# @satisfies PRJ-007 DES-020 DES-021 DES-022 DES-023 DES-024 DES-025 DES-051 DES-052 DES-074 DES-075 DES-076 DES-077 DES-078 DES-079 DES-080 DES-081 DES-082
set -euo pipefail
export LC_ALL=C

for tool in git go tar sha256sum; do
    if ! command -v "$tool" >/dev/null; then
        echo "ERROR: Required tool not found: $tool" >&2
        exit 1
    fi
done
cd -- "$(dirname -- "$(readlink -f -- "$0")")/.."
./scripts/clean.sh

version=$(sed -nE 's/^const Version[[:space:]]*=[[:space:]]*"([0-9]+\.[0-9]+\.[0-9]+)"$/\1/p' src/cli/core.go)
os=$(go env GOOS)
arch=$(go env GOARCH)
if [[ -z "$os" || -z "$arch" || -z "$version" ]]; then
    echo "ERROR: Unable to determine platform or application version" >&2
    exit 1
fi
stage=$(mktemp -d)
trap 'rm -rf -- "$stage"' EXIT
base="githubtemplatego-$version"
bundle="$base-$os-$arch"
source="$base-source"
mkdir -p "$stage/$bundle/bin" "$stage/$source" "$stage/dist"

go build -mod=readonly -trimpath -buildvcs=false -ldflags="-s -w" -o "$stage/$bundle/bin/" ./cmd/githubtemplatego ./cmd/templatego
cp README.md LICENSE "$stage/$bundle/"
cp -R go.mod go.sum cmd src tests scripts .github .gitignore .galias.conf README.md LICENSE "$stage/$source/"
(
    cd -- "$stage"
    for folder in "$bundle" "$source"; do
        tar --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner --mode='u+rwX,go+rX,go-w' -czf "dist/$folder.tar.gz" "$folder"
        tar -tzf "dist/$folder.tar.gz" > "$folder.list"
    done
    for name in githubtemplatego templatego; do
        if [[ ! -s "$bundle/bin/$name" || ! -x "$bundle/bin/$name" ]] || ! grep -Fxq "$bundle/bin/$name" "$bundle.list"; then
            echo "ERROR: Missing or invalid executable: $name" >&2
            exit 1
        fi
    done
    cd dist
    sha256sum -- *.tar.gz > SHA256SUMS
    sha256sum -c SHA256SUMS
)

# Replace previous releases only after the new distribution is complete.
mkdir -p dist
# Previous archives may have a different prefix after template instantiation.
if [[ -f dist/SHA256SUMS ]]; then
    while read -r hash file; do
        if [[ "$hash" =~ ^[[:xdigit:]]{64}$ && "$file" != */* && "$file" == *.tar.gz ]]; then
            rm -f -- "dist/$file"
        fi
    done < dist/SHA256SUMS
fi
rm -f -- dist/githubtemplatego-*.tar.gz
cp -- "$stage"/dist/* dist/
if [[ $(find dist -mindepth 1 -maxdepth 1 | wc -l) != 3 ]]; then
    echo "ERROR: Unexpected entries in dist/" >&2
    exit 1
fi
printf '==> [BUILD] %s\n' dist/*
