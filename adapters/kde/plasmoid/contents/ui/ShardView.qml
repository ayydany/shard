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

    // The tag that was clicked, in lower case. It only counts on a page that has it,
    // so clearing or ticking away the last one shows everything again.
    property string pickedTag: ""
    readonly property string tag: (current?.rows ?? []).some(row => row.type === "task" && list.hasTag(row.task, pickedTag)) ? pickedTag : ""
    // The inboxes here with something to clear.
    readonly property var clearable: (current?.inboxes ?? []).filter(inbox => tag ? inbox.doneTags?.includes(tag) : inbox.completed > 0)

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
                    id: clear

                    Layout.alignment: Qt.AlignTop
                    icon.name: "edit-clear-all"
                    objectName: "clear"
                    text: "Clear done"
                    visible: view.clearable.length > 0
                    // Undo covers one inbox, so with two of them it asks which.
                    onClicked: view.clearable.length > 1 ? clearMenu.popup(clear, 0, clear.height)
                        : view.shard.actions.clearCompleted(view.clearable[0].name, view.tag)

                    PlasmaComponents.ToolTip.delay: Kirigami.Units.toolTipDelay
                    PlasmaComponents.ToolTip.text: view.tag ? `Remove completed tasks with #${view.tag}, on every day` : "Remove completed tasks, on every day"
                    PlasmaComponents.ToolTip.visible: hovered

                    PlasmaComponents.Menu {
                        id: clearMenu

                        Repeater {
                            model: view.clearable

                            PlasmaComponents.MenuItem {
                                required property var modelData

                                text: modelData.label
                                onTriggered: view.shard.actions.clearCompleted(modelData.name, view.tag)
                            }
                        }
                    }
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
                // The new task might not have the tag, and would seem to be lost.
                onAdded: view.pickedTag = ""
            }

            RowLayout {
                Layout.leftMargin: Kirigami.Units.smallSpacing
                spacing: Kirigami.Units.smallSpacing
                visible: view.tag !== ""

                PlasmaComponents.Label {
                    opacity: 0.7
                    text: "Only"
                }
                TagLabel {
                    checked: true
                    name: view.tag
                    objectName: "pickedTag"
                    onClicked: view.pickedTag = ""
                }
                Item {
                    Layout.fillWidth: true
                }
                PlasmaComponents.ToolButton {
                    objectName: "showAll"
                    text: "Show all"
                    onClicked: view.pickedTag = ""
                }
            }

            RowList {
                id: list

                Layout.fillHeight: true
                Layout.fillWidth: true
                actions: view.shard.actions
                tab: view.ofKind("list")
                tag: view.tag
                visible: view.kind === "list"
                onOpenTab: name => view.shard.setTab(name)
                onPickTag: name => view.pickedTag = name.toLowerCase()
            }
            JournalPage {
                id: journal

                Layout.fillHeight: true
                Layout.fillWidth: true
                actions: view.shard.actions
                tab: view.ofKind("journal")
                visible: view.kind === "journal"
            }
            UpdateBar {
                Layout.fillWidth: true
                actions: view.shard.actions
                version: view.shard.content?.update ?? ""
                // Only on the first page, so it is not in the way everywhere.
                visible: version !== "" && view.current === view.tabs[0]
            }
            UndoBar {
                Layout.fillWidth: true
                actions: view.shard.actions
            }
        }
    }
}
