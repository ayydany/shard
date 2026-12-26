import QtQuick
import QtQuick.Layouts
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PlasmaComponents

RowLayout {
    id: row

    required property var buddy
    required property int depth
    required property bool open
    required property var task
    readonly property int childrenDone: task.children.filter(child => child.done).length

    signal toggleOpen()

    spacing: Kirigami.Units.smallSpacing

    HoverHandler {
        id: hover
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
        Layout.topMargin: Kirigami.Units.smallSpacing + Math.round((metrics.height - implicitHeight) / 2)
        checked: row.task.done
        onToggled: row.buddy.run([checked ? "done" : "undone", "--profile", row.buddy.profile, row.task.id])
    }

    PlasmaComponents.Label {
        id: label

        Layout.bottomMargin: Kirigami.Units.smallSpacing
        Layout.fillWidth: true
        Layout.topMargin: Kirigami.Units.smallSpacing
        font.strikeout: row.task.done
        linkColor: Kirigami.Theme.linkColor
        opacity: row.task.done ? 0.6 : 1
        text: row.task.html
        textFormat: Text.RichText
        wrapMode: Text.Wrap
        onLinkActivated: link => Qt.openUrlExternally(link)

        HoverHandler {
            cursorShape: parent.hoveredLink ? Qt.PointingHandCursor : Qt.ArrowCursor
        }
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
        icon.name: "view-calendar-day"
        // Keeps its space, so text does not rewrap under the pointer.
        opacity: hover.hovered || activeFocus || menu.visible ? 1 : 0
        text: "Move to another day"
        visible: row.depth === 0
        onClicked: menu.popup(more, 0, more.height)

        PlasmaComponents.Menu {
            id: menu

            Repeater {
                model: ["Today", "Tomorrow", "Monday"]

                PlasmaComponents.MenuItem {
                    required property string modelData

                    text: `Move to ${modelData}`
                    onTriggered: row.buddy.run(["move", "--profile", row.buddy.profile, row.task.id, modelData.toLowerCase()])
                }
            }
        }
    }
}
