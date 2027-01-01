package main

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestStockSafety(t *testing.T) {
	count := 0
	run := func(cmd string, data []byte) ([]byte, error) {
		count++
		if cmd != inventory || len(data) > 0 {
			t.Fatal("unexpected write")
		}
		return []byte("3.29.1.2\nmissing\n"), nil
	}
	yes := func(string) bool { return true }
	msg, e := perform("Check device", run, yes)
	if e != nil || !strings.Contains(msg, "XOVI is missing") {
		t.Fatal(msg, e)
	}
	fetch := func() ([]byte, error) { return []byte("wrong archive"), nil }
	_, e = dependencies("Install dependencies", run, yes, fetch)
	if e == nil || !strings.Contains(e.Error(), "checksum") {
		t.Fatal(e)
	}
	_, e = dependencies("Install dependencies", run, func(string) bool { return false }, fetch)
	if e != nil || count != 3 {
		t.Fatal(count, e)
	}
}

func TestStockProvision(t *testing.T) {
	path := os.Getenv("XOVI_TEST_ARCHIVE")
	if path == "" {
		t.Skip("Set XOVI_TEST_ARCHIVE to the pinned release")
	}
	archive, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	d := t.TempDir()
	put := func(name string, b []byte) {
		if e := os.WriteFile(d+"/"+name, b, 0700); e != nil {
			t.Fatal(e)
		}
	}
	put("model", []byte("reMarkable 2.0"))
	put("os-release", []byte("IMG_VERSION=3.29.1.2\n"))
	put("stub", []byte("#!/bin/sh\nread answer\ncp fixture xovi/exthome/qt-resource-rebuilder/hashtab\n"))
	original := fixture()
	put("fixture", original)
	rewrite := strings.NewReplacer("/home/root", d, "/sys/devices/soc0/machine", d+"/model", "/etc/os-release", d+"/os-release", "$(uname -m)", "armv7l", "./xovi/rebuild_hashtable", "./stub", "systemctl start xochitl", "echo started >> service")
	run := func(cmd string, data []byte) ([]byte, error) {
		c := exec.Command("sh", "-c", rewrite.Replace(cmd))
		c.Stdin = bytes.NewReader(data)
		var stderr bytes.Buffer
		c.Stderr = &stderr
		out, err := c.Output()
		if err != nil {
			t.Log(stderr.String())
		}
		return out, err
	}
	yes := func(string) bool { return true }
	msg, e := dependencies("Install dependencies", run, yes, func() ([]byte, error) { return archive, nil })
	if e != nil {
		t.Fatal(msg, e)
	}
	if _, e = run(provision, archive); e == nil {
		t.Fatal("overwrote existing installation")
	}
	msg, e = perform("Check device", run, yes)
	if e != nil || !strings.Contains(msg, "executor inactive") {
		t.Fatal(msg, e)
	}
	put("stub", []byte("#!/bin/sh\nexit 1\n"))
	if _, e = run(rebuild, nil); e == nil {
		t.Fatal("builder failure was ignored")
	}
	b, _ := os.ReadFile(d + "/xovi/exthome/qt-resource-rebuilder/hashtab")
	starts, _ := os.ReadFile(d + "/service")
	if !bytes.Equal(b, original) || string(starts) != "started\nstarted\n" {
		t.Fatalf("recovery failed: %q %q", b, starts)
	}
}
