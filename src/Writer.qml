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

    property string expression: ""
    property bool editing: false
    property bool recordPrompt: false
    property bool recording: false
    CommandExecutor { id: commands }
    property string modeId: ""
    property var ownerMode: null
    property bool paused: false
    property bool modePrompt: false
    property double deadline: 0
    function active() {
        return !done && valid() && Date.now() < deadline
    }
    function startMode() {
        if (authorized || failure || done || recording || !valid() || modeId) return
        if (!modePrompt) { recordPrompt = false; modePrompt = true; return }
        modeId = String(Date.now())
        deadline = Date.now() + 300000
        objectName = "remathSession"
        waiting = false
        listen("mode")
    }
    function listen(action) {
        if (!active()) { finish("mode expired"); return }
        try {
            var result = JSON.parse(commands.executeCommand("/home/root/remath/control", [action,modeId]))
            if (result.stdout.indexOf("recording") >= 0) {
                paused = false
                expiry.interval = Math.max(1, Math.min(60000, deadline - Date.now()))
                expiry.restart()
                return
            }
        } catch (e) { console.warn(e) }
        finish("reader unavailable")
    }
    Connections {
        target: job.ownerMode || null
        ignoreUnknownSignals: true
        function onDoneChanged() {
            if (job.ownerMode && job.ownerMode.done && job.waiting) job.finish("mode stopped")
        }
    }
    function stopMode() { finish("mode stopped") }
    Rectangle {
        visible: !!job.modeId && !job.done
        anchors.horizontalCenter: parent.horizontalCenter
        y: 12
        width: 346
        height: 68
        radius: 10
        border.width: 2
        Text {
            anchors.centerIn: parent
            font.pixelSize: 24
            text: job.paused ? "Math paused · Stop" : "Math recording · Stop"
        }
        MouseArea { anchors.fill: parent; onClicked: job.stopMode() }
    }
    function startNext() {
        modePrompt = false
        if (authorized || failure || done || recording || !valid()) return
        if (!recordPrompt) { recordPrompt = true; return }
        var r = JSON.parse(commands.executeCommand("/home/root/remath/control", ["arm","disposable"]))
        if (r.stdout.trim().indexOf("recording") < 0) {
            reject("Move pen away and retry")
            return
        }
        recording = true
        expiry.interval = 3500
        expiry.restart()
    }
    readonly property string answer: calculate(expression)

    // Bounded recursive descent. No execution of input as JavaScript.
    function calculate(s) {
        if (!s || s.length > 24) return ""
        var i = 0
        function atom() {
            var c = s.charAt(i)
            if (c === "-") { i++; return -atom() }
            if (c === "(") {
                i++
                var a = sum()
                if (s.charAt(i++) !== ")") return NaN
                return a
            }
            var start = i
            while (s.charAt(i) >= "0" && s.charAt(i) <= "9") i++
            if (s.charAt(i) === ".") {
                i++
                while (s.charAt(i) >= "0" && s.charAt(i) <= "9") i++
            }
            if (start === i || i-start > 10) return NaN
            return Number(s.slice(start,i))
        }
        function product() {
            var x = atom()
            while (s.charAt(i) === "*" || s.charAt(i) === "/") {
                var op = s.charAt(i++)
                var y = atom()
                if (op === "/" && y === 0) return NaN
                x = op === "*" ? x*y : x/y
                if (Math.abs(x) > 1e12) return NaN
            }
            return x
        }
        function sum() {
            var x = product()
            while (s.charAt(i) === "+" || s.charAt(i) === "-") {
                var op = s.charAt(i++)
                var y = product()
                x = op === "+" ? x+y : x-y
                if (Math.abs(x) > 1e12) return NaN
            }
            return x
        }
        var result = sum()
        if (i !== s.length || !isFinite(result)) return ""
        var rounded = Number(result.toFixed(4))
        if (rounded === 0 && result !== 0) return ""
        var text = String(rounded)
        return text.length <= 8 ? text : ""
    }
    function keyPress(k) {
        if (!editing || !waiting) return
        if (k === "Done") editing = false
        else if (k === "Clear") expression = ""
        else if (k === "⌫") expression = expression.slice(0,-1)
        else if (expression.length < 24) expression += k
    }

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
    function begin(document, selection, armed, reading) {
        expression = reading || ""
        editing = armed && !answer
        authorized = armed
        view = document
        controller = view.sceneController
        pen = view.penHandler
        bounds = selection
        contextKey = context()
        console.log("reMath arithmetic view", view.width, view.height, bounds)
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
        if (modeId) commands.executeCommand("/home/root/remath/control", ["end",modeId])
        if (ownerMode) ownerMode.finish("review closed")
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
        if (!waiting || !ready || !authorized || !answer || editing || done) return
        if (!valid()) { finish("view changed"); return }
        waiting = false
        settle.restart()
    }
    onReadyChanged: {
        if (done || failure) return
        if (!ready && (settle.running || writer.running)) finish("tool changed")
    }
    Timer { id: expiry; interval: 45000; onTriggered: job.finish("expired") }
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
        width: 820
        height: job.editing ? 442 : 162
        x: (parent.width-width)/2
        y: job.answerY >= 0 && job.answerY < 650 ? 1872-height-105 : 96
        visible: job.waiting
        color: "white"
        border.width: 2
        radius: 10
        Text {
            x: 24
            y: 18
            width: 690
            height: 54
            font.pixelSize: 34
            minimumPixelSize: 18
            fontSizeMode: Text.Fit
            text: job.failure || (!job.authorized ?
                (job.recording ? "Recording · Write now, then lasso" :
                 job.modePrompt ? "All pen contacts · RAM only · 60 s per round" :
                 job.recordPrompt ? "All pen strokes · 60 s · Local memory" : "No recording · Disposable page only") :
                (job.expression || "No reading") + (job.answer ? "  ≈  " + job.answer : "  ·  Check input"))
        }
        MouseArea {
            anchors.right: parent.right
            width: 86
            height: 78
            onClicked: {
                if (!job.ownerMode && (job.recording || job.authorized))
                    commands.executeCommand("/home/root/remath/control", ["stop"])
                job.finish("cancelled")
            }
            Text { anchors.centerIn: parent; text: "×"; font.pixelSize: 40 }
        }
        Rectangle { x: 0; y: 78; width: parent.width; height: 2; color: "black" }
        Row {
            y: 80
            visible: job.authorized && !job.failure
            MouseArea {
                width: 172
                height: 80
                onClicked: job.editing = !job.editing
                Text { anchors.centerIn: parent; text: job.editing ? "Done" : "Edit"; font.pixelSize: 26 }
            }
            Rectangle { width: 2; height: 80; color: "black" }
            MouseArea {
                width: 644
                height: 80
                onClicked: job.confirm()
                Text {
                    anchors.centerIn: parent
                    font.pixelSize: 25
                    text: job.editing ? "Check the expression, then tap Done" :
                          !job.answer ? "Edit the expression" :
                          !job.ready ? "Select Ballpoint in the toolbar" :
                          "Write " + job.answer + " only if the box is empty"
                }
            }
        }
        Text {
            visible: !job.authorized || !!job.failure
            x: 24
            y: 102
            font.pixelSize: 24
            text: job.failure ? "Dismiss and retry" : job.recording ?
                "Tap Math → Calculate to finish" : job.recordPrompt ?
                "Confirm one recording" : "Record next expression…"
        }
        MouseArea {
            y: 80
            width: parent.width/2
            height: 80
            visible: !job.authorized && !job.failure && !job.recording
            onClicked: job.startNext()
        }
        Rectangle {
            visible: !job.authorized && !job.failure && !job.recording &&
                     !!job.view && typeof job.view.reMathCreateWriter === "function"
            x: parent.width/2
            y: 80
            width: parent.width/2
            height: 80
            border.width: 1
            Text {
                anchors.centerIn: parent
                font.pixelSize: 24
                text: job.modePrompt ? "Start up to 5 min" : "Math mode…"
            }
            MouseArea { anchors.fill: parent; onClicked: job.startMode() }
        }
        Grid {
            y: 80+82
            x: 10
            columns: 5
            visible: job.editing
            Repeater {
                model: ["7","8","9","/","⌫","4","5","6","*","(","1","2","3","-",")","0",".","Clear","+","Done"]
                Rectangle {
                    width: 160
                    height: 68
                    border.width: 1
                    color: key.pressed ? "black" : "white"
                    Text {
                        anchors.centerIn: parent
                        text: modelData === "*" ? "×" : modelData === "/" ? "÷" : modelData
                        font.pixelSize: 28
                        color: key.pressed ? "white" : "black"
                    }
                    MouseArea { id: key; anchors.fill: parent; onClicked: job.keyPress(modelData) }
                }
            }
        }
    }
    AsyncCommandExecutor {
        id: writer
        command: "/home/root/remath/control"
        arguments: ["answer",String(job.answerX),String(job.answerY),job.answer]
        onStdErrAvailable: function(errors) { console.warn("reMath helper", errors) }
        onExitCodeChanged: {
            console.log("reMath exit", exitCode)
            if (!job.done && exitCode === 0 && job.ownerMode) {
                var session = job.ownerMode
                job.ownerMode = null
                session.listen("resume")
            }
            job.finish("process ended")
        }
    }
    Component.onDestruction: {
        if (!done && modeId) commands.executeCommand("/home/root/remath/control", ["end",modeId])
        if (!done && writer.running) writer.terminateCommand(100)
    }
}
