# reMath Setup for Windows x64

This portable, unsigned utility installs the experimental reMath 42 trial on a reMarkable 2 with firmware 3.29.x. It needs no Windows administrator privileges, Python or WSL to run. Extract the ZIP and open reMath-Setup.exe. Only run builds from sources you trust.

1. Back up your tablet, let sync finish and close notebooks. Use USB or trusted local Wi-Fi. The USB IP is usually 10.11.99.1. Find your tablet SSH password in Settings under Help, About or Copyrights and licenses. Your account password will not work.
2. Enter the IP and SSH password. Click Check device. Verify the SSH host fingerprint against a trusted SSH client or an existing trusted record before approving. The app remembers the key per IP only until you close it. A changed key during this session blocks connection. The app does not save your password, send it to a third party or use a command-line password.
3. Click Install. The app builds a patch in memory from the current device hashtab. If XOVI has a compatible inactive qt-command-executor, you can enable it with the installation. This permits installed QML mods to run commands as root. Only accept if you trust them.
4. Click Restart UI when ready. This restarts xochitl and can interrupt unsaved work. Wait for the tablet home screen.
5. Optional hardware trial only. Open a disposable portrait notebook at default zoom with a clear center. Write near the top and lasso the sample. If Math appears, move the pen away, click Arm test and within 30 seconds tap Math then Write 42 with a finger. Do not move, rotate or touch the tablet while it writes. Check that you can erase and move individual strokes. No math recognition is included yet.
6. To remove, finish writing, close notebooks, click Uninstall then Restart UI. This also disables the executor if enabled by this installer and still identical to the inactive copy. An executor already active before installation stays active. Other mods installed later may rely on it.

## Requirements and recovery

XOVI with an active ARM32 qt-resource-rebuilder, a current hashtab, and an active or bundled qt-command-executor supporting AsyncCommandExecutor are required. This tool does not install XOVI, replace incompatible modules or rebuild the hashtab. AppLoad alone is insufficient. For an absent or stale table, follow XOVI's rebuild_hashtable instructions. If SSH fails, check network access, the root SSH password and the tablet's awake state.

Keep a working SSH recovery path. If the UI fails to start, use Uninstall, then Restart UI. For manual recovery see the project README. A successful install does not verify the real selection menu or handwriting behavior. The Windows window and physical device flow require hardware testing.

## Building from source

On Linux or WSL with Go 1.25.7, Python 3 and Zig 0.13.0, run ./build.sh from the repository root for the ARM binary, then ./windows/build.sh. The second script runs local deployment tests and builds the executable and ZIP in build/. Source files and tablet scripts should use LF endings.
