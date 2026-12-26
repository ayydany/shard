pragma ComponentBehavior: Bound

import QtQuick
import QtQuick.Layouts
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PlasmaComponents
import org.kde.plasma.extras as PlasmaExtras

PlasmaExtras.Representation {
    id: view

    required property var desk
    property var openTasks: ({})
    readonly property var profiles: ["personal", "work"]

    // Headings, tasks and opened subtasks as one flat list.
    readonly property var rows: {
        const rows = [];
        const add = (task, depth) => {
            rows.push({ task, depth });
            if (view.openTasks[task.id]) {
                task.children.forEach(child => add(child, depth + 1));
            }
        };
        for (const group of desk.inbox?.groups ?? []) {
            rows.push({ label: group.label });
            group.tasks.forEach(task => add(task, 0));
        }
        return rows;
    }

    onRowsChanged: {
        const y = list.contentY;
        list.model = rows;
        list.contentY = Math.max(0, Math.min(y, list.contentHeight - list.height));
    }

    Layout.minimumWidth: Kirigami.Units.gridUnit * 20
    Layout.preferredWidth: Kirigami.Units.gridUnit * 24
    Layout.minimumHeight: Kirigami.Units.gridUnit * 18
    Layout.preferredHeight: Kirigami.Units.gridUnit * 26
    collapseMarginsHint: true

    function submit() {
        const text = field.text.trim();
        if (text) {
            desk.run(["add", "--profile", desk.profile, "--date", day.currentValue, "--", text], () => field.clear());
        }
    }

    function focusField() {
        field.forceActiveFocus(Qt.ShortcutFocusReason);
    }

    Component.onCompleted: focusField()

    Connections {
        target: view.desk
        function onExpandedChanged() {
            if (view.desk.expanded) {
                view.desk.reload(false);
                Qt.callLater(view.focusField);
            }
        }
    }

    header: PlasmaExtras.PlasmoidHeading {
        contentItem: ColumnLayout {
            spacing: Kirigami.Units.smallSpacing

            RowLayout {
                PlasmaComponents.TabBar {
                    Layout.fillWidth: true
                    currentIndex: view.profiles.indexOf(view.desk.profile)

                    Repeater {
                        model: ["Personal", "Work"]

                        PlasmaComponents.TabButton {
                            required property int index
                            required property string modelData

                            text: {
                                const due = view.desk.inboxes.find(entry => entry.profile === view.profiles[index])?.due ?? 0;
                                return due ? `${modelData} (${due})` : modelData;
                            }
                            onClicked: view.desk.setProfile(view.profiles[index])
                        }
                    }
                }
                PlasmaComponents.ToolButton {
                    display: PlasmaComponents.AbstractButton.IconOnly
                    icon.name: "document-open"
                    text: "Open in Obsidian"
                    onClicked: Qt.openUrlExternally(view.desk.inbox.url)
                    enabled: view.desk.inbox !== null

                    PlasmaComponents.ToolTip.text: text
                    PlasmaComponents.ToolTip.visible: hovered
                    PlasmaComponents.ToolTip.delay: Kirigami.Units.toolTipDelay
                }
            }

            RowLayout {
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
            }
        }
    }

    contentItem: ColumnLayout {
        spacing: 0

        PlasmaComponents.Label {
            Layout.fillWidth: true
            Layout.margins: Kirigami.Units.largeSpacing
            color: Kirigami.Theme.negativeTextColor
            text: view.desk.error
            visible: text !== ""
            wrapMode: Text.Wrap
        }

        PlasmaComponents.ScrollView {
            Layout.fillWidth: true
            Layout.fillHeight: true
            PlasmaComponents.ScrollBar.horizontal.policy: PlasmaComponents.ScrollBar.AlwaysOff

            ListView {
                id: list

                objectName: "list"
                bottomMargin: Kirigami.Units.smallSpacing
                boundsBehavior: Flickable.StopAtBounds
                clip: true
                reuseItems: false

                delegate: Loader {
                    id: row

                    required property var modelData

                    width: ListView.view.width
                    sourceComponent: modelData.task ? taskRow : headingRow

                    Component {
                        id: headingRow

                        PlasmaExtras.Heading {
                            leftPadding: Kirigami.Units.largeSpacing
                            level: 5
                            opacity: 0.75
                            text: row.modelData.label
                            topPadding: Kirigami.Units.largeSpacing
                        }
                    }

                    Component {
                        id: taskRow

                        TaskRow {
                            depth: row.modelData.depth
                            desk: view.desk
                            open: view.openTasks[task.id] === true
                            task: row.modelData.task
                            onToggleOpen: view.openTasks = Object.assign({}, view.openTasks, { [task.id]: !open })
                        }
                    }
                }

                PlasmaExtras.PlaceholderMessage {
                    anchors.centerIn: parent
                    iconName: "checkmark"
                    text: "Nothing in this inbox"
                    visible: list.count === 0 && view.desk.error === "" && view.desk.inbox !== null
                    width: parent.width - Kirigami.Units.gridUnit * 4
                }
            }
        }
    }

    footer: PlasmaExtras.PlasmoidHeading {
        position: PlasmaComponents.ToolBar.Footer
        visible: (view.desk.inbox?.completed ?? 0) > 0

        contentItem: RowLayout {
            PlasmaComponents.Label {
                Layout.fillWidth: true
                Layout.leftMargin: Kirigami.Units.smallSpacing
                opacity: 0.75
                text: `${view.desk.inbox?.completed ?? 0} completed`
            }
            PlasmaComponents.ToolButton {
                icon.name: "edit-clear-all"
                text: "Clear completed"
                objectName: "clear"
                onClicked: view.desk.run(["clear", "--profile", view.desk.profile])
            }
        }
    }
}
