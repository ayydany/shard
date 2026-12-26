pragma ComponentBehavior: Bound

import QtQuick
import QtQuick.Layouts
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PlasmaComponents

// Write to the daily note, and read what is already there.
ColumnLayout {
    id: view

    required property var buddy
    property int dayIndex: 0
    readonly property var days: buddy.content?.journal ?? []
    readonly property var day: days[dayIndex] ?? null

    spacing: Kirigami.Units.smallSpacing

    function submit() {
        if (editor.text.trim() && day) {
            buddy.run(["journal", "--date", day.date, "--", editor.text], () => editor.clear());
        }
    }

    function focusField() {
        editor.forceActiveFocus(Qt.ShortcutFocusReason);
    }

    RowLayout {
        Layout.margins: Kirigami.Units.smallSpacing
        Layout.bottomMargin: 0

        Repeater {
            model: view.days

            PlasmaComponents.ToolButton {
                required property int index
                required property var modelData

                checkable: true
                checked: index === view.dayIndex
                // A tick marks the days that already have an entry.
                icon.name: modelData.paragraphs.length ? "checkmark" : ""
                objectName: "day"
                text: modelData.label
                onClicked: {
                    view.dayIndex = index;
                    checked = Qt.binding(() => index === view.dayIndex);
                }
            }
        }
    }

    PlasmaComponents.ScrollView {
        Layout.fillWidth: true
        Layout.leftMargin: Kirigami.Units.smallSpacing
        Layout.preferredHeight: Kirigami.Units.gridUnit * 5
        Layout.rightMargin: Kirigami.Units.smallSpacing

        PlasmaComponents.TextArea {
            id: editor

            objectName: "editor"
            placeholderText: "What happened?"
            wrapMode: TextEdit.Wrap
            Keys.onPressed: event => {
                const enter = event.key === Qt.Key_Return || event.key === Qt.Key_Enter;
                if (enter && event.modifiers & Qt.ControlModifier) {
                    event.accepted = true;
                    view.submit();
                }
            }
        }
    }

    RowLayout {
        Layout.leftMargin: Kirigami.Units.largeSpacing
        Layout.rightMargin: Kirigami.Units.smallSpacing

        PlasmaComponents.Label {
            Layout.fillWidth: true
            elide: Text.ElideRight
            opacity: 0.75
            text: "Ctrl+Enter to save"
        }
        PlasmaComponents.ToolButton {
            enabled: Boolean(view.day?.url)
            icon.name: "document-open"
            text: "Open note"
            onClicked: Qt.openUrlExternally(view.day.url)
        }
        PlasmaComponents.Button {
            enabled: editor.text.trim() !== "" && view.day !== null
            icon.name: "document-save"
            objectName: "save"
            text: "Save"
            onClicked: view.submit()
        }
    }

    PlasmaComponents.ScrollView {
        id: scroll

        Layout.fillHeight: true
        Layout.fillWidth: true
        PlasmaComponents.ScrollBar.horizontal.policy: PlasmaComponents.ScrollBar.AlwaysOff

        PlasmaComponents.Label {
            bottomPadding: Kirigami.Units.largeSpacing
            leftPadding: Kirigami.Units.largeSpacing
            linkColor: Kirigami.Theme.linkColor
            objectName: "entry"
            opacity: view.day?.paragraphs.length ? 1 : 0.6
            rightPadding: Kirigami.Units.largeSpacing
            text: view.day?.paragraphs.map(part => `<p>${part}</p>`).join("") || "Nothing written for this day yet"
            textFormat: Text.RichText
            width: scroll.availableWidth
            wrapMode: Text.Wrap
            onLinkActivated: link => Qt.openUrlExternally(link)
        }
    }
}
