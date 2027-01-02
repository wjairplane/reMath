import os
from pathlib import Path
import subprocess as sp
import struct
import sys

out = Path("build")
out.mkdir(exist_ok=True)
sp.run(["cc","-std=c11","-Wall","-Wextra","-Werror","src/pen.c","-o","build/host"],check=True)
trace = sp.check_output(["build/host","--simulate"],text=True)
assert sp.run(["build/host","--unknown"]).returncode == 2
down = proximity = pressure = 0
paths = []
for row in trace.splitlines():
    kind,code,value = map(int,row.split())
    if kind == 1 and code == 320:
        proximity = value
    elif kind == 1 and code == 330:
        if value:
            assert proximity and not down
            paths.append([])
        down = value
    elif kind == 3:
        if code == 0:
            y = round(1871-value*1871/20966)
        if code == 1:
            x = round(value*1403/15725)
        if code == 24:
            pressure = value
    elif kind == 0 and down:
        assert proximity and pressure and 640 <= x <= 766 and 888 <= y <= 982
        paths[-1].append(f"{x},{y}")
assert not (down or proximity or pressure)
assert [p[-1] for p in paths] == ["699,947","685,980","764,978"]
(out/"42.svg").write_text('<svg xmlns="http://www.w3.org/2000/svg" viewBox="630 880 146 110">' +
    ''.join(f'<polyline points="{" ".join(p)}" fill="none" stroke="black" stroke-width="3" stroke-linejoin="round"/>' for p in paths) + '</svg>')
for x,y in [(140,140),(350,544),(1140,1640)]:
    shifted = sp.check_output(["build/host","--simulate",str(x),str(y)],text=True)
    for before,after in zip(trace.splitlines(),shifted.splitlines(),strict=True):
        t,c,v = map(int,before.split())
        nt,nc,nv = map(int,after.split())
        assert (t,c) == (nt,nc)
        if (t,c) == (3,0):
            assert abs((v-nv)*1871/20966-(y-890)) < 0.1
        elif (t,c) == (3,1):
            assert abs((nv-v)*1403/15725-(x-642)) < 0.1
        else:
            assert nv==v
    if os.getenv("QEMU_ARM"):
        assert sp.check_output([os.environ["QEMU_ARM"],"build/pen","--simulate",str(x),str(y)],text=True)==shifted
for x,y in [("139","140"),("1141","200"),("200","1641"),("2e2","160"),("-200","180")]:
    assert sp.run(["build/host","--simulate",x,y]).returncode==2
print("Pen trace passed")
if os.getenv("QEMU_ARM"):
    assert sp.check_output([os.environ["QEMU_ARM"],"build/pen","--simulate"],text=True) == trace
    print("ARM trace matched")
sys.path.insert(0,"scripts")
from prepare import prepare
name = b"/qml/SelectionContextualMenu.qml"
key = 5481
for byte in name:
    key = (key*33+byte) % 2**64
def record(k,s):
    return struct.pack(">QI",k,len(s))+s
table = record(0,b"Hashtab file for QMLDIFF. Do not edit.") + record(17607111715072197239,b"3.29.1.2") + record(key,name)
table += record(1234,b"/qml/DocumentView.qml")
table += record(4321,b"/qml/device/view/settings/Settings.qml")
table += record(4322,b"/qt/qml/xofm/modules/settings/qml/QuickSettingsWindow.qml")
for invalid in [b"", table[:-1], table+table, table.replace(b"3.29",b"3.28")]:
    try:
        prepare(invalid,"Rectangle")
    except ValueError:
        continue
    raise AssertionError("accepted invalid table")
