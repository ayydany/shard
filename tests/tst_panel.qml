import QtQuick
import QtTest
import "../plasmoid/contents/ui"

Rectangle {
    id: window

    readonly property var defaults: ({ icon: "view-task", showTask: "always", maxWidth: 200, fade: true, scrolling: true, scrollMode: 0, scrollSpeed: 3 })

    function set(changes) {
        buddy.settings = Object.assign({}, defaults, changes);
    }

    color: "#181825"
    height: 30
    width: 420

    QtObject {
        id: buddy

        property string error: ""
        property bool expanded: false
        property var inbox: null
        property var settings: window.defaults
    }

    PanelButton {
        id: button

        buddy: buddy
        height: parent.height
        width: vertical ? 30 : implicitWidth || row
        readonly property real row: children[0].implicitWidth
    }

    TestCase {
        name: "Panel"
        when: windowShown

        function part(name) {
            return button.children[0].children.find(child => child.objectName === name);
        }

        function shown(name) {
            return part(name).visible ? part(name).text : null;
        }

        function init() {
            window.set({});
            buddy.expanded = false;
            mouseMove(window, window.width - 1, window.height - 1);
        }

        function test_text_data() {
            const today = { due: 3, next: { plain: "Water", label: "Today" } };
            const earlier = { due: 2, next: { plain: "Old", label: "Earlier" } };
            const later = { due: 0, next: { plain: "Deploy", label: "Tomorrow" } };
            return [
                { tag: "loading", show: "always", inbox: null, next: null, count: null },
                { tag: "empty", show: "always", inbox: { due: 0, next: null }, next: null, count: null },
                { tag: "no date", show: "always", inbox: { due: 1, next: { plain: "<b>x</b>", label: null } }, next: "<b>x</b>", count: null },
                { tag: "always, later", show: "always", inbox: later, next: "Tomorrow: Deploy", count: null },
                { tag: "today, today", show: "today", inbox: today, next: "Today: Water", count: "+2" },
                { tag: "today, earlier", show: "today", inbox: earlier, next: null, count: "2" },
                { tag: "today, later", show: "today", inbox: later, next: null, count: null },
                { tag: "never", show: "never", inbox: today, next: null, count: "3" }
            ];
        }

        function test_text(data) {
            window.set({ showTask: data.show });
            buddy.inbox = data.inbox;
            compare(shown("next"), data.next);
            compare(shown("count"), data.count);
        }

        function test_width_and_click() {
            buddy.inbox = { due: 0, next: { plain: "Hi", label: null } };
            verify(part("next").width < 100);
            verify(!part("next").moving);
            buddy.inbox = { due: 1, next: { plain: "A task that is far too long to fit ".repeat(4), label: "Today" } };
            wait(50);
            compare(part("next").width, 200);
            window.set({ maxWidth: 120 });
            wait(50);
            compare(part("next").width, 120);
            mouseClick(button);
            verify(buddy.expanded);
        }

        function test_scrolling() {
            const label = part("next");
            window.set({ scrollSpeed: 10 });
            buddy.inbox = { due: 1, next: { plain: "A task that is far too long to fit ".repeat(4), label: "Today" } };
            verify(label.moving);
            compare(label.offset, 0);
            tryVerify(() => label.offset < -5, 4000);
            window.set({ scrolling: false });
            compare(label.offset, 0);
            window.set({ scrollMode: ScrollingLabel.Scroll.OnHover });
            verify(!label.moving);
            mouseMove(button, 5, 10);
            verify(label.moving);
            window.set({ scrollMode: ScrollingLabel.Scroll.ExceptOnHover });
            verify(!label.moving);
        }

        function test_vertical_panel_shows_only_the_icon() {
            buddy.inbox = { due: 2, next: { plain: "Water", label: "Today" } };
            button.vertical = true;
            compare(shown("next"), null);
            compare(shown("count"), null);
            button.vertical = false;
        }
    }
}
