import QtQuick
import QtQuick.Layouts
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PlasmaComponents
import org.kde.plasma.core as PlasmaCore
import org.kde.plasma.plasma5support as Plasma5Support
import org.kde.plasma.plasmoid

PlasmoidItem {
    id: root

    property var inboxes: []
    property string error: ""
    readonly property string profile: Plasmoid.configuration.profile
    readonly property var inbox: inboxes.find(entry => entry.profile === profile) ?? null
    readonly property int due: inbox?.due ?? 0

    Plasmoid.icon: "view-task"
    toolTipMainText: "Inbox"
    toolTipSubText: error || (due === 1 ? "1 task for today" : `${due} tasks for today`)
    switchWidth: Kirigami.Units.gridUnit * 14
    switchHeight: Kirigami.Units.gridUnit * 14

    function quote(value) {
        return "'" + String(value).replace(/'/g, "'\\''") + "'";
    }

    function setProfile(name) {
        Plasmoid.configuration.profile = name;
    }

    // Runs the helper, then reloads. `done` is called only when it worked.
    function run(args, done) {
        shell.exec(args, (code, out, err) => {
            root.error = code === 0 ? "" : (err.trim() || "The vault-desk helper did not run.");
            if (code === 0 && done) {
                done();
            }
            reload(code !== 0);
        });
    }

    function reload(keepError) {
        shell.exec(["list"], (code, out, err) => {
            if (code !== 0) {
                root.error = err.trim() || "The vault-desk helper did not run. Run install.sh again.";
                return;
            }
            if (!keepError) {
                root.error = "";
            }
            // Keep the list still, and its scroll position, when nothing changed.
            if (out !== shell.lastList) {
                shell.lastList = out;
                root.inboxes = JSON.parse(out).inboxes;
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
            const command = `"$HOME/.local/bin/vault-desk" ${args.map(root.quote).join(" ")} #${++count}`;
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

    compactRepresentation: MouseArea {
        id: compact

        readonly property bool vertical: Plasmoid.formFactor === PlasmaCore.Types.Vertical

        Layout.minimumWidth: vertical ? 0 : row.implicitWidth
        Layout.preferredWidth: Layout.minimumWidth
        hoverEnabled: true
        onClicked: root.expanded = !root.expanded

        RowLayout {
            id: row

            anchors.centerIn: parent
            spacing: Kirigami.Units.smallSpacing

            Kirigami.Icon {
                Layout.preferredWidth: Kirigami.Units.iconSizes.roundedIconSize(Math.min(compact.width || Infinity, compact.height))
                Layout.preferredHeight: Layout.preferredWidth
                active: compact.containsMouse
                source: root.error ? "data-warning" : Plasmoid.icon
            }
            PlasmaComponents.Label {
                font.weight: Font.Bold
                text: root.due
                visible: root.due > 0 && !compact.vertical
            }
        }
    }

    fullRepresentation: InboxView {
        desk: root
    }
}