(out/"test.tab").write_bytes(table)
(out/"test.qmd").write_text(prepare(table))
sp.run(["qmldiff","apply-diffs","--version","3.29.1.2","--hashtab","build/test.tab","tests/fixture","build/applied","build/test.qmd"],check=True)
patched = next((out/"applied").rglob("SelectionContextualMenu.qml")).read_text()
assert "reMathFactory" in patched
print("QMLDiff passed")
os.environ["QT_QPA_PLATFORM"]="offscreen"
os.environ["QT_QUICK_BACKEND"]="software"
from PySide6.QtQuick import QQuickWindow
from PySide6.QtGui import QGuiApplication
from PySide6.QtCore import QUrl,QObject,QMetaObject
from PySide6.QtQml import QQmlEngine, QQmlComponent
from PySide6.QtTest import QTest
app = QGuiApplication([])
engine = QQmlEngine()
# Exercise the emitted QML with local stand-ins for the two executor types.
source = patched[patched.index("Rectangle"):].replace("import net.asivery.CommandExecutor 1.0","")
scene = (out/"applied/qml/DocumentView.qml").read_text().replace("import net.asivery.CommandExecutor 1.0","")
for name,content in {
    "SelectionContextualMenu": source,
    "CommandExecutor": """Item {
        function executeCommand(cmd, args) { return JSON.stringify({stderr: args[0]==="recognize" && parent.parent.parent.writes === 2 ? "2,4,3" : "", stdout: args[0]==="row" ? "saved" : args[0]==="end" ? "" : args[0]==="learn" ? "saved" : args[0]==="forget" ? "cleared" : ["mode","resume","arm"].indexOf(args[0])>=0 ? "recording" : args[0]==="recognize" ? "2+3\\n"+"1".repeat(441)+"\\n-\\n"+"1".repeat(441) : (parent.parent.parent.armed ? "ready" : "")}) }
    }
""",
    "AsyncCommandExecutor": """Item {
        property string command
        property var arguments
        property bool running: false
        signal stdOutAvailable(string output)
        signal stdErrAvailable(string errors)
        property int exitCode: -1
        function startCommand(ms) {
            if (this.arguments[0] === "ota") {
                running = true
                var action = this.arguments[1]
                Qt.callLater(function() {
                    running = false
                    if (action === "check") stdOutAvailable("4.1.2")
                    exitCode = action === "check" ? 10 : 12
                })
                return true
            }
            running = true
            parent.parent.sent = this.arguments.join(",")
            parent.parent.writes++
            Qt.callLater(function(){ running = false; exitCode = 0 })
            return true
        }
    }
"""
}.items():
    (out/(name+".qml")).write_text("import QtQuick 2.15\n"+content)

component = QQmlComponent(engine)
component.setData(scene.encode(),QUrl.fromLocalFile(str((out/"View.qml").resolve())))
assert component.isReady(), component.errorString()
windows=[]
def create():
    win=QQuickWindow()
    win.resize(1404,1872)
    windows.append(win)
    doc=component.create()
    doc.setParentItem(win.contentItem())
    win.show()
    for _ in range(80):
        QTest.qWait(20)
        if doc.findChild(QObject,"remathAction"):
            break
    return doc
