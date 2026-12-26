pragma ComponentBehavior: Bound

import QtQuick
import QtQuick.Controls.Basic as Basic
import QtQuick.Layouts
import org.kde.kirigami as Kirigami
import org.kde.plasma.components as PlasmaComponents

// A small month calendar for today and later. `pick` is called with YYYY-MM-DD.
PlasmaComponents.Popup {
    id: picker

    property var pick: null
    property date today: new Date()
    property int month: 0
    property int year: 2000

    function openFor(callback) {
        pick = callback;
        today = new Date();
        month = today.getMonth();
        year = today.getFullYear();
        open();
    }

    function turn(months) {
        const first = new Date(year, month + months, 1);
        month = first.getMonth();
        year = first.getFullYear();
    }

    function iso(year, month, day) {
        return `${year}-${String(month + 1).padStart(2, "0")}-${String(day).padStart(2, "0")}`;
    }

    anchors.centerIn: parent
    modal: true
    padding: Kirigami.Units.largeSpacing

    contentItem: ColumnLayout {
        spacing: Kirigami.Units.smallSpacing

        RowLayout {
            PlasmaComponents.ToolButton {
                enabled: picker.year > picker.today.getFullYear() || picker.month > picker.today.getMonth()
                icon.name: "go-previous"
                onClicked: picker.turn(-1)
            }
            PlasmaComponents.Label {
                Layout.fillWidth: true
                font.bold: true
                horizontalAlignment: Text.AlignHCenter
                objectName: "month"
                text: Qt.formatDate(new Date(picker.year, picker.month, 1), "MMMM yyyy")
            }
            PlasmaComponents.ToolButton {
                icon.name: "go-next"
                objectName: "nextMonth"
                onClicked: picker.turn(1)
            }
        }
        Basic.DayOfWeekRow {
            Layout.fillWidth: true
            padding: 0
            spacing: 0

            delegate: PlasmaComponents.Label {
                required property string shortName

                horizontalAlignment: Text.AlignHCenter
                opacity: 0.6
                text: shortName
            }
        }
        Basic.MonthGrid {
            Layout.fillWidth: true
            month: picker.month
            padding: 0
            spacing: 0
            year: picker.year

            delegate: PlasmaComponents.ToolButton {
                required property var model
                readonly property string iso: picker.iso(model.year, model.month, model.day)

                checked: iso === picker.iso(picker.today.getFullYear(), picker.today.getMonth(), picker.today.getDate())
                enabled: iso >= picker.iso(picker.today.getFullYear(), picker.today.getMonth(), picker.today.getDate())
                implicitHeight: Kirigami.Units.gridUnit * 1.75
                implicitWidth: Kirigami.Units.gridUnit * 2
                objectName: "date"
                opacity: model.month === picker.month ? 1 : 0.4
                text: model.day
                onClicked: {
                    picker.close();
                    picker.pick(iso);
                }
            }
        }
    }
}
