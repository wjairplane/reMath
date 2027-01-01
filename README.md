# reMath

An experimental XOVI modification for the **stock reMarkable 2 notebook**. Milestone 2 reads the lasso bounds, shows a crop of the rendered handwriting and places three test strokes spelling **42** below the selection or to its right. Recognition and calculation come later.

**Device status.** The user confirmed the Math button and fixed-position Writer v4 trial on their tablet. The new selection and placement flow has passed desktop Qt and ARM emulation tests only. Start in a disposable portrait notebook, with a plain white page, normal zoom and no scrolling. It requires a full 1404 × 1872 view. The visible rectangle may include nearby marks, PDF content and other layers. Ordered stroke data and precise page identity are still unverified.

**Upgrading from Writer v4.** Close notebooks, finish syncing, then use Install in the new Windows app to update the helper, control script and menu together. Click Restart UI if XOVI is active, or Start XOVI after a reboot. Do not mix old and new package files. To revert, uninstall reMath first, then install the previous package built from commit 3fc562c.

## Windows setup

For a graphical installer with USB or Wi-Fi connection, password entry, device checks, installation, restart, test arming and removal, see [Windows setup](windows/README.md). On a stock rM2, choose **Check device → Install dependencies → Install → Start XOVI**. Setup downloads the pinned ARM32 XOVI release, builds the firmware table and asks before enabling the executor. AppLoad is optional. After a reboot, click Start XOVI again. The manual instructions below assume XOVI is already installed.

## Desktop first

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
# Optional, with QEMU user-mode installed
QEMU_ARM=qemu-arm python -B tests/test.py
```

Inspect the synthetic Qt screen in `build/selection-preview.png` and `build/42.svg` reconstructed from the event stream. The runtime package is `build/reMath-armv7.tar.gz`. Extract it into a fresh directory on the computer before following the instructions below. The build targets static ARMv7 hard float, Cortex-A7. No tablet SDK or Python on the tablet is needed.

## Test installation

Keep a working SSH recovery session. Back up the tablet, finish syncing, and close all important documents. Requires an existing working XOVI install under /home/root/xovi with matching ARM32 **qt-resource-rebuilder** and **qt-command-executor** supporting AsyncCommandExecutor. AppLoad alone does not establish this. Only use trusted QML mods with this executor, which can launch commands as the UI user. This project does not install those dependencies, edit startup services or restart the UI automatically.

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

3. Use a new disposable portrait notebook, normal zoom, no scrolling, unlocked layer, blank space below and to the right. Write a short sample at the top and lasso it. Verify **Math** appears beside the native actions. If it does not, stop and check logs. Move the stylus away. From SSH authorize one attempt

```sh
/home/root/remath/control arm disposable
```

4. Within 30 seconds **use a finger** to tap **Math** then **Preview** within five seconds. Select Ballpoint from the tablet toolbar. Check the crop and the outlined destination. Tap **Write 42 in outlined area** only if both look correct. Tap × to cancel or wait 20 seconds. Keep hands and pen away until finished. Do not navigate, rotate, switch tools or touch the page during the write. The permit is consumed even if the final digitizer check fails. If the tool looks wrong, manually select a pen again.
5. Record firmware build and results. Confirm original ink intact, lasso/move/resize, erasing individual strokes, copy/paste, undo/redo (possibly per stroke), layer visibility, reopen after saving, PDF export and normal sync on a second client. A visible 42 alone does not establish persistence.

## Recovery and removal

From SSH, after pen activity has stopped

```sh
/home/root/remath/control uninstall
systemctl restart xochitl
```

If xochitl fails to launch, remove only /home/root/xovi/exthome/qt-resource-rebuilder/remath.qmd over SSH and restart xochitl. Run uninstall to remove remaining installed files. This leaves user ink, XOVI and its dependencies unchanged.

- **No button** — inspect `journalctl -u xochitl -n 200` for QMLDiff, CommandExecutor and reMath errors. The patch assumes SelectionContextualMenu.qml has an object with id root. If the actual top-level type is known, pass that type as the final argument to prepare.py instead of relying on this selector. Do not guess or reuse another firmware’s patch.
- **No preview or wrong crop** — cancel. Check Writer logs for selection, view, crop and refusal messages. A blank capture can mean the document renderer omits ink. Do not proceed with an inaccurate preview.
- **No strokes** — inspect the same log. Exit 3 indicates a missing/expired permit, 4 a busy or incompatible digitizer, 5 interrupted or failed output. Check `/home/root/remath/pen --probe` with stylus away. Do not redirect writes to other input devices.
- **Wrong placement, joined strokes or lasso gestures** — stop testing. Save the exact OS build, tool state and observations. Uninstall before firmware updates.

## Roadmap

1. Preserve the user-tested manual pen workflow and verify persistence, layer behavior, export and sync.
2. Validate the crop and placement on hardware. Investigate ordered stroke access, exact page identity and calibration across zoom, scroll and rotation.
3. Add offline arithmetic recognition, correction and exact/numeric evaluation including roots and equations.
4. Render mathematical layouts and optional personalized pressure-aware glyphs.
5. Extend symbolic operations, variable dependencies and editable plots.
6. Measure device resource usage, harden recovery and publish a tested compatibility matrix.

See [architecture and evidence](ARCHITECTURE.md). MIT licensed. The static binary includes musl and Zig runtime components, with notices included.
