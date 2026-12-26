import QtQuick
import QtQuick.Layouts
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PlasmaComponents

// What sits in the panel: the icon, the next task, and how many more are due.
MouseArea {
    id: button

    required property var desk
    property bool vertical: false
    readonly property var next: desk.inbox?.next ?? null

    Accessible.name: next ? `Inbox: ${label.text}` : "Inbox"
    Accessible.role: Accessible.Button
    Layout.minimumWidth: vertical ? 0 : row.implicitWidth
    Layout.preferredWidth: Layout.minimumWidth
    hoverEnabled: true
    onClicked: desk.expanded = !desk.expanded

    RowLayout {
        id: row

        anchors.centerIn: parent
        spacing: Kirigami.Units.smallSpacing

        Kirigami.Icon {
            Layout.preferredWidth: Kirigami.Units.iconSizes.roundedIconSize(button.vertical ? Math.min(button.width, button.height) : button.height)
            Layout.preferredHeight: Layout.preferredWidth
            active: button.containsMouse
            source: button.desk.error ? "data-warning" : "view-task"
        }
        PlasmaComponents.Label {
            id: label

            Layout.maximumWidth: Kirigami.Units.gridUnit * 14
            elide: Text.ElideRight
            maximumLineCount: 1
            objectName: "next"
            text: button.next ? (button.next.label ? `${button.next.label}: ${button.next.plain}` : button.next.plain) : ""
            textFormat: Text.PlainText
            visible: text !== "" && !button.vertical
        }
        PlasmaComponents.Label {
            objectName: "more"
            opacity: 0.75
            text: `+${(button.desk.inbox?.due ?? 0) - 1}`
            visible: (button.desk.inbox?.due ?? 0) > 1 && !button.vertical
        }
    }
}
