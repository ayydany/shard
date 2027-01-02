pragma ComponentBehavior: Bound

import QtQuick
import QtQuick.Layouts
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PlasmaComponents

// One field. The day, and the inbox when there are two, are asked only once
// there is something to add.
ColumnLayout {
    id: view

    required property var actions
    // [{ name, label }]: where a task can go. The first is the default.
    required property var inboxes
    property string day: "today"
    property string inbox: ""
    signal added()

    readonly property string target: inboxes.some(entry => entry.name === inbox) ? inbox : inboxes[0]?.name ?? ""
    readonly property bool filled: field.text.trim() !== ""

    spacing: Kirigami.Units.smallSpacing

    function focusField() {
        field.forceActiveFocus(Qt.ShortcutFocusReason);
    }

    function submit() {
        if (filled && target) {
            actions.addTask(target, field.text.trim(), day, () => {
                field.clear();
                day = "today";
                added();
            });
        }
    }

    component Choice: PlasmaComponents.ToolButton {
        required property bool chosen

        signal choose()

        checkable: true
        checked: chosen
        onClicked: {
            choose();
            checked = Qt.binding(() => chosen);
            view.focusField();
        }
    }

    PlasmaComponents.TextField {
        id: field

        Layout.fillWidth: true
        objectName: "field"
        placeholderText: "Add a task…"
        onAccepted: view.submit()
        Keys.onEscapePressed: event => {
            event.accepted = view.filled;
            field.clear();
        }
    }

    RowLayout {
        spacing: Kirigami.Units.smallSpacing
        visible: view.filled

        Repeater {
            model: ["Today", "Tomorrow", "Monday"]

            Choice {
                required property string modelData

                chosen: view.day === modelData.toLowerCase()
                objectName: "addDay"
                text: modelData
                onChoose: view.day = modelData.toLowerCase()
            }
        }
        Choice {
            // Shows the date once one is chosen.
            readonly property bool other: view.day.includes("-")

            chosen: other
            icon.name: "view-calendar-day"
            objectName: "addOther"
            text: other ? Qt.formatDate(new Date(`${view.day}T00:00`), "d MMM") : ""
            onChoose: picker.openFor(day => {
                view.day = day;
                view.focusField();
            })
        }
        Kirigami.Separator {
            Layout.preferredHeight: Kirigami.Units.gridUnit
            visible: view.inboxes.length > 1
        }
        Repeater {
            model: view.inboxes.length > 1 ? view.inboxes : []

            Choice {
                required property var modelData

                chosen: view.target === modelData.name
                objectName: "addInbox"
                text: modelData.label
                onChoose: view.inbox = modelData.name
            }
        }
        Item {
            Layout.fillWidth: true
        }
        PlasmaComponents.Button {
            icon.name: "list-add"
            objectName: "add"
            text: "Add"
            onClicked: view.submit()
        }
    }

    DayPicker {
        id: picker

        parent: view.Window.contentItem
    }
}
