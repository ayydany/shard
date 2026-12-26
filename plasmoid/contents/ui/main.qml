import QtQuick
import org.kde.kirigami as Kirigami
import org.kde.plasma.core as PlasmaCore
import org.kde.plasma.plasma5support as Plasma5Support
import org.kde.plasma.plasmoid

PlasmoidItem {
    id: root

    // The helper's answer: inboxes, attention, journal and bar.
    property var content: null
    property string error: ""
    readonly property var settings: Plasmoid.configuration
    readonly property string tab: Plasmoid.configuration.tab

    Plasmoid.icon: Plasmoid.configuration.icon || "view-task"
    toolTipMainText: "Obsidian Buddy"
    toolTipSubText: {
        const lines = content?.bar.summary ?? [];
        const more = lines.length > 8 ? [`and ${lines.length - 8} more`] : [];
        return error || lines.slice(0, 8).concat(more).join("\n") || "Nothing needs you right now";
    }
    toolTipTextFormat: Text.PlainText
    switchWidth: Kirigami.Units.gridUnit * 14
    switchHeight: Kirigami.Units.gridUnit * 14

    function quote(value) {
        return "'" + String(value).replace(/'/g, "'\\''") + "'";
    }

    function setTab(name) {
        Plasmoid.configuration.tab = name;
    }

    // Runs the helper, then reloads. `done` is called only when it worked.
    function run(args, done) {
        shell.exec(args, (code, out, err) => {
            root.error = code === 0 ? "" : (err.trim() || "The obsidian-buddy helper did not run.");
            if (code === 0 && done) {
                done();
            }
            reload(code !== 0);
        });
    }

    function reload(keepError) {
        shell.exec(["list", "--max-age", expanded ? 30 : 300], (code, out, err) => {
            if (code !== 0) {
                root.error = err.trim() || "The obsidian-buddy helper did not run. Run install.sh again.";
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
            const command = `"$HOME/.local/bin/obsidian-buddy" ${args.map(root.quote).join(" ")} #${++count}`;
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

    Timer {
        interval: root.expanded ? 5000 : 30000
        repeat: true
        running: true
        triggeredOnStart: true
        onTriggered: root.reload(root.error !== "")
    }

    compactRepresentation: PanelButton {
        buddy: root
        vertical: Plasmoid.formFactor === PlasmaCore.Types.Vertical
    }

    fullRepresentation: BuddyView {
        buddy: root
    }
}
