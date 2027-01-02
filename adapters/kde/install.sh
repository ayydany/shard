#!/usr/bin/env bash
# The Plasma widget and the app window.
# Run by install.sh in the top folder, after it has linked the helper.
set -euo pipefail

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
id=com.ayydany.shard
if [[ -d $HOME/.local/share/plasma/plasmoids/$id ]]; then
    kpackagetool6 --type Plasma/Applet --upgrade "$here/plasmoid"
    echo "Plasma shows the new version after: systemctl --user restart plasma-plasmashell.service"
else
    kpackagetool6 --type Plasma/Applet --install "$here/plasmoid"
    echo "Add 'Shard' to a panel from Add Widgets."
fi
# The file name has to match the app ID that App.qml sets. The QML runner sends
# Qt's logo as the window icon; without that interface KDE uses the one below.
installed=$HOME/.local/share/plasma/plasmoids/$id/contents
entry=$HOME/.local/share/applications/$id.qml.desktop
mkdir -p "${entry%/*}"
cat >"$entry" <<ENTRY
[Desktop Entry]
Type=Application
Name=Shard
Comment=Tasks, reminders and journal from your vault
Exec=env QT_WAYLAND_DISABLED_INTERFACES=xdg_toplevel_icon_manager_v1 /usr/bin/qml6 "$installed/ui/App.qml"
Icon=$installed/icons/shard.svg
Categories=Utility;
Keywords=todo;inbox;tasks;journal;vault;
SingleMainWindow=true
ENTRY
echo "App: $entry"