root = create()
QTest.qWait(130)
button = root.findChild(QObject,"remathAction")
assert button
for portrait in [False, True]:
    root.setProperty("portrait",portrait)
    assert QMetaObject.invokeMethod(button,"choose")
    assert root.property("writes") == 0
    assert QMetaObject.invokeMethod(button,"choose")
    QTest.qWait(130)
    assert root.property("writes") == root.property("clears") == 0
    assert root.property("penHandler").property("lineTool") == 11
    if portrait:
        job = root.findChild(QObject, "remathWriter")
        assert job and job.property("visible")
        assert QMetaObject.invokeMethod(job, "confirm")
        assert job.property("waiting")
        # Only the mock native toolbar changes the tool and unloads the lasso.
        root.setProperty("toolbarTool", 15)
        root.setProperty("toolbarGesture", 1)
        assert QMetaObject.invokeMethod(root.property("sceneController"),"clearSelectedItems")
        QTest.qWait(600)
        assert job.property("authorized")
        assert job.property("expression")=="2+3" and job.property("answer")=="5"
        for expression,answer in [("2^3","8"),("3^2+4^2","25"),("2^10","1024"),
                ("-2^2","-4"),("(-2)^2","4"),("2^-3","0.125"),("2^3^2","512"),
                ("(2+3)^2","25"),("2*3^2","18"),("0^0",""),("2^",""),("0^-2",""),
                ("9^0.5",""),("1^33",""),("2^^3",""),("2^32",""),("4*5","20"),("9-6","3"),("8/2","4"),("10+7","17"),
                ("1.5+2","3.5"),("3-12","-9"),("1/3","0.3333"),("2+3*4","14"),
                ("(2+3)*4","20"),("-2*-5","10"),("1/0",""),("5+",""),("()",""),
                ("2?3",""),("99999999+1",""),("1/1000000","")]:
            job.setProperty("expression",expression)
            assert job.property("answer")==answer,(expression,job.property("answer"))
        assert QMetaObject.invokeMethod(job, "confirm")
        assert job.property("waiting")
        job.setProperty("editing",True)
        from PySide6.QtCore import Q_ARG
        job.setProperty("expression","23")
        QMetaObject.invokeMethod(job,"selectChar",Q_ARG("QVariant",1))
        QMetaObject.invokeMethod(job,"keyPress",Q_ARG("QVariant","^"))
        assert job.property("expression")=="2^3" and job.property("answer")=="8"
        job.setProperty("expression","13")
        assert job.property("missingOperator") and not job.property("answer")
        QMetaObject.invokeMethod(job,"keyPress",Q_ARG("QVariant","Done"))
        assert job.property("editing")
        job.setProperty("expression","8?2")
        assert QMetaObject.invokeMethod(job,"keyPress",Q_ARG("QVariant","Done"))
        assert job.property("editing") and job.property("selectedChar")==1
        assert QMetaObject.invokeMethod(job,"keyPress",Q_ARG("QVariant","/"))
        assert job.property("expression")=="8/2" and job.property("answer")=="4"
        assert QMetaObject.invokeMethod(job,"selectChar",Q_ARG("QVariant",0))
        assert QMetaObject.invokeMethod(job,"keyPress",Q_ARG("QVariant","6"))
        assert job.property("expression")=="6/2" and job.property("answer")=="3"
        for key in ["Clear","2","+","4","⌫","3","Done"]:
            assert QMetaObject.invokeMethod(job,"keyPress",Q_ARG("QVariant",key))
        assert job.property("expression")=="2+3" and not job.property("editing")
        assert job.property("answer")=="5"
        QTest.qWait(60)
        screen=windows[0].grabWindow()
        assert screen.save("build/selection-preview.png")
        assert screen.pixelColor(341,570).lightness()<100, "missing output outline"
        assert root.property("writes") == 0
        assert QMetaObject.invokeMethod(job, "confirm")
        QTest.qWait(600)
        assert root.property("sent") == "answer,350,544,5", root.property("sent")
        assert root.property("writes") == 1
        assert root.property("penHandler").property("lineTool") == 15
print("Qt menu passed")

# Synthetic toolbar values distinguish both eraser transitions from the lasso.
def check_toolbar(document):
    handler = document.property("penHandler")
    for tool, gesture in [(31, 7), (32, 8), (15, 1), (11, 6)]:
        document.setProperty("toolbarTool", tool)
        document.setProperty("toolbarGesture", gesture)
        actual = (handler.property("lineTool"), handler.property("gestureMode"))
        assert actual == (tool, gesture), (actual, (tool, gesture))

check_toolbar(root)
for change in ("rotation", "eraser"):
    cancelled = create()
    QTest.qWait(130)
    button = cancelled.findChild(QObject, "remathAction")
    for _ in range(2):
        assert QMetaObject.invokeMethod(button, "choose")
    assert cancelled.property("penHandler").property("lineTool") == 11
    cancelled.setProperty("toolbarTool", 15)
    cancelled.setProperty("toolbarGesture", 1)
    assert QMetaObject.invokeMethod(cancelled.findChild(QObject, "remathWriter"), "confirm")
    if change == "rotation":
        cancelled.setProperty("portrait", False)
    else:
        cancelled.setProperty("toolbarTool", 31)
        cancelled.setProperty("toolbarGesture", 7)
    QTest.qWait(180)
    assert cancelled.property("writes") == 0
    check_toolbar(cancelled)
print("Toolbar bindings preserved after writing and cancellation")

from PySide6.QtCore import QRectF
for rect,target in [
    (QRectF(210.963,115.92,178.63,111.4),(211,272)),
    (QRectF(350,1600,220,80),(614,1595)),
    (QRectF(1200,1650,100,110),None)
]:
    doc=create()
    QTest.qWait(130)
    job=doc.findChild(QObject,"remathAction")
    doc.setProperty("viewSelectionRect",rect)
    doc.setProperty("armed",False)
    for _ in range(2):
        assert QMetaObject.invokeMethod(job,"choose")
    writer=doc.findChild(QObject,"remathWriter")
    assert writer and not writer.property("authorized")
    if target:
        assert (writer.property("answerX"),writer.property("answerY"))==target
        assert writer.findChild(QObject,"reMathAnswerOutline").property("visible")
        QMetaObject.invokeMethod(writer,"startNext")
        assert writer.property("recordPrompt") and not writer.property("recording")
        QMetaObject.invokeMethod(writer,"startNext")
        assert writer.property("recording") and not writer.property("authorized")
    else:
        assert writer.property("failure")
    doc.setProperty("toolbarTool",15)
    doc.setProperty("toolbarGesture",1)
    QMetaObject.invokeMethod(writer,"confirm")
    QTest.qWait(320)
    assert doc.property("writes")==0
    windows[-1].close()
