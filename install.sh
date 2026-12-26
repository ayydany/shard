#!/usr/bin/env bash
# Install or update Obsidian Buddy for this machine. Safe to run again.
#   Linux: the helper, the Plasma widget and the app window
#   macOS: the helper, the SwiftBar menu and the Claude Code hooks
set -euo pipefail

repo=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
command=$HOME/.local/bin/obsidian-buddy

if [[ -e $command && ! -L $command ]]; then
    echo "$command already exists and is not a link, so nothing was installed." >&2
    exit 1
fi
mkdir -p "${command%/*}"
ln -sfn "$repo/bin/obsidian-buddy" "$command"
"$command" list >/dev/null
echo "Helper: $command"

case $(uname -s) in
Linux)
    id=com.ayydany.obsidianbuddy
    if [[ -d $HOME/.local/share/plasma/plasmoids/$id ]]; then
        kpackagetool6 --type Plasma/Applet --upgrade "$repo/plasmoid"
        echo "Plasma shows the new version after: systemctl --user restart plasma-plasmashell.service"
    else
        kpackagetool6 --type Plasma/Applet --install "$repo/plasmoid"
        echo "Add 'Obsidian Buddy' to a panel from Add Widgets."
    fi
    # The file name has to match the app ID that App.qml sets. The QML runner sends
    # Qt's logo as the window icon; without that interface KDE uses the one below.
    installed=$HOME/.local/share/plasma/plasmoids/$id/contents
    entry=$HOME/.local/share/applications/$id.qml.desktop
    mkdir -p "${entry%/*}"
    cat >"$entry" <<ENTRY
[Desktop Entry]
Type=Application
Name=Obsidian Buddy
Comment=Tasks, reminders and journal from your vault
Exec=env QT_WAYLAND_DISABLED_INTERFACES=xdg_toplevel_icon_manager_v1 /usr/bin/qml6 "$installed/ui/App.qml"
Icon=$installed/icons/obsidian-buddy-symbolic.svg
Categories=Utility;
Keywords=todo;inbox;tasks;journal;vault;
SingleMainWindow=true
ENTRY
    echo "App: $entry"
    ;;
Darwin)
    plugins=$(defaults read com.ameba.SwiftBar PluginDirectory 2>/dev/null || true)
    plugins=${plugins/#\~/$HOME}
    if [[ -z $plugins || ! -d $plugins ]]; then
        mkdir -p "$HOME/.config/swiftbar"
        echo "SwiftBar has no plugin folder yet. Install it with 'brew install swiftbar', open it," >&2
        echo "choose $HOME/.config/swiftbar as the plugin folder, then run this script again." >&2
        exit 1
    fi
    cat >"$plugins/obsidian-buddy.1m.sh" <<PLUGIN
#!/bin/sh
# <xbar.title>Obsidian Buddy</xbar.title>
# <xbar.desc>Claude work sessions and the Work Inbox</xbar.desc>
# <swiftbar.refreshOnOpen>true</swiftbar.refreshOnOpen>
# <swiftbar.hideRunInTerminal>true</swiftbar.hideRunInTerminal>
# <swiftbar.hideDisablePlugin>true</swiftbar.hideDisablePlugin>
exec "$command" swiftbar
PLUGIN
    chmod +x "$plugins/obsidian-buddy.1m.sh"
    echo "SwiftBar menu: $plugins/obsidian-buddy.1m.sh"
    "$command" hooks install
    open -g "swiftbar://refreshallplugins"
    echo "Claude sessions that are already open show up after they are restarted."
    ;;
*)
    echo "Only Linux with Plasma and macOS are supported." >&2
    exit 1
    ;;
esac
