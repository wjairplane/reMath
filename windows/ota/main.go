// Manual, repository-trusted reMath updates for the 3.29 ARMv7 installer.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/wjairplane/reMath/windows/patch"
	"github.com/wjairplane/reMath/windows/release"
)

const baseline = 40500

type snapshot struct {
	Revision          int
	Pen, Control, QMD []byte
}
type device struct{ home, resources string }

// Sync each temporary file and its rename before advancing the journal.
func put(path string, b []byte) error {
	tmp := filepath.Dir(path) + "/update.tmp"
	if strings.HasSuffix(path, ".qmd") {
		tmp = path + ".tmp"
	}
	os.Remove(tmp)
	f, e := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0700)
	if e != nil {
		return e
	}
	defer os.Remove(tmp)
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	if err := f.Close(); e == nil {
		e = err
	}
	if e != nil {
		return e
	}
	if e = os.Rename(tmp, path); e != nil {
		return e
	}
	dir, e := os.Open(filepath.Dir(path))
	if e != nil {
		return e
	}
	defer dir.Close()
	return dir.Sync()
}
func (d device) revision() (int, error) {
	b, e := os.ReadFile(d.home + "/revision")
	if os.IsNotExist(e) {
		return baseline, nil
	}
	if e != nil {
		return 0, e
	}
	return strconv.Atoi(string(b))
}
func (d device) write(s snapshot) error {
	for _, v := range []struct {
		path string
		data []byte
	}{
		{d.home + "/pen", s.Pen}, {d.home + "/control", s.Control}, {d.resources + "/remath.qmd", s.QMD}, {d.home + "/revision", []byte(strconv.Itoa(s.Revision))},
	} {
		if e := put(v.path, v.data); e != nil {
			return e
		}
	}
	return os.Remove(d.home + "/pending")
}
func (d device) run(action string, get func() ([]byte, error)) (int, error) {
	h := d.home
	lock, e := os.Open(h)
	if e != nil {
		return 1, e
	}
	defer lock.Close()
	if e = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		return 1, e
	}
	fw, e := os.ReadFile(h + "/.installed")
	if e != nil {
		return 1, e
	}
	version := strings.TrimSpace(string(fw))
	table, e := os.ReadFile(d.resources + "/hashtab")
	if e != nil {
		return 1, e
	}
	if _, e = patch.Build(table, version, "", ""); e != nil {
		return 1, e
	}
	if action == "restore" {
		raw, e := os.ReadFile(h + "/backup.json")
		if e != nil {
			return 1, e
		}
		var b snapshot
		if json.Unmarshal(raw, &b) != nil || len(b.Pen) == 0 || len(b.Control) == 0 || !bytes.HasPrefix(b.QMD, []byte("VERSION \""+version+"\"\n")) {
			return 1, errors.New("invalid backup")
		}
		if e = put(h+"/pending", nil); e != nil {
			return 1, e
		}
		return 12, d.write(b)
	}
	if _, e = os.Stat(h + "/pending"); !os.IsNotExist(e) {
		return 1, errors.New("restore required")
	}
	rev, e := d.revision()
	if e != nil {
		return 1, e
	}
	var raw []byte
	switch action {
	case "check":
		raw, e = get()
	case "apply":
		raw, e = os.ReadFile(h + "/next.json")
	default:
		return 1, errors.New("unknown action")
	}
	if e != nil {
		return 1, e
	}
	p, e := release.Decode(raw)
	if e != nil {
		return 1, e
	}
	if p.Revision <= rev {
		return 11, nil
	}
	q, e := patch.Build(table, version, p.Menu, p.Worker)
	if e != nil {
		return 1, e
	}
	if action == "check" {
		if e = put(h+"/next.json", raw); e != nil {
			return 1, e
		}
		fmt.Println(release.Version(p.Revision))
		return 10, nil
	}
	old := snapshot{Revision: rev}
	if old.Pen, e = os.ReadFile(h + "/pen"); e != nil {
		return 1, e
	}
	if old.Control, e = os.ReadFile(h + "/control"); e != nil {
		return 1, e
	}
	if old.QMD, e = os.ReadFile(d.resources + "/remath.qmd"); e != nil {
		return 1, e
	}
	backup, e := json.Marshal(old)
	if e != nil {
		return 1, e
	}
	if e = put(h+"/backup.json", backup); e != nil {
		return 1, e
	}
	if e = put(h+"/pending", nil); e != nil {
		return 1, e
	}
	if e = os.Remove(h + "/armed"); e != nil && !os.IsNotExist(e) {
		return 1, e
	}
	if e = d.write(snapshot{p.Revision, p.Pen, p.Control, []byte(q)}); e != nil {
		return 1, errors.Join(e, d.write(old))
	}
	os.Remove(h + "/next.json")
	return 12, nil
}
func main() {
	if len(os.Args) != 2 {
		os.Exit(1)
	}
	d := device{"/home/root/remath", "/home/root/xovi/exthome/qt-resource-rebuilder"}
	code, e := d.run(os.Args[1], release.Download)
	if e != nil {
		fmt.Fprintln(os.Stderr, "reMath update:", e)
		os.Exit(1)
	}
	os.Exit(code)
}
