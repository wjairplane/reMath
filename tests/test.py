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
    "CommandExecutor": """QtObject {
        function executeCommand(cmd, args) { return JSON.stringify({stdout:"ready"}) }
    }
""",
    "AsyncCommandExecutor": """Item {
        property string command
        property var arguments
        property bool running: false
        signal stdErrAvailable(string errors)
        property int exitCode: -1
        function startCommand(ms) {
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
        assert job.property("captured"), job.property("failure")
        assert job.property("sample").count("1") > 50
        screen=windows[0].grabWindow()
        assert screen.save("build/selection-preview.png")
        assert any(screen.pixelColor(x,y).lightness()<100 for x in range(390,620,2) for y in range(115,200,2)), "missing ink preview"
        assert screen.pixelColor(341,570).lightness()<100, "missing output outline"
        assert root.property("writes") == 0
        assert QMetaObject.invokeMethod(job, "confirm")
        QTest.qWait(600)
        assert root.property("sent") == "place,350,544", root.property("sent")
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

for case in ("side", "blocked", "changed", "occupied", "empty", "edge"):
    doc = create()
    QTest.qWait(130)
    doc.setProperty("blocked",case in ("side","blocked"))
    doc.setProperty("sideBlocked",case=="blocked")
    if case=="empty":
        doc.setProperty("markX",700)
    if case=="edge":
        from PySide6.QtCore import QRectF
        doc.setProperty("viewSelectionRect",QRectF(1200,1650,100,110))
    button = doc.findChild(QObject,"remathAction")
    for _ in range(2):
        assert QMetaObject.invokeMethod(button,"choose")
    job = doc.findChild(QObject,"remathWriter")
    doc.setProperty("toolbarTool",15)
    doc.setProperty("toolbarGesture",1)
    QMetaObject.invokeMethod(doc.property("sceneController"),"clearSelectedItems")
    QTest.qWait(600)
    if case in ("side","changed","occupied"):
        assert job.property("captured")
        if case=="changed":
            doc.setProperty("markX",420)
        if case=="occupied":
            doc.setProperty("blocked",True)
        QMetaObject.invokeMethod(job,"confirm")
        QTest.qWait(600)
    if case=="side":
        assert doc.property("sent")=="place,614,415",doc.property("sent")
    else:
        assert job.property("failure"),case
        assert doc.property("writes")==0,case
    windows[-1].close()
print("Placement, occupied bounds and changed-crop checks passed")
