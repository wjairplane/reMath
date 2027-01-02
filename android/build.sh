#!/bin/bash
set -eu
cd "$(dirname "$0")/.."
out="$PWD/build/mobile"
apk="$PWD/build/reMath-Setup-4.4.0-watch.1.apk"
tools="${TOOLS:?Android Build Tools 35 path}"
jar="${JAR:?Android 35 android.jar path}"
: "${STORE:?Private signing keystore path}" "${STOREPASS:?Keystore password}"
mkdir -p "$out/lib/arm64-v8a" "$out/classes" "$out/assets"
(
 cd windows
 mkdir -p payload
 cp ../build/pen ../scripts/control ../src/menu.qmlpart ../src/Writer.qml payload/
 GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o payload/update ./ota
 GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -R 16384" -o "$out/lib/arm64-v8a/libsetup.so" deploy.go dependencies.go bridge_android.go
 cat ../LICENSE* "$(go env GOROOT)/LICENSE" "$(go list -m -f '{{.Dir}}' golang.org/x/crypto)/LICENSE" "$(go list -m -f '{{.Dir}}' golang.org/x/sys)/LICENSE" > "$out/assets/Notices.txt"
)
java -m jdk.compiler/com.sun.tools.javac.Main -source 8 -target 8 -bootclasspath "$jar:$tools/core-lambda-stubs.jar" -d "$out/classes" android/Setup.java
"$tools/aapt2" link -I "$jar" --manifest android/AndroidManifest.xml -A "$out/assets" -o "$out/base.apk"
cd "$out"
"$tools/d8" --min-api 26 --lib "$jar" --output . classes/org/wjairplane/remath/*.class
zip -q base.apk classes.dex lib/arm64-v8a/libsetup.so
"$tools/zipalign" -f -P 16 4 base.apk aligned.apk
"$tools/apksigner" sign --ks "$STORE" --ks-pass env:STOREPASS --out "$apk" aligned.apk
"$tools/apksigner" verify --verbose "$apk"
"$tools/aapt2" dump badging "$apk" | grep -E 'package:|launchable|native-code|sdkVersion'
