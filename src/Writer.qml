import QtQuick 2.15
import net.asivery.CommandExecutor 1.0

// Created in the document's context. Dismissing the lasso can destroy its menu.
Item {
    id: job
    objectName: "remathWriter"
    z: 10000
    width: 540
    height: 86
    x: parent ? (parent.width - width) / 2 : 0
    y: 110
    visible: waiting && !done
    property var view
    property var controller
    property var pen
    property bool waiting: false
    readonly property bool ready: !!pen && pen.lineTool === 15 && pen.gestureMode === 1
    Rectangle {
        anchors.fill: parent
        color: "white"
        radius: 10
        border.width: 2
        Text {
            anchors.centerIn: parent
            font.pixelSize: 26
            text: job.ready ? "Write 42 at center" : "Select Ballpoint in the toolbar"
        }
        MouseArea {
            anchors.fill: parent
            onClicked: job.confirm()
        }
    }
    Timer {
        id: expiry
        interval: 20000
        onTriggered: job.finish("confirmation expired")
    }
    function confirm() {
        if (!waiting || done || !valid() || !ready) return
        waiting = false
        expiry.stop()
        settle.start()
    }
    property bool done: false

    function valid() {
        return view && view.visible && view.portrait && controller &&
            view.sceneController === controller && pen && view.penHandler === pen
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
    function begin(document) {
        view = document
        controller = view.sceneController
        pen = view.penHandler
        console.log("reMath manual writer v4")
        if (!valid()) { finish("view changed"); return }
        waiting = true
        expiry.start()
    }
    onReadyChanged: {
        if (!ready && !waiting && !done && (settle.running || writer.running))
            finish("tool changed")
    }
    Connections {
        target: job.view || null
        ignoreUnknownSignals: true
        function onVisibleChanged() { if (!job.view.visible) job.finish("view hidden") }
        function onPortraitChanged() { if (!job.view.portrait) job.finish("rotation") }
        function onSceneControllerChanged() { if (job.view.sceneController !== job.controller) job.finish("controller changed") }
    }
    Timer {
        id: settle
        interval: 120
        onTriggered: {
            if (job.done || !job.valid() || job.pen.lineTool !== 15 || job.pen.gestureMode !== 1) {
                job.finish("view or tool changed")
                return
            }
            try {
                if (!writer.startCommand(500)) job.finish("launch failed")
                else console.log("reMath writer started")
            } catch (e) { job.finish(String(e)) }
        }
    }
    AsyncCommandExecutor {
        id: writer
        command: "/home/root/remath/control"
        arguments: ["write"]
        onStdErrAvailable: function(errors) { console.warn("reMath helper", errors) }
        onExitCodeChanged: { console.log("reMath exit", exitCode); job.finish("process ended") }
    }
    Component.onDestruction: {
        if (!done) {
            console.warn("reMath document destroyed")
            if (writer.running) writer.terminateCommand(100)
        }
    }
}
