import QtQuick
import QtQuick.Effects
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PlasmaComponents

// One line of text that scrolls when it does not fit. It rests at the start of
// each round, so the beginning can be read.
Item {
    id: root

    enum Scroll { Always, OnHover, ExceptOnHover }

    property string text: ""
    property int maxWidth: 200
    property real minWidth: 0
    property bool scrolling: true
    property int scrollMode: ScrollingLabel.Scroll.Always
    property int speed: 3
    property bool fade: true
    property bool hovered: false

    readonly property bool overflows: label.implicitWidth > maxWidth
    readonly property bool moving: overflows && scrolling && visible
        && (scrollMode === ScrollingLabel.Scroll.Always || hovered === (scrollMode === ScrollingLabel.Scroll.OnHover))
    readonly property real gap: Kirigami.Units.gridUnit * 2
    readonly property real distance: label.implicitWidth + gap
    property real offset: 0

    signal roundFinished()

    implicitWidth: Math.ceil(Math.min(Math.max(label.implicitWidth, minWidth), maxWidth))
    implicitHeight: label.implicitHeight
    clip: overflows

    onTextChanged: restart()
    onDistanceChanged: restart()
    onMovingChanged: restart()

    function restart() {
        round.stop();
        offset = 0;
        if (moving) {
            round.start();
        }
    }

    SequentialAnimation {
        id: round

        loops: Animation.Infinite

        PauseAnimation {
            duration: 2000
        }
        NumberAnimation {
            duration: 1000 * root.distance / (root.speed * 15)
            from: 0
            property: "offset"
            target: root
            to: -root.distance
        }
        ScriptAction {
            script: root.roundFinished()
        }
    }

    PlasmaComponents.Label {
        id: label

        // Without the fade, text at rest ends in "…" instead of a hard cut.
        elide: root.overflows && !root.fade && root.offset === 0 ? Text.ElideRight : Text.ElideNone
        maximumLineCount: 1
        text: root.text
        textFormat: Text.PlainText
        width: elide === Text.ElideRight ? root.width : implicitWidth
        x: root.offset
    }

    PlasmaComponents.Label {
        maximumLineCount: 1
        text: root.text
        textFormat: Text.PlainText
        visible: root.offset < 0
        x: root.offset + root.distance
    }

    layer.enabled: overflows && fade
    layer.effect: MultiEffect {
        maskEnabled: true
        maskSource: mask
        maskSpreadAtMin: 1
        maskThresholdMin: 0.5
    }

    Rectangle {
        id: mask

        readonly property real edge: Math.min(0.3, Kirigami.Units.gridUnit * 1.5 / Math.max(1, width))

        height: root.height
        layer.enabled: true
        visible: false
        width: root.width

        gradient: Gradient {
            orientation: Gradient.Horizontal

            GradientStop { position: 0; color: root.offset < 0 ? "transparent" : "white" }
            GradientStop { position: mask.edge; color: "white" }
            GradientStop { position: 1 - mask.edge; color: "white" }
            GradientStop { position: 1; color: "transparent" }
        }
    }
}
