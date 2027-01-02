import QtQuick
import QtQuick.Layouts
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PlasmaComponents

// Offers to take back the last change for a few seconds.
Rectangle {
    id: bar

    required property var actions

    color: Qt.alpha(Kirigami.Theme.highlightColor, 0.2)
    implicitHeight: row.implicitHeight + Kirigami.Units.smallSpacing * 2
    radius: Kirigami.Units.cornerRadius * 1.5
    visible: actions?.undoToken !== "" && actions !== null

    HoverHandler {
        id: hover
    }

    Timer {
        interval: 10000
        running: bar.visible && !hover.hovered
        onTriggered: bar.actions.forgetUndo()
    }

    RowLayout {
        id: row

        anchors.fill: parent
        anchors.margins: Kirigami.Units.smallSpacing

        PlasmaComponents.Label {
            Layout.fillWidth: true
            Layout.leftMargin: Kirigami.Units.smallSpacing
            elide: Text.ElideRight
            objectName: "undoText"
            text: bar.actions?.undoText ?? ""
            textFormat: Text.PlainText
        }
        PlasmaComponents.ToolButton {
            icon.name: "edit-undo"
            objectName: "undo"
            text: "Undo"
            onClicked: bar.actions.undo()
        }
    }
}
