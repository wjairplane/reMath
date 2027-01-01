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
    property string sample: ""
    property string failure: ""
    property bool done: false
    property bool waiting: false
    property bool verifying: false
    property bool captured: false
    property bool processing: false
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
    function begin(document, selection) {
        view = document
        controller = view.sceneController
        pen = view.penHandler
        bounds = selection
        contextKey = context()
        console.log("reMath M2 view", view.width, view.height, bounds)
        expiry.start()
        if (!valid() || !(bounds.x >= 0 && bounds.y >= 0 && bounds.width >= 3 &&
            bounds.height >= 3 && bounds.x + bounds.width <= 1404 &&
            bounds.y + bounds.height <= 1872)) {
            reject("Need a full portrait view")
            return
        }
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
        processing = false
        frame.source = ""
        waiting = true
        expiry.interval = 4000
        expiry.restart()
    }
    function confirm() {
        if (failure) { finish("dismissed"); return }
        if (!waiting || !ready || !captured || done) return
        if (!valid()) { finish("view changed"); return }
        waiting = false
        verifying = true
        settle.restart()
    }
    onReadyChanged: {
        if (done || failure) return
        if (ready && waiting && !captured) {
            waiting = false
            settle.restart()
        } else if (!ready && (captured || processing || settle.running || writer.running)) {
            finish("tool changed")
        }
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
            // Wait until the lasso and our own controls are gone before grabbing.
            job.processing = true
            try {
                if (!job.view.grabToImage(function(result) {
                    if (job.done || !job.processing) return
                    frame.source = result.url
                })) job.reject("Capture unavailable")
            } catch (e) { job.reject("Capture unavailable") }
        }
    }
    Image {
        id: frame
        visible: false
        cache: false
        onStatusChanged: {
            if (status === Image.Ready) preview.requestPaint()
            if (status === Image.Error) job.reject("Capture failed")
        }
    }
    Rectangle {
        visible: job.waiting && job.captured && !job.failure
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
        visible: job.waiting || job.processing && frame.status === Image.Ready
        color: "white"
        border.width: 2
        radius: 10
        Canvas {
            id: preview
            x: 14
            y: 10
            width: 252
            height: 100
            onPaint: {
                if (!job.processing || frame.status !== Image.Ready || job.done) return
                try { job.analyze(getContext("2d")) }
                catch (err) { console.warn("reMath canvas", err); job.reject("Cannot read selection") }
            }
        }
        Text {
            anchors.verticalCenter: parent.verticalCenter
            x: job.captured && !job.failure ? 285 : 20
            font.pixelSize: 25
            text: job.failure || (job.captured ? "Write 42 in outlined area" : "Select Ballpoint in the toolbar")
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

    function blank(ctx, x, y) {
        if (x < 140 || x > 1140 || y < 140 || y > 1640) return false
        ctx.clearRect(0,0,142,100)
        ctx.drawImage(frame,x-10,y-5,142,100,0,0,142,100)
        var d = ctx.getImageData(0,0,142,100).data
        for (var i=0; i<d.length; i+=4)
            if (d[i+3] < 240 || Math.min(d[i],d[i+1],d[i+2]) < 175) return false
        return true
    }
    function analyze(ctx) {
        if (!valid() || !ready || frame.sourceSize.width !== 1404 || frame.sourceSize.height !== 1872) {
            reject("Unexpected view or image size")
            return
        }
        var r = bounds
        if (!verifying) {
            answerX = Math.max(140, Math.min(1140, Math.round(r.x)))
            answerY = Math.ceil(r.y+r.height+44)
            if (!blank(ctx,answerX,answerY)) {
                answerX = Math.ceil(r.x+r.width+44)
                answerY = Math.round(r.y+(r.height-90)/2)
            }
        }
        if (!blank(ctx,answerX,answerY)) { reject("No clear space for 42"); return }
        var scale = Math.min(252/r.width,100/r.height)
        var w = Math.max(1,Math.round(r.width*scale))
        var h = Math.max(1,Math.round(r.height*scale))
        ctx.clearRect(0,0,252,100)
        ctx.drawImage(frame,r.x,r.y,r.width,r.height,0,0,w,h)
        var pixels = ctx.getImageData(0,0,w,h).data
        var ink = 0
        var mask = ""
        for (var i=0; i<pixels.length; i+=4) {
            var dark = pixels[i+3] > 200 && pixels[i] < 175
            if (dark) ink++
            mask += dark ? "1" : "0"
        }
        processing = false
        frame.source = ""
        if (ink < 4 || ink > w*h*0.9) { reject("Check selection and retry"); return }
        if (!verifying) {
            console.log("reMath crop", w,h,ink,"target",answerX,answerY)
            sample = mask
            captured = true
            waiting = true
            return
        }
        if (sample !== mask) { reject("Selection changed"); return }
        expiry.stop()
        if (!writer.startCommand(500)) finish("launch failed")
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
