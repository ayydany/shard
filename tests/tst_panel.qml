import QtQuick
import QtTest
import "../plasmoid/contents/ui"

Rectangle {
    id: bar

    color: "#181825"
    height: 30
    width: 420

    QtObject {
        id: desk

        property string error: ""
        property bool expanded: false
        property var inbox: null
    }

    PanelButton {
        id: button

        desk: desk
        height: parent.height
        width: vertical ? 30 : implicitWidth || row
        readonly property real row: children[0].implicitWidth
    }

    TestCase {
        name: "Panel"
        when: windowShown

        function shown(name) {
            const label = button.children[0].children.find(child => child.objectName === name);
            return label.visible ? label.text : null;
        }

        function test_next_task_data() {
            return [
                { tag: "loading", inbox: null, next: null, more: null },
                { tag: "empty", inbox: { due: 0, next: null }, next: null, more: null },
                { tag: "one", inbox: { due: 1, next: { plain: "Water <b>plants</b>", label: null } }, next: "Water <b>plants</b>", more: null },
                { tag: "several", inbox: { due: 3, next: { plain: "Water", label: "Today" } }, next: "Today: Water", more: "+2" },
                { tag: "later", inbox: { due: 0, next: { plain: "Deploy", label: "Tomorrow" } }, next: "Tomorrow: Deploy", more: null }
            ];
        }

        function test_next_task(data) {
            desk.inbox = data.inbox;
            compare(shown("next"), data.next);
            compare(shown("more"), data.more);
        }

        function test_long_task_is_shortened_and_opens() {
            desk.inbox = { due: 2, next: { plain: "A long task that keeps going well past the space ".repeat(4), label: null } };
            wait(50);
            verify(button.width < 340, `width ${button.width}`);
            mouseClick(button);
            verify(desk.expanded);
        }

        function test_vertical_panel_shows_only_the_icon() {
            desk.inbox = { due: 2, next: { plain: "Water", label: null } };
            button.vertical = true;
            compare(shown("next"), null);
            compare(shown("more"), null);
            button.vertical = false;
        }
    }
}
