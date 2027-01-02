"""Run the installer against a disposable filesystem without device access."""
from pathlib import Path
from tempfile import TemporaryDirectory
import subprocess

with TemporaryDirectory() as tmp:
    base = Path(tmp)
    script = Path("scripts/control").read_text()
    for path in ["/home/root", "/etc/os-release", "/sys/devices/soc0/machine"]:
        script = script.replace(path, tmp+"/"+path.rsplit("/",1)[1])
    control = base/"control"
    control.write_text(script.replace("$(uname -m)", "armv7l"))
    control.chmod(0o700)
    xovi = base/"root/xovi"
    qrr = xovi/"exthome/qt-resource-rebuilder"
    qrr.mkdir(parents=True)
    (xovi/"extensions.d").mkdir()
    for mod in ["qt-command-executor", "qt-resource-rebuilder"]:
        (xovi/"extensions.d"/(mod+".so")).touch()
    for directory in (base,qrr):
        (directory/"hashtab").write_bytes(b"fixture")
    (base/"machine").write_text("reMarkable 2.0")
    (base/"pen").write_text("#!/bin/sh\nexit 0\n")
    (base/"pen").chmod(0o700)
    (base/"remath.qmd").write_text('VERSION "3.29.1.2"\n')
    def run(*args, ok=True):
        result = subprocess.run([control,*args],cwd=base,capture_output=True)
        assert (result.returncode == 0) == ok, (args,result.stderr)
        return result.stdout
    version = base/"os-release"
    version.write_text('IMG_VERSION="3.28.1.2"')
    run("install",ok=False)
    version.write_text('IMG_VERSION="3.29.1.2"')
    run("install")
    run("install",ok=False)
    run("check",ok=False)
    run("arm","disposable")
    assert run("check") == b"ready\n"
    run("stop")
    run("check",ok=False)
    run("arm","disposable")
    run("mode","123")
    run("resume","123",ok=False)
    (base/"root/remath/armed").unlink()
    run("resume","124",ok=False)
    run("resume","123")
    run("end","124",ok=False)
    run("check")
    run("stop")
    run("resume","123",ok=False)
    run("mode","456")
    run("end","456")
    run("check",ok=False)
    assert b"recording" in run("mode","888","calibration")
    run("check",ok=False)
    run("row","887","0",ok=False)
    run("row","888","0")
    run("end","888")
    rows=base/"root/remath/digits.v1.rows"
    rows.touch()
    profile=base/"root/remath/digits.v1"
    profile.touch()
    assert run("forget")==b"cleared\n" and not profile.exists() and not rows.exists()
    profile.touch()
    version.write_text('IMG_VERSION="3.29.1.3"')
    run("check",ok=False)
    run("uninstall")
    assert not (qrr/"remath.qmd").exists() and not (base/"root/remath").exists()
    assert (qrr/"hashtab").read_bytes() == b"fixture"
    print("Installer passed")
