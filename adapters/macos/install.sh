#!/usr/bin/env bash
# The SwiftBar menu and the Claude Code hooks.
# Run by install.sh in the top folder, after it has linked the helper.
set -euo pipefail

command=$HOME/.local/bin/shard
plugins=$(defaults read com.ameba.SwiftBar PluginDirectory 2>/dev/null || true)
plugins=${plugins/#\~/$HOME}
if [[ -z $plugins || ! -d $plugins ]]; then
    mkdir -p "$HOME/.config/swiftbar"
    echo "SwiftBar has no plugin folder yet. Install it with 'brew install swiftbar', open it," >&2
    echo "choose $HOME/.config/swiftbar as the plugin folder, then run this script again." >&2
    exit 1
fi
cat >"$plugins/shard.1m.sh" <<PLUGIN
#!/bin/sh
# <xbar.title>Shard</xbar.title>
# <xbar.desc>Claude work sessions and the Work Inbox</xbar.desc>
# <swiftbar.refreshOnOpen>true</swiftbar.refreshOnOpen>
# <swiftbar.hideRunInTerminal>true</swiftbar.hideRunInTerminal>
# <swiftbar.hideDisablePlugin>true</swiftbar.hideDisablePlugin>
exec "$command" swiftbar
PLUGIN
chmod +x "$plugins/shard.1m.sh"
echo "SwiftBar menu: $plugins/shard.1m.sh"
"$command" hooks install
open -g "swiftbar://refreshallplugins" 2>/dev/null || echo "Open SwiftBar to see the menu."
echo "Claude sessions that are already open show up after they are restarted."
