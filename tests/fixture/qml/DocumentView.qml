
import QtQuick 2.15
Item {
    id: root
    width: 1404
    height: 1872
    property bool portrait: true
    property int toolbarTool: 11
    property int toolbarGesture: 6
    property int writes: 0
    property int clears: 0
    property QtObject sceneController: QtObject {
        function clearSelectedItems() { root.clears++; Qt.callLater(function(){ loader.source = "" }) }
    }
    property QtObject penHandler: QtObject {
        property int lineTool: root.toolbarTool
        property int gestureMode: root.toolbarGesture
    }
    Loader { id: loader; source: "SelectionContextualMenu.qml" }
}
