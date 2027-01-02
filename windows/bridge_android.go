package main

import (
	"bufio"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"strings"
)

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
	if action == "Install" {
		_, err := run(device+`if [ -f remath/revision ] && [ "$(cat remath/revision)" != 40202 ]; then echo 'A different OTA version is installed. Use tablet Updates.' >&2; exit 1; fi`, nil)
		if err != nil {
			return "", err
		}
	}
	// The activity confirms each change before launching this process.
	msg, e := perform(action, run, func(string) bool { return true })
	if action == "Install" && e == nil {
		msg = "Installed 4.2.2. Tap Restart UI if XOVI is active, otherwise Start XOVI."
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
