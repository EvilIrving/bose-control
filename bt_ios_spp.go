//go:build ios

package main

import (
	"os"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/apple"

	"cain.com/bosecontrol/internal/bmap"
)

type macosSPPBridge interface {
	ListPairedBose() []PeerHeadset
	ConnectSPP(address string) (bmap.LinkWire, error)
	CloseSPP()
}

func newMacOSSPPBridge(_ *appleBTDriver) macosSPPBridge {
	return nil
}

func openPlatformBluetoothSettings() {
	apple.OnMain(func() {
		appCls := objc.GetClass("UIApplication")
		urlCls := objc.GetClass("NSURL")
		if appCls == 0 || urlCls == 0 {
			return
		}
		shared := objc.ID(appCls).Send(sel("sharedApplication"))
		u := objc.ID(urlCls).Send(sel("URLWithString:"), nsString("App-Prefs:root=Bluetooth"))
		if u == 0 {
			u = objc.ID(urlCls).Send(sel("URLWithString:"), nsString("app-settings:"))
		}
		if shared != 0 && u != 0 {
			shared.Send(sel("openURL:options:completionHandler:"), u, uintptr(0), uintptr(0))
		}
	})
}

func getenvDefault(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
