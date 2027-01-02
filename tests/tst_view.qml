// Clicks through the real widget view with a stand-in for the Plasma part.
// Run: QT_QPA_PLATFORM=offscreen /usr/lib/qt6/bin/qmltestrunner -input tests/tst_view.qml
import QtQuick
import QtTest
import "../adapters/kde/plasmoid/contents/ui"

Item {
    id: window

    width: 420
    height: 480

    function heading(text) {
        return { type: "heading", text };
    }

    function task(id, extra, inbox = "personal") {
        return { type: "task", inbox, tag: "", task: item(id, extra) };
    }

    function item(id, extra) {
        return Object.assign({ id, plain: id, html: id, text: id, done: false, links: [], tags: [], children: [], date: null }, extra);
    }

    QtObject {
        id: shard

        property var calls: []
        property bool expanded: false
        property string error: ""
        property string tab: "personal"
        property var content: null

        readonly property Actions actions: Actions {
            send: (args, done) => {
                shard.calls.push(args.join(" "));
                done?.("Undo with: shard undo tok1");
            }
        }
        function reload() {}
        function setTab(name) {
            tab = name;
        }
    }

    ShardView {
        id: view

        anchors.fill: parent
        shard: shard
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
            shard.calls = [];
            shard.actions.forgetUndo();
            shard.expanded = false;
            view.pickedTag = "";
            shard.tab = "personal";
            shard.content = { profile: { choice: "launchpad", launchpad: "personal" }, tabs: [
                { name: "today", kind: "list", label: "Today", count: 1, empty: "", inboxes: [{ name: "personal", label: "Personal" }, { name: "work", label: "Work" }], rows: [
                    window.heading("Today"), window.task("t"), { type: "link", text: "Nothing yet", icon: "document-edit", action: "Write", tab: "journal" }
                ] },
                { name: "personal", kind: "list", label: "Personal", count: 0, url: "x", empty: "", inboxes: [{ name: "personal", label: "Personal", completed: 1, doneTags: [] }], rows: [
                    window.heading("Today"), window.task("a"), window.task("b", { done: true }),
                    window.heading("Tomorrow"), window.task("c", { children: [window.item("c1")] })
                ] },
                { name: "reminders", kind: "list", label: "Reminders", count: 2, empty: "", rows: [
                    { type: "note", text: "Obsidian is closed." },
                    { type: "reminder", key: "journal-1", level: "warning", html: "Write", journal: true },
                    { type: "reminder", key: "iuc", level: "danger", html: "Pay", journal: false },
                    { type: "reminder", key: null, level: "danger", html: "Old", journal: false }
                ] },
                { name: "journal", kind: "journal", label: "Journal", count: 0, days: [
                    { date: "2026-12-26", label: "Today", url: "x", paragraphs: [] },
                    { date: "2026-12-25", label: "Yesterday", url: null, paragraphs: ["Ate cake"] }
                ] }
            ] };
            wait(50); // let the list lay out
        }

        function test_add() {
            shard.expanded = true;
            wait(20);
            const field = find("field");
            verify(field.activeFocus, "opening it puts the cursor in the field");
            verify(!find("addDay"), "nothing to choose before there is a task");
            field.text = "  -buy it's milk ";
            verify(!find("addInbox"), "only one inbox here");
            keyClick(Qt.Key_Return);
            compare(shard.calls, ["add --profile personal --date today -- -buy it's milk"]);
            compare(field.text, "");
            keyClick(Qt.Key_Return);
            compare(shard.calls.length, 1);
        }

        function test_add_on_another_day_to_another_inbox() {
            shard.tab = "today";
            const field = find("field");
            field.text = "Plan";
            wait(50);
            mouseClick(find("addDay", 1));
            mouseClick(find("addInbox", 1));
            verify(field.activeFocus, "Enter still works after choosing");
            keyClick(Qt.Key_Return);
            compare(shard.calls, ["add --profile work --date tomorrow -- Plan"]);
            field.text = "Next";
            verify(find("addDay", 0).checked, "the day starts over");
            keyClick(Qt.Key_Escape);
            compare(field.text, "");
        }

        function test_sidebar_makes_room_for_names() {
            const narrow = find("tab").width;
            window.width = 800;
            wait(50);
            verify(find("tab").width > narrow * 3);
            window.width = 420;
        }

        function test_today_page() {
            shard.tab = "today";
            wait(50);
            mouseClick(find("check"));
            compare(shard.calls, ["done --profile personal t"]);
            mouseClick(find("go"));
            compare(shard.tab, "journal");
        }

        function test_tick_and_untick() {
            mouseClick(find("check", 0));
            mouseClick(find("check", 1));
            compare(shard.calls, ["done --profile personal a", "undone --profile personal b"]);
        }

        function test_subtasks_open_and_tick() {
            compare(find("list").count, 5);
            mouseClick(find("expand"));
            compare(find("list").count, 6);
            wait(50); // let the list lay out
            mouseClick(find("check", 3));
            compare(shard.calls, ["done --profile personal c1"]);
            mouseClick(find("expand"));
            compare(find("list").count, 5);
        }

        function menu(row, text) {
            mouseClick(find("more", row));
            wait(200);
            const choice = findIn(window.Window.contentItem, null, item => item.text === text && item.highlighted !== undefined);
            verify(choice, `the menu has “${text}”`);
            mouseClick(choice);
            wait(300); // the closing menu still takes clicks
        }

        function test_move() {
            menu(0, "Move to Tomorrow");
            compare(shard.calls, ["move --profile personal a tomorrow"]);
        }

        function test_move_to_a_date() {
            menu(0, "Move to a date…");
            const next = findIn(window.Window.contentItem, "nextMonth");
            verify(next, "the calendar is open");
            mouseClick(next);
            wait(50);
            const first = findIn(window.Window.contentItem, "date", item => item.model.day === 15 && item.opacity === 1);
            mouseClick(first);
            const today = new Date();
            const due = new Date(today.getFullYear(), today.getMonth() + 1, 15);
            compare(shard.calls, [`move --profile personal a ${Qt.formatDate(due, "yyyy-MM-dd")}`]);
            wait(400);
        }

        function findIn(item, name, test = () => true) {
            if ((name === null || item.objectName === name) && item.visible && test(item)) {
                return item;
            }
            for (const child of item.children) {
                const found = findIn(child, name, test);
                if (found) {
                    return found;
                }
            }
            return null;
        }

        function test_edit_survives_a_refresh() {
            menu(0, "Edit");
            const field = find("editField");
            verify(field.activeFocus);
            compare(field.text, "a");
            keyClick(Qt.Key_End);
            keyClick("b");
            shard.content = Object.assign({}, shard.content, { tabs: shard.content.tabs.map(tab => Object.assign({}, tab, { rows: tab.rows?.slice() })) });
            wait(50);
            compare(find("editField").text, "ab");
            verify(find("editField").activeFocus);
            keyClick(Qt.Key_Return);
            compare(shard.calls, ["edit --profile personal -- a ab"]);
            verify(!find("editField"));
        }

        function test_edit_can_be_left() {
            menu(0, "Edit");
            keyClick("x");
            keyClick(Qt.Key_Escape);
            verify(!find("editField"));
            compare(shard.calls, []);
        }

        function test_delete_and_undo() {
            menu(0, "Delete");
            compare(shard.calls, ["delete --profile personal a"]);
            compare(find("undoText").text, "Deleted “a”");
            mouseClick(find("undo"));
            compare(shard.calls[1], "undo tok1");
            verify(!find("undo"));
        }

        function test_subtasks_cannot_move() {
            mouseClick(find("expand"));
            wait(50);
            mouseClick(find("more", 3));
            wait(200);
            const has = text => findIn(window.Window.contentItem, null, item => item.text === text && item.highlighted !== undefined) !== null;
            verify(has("Edit") && has("Delete"));
            verify(!has("Move to Today") && !has("Move to a date…"));
            keyClick(Qt.Key_Escape);
            wait(300);
            mouseClick(find("expand"));
        }

        function test_a_new_change_replaces_the_undo() {
            menu(0, "Delete");
            verify(find("undo"));
            mouseClick(find("check"));
            verify(!find("undo"));
        }

        function test_empty_day() {
            const rows = [{ type: "clear", text: "All clear" }, window.heading("Meanwhile"), { type: "story", icon: "x", html: "Remember" }];
            shard.content = { profile: { choice: "", launchpad: "" }, tabs: [{ name: "today", kind: "list", label: "Today", count: 0, empty: "", inboxes: [], rows }] };
            wait(50);
            compare(find("clearText").text, "All clear");
        }

        function test_clear() {
            mouseClick(find("clear"));
            compare(shard.calls, ["clear --profile personal"]);
            shard.tab = "today";
            verify(!find("clear"));
        }

        function test_clear_asks_which_inbox() {
            setTab("today", [window.task("t")], [
                { name: "personal", label: "Personal", completed: 1, doneTags: [] }, { name: "work", label: "Work", completed: 2, doneTags: [] }]);
            mouseClick(find("clear"));
            wait(200);
            compare(shard.calls, []);
            mouseClick(findIn(window.Window.contentItem, null, item => item.text === "Work" && item.highlighted !== undefined));
            compare(shard.calls, ["clear --profile work"]);
            wait(300);
        }

        function setTab(name, rows, inboxes) {
            shard.tab = name;
            shard.content = { profile: shard.content.profile, tabs: [{ name, kind: "list", label: "x", count: 0, empty: "", inboxes, rows }] };
            wait(50);
        }

        function test_tags() {
            const inbox = doneTags => [{ name: "personal", label: "Personal", completed: 2, doneTags }];
            const rows = [
                window.heading("Today"), window.task("a", { tags: ["Home", "x"] }), window.task("b", { done: true }),
                window.heading("Tomorrow"), window.task("c"), { type: "link", text: "l", icon: "", action: "Go", tab: "x" },
                window.heading("Later"), window.task("d", { children: [window.item("d1", { tags: ["home"] })] })
            ];
            setTab("personal", rows, inbox(["x"]));
            verify(!find("showAll"));
            compare(find("tag", 1).text, "#x");
            mouseClick(find("tag"));
            wait(50);
            compare(find("pickedTag").text, "#home");
            compare(find("list").count, 4, "two headings, each with its task");
            verify(!find("clear"), "nothing with this tag is done");
            mouseClick(find("showAll"));
            wait(50);
            compare(find("list").count, rows.length);
            mouseClick(find("tag", 1));
            wait(50);
            mouseClick(find("clear"));
            compare(shard.calls, ["clear --profile personal --tag x"]);
            setTab("personal", [window.task("c")], inbox([]));
            verify(!find("showAll"), "the last one is gone, so everything shows");
            compare(find("list").count, 1);
        }

        function test_a_new_task_ends_the_filter() {
            setTab("personal", [window.task("a", { tags: ["x"] }), window.task("b")], [{ name: "personal", label: "Personal", completed: 0, doneTags: [] }]);
            mouseClick(find("tag"));
            wait(50);
            compare(find("list").count, 1);
            find("field").text = "New";
            find("field").forceActiveFocus();
            keyClick(Qt.Key_Return);
            wait(50);
            compare(find("list").count, 2);
        }

        function test_reminders() {
            compare(find("tab", 2).text, "Reminders");
            compare(find("badge", 1).text, "2");
            mouseClick(find("tab", 2));
            wait(50);
            verify(!find("field"));
            compare(find("note").text, "Obsidian is closed.");
            verify(!find("dismiss", 2));
            mouseClick(find("dismiss", 1));
            compare(shard.calls, ["dismiss -- iuc"]);
            mouseClick(find("write"));
            compare(shard.tab, "journal");
        }

        function test_journal() {
            shard.tab = "journal";
            wait(50);
            const editor = find("editor");
            verify(editor.activeFocus);
            editor.text = "Line one";
            keyClick(Qt.Key_Return);
            compare(shard.calls, []);
            editor.text = "A day\n\nand more";
            keyClick(Qt.Key_Return, Qt.ControlModifier);
            compare(shard.calls, ["journal --date 2026-12-26 -- A day\n\nand more"]);
            compare(editor.text, "");
            mouseClick(find("day", 1));
            verify(find("entry").text.includes("Ate cake"));
            editor.text = "Late";
            mouseClick(find("save"));
            compare(shard.calls[1], "journal --date 2026-12-25 -- Late");
            mouseClick(find("day", 0));
        }

        function test_work_profile() {
            // The remembered tab does not exist here, so the first one shows.
            shard.content = { profile: { choice: "work", launchpad: "personal" }, tabs: [
                { name: "work", kind: "list", label: "Tasks", count: 1, url: "", empty: "", inboxes: [{ name: "work", label: "Work" }], rows: [window.task("w", {}, "work")] },
                { name: "sessions", kind: "list", label: "Sessions", count: 1, empty: "", rows: [
                    { type: "session", title: "Thing", next: "Merge it", links: [{ label: "Open note", url: "obsidian://x" }, { label: "app#7", url: "https://x" }] }
                ] }
            ] };
            wait(50);
            mouseClick(find("check"));
            compare(shard.calls, ["done --profile work w"]);
            mouseClick(find("tab", 1));
            wait(50);
            compare(find("list").count, 1);
            compare(find("link", 1).text, "app#7");
        }

        function test_unsaved_journal_text_survives_a_refresh() {
            shard.tab = "journal";
            wait(50);
            find("editor").text = "Half a thought";
            shard.content = Object.assign({}, shard.content);
            shard.tab = "personal";
            shard.tab = "journal";
            wait(50);
            compare(find("editor").text, "Half a thought");
            find("editor").clear();
        }

        function test_update_on_the_first_page() {
            const tab = name => ({ name, kind: "list", label: name, count: 0, empty: "", rows: [] });
            shard.content = { update: "v9.0.0", profile: shard.content.profile, tabs: [tab("today"), tab("personal")] };
            wait(50);
            compare(find("update"), null);
            shard.tab = "today";
            wait(50);
            compare(find("updateText").text, "Shard v9.0.0 is out");
            mouseClick(find("update"));
            compare(shard.calls, ["update"]);
            compare(find("update").enabled, false);
            shard.actions.updating = false;
        }

        function test_profile_menu() {
            mouseClick(find("profile"));
            wait(200);
            for (let i = 0; i < 3; i++) {
                keyClick(Qt.Key_Down);
            }
            keyClick(Qt.Key_Return);
            compare(shard.calls, ["profile work"]);
            wait(400);
        }
    }
}
