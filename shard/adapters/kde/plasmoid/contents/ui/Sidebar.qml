pragma ComponentBehavior: Bound

import QtQuick
import QtQuick.Layouts
import QtQuick.Templates as T
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PlasmaComponents

// The tabs, down the side. Icons only when narrow, with names when there is room.
ColumnLayout {
    id: bar

    required property var tabs
    required property string current
    required property var profile
    property bool wide: false
    readonly property var icons: ({
        today: "weather-clear-symbolic",
        personal: "view-task",
        work: "applications-office-symbolic",
        reminders: "notifications-symbolic",
        journal: "document-edit-symbolic",
        sessions: "utilities-terminal-symbolic"
    })

    signal opened(string name)
    signal profileChosen(string name)

    spacing: Kirigami.Units.smallSpacing

    component SideButton: T.AbstractButton {
        id: button

        property int count: 0
        property bool selected: false

        Accessible.name: text
        Accessible.role: Accessible.PageTab
        Layout.fillWidth: true
        implicitHeight: Kirigami.Units.gridUnit * 2
        implicitWidth: bar.wide ? Kirigami.Units.gridUnit * 9 : implicitHeight

        PlasmaComponents.ToolTip.delay: Kirigami.Units.toolTipDelay
        PlasmaComponents.ToolTip.text: text
        PlasmaComponents.ToolTip.visible: hovered && !bar.wide

        background: Rectangle {
            border.color: Kirigami.Theme.highlightColor
            border.width: button.visualFocus ? 1 : 0
            color: button.selected ? Qt.alpha(Kirigami.Theme.highlightColor, 0.25)
                : Qt.alpha(Kirigami.Theme.textColor, button.hovered ? 0.08 : 0)
            radius: Kirigami.Units.cornerRadius
        }

        contentItem: Item {
            Kirigami.Icon {
                id: icon

                anchors.verticalCenter: parent.verticalCenter
                height: Kirigami.Units.iconSizes.smallMedium
                opacity: button.selected || button.hovered ? 1 : 0.75
                source: button.icon.name
                width: height
                x: bar.wide ? Kirigami.Units.largeSpacing : (parent.width - width) / 2
            }
            PlasmaComponents.Label {
                anchors.left: icon.right
                anchors.leftMargin: Kirigami.Units.largeSpacing
                anchors.right: badge.left
                anchors.verticalCenter: parent.verticalCenter
                elide: Text.ElideRight
                font.bold: button.selected
                text: button.text
                visible: bar.wide
            }
            Rectangle {
                id: badge

                anchors.right: parent.right
                anchors.rightMargin: bar.wide ? Kirigami.Units.largeSpacing : 1
                color: Kirigami.Theme.highlightColor
                height: number.implicitHeight
                radius: height / 2
                visible: button.count > 0
                width: Math.max(height, number.implicitWidth + Kirigami.Units.smallSpacing * 2)
                y: bar.wide ? (parent.height - height) / 2 : 1

                PlasmaComponents.Label {
                    id: number

                    anchors.centerIn: parent
                    color: Kirigami.Theme.highlightedTextColor
                    font.bold: true
                    font.pointSize: Kirigami.Theme.smallFont.pointSize * 0.9
                    objectName: "badge"
                    text: button.count
                }
            }
        }
    }

    Repeater {
        // A number, so new data does not rebuild the buttons.
        model: bar.tabs.length

        SideButton {
            required property int index
            readonly property var tab: bar.tabs[index] ?? null

            count: tab?.count ?? 0
            icon.name: bar.icons[tab?.name] ?? "view-list-symbolic"
            objectName: "tab"
            selected: tab?.name === bar.current
            text: tab?.label ?? ""
            onClicked: bar.opened(tab.name)
        }
    }

    Item {
        Layout.fillHeight: true
    }

    SideButton {
        id: profileButton

        icon.name: "user-identity"
        objectName: "profile"
        text: "This machine"
        onClicked: menu.popup(profileButton, 0, -menu.implicitHeight)

        PlasmaComponents.Menu {
            id: menu

            Repeater {
                model: [
                    { name: "launchpad", label: `Follow Launchpad (${bar.profile.launchpad})` },
                    { name: "personal", label: "Personal" },
                    { name: "work", label: "Work" },
                    { name: "both", label: "Both" }
                ]

                PlasmaComponents.MenuItem {
                    required property var modelData

                    checkable: true
                    checked: bar.profile.choice === modelData.name
                    text: modelData.label
                    onTriggered: bar.profileChosen(modelData.name)
                }
            }
        }
    }
}
