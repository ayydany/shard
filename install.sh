#!/usr/bin/env bash
# Install or update Shard for this machine, from a release or a checkout. Safe to
# run again.
#   Linux: the helper, the Plasma widget and the app window
#   macOS: the helper, the SwiftBar menu and the Claude Code hooks
set -euo pipefail

repo=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
command=$HOME/.local/bin/shard

if [[ -e $command && ! -L $command ]]; then
    echo "$command already exists and is not a link, so nothing was installed." >&2
    exit 1
fi

mkdir -p "${command%/*}"
if [[ -f $repo/helper ]]; then
    # From a release: nothing may point here, because people delete downloads.
    helper=$HOME/.local/share/shard/shard
    mkdir -p "${helper%/*}"
    cp "$repo/helper" "$helper.new"
    # macOS blocks unsigned programs that a browser has downloaded.
    xattr -d com.apple.quarantine "$helper.new" 2>/dev/null || true
    mv "$helper.new" "$helper"
elif command -v go >/dev/null; then
    helper=$repo/bin/shard
    (cd "$repo" && go build -trimpath -o bin/shard ./cmd/shard)
else
    echo "Building Shard needs Go. Without it, use a download from https://github.com/ayydany/shard/releases" >&2
    exit 1
fi
ln -sfn "$helper" "$command"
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
