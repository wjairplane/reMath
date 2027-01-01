package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func fixture() []byte {
	var b bytes.Buffer
	for k, v := range map[uint64]string{17607111715072197239: "3.29.1.2", 42: "/qml/SelectionContextualMenu.qml", 1234: "/qml/DocumentView.qml"} {
		binary.Write(&b, binary.BigEndian, k)
		binary.Write(&b, binary.BigEndian, uint32(len(v)))
		b.WriteString(v)
	}
	return b.Bytes()
}
func TestTable(t *testing.T) {
	data := fixture()
	for _, bad := range [][]byte{nil, data[:5], data[:len(data)-1], bytes.Repeat(data, 2)} {
		if _, e := patch(bad, "3.29.1.2"); e == nil {
			t.Fatal("accepted malformed table")
		}
	}
	if _, e := patch(data, "3.29.1.3"); e == nil {
		t.Fatal("accepted stale table")
	}
	q, e := patch(data, "3.29.1.2")
	if e != nil || !strings.Contains(q, "AFFECT [[42]]") || !strings.Contains(q, "function reMathCreateWriter") {
		t.Fatal(q, e)
	}
}
func TestDevice(t *testing.T) {
	for _, active := range []bool{true, false} {
		dir := t.TempDir()
		rewrite := strings.NewReplacer("/home/root", dir, "/sys/devices/soc0/machine", dir+"/model", "/etc/os-release", dir+"/os-release", "$(uname -m)", "armv7l")
		put := func(path string, b []byte) {
			if e := os.WriteFile(dir+"/"+path, b, 0600); e != nil {
				t.Fatal(e)
			}
		}
		for _, sub := range []string{"xovi/extensions.d", "xovi/inactive-extensions", "xovi/exthome/qt-resource-rebuilder"} {
			if e := os.MkdirAll(dir+"/"+sub, 0700); e != nil {
				t.Fatal(e)
			}
		}
		for _, name := range []string{"start", "stock", "rebuild_hashtable", "xovi.so"} {
			put("xovi/"+name, []byte("fixture"))
			os.Chmod(dir+"/xovi/"+name, 0700)
		}
		put("model", []byte("reMarkable 2.0"))
		put("os-release", []byte("IMG_VERSION=3.29.1.2\n"))
		put("xovi/exthome/qt-resource-rebuilder/hashtab", fixture())
		put("xovi/extensions.d/qt-resource-rebuilder.so", []byte("ok"))
		mod := "xovi/extensions.d/qt-command-executor.so"
		put("xovi/inactive-extensions/qt-command-executor.so", []byte("AsyncCommandExecutor"))
		if active {
			put(mod, []byte("AsyncCommandExecutor"))
		}
		original := control
		control = []byte(rewrite.Replace(string(original)))
		run := func(cmd string, data []byte) ([]byte, error) {
			c := exec.Command("sh", "-c", rewrite.Replace(cmd))
			c.Stdin = bytes.NewReader(data)
			b, e := c.CombinedOutput()
			if e != nil {
				t.Fatalf("%s: %v", b, e)
			}
			return b, e
		}
		for _, action := range []string{"Check device", "Install", "Install", "Uninstall"} {
			_, e := perform(action, run, func(string) bool { return true })
			if e != nil {
				t.Fatal(e)
			}
			_, e = os.Stat(dir + "/" + mod)
			if (e == nil) != (active || action == "Install") {
				t.Fatal("executor state", action, active)
			}
		}
		control = original
		if _, e := os.Stat(dir + "/remath"); !os.IsNotExist(e) {
			t.Fatal("uninstall failed")
		}
	}
}
