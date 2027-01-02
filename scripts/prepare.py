"""Generate a local patch from the device's QMLDiff table."""
from pathlib import Path
import json
import re
import struct
import sys

def entries(data):
    while data:
        key, size = struct.unpack_from(">QI", data)
        if size > len(data)-12:
            raise ValueError("truncated hashtab")
        yield key, bytes(data[12:12+size])
        data = data[12+size:]

def prepare(table, root="?#root"):
    if root != "?#root" and not re.fullmatch(r"[A-Z][A-Za-z0-9_]*", root):
        raise ValueError("Expected QML root type")
    versions = [v.decode() for k,v in entries(memoryview(table)) if k == 17607111715072197239]
    if len(versions) != 1 or not re.fullmatch(r"3[.]29[.]\d+([.]\d+)*", versions[0]):
        raise ValueError("Need a versioned 3.29.x XOVI hashtab")
    paths = [(k,v) for k,v in entries(memoryview(table))
             if v.startswith(b"/") and v.endswith(b"/SelectionContextualMenu.qml")]
    if len(paths) != 1:
        raise ValueError(f"Expected one selection menu resource, found {len(paths)}")
    key, path = paths[0]
    print("Target", path.decode())
    body = (Path(__file__).resolve().parents[1]/"src/menu.qmlpart").read_text()
    worker = (Path(__file__).resolve().parents[1]/"src/Writer.qml").read_text()
    body = body.replace("__REMATH_WRITER__", json.dumps(worker))
    docs = [k for k,v in entries(memoryview(table)) if v.startswith(b"/") and v.endswith(b"/DocumentView.qml")]
    extra = ""
    if len(docs) == 1:
        settings = [k for k,v in entries(memoryview(table)) if v == b"/qml/device/view/settings/Settings.qml"]
        label = re.search(r"reMath [0-9]+[.][0-9]+[.][0-9]+", worker)
        arrival = panel = ""
        parts = Path(__file__).resolve().parents[1]/"windows/patch"
        if len(settings) == 1 and label:
            arrival = (parts/"next.qmlpart").read_text()
            panel = (parts/"settings.qmlpart").read_text().replace("__SETTINGS_KEY__", str(settings[0])).replace("__REMATH_VERSION__", label.group())
        quick = [k for k,v in entries(memoryview(table)) if v == b"/qt/qml/xofm/modules/settings/qml/QuickSettingsWindow.qml"]
        if len(quick) == 1 and label:
            arrival += (parts/"watch.qmlpart").read_text()
            panel += (parts/"quick.qmlpart").read_text().replace("__QUICK_KEY__",str(quick[0]))
        extra = f"""AFFECT [[{docs[0]}]]
    TRAVERSE ?#root
        LOCATE AFTER ALL
        INSERT {{
{arrival}
            function reMathCreateWriter(document) {{
                return Qt.createQmlObject({json.dumps(worker)}, document, "reMathWriter.qml")
            }}
        }}
    END TRAVERSE
END AFFECT
""" + panel
    return f"""VERSION "{versions[0]}"
AFFECT [[{key}]]
    IMPORT net.asivery.CommandExecutor 1.0
    TRAVERSE {root}
        LOCATE AFTER ALL
        INSERT {{
{body}
        }}
    END TRAVERSE
END AFFECT
""" + extra

if __name__ == "__main__":
    Path(sys.argv[2]).write_text(prepare(Path(sys.argv[1]).read_bytes(), *sys.argv[3:]))
