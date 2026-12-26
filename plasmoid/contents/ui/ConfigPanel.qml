import QtQuick
import QtQuick.Controls as QQC2
import QtQuick.Layouts
import org.kde.iconthemes as IconThemes
import org.kde.kcmutils as KCM
import org.kde.kirigami as Kirigami

KCM.SimpleKCM {
    id: page

    property string cfg_icon
    property string cfg_showTask
    property int cfg_scrollMode
    property alias cfg_fade: fade.checked
    property alias cfg_rotate: rotate.checked
    property alias cfg_tint: tint.checked
    property alias cfg_maxWidth: maxWidth.value
    property alias cfg_scrollSpeed: scrollSpeed.value
    property alias cfg_scrolling: scrolling.checked

    Kirigami.FormLayout {
        RowLayout {
            Kirigami.FormData.label: "Icon:"

            QQC2.Button {
                icon.name: page.cfg_icon
                icon.source: page.cfg_icon ? "" : Qt.resolvedUrl("../icons/obsidian-buddy-symbolic.svg")
                text: "Choose…"
                onClicked: iconDialog.open()

                IconThemes.IconDialog {
                    id: iconDialog

                    onIconNameChanged: {
                        if (iconName) {
                            page.cfg_icon = iconName;
                        }
                    }
                }
            }
            QQC2.Button {
                enabled: page.cfg_icon !== ""
                text: "Use default"
                onClicked: page.cfg_icon = ""
            }
        }

        QQC2.CheckBox {
            id: tint

            text: "Colour it when something needs attention"
        }

        QQC2.ComboBox {
            Kirigami.FormData.label: "Show the text:"
            currentIndex: indexOfValue(page.cfg_showTask)
            model: [
                { text: "Only for today or when urgent", value: "today" },
                { text: "Always", value: "always" },
                { text: "Never", value: "never" }
            ]
            textRole: "text"
            valueRole: "value"
            onActivated: page.cfg_showTask = currentValue
            Component.onCompleted: currentIndex = Qt.binding(() => indexOfValue(page.cfg_showTask))
        }

        QQC2.SpinBox {
            id: maxWidth

            Kirigami.FormData.label: "Maximum width:"
            enabled: page.cfg_showTask !== "never"
            from: 50
            stepSize: 10
            textFromValue: value => `${value} px`
            to: 1000
            valueFromText: text => parseInt(text) || from
        }

        QQC2.CheckBox {
            id: rotate

            enabled: page.cfg_showTask !== "never"
            text: "Take turns when there are several"
        }

        Item {
            Kirigami.FormData.isSection: true
            Kirigami.FormData.label: "Long text"
        }

        QQC2.CheckBox {
            id: fade

            text: "Fade out at the edges"
        }

        QQC2.CheckBox {
            id: scrolling

            text: "Scroll"
        }

        QQC2.ComboBox {
            Kirigami.FormData.label: "When:"
            currentIndex: page.cfg_scrollMode
            enabled: scrolling.checked
            model: ["Always", "Only on mouse over", "Always, except on mouse over"]
            onActivated: page.cfg_scrollMode = currentIndex
        }

        QQC2.Slider {
            id: scrollSpeed

            Kirigami.FormData.label: "Speed:"
            Layout.preferredWidth: Kirigami.Units.gridUnit * 10
            enabled: scrolling.checked
            from: 1
            snapMode: QQC2.Slider.SnapAlways
            stepSize: 1
            to: 10
        }
    }
}
