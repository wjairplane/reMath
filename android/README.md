# reMath Setup for Android

For ARM64 phones on Android 8 or newer and a reMarkable 2 running 3.29.x with XOVI, the command executor and a matching firmware table. This companion installs the bundled 4.2.3 update. It cannot bootstrap missing dependencies.

Connect both devices to the same trusted Wi-Fi. Open Help → Copyrights and licenses on the tablet to find the Wi-Fi IPv4 address and SSH password. Enter them in Setup and tap Check device. Verify the SHA256 fingerprint against your trusted record before accepting. Host trust lasts only for the current activity. The app pipes credentials to its packaged SSH process and does not save them to disk.

Back up, sync, close notebooks and stop Math mode. Keep Setup open while installing. Use Restart UI if XOVI is running, or Start XOVI otherwise. Future compatible updates are available from the tablet menu.

## Build

Run the root build.sh first. Use Go 1.25.7, JDK 21, zip, Android SDK platform 35 and Build Tools 35.0.0. Set TOOLS to the absolute build-tools directory, JAR to the absolute android.jar path, STORE to your own single-key signing keystore outside the repo and STOREPASS to its password. Run android/build.sh. The APK is written to build/. Keep your signing key private. Builds signed with a different key require uninstalling the old phone app first.

The native executable uses the same SSH and deployment code as Windows. Run windows/build.sh for the simulated install tests and android/test.sh for the mobile bridge checks.
