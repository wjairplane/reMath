# How reMath works

## Capturing a new expression

After explicit authorization, the helper opens the existing digitizer read-only, without grabbing it. A forked reader polls that file and a mode-restricted Unix socket for at most 60 seconds. It retains at most 64 contact trajectories with up to 384 points each in RAM. Raw trajectories stay in memory. Explicitly saved samples are stored as normalized shapes. One recognition request or Stop ends the reader. The writer refuses to launch while the socket exists. Recording ends before generated pen events. If the process exits prematurely, start a new session.

The menu snapshots the current selection bounds and item count. The reader maps sensor values back to nominal portrait coordinates, filters for recent strokes in the box with a 20-pixel tolerance, and attempts to discard the enclosing lasso. These are spatial heuristics, not an exact native stroke export. Overlapping x intervals group strokes into symbols, allowing shallow overlaps between adjacent characters. Five horizontal shear settings compensate for slant. A 21 × 21 normalized mask is compared with hand-authored vector references using symmetric nearest-point squared distance. Thin strokes, decimal dots and plus signs use aspect rules. The best score per label is compared with the next distinct label. High distances, small margins and ambiguous slashes between digits can yield a question mark. These thresholds are heuristic. The on-device keypad supports replacing individual symbols and blocks unresolved question marks.

The review panel evaluates a bounded recursive-descent grammar for unary minus, parentheses, multiplication, division, addition and subtraction. The tablet uses no external inference API, model download or dynamic evaluation of user text. The same original templates generate output through the physical input path. Confirmation sends a decimal result and destination to the helper. The native toolbar remains in control of tool selection.

## Selection and placement

At Calculate, the QML action walks up from the menu to obtain viewSelectionRect, snapshots the view-pixel bounds and logs sceneSelectionRect and item count when exposed. No menu geometry is used as a substitute. Only an unrotated portrait document with an identity mapping to the 1404 × 1872 screen is accepted. A nominal Rot270 sensor transform maps display (x,y) to ((1871−y) × 20966/1871, x × 15725/1403). The C helper enforces a conservative inner rectangle and requires explicit coordinates. The renderer scales the result into the previously tested 122 × 90 pixel footprint.

The original Milestone 2 build logged four selected items and a full portrait view before a reported xochitl restart. No successful crop was logged. This does not identify the faulting instruction. The placement-only revision removes the document grab, image decoding, Canvas and crop comparison. The device-reported selection (210.963, 115.92, 178.63, 111.4) is a regression fixture with expected answer origin (211, 272).

The outline begins 44 pixels below the selection or 44 pixels to its right if vertical space is insufficient. An unarmed session only displays the outline. An armed session still requires manual Ballpoint selection and explicit confirmation. No occupancy detection is available. The user must check the box. The available page and viewport fields are compared but cannot prove page identity.

## Boundary of the experiment

QMLDiff injects a Component property and a one-shot initialization timer. The created item's visual parent is the menu's parent. The button is transient and never represents answer ink. A second tap verifies the view, lasso tool and a short-lived local authorization. The command executor runs a short synchronous preflight, then an asynchronous process for pen events. The short-lived reader listens on a private local Unix socket. There is no network listener, screen capture, file watcher or notebook file editing.

The helper checks for the expected key capabilities, axis ranges and absence of physical pen contact. Each stroke has proximity, hover, pressure, contact, movement and release frames. Portrait coordinates use the nominal rotated sensor mapping. Signals request a lift and prevent starting further strokes. The helper runs for one request only. The one-shot marker lives in a private directory and is consumed by unlink before opening the device for writing.

Writer v3 passed the synthetic toolbar test, but both erasers still behaved as a lasso on the reported device. Writer v4 reads the tool and gesture mode without assigning or overriding either property. The user selects Ballpoint through the stock toolbar to dismiss the selection and explicitly confirms the write. The prompt expires after 45 seconds. View visibility, rotation, controller changes and destruction attempt cancellation. Page changes within one controller, unexpected process death and concurrent physical input can still cause partial or misplaced ink. A successful exit reports only acceptance by the kernel. There is no guarantee of xochitl consumption or atomic undo. Hardware proof must precede use outside a disposable page.

## Source review

Source snapshots inspected before choosing the integration. The projects below are references. No upstream extension code is vendored.