doc=create()
QTest.qWait(130)
button=doc.findChild(QObject,"remathAction")
doc.setProperty("armed",False)
def choose():
    for _ in range(2):
        assert QMetaObject.invokeMethod(button,"choose")
    return doc.findChild(QObject,"remathWriter")
panel=choose()
def update(action):
    assert QMetaObject.invokeMethod(panel,"updateAction",Q_ARG("QVariant",action))
    QTest.qWait(100)
    return panel.property("updateState")
panel.setProperty("updateState","menu")
QTest.qWait(50)
assert update("check")=="available" and panel.property("updateVersion")=="4.1.2"
assert update("apply")=="installed"
assert update("restart")=="confirmRestart"
assert update("restore")=="confirmRestore"
assert doc.property("writes")==0
QMetaObject.invokeMethod(panel,"finish",Q_ARG("QVariant","close"))
QTest.qWait(100)
practice=choose()
from PySide6.QtCore import QPoint, Qt
def tap(x,y):
    QTest.qWait(40)
    QTest.mouseClick(windows[-1],Qt.LeftButton,Qt.NoModifier,QPoint(x,y))
    QTest.qWait(40)
tap(480,1872-244-105+200)
assert practice.property("calibrating") and not practice.property("waiting")
QMetaObject.invokeMethod(practice,"practice")
assert not practice.property("collecting")
doc.setProperty("toolbarTool",15)
doc.setProperty("toolbarGesture",1)
for n in range(4):
    tap(400,270)
    assert practice.property("collecting")
    QTest.qWait(50)
    guides = {item.objectName():item for group in practice.childItems() for item in group.childItems()
              if item.objectName() in ("guideAbove", "guideBelow")}
    top = 480 + 320*n
    assert guides["guideAbove"].y() + guides["guideAbove"].height() < top
    assert guides["guideBelow"].y() > top + 150
    assert all(g.x()==114 and g.width()==14*84 for g in guides.values())
    if n==0: windows[-1].grabWindow().save("build/calibration.png")
    tap(400,270)
    assert practice.property("rowsSaved")==n+1 and not practice.property("collecting")
assert doc.property("writes")==0
tap(950,270)
QTest.qWait(100)
doc.setProperty("toolbarTool",11)
doc.setProperty("toolbarGesture",6)
mode=choose()
for _ in range(2):
    assert QMetaObject.invokeMethod(mode,"startMode")
assert mode.objectName()=="remathSession"
doc.setProperty("armed",True)
for n in (1,2):
    doc.setProperty("toolbarTool",11)
    doc.setProperty("toolbarGesture",6)
    job=choose()
    assert job and mode.property("paused")
    doc.setProperty("toolbarTool",15)
    doc.setProperty("toolbarGesture",1)
    QMetaObject.invokeMethod(job,"confirm")
    assert mode.property("paused")
    QTest.qWait(700)
    assert doc.property("writes")==n and not mode.property("paused")
doc.setProperty("toolbarTool",11)
doc.setProperty("toolbarGesture",6)
review=choose()
assert review.property("waiting") and review.property("countMismatch")
assert review.property("editing") and review.property("answer")=="5"
QMetaObject.invokeMethod(review,"selectChar",Q_ARG("QVariant",2))
assert review.property("learnable")
QMetaObject.invokeMethod(review,"profileAction",Q_ARG("QVariant",False))
assert review.property("learnMessage")=="Saved 3"
for _ in range(2):
    QMetaObject.invokeMethod(review,"profileAction",Q_ARG("QVariant",True))
assert review.property("learnMessage")=="Cleared"
QMetaObject.invokeMethod(review,"keyPress",Q_ARG("QVariant","Done"))
assert not review.property("editing")
QMetaObject.invokeMethod(mode,"stopMode")
QTest.qWait(100)
assert not doc.findChild(QObject,"remathSession") and not doc.findChild(QObject,"remathWriter")
windows[-1].close()
for token in ("grabToImage","Canvas {","getImageData","drawImage"):
    assert token not in (out/"test.qmd").read_text()
