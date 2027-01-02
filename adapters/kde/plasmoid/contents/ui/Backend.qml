import QtQuick
import org.kde.plasma.plasma5support as Plasma5Support

// Talks to the helper. The panel widget and the app window each have one.
Item {
    id: root

    // True while someone can see the data, which then updates more often.
    property bool active: false
    // The helper's answer: profile, tabs and bar.
    property var content: null
    property string error: ""

    readonly property Actions actions: Actions {
        send: root.run
    }

    function quote(value) {
        return "'" + String(value).replace(/'/g, "'\\''") + "'";
    }

    // Runs the helper, then reloads. `done` is called only when it worked.
    function run(args, done) {
        shell.exec(args, (code, out, err) => {
            root.error = code === 0 ? "" : (err.trim() || "The shard helper did not run.");
            if (args[0] === "update") {
                actions.updating = false;
            }
            if (code === 0 && done) {
                done(out);
            }
            reload(code !== 0);
        });
    }

    function reload(keepError) {
        shell.exec(["list", "--max-age", active ? 30 : 300], (code, out, err) => {
            if (code !== 0) {
                root.error = err.trim() || "The shard helper did not run. Run install.sh again.";
                return;
            }
            if (!keepError) {
                root.error = "";
            }
            // Keep the list still, and its scroll position, when nothing changed.
            if (out !== shell.lastList) {
                shell.lastList = out;
                root.content = JSON.parse(out);
            }
        });
    }

    Plasma5Support.DataSource {
        id: shell

        property var callbacks: ({})
        property int count: 0
        property string lastList: ""

        engine: "executable"

        function exec(args, callback) {
            // The number makes each command its own source, even when repeated.
            const command = `"$HOME/.local/bin/shard" ${args.map(root.quote).join(" ")} #${++count}`;
            callbacks[command] = callback;
            connectSource(command);
        }

        onNewData: (source, data) => {
            const callback = callbacks[source];
            delete callbacks[source];
            disconnectSource(source);
            callback?.(data["exit code"], data["stdout"], data["stderr"]);
        }
    }

    // The helper makes sure that each alarm rings once, however many ask.
    Timer {
        interval: 10000
        repeat: true
        running: true
        triggeredOnStart: true
        onTriggered: shell.exec(["alarms"], () => {})
    }

    Timer {
        interval: root.active ? 5000 : 30000
        repeat: true
        running: true
        triggeredOnStart: true
        onTriggered: root.reload(root.error !== "")
    }
}
