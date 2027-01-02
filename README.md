# reMath

**Offline handwritten arithmetic in the stock reMarkable 2 notebook.** Start a recording, write an expression and lasso it. reMath lets you check what it read, then writes the answer as editable pen strokes. Your original expression stays on the page.

![Lasso 6 × 7, review the reading, then write 42 below it](docs/workflow.svg)

*Workflow illustration. The strokes for 42 come from the pen simulator.*

**Experimental · reMarkable 2 only · Firmware 3.29.x · Portrait at normal zoom**

**[Download Windows Online Setup (x64 ZIP)](https://github.com/wjairplane/reMath/releases/download/v4.5.0/reMath-Online-Setup-x64.zip)** · [Android APK](https://github.com/wjairplane/reMath/releases/download/v4.5.0/reMath-Setup-4.5.0.apk) · [Release notes](https://github.com/wjairplane/reMath/releases/tag/v4.5.0) · [SHA-256 checksums](https://github.com/wjairplane/reMath/releases/download/v4.5.0/SHA256SUMS.txt)

**4.5.0 prerelease** adds **Quick Settings → Start Watch Mode**. Use the new Windows installer or [Android companion](android/README.md) once to add the shortcut. Older tablet updaters can show 4.5.0 without adding it. Sync first. Reinstallation resets the rollback backup. [Watch Mode guide](docs/usage.md#quick-settings-shortcut)

Online Setup downloads the latest experimental reMath build from the tablet update feed. Keep the installer for future compatible updates. Your PC needs internet access, but your tablet can stay offline.

This unofficial [XOVI](https://github.com/asivery/xovi) mod runs inside the notebook app, xochitl. It recognizes newly recorded strokes only. It cannot calculate from old notebook ink or printed PDF text.

## Before you install

- **Back up your tablet and keep SSH recovery available.** The XOVI command executor lets QML mods run commands as root. Install only mods you trust. Start on a disposable page.
- **Check every reading.** A handwritten `2 + 3` has been read as `2 + 8`. You can correct individual symbols before writing. The outline shows placement but cannot detect existing ink.
- **Keep private writing out of recording sessions.** The reader temporarily captures all pen contacts, including those outside the lasso. Calculation stays on the tablet. Saved handwriting samples persist locally. Notebook ink can still sync normally.

## Get started

Choose **Check latest** to see the available version before connecting your tablet. **Install latest** verifies the download and asks you to confirm the version.

On Windows, extract the ZIP and run **reMath-Setup.exe**. This portable prerelease is unsigned. Verify the checksum and read the [setup guide](windows/README.md) before connecting.

| Starting point | Instructions |
| --- | --- |
| Stock reMarkable 2 | In Windows Setup, choose **Check device → Install dependencies → Install latest → Start XOVI** over USB or Wi-Fi. |
| XOVI and command executor already configured | [Use the Android companion](android/README.md) for Wi-Fi setup or use the [manual SSH instructions](docs/development.md#manual-installation-over-ssh). |
| reMath 4.1.1 or later with the updater | Stop recording and lasso a mark. Choose **Math → Calculate → Updates → Check updates**. [Update and rollback guide](docs/usage.md#tablet-updates) |

## Your first calculation

1. On a portrait scratch page, lasso a starter mark. Tap **Math → Calculate → Record next expression** and confirm with the pen away.
2. Select Ballpoint and write a fresh `6 × 7` with a little space between symbols. Lasso it and tap **Math → Calculate** with a finger.
3. Check the transcription. Use **Edit** if needed. Switch back to Ballpoint, check the outlined area is empty and tap **Write 42**. Keep the page still and lift the pen away.

For several calculations, choose **Math mode** at step 1. Each round has a 60-second limit including review. [Calibration](docs/usage.md#guided-calibration) lets you save a whole row of digits and operators at once.

## What works today

| Area | Current scope |
| --- | --- |
| Arithmetic | Single-line addition, subtraction, multiplication, division, negative numbers, decimals and parentheses. Results round to four decimal places. |
| Notebook integration | Repeated calculations, editable output, both erasers and undo/redo have been tested on an rM2. Ballpoint selection and write confirmation are manual. |
| Still experimental | Recognition accuracy, calibration on physical hardware, placement near other ink and behavior across layers, export and sync. |

The next priorities are more reliable recognition and placement. Stacked fractions, algebra and graphing are future work.

## Help improve reMath

[Report a recognition issue](https://github.com/wjairplane/reMath/issues/new?template=recognition.md) with the expression you wrote, what appeared in Edit and the **Items / Strokes / Groups** counts. Please leave out private notebook content, passwords and device identifiers.

[User guide](docs/usage.md) · [Build and test](docs/development.md) · [Recovery and removal](docs/development.md#recovery-and-removal) · [Architecture and prior work](ARCHITECTURE.md) · [MIT license](LICENSE)
