# reMath

Offline handwriting arithmetic inside the original reMarkable 2 notebook. **4.2.3 is experimental.** Review every expression before writing.

## 4.2.3 guided calibration

Update directly from 4.2.1 or 4.2.2. Stop recording, then use **Math → Calculate → Updates → Check updates**. Install and sync before restarting the UI.

1. On a fresh portrait scratch page at normal zoom, make a starter mark near the top. Lasso it and tap **Math → Calculate → Calibrate**.
2. Select Ballpoint manually. Lift the pen away and tap **Start row** with a finger. Write one symbol per labeled box, in order, within 60 seconds. Leave space at each edge. Use either ÷ or / in the last box.
3. Lift the pen and tap **Save row** with a finger. Use a new row if any symbol was wrong. The app checks for missing ink and border crossings and trusts your labels. Avoid erasing or moving the page during capture.
4. Repeat for up to four rows on this page, then tap **Finish**. Use a new scratch page for more attempts. The latest four successful rows are kept locally. Edit → Erase samples removes all individual and row samples.

The guides are temporary. Practice ink remains on the notebook page and can sync normally. Each recording reads all pen contacts into RAM. Only explicitly saved shapes persist in the reMath profile. Calibration never writes an answer.

## 4.2.2 personal digit samples

Update through the tablet as usual. Write a fresh expression such as 2+3 in Math mode, lasso it and choose Calculate. Open Edit. Tap a misread digit and correct it on the keypad. If the result originally contained question marks, correct them first. Tap the digit you want to teach if needed, then choose **Save 3 as a local sample** for a 3. Wait for **Saved 3**. Try another expression on a blank area. Save a few natural variations of the digits that get confused.

Only save examples when the group boundaries are correct, with one symbol per cell. Some shapes, including straight strokes, use geometric rules and cannot be saved. Adding or deleting characters disables teaching for that reading. Use **Erase samples… → Confirm erase all** in Edit to remove all examples before rolling back to an older version. The current uninstaller also removes them. Saving is optional and local. Review answers before writing.

## 4.2.1 selection fix

The lasso item count no longer truncates the list of recorded pen contacts. If the reported count differs from the enclosed strokes, check the reading in Edit before tapping Done. Items counts native selection items, Strokes counts enclosed pen contacts and Groups counts proposed symbols. A two-stroke plus in `2+3` normally gives four strokes and three groups. An expression without an arithmetic operator cannot be written. Tap Clear and re-enter it, or record again in a blank area. Earlier ink or erased strokes inside the selection may still affect the result.

## 4.2.0 recognition and corrections

Already on 4.1.1? Stop recording and use **Math → Calculate → Updates → Check updates**. Choose **Install**, save and sync, then confirm **Restart UI**. Test on a disposable page first.

A question mark flags uncertain ink and opens Edit with that character selected. Tap a keypad symbol to replace it. For example, if you see `8?2`, tap ÷, check that the result is 4, then tap Done. To correct another symbol, tap Edit, tap its cell and choose a replacement. Tap a selected cell again to deselect it and append instead. Always check the transcription, even without a warning. A steep slash can look like a 1. Try a wider slash or a bar with dots above and below.

## Tablet updates

Install 4.1.1 or newer once with Windows or Android Setup, then restart the UI with XOVI active. For later releases, connect the tablet to Wi-Fi and let sync finish. Stop Math mode and wait for any recording to end. Open a disposable portrait notebook, lasso a mark with room below it and tap **Math → Calculate → Updates → Check updates**. Only the unarmed panel shows Updates. Version 4.1.1 is the first release on this channel.

Review the version and tap **Install**. Save work and finish sync before confirming **Restart UI → Restart now** from the disposable notebook. To undo the last tablet install, select **Roll back → Restore** and restart the UI. Windows reinstallation resets the backup. If the menu cannot open, recover with Windows Setup. If checks fail, verify Wi-Fi, tablet clock, trusted system certificates, available storage and the GitHub feed. Check the installer writer logs for details.

Updates are manual. Only Check updates contacts GitHub. The tablet trusts the public wjairplane/reMath main branch over HTTPS to supply code that runs as root. SHA-256 checks package integrity and does not authenticate the publisher separately. No notebook, stroke or password is uploaded. This channel covers the reMath menu, writer, control script and pen helper. Firmware, XOVI, dependencies and the updater binary stay unchanged.

## 4.1 experimental Math mode

After installing and restarting the UI, use a disposable portrait page at normal zoom. Skip Windows Record math. Lasso a starter mark and use a finger to tap **Math → Calculate → Math mode… → Start up to 5 min** with the pen away. Only new writing is captured. Wait for **Math recording**.

Select Ballpoint, print 2+3, lasso it and tap **Math → Calculate**. Review or edit, select Ballpoint manually and confirm Write only over clear space. Wait for **Math recording** to return before writing 8/2 elsewhere. Tap the recording indicator to stop. Cancel or timeout ends the session. The Windows one-expression workflow remains available.

