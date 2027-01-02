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
    property bool calibrating: false
    property bool collecting: false
    property int practiceRow: 0
    property int rowsSaved: 0
    property string rowStatus: ""
    function calibrate() {
        if (authorized || failure || done || recording || modeId || !valid()) return
        waiting = false
        calibrating = true
        expiry.interval = 120000
        expiry.restart()
    }
    function practice() {
        if (!calibrating || done || practiceRow >= 4) return
        if (!valid()) { finish("view changed"); return }
        if (!ready) return
        try {
            if (!collecting) {
                var idText = String(Date.now())
                var started = JSON.parse(commands.executeCommand("/home/root/remath/control",
                                                               ["mode",idText,"calibration"]))
                if (started.stdout.indexOf("recording") < 0) {
                    rowStatus = "Move pen away, then retry"
                    return
                }
                modeId = idText
                collecting = true
                rowStatus = ""
                expiry.interval = 60000
            } else {
                var reply = JSON.parse(commands.executeCommand("/home/root/remath/control",
                                                              ["row",modeId,String(practiceRow)]))
                var status = reply.stdout.trim()
                commands.executeCommand("/home/root/remath/control", ["end",modeId])
                modeId = ""
                collecting = false
                if (status === "saved") {
                    rowsSaved++
                    rowStatus = "Saved locally"
                } else {
                    rowStatus = "Row skipped · " + (status || "Reader unavailable")
                }
                practiceRow++
                expiry.interval = 120000
            }
            expiry.restart()
        } catch (error) { finish("calibration unavailable") }
    }
    Item {
        anchors.fill: parent
        visible: job.calibrating && !job.done
        Rectangle {
            x: 114; y: 116; width: 1176; height: 212
            radius: 12
            border.width: 2
            Text {
                x: 28; y: 20; font.pixelSize: 31
                text: "Calibration   ·   " + job.rowsSaved + " saved   " + job.rowStatus
            }
            Text {
                x: 28; y: 72; font.pixelSize: 24
                text: job.practiceRow >= 4 ? "Page complete. Tap Finish. Use a fresh page for more rows." :
                      !job.ready ? "Select Ballpoint. Use a blank portrait page at normal zoom." :
                      job.collecting ? "Write between the marks. Lift the pen and tap Save row with a finger." :
                      "60 seconds per row. Save stores shapes locally. Practice ink stays on this page."
            }
            Row {
                x: 20; y: 120; spacing: 20
                Repeater {
                    model: 2
                    Rectangle {
                        width: 558; height: 72; border.width: 2
                        property bool available: index === 1 || (job.ready && job.practiceRow < 4)
                        color: index === 0 && available ? "black" : "white"
                        Text {
                            anchors.centerIn: parent
                            font.pixelSize: 26
                            color: !parent.available ? "#888888" : index === 0 ? "white" : "black"
                            text: index === 1 ? (job.collecting ? "Discard row and finish" : "Finish") :
                                  job.collecting ? "Save row" : job.practiceRow >= 4 ? "Complete" :
                                  "Start row " + (job.practiceRow + 1)
                        }
                        MouseArea {
                            anchors.fill: parent
                            enabled: parent.available
                            onClicked: { if (index === 1) job.finish("calibration finished"); else job.practice() }
                        }
                    }
                }
            }
        }
        // Keep even transparent delegates outside the 84 x 150 capture
        // cells in ink.h. Native ink may exclude a whole overlay's bounds.
        Repeater {
            model: job.calibrating && job.practiceRow < 4 ? 2 : 0
            Row {
                objectName: index === 0 ? "guideAbove" : "guideBelow"
                readonly property bool above: index === 0
                x: 114
                y: 480 + 320 * job.practiceRow + (above ? -68 : 158)
                Repeater {
                    model: 14
                    Item {
                        width: 84
                        height: parent.above ? 60 : 12
                        Text {
                            visible: parent.parent.above
                            anchors.horizontalCenter: parent.horizontalCenter
                            font.pixelSize: 34
                            text: "0123456789+−×÷".charAt(index)
                        }
                        Rectangle {
                            x: 5
                            y: parent.parent.above ? 56 : 0
                            width: 74
                            height: 3
                            color: job.collecting ? "#444444" : "#aaaaaa"
                        }
                    }
                }
            }
        }
    }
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
        visible: !!job.modeId && !job.done && !job.calibrating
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
    property string updateState: ""
    property string updateVersion: ""
    property bool updating: false
    function updateAction(action) {
        if (done || authorized || recording || updating || !valid()) return
        if (action === "restore" && updateState !== "confirmRestore") {
            updateState = "confirmRestore"
            return
        }
        if (action === "restart" && updateState !== "confirmRestart") {
            updateState = "confirmRestart"
            return
        }
        expiry.stop()
        updating = true
        updateState = action
        updater.arguments = ["ota", action]
        try {
            if (updater.startCommand(500)) return
        } catch (e) { console.warn(e) }
        updateFinished(1)
    }
    function updateFinished(code) {
        updating = false
        updateState = code === 10 ? "available" : code === 11 ? "current" :
                      code === 12 ? "installed" : code === 0 && updateState === "restart" ? "restarting" : "error"
        expiry.interval = 120000
        expiry.restart()
    }
    AsyncCommandExecutor {
        id: updater
        command: "/home/root/remath/control"
        onStdOutAvailable: function(output) {
            if (/^[0-9.]+$/.test(output.trim())) job.updateVersion = output.trim()
        }
        onStdErrAvailable: function(errors) { console.warn("reMath update", errors) }
        onExitCodeChanged: job.updateFinished(exitCode)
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
    property var strokeStats: []
    readonly property bool countMismatch: strokeStats.length === 3 && Number(strokeStats[0]) > 0 &&
                                          strokeStats[0] !== strokeStats[1]
    readonly property bool missingOperator: !!expression && !/[0-9)][+*^\/-]/.test(expression)
    readonly property string answer: missingOperator ? "" : calculate(expression)

    // Bounded recursive descent. No execution of input as JavaScript.
    function calculate(s) {
        if (!s || s.length > 24) return ""
        var i = 0
        function atom() {
            var c = s.charAt(i)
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
        // Powers bind more tightly than unary minus and associate to the right.
        function power() {
            if (s.charAt(i) === "-") { i++; return -power() }
            var base = atom()
            if (s.charAt(i) !== "^") return base
            i++
            var exponent = power()
            if (!isFinite(base) || !isFinite(exponent) || exponent !== Math.floor(exponent) ||
                Math.abs(exponent) > 32 || (base === 0 && exponent <= 0)) return NaN
            var value = Math.pow(base, exponent)
            if (!isFinite(value) || Math.abs(value) > 1e12 || (value === 0 && base !== 0)) return NaN
            return value
        }
        function product() {
            var x = power()
            while (s.charAt(i) === "*" || s.charAt(i) === "/") {
                var op = s.charAt(i++)
                var y = power()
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
    property var samples: []
    property int corrected: -1
    property string learnMessage: ""
    property bool confirmForget: false
    readonly property int sampleIndex: selectedChar >= 0 ? selectedChar : corrected
    readonly property string digit: expression.charAt(sampleIndex)
    readonly property bool learnable: sampleIndex >= 0 && /^[0-9]$/.test(digit) &&
                                     samples.length === expression.length &&
                                     /^[01]{441}$/.test(samples[sampleIndex] || "")
    function profileAction(forget) {
        if (!editing || !waiting || done || !valid() || (!forget && !learnable)) return
        if (forget && !confirmForget) { confirmForget = true; return }
        confirmForget = false
        learnMessage = "Failed"
        var args = forget ? ["forget"] : ["learn",digit,samples[sampleIndex]]
        var reply = JSON.parse(commands.executeCommand("/home/root/remath/control", args))
        if (reply.stdout.trim() === (forget ? "cleared" : "saved"))
            learnMessage = forget ? "Cleared" : "Saved " + digit
    }
    function clearPrompt() {
        learnMessage = ""
        confirmForget = false
        corrected = -1
    }
    property int selectedChar: -1
    function selectChar(position) {
        if (!editing || position < 0 || position >= expression.length) return
        clearPrompt()
        selectedChar = position === selectedChar ? -1 : position
    }
    function keyPress(k) {
        if (!editing || !waiting) return
        clearPrompt()
        if (k === "Done") {
            selectedChar = expression.indexOf("?")
            if (selectedChar < 0 && answer) editing = false
            return
        }
        if (k === "^" && selectedChar > 0 && /[0-9]/.test(expression.charAt(selectedChar)) &&
                /[0-9)]/.test(expression.charAt(selectedChar-1))) {
            if (expression.length >= 24) return
            expression = expression.slice(0,selectedChar) + "^" + expression.slice(selectedChar)
            samples = []
            selectedChar = expression.indexOf("?")
            return
        }
        if (k === "Clear" || k === "⌫" || selectedChar < 0) samples = []
        if (k === "Clear") expression = ""
        else if (selectedChar >= 0 && selectedChar < expression.length) {
            corrected = selectedChar
            expression = expression.slice(0,selectedChar) + (k === "⌫" ? "" : k) +
                         expression.slice(selectedChar+1)
        } else if (k === "⌫") expression = expression.slice(0,-1)
        else if (expression.length < 24) expression += k
        selectedChar = expression.indexOf("?")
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
        editing = armed && (!answer || countMismatch)
        selectedChar = expression.indexOf("?")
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
        objectName: "reMathAnswerOutline"
        visible: job.waiting && !job.failure && job.answerX >= 0 && job.answerY >= 0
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
        property int stripHeight: job.expression.length > 12 ? 136 : 68
        id: panel
        height: job.editing ? 564 + stripHeight : (!job.authorized && !job.failure && !job.recording ? 244 : 162)
        x: (parent.width-width)/2
        y: job.answerY >= 0 && job.answerY < 825 ? 1872-height-105 : 96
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
                onClicked: { if (job.editing) job.keyPress("Done"); else job.editing = true }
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
                    text: job.editing ? (job.selectedChar >= 0 ? "Replace, delete, or insert ^ before a digit" : "Tap a character to replace it, or type to add") :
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
        Rectangle {
            visible: !job.authorized && !job.failure && !job.recording
            y: 162
            width: parent.width/2
            height: 80
            border.width: 1
            Text { anchors.centerIn: parent; text: "Calibrate…"; font.pixelSize: 24 }
            MouseArea { anchors.fill: parent; onClicked: job.calibrate() }
        }
        Rectangle {
            visible: !job.authorized && !job.failure && !job.recording
            y: 162
            x: parent.width/2
            width: parent.width/2
            height: 80
            border.width: 1
            Text { anchors.centerIn: parent; text: "reMath 4.6.0 · Updates"; font.pixelSize: 24 }
            MouseArea { anchors.fill: parent; onClicked: { job.updateState = "menu"; expiry.restart() } }
        }
        Rectangle {
            anchors.fill: parent
            visible: job.updateState !== ""
            z: 5
            border.width: 2
            radius: 10
            MouseArea { anchors.fill: parent }
            Text {
                x: 20; y: 8; width: 700; height: 72
                font.pixelSize: 26
                minimumPixelSize: 16
                fontSizeMode: Text.Fit
                verticalAlignment: Text.AlignVCenter
                text: job.updating ? (job.updateState === "check" ? "Checking GitHub…" : "Please wait…") :
                      job.updateState === "available" ? "Install reMath " + job.updateVersion + " from GitHub?" :
                      job.updateState === "current" ? "reMath is up to date" :
                      job.updateState === "installed" ? "Installed · Save and sync before restarting" :
                      job.updateState === "confirmRestart" ? "Restart notebook app now? Save and sync first." :
                      job.updateState === "confirmRestore" ? "Restore the previous reMath files?" :
                      job.updateState === "error" ? "Failed · Check Wi-Fi, clock or backup availability" :
                      "reMath 4.6.0 · Wi-Fi required to check GitHub"
            }
            Text { x: 760; y: 12; text: "×"; font.pixelSize: 40; visible: !job.updating }
            MouseArea {
                x: 730; width: 88; height: 78; enabled: !job.updating
                onClicked: job.finish("updates closed")
            }
            Repeater {
                model: job.updating ? [] : job.updateState === "available" ? ["apply","back"] :
                       job.updateState === "confirmRestore" ? ["restore","back"] :
                       job.updateState === "confirmRestart" ? ["restart","back"] :
                       job.updateState === "installed" ? ["restart","back"] : ["check","restore","restart"]
                Rectangle {
                    width: 810 / (job.updateState === "available" ||
                        job.updateState === "installed" || job.updateState.indexOf("confirm") === 0 ? 2 : 3)
                    x: 5 + index * width; y: 86; height: 148
                    border.width: 1
                    Text {
                        anchors.centerIn: parent
                        font.pixelSize: 24
                        text: modelData === "check" ? "Check updates" : modelData === "apply" ? "Install" :
                              modelData === "back" ? "Back" : modelData === "restart" ?
                              (job.updateState === "confirmRestart" ? "Restart now" : "Restart UI…") :
                              (job.updateState === "confirmRestore" ? "Restore" : "Roll back…")
                    }
                    MouseArea {
                        anchors.fill: parent
                        onClicked: {
                            if (modelData === "back") job.updateState = "menu"
                            else job.updateAction(modelData)
                        }
                    }
                }
            }
        }
        Text {
            x: 16
            y: 166
            width: 790
            height: 40
            visible: job.editing
            font.pixelSize: 23
            fontSizeMode: Text.Fit
            text: (job.missingOperator ? "Missing operator" : job.countMismatch ? "Check all symbols" : "Review") +
                  (job.strokeStats.length === 3 ? "  ·  Items " + job.strokeStats[0] +
                   "  ·  Strokes " + job.strokeStats[1] + "  ·  Groups " + job.strokeStats[2] : "")
        }
        Grid {
            x: 14
            y: 210
            columns: 12
            visible: job.editing
            Repeater {
                model: job.editing ? job.expression.length : 0
                Rectangle {
                    width: 66
                    height: 66
                    border.width: 1
                    color: job.selectedChar === index ? "black" : "white"
                    Text {
                        anchors.centerIn: parent
                        text: job.expression.charAt(index)
                        color: job.selectedChar === index ? "white" : "black"
                        font.pixelSize: 32
                    }
                    MouseArea { anchors.fill: parent; onClicked: job.selectChar(index) }
                }
            }
        }
        Row {
            visible: job.editing
            y: 490 + panel.stripHeight
            x: 10
            Rectangle {
                width: 478; height: 64
                border.width: 1
                Text {
                    anchors.centerIn: parent
                    font.pixelSize: 23
                    text: job.learnMessage || (job.learnable ? "Save " + job.digit + " as a local sample" :
                                               "Select a digit to teach reMath")
                }
                MouseArea {
                    anchors.fill: parent
                    enabled: job.learnable && !job.learnMessage
                    onClicked: job.profileAction(false)
                }
            }
            Rectangle {
                width: 322; height: 64
                border.width: 1
                Text {
                    anchors.centerIn: parent
                    font.pixelSize: 23
                    text: job.confirmForget ? "Confirm erase all" : "Erase samples…"
                }
                MouseArea { anchors.fill: parent; onClicked: job.profileAction(true) }
            }
        }
        Grid {
            y: 210 + panel.stripHeight
            x: 10
            columns: 5
            visible: job.editing
            Repeater {
                model: ["7","8","9","/","⌫","4","5","6","*","(","1","2","3","-",")","0",".","Clear","+","^"]
                Rectangle {
                    width: 160
                    height: 68
                    border.width: 1
                    color: key.pressed ? "black" : "white"
                    Text {
                        anchors.centerIn: parent
                        text: modelData === "*" ? "×" : modelData === "/" ? "÷" : modelData === "^" ? "x^y" : modelData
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
