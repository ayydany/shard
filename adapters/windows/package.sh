#!/usr/bin/env bash
# Builds dist/shard-windows-amd64.zip: the helper, the panel and the installer.
# It works on any system with Go and the .NET SDK. SHARD_VERSION is as in scripts/package.sh.
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/../.."
work=dist/windows
rm -rf "$work" dist/shard-windows-amd64.zip
mkdir -p "$work"
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -X github.com/ayydany/shard/core.Version=${SHARD_VERSION:-}" -o "$work/shard.exe" ./cmd/shard
dotnet publish adapters/windows/app -c Release -r win-x64 -o "$work" --artifacts-path dist/build
cp adapters/windows/install.ps1 "$work/"
(cd "$work" && python3 -m zipfile -c ../shard-windows-amd64.zip shard.exe ShardApp.exe install.ps1)
echo "Built dist/shard-windows-amd64.zip"