Each round allows 60 seconds including review and stores up to 64 pen contacts locally in RAM, including unrelated writing. Avoid sensitive content. Keep the same view throughout. The reader exits on recognition and a fresh reader starts only after successful output. If the indicator disappears, start again. Windows Stop revokes recording but the indicator may remain until the next check or timeout. Ink already sent cannot be recalled. The first tablet tester confirmed repeated writing and normal eraser behavior on 4.1.1.

## Try 2 + 3

1. Install the updated Windows package and restart the UI. Open a disposable portrait notebook at normal zoom. Keep the page still and leave space under the expression.
2. Move the stylus away, click **Record math** in the Windows app and confirm. Start writing only after the app reports recording. The tablet reads all pen contacts locally for up to 60 seconds, stopping on a valid recognition request. Do not enter private content. **Stop** cancels recording and revokes permission for a pending write. It cannot retract ink already sent.
3. Print `2 + 3` in one horizontal line, separating characters. Lasso just the expression. Using a finger, tap **Math → Calculate**. Keep the stylus away from the tablet.
4. Check the transcription and result. Use **Edit** to correct or re-enter the expression, then tap **Done**. Select Ballpoint manually. Only confirm **Write 5** if the outlined box is empty. Tap × to cancel. Finish before the 60-second permit expires. The panel itself expires after 45 seconds.
5. Check ink placement and both erasers. Save and reopen the disposable notebook before testing other actions.

**Tablet-only recording.** Without a current permit, lasso a sample and tap Math → Calculate → Record next expression. Read and confirm the recording prompt with the stylus away. Manually select a pen and write a new expression, then follow steps 3–5. The initial sample is not recorded. No network or PC is needed for the math itself.

### Current limits

- Only fresh strokes from the recording session can be recognized. The lasso supplies bounds and a count, not the notebook's stored stroke identities. Moving, zooming, erasing or switching pages during capture can yield incorrect matches. Use one expression per recording.
- Supports printed digits, decimal points, +, −, × (two crossed diagonals) and / (a slash). The recognizer also accepts parentheses and the three-stroke ÷ sign. The recognizer uses small geometric templates. It can confidently confuse symbols. Always review the reading. A missing reading opens the keypad.
- The calculator supports unary minus, operator precedence and decimal arithmetic with floating-point results rounded to four decimal places. Maximum 24 input characters and eight output characters. Invalid input, division by zero and unsupported ranges disable writing.
- Full 1404 × 1872 portrait view only. This release never captures the screen. It cannot check for other ink in the target box or reliably prove page identity.

**Updating an existing installation.** Close notebooks, sync, choose Install and approve the update. Click Restart UI with XOVI active or Start XOVI after a reboot. To revert, uninstall reMath and install the placement-only package from commit f4d4cdf.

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
QEMU_ARM=qemu-arm python -B tests/recognition.py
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

3. Follow the trial above. You can start the same explicit 60-second session via SSH with `/home/root/remath/control arm disposable` and cancel with `/home/root/remath/control stop`. Record firmware build, transcription, answer, placement and tool behavior. Test copy/paste, undo/redo, layer visibility, reopening, PDF export and normal sync on a disposable page.

## Recovery and removal

From SSH, after pen activity has stopped

```sh
/home/root/remath/control uninstall
systemctl restart xochitl
```

If xochitl fails to launch, remove only /home/root/xovi/exthome/qt-resource-rebuilder/remath.qmd over SSH and restart xochitl. Run uninstall to remove remaining installed files. This leaves user ink, XOVI and its dependencies unchanged.

- **No button** — inspect `journalctl -u xochitl -n 200` for QMLDiff, CommandExecutor and reMath errors. The patch assumes SelectionContextualMenu.qml has an object with id root. If the actual top-level type is known, pass that type as the final argument to prepare.py instead of relying on this selector. Do not guess or reuse another firmware’s patch.
- **Wrong outline** — cancel. Check Writer logs for selection, view, placement and refusal messages.
- **No strokes** — inspect the same log. Exit 3 indicates a missing/expired permit, 4 a busy or incompatible digitizer, 5 interrupted or failed output. Check `/home/root/remath/pen --probe` with stylus away. Do not redirect writes to other input devices.
- **Wrong placement, joined strokes or lasso gestures** — stop testing. Save the exact OS build, tool state and observations. Uninstall before firmware updates.

## Roadmap

1. Preserve the user-tested manual pen workflow and verify persistence, layer behavior, export and sync.
2. Expand placement tests beyond a single portrait page. Investigate ordered stroke access, exact page identity and calibration across zoom, scroll and rotation.
3. Test recognition on real handwriting, expand the symbol set and add exact arithmetic, roots and equations.
4. Render mathematical layouts and optional personalized pressure-aware glyphs.
5. Extend symbolic operations, variable dependencies and editable plots.
6. Measure device resource usage, harden recovery and publish a tested compatibility matrix.

See [architecture and evidence](ARCHITECTURE.md). MIT licensed. The static binary includes musl and Zig runtime components, with notices included.
