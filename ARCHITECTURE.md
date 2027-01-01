# Milestone 1 engineering notes

## Boundary of the experiment

QMLDiff injects a Component property and a one-shot initialization timer. The created item's visual parent is the menu's parent. The button is transient and never represents answer ink. A second tap verifies the view, lasso tool and a short-lived local authorization. The command executor runs a short synchronous preflight, then an asynchronous process for pen events. No listener, periodic screen capture, file watcher or notebook file writes are involved.

The helper checks for the expected key capabilities, axis ranges and absence of physical pen contact. Each stroke has proximity, hover, pressure, contact, movement and release frames. Portrait coordinates use the nominal rotated sensor mapping. Signals request a lift and prevent starting further strokes. The helper runs for one request only. The one-shot marker lives in a private directory and is consumed by unlink before opening the device for writing.

Writer v3 requests native deselection and temporarily overrides lineTool and gestureMode with Qt Binding objects. Disabling the overrides restores the original bindings or values, so toolbar changes can propagate again. These undocumented numbers, the QML context, the tool bindings and the selection lifetime all require real-device testing. The desktop regression test reproduces the v2 stuck lasso with a bound toolbar. It checks later tool changes after completion and cancellation using synthetic tool IDs. View visibility, rotation, controller changes and destruction attempt cancellation. Page changes within one controller, unexpected process death and concurrent physical input can still cause partial or misplaced ink. A successful exit reports only acceptance by the kernel. There is no guarantee of xochitl consumption or atomic undo. Hardware proof must precede use outside a disposable page.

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
