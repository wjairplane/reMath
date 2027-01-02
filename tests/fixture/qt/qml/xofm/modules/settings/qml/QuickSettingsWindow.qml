import QtQuick
import QtQuick.Layouts
Item {
    id: root
    visible: false
    property QtObject windowNavigator: QtObject {
        function close(name) { if (name === "settings/window/quicksettings") root.visible = false }
    }
    Item {
        ColumnLayout {
            id: _layout
            width: 420
            RowLayout { id: _columnRow }
            Item { Layout.preferredHeight: 32 }
        }
    }
}
