package main

import (
	"archive/tar"
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"
	"time"

	patcher "github.com/wjairplane/reMath/windows/patch"
	"github.com/wjairplane/reMath/windows/release"
	"golang.org/x/crypto/ssh"
)

//go:embed payload/update
var update []byte

const base = "/home/root/xovi"
const tablePath = base + "/exthome/qt-resource-rebuilder/hashtab"
const device = `set -eu
[ "$(uname -m)" = armv7l ] && [ "$(cat /sys/devices/soc0/machine)" = "reMarkable 2.0" ] || { echo 'Expected reMarkable 2 (armv7l)' >&2; exit 1; }
cd /home/root
mod=xovi/extensions.d/qt-command-executor.so
inactive=xovi/inactive-extensions/qt-command-executor.so
`
const inspect = device + `
test -s xovi/extensions.d/qt-resource-rebuilder.so || { echo 'Click Install dependencies first' >&2; exit 1; }
test -s xovi/exthome/qt-resource-rebuilder/hashtab || { echo 'Run XOVI rebuild_hashtable first' >&2; exit 1; }
sed -n 's/^IMG_VERSION=//p' /etc/os-release | tr -d '"'
if [ -s "$mod" ]; then echo active; elif [ -s "$inactive" ]; then echo inactive; mod="$inactive"; else echo 'Missing qt-command-executor. Click Install dependencies to repair' >&2; exit 1; fi
LC_ALL=C grep -q AsyncCommandExecutor "$mod" || { echo 'XOVI needs AsyncCommandExecutor support' >&2; exit 1; }
if [ -f remath/.installed ]; then echo installed; else echo absent; fi
`
const install = device + `
umask 077
stage=$(mktemp -d /home/root/remath-setup.XXXXXX)
added=no
cleanup() {
 if [ "$added" = yes ] && cmp -s "$mod" "$inactive"; then rm -f "$mod"; fi
 rm -f "$stage/revision" "$stage/update" "$stage/pen" "$stage/control" "$stage/remath.qmd" "$stage/hashtab"
 rmdir "$stage"
}
trap cleanup EXIT
tar -xf - -C "$stage"
chmod 700 "$stage/update" "$stage/control" "$stage/pen"
if [ ! -e "$mod" ]; then
 test "$allow" = yes && test ! -L "$mod" || exit 1
 cp "$inactive" "$mod"
 added=yes
fi
(cd "$stage" && ./control install)
mv "$stage/revision" remath/revision
if [ "$added" = yes ]; then touch remath/.enabled-executor; fi
added=no
`
const remove = device + `
test -f remath/.installed || { echo 'No reMath installation found' >&2; exit 1; }
./remath/control uninstall
`

func patch(data []byte, version string) (string, error) {
	return patcher.Build(data, version, "", "")
}

func bundle(table []byte, qmd string, pkg release.Package) ([]byte, error) {
	var buf bytes.Buffer
	w := tar.NewWriter(&buf)
	for name, data := range map[string][]byte{"update": update, "control": pkg.Control, "pen": pkg.Pen, "revision": []byte(strconv.Itoa(pkg.Revision)), "remath.qmd": []byte(qmd), "hashtab": table} {
		if err := w.WriteHeader(&tar.Header{Name: name, Mode: 0600, Size: int64(len(data))}); err != nil {
			return nil, err
		}
		if _, err := w.Write(data); err != nil {
			return nil, err
		}
	}
	err := w.Close()
	return buf.Bytes(), err
}

type limited struct{ buf bytes.Buffer }

func (b *limited) Write(p []byte) (int, error) {
	if b.buf.Len()+len(p) > 32<<20 {
		return 0, errors.New("Unexpectedly large device response")
	}
	return b.buf.Write(p)
}

type runner func(string, []byte) ([]byte, error)
type prompt func(string) bool

func connect(ip, password string, trust prompt) (*ssh.Client, error) {
	return connectAddress(net.JoinHostPort(ip, "22"), password, trust)
}

