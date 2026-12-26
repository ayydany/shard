// Clicks through the real widget view with a stand-in for the Plasma part.
// Run: QT_QPA_PLATFORM=offscreen /usr/lib/qt6/bin/qmltestrunner -input tests/tst_inbox.qml
import QtQuick
import QtTest
import "../plasmoid/contents/ui"

Item {
    id: window

    width: 420
    height: 480

    function task(id, extra) {
        return Object.assign({ id, plain: id, html: id, done: false, links: [], tags: [], children: [], date: null }, extra);
    }

    QtObject {
        id: buddy

        property var calls: []
        property bool expanded: false
        property string error: ""
        property string profile: "personal"
        property var inboxes: []
        readonly property var inbox: inboxes.find(entry => entry.profile === profile) ?? null

        function run(args, done) {
            calls.push(args.join(" "));
            done?.();
        }
        function reload() {}
        function setProfile(name) {
            profile = name;
        }
    }

    BuddyView {
        id: view

        anchors.fill: parent
        buddy: buddy
    }

    TestCase {
        name: "Inbox"
        when: windowShown

        function find(name, nth = 0) {
            const found = [];
            const walk = item => {
                if (item.objectName === name && item.visible) {
                    found.push(item);
                }
                for (const child of item.children) {
                    walk(child);
                }
            };
            walk(view);
            return found[nth] ?? null;
        }

        function init() {
            buddy.calls = [];
            buddy.profile = "personal";
            view.openTasks = {};
            buddy.inboxes = [
                { profile: "personal", url: "", due: 1, completed: 1, groups: [
                    { label: "Today", tasks: [window.task("a"), window.task("b", { done: true })] },
                    { label: "Tomorrow", tasks: [window.task("c", { children: [window.task("c1")] })] }
                ] },
                { profile: "work", url: "", due: 0, completed: 0, groups: [] }
            ];
            wait(50); // let the list lay out
        }

        function test_add() {
            const field = find("field");
            verify(field.activeFocus, "the field has focus straight away");
            field.text = "  -buy it's milk ";
            keyClick(Qt.Key_Return);
            compare(buddy.calls, ["add --profile personal --date today -- -buy it's milk"]);
            compare(field.text, "");
            keyClick(Qt.Key_Return);
            compare(buddy.calls.length, 1);
        }

        function test_tick_and_untick() {
            mouseClick(find("check", 0));
            mouseClick(find("check", 1));
            compare(buddy.calls, ["done --profile personal a", "undone --profile personal b"]);
        }

        function test_subtasks_open_and_tick() {
            compare(find("list").count, 5);
            mouseClick(find("expand"));
            compare(find("list").count, 6);
            wait(50); // let the list lay out
            mouseClick(find("check", 3));
            compare(buddy.calls, ["done --profile personal c1"]);
        }

        function test_move() {
            mouseClick(find("more", 0));
            wait(200);
            keyClick(Qt.Key_Down);
            keyClick(Qt.Key_Down);
            keyClick(Qt.Key_Return);
            compare(buddy.calls, ["move --profile personal a tomorrow"]);
            wait(400); // the closing menu still takes clicks
        }

        function test_clear_and_empty_profile() {
            mouseClick(find("clear"));
            compare(buddy.calls, ["clear --profile personal"]);
            buddy.setProfile("work");
            compare(find("list").count, 0);
            verify(!find("clear"));
        }
    }
}