print("Hardware bounds, edge placement, unarmed mode and capture exclusion passed")
# Use Qt Quick stand-ins for the device-only Ark sidebar and page enum.
from PySide6.QtCore import Q_ARG
settings = (out/"applied/qml/device/view/settings/Settings.qml").read_text()
assert "reMathSidebar" in settings
settings = settings.replace("import net.asivery.CommandExecutor 1.0","")
settings = settings.replace("ArkControls.SidebarItem","TestSidebar").replace("ArkTokens.Sidebar.primary","0")
settings = settings.replace("SettingsModel.SettingsPage.General","0")
(out/"TestSidebar.qml").write_text("""import QtQuick
Item {
    property int type
    property string text
    property string iconSource
    property bool highlighted
    signal triggered()
}
""")
sc = QQmlComponent(engine)
sc.setData(settings.encode(),QUrl.fromLocalFile(str((out/"Settings.qml").resolve())))
assert sc.isReady(), sc.errorString()
for task in ("calibrate","mode","record"):
    win = QQuickWindow()
    windows.append(win)
    win.resize(1404,1872)
    page = sc.create()
    page.setParentItem(win.contentItem())
    win.show()
    prefs = page.findChild(QObject,"reMathSettings")
    sidebar = page.findChild(QObject,"reMathSidebar")
    assert not prefs.property("visible")
    QMetaObject.invokeMethod(sidebar,"triggered")
    assert prefs.property("visible") and sidebar.property("highlighted")
    def request(action):
        QMetaObject.invokeMethod(prefs,"request",Q_ARG("QVariant",action))
        QTest.qWait(30)
    request("forget")
    assert prefs.property("prompt") == "forget"
    request("cancel")
    request("check")
    assert prefs.property("prompt") == "apply", prefs.property("message")
    request("cancel")
    request("mode")
    request("cancel")
    assert not win.contentItem().findChild(QObject,"reMathNextDocument")
    request(task)
    page.setParentItem(None)
    page.deleteLater()
    QTest.qWait(50)
    document = component.create()
    document.setParentItem(win.contentItem())
    QTest.qWait(620)
    job = document.findChild(QObject,"remathWriter")
    assert job and job.property({"calibrate":"calibrating","mode":"modePrompt","record":"recordPrompt"}[task])
    assert not job.property("recording") and not job.property("modeId") and not job.property("authorized")
    assert not job.findChild(QObject,"reMathAnswerOutline").property("visible")
    assert not document.property("writes") and not document.property("clears")
    win.close()
print("Native Settings routing, confirmation and no-lasso notebook entry passed")

# A quick-settings tap only controls the notebook in the same window.
qc = QQmlComponent(engine)
qc.loadUrl(QUrl.fromLocalFile(str(next((out/"applied").rglob("QuickSettingsWindow.qml")).resolve())))
assert qc.isReady(), qc.errorString()
doc = create()
window = windows[-1]
quick = qc.create()
quick.setParentItem(window.contentItem())
toggle = quick.findChild(QObject,"reMathWatchToggle")
def watchTap():
    QMetaObject.invokeMethod(toggle,"toggle")
    QTest.qWait(50)
quick.setProperty("visible",True)
assert not toggle.property("notice"), toggle.property("notice")
watchTap()
assert toggle.property("watching") and not quick.property("visible")
assert doc.findChild(QObject,"remathSession") and not doc.property("writes")
quick.setProperty("visible",True)
assert toggle.property("watching")
watchTap()
assert not toggle.property("watching") and not doc.findChild(QObject,"remathSession")
doc.setProperty("portrait",False)
watchTap()
assert toggle.property("notice") and not doc.findChild(QObject,"remathSession")
doc.setProperty("portrait",True)
doc.setProperty("visible",False)
watchTap()
assert not doc.findChild(QObject,"remathSession")
doc.setProperty("visible",True)
quick.setProperty("visible",False)
quick.setProperty("visible",True)
watchTap()
assert toggle.property("watching")
doc.setProperty("visible",False)
QTest.qWait(80)
assert not toggle.property("watching")
window.close()
print("Quick Settings Watch Mode start, stop, portrait and hide checks passed")
