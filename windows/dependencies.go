package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const releaseURL = "https://github.com/asivery/rm-xovi-extensions/releases/download/v19-23052026/xovi-arm32.tar.gz"
const digest = "9aa00537ad41e9be0c3151992bfc25106465318cf5bb4c41cf59b3ddd4866377"

func download() ([]byte, error) {
	client := http.Client{Timeout: 60 * time.Second}
	r, err := client.Get(releaseURL)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("XOVI download failed (%s)", r.Status)
	}
	return io.ReadAll(io.LimitReader(r.Body, 32<<20))
}

const inventory = device + `
sed -n 's/^IMG_VERSION=//p' /etc/os-release | tr -d '"'
if [ ! -e xovi ] && [ ! -L xovi ]; then echo missing
elif [ ! -s xovi/xovi.so ] || [ ! -x xovi/rebuild_hashtable ] || [ ! -x xovi/start ] || [ ! -x xovi/stock ] || [ ! -s xovi/extensions.d/qt-resource-rebuilder.so ]; then echo incomplete
elif [ ! -s xovi/exthome/qt-resource-rebuilder/hashtab ]; then echo rebuild
else echo present; fi
`
const provision = device + `
umask 077
test ! -e xovi && test ! -L xovi || exit 1
stage=$(mktemp -d /home/root/remath-xovi.XXXXXX)
trap 'rm -rf "$stage"' EXIT
tar -xzf - -C "$stage"
test -x "$stage/xovi/rebuild_hashtable"
test -s "$stage/xovi/extensions.d/qt-resource-rebuilder.so"
test -s "$stage/xovi/inactive-extensions/qt-command-executor.so"
mv -Tn "$stage/xovi" xovi
test ! -d "$stage/xovi"
`

// The upstream builder stops xochitl and waits for Enter. Always restart the
// service, including on timeout, and retain a previous table until validated.
const rebuild = device + `
command -v timeout >/dev/null || { echo 'Missing timeout utility' >&2; exit 1; }
tab=xovi/exthome/qt-resource-rebuilder/hashtab
test ! -e "$tab.remath-backup" || { echo 'Existing table backup needs review' >&2; exit 1; }
if [ -s "$tab" ]; then cp "$tab" "$tab.remath-backup"; fi
recover() {
 if [ -e "$tab.remath-backup" ]; then mv -f "$tab.remath-backup" "$tab"; else rm -f "$tab"; fi
 systemctl start xochitl
}
trap recover EXIT
printf '\n' | timeout -k 10 210 ./xovi/rebuild_hashtable >/dev/null 2>&1 || { echo 'Table builder failed or timed out. Unlock the tablet and retry.' >&2; exit 1; }
test -s "$tab" || { echo 'No firmware table produced' >&2; exit 1; }
trap - EXIT
systemctl start xochitl
`
const finishTable = device + `
tab=xovi/exthome/qt-resource-rebuilder/hashtab
rm -f "$tab.remath-backup"
`
const restoreTable = device + `
tab=xovi/exthome/qt-resource-rebuilder/hashtab
if [ -e "$tab.remath-backup" ]; then mv -f "$tab.remath-backup" "$tab"; fi
`

const executorStatus = device + `
if [ -s "$mod" ] || [ -s "$inactive" ]; then echo available
elif [ -e "$mod" ] || [ -L "$mod" ] || [ -e "$inactive" ] || [ -L "$inactive" ]; then echo conflict
else echo absent; fi
`

// Stage only the verified module. A hard link publishes the complete file
// without replacing an existing executor if another installer raced us.
const stageExecutor = device + `
test ! -L xovi && test ! -L xovi/inactive-extensions
test ! -e "$mod" && test ! -L "$mod"
test ! -e "$inactive" && test ! -L "$inactive"
mkdir -p xovi/inactive-extensions
tmp=$(mktemp xovi/inactive-extensions/.remath.XXXXXX)
trap 'rm -f "$tmp"' EXIT
cat > "$tmp"
LC_ALL=C grep -q AsyncCommandExecutor "$tmp"
chmod 755 "$tmp"
ln "$tmp" "$inactive"
`

func verifiedRelease(fetch func() ([]byte, error)) ([]byte, error) {
	archive, err := fetch()
	if err != nil {
		return nil, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(archive)) != digest {
		return nil, errors.New("XOVI checksum mismatch. Nothing uploaded.")
	}
	return archive, nil
}

