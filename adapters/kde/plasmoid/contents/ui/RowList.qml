pragma ComponentBehavior: Bound

import QtQuick
import QtQuick.Layouts
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PlasmaComponents
import org.kde.plasma.extras as PlasmaExtras

// Draws the rows of any list tab. See overview.go for what they contain.
PlasmaComponents.ScrollView {
    id: view

    required property var actions
    required property var tab
    property var openTasks: ({})
    // The one task being edited: { id, draft }.
    property var editing: null

    // Shows only the tasks with this tag, or everything when it is empty.
    property string tag: ""

    signal openTab(string name)
    signal pickTag(string name)

    // Like Obsidian, this does not tell #Home from #home.
    function hasTag(task, tag) {
        return task.tags.some(name => name.toLowerCase() === tag) || task.children.some(child => hasTag(child, tag));
    }

    // The tab's rows, with the subtasks of opened tasks between them.
    readonly property var rows: {
        const rows = [];
        const add = (row, depth) => {
            rows.push(Object.assign({ depth }, row));
            if (row.type === "task" && view.openTasks[row.task.id]) {
                row.task.children.forEach(task => add(Object.assign({}, row, { task, tag: "" }), depth + 1));
            }
        };
        const all = tab?.rows ?? [];
        // A heading stays while there is still a task under it.
        const tagged = all.filter(row => row.type === "heading" || row.type === "task" && hasTag(row.task, tag))
            .filter((row, i, kept) => row.type === "task" || kept[i + 1]?.type === "task");
        (tag ? tagged : all).forEach(row => add(row, 0));
        // Rows between two headings share one card.
        const inCard = row => row !== undefined && !["heading", "note", "clear"].includes(row.type);
        rows.forEach((row, i) => {
            row.card = inCard(row);
            row.first = row.card && !inCard(rows[i - 1]);
            row.last = row.card && !inCard(rows[i + 1]);
        });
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

        readonly property var looks: ({
            heading: headingLook, note: noteLook, task: taskLook, reminder: reminderLook, session: sessionLook, link: linkLook,
            clear: clearLook, story: storyLook
        })

        objectName: "list"
        bottomMargin: Kirigami.Units.largeSpacing
        boundsBehavior: Flickable.StopAtBounds
        clip: true

        delegate: Item {
            id: row

            required property var modelData
            readonly property real pad: modelData.card ? Kirigami.Units.smallSpacing : 0

            implicitHeight: look.implicitHeight + (modelData.first ? pad : 0) + (modelData.last ? pad : 0)
            width: ListView.view.width

            Rectangle {
                readonly property real corner: Kirigami.Units.cornerRadius * 1.5

                anchors.fill: parent
                bottomLeftRadius: row.modelData.last ? corner : 0
                bottomRightRadius: bottomLeftRadius
                color: Qt.alpha(Kirigami.Theme.textColor, 0.05)
                topLeftRadius: row.modelData.first ? corner : 0
                topRightRadius: topLeftRadius
                visible: row.modelData.card
            }
            Rectangle {
                anchors.fill: look
                color: Qt.alpha(Kirigami.Theme.textColor, 0.05)
                visible: row.modelData.card && hover.hovered
            }
            HoverHandler {
                id: hover
            }
            Loader {
                id: look

                readonly property var modelData: row.modelData

                sourceComponent: list.looks[row.modelData.type]
                width: parent.width
                y: row.modelData.first ? row.pad : 0
            }
        }

        PlasmaExtras.PlaceholderMessage {
            anchors.centerIn: parent
            iconName: "checkmark"
            text: view.tab?.empty ?? ""
            visible: list.count === 0 && text !== ""
            width: parent.width - Kirigami.Units.gridUnit * 4
        }
    }

    Component {
        id: headingLook

        PlasmaExtras.Heading {
            readonly property var row: parent.modelData

            bottomPadding: Kirigami.Units.smallSpacing
            font.bold: true
            leftPadding: Kirigami.Units.smallSpacing
            level: 5
            opacity: 0.6
            text: row.text
            topPadding: Kirigami.Units.largeSpacing
        }
    }

    Component {
        id: noteLook

        PlasmaComponents.Label {
            readonly property var row: parent.modelData

            leftPadding: Kirigami.Units.smallSpacing
            objectName: "note"
            opacity: 0.75
            text: row.text
            topPadding: Kirigami.Units.largeSpacing
            wrapMode: Text.Wrap
        }
    }

    Component {
        id: taskLook

        TaskRow {
            readonly property var row: parent.modelData

            actions: view.actions
            depth: row.depth
            draft: view.editing?.id === row.task.id ? view.editing.draft : null
            inbox: row.inbox
            open: view.openTasks[row.task.id] === true
            tag: row.tag
            task: row.task
            onEdit: draft => view.editing = draft === null ? null : { id: row.task.id, draft }
            onPickDay: picker.openFor(day => view.actions.moveTask(row.inbox, row.task.id, day))
            onPickTag: name => view.pickTag(name)
            onToggleOpen: view.openTasks = Object.assign({}, view.openTasks, { [row.task.id]: !open })
        }
    }

    Component {
        id: reminderLook

        ReminderRow {
            actions: view.actions
            reminder: parent.modelData
            onOpenTab: name => view.openTab(name)
        }
    }

    Component {
        id: sessionLook

        SessionRow {
            session: parent.modelData
        }
    }

    Component {
        id: linkLook

        RowLayout {
            id: linkRow

            readonly property var row: parent.modelData

            spacing: Kirigami.Units.smallSpacing

            Kirigami.Icon {
                Layout.leftMargin: Kirigami.Units.largeSpacing
                Layout.preferredHeight: Kirigami.Units.iconSizes.small
                Layout.preferredWidth: Kirigami.Units.iconSizes.small
                source: linkRow.row.icon
            }
            PlasmaComponents.Label {
                Layout.fillWidth: true
                elide: Text.ElideRight
                text: linkRow.row.text
                textFormat: Text.PlainText
            }
            PlasmaComponents.ToolButton {
                Layout.rightMargin: Kirigami.Units.smallSpacing
                objectName: "go"
                text: linkRow.row.action
                onClicked: view.openTab(linkRow.row.tab)
            }
        }
    }

    Component {
        id: clearLook

        ColumnLayout {
            readonly property var row: parent.modelData

            spacing: Kirigami.Units.largeSpacing

            Kirigami.Icon {
                Layout.alignment: Qt.AlignHCenter
                Layout.preferredHeight: Kirigami.Units.iconSizes.huge
                Layout.preferredWidth: Kirigami.Units.iconSizes.huge
                Layout.topMargin: Kirigami.Units.gridUnit
                color: Kirigami.Theme.highlightColor
                isMask: true
                source: Qt.resolvedUrl("../icons/shard-symbolic.svg")
            }
            PlasmaComponents.Label {
                Layout.bottomMargin: Kirigami.Units.gridUnit
                Layout.fillWidth: true
                horizontalAlignment: Text.AlignHCenter
                objectName: "clearText"
                text: parent.row.text
                textFormat: Text.PlainText
                wrapMode: Text.Wrap
            }
        }
    }

    Component {
        id: storyLook

        RowLayout {
            readonly property var row: parent.modelData

            spacing: Kirigami.Units.largeSpacing

            Kirigami.Icon {
                Layout.alignment: Qt.AlignTop
                Layout.leftMargin: Kirigami.Units.largeSpacing
                Layout.preferredHeight: Kirigami.Units.iconSizes.small
                Layout.preferredWidth: Kirigami.Units.iconSizes.small
                Layout.topMargin: Kirigami.Units.smallSpacing
                opacity: 0.75
                source: parent.row.icon
            }
            PlasmaComponents.Label {
                Layout.bottomMargin: Kirigami.Units.smallSpacing
                Layout.fillWidth: true
                Layout.rightMargin: Kirigami.Units.largeSpacing
                Layout.topMargin: Kirigami.Units.smallSpacing
                linkColor: Kirigami.Theme.linkColor
                text: parent.row.html
                textFormat: Text.RichText
                wrapMode: Text.Wrap
                onLinkActivated: link => Qt.openUrlExternally(link)
            }
        }
    }

    DayPicker {
        id: picker
    }
}
