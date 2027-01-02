// Manual, repository-trusted reMath updates for the 3.29 ARMv7 installer.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/wjairplane/reMath/windows/patch"
)

const baseline = 40202
const feed = "https://raw.githubusercontent.com/wjairplane/reMath/main/releases/rm2-329.json"

type packageData struct {
	Revision     int
	Pen, Control []byte
	Menu, Worker string
}
type envelope struct {
	Digest  string
	Payload []byte
}
type snapshot struct {
	Revision          int
	Pen, Control, QMD []byte
}
type device struct{ home, resources string }

func download() ([]byte, error) {
	client := http.Client{Timeout: 25 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Get(feed)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, errors.New(resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 2<<20))
}

func decode(raw []byte) (packageData, error) {
	var env envelope
	var p packageData
	bad := errors.New("invalid reMath release")
	if json.Unmarshal(raw, &env) != nil || fmt.Sprintf("%x", sha256.Sum256(env.Payload)) != env.Digest || json.Unmarshal(env.Payload, &p) != nil {
		return p, bad
	}
	if p.Revision < baseline || p.Revision > 999999 || len(p.Pen) < 52 || !bytes.Equal(p.Pen[:6], []byte("\x7fELF\x01\x01")) || p.Pen[18] != 40 || p.Pen[19] != 0 || !bytes.HasPrefix(p.Control, []byte("#!/bin/sh\n")) || !strings.Contains(p.Menu, "__REMATH_WRITER__") || !strings.Contains(p.Worker, "remathWriter") {
		return p, bad
	}
	return p, nil
}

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
	p, e := decode(raw)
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
		fmt.Printf("%d.%d.%d\n", p.Revision/10000, p.Revision/100%100, p.Revision%100)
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
	code, e := d.run(os.Args[1], download)
	if e != nil {
		fmt.Fprintln(os.Stderr, "reMath update:", e)
		os.Exit(1)
	}
	os.Exit(code)
}
