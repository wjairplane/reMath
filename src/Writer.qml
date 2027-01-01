import QtQuick 2.15
import net.asivery.CommandExecutor 1.0

// A short-lived job owned by the document, independent of the lasso menu.
Item {
    id: job
    objectName: "remathWriter"
    z: 10000
    anchors.fill: parent
    property var view
    property var controller
    property var pen
    property rect bounds
    property int answerX: -1
    property int answerY: -1
    property string contextKey
    property bool authorized: false
    property string failure: ""
    property bool done: false
    property bool waiting: false
    readonly property bool ready: !!pen && pen.lineTool === 15 && pen.gestureMode === 1

    function context() {
        return JSON.stringify([view.documentId, view.pageIndex, view.currentPageIndex,
            controller.pageIndex, controller.currentPageIndex, controller.currentLayerIndex,
            controller.zoom, controller.zoomScale, view.contentX, view.contentY])
    }
    function valid() {
        if (!view || !view.visible || !view.portrait || !controller ||
            view.sceneController !== controller || !pen || view.penHandler !== pen ||
            view.width !== 1404 || view.height !== 1872 || context() !== contextKey) return false
        var a = view.mapToItem(null, 0, 0)
        var b = view.mapToItem(null, 1404, 1872)
        return a.x === 0 && a.y === 0 && b.x === 1404 && b.y === 1872
    }
    function begin(document, selection, armed) {
        authorized = armed
        view = document
        controller = view.sceneController
        pen = view.penHandler
        bounds = selection
        contextKey = context()
        console.log("reMath placement-only view", view.width, view.height, bounds)
        expiry.start()
        if (!valid() || !(bounds.x >= 0 && bounds.y >= 0 && bounds.width >= 3 &&
            bounds.height >= 3 && bounds.x + bounds.width <= 1404 &&
            bounds.y + bounds.height <= 1872)) {
            reject("Need a full portrait view")
            return
        }
        answerX = Math.max(140, Math.min(1140, Math.round(bounds.x)))
        answerY = Math.ceil(bounds.y + bounds.height + 44)
        if (answerY > 1640) {
            answerX = Math.ceil(bounds.x + bounds.width + 44)
            answerY = Math.round(bounds.y + (bounds.height - 90) / 2)
        }
        if (answerX < 140 || answerX > 1140 || answerY < 140 || answerY > 1640) {
            reject("No room on screen")
            return
        }
        console.log("reMath placement", answerX, answerY, authorized ? "armed" : "outline only")
        waiting = true
    }
    function finish(reason) {
        if (done) return
        done = true
        console.log("reMath finish", reason)
        expiry.stop()
        settle.stop()
        if (writer.running) writer.terminateCommand(100)
        job.destroy()
    }
    function reject(reason) {
        console.warn("reMath refused", reason)
        failure = reason
        waiting = true
        expiry.interval = 4000
        expiry.restart()
    }
    function confirm() {
        if (failure) { finish("dismissed"); return }
        if (!waiting || !ready || !authorized || done) return
        if (!valid()) { finish("view changed"); return }
        waiting = false
        settle.restart()
    }
    onReadyChanged: {
        if (done || failure) return
        if (!ready && (settle.running || writer.running)) finish("tool changed")
    }
    Timer { id: expiry; interval: 20000; onTriggered: job.finish("expired") }
    Connections {
        target: job.view || null
        ignoreUnknownSignals: true
        function onVisibleChanged() { if (!job.view.visible) job.finish("view hidden") }
        function onPortraitChanged() { job.finish("rotation") }
        function onSceneControllerChanged() { job.finish("controller changed") }
        function onCurrentPageIndexChanged() { job.finish("page changed") }
        function onPageIndexChanged() { job.finish("page changed") }
    }
    Connections {
        target: job.controller || null
        ignoreUnknownSignals: true
        function onCurrentPageIndexChanged() { job.finish("controller page changed") }
        function onCurrentLayerIndexChanged() { job.finish("layer changed") }
        function onPageIndexChanged() { job.finish("controller page changed") }
        function onZoomChanged() { if (!job.valid()) job.finish("zoom changed") }
    }
    Timer {
        id: settle
        interval: 240
        onTriggered: {
            if (job.done || !job.valid() || !job.ready) { job.finish("view or tool changed"); return }
            if (!job.authorized) { job.finish("outline only"); return }
            expiry.stop()
            try {
                if (!writer.startCommand(500)) job.finish("launch failed")
            } catch (e) { job.finish(String(e)) }
        }
    }
    Rectangle {
        visible: job.waiting && !job.failure
        x: job.answerX - 10
        y: job.answerY - 10
        width: 142
        height: 110
        color: "transparent"
        border.width: 3
        radius: 6
    }
    Rectangle {
        width: 680
        height: 120
        x: (parent.width-width)/2
        y: job.answerY >= 0 && job.answerY < 300 ? 1610 : 100
        visible: job.waiting
        color: "white"
        border.width: 2
        radius: 10
        Text {
            anchors.verticalCenter: parent.verticalCenter
            x: 22
            font.pixelSize: 25
            text: job.failure || (!job.authorized ? "Outline only · No writing" :
                  job.ready ? "Write 42 only if the box is empty" : "Select Ballpoint in the toolbar")
        }
        MouseArea {
            anchors.fill: parent
            anchors.rightMargin: 86
            onClicked: job.confirm()
        }
        Rectangle {
            width: 2
            height: 74
            anchors.verticalCenter: parent.verticalCenter
            x: parent.width-86
            color: "black"
        }
        MouseArea {
            anchors.right: parent.right
            width: 86
            height: parent.height
            onClicked: job.finish("cancelled")
            Text { anchors.centerIn: parent; text: "×"; font.pixelSize: 40 }
        }
    }

    AsyncCommandExecutor {
        id: writer
        command: "/home/root/remath/control"
        arguments: ["place",String(job.answerX),String(job.answerY)]
        onStdErrAvailable: function(errors) { console.warn("reMath helper", errors) }
        onExitCodeChanged: { console.log("reMath exit", exitCode); job.finish("process ended") }
    }
    Component.onDestruction: {
        if (!done && writer.running) writer.terminateCommand(100)
    }
}
