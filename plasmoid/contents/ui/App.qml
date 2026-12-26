import QtCore
import QtQuick
import org.kde.kirigami as Kirigami

// The same view as the widget, in a window of its own. Run by the launcher entry
// that install.sh writes.
Window {
    id: window

    readonly property alias actions: backend.actions
    readonly property alias content: backend.content
    readonly property alias error: backend.error
    readonly property bool expanded: active
    property string tab: "today"

    color: Kirigami.Theme.backgroundColor
    height: Kirigami.Units.gridUnit * 36
    minimumHeight: Kirigami.Units.gridUnit * 18
    minimumWidth: Kirigami.Units.gridUnit * 20
    title: "Obsidian Buddy"
    visible: false
    width: Kirigami.Units.gridUnit * 42

    function setTab(name) {
        tab = name;
    }

    function reload(keepError) {
        backend.reload(keepError);
    }

    // The window's app ID comes from this and has to match the launcher's file
    // name, or the dock shows a generic icon. So it is set before showing.
    Component.onCompleted: {
        Qt.application.name = "obsidian-buddy";
        Qt.application.domain = "obsidianbuddy.ayydany.com";
        visible = true;
    }

    Settings {
        property alias height: window.height
        property alias tab: window.tab
        property alias width: window.width

        category: "Window"
        location: StandardPaths.writableLocation(StandardPaths.GenericConfigLocation) + "/obsidian-buddy.conf"
    }

    Backend {
        id: backend

        active: window.visibility !== Window.Minimized
    }

    BuddyView {
        anchors.fill: parent
        buddy: window
    }

    Shortcut {
        sequences: [StandardKey.Close, StandardKey.Quit]
        onActivated: window.close()
    }
}
