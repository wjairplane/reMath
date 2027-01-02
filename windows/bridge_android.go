package main

import (
	"bufio"
	_ "embed"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"strings"

	"github.com/wjairplane/reMath/windows/release"
)

//go:embed payload/pen
var pen []byte

//go:embed payload/control
var control []byte

//go:embed payload/menu.qmlpart
var menu string

//go:embed payload/Writer.qml
var worker string

func bundled() (release.Package, error) {
	return release.Package{Revision: 40500, Pen: pen, Control: control, Menu: menu, Worker: worker}, nil
}

// One operation per process. Read secrets only from the app's private pipe.
func dispatch() (string, error) {
	if len(os.Args) != 3 {
		return "", errors.New("missing action or address")
	}
	ip, e := netip.ParseAddr(os.Args[2])
	if e != nil || !ip.Is4() || !ip.IsPrivate() {
		return "", errors.New("Enter the tablet's private Wi-Fi IPv4 address.")
	}
	action := os.Args[1]
	switch action {
	case "Check device", "Install", "Start XOVI", "Restart UI":
	default:
		return "", errors.New("unknown action")
	}
	input := bufio.NewScanner(os.Stdin)
	if !input.Scan() {
		return "", errors.New("missing fingerprint")
	}
	trusted := input.Text()
	if !input.Scan() {
		return "", errors.New("missing password")
	}
	var observed string
	client, e := connect(ip.String(), input.Text(), func(k string) bool { observed = k; return trusted == k })
	if trusted == "" && observed != "" {
		return "KEY " + observed, nil
	}
	if trusted != "" && observed != "" && observed != trusted {
		return "", errors.New("SSH key changed. Verify the tablet before reconnecting.")
	}
	if e != nil {
		return "", e
	}
	defer client.Close()
	run := remote(client)
	// The activity confirms each change before launching this process.
	msg, e := performWith(action, run, func(string) bool { return true }, bundled)
	if action == "Install" && e == nil {
		msg = "Installed 4.5.0. Tap Restart UI if XOVI is active, otherwise Start XOVI."
	}
	msg = strings.ReplaceAll(msg, "Click Install dependencies", "Use Windows Setup to repair dependencies")
	return strings.TrimSpace(msg), e
}
func main() {
	msg, e := dispatch()
	if e != nil {
		fmt.Println("Failed:", e)
		os.Exit(1)
	}
	fmt.Println(msg)
}
