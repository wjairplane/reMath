#!/bin/sh
set -eu
mkdir -p build
export ZIG_GLOBAL_CACHE_DIR="${ZIG_GLOBAL_CACHE_DIR:-$PWD/build/cache}"
zig=${ZIG:-zig}
test "$("$zig" version)" = 0.13.0
"$zig" cc -target arm-linux-musleabihf -mcpu=cortex_a7 -static -Os -s -Wall -Werror src/pen.c -o build/pen
cp scripts/control build/control
tar --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner -czf build/reMath-armv7.tar.gz \
    README.md ARCHITECTURE.md docs LICENSE* scripts/prepare.py src/menu.qmlpart src/Writer.qml windows/patch/*.qmlpart -C build control pen
