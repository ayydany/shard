import QtQuick

// Everything the views can do to the vault. Only this file knows how the helper
// spells it. `done` is called when it worked.
QtObject {
    id: actions

    // (args, done): runs the helper, and gives `done` what it printed.
    required property var send
    // What the last change was, while it can still be taken back.
    property string undoText: ""
    property string undoToken: ""
    property bool updating: false

    // Any new change makes the previous undo useless, so it goes first.
    function change(args, text, done) {
        forgetUndo();
        send(args, output => {
            const token = /undo (\w+)/.exec(output ?? "")?.[1];
            if (text && token) {
                undoText = text;
                undoToken = token;
            }
            done?.();
        });
    }

    function undo() {
        const token = undoToken;
        forgetUndo();
        send(["undo", token]);
    }

    function forgetUndo() {
        undoToken = "";
    }

    function addTask(inbox, text, day, done) {
        change(["add", "--profile", inbox, "--date", day, "--", text], "", done);
    }

    function setDone(inbox, task, isDone) {
        change([isDone ? "done" : "undone", "--profile", inbox, task], "");
    }

    function editTask(inbox, task, text) {
        change(["edit", "--profile", inbox, "--", task, text], "Task changed");
    }

    function deleteTask(inbox, task, name) {
        change(["delete", "--profile", inbox, task], `Deleted “${name}”`);
    }

    function moveTask(inbox, task, day) {
        change(["move", "--profile", inbox, task, day], "Task moved");
    }

    // Without a tag it clears every completed task.
    function clearCompleted(inbox, tag) {
        change(["clear", "--profile", inbox].concat(tag ? ["--tag", tag] : []), tag ? `Completed #${tag} tasks cleared` : "Completed tasks cleared");
    }

    function dismiss(reminder) {
        send(["dismiss", "--", reminder]);
    }

    function writeJournal(date, text, done) {
        send(["journal", "--date", date, "--", text], done);
    }

    function chooseProfile(name) {
        send(["profile", name]);
    }

    // Plasma restarts at the end, and takes the widget with it.
    function update() {
        updating = true;
        send(["update"]);
    }
}
