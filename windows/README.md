# reMath Setup for Windows x64
## Settings preview (source build)

This build adds **Settings → reMath** on the reMarkable 2. The published Online Setup v1 lacks this patch. Use **Install latest** once with this build, even if the version already matches. This replaces the updater and clears the previous rollback backup. Close notebooks and finish syncing first. Restart the UI after installation.

Choose **Calibrate handwriting**, **Math Mode** or **Record one expression**, tap **Done** and open a portrait scratch notebook within two minutes. Confirm in the notebook to start recording. You still lasso the written expression to calculate it. Updates, rollback, app restart and erasing learned samples are available directly in Settings. The original lasso controls remain available.

The Settings patch was checked against 3.29.1.0 firmware resources and simulated in Qt. Hardware testing is pending. If the sidebar fails, use **Stock UI** in Setup and uninstall the preview.


**Online Setup** downloads the current experimental version from the same GitHub feed as the tablet updater. Click **Check latest** without connecting your tablet to see the available version. **Install latest** downloads a fresh copy, verifies its SHA-256 digest and ARM format, and shows the version for confirmation. The PC needs internet access. The tablet can stay offline. The feed can be newer than the last GitHub Release.

This installer trusts the reMath repository on GitHub over HTTPS. The checksum detects corruption but does not independently verify the publisher. Device checks, stopping recording, restarting and uninstalling do not require the feed.

The [older 4.2.3 installer](https://github.com/wjairplane/reMath/releases/tag/v4.2.3) includes a fixed copy of reMath and uses **Install** instead of **Install latest**.

This portable, unsigned utility installs the experimental reMath arithmetic trial on a reMarkable 2 with firmware 3.29.x. It needs no Windows administrator privileges, Python or WSL to run. Extract the ZIP and open reMath-Setup.exe. Only run builds from sources you trust.

1. Back up your tablet, let sync finish and close notebooks. Use USB or trusted local Wi-Fi. The USB IP is usually 10.11.99.1. Find your tablet SSH password in Settings under Help, About or Copyrights and licenses. Your account password will not work.
2. Enter the IP and SSH password. Click Check device. Verify the SSH host fingerprint against a trusted SSH client or an existing trusted record before approving. The app remembers the key per IP only until you close it. A changed key during this session blocks connection. The app does not save your password, send it to a third party or use a command-line password.
3. On a stock tablet click **Install dependencies**. The PC needs internet access to fetch [XOVI ARM32 v19](https://github.com/asivery/rm-xovi-extensions/releases/tag/v19-23052026) directly from GitHub. Setup verifies the pinned SHA-256 before transfer. The tablet itself can remain offline. No AppLoad is required. An existing XOVI folder is never replaced.
   If XOVI and AppLoad already exist but qt-command-executor is absent, **Install dependencies** offers to extract only that module into the inactive-extensions folder. It preserves AppLoad and the resource rebuilder. A valid firmware table is reused. Check device should then report “executor inactive”. This means the module is ready for activation during Install.
4. The official table builder stops xochitl temporarily. Leave USB connected, unlock the tablet if prompted and allow up to four minutes. If it fails, check the display and use Check device before retrying. Setup attempts to restart xochitl on failure.
5. Click **Install latest** to prepare reMath from the device table. Approve enabling the bundled qt-command-executor only if you trust all your QML mods. It lets them run commands as root.
6. Click **Start XOVI**. Wait for the tablet home screen. The app checks that xochitl loaded XOVI. After a reboot, use Start XOVI again. Restart UI alone cannot activate XOVI from stock. Stock UI or a reboot disables XOVI without deleting files.
7. Open a disposable portrait notebook at normal zoom. With your stylus away, click **Record math** and confirm. For up to 60 seconds reMath reads all pen contacts on the tablet in memory. Do not enter private information. Stop cancels the pending recording and write permission. Closing the Windows app does not cancel the tablet timer.
8. Write a fresh, spaced-out 2 + 3. Keep the page still. Lasso the expression and tap Math → Calculate with a finger. Check the transcription and result. Tap Edit to fix any mistakes, then Done. Choose Ballpoint manually and tap Write 5 only if the outline is empty. Keep the stylus away. The panel expires after 45 seconds. The original 60-second write permit still applies. To start another session without Windows, lasso a sample when no permit is active and use Math → Calculate → Record next expression.
9. To remove, finish writing, close notebooks, click Uninstall then Restart UI. This also disables the executor if enabled by this installer and still identical to the inactive copy. An executor already active before installation stays active. Other mods installed later may rely on it.

## Updating the writer

If reMath is installed, close notebooks, click Install latest and approve the in-place menu, control script and pen helper update. Use Restart UI if XOVI is active. Start recording before each new expression. Old ink is unavailable. The recognizer is experimental and only supports spaced single-line digits, decimal points and simple arithmetic. Division accepts / or ÷. Results are rounded to four decimals and must fit eight characters. Writer logs shows recent reMath journal messages, including helper errors and cancellations. Exit -2 means the process ended abnormally. Exit 0 alone does not confirm that ink was saved.

## Requirements and recovery

Uninstall removes reMath and leaves the shared XOVI installation available. No persistent boot service is added. The installer can rebuild a stale table but does not replace an incomplete or incompatible XOVI installation. If the tablet UI fails, try Stock UI or reboot. If setup reports an existing hashtab.remath-backup after a disconnection, preserve it for recovery. If SSH fails, check network access, the root SSH password and the tablet's awake state.

Keep a working SSH recovery path. If the UI fails to start, use Uninstall, then Restart UI. For manual recovery see docs/development.md in the repository. A successful install does not verify the real selection menu or handwriting behavior. The Windows window and physical device flow require hardware testing.

## Building from source

On Linux or WSL with Go 1.25.7 and Python 3, run ./windows/build.sh from the repository root. No prior ARM app build is needed. The script runs local deployment tests and builds the executable and ZIP in build/. Source files and tablet scripts should use LF endings.

To test stock provisioning with the official archive, set XOVI_TEST_ARCHIVE to its local path before running the Windows build script. The test substitutes a simulated tablet UI and firmware table.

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
