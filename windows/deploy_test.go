package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"github.com/wjairplane/reMath/windows/release"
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
		raw, err := os.ReadFile("../releases/rm2-329.json")
		if err != nil {
			t.Fatal(err)
		}
		pkg, err := release.Decode(raw)
		if err != nil {
			t.Fatal(err)
		}
		pkg.Control = []byte(rewrite.Replace(string(pkg.Control)))
		run := func(cmd string, data []byte) ([]byte, error) {
			c := exec.Command("sh", "-c", rewrite.Replace(cmd))
			c.Stdin = bytes.NewReader(data)
			b, e := c.CombinedOutput()
			if e != nil {
				t.Fatalf("%s: %v", b, e)
			}
			return b, e
		}
		for step, action := range []string{"Check device", "Install latest", "Install latest", "Uninstall"} {
			if step == 2 {
				// Simulate a later feed while keeping the very same installer.
				pkg.Revision++
				pkg.Worker += "\n// future version"
			}
			_, e := performWith(action, run, func(prompt string) bool {
				if action == "Install latest" && !strings.Contains(prompt, release.Version(pkg.Revision)) {
					t.Fatal(prompt)
				}
				return true
			}, func() (release.Package, error) {
				if action != "Install latest" {
					t.Fatal("unexpected network dependency")
				}
				return pkg, nil
			})
			if e != nil {
				t.Fatal(e)
			}
			if action == "Install latest" {
				rev, e := installedRevision(run)
				if e != nil || rev != pkg.Revision {
					t.Fatal("revision", rev, e)
				}
				qmd, e := os.ReadFile(dir + "/xovi/exthome/qt-resource-rebuilder/remath.qmd")
				if e != nil || bytes.Contains(qmd, []byte("future version")) != (step == 2) {
					t.Fatal("unexpected QML")
				}
			}
			_, e = os.Stat(dir + "/" + mod)
			if (e == nil) != (active || action == "Install latest") {
				t.Fatal("executor state", action, active)
			}
		}
		if _, e := os.Stat(dir + "/remath"); !os.IsNotExist(e) {
			t.Fatal("uninstall failed")
		}
	}
}

func TestNoDeploymentOnFailure(t *testing.T) {
	for _, mode := range []string{"offline", "downgrade", "cancel", "invalid revision", "legacy"} {
		t.Run(mode, func(t *testing.T) {
			run := func(cmd string, data []byte) ([]byte, error) {
				if data != nil {
					t.Fatal("unexpected deployment")
				}
				switch {
				case cmd == inspect:
					return []byte("3.29.1.2 active installed"), nil
				case cmd == "cat "+tablePath:
					return fixture(), nil
				case strings.Contains(cmd, "cat remath/revision"):
					if mode == "legacy" {
						return []byte("VERSION \"3.29.1.2\"\nreMath 9.0.0 · Updates"), nil
					}
					if mode == "invalid revision" {
						return []byte("invalid"), nil
					}
					return []byte(strconv.Itoa(40300)), nil
				default:
					t.Fatal("unexpected command")
					return nil, nil
				}
			}
			msg, e := performWith("Install latest", run, func(string) bool {
				if mode != "cancel" {
					t.Fatal("unexpected prompt")
				}
				return false
			}, func() (release.Package, error) {
				if mode == "offline" {
					return release.Package{}, errors.New("offline")
				}
				if mode == "downgrade" {
					return release.Package{Revision: 40203}, nil
				}
				return release.Package{Revision: 40301}, nil
			})
			if mode == "cancel" {
				if e != nil || msg != "Cancelled." {
					t.Fatal(msg, e)
				}
			} else if e == nil {
				t.Fatal("missing failure")
			}
		})
	}
}