func connectAddress(addr, password string, trust prompt) (*ssh.Client, error) {
	conn, err := net.DialTimeout("tcp", addr, 8*time.Second)
	if err != nil {
		return nil, err
	}
	conn.SetDeadline(time.Now().Add(8 * time.Minute))
	cfg := &ssh.ClientConfig{User: "root", Auth: []ssh.AuthMethod{ssh.Password(password)}, HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
		if !trust(ssh.FingerprintSHA256(key)) {
			return errors.New("Device key not trusted")
		}
		return nil
	}}
	c, ch, r, err := ssh.NewClientConn(conn, addr, cfg)
	if err != nil {
		conn.Close()
		return nil, err
	}
	return ssh.NewClient(c, ch, r), nil
}
func remote(c *ssh.Client) runner {
	return func(cmd string, input []byte) ([]byte, error) {
		s, e := c.NewSession()
		if e != nil {
			return nil, e
		}
		defer s.Close()
		var out, stderr limited
		s.Stdin = bytes.NewReader(input)
		s.Stdout = &out
		s.Stderr = &stderr
		if e = s.Run(cmd); e != nil {
			return nil, fmt.Errorf("%w  %s", e, strings.TrimSpace(stderr.buf.String()))
		}
		return out.buf.Bytes(), nil
	}
}

func perform(action string, run runner, ask prompt) (string, error) {
	return performWith(action, run, ask, release.Latest)
}

// Earlier desktop installs recorded the OS in .installed, but only wrote
// revision after a tablet update. Read the version label for those installs.
func installedRevision(run runner) (int, error) {
	b, err := run(device+`if [ -f remath/revision ]; then cat remath/revision; else cat xovi/exthome/qt-resource-rebuilder/remath.qmd; fi`, nil)
	if err != nil {
		return 0, err
	}
	value := strings.TrimSpace(string(b))
	if strings.HasPrefix(value, "VERSION ") {
		parts := regexp.MustCompile(`reMath ([0-9]{1,2})[.]([0-9]{1,2})[.]([0-9]{1,2}) · Updates`).FindStringSubmatch(value)
		if parts == nil {
			return 0, nil
		}
		n := 0
		for _, p := range parts[1:] {
			v, _ := strconv.Atoi(p)
			n = n*100 + v
		}
		return n, nil
	}
	n, e := strconv.Atoi(value)
	if e != nil || n <= 0 || n > 999999 {
		return 0, errors.New("Invalid installed revision. No changes made.")
	}
	return n, nil
}

