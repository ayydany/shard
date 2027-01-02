import QtQuick
import QtTest
import "../shard/adapters/kde/plasmoid/contents/ui"

Rectangle {
    id: window

    readonly property var defaults: ({ icon: "", tint: true, rotate: true, showTask: "always", maxWidth: 200, fade: true, scrolling: true, scrollMode: 0, scrollSpeed: 3 })

    function set(changes) {
        shard.settings = Object.assign({}, defaults, changes);
    }

    color: "#181825"
    height: 30
    width: 420

    QtObject {
        id: shard

        property string error: ""
        property bool expanded: false
        property var content: null
        property var settings: window.defaults
    }

    PanelButton {
        id: button

        shard: shard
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
            shard.expanded = false;
            mouseMove(window, window.width - 1, window.height - 1);
        }

        function bar(items, now, count, level) {
            shard.content = { bar: { items, now, count, level } };
        }

        function test_text_data() {
            return [
                { tag: "loading", show: "always", bar: null, text: null, count: null },
                { tag: "empty", show: "always", bar: [[], false, 0, "idle"], text: null, count: null },
                { tag: "always, later", show: "always", bar: [["Tomorrow: Deploy"], false, 0, "idle"], text: "Tomorrow: Deploy", count: null },
                { tag: "today, today", show: "today", bar: [["Today: <b>x</b>"], true, 3, "due"], text: "Today: <b>x</b>", count: "+2" },
                { tag: "today, earlier", show: "today", bar: [["Earlier: Old"], false, 2, "due"], text: null, count: "2" },
                { tag: "today, later", show: "today", bar: [["Tomorrow: Deploy"], false, 0, "idle"], text: null, count: null },
                { tag: "never", show: "never", bar: [["Today: Water"], true, 3, "due"], text: null, count: "3" }
            ];
        }

        function test_text(data) {
            window.set({ showTask: data.show });
            shard.content = null;
            if (data.bar) {
                bar(...data.bar);
            }
            compare(shown("text"), data.text);
            compare(shown("count"), data.count);
        }

        function test_gem_colour() {
            const icon = part("icon");
            bar([], false, 0, "idle");
            compare(icon.opacity, 0.6);
            bar([], false, 1, "due");
            compare(icon.opacity, 1);
            const plain = String(icon.color);
            bar([], false, 1, "danger");
            verify(String(icon.color) !== plain);
            window.set({ tint: false });
            compare(String(icon.color), plain);
        }

        function test_width_and_click() {
            bar(["Hi"], true, 1, "due");
            verify(part("text").width < 100);
            verify(!part("text").moving);
            bar(["A task that is far too long to fit ".repeat(4)], true, 1, "due");
            wait(50);
            compare(part("text").width, 200);
            window.set({ maxWidth: 120 });
            wait(50);
            compare(part("text").width, 120);
            mouseClick(button);
            verify(shard.expanded);
        }

        function test_takes_turns() {
            bar(["One", "A wider one"], true, 2, "due");
            wait(50);
            const width = part("text").width;
            button.nextTurn();
            tryCompare(part("text"), "text", "A wider one", 2000);
            tryCompare(part("text"), "opacity", 1, 2000);
            compare(part("text").width, width);
            bar(["One", "A wider one"], true, 2, "due");
            compare(part("text").text, "A wider one", "a refresh keeps its place");
            mouseMove(button, 5, 10);
            button.nextTurn();
            wait(100);
            compare(part("text").text, "A wider one", "it waits while pointed at");
            bar(["New"], true, 1, "due");
            compare(part("text").text, "New");
        }

        function test_long_text_gives_up_its_turn_after_a_round() {
            window.set({ scrollSpeed: 10, maxWidth: 50 });
            bar(["Just too long", "Two"], true, 2, "due");
            verify(part("text").moving);
            tryCompare(part("text"), "text", "Two", 5000);
        }

        function test_scrolling() {
            const label = part("text");
            window.set({ scrollSpeed: 10 });
            bar(["A task that is far too long to fit ".repeat(4)], true, 1, "due");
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
            bar(["Water"], true, 2, "due");
            button.vertical = true;
            compare(shown("text"), null);
            compare(shown("count"), null);
            button.vertical = false;
        }
    }
}
