import QtQuick
import QtQuick.Layouts
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PlasmaComponents

// An agent session, with what comes next in it.
ColumnLayout {
    id: row

    required property var session

    spacing: Kirigami.Units.smallSpacing

    PlasmaComponents.Label {
        Layout.fillWidth: true
        Layout.leftMargin: Kirigami.Units.largeSpacing
        Layout.rightMargin: Kirigami.Units.largeSpacing
        Layout.topMargin: Kirigami.Units.largeSpacing
        font.bold: true
        text: row.session.title
        textFormat: Text.PlainText
        wrapMode: Text.Wrap
    }
    PlasmaComponents.Label {
        Layout.fillWidth: true
        Layout.leftMargin: Kirigami.Units.largeSpacing
        Layout.rightMargin: Kirigami.Units.largeSpacing
        elide: Text.ElideRight
        maximumLineCount: 3
        opacity: 0.75
        text: row.session.next
        textFormat: Text.PlainText
        visible: text !== ""
        wrapMode: Text.Wrap
    }
    Flow {
        Layout.fillWidth: true
        Layout.leftMargin: Kirigami.Units.smallSpacing

        Repeater {
            model: row.session.links

            PlasmaComponents.ToolButton {
                required property var modelData

                icon.name: modelData.url.startsWith("https:") ? "vcs-merge-request" : "document-open"
                objectName: "link"
                text: modelData.label
                onClicked: Qt.openUrlExternally(modelData.url)
            }
        }
    }
}
