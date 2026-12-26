import QtQuick
import org.kde.kirigami as Kirigami
import org.kde.plasma.core as PlasmaCore
import org.kde.plasma.plasmoid

PlasmoidItem {
    id: root

    readonly property alias actions: backend.actions
    readonly property alias content: backend.content
    readonly property alias error: backend.error
    readonly property var settings: Plasmoid.configuration
    readonly property string tab: Plasmoid.configuration.tab

    Plasmoid.icon: Plasmoid.configuration.icon || "view-task"
    toolTipMainText: "Obsidian Buddy"
    toolTipSubText: {
        const lines = content?.bar.summary ?? [];
        const more = lines.length > 8 ? [`and ${lines.length - 8} more`] : [];
        return error || lines.slice(0, 8).concat(more).join("\n") || "Nothing needs you right now";
    }
    toolTipTextFormat: Text.PlainText
    switchWidth: Kirigami.Units.gridUnit * 14
    switchHeight: Kirigami.Units.gridUnit * 14

    function setTab(name) {
        Plasmoid.configuration.tab = name;
    }

    function reload(keepError) {
        backend.reload(keepError);
    }

    Backend {
        id: backend

        // On the desktop the full view is always open.
        active: root.expanded || Plasmoid.formFactor === PlasmaCore.Types.Planar
    }

    compactRepresentation: PanelButton {
        buddy: root
        vertical: Plasmoid.formFactor === PlasmaCore.Types.Vertical
    }

    fullRepresentation: BuddyView {
        buddy: root
    }
}