| Project and revision | Evidence and design consequence |
|---|---|
| [XOVI](https://github.com/asivery/xovi/tree/2b99649) LGPL-3.0 | example-extension shows native symbol overrides. Avoid hot hooks into the notebook process. |
| [AppLoad](https://github.com/asivery/rm-appload/tree/df974a6) GPL-3.0 | src/AppLoadCoordinator.cpp loads application frontends. The selection action belongs in the already running notebook. |
| [Inkling](https://github.com/nathanmarlor/inkling/tree/089efb2) MIT | xovi-ext/inklingfb/main.c locates SelectionContextualMenu, viewSelectionRect and penHandler. Its sibling placement avoids Container teardown problems. daemon/inkling/src/device/uinput.rs supports the physical digitizer path. The author reports hotplug uinput ignored on rM2. |
| [smart_remarkable](https://github.com/yangg1224/smart_remarkable/tree/4d93645) MIT | xovi-ext/llmbutton/main.c documents AArch64 structure returns. Its Paper Pro implementation and kernel modules do not verify rM2 behavior. |
| [libremarkable](https://github.com/canselcik/libremarkable/tree/d9125f1) MIT | src/device/rotate.rs, device/mod.rs and input/wacom.rs give Gen2 machine identity, Rot270 and axis conventions. Per-device calibration remains necessary. |
| [SESHAT](https://github.com/falvaro/seshat/tree/84c677c) GPL-3.0 | gparser.cc, grammar and feature sources show a stroke-based grammar approach. Review code, model and dataset redistribution separately before integration. |
| [XOVI extensions](https://github.com/asivery/rm-xovi-extensions/tree/cb68503) and [QMLDiff](https://github.com/asivery/qmldiff/tree/fceacdd) | qt-resource-rebuilder/src/systemversion.c reads IMG_VERSION. CommandExecutor.h returns JSON text and AsyncCommandExecutor.h exposes process signals. QMLDiff hashtab.rs defines length-prefixed big-endian records. The patch uses the actual device table and exact version. |

No reviewed source established the complete path on an rM2 running 3.29.x. In particular, a selection bounding box does not imply access to ordered ink samples. No verified stable native insertion API was found. Evdev lets xochitl perform its own input processing if it accepts these events. Direct editing of a live document would risk desynchronizing application state.

## Next experiments

First inspect the actual menu resource and class properties. Confirm tool restoration and event routing on the exact firmware. Then capture view and scene rectangles together with a stable document, page and layer identity. Compare mapped corners at several zoom levels and scroll offsets. Reject stale requests and occupied positions. Look for ordered points, timing and pressure before considering a user-triggered image fallback.

For recognition, compare a small personalized symbol classifier with a spatial parser against a quantized sequence model on licensed CROHME examples and held-out personal samples. Test stacked fractions, exponents, subscripts, radicals and integrals separately. Require correction before committing uncertain output. ARMv7 runtime availability, recognition quality, memory and latency remain unmeasured.

For computation, [TinyExpr](https://github.com/codeplea/tinyexpr/tree/d210ffc) is small C with floating-point powers and roots but lacks exact algebra. [SymEngine](https://github.com/symengine/symengine/tree/2450a97) defaults to GMP and supports alternate integer backends in CMake. Giac offers broader CAS coverage with additional dependencies and GPL considerations. SymPy is useful as a desktop reference but adds a Python runtime on device. Before choosing, cross-build representative workloads, measure cold start, peak RSS and evaluation time on ARMv7, and review transitive licenses. These are candidates only.

### Tablet delivery

Windows Setup embeds a static ARMv7 Go updater built by windows/build.sh. The manual check downloads a single bounded JSON envelope from releases/rm2-329.json on main. A device-local firmware and hashtab check precedes staging. The updater shares the Windows QMD generator. Installation validates the staged package again, saves one backup, marks the transaction pending and replaces individual files by rename. A pending marker blocks recording until Restore. If the menu is unavailable after power loss, reinstall via Windows. Avoid simultaneous Windows and tablet installations.

To publish a compatible release, bump the displayed version in src/Writer.qml, rebuild with ./build.sh, then run e.g. `python3 scripts/release.py 40102` for 4.1.2. Run the test suite including windows/build.sh and commit the generated feed with the reviewed sources. Use strictly increasing revisions. Keep the control ota interface compatible with the installed updater. Windows Setup embeds the ARM updater only. It shares the release decoder and HTTPS feed with the tablet, renders the downloaded QML using the tablet table, and writes the numeric revision after installation. Routine feed updates require no Windows rebuild. Rebuild Setup for changes to the installer, updater, feed format or compatibility checks. Android still embeds the app and requires its own build and version bump.

### Personal recognition in 4.2.2

The reader returns up to 24 normalized 21 × 21 masks through the private socket for the current review. Geometry-only decisions skip mask capture. The original trajectories remain in RAM. Explicitly saving a digit sends that single mask and label to the local helper. It stores up to four samples per digit in /home/root/remath/digits.v1 (17,640 bytes, mode 0600), replacing the file by rename. Normalized shapes are compared using the same symmetric distance as the default templates, with a cutoff of 450 and a 25% preference for close personal matches. The general classifier penalizes closed-loop labels for strokes with widely separated endpoints. These heuristics need tablet validation. Learning never changes the output font.

### Guided calibration

The document-owned writer draws temporary guides at screen x=114 with 14 cells of width 84 and height 150. Row tops start at y=480 and advance by 320. Only controls above the guides handle touches. The stock notebook handles the pen. The one-shot reader starts without a write ticket. Save requests the current row by index over the local socket. Each cell must contain one to five strokes and no stroke may straddle its boundary. Geometry checks cannot verify the intended symbol.

The helper scales each cell to an aspect-preserving 21 × 21 mask and atomically replaces digits.v1.rows with the newest four complete rows. A new process reads this file on recognition. A close match with sufficient separation from the next class takes priority. Otherwise the regular recognizer and individual samples decide. Erase samples or uninstall before rolling back to a version that cannot manage these files.
