"""Build the static tablet feed after building the ARM helper."""
import base64
import hashlib
import json
from pathlib import Path
import sys

revision = int(sys.argv[1])
assert 40101 <= revision <= 999999
worker = Path("src/Writer.qml").read_text()
assert f"reMath {revision//10000}.{revision//100%100}.{revision%100}" in worker

def encode(data):
    return base64.b64encode(data).decode("ascii")

payload = json.dumps(dict(Revision=revision, Pen=encode(Path("build/pen").read_bytes()),
                          Control=encode(Path("scripts/control").read_bytes()),
                          Menu=Path("src/menu.qmlpart").read_text(), Worker=worker),
                     separators=(",", ":")).encode()
Path("releases/rm2-329.json").write_text(json.dumps(
    dict(Digest=hashlib.sha256(payload).hexdigest(), Payload=encode(payload))) + "\n")
