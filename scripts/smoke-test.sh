#!/usr/bin/env bash
# Runs the real command against a small made-up vault, without Obsidian.
#
# Usage: scripts/smoke-test.sh
set -euo pipefail

cd "$(dirname "$0")/.."
go build -o bin/shard ./cmd/shard
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

export SHARD_VAULT="$work/Vault" XDG_STATE_HOME="$work/state" XDG_CONFIG_HOME="$work/config" CLAUDE_CONFIG_DIR="$work/claude"
inbox="$SHARD_VAULT/00 Inbox"
session="$SHARD_VAULT/20 Active Efforts/Work/Sessions/Search page"
mkdir -p "$inbox" "$session" "$CLAUDE_CONFIG_DIR"
printf '# Inbox\n' >"$inbox/Personal Inbox.md"
printf '# Inbox\n' >"$inbox/Work Inbox.md"
printf -- '---\ntitle: Search page\nstatus: active\nnext: Review it\ntags:\n  - work\n---\n' >"$session/LOG.md"

expect() {
  if ! grep -qF -- "$1" <<<"$2"; then
    printf 'Expected "%s" in:\n%s\n' "$1" "$2" >&2
    exit 1
  fi
}

undo="$(bin/shard add --profile work 'Ship it #claude')"
expect "- [ ] Ship it #claude" "$(cat "$inbox/Work Inbox.md")"
expect '"plain":"Ship it"' "$(bin/shard profile work && bin/shard list)"

menu="$(bin/shard swiftbar)"
expect "Search page |" "$menu"
expect "--Start with Claude |" "$menu"

bin/shard undo "${undo##* }"
expect "# Inbox" "$(cat "$inbox/Work Inbox.md")"
if grep -q "Ship it" "$inbox/Work Inbox.md"; then
  echo "Undo left the task behind." >&2
  exit 1
fi

# A hook stays silent, and its session then shows up in the menu.
event='{"hook_event_name": "UserPromptSubmit", "session_id": "11111111-2222", "cwd": "/tmp/app"}'
[[ -z "$(bin/shard hook <<<"$event" 2>&1)" ]]
expect "app |" "$(bin/shard swiftbar)"

bin/shard hooks install
expect "shard hook" "$(cat "$CLAUDE_CONFIG_DIR/settings.json")"
bin/shard hooks remove
echo "All commands work."
