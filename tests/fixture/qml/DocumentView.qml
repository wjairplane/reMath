
import QtQuick 2.15
Item {
    id: root
    width: 1404
    height: 1872
    property bool portrait: true
    property int writes: 0
    property int clears: 0
    property QtObject sceneController: QtObject {
        function clearSelectedItems() { root.clears++; Qt.callLater(function(){ loader.source = "" }) }
    }
    property QtObject penHandler: QtObject {
        property int lineTool: 11
        property int gestureMode: 6
    }
    Loader { id: loader; source: "SelectionContextualMenu.qml" }
}
