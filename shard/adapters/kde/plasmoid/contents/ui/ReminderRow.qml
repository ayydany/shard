import QtQuick
import QtQuick.Layouts
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PlasmaComponents

RowLayout {
    id: row

    required property var actions
    required property var reminder

    signal openTab(string name)

    spacing: Kirigami.Units.smallSpacing

    Kirigami.Icon {
        Layout.leftMargin: Kirigami.Units.largeSpacing
        Layout.preferredHeight: Kirigami.Units.iconSizes.small
        Layout.preferredWidth: Kirigami.Units.iconSizes.small
        color: row.reminder.level === "danger" ? Kirigami.Theme.negativeTextColor
            : row.reminder.level === "warning" ? Kirigami.Theme.neutralTextColor : Kirigami.Theme.textColor
        isMask: true
        source: row.reminder.level === "info" ? "dialog-information-symbolic" : "dialog-warning-symbolic"
    }
    PlasmaComponents.Label {
        Layout.fillWidth: true
        linkColor: Kirigami.Theme.linkColor
        text: row.reminder.html
        textFormat: Text.RichText
        wrapMode: Text.Wrap
        onLinkActivated: link => Qt.openUrlExternally(link)
    }
    PlasmaComponents.ToolButton {
        icon.name: "document-edit"
        objectName: "write"
        text: "Write"
        visible: row.reminder.journal
        onClicked: row.openTab("journal")
    }
    PlasmaComponents.ToolButton {
        Layout.rightMargin: Kirigami.Units.smallSpacing
        display: PlasmaComponents.AbstractButton.IconOnly
        icon.name: "dialog-close"
        objectName: "dismiss"
        text: "Dismiss"
        visible: Boolean(row.reminder.key)
        onClicked: row.actions.dismiss(row.reminder.key)

        PlasmaComponents.ToolTip.delay: Kirigami.Units.toolTipDelay
        PlasmaComponents.ToolTip.text: text
        PlasmaComponents.ToolTip.visible: hovered
    }
}
