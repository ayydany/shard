#!/usr/bin/env bash
# Builds a download for each Linux and macOS computer in dist/. Each one has the
# helper, its desktop's files and install.sh, and needs no checkout.
# SHARD_VERSION is the release it is, such as v1.2.3. Without it, Shard never updates.
# Windows has its own script: adapters/windows/package.sh.
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir -p dist

package() {
  local name=shard-$1-$4 system=$2 adapter=$3 arch=$4
  local folder=$work/$name/shard
  shift 4
  mkdir -p "$folder/adapters/$adapter"
  CGO_ENABLED=0 GOOS=$system GOARCH=$arch go build -trimpath -ldflags="-s -w -X github.com/ayydany/shard/core.Version=${SHARD_VERSION:-}" -o "$folder/helper" ./cmd/shard
  cp install.sh "$folder/"
  for file in install.sh "$@"; do
    cp -R "adapters/$adapter/$file" "$folder/adapters/$adapter/"
  done
  tar -C "$work/$name" -czf "dist/$name.tar.gz" shard
  echo "Built dist/$name.tar.gz"
}

for arch in amd64 arm64; do
  package linux linux kde "$arch" plasmoid
  package macos darwin macos "$arch"
done
