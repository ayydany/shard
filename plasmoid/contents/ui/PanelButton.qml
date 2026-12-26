import QtQuick
import QtQuick.Layouts
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PlasmaComponents

// What sits in the panel. The gem's colour says whether anything needs you, and
// the text says what, one thing at a time.
MouseArea {
    id: button

    required property var buddy
    property bool vertical: false
    property int turn: 0
    readonly property var settings: buddy.settings
    readonly property var bar: buddy.content?.bar ?? { items: [], now: false, count: 0, level: "idle" }
    readonly property string itemsKey: JSON.stringify(bar.items)
    readonly property bool showText: bar.items.length > 0 && !vertical
        && (settings.showTask === "always" || settings.showTask === "today" && bar.now)
    readonly property bool takesTurns: showText && settings.rotate && bar.items.length > 1

    Accessible.name: showText ? `Obsidian Buddy: ${label.text}` : "Obsidian Buddy"
    Accessible.role: Accessible.Button
    Layout.minimumWidth: vertical ? 0 : row.implicitWidth
    Layout.preferredWidth: Layout.minimumWidth
    hoverEnabled: true
    onItemsKeyChanged: turn = 0
    onClicked: buddy.expanded = !buddy.expanded

    function nextTurn() {
        // Stay on the text that someone is pointing at.
        if (takesTurns && !containsMouse && !swap.running) {
            swap.start();
        }
    }

    // Text that scrolls gives up its turn after one round instead.
    Timer {
        interval: 8000
        repeat: true
        running: button.takesTurns && !label.moving
        onTriggered: button.nextTurn()
    }

    SequentialAnimation {
        id: swap

        NumberAnimation {
            duration: Kirigami.Units.longDuration
            property: "opacity"
            target: label
            to: 0
        }
        ScriptAction {
            script: button.turn = (button.turn + 1) % Math.max(1, button.bar.items.length)
        }
        NumberAnimation {
            duration: Kirigami.Units.longDuration
            property: "opacity"
            target: label
            to: 1
        }
    }

    FontMetrics {
        id: metrics

        font: count.font
    }

    RowLayout {
        id: row

        anchors.centerIn: parent
        spacing: Kirigami.Units.smallSpacing

        Kirigami.Icon {
            readonly property string level: button.settings.tint ? button.bar.level : ""
            readonly property bool alarmed: level === "danger" || level === "warning"

            Layout.preferredWidth: Kirigami.Units.iconSizes.roundedIconSize(button.vertical ? Math.min(button.width, button.height) : button.height)
            Layout.preferredHeight: Layout.preferredWidth
            active: button.containsMouse
            color: level === "danger" ? Kirigami.Theme.negativeTextColor
                : level === "warning" ? Kirigami.Theme.neutralTextColor : Kirigami.Theme.textColor
            fallback: "view-task"
            isMask: !button.buddy.error && (alarmed || String(source).endsWith("-symbolic.svg"))
            objectName: "icon"
            opacity: level === "idle" && !button.containsMouse ? 0.6 : 1
            source: button.buddy.error ? "data-warning" : button.settings.icon || Qt.resolvedUrl("../icons/obsidian-buddy-symbolic.svg")
        }
        ScrollingLabel {
            id: label

            fade: button.settings.fade
            hovered: button.containsMouse
            maxWidth: button.settings.maxWidth
            // As wide as the widest text, so the panel does not shift every turn.
            minWidth: button.takesTurns ? Math.max(...button.bar.items.map(text => metrics.advanceWidth(text))) : 0
            objectName: "text"
            scrollMode: button.settings.scrollMode
            scrolling: button.settings.scrolling
            speed: button.settings.scrollSpeed
            text: button.bar.items[button.turn] ?? ""
            visible: button.showText
            onRoundFinished: button.nextTurn()
        }
        PlasmaComponents.Label {
            id: count

            objectName: "count"
            opacity: 0.75
            // Next to one of the counted things it counts the others.
            text: button.showText ? `+${button.bar.count - 1}` : button.bar.count
            visible: button.bar.count > (button.showText ? 1 : 0) && !button.vertical
        }
    }
}
