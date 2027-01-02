import QtQuick
import QtQuick.Layouts
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PlasmaComponents

// Offers a newer release. Nothing installs without a click.
Rectangle {
    id: bar

    required property var actions
    required property string version

    color: Qt.alpha(Kirigami.Theme.highlightColor, 0.2)
    implicitHeight: row.implicitHeight + Kirigami.Units.smallSpacing * 2
    radius: Kirigami.Units.cornerRadius * 1.5

    RowLayout {
        id: row

        anchors.fill: parent
        anchors.margins: Kirigami.Units.smallSpacing

        PlasmaComponents.Label {
            Layout.fillWidth: true
            Layout.leftMargin: Kirigami.Units.smallSpacing
            elide: Text.ElideRight
            objectName: "updateText"
            text: bar.actions?.updating ? `Updating to ${bar.version}…` : `Shard ${bar.version} is out`
            textFormat: Text.PlainText
        }
        PlasmaComponents.ToolButton {
            enabled: !bar.actions?.updating
            icon.name: "update-none"
            objectName: "update"
            text: "Update"
            onClicked: bar.actions.update()

            PlasmaComponents.ToolTip.delay: Kirigami.Units.toolTipDelay
            PlasmaComponents.ToolTip.text: "Plasma restarts for a moment. Your windows stay open."
            PlasmaComponents.ToolTip.visible: hovered
        }
    }
}
