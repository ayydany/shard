pragma ComponentBehavior: Bound

import QtQuick
import QtQuick.Layouts
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PlasmaComponents
import org.kde.plasma.extras as PlasmaExtras

PlasmaExtras.Representation {
    id: view

    required property var shard
    // The helper decides which tabs there are. Each is a list of rows, or the journal.
    readonly property var tabs: shard.content?.tabs ?? []
    readonly property var current: tabs.find(tab => tab.name === shard.tab) ?? tabs[0] ?? null
    readonly property string currentName: current?.name ?? ""
    readonly property string kind: current?.kind ?? "list"
    // Before the first answer, assume there will be something to add to.
    readonly property bool canAdd: current === null || (current.inboxes?.length ?? 0) > 0

    Layout.minimumWidth: Kirigami.Units.gridUnit * 20
    Layout.preferredWidth: Kirigami.Units.gridUnit * 26
    Layout.minimumHeight: Kirigami.Units.gridUnit * 18
    Layout.preferredHeight: Kirigami.Units.gridUnit * 28
    collapseMarginsHint: true

    function ofKind(kind) {
        return current?.kind === kind ? current : null;
    }

    function focusField() {
        if (kind === "journal") {
            journal.focusField();
        } else if (canAdd) {
            add.focusField();
        }
    }

    Component.onCompleted: focusField()
    onCurrentNameChanged: Qt.callLater(focusField)

    Connections {
        target: view.shard
        function onExpandedChanged() {
            if (view.shard.expanded) {
                view.shard.reload(false);
                Qt.callLater(view.focusField);
            }
        }
    }

    contentItem: RowLayout {
        spacing: 0

        Rectangle {
            Layout.fillHeight: true
            color: Qt.alpha(Kirigami.Theme.textColor, 0.04)
            implicitWidth: sidebar.implicitWidth + Kirigami.Units.smallSpacing * 2

            Sidebar {
                id: sidebar

                anchors.fill: parent
                anchors.margins: Kirigami.Units.smallSpacing
                current: view.currentName
                profile: view.shard.content?.profile ?? { choice: "", launchpad: "" }
                tabs: view.tabs
                wide: view.width >= Kirigami.Units.gridUnit * 30
                onOpened: name => view.shard.setTab(name)
                onProfileChosen: name => view.shard.actions.chooseProfile(name)
            }
        }

        ColumnLayout {
            Layout.margins: Kirigami.Units.largeSpacing
            spacing: Kirigami.Units.largeSpacing

            RowLayout {
                Layout.leftMargin: Kirigami.Units.smallSpacing
                spacing: Kirigami.Units.smallSpacing

                ColumnLayout {
                    spacing: 0

                    PlasmaExtras.Heading {
                        Layout.fillWidth: true
                        elide: Text.ElideRight
                        font.bold: true
                        level: 1
                        objectName: "title"
                        text: view.current?.title ?? ""
                    }
                    PlasmaComponents.Label {
                        Layout.fillWidth: true
                        elide: Text.ElideRight
                        objectName: "subtitle"
                        opacity: 0.7
                        text: view.current?.subtitle ?? ""
                        visible: text !== ""
                    }
                }
                PlasmaComponents.ToolButton {
                    Layout.alignment: Qt.AlignTop
                    display: PlasmaComponents.AbstractButton.IconOnly
                    icon.name: "edit-clear-all"
                    objectName: "clear"
                    text: "Clear completed"
                    visible: (view.current?.completed ?? 0) > 0
                    onClicked: view.shard.actions.clearCompleted(view.current.name)

                    PlasmaComponents.ToolTip.delay: Kirigami.Units.toolTipDelay
                    PlasmaComponents.ToolTip.text: `Clear ${view.current?.completed} completed`
                    PlasmaComponents.ToolTip.visible: hovered
                }
                PlasmaComponents.ToolButton {
                    Layout.alignment: Qt.AlignTop
                    display: PlasmaComponents.AbstractButton.IconOnly
                    icon.name: "document-open"
                    text: "Open in Obsidian"
                    visible: Boolean(view.current?.url)
                    onClicked: Qt.openUrlExternally(view.current.url)

                    PlasmaComponents.ToolTip.delay: Kirigami.Units.toolTipDelay
                    PlasmaComponents.ToolTip.text: text
                    PlasmaComponents.ToolTip.visible: hovered
                }
            }

            PlasmaComponents.Label {
                Layout.fillWidth: true
                color: Kirigami.Theme.negativeTextColor
                text: view.shard.error
                visible: text !== ""
                wrapMode: Text.Wrap
            }

            AddField {
                id: add

                Layout.fillWidth: true
                actions: view.shard.actions
                inboxes: view.current?.inboxes ?? []
                visible: view.canAdd
            }

            RowList {
                Layout.fillHeight: true
                Layout.fillWidth: true
                actions: view.shard.actions
                tab: view.ofKind("list")
                visible: view.kind === "list"
                onOpenTab: name => view.shard.setTab(name)
            }
            JournalPage {
                id: journal

                Layout.fillHeight: true
                Layout.fillWidth: true
                actions: view.shard.actions
                tab: view.ofKind("journal")
                visible: view.kind === "journal"
            }
            UndoBar {
                Layout.fillWidth: true
                actions: view.shard.actions
            }
        }
    }
}
