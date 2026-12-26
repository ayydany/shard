import QtQuick
import QtQuick.Layouts
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PlasmaComponents

// What sits in the panel: the icon, the next task when the settings ask for it,
// and how many other tasks are due.
MouseArea {
    id: button

    required property var buddy
    property bool vertical: false
    readonly property var settings: buddy.settings
    readonly property var next: buddy.inbox?.next ?? null
    readonly property int due: buddy.inbox?.due ?? 0
    readonly property bool showText: next !== null && !vertical
        && (settings.showTask === "always" || settings.showTask === "today" && next.label === "Today")

    Accessible.name: next ? `Inbox: ${label.text}` : "Inbox"
    Accessible.role: Accessible.Button
    Layout.minimumWidth: vertical ? 0 : row.implicitWidth
    Layout.preferredWidth: Layout.minimumWidth
    hoverEnabled: true
    onClicked: buddy.expanded = !buddy.expanded

    RowLayout {
        id: row

        anchors.centerIn: parent
        spacing: Kirigami.Units.smallSpacing

        Kirigami.Icon {
            Layout.preferredWidth: Kirigami.Units.iconSizes.roundedIconSize(button.vertical ? Math.min(button.width, button.height) : button.height)
            Layout.preferredHeight: Layout.preferredWidth
            active: button.containsMouse
            fallback: "view-task"
            isMask: String(source).endsWith("-symbolic.svg")
            source: button.buddy.error ? "data-warning" : button.settings.icon || Qt.resolvedUrl("../icons/obsidian-buddy-symbolic.svg")
        }
        ScrollingLabel {
            id: label

            fade: button.settings.fade
            hovered: button.containsMouse
            maxWidth: button.settings.maxWidth
            objectName: "next"
            scrollMode: button.settings.scrollMode
            scrolling: button.settings.scrolling
            speed: button.settings.scrollSpeed
            text: button.next ? (button.next.label ? `${button.next.label}: ${button.next.plain}` : button.next.plain) : ""
            visible: button.showText
        }
        PlasmaComponents.Label {
            objectName: "count"
            opacity: 0.75
            // Next to a due task it counts the others. On its own, all of them.
            text: button.showText ? `+${button.due - 1}` : button.due
            visible: button.due > (button.showText ? 1 : 0) && !button.vertical
        }
    }
}
