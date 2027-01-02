# Build and test reMath

Linux or WSL2 with a C compiler, GNU tar and Python 3.11/3.12. Use a virtual environment.

```sh
python3 -m venv .venv
. .venv/bin/activate
pip install ziglang==0.13.0 PySide6-Essentials==6.8.3
ZIG="$(python -c 'import ziglang; print(ziglang.__path__[0])')/zig" ./build.sh
python tests/control.py
# With Rust and Cargo installed
cargo install --git https://github.com/asivery/qmldiff --rev fceacdd79e5cda2333a8a408bbde49901786aea5 --locked qmldiff
python -B tests/test.py
python -B tests/recognition.py
# Optional, with QEMU user-mode installed
QEMU_ARM=qemu-arm python -B tests/test.py
QEMU_ARM=qemu-arm python -B tests/recognition.py
```

Inspect the synthetic Qt screen in `build/selection-preview.png` and `build/42.svg` reconstructed from the event stream. The runtime package is `build/reMath-armv7.tar.gz`. Extract it into a fresh directory on the computer before following the instructions below. The build targets static ARMv7 hard float, Cortex-A7. No tablet SDK or Python on the tablet is needed.

## Manual installation over SSH

The manual archive omits the tablet updater. Use the Windows or Android build for on-device updates.

Keep a working SSH recovery session. Back up the tablet, finish syncing, and close all important documents. Requires an existing working XOVI install under /home/root/xovi with matching ARM32 **qt-resource-rebuilder** and **qt-command-executor** supporting AsyncCommandExecutor. AppLoad alone does not establish this. Only use trusted QML mods with this executor, which can launch commands as the UI user. This manual procedure does not install those dependencies, edit startup services or restart the UI automatically.

1. Use the current firmware’s hashtab. If absent or stale follow [XOVI’s rebuild instructions](https://github.com/asivery/rm-xovi-extensions/tree/master/qt-resource-rebuilder). From the extracted package on the computer run

```sh
device=root@10.11.99.1
scp "$device:/home/root/xovi/exthome/qt-resource-rebuilder/hashtab" .
python3 scripts/prepare.py hashtab remath.qmd
ssh "$device" 'mkdir -m 700 /home/root/remath-stage'
scp pen control hashtab remath.qmd "$device:/home/root/remath-stage/"
ssh "$device" 'cd /home/root/remath-stage && chmod 700 control pen && ./control install'
```

2. After successful installation remove the temporary copies and restart the closed notebook UI from SSH

```sh
cd /home/root/remath-stage && rm pen control hashtab remath.qmd
cd /home/root && rmdir remath-stage
systemctl restart xochitl
```

3. Follow the first calculation in the [README](../README.md). You can start the same explicit 60-second session via SSH with `/home/root/remath/control arm disposable` and cancel with `/home/root/remath/control stop`. Record firmware build, transcription, answer, placement and tool behavior. Test copy/paste, undo/redo, layer visibility, reopening, PDF export and normal sync on a disposable page.

## Recovery and removal

From SSH, after pen activity has stopped

```sh
/home/root/remath/control uninstall
systemctl restart xochitl
```

If xochitl fails to launch, remove only /home/root/xovi/exthome/qt-resource-rebuilder/remath.qmd over SSH and restart xochitl. Run uninstall to remove remaining installed files. Uninstall removes saved samples. It leaves notebook ink and XOVI in place and may disable an executor enabled by Setup if the module is unchanged.

- **No button** — inspect `journalctl -u xochitl -n 200` for QMLDiff, CommandExecutor and reMath errors. The patch assumes SelectionContextualMenu.qml has an object with id root. If the actual top-level type is known, pass that type as the final argument to prepare.py instead of relying on this selector. Do not guess or reuse another firmware’s patch.
- **Wrong outline** — cancel. Check Writer logs for selection, view, placement and refusal messages.
- **No strokes** — inspect the same log. Exit 3 indicates a missing/expired permit, 4 a busy or incompatible digitizer, 5 interrupted or failed output. Check `/home/root/remath/pen --probe` with stylus away. Do not redirect writes to other input devices.
- **Wrong placement, joined strokes or lasso gestures** — stop testing. Save the exact OS build, tool state and observations. Uninstall before firmware updates.

## Publishing reMath

For each tablet update, publish a matching GitHub prerelease tagged from the same commit. Include on-device update instructions and a verified Windows online installer link. Keep Android APKs private and exclude them from all release assets and archives. Verify the live feed, tag, prerelease status and downloads after publishing.
