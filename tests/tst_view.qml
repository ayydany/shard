// Clicks through the real widget view with a stand-in for the Plasma part.
// Run: QT_QPA_PLATFORM=offscreen /usr/lib/qt6/bin/qmltestrunner -input tests/tst_view.qml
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
        property string tab: "personal"
        property var content: null

        function run(args, done) {
            calls.push(args.join(" "));
            done?.();
        }
        function reload() {}
        function setTab(name) {
            tab = name;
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
            buddy.tab = "personal";
            buddy.content = { inboxes: [
                { profile: "personal", url: "", due: 1, completed: 1, groups: [
                    { label: "Today", tasks: [window.task("a"), window.task("b", { done: true })] },
                    { label: "Tomorrow", tasks: [window.task("c", { children: [window.task("c1")] })] }
                ] },
                { profile: "work", url: "", due: 0, completed: 0, groups: [] }
            ], attention: { error: null, checked: null, items: [
                { key: "journal-1", level: "warning", plain: "Write", html: "Write" },
                { key: "iuc", level: "danger", plain: "Pay", html: "Pay" }
            ] }, journal: [
                { date: "2026-12-26", label: "Today", url: "x", paragraphs: [] },
                { date: "2026-12-25", label: "Yesterday", url: null, paragraphs: ["Ate cake"] }
            ] };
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
            mouseClick(find("expand"));
            compare(find("list").count, 5);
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
            buddy.setTab("work");
            compare(find("list").count, 0);
            verify(!find("clear"));
        }

        function test_reminders() {
            compare(find("tab", 2).text, "Reminders (2)");
            mouseClick(find("tab", 2));
            wait(50);
            verify(!find("field"));
            mouseClick(find("dismiss", 1));
            compare(buddy.calls, ["dismiss -- iuc"]);
            mouseClick(find("write"));
            compare(buddy.tab, "journal");
        }

        function test_closed_obsidian() {
            buddy.content = Object.assign({}, buddy.content, { attention: { error: "Obsidian is closed.", checked: "Sat 21:40", items: buddy.content.attention.items } });
            buddy.tab = "attention";
            wait(50);
            compare(find("stale").text, "Obsidian is closed. Last checked Sat 21:40.");
            verify(!find("dismiss"));
        }

        function test_journal() {
            buddy.tab = "journal";
            wait(50);
            const editor = find("editor");
            verify(editor.activeFocus);
            editor.text = "Line one";
            keyClick(Qt.Key_Return);
            compare(buddy.calls, []);
            editor.text = "A day\n\nand more";
            keyClick(Qt.Key_Return, Qt.ControlModifier);
            compare(buddy.calls, ["journal --date 2026-12-26 -- A day\n\nand more"]);
            compare(editor.text, "");
            mouseClick(find("day", 1));
            verify(find("entry").text.includes("Ate cake"));
            editor.text = "Late";
            mouseClick(find("save"));
            compare(buddy.calls[1], "journal --date 2026-12-25 -- Late");
            mouseClick(find("day", 0));
        }
    }
}
