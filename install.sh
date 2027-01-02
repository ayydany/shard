#!/usr/bin/env bash
# Install or update Shard for this machine. Safe to run again.
#   Linux: the helper, the Plasma widget and the app window
#   macOS: the helper, the SwiftBar menu and the Claude Code hooks
set -euo pipefail

repo=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
command=$HOME/.local/bin/shard

if [[ -e $command && ! -L $command ]]; then
    echo "$command already exists and is not a link, so nothing was installed." >&2
    exit 1
fi

# Build the helper, or without Go get the one from the latest release.
mkdir -p "$repo/bin" "${command%/*}"
if command -v go >/dev/null; then
    (cd "$repo" && go build -trimpath -o bin/shard ./cmd/shard)
else
    system=$(uname -s | tr '[:upper:]' '[:lower:]')
    case $(uname -m) in
    arm64 | aarch64) system+=-arm64 ;;
    *) system+=-amd64 ;;
    esac
    if ! curl -fsSL -o "$repo/bin/shard.new" "https://github.com/ayydany/shard/releases/latest/download/shard-$system"; then
        echo "There is no released helper for $system. Install Go, then run this script again." >&2
        exit 1
    fi
    chmod +x "$repo/bin/shard.new"
    mv "$repo/bin/shard.new" "$repo/bin/shard"
fi
ln -sfn "$repo/bin/shard" "$command"
"$command" list >/dev/null
echo "Helper: $command"

case $(uname -s) in
Linux) adapter=kde ;;
Darwin) adapter=macos ;;
*)
    echo "Only Linux with Plasma and macOS are supported." >&2
    exit 1
    ;;
esac
"$repo/adapters/$adapter/install.sh"
