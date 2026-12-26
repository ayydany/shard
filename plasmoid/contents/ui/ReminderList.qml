pragma ComponentBehavior: Bound

import QtQuick
import QtQuick.Layouts
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PlasmaComponents
import org.kde.plasma.extras as PlasmaExtras

// The vault's own reminders. They come from Obsidian, so they can be out of date.
ColumnLayout {
    id: view

    required property var buddy
    readonly property var attention: buddy.content?.attention ?? null

    spacing: 0

    PlasmaComponents.Label {
        Layout.fillWidth: true
        Layout.margins: Kirigami.Units.largeSpacing
        objectName: "stale"
        opacity: 0.75
        text: view.attention?.error ? `${view.attention.error} ${view.attention.checked ? `Last checked ${view.attention.checked}.` : "Open it to load your reminders."}` : ""
        visible: text !== ""
        wrapMode: Text.Wrap
    }

    PlasmaComponents.ScrollView {
        Layout.fillHeight: true
        Layout.fillWidth: true
        PlasmaComponents.ScrollBar.horizontal.policy: PlasmaComponents.ScrollBar.AlwaysOff

        ListView {
            id: list

            objectName: "reminders"
            boundsBehavior: Flickable.StopAtBounds
            clip: true
            model: view.attention?.items ?? []
            topMargin: Kirigami.Units.smallSpacing

            delegate: RowLayout {
                id: row

                required property var modelData

                spacing: Kirigami.Units.smallSpacing
                width: ListView.view.width

                Kirigami.Icon {
                    Layout.leftMargin: Kirigami.Units.largeSpacing
                    Layout.preferredHeight: Kirigami.Units.iconSizes.small
                    Layout.preferredWidth: Kirigami.Units.iconSizes.small
                    color: row.modelData.level === "danger" ? Kirigami.Theme.negativeTextColor
                        : row.modelData.level === "warning" ? Kirigami.Theme.neutralTextColor : Kirigami.Theme.textColor
                    isMask: true
                    source: row.modelData.level === "info" ? "dialog-information-symbolic" : "dialog-warning-symbolic"
                }
                PlasmaComponents.Label {
                    Layout.fillWidth: true
                    linkColor: Kirigami.Theme.linkColor
                    text: row.modelData.html
                    textFormat: Text.RichText
                    wrapMode: Text.Wrap
                    onLinkActivated: link => Qt.openUrlExternally(link)
                }
                PlasmaComponents.ToolButton {
                    icon.name: "document-edit"
                    objectName: "write"
                    text: "Write"
                    visible: String(row.modelData.key).startsWith("journal-")
                    onClicked: view.buddy.setTab("journal")
                }
                PlasmaComponents.ToolButton {
                    Layout.rightMargin: Kirigami.Units.smallSpacing
                    display: PlasmaComponents.AbstractButton.IconOnly
                    icon.name: "dialog-close"
                    objectName: "dismiss"
                    text: "Dismiss"
                    visible: Boolean(row.modelData.key) && !view.attention.error
                    onClicked: view.buddy.run(["dismiss", "--", row.modelData.key])

                    PlasmaComponents.ToolTip.delay: Kirigami.Units.toolTipDelay
                    PlasmaComponents.ToolTip.text: text
                    PlasmaComponents.ToolTip.visible: hovered
                }
            }

            PlasmaExtras.PlaceholderMessage {
                anchors.centerIn: parent
                iconName: "checkmark"
                text: "Nothing needs your attention"
                visible: list.count === 0 && view.attention !== null && !view.attention.error
                width: parent.width - Kirigami.Units.gridUnit * 4
            }
        }
    }
}
