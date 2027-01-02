# Using reMath

## Handwritten powers

Starting in 4.3.0, try `3² + 4²` on a scratch page. Write each exponent about half the height of its base, clearly above it and a little to the right. Leave a gap. The review should read `3^2+4^2` and show 25. A raised minus should sit above the top of the base. Always verify the transcription, especially negative signs and adjacent digits.

If `2³` appears as `23`, select the 3 in Edit and tap **x^y** to insert the power sign. If a normal digit was mistakenly raised, select the extra caret and tap backspace. Use **Done** above the keypad to return to review.

The calculator accepts integer exponents from −32 through 32, subject to the existing output and rounding limits. Powers associate to the right and bind before unary minus. For example, `-2^2` gives −4 and `(-2)^2` gives 4. Zero raised to zero or a negative exponent is rejected. Handwriting support covers raised digits and a leading raised minus, with no nested handwriting layout.

## Quick Settings shortcut

Run the 4.5.0 Android or Windows installer once and restart the UI. The public 4.4.0 updater alone cannot add this shortcut. Reinstallation resets the previous update backup.

Open a portrait scratch notebook at normal zoom. Lift the pen, swipe down from the upper-right corner and tap **Start Watch Mode** with a finger. This starts Math Mode immediately. Check for **Math recording · Stop** before writing. Use that button or **Stop Watch Mode** in Quick Settings to end the session. No recording starts from the file browser.

All pen input in the session can be captured, including unrelated writing. Each round lasts up to 60 seconds, with a five-minute session limit. You still lasso the expression and choose **Math → Calculate** to review it. If the shortcut is unavailable, use the existing Settings or lasso controls.

## Repeated calculations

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

## Guided calibration

1. On a fresh portrait scratch page at normal zoom, make a starter mark near the top. Lasso it and tap **Math → Calculate → Calibrate**.
2. Select Ballpoint manually. Lift the pen away and tap **Start row** with a finger. Write each symbol between its upper and lower guide marks, in order, within 60 seconds. Leave space at each edge. Use either ÷ or / in the last column.
3. Lift the pen and tap **Save row** with a finger. Use a new row if any symbol was wrong. The app checks for missing ink and border crossings and trusts your labels. Avoid erasing or moving the page during capture.
4. Repeat for up to four rows on this page, then tap **Finish**. Use a new scratch page for more attempts. The latest four successful rows are kept locally. Edit → Erase samples removes all individual and row samples.

The guides are temporary. Practice ink remains on the notebook page and can sync normally. Each recording reads all pen contacts into RAM. Only explicitly saved shapes persist in the reMath profile. Calibration never writes an answer.

## Personal digit samples

Update through the tablet as usual. Write a fresh expression such as 2+3 in Math mode, lasso it and choose Calculate. Open Edit. Tap a misread digit and correct it on the keypad. If the result originally contained question marks, correct them first. Tap the digit you want to teach if needed, then choose **Save 3 as a local sample** for a 3. Wait for **Saved 3**. Try another expression on a blank area. Save a few natural variations of the digits that get confused.

Only save examples when the group boundaries are correct, with one symbol per cell. Some shapes, including straight strokes, use geometric rules and cannot be saved. Adding or deleting characters disables teaching for that reading. Use **Erase samples… → Confirm erase all** in Edit to remove all examples before rolling back to an older version. The current uninstaller also removes them. Saving is optional and local. Review answers before writing.

## Reading the diagnostics

The lasso item count no longer truncates the list of recorded pen contacts. If the reported count differs from the enclosed strokes, check the reading in Edit before tapping Done. Items counts native selection items, Strokes counts enclosed pen contacts and Groups counts proposed symbols. A two-stroke plus in `2+3` normally gives four strokes and three groups. An expression without an arithmetic operator cannot be written. Tap Clear and re-enter it, or record again in a blank area. Earlier ink or erased strokes inside the selection may still affect the result.

## Recognition and corrections

A question mark flags uncertain ink and opens Edit with that character selected. Tap a keypad symbol to replace it. For example, if you see `8?2`, tap ÷, check that the result is 4, then tap Done. To correct another symbol, tap Edit, tap its cell and choose a replacement. Tap a selected cell again to deselect it and append instead. Always check the transcription, even without a warning. A steep slash can look like a 1. Try a wider slash or a bar with dots above and below.

## Tablet updates

Install 4.1.1 or newer once with Windows or Android Setup, then restart the UI with XOVI active. For later releases, connect the tablet to Wi-Fi and let sync finish. Stop Math mode and wait for any recording to end. Open a disposable portrait notebook, lasso a mark with room below it and tap **Math → Calculate → Updates → Check updates**. Only the unarmed panel shows Updates. Version 4.1.1 is the first release on this channel.

Review the version and tap **Install**. Save work and finish sync before confirming **Restart UI → Restart now** from the disposable notebook. To undo the last tablet install, select **Roll back → Restore** and restart the UI. Windows reinstallation resets the backup. If the menu cannot open, recover with Windows Setup. If checks fail, verify Wi-Fi, tablet clock, trusted system certificates, available storage and the GitHub feed. Check the installer writer logs for details.

Updates are manual. Only Check updates contacts GitHub. The tablet trusts the public wjairplane/reMath main branch over HTTPS to supply code that runs as root. SHA-256 checks package integrity and does not authenticate the publisher separately. No notebook, stroke or password is uploaded. This channel covers the reMath menu, writer, control script and pen helper. Firmware, XOVI, dependencies and the updater binary stay unchanged.
