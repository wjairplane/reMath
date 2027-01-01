
import QtQuick 2.15
Item {
    id: root
    width: 1404
    height: 1872
    property rect viewSelectionRect: Qt.rect(350,420,220,80)
    property rect sceneSelectionRect: Qt.rect(-352,420,220,80)
    property bool blocked: false
    property bool sideBlocked: false
    property int markX: 380
    property string sent: ""
    Rectangle { anchors.fill: parent; color: "white" }
    Canvas {
        x: root.markX
        y: 432
        width: 178
        height: 64
        onPaint: {
            var c = getContext("2d")
            c.lineWidth = 5
            c.lineCap = "round"
            c.strokeStyle = "black"
            c.beginPath()
            c.moveTo(5,14)
            c.bezierCurveTo(18,-6,53,5,32,28)
            c.lineTo(5,56)
            c.lineTo(46,56)
            c.moveTo(68,32)
            c.lineTo(102,32)
            c.moveTo(85,15)
            c.lineTo(85,49)
            c.moveTo(124,11)
            c.bezierCurveTo(167,-12,174,31,138,31)
            c.bezierCurveTo(178,28,163,76,122,52)
            c.stroke()
        }
    }
    Rectangle { visible: root.blocked; x: 362; y: 565; width: 10; height: 14; color: "black" }
    Rectangle { visible: root.sideBlocked; x: 640; y: 470; width: 10; height: 14; color: "black" }
    property bool portrait: true
    property int toolbarTool: 11
    property int toolbarGesture: 6
    property bool armed: true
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
