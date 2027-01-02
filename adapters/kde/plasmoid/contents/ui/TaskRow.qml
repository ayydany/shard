import QtQuick
import QtQuick.Layouts
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PlasmaComponents

RowLayout {
    id: row

    required property var actions
    required property int depth
    required property bool open
    required property string inbox
    // Shown behind the task when several inboxes are mixed.
    property string tag: ""
    required property var task
    readonly property int childrenDone: task.children.filter(child => child.done).length

    // The text being typed, or null when the task is not being edited. The list
    // keeps it, so it survives a refresh.
    property var draft: null

    signal toggleOpen()
    signal edit(var draft)
    signal pickDay()
    signal pickTag(string name)

    function save() {
        const text = field.text.trim();
        if (text && text !== task.text) {
            actions.editTask(inbox, task.id, text);
        }
        edit(null);
    }

    spacing: Kirigami.Units.smallSpacing

    HoverHandler {
        id: hover
    }

    TapHandler {
        acceptedButtons: Qt.RightButton
        onTapped: menu.popup()
    }

    FontMetrics {
        id: metrics

        font: label.font
    }

    PlasmaComponents.CheckBox {
        objectName: "check"
        Accessible.name: row.task.plain
        Layout.alignment: Qt.AlignTop
        Layout.leftMargin: Kirigami.Units.largeSpacing + row.depth * Kirigami.Units.gridUnit
        // Centred on the first line of text.
        Layout.topMargin: Kirigami.Units.smallSpacing + Math.ceil((metrics.height - implicitHeight) / 2) + 1
        checked: row.task.done
        indicator: Rectangle {
            readonly property var box: parent

            border.color: box.checked || box.hovered || box.visualFocus ? Kirigami.Theme.highlightColor : Qt.alpha(Kirigami.Theme.textColor, 0.45)
            border.width: 2
            color: box.checked ? Kirigami.Theme.highlightColor : "transparent"
            // The control takes its clickable size from these.
            implicitHeight: implicitWidth
            implicitWidth: Math.round(Kirigami.Units.gridUnit * 0.95)
            radius: width / 2

            Kirigami.Icon {
                anchors.centerIn: parent
                color: Kirigami.Theme.highlightedTextColor
                height: width
                isMask: true
                source: "dialog-ok-apply"
                visible: parent.box.checked
                width: Math.round(parent.width * 0.75)
            }
        }
        onToggled: row.actions.setDone(row.inbox, row.task.id, checked)
    }

    ColumnLayout {
        Layout.bottomMargin: Kirigami.Units.smallSpacing
        Layout.fillWidth: true
        Layout.topMargin: Kirigami.Units.smallSpacing
        opacity: row.task.done ? 0.6 : 1
        spacing: Kirigami.Units.smallSpacing
        visible: row.draft === null

        PlasmaComponents.Label {
            id: label

            Layout.fillWidth: true
            font.strikeout: row.task.done
            linkColor: Kirigami.Theme.linkColor
            text: row.task.html
            textFormat: Text.RichText
            wrapMode: Text.Wrap
            onLinkActivated: link => Qt.openUrlExternally(link)

            TapHandler {
                onDoubleTapped: row.edit(row.task.text)
            }

            HoverHandler {
                cursorShape: parent.hoveredLink ? Qt.PointingHandCursor : Qt.ArrowCursor
            }
        }
        Flow {
            Layout.fillWidth: true
            spacing: Kirigami.Units.smallSpacing
            visible: row.task.tags.length > 0

            Repeater {
                model: row.task.tags

                TagLabel {
                    required property string modelData

                    name: modelData
                    objectName: "tag"
                    onClicked: row.pickTag(modelData)
                }
            }
        }
    }

    PlasmaComponents.TextField {
        id: field

        Layout.fillWidth: true
        objectName: "editField"
        visible: row.draft !== null
        onAccepted: row.save()
        onTextEdited: row.edit(text)
        Component.onCompleted: {
            if (row.draft !== null) {
                text = row.draft;
                forceActiveFocus(Qt.OtherFocusReason);
            }
        }
        Keys.onEscapePressed: row.edit(null)
    }

    onDraftChanged: {
        if (draft !== null && !field.activeFocus) {
            field.text = draft;
            field.forceActiveFocus(Qt.OtherFocusReason);
        }
    }

    PlasmaComponents.Label {
        Layout.alignment: Qt.AlignTop
        Layout.topMargin: Kirigami.Units.smallSpacing
        opacity: 0.6
        text: row.tag
        visible: text !== ""
    }

    PlasmaComponents.ToolButton {
        Layout.alignment: Qt.AlignTop
        icon.name: row.open ? "arrow-up" : "arrow-down"
        text: `${row.childrenDone}/${row.task.children.length}`
        objectName: "expand"
        visible: row.task.children.length > 0
        onClicked: row.toggleOpen()
    }

    PlasmaComponents.ToolButton {
        id: more

        objectName: "more"
        Layout.alignment: Qt.AlignTop
        Layout.rightMargin: Kirigami.Units.smallSpacing
        display: PlasmaComponents.AbstractButton.IconOnly
        icon.name: "view-more-symbolic"
        // Keeps its space, so text does not rewrap under the pointer.
        opacity: hover.hovered || activeFocus || menu.visible ? 1 : 0
        text: "Task actions"
        visible: row.draft === null
        onClicked: menu.popup(more, 0, more.height)

        PlasmaComponents.Menu {
            id: menu

            PlasmaComponents.MenuItem {
                icon.name: "document-edit"
                text: "Edit"
                onTriggered: row.edit(row.task.text)
            }
            PlasmaComponents.MenuSeparator {
                visible: row.depth === 0
                height: visible ? implicitHeight : 0
            }
            Repeater {
                model: row.depth === 0 ? ["Today", "Tomorrow", "Monday"] : []

                PlasmaComponents.MenuItem {
                    required property string modelData

                    text: `Move to ${modelData}`
                    onTriggered: row.actions.moveTask(row.inbox, row.task.id, modelData.toLowerCase())
                }
            }
            PlasmaComponents.MenuItem {
                height: visible ? implicitHeight : 0
                icon.name: "view-calendar-day"
                text: "Move to a date…"
                visible: row.depth === 0
                onTriggered: row.pickDay()
            }
            PlasmaComponents.MenuSeparator {}
            PlasmaComponents.MenuItem {
                icon.name: "edit-delete"
                text: row.task.children.length ? "Delete with subtasks" : "Delete"
                onTriggered: row.actions.deleteTask(row.inbox, row.task.id, row.task.plain)
            }
        }
    }
}
