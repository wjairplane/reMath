#!/bin/bash
set -eu
cd "$(dirname "$0")/../windows"
go test deploy.go dependencies.go bridge_android.go deploy_test.go hostkey_test.go
tmp=$(mktemp -d)
trap 'rm -f "$tmp/setup"; rmdir "$tmp"' EXIT
go build -o "$tmp/setup" deploy.go dependencies.go bridge_android.go
if "$tmp/setup" Install 203.0.113.2; then exit 1; fi
if "$tmp/setup" unexpected 192.168.1.2; then exit 1; fi
if "$tmp/setup" Install 192.168.1.2 </dev/null; then exit 1; fi