func repairExecutor(run runner, fetch func() ([]byte, error)) error {
	archive, err := verifiedRelease(fetch)
	if err != nil {
		return err
	}
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		h, e := tr.Next()
		if e == io.EOF {
			return errors.New("Executor missing from verified release")
		}
		if e != nil {
			return e
		}
		if h.Name != "xovi/inactive-extensions/qt-command-executor.so" || h.Typeflag != tar.TypeReg {
			continue
		}
		data, e := io.ReadAll(tr)
		if e != nil {
			return e
		}
		_, e = run(stageExecutor, data)
		return e
	}
}

func dependencies(action string, run runner, ask prompt, fetch func() ([]byte, error)) (string, error) {
	b, err := run(inventory, nil)
	if err != nil {
		return "", err
	}
	f := strings.Fields(string(b))
	if len(f) != 2 {
		return "", errors.New("Cannot read device firmware")
	}
	version, state := f[0], f[1]
	prefix := "Connected to reMarkable 2  |  OS " + version + "\r\n"
	if !regexp.MustCompile(`^3\.29(\.[0-9]+)+$`).MatchString(version) {
		return "", errors.New(prefix + "Setup supports only firmware 3.29.x. No changes made.")
	}
	if state == "incomplete" {
		return "", errors.New(prefix + "Incomplete XOVI folder. Setup will not overwrite existing files.")
	}
	if state == "present" || state == "rebuild" {
		status, e := run(executorStatus, nil)
		if e != nil {
			return "", e
		}
		switch strings.TrimSpace(string(status)) {
		case "absent":
			if action == "Check device" {
				return prefix + "XOVI found. Missing qt-command-executor. Click Install dependencies to repair.", nil
			}
			if !ask("Download the verified ARM32 XOVI v19 package and add only the missing qt-command-executor to inactive-extensions? Existing mods will stay in place. Activation requires separate approval.") {
				return "Cancelled.", nil
			}
			if e = repairExecutor(run, fetch); e != nil {
				return "", e
			}
		case "available":
		default:
			return "", errors.New("Executor path conflict. Existing files were preserved.")
		}
	}
	if state == "present" {
		data, e := run("cat "+tablePath, nil)
		if e != nil {
			return "", e
		}
		if _, e = patch(data, version); e == nil {
			if action == "Check device" {
				report, err := run(inspect, nil)
				if err != nil {
					return "", err
				}
				fields := strings.Fields(string(report))
				if len(fields) != 3 {
					return "", errors.New("Unexpected XOVI report")
				}
				return prefix + "XOVI executor " + fields[1] + "  |  reMath " + fields[2] + "\r\nMenu table matched. Hardware behavior is unverified.", nil
			}
			return prefix + "XOVI and firmware table ready. Click Install latest.", nil
		}
		state = "rebuild"
	}
	if state != "missing" && state != "rebuild" {
		return "", errors.New("Unexpected XOVI status")
	}
	msg := "Rebuild the XOVI firmware table"
	if state == "missing" {
		msg = "Download and install official ARM32 XOVI v19 and build the firmware table"
	}
	if action == "Check device" {
		if state == "missing" {
			return prefix + "XOVI is missing. Click Install dependencies.", nil
		}
		return prefix + "Firmware table needs rebuilding. Click Install dependencies.", nil
	}
	if !ask(msg + "? This temporarily stops the tablet UI. Close notebooks, sync and back up first. Keep the tablet connected and unlock it when prompted. Allow up to four minutes.") {
		return "Cancelled.", nil
	}
	if state == "missing" {
		archive, e := verifiedRelease(fetch)
		if e != nil {
			return "", e
		}
		if _, e = run(provision, archive); e != nil {
			return "", e
		}
	}
	if _, err = run(rebuild, nil); err != nil {
		return "", err
	}
	data, err := run("cat "+tablePath, nil)
	if err != nil {
		return "", err
	}
	if _, err = patch(data, version); err != nil {
		if _, e := run(restoreTable, nil); e != nil {
			return "", e
		}
		return "", errors.New("XOVI installed but this firmware table lacks a matching selection menu. reMath was not installed.")
	}
	if _, err = run(finishTable, nil); err != nil {
		return "", err
	}
	return prefix + "Dependencies prepared. Click Install latest, then Start XOVI.", nil
}
