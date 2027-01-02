#!/bin/sh
set -eu
cd "$(dirname "$0")"
mkdir -p payload ../build
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o payload/update ./ota
go run github.com/akavel/rsrc@v0.10.2 -arch amd64 -manifest app.manifest -o app_windows_amd64.syso
go test ./...
embedded=$(GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go list -f '{{.EmbedFiles}}' .)
[ "$embedded" = "[payload/update]" ] || { echo "Unexpected Windows payload: $embedded" >&2; exit 1; }
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H windowsgui" -o ../build/reMath-Setup.exe .
{
    cat ../LICENSE ../LICENSE.musl ../LICENSE.zig "$(go env GOROOT)/LICENSE"
    go list -m -f '{{if not .Main}}{{.Dir}}{{end}}' all | while read -r path; do
        if [ -f "$path/LICENSE" ]; then
            printf '\n%s\n' "$(basename "$path")"
            cat "$path/LICENSE"
        fi
    done
} > ../build/Notices.txt
cp README.md ../build/Windows-Setup.txt
python3 - <<'PY'
from zipfile import ZipFile, ZIP_DEFLATED
with ZipFile('../build/reMath-Windows-x64.zip', 'w', ZIP_DEFLATED) as z:
    for name in ('reMath-Setup.exe', 'Notices.txt', 'Windows-Setup.txt'):
        z.write('../build/'+name, name)
PY
