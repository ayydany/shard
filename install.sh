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
mkdir -p "${command%/*}"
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
"$repo/shard/adapters/$adapter/install.sh"
