package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"testing"

	channel "github.com/wjairplane/reMath/windows/release"
)

func TestUpdate(t *testing.T) {
	h, q := t.TempDir(), t.TempDir()
	d := device{h, q}
	write := func(path string, b []byte) {
		t.Helper()
		if err := os.WriteFile(path, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	read := func(path string) []byte {
		t.Helper()
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	var table bytes.Buffer
	for k, v := range map[uint64]string{17607111715072197239: "3.29.1.2", 33: "/qml/SelectionContextualMenu.qml", 55: "/qml/DocumentView.qml", 56: "/qml/device/view/settings/Settings.qml", 57: "/qt/qml/xofm/modules/settings/qml/QuickSettingsWindow.qml"} {
		binary.Write(&table, binary.BigEndian, k)
		binary.Write(&table, binary.BigEndian, uint32(len(v)))
		table.WriteString(v)
	}
	write(q+"/hashtab", table.Bytes())
	write(h+"/.installed", []byte("3.29.1.2\n"))
	write(h+"/pen", []byte("old"))
	write(h+"/control", []byte("old"))
	write(q+"/remath.qmd", []byte("VERSION \"3.29.1.2\"\n"))
	raw := read("../../releases/rm2-329.json")
	release, e := channel.Decode(raw)
	if e != nil {
		t.Fatal(e)
	}
	check := func(action string, want int) {
		t.Helper()
		code, e := d.run(action, func() ([]byte, error) {
			if raw == nil {
				return nil, errors.New("offline")
			}
			return raw, nil
		})
		if code != want || (e != nil) != (want == 1) {
			t.Fatal(action, code, e)
		}
	}
	encode := func(n int) []byte {
		release.Revision = n
		p, _ := json.Marshal(release)
		b, _ := json.Marshal(channel.Envelope{Digest: fmt.Sprintf("%x", sha256.Sum256(p)), Payload: p})
		return b
	}
	raw = encode(baseline)
	check("check", 11)
	raw = nil
	check("check", 1)
	raw = encode(baseline + 1)
	check("check", 10)
	write(h+"/next.json", raw[:200])
	check("apply", 1)
	if string(read(h+"/pen")) != "old" {
		t.Fatal("modified live files")
	}
	check("check", 10)
	check("apply", 12)
	if !bytes.Contains(read(q+"/remath.qmd"), []byte("AFFECT [[33]]")) || !bytes.Equal(read(h+"/pen"), release.Pen) {
		t.Fatal("bad deployment")
	}
	for _, item := range []string{"reMathWatchToggle", "reMathSettings", "guideAbove", "guideBelow"} {
		if !bytes.Contains(read(q+"/remath.qmd"), []byte(item)) {
			t.Fatalf("missing %s after update", item)
		}
	}
	check("check", 11)
	write(h+"/pending", nil)
	write(h+"/pen", []byte("interrupted"))
	check("check", 1)
	check("restore", 12)
	if string(read(h+"/pen")) != "old" {
		t.Fatal("restore failed")
	}
	write(h+"/.installed", []byte("3.29.1.3"))
	check("check", 1)
}