func performWith(action string, run runner, ask prompt, load func() (release.Package, error)) (string, error) {
	switch action {
	case "Install dependencies", "Check device":
		return dependencies(action, run, ask, download)
	case "Start XOVI", "Stock UI":
		script := "./xovi/stock"
		if action == "Start XOVI" {
			if _, err := run(device+`test -x ./xovi/start && test -s xovi/exthome/qt-resource-rebuilder/hashtab && grep -Eq '^IMG_VERSION="?3[.]29[.]' /etc/os-release`, nil); err != nil {
				return "", errors.New("Install dependencies first")
			}
			script = "./xovi/start"
		}
		if !ask(action + " will restart xochitl. Close notebooks and finish syncing first. Continue?") {
			return "Cancelled.", nil
		}
		_, err := run(device+script+" && sleep 3 && systemctl is-active --quiet xochitl", nil)
		if err != nil {
			return "", err
		}
		if action == "Start XOVI" {
			if _, err = run(device+`pid=$(systemctl show xochitl -p MainPID --value)
grep -q '/home/root/xovi/xovi.so' "/proc/$pid/maps"`, nil); err != nil {
				return "", errors.New("Could not verify XOVI in xochitl. Check the display. Use Stock UI or reboot if needed.")
			}
		}
		if action == "Stock UI" {
			if _, err = run(device+`pid=$(systemctl show xochitl -p MainPID --value)
test "$pid" -gt 0 || exit 1
if grep -q '/xovi[.]so' "/proc/$pid/maps"; then exit 1; else test "$?" = 1; fi`, nil); err != nil {
				return "", errors.New("Could not confirm stock UI. Keep Record math off and check for a separate XOVI starter.")
			}
			return "Stock UI verified. XOVI is absent from the running xochitl process.", nil
		}
		return action + " requested. Check the tablet display.", nil
	case "Restart UI":
		if !ask("Close notebooks and finish syncing first. Restart xochitl now?") {
			return "Cancelled.", nil
		}
		_, err := run(device+"systemctl restart xochitl", nil)
		return "Restart requested. Check the tablet display.", err
	case "Uninstall":
		if !ask("Remove reMath and disable the unchanged executor if reMath enabled it? Other mods may depend on it.") {
			return "Cancelled.", nil
		}
		_, err := run(remove, nil)
		return "Removed. Use Restart UI after closing notebooks.", err
	case "Record math":
		if !ask("Use a disposable portrait page. Record all pen contacts on this tablet in memory until Calculate or 60 seconds, and authorize one confirmed answer? Do not enter private content during recording.") {
			return "Cancelled.", nil
		}
		_, err := run(device+"./remath/control arm disposable", nil)
		return "Recording for up to 60 seconds. Write one expression now. Lasso with the pen, tap Math then Calculate, check the reading and choose Ballpoint.", err
	case "Stop":
		_, err := run(device+"./remath/control stop", nil)
		return "Recording stopped and write permission cleared.", err
	case "Writer logs":
		output, e := run(device+`journalctl -u xochitl -n 600 --no-pager | grep -i 'remath' | tail -10`, nil)
		if e != nil {
			return "", e
		}
		if len(output) == 0 {
			return "No recent reMath entries.", nil
		}
		return strings.ReplaceAll(string(output), "\n", "\r\n"), nil
	case "Install", "Install latest":
	default:
		return "", errors.New("Unknown action")
	}
	info, e := run(inspect, nil)
	if e != nil {
		return "", e
	}
	fields := strings.Fields(string(info))
	if len(fields) != 3 {
		return "", errors.New("Unexpected device report")
	}
	table, e := run("cat "+tablePath, nil)
	if e != nil {
		return "", e
	}
	if _, e = patch(table, fields[0]); e != nil {
		return "", e
	}
	current := 0
	if fields[2] != "absent" {
		current, e = installedRevision(run)
		if e != nil {
			return "", e
		}
	}
	pkg, e := load()
	if e != nil {
		return "", fmt.Errorf("Cannot retrieve a valid reMath package. Check the PC internet connection and retry. No changes made. %w", e)
	}
	version := release.Version(pkg.Revision)
	if current > pkg.Revision {
		return "", fmt.Errorf("Installed reMath %s is newer than %s. Refusing downgrade.", release.Version(current), version)
	}
	qmd, e := patcher.Build(table, fields[0], pkg.Menu, pkg.Worker)
	if e != nil {
		return "", e
	}
	summary := fmt.Sprintf("reMarkable 2   |   OS %s\r\nXOVI executor %s   |   reMath %s", fields[0], fields[1], fields[2])
	if fields[2] != "absent" {
		if current > 0 {
			summary += " " + release.Version(current)
		}
		verb := "Update to"
		if current == pkg.Revision {
			verb = "Reinstall"
		}
		if !ask(summary + "\n" + verb + " experimental reMath " + version + "? This resets the tablet update backup. Close notebooks and finish syncing first.") {
			return "Cancelled.", nil
		}
		payload, err := bundle(table, qmd, pkg)
		if err != nil {
			return "", err
		}
		_, e = run(device+`
umask 077
dir=xovi/exthome/qt-resource-rebuilder
test -f "$dir/remath.qmd" && test -x remath/control && test -x remath/pen || exit 1
stage=$(mktemp -d /home/root/remath-update.XXXXXX)
trap 'rm -f "$stage/revision" "$stage/update" "$stage/pen" "$stage/control" "$stage/remath.qmd" "$stage/hashtab"; rmdir "$stage"' EXIT
tar -xf - -C "$stage"
cmp -s "$dir/hashtab" "$stage/hashtab" || exit 1
grep -Fxq "VERSION \"$(cat remath/.installed)\"" "$stage/remath.qmd" || exit 1
chmod 700 "$stage/update" "$stage/pen" "$stage/control"
./remath/pen --stop >/dev/null 2>&1 || true
rm -f remath/armed remath/ink.sock remath/session
rm -f remath/next.json remath/backup.json remath/pending
mv -f "$stage/update" remath/update
mv -f "$stage/pen" remath/pen
mv -f "$stage/control" remath/control
mv -f "$stage/remath.qmd" "$dir/remath.qmd"
mv -f "$stage/revision" remath/revision
`, payload)
		return "Installed reMath " + version + ". Click Restart UI if XOVI is running, otherwise Start XOVI.", e
	}
	allow := "no"
	msg := "Install experimental reMath " + version + "? Close notebooks and finish syncing first."
	if fields[1] == "inactive" {
		allow = "yes"
		msg += "\n\nThis will enable XOVI's bundled command executor. It lets QML mods run shell commands as root. Proceed only if you trust all installed mods."
	}
	if !ask(msg) {
		return "Cancelled.", nil
	}
	payload, e := bundle(table, qmd, pkg)
	if e != nil {
		return "", e
	}
	_, e = run("allow="+allow+"\n"+install, payload)
	return "Installed reMath " + version + ". Close notebooks, then click Start XOVI.\r\nUse a disposable page for the first test.", e
}
