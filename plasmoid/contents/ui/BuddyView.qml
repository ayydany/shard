pragma ComponentBehavior: Bound

import QtQuick
import QtQuick.Layouts
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PlasmaComponents
import org.kde.plasma.extras as PlasmaExtras

PlasmaExtras.Representation {
    id: view

    required property var buddy
    readonly property var tabs: [
        { name: "personal", label: "Personal" },
        { name: "work", label: "Work" },
        { name: "attention", label: "Reminders" },
        { name: "journal", label: "Journal" }
    ]
    readonly property bool isInbox: buddy.tab === "personal" || buddy.tab === "work"
    readonly property var inbox: inboxOf(buddy.tab)

    Layout.minimumWidth: Kirigami.Units.gridUnit * 22
    Layout.preferredWidth: Kirigami.Units.gridUnit * 26
    Layout.minimumHeight: Kirigami.Units.gridUnit * 18
    Layout.preferredHeight: Kirigami.Units.gridUnit * 26
    collapseMarginsHint: true

    function inboxOf(name) {
        return buddy.content?.inboxes.find(entry => entry.profile === name) ?? null;
    }

    function submit() {
        const text = field.text.trim();
        if (text) {
            buddy.run(["add", "--profile", buddy.tab, "--date", day.currentValue, "--", text], () => field.clear());
        }
    }

    function focusField() {
        if (buddy.tab === "journal") {
            journal.focusField();
        } else if (view.isInbox) {
            field.forceActiveFocus(Qt.ShortcutFocusReason);
        }
    }

    Component.onCompleted: focusField()

    Connections {
        target: view.buddy
        function onExpandedChanged() {
            if (view.buddy.expanded) {
                view.buddy.reload(false);
                Qt.callLater(view.focusField);
            }
        }
        function onTabChanged() {
            Qt.callLater(view.focusField);
        }
    }

    header: PlasmaExtras.PlasmoidHeading {
        contentItem: ColumnLayout {
            spacing: Kirigami.Units.smallSpacing

            PlasmaComponents.TabBar {
                Layout.fillWidth: true
                currentIndex: view.tabs.findIndex(tab => tab.name === view.buddy.tab)

                Repeater {
                    model: view.tabs

                    PlasmaComponents.TabButton {
                        required property var modelData
                        readonly property int count: modelData.name === "attention"
                            ? view.buddy.content?.attention.items.length ?? 0 : view.inboxOf(modelData.name)?.due ?? 0

                        objectName: "tab"
                        text: count ? `${modelData.label} (${count})` : modelData.label
                        onClicked: view.buddy.setTab(modelData.name)
                    }
                }
            }

            RowLayout {
                visible: view.isInbox

                PlasmaComponents.TextField {
                    id: field

                    objectName: "field"
                    Layout.fillWidth: true
                    placeholderText: "Add a task…"
                    onAccepted: view.submit()
                }
                PlasmaComponents.ComboBox {
                    id: day

                    // Plasma's own size bindings for this control loop.
                    implicitHeight: field.implicitHeight
                    implicitWidth: Kirigami.Units.gridUnit * 6
                    model: [
                        { text: "Today", value: "today" },
                        { text: "Tomorrow", value: "tomorrow" },
                        { text: "Monday", value: "monday" }
                    ]
                    textRole: "text"
                    valueRole: "value"
                }
                PlasmaComponents.ToolButton {
                    display: PlasmaComponents.AbstractButton.IconOnly
                    enabled: field.text.trim() !== ""
                    icon.name: "list-add"
                    text: "Add task"
                    onClicked: view.submit()
                }
                PlasmaComponents.ToolButton {
                    display: PlasmaComponents.AbstractButton.IconOnly
                    enabled: view.inbox !== null
                    icon.name: "document-open"
                    text: "Open in Obsidian"
                    onClicked: Qt.openUrlExternally(view.inbox.url)

                    PlasmaComponents.ToolTip.text: text
                    PlasmaComponents.ToolTip.visible: hovered
                    PlasmaComponents.ToolTip.delay: Kirigami.Units.toolTipDelay
                }
            }
        }
    }

    contentItem: ColumnLayout {
        spacing: 0

        PlasmaComponents.Label {
            Layout.fillWidth: true
            Layout.margins: Kirigami.Units.largeSpacing
            color: Kirigami.Theme.negativeTextColor
            text: view.buddy.error
            visible: text !== ""
            wrapMode: Text.Wrap
        }

        TaskList {
            Layout.fillHeight: true
            Layout.fillWidth: true
            buddy: view.buddy
            inbox: view.inbox
            visible: view.isInbox
        }
        ReminderList {
            Layout.fillHeight: true
            Layout.fillWidth: true
            buddy: view.buddy
            visible: view.buddy.tab === "attention"
        }
        JournalPage {
            id: journal

            Layout.fillHeight: true
            Layout.fillWidth: true
            buddy: view.buddy
            visible: view.buddy.tab === "journal"
        }
    }

    footer: PlasmaExtras.PlasmoidHeading {
        position: PlasmaComponents.ToolBar.Footer
        visible: (view.inbox?.completed ?? 0) > 0

        contentItem: RowLayout {
            PlasmaComponents.Label {
                Layout.fillWidth: true
                Layout.leftMargin: Kirigami.Units.smallSpacing
                opacity: 0.75
                text: `${view.inbox?.completed ?? 0} completed`
            }
            PlasmaComponents.ToolButton {
                icon.name: "edit-clear-all"
                objectName: "clear"
                text: "Clear completed"
                onClicked: view.buddy.run(["clear", "--profile", view.buddy.tab])
            }
        }
    }
}
