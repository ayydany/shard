import QtQuick
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PlasmaComponents

// One #tag of a task. Clicking it shows only the tasks that have it.
PlasmaComponents.AbstractButton {
    id: tag

    required property string name

    Accessible.name: text
    bottomPadding: topPadding
    leftPadding: Kirigami.Units.smallSpacing * 1.5
    rightPadding: leftPadding
    text: `#${name}`
    topPadding: 1

    background: Rectangle {
        color: Qt.alpha(Kirigami.Theme.highlightColor, tag.hovered || tag.visualFocus || tag.checked ? 0.35 : 0.18)
        radius: height / 2
    }
    contentItem: PlasmaComponents.Label {
        font: Kirigami.Theme.smallFont
        text: tag.text
        textFormat: Text.PlainText
    }

    HoverHandler {
        cursorShape: Qt.PointingHandCursor
    }
}
