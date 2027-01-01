import QtQuick 2.15
import net.asivery.CommandExecutor 1.0

// Created in the document's context. Dismissing the lasso can destroy its menu.
Item {
    id: job
    visible: false
    property var view
    property var controller
    property var pen
    property var previous
    property bool done: false

    function valid() {
        return view && view.visible && view.portrait && controller &&
            view.sceneController === controller && pen && view.penHandler === pen
    }
    function finish(reason) {
        if (done) return
        done = true
        console.log("reMath finish", reason)
        settle.stop()
        if (writer.running) writer.terminateCommand(100)
        restoreTool()
        job.destroy()
    }
    function restoreTool() {
        if (pen && previous) {
            if (pen.lineTool === 15) pen.lineTool = previous[0]
            if (pen.gestureMode === 1) pen.gestureMode = previous[1]
        }
    }
    function begin(document) {
        view = document
        controller = view.sceneController
        pen = view.penHandler
        previous = [pen.lineTool, pen.gestureMode]
        try {
            console.log("reMath document writer v2")
            controller.clearSelectedItems()
            if (done || !valid()) { finish("view changed"); return }
            pen.lineTool = 15
            pen.gestureMode = 1
            settle.start()
        } catch (e) { finish(String(e)) }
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
            restoreTool()
        }
    }
}
