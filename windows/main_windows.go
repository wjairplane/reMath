package main

import (
	"net"
	"strings"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
	"github.com/wjairplane/reMath/windows/release"
)

func main() {
	var window *walk.MainWindow
	var address, password *walk.LineEdit
	var status *walk.TextEdit
	var form *walk.Composite
	busy := false
	trusted := map[string]string{}
	ask := func(text string) bool {
		result := make(chan bool, 1)
		window.Synchronize(func() {
			result <- walk.MsgBox(window, "reMath Setup", text, walk.MsgBoxYesNo|walk.MsgBoxIconWarning|walk.MsgBoxDefButton2) == walk.DlgCmdYes
		})
		return <-result
	}
	start := func(action string) {
		ip := strings.TrimSpace(address.Text())
		pw := password.Text()
		if busy {
			return
		}
		if action == "Check latest" {
			busy = true
			form.SetEnabled(false)
			status.SetText("Checking the tablet update feed on GitHub…")
			go func() {
				pkg, err := release.Latest()
				message := "Latest experimental reMath on the tablet feed: " + release.Version(pkg.Revision) + ".\r\nConnect the tablet and choose Install latest to continue."
				if err != nil {
					message = "Could not check GitHub. " + err.Error()
				}
				window.Synchronize(func() { busy = false; form.SetEnabled(true); status.SetText(message) })
			}()
			return
		}
		if net.ParseIP(ip) == nil || pw == "" {
			status.SetText("Enter the tablet IP address and its SSH password.")
			return
		}
		busy = true
		form.SetEnabled(false)
		status.SetText("Connecting to " + ip + " ...")
		if action == "Install latest" {
			status.SetText("Checking the tablet and fetching the latest reMath package from GitHub…")
		}
		if action == "Install dependencies" {
			status.SetText("Preparing XOVI. Keep connected and unlock the tablet when prompted. This can take several minutes.")
		}
		go func() {
			client, err := connect(ip, pw, func(fp string) bool {
				if saved := trusted[ip]; saved != "" {
					return saved == fp
				}
				if !ask("Verify the SSH fingerprint for " + ip + " before sending the password.\n\n" + fp + "\n\nTrust this device for this session?") {
					return false
				}
				trusted[ip] = fp
				return true
			})
			var message string
			if err == nil {
				message, err = perform(action, remote(client), ask)
				client.Close()
			}
			if err != nil {
				message = action + " failed. " + strings.ReplaceAll(err.Error(), pw, "[hidden]")
			}
			window.Synchronize(func() { busy = false; form.SetEnabled(true); status.SetText(message) })
		}()
	}
	button := func(name string) PushButton {
		return PushButton{Text: name, MinSize: Size{88, 34}, OnClicked: func() { start(name) }}
	}
	err := (MainWindow{
		AssignTo: &window, Title: "reMath Setup — Online", MinSize: Size{690, 500},
		Font:   Font{Family: "Segoe UI", PointSize: 10},
		Layout: VBox{Margins: Margins{24, 20, 24, 22}, Spacing: 12},
		Children: []Widget{
			Label{Text: "reMath  /  Device setup", Font: Font{Family: "Segoe UI", PointSize: 18, Bold: true}},
			Label{Text: "reMarkable 2   •   Firmware 3.29.x   •   Experimental"},
			Composite{AssignTo: &form, Layout: VBox{MarginsZero: true, Spacing: 10}, Children: []Widget{
				Composite{Layout: Grid{Columns: 2, MarginsZero: true, Spacing: 10}, Children: []Widget{
					Label{Text: "Tablet IP address"}, LineEdit{AssignTo: &address, Text: "10.11.99.1"},
					Label{Text: "SSH password"}, LineEdit{AssignTo: &password, PasswordMode: true},
				}},
				Label{Text: "USB uses 10.11.99.1. For Wi-Fi, enter the tablet’s local IP."},
				Composite{Layout: HBox{MarginsZero: true, Spacing: 6}, Children: []Widget{
					button("Check latest"), button("Check device"), button("Install dependencies"), button("Install latest"), button("Start XOVI"),
				}},
				Composite{Layout: HBox{MarginsZero: true, Spacing: 6}, Children: []Widget{
					button("Record math"), button("Stop"), button("Writer logs"), button("Restart UI"), button("Stock UI"), button("Uninstall"),
				}},
			}},
			TextEdit{AssignTo: &status, ReadOnly: true, VScroll: true, MinSize: Size{460, 98}, Text: "Connect your tablet and click Check device.\r\nThe password stays in memory only while this app is open."},
			Label{Text: "Install latest uses the experimental tablet feed on GitHub. The PC needs internet access."},
		},
	}).Create()
	if err != nil {
		walk.MsgBox(nil, "Setup error", err.Error(), walk.MsgBoxIconError)
		return
	}
	window.Closing().Attach(func(cancel *bool, reason walk.CloseReason) { *cancel = busy })
	window.Run()
}
