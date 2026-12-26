pragma ComponentBehavior: Bound

import QtQuick
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PlasmaComponents
import org.kde.plasma.extras as PlasmaExtras

PlasmaComponents.ScrollView {
    id: view

    required property var buddy
    required property var inbox
    property var openTasks: ({})

    // Headings, tasks and opened subtasks as one flat list.
    readonly property var rows: {
        const rows = [];
        const add = (task, depth) => {
            rows.push({ task, depth });
            if (view.openTasks[task.id]) {
                task.children.forEach(child => add(child, depth + 1));
            }
        };
        for (const group of inbox?.groups ?? []) {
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

    PlasmaComponents.ScrollBar.horizontal.policy: PlasmaComponents.ScrollBar.AlwaysOff

    ListView {
        id: list

        objectName: "list"
        bottomMargin: Kirigami.Units.smallSpacing
        boundsBehavior: Flickable.StopAtBounds
        clip: true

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
                    buddy: view.buddy
                    depth: row.modelData.depth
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
            visible: list.count === 0 && view.inbox !== null
            width: parent.width - Kirigami.Units.gridUnit * 4
        }
    }
}
