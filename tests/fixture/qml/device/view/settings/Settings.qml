import QtQuick
import QtQuick.Layouts
Item {
    id: root
    width: 1404
    height: 1872
    property int _selectedPage: 0
    property bool showLabels: true
    function sideBarItemClicked(page) { _selectedPage = page }
    Timer { id: sidebarTimer }
    FocusScope {
        id: settingsSidebar
        ColumnLayout {
            id: settingsColumn
            Repeater { id: settingsRepeater; model: 0; Item {} }
        }
    }
    Loader { id: payloadLoader; x: 400; width: 1004; height: 1872 }
}
