# reMath Setup for Windows x64

This portable, unsigned utility installs the experimental reMath 42 trial on a reMarkable 2 with firmware 3.29.x. It needs no Windows administrator privileges, Python or WSL to run. Extract the ZIP and open reMath-Setup.exe. Only run builds from sources you trust.

1. Back up your tablet, let sync finish and close notebooks. Use USB or trusted local Wi-Fi. The USB IP is usually 10.11.99.1. Find your tablet SSH password in Settings under Help, About or Copyrights and licenses. Your account password will not work.
2. Enter the IP and SSH password. Click Check device. Verify the SSH host fingerprint against a trusted SSH client or an existing trusted record before approving. The app remembers the key per IP only until you close it. A changed key during this session blocks connection. The app does not save your password, send it to a third party or use a command-line password.
3. On a stock tablet click **Install dependencies**. The PC needs internet access to fetch [XOVI ARM32 v19](https://github.com/asivery/rm-xovi-extensions/releases/tag/v19-23052026) directly from GitHub. Setup verifies the pinned SHA-256 before transfer. The tablet itself can remain offline. No AppLoad is required. An existing XOVI folder is never replaced.
   If XOVI and AppLoad already exist but qt-command-executor is absent, **Install dependencies** offers to extract only that module into the inactive-extensions folder. It preserves AppLoad and the resource rebuilder. A valid firmware table is reused. Check device should then report “executor inactive”. This means the module is ready for activation during Install.
4. The official table builder stops xochitl temporarily. Leave USB connected, unlock the tablet if prompted and allow up to four minutes. If it fails, check the display and use Check device before retrying. Setup attempts to restart xochitl on failure.
5. Click **Install** to prepare reMath from the device table. Approve enabling the bundled qt-command-executor only if you trust all your QML mods. It lets them run commands as root.
6. Click **Start XOVI**. Wait for the tablet home screen. The app checks that xochitl loaded XOVI. After a reboot, use Start XOVI again. Restart UI alone cannot activate XOVI from stock. Stock UI or a reboot disables XOVI without deleting files.
7. Optional hardware trial only. Open a disposable portrait notebook at default zoom with space below and to the right. Write near the top and lasso the sample. If Math appears, move the pen away, click Arm test and within 30 seconds tap Math then Preview with a finger. Select Ballpoint in the native toolbar. Verify the handwriting crop and the outlined space, then tap Write 42 in outlined area within 20 seconds. Cancel with × if either looks wrong. Do not move, rotate or touch the tablet while it writes. Check that you can erase and move individual strokes. No math recognition is included yet.
8. To remove, finish writing, close notebooks, click Uninstall then Restart UI. This also disables the executor if enabled by this installer and still identical to the inactive copy. An executor already active before installation stays active. Other mods installed later may rely on it.

## Updating the writer

If reMath is installed, close notebooks, click Install and approve the in-place menu, control script and pen helper update. Use Restart UI if XOVI is active. Re-arm for each attempt. Writer logs shows recent reMath journal messages, including helper errors and cancellations. Exit -2 means the process ended abnormally. Exit 0 alone does not confirm that ink was saved.

## Requirements and recovery

Uninstall removes reMath and leaves the shared XOVI installation available. No persistent boot service is added. The installer can rebuild a stale table but does not replace an incomplete or incompatible XOVI installation. If the tablet UI fails, try Stock UI or reboot. If setup reports an existing hashtab.remath-backup after a disconnection, preserve it for recovery. If SSH fails, check network access, the root SSH password and the tablet's awake state.

Keep a working SSH recovery path. If the UI fails to start, use Uninstall, then Restart UI. For manual recovery see the project README. A successful install does not verify the real selection menu or handwriting behavior. The Windows window and physical device flow require hardware testing.

## Building from source

On Linux or WSL with Go 1.25.7, Python 3 and Zig 0.13.0, run ./build.sh from the repository root for the ARM binary, then ./windows/build.sh. The second script runs local deployment tests and builds the executable and ZIP in build/. Source files and tablet scripts should use LF endings.

To test stock provisioning with the official archive, set XOVI_TEST_ARCHIVE to its local path before running the Windows build script. The test substitutes a simulated tablet UI and firmware table.
