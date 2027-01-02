//go:build ios

package main

import (
	"os"
	"strings"
	"sync"

	"github.com/ebitengine/purego"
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

var (
	iosAVOnce sync.Once
	iosAVOk   bool
)

func ensureAVAudioSession() bool {
	iosAVOnce.Do(func() {
		if objc.GetClass("AVAudioSession") == 0 {
			_, _ = purego.Dlopen("/System/Library/Frameworks/AVFAudio.framework/AVFAudio", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		}
		if objc.GetClass("AVAudioSession") == 0 {
			_, _ = purego.Dlopen("/System/Library/Frameworks/AVFoundation.framework/AVFoundation", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		}
		iosAVOk = objc.GetClass("AVAudioSession") != 0
	})
	return iosAVOk
}

// activePlatformBluetoothAudioNames inspects AVAudioSession.sharedInstance.currentRoute.outputs
// so iOS knows immediately when a Bluetooth headphone is already connected in System Settings,
// even before BLE GATT opens or when the user gave the headphone a custom non-Bose name.
func activePlatformBluetoothAudioNames() []string {
	if !ensureAVAudioSession() {
		return nil
	}
	var out []string
	apple.WithAutoreleasePool(func() {
		cls := objc.GetClass("AVAudioSession")
		if cls == 0 {
			return
		}
		sess := objc.ID(cls).Send(sel("sharedInstance"))
		if sess == 0 {
			return
		}
		route := sess.Send(sel("currentRoute"))
		if route == 0 {
			return
		}
		outputs := route.Send(sel("outputs"))
		if outputs == 0 {
			return
		}
		cnt := objc.Send[uint64](outputs, sel("count"))
		for i := uint64(0); i < cnt; i++ {
			desc := outputs.Send(sel("objectAtIndex:"), i)
			if desc == 0 {
				continue
			}
			portType := strings.ToLower(strings.TrimSpace(goString(desc.Send(sel("portType")))))
			portName := bmap.NormalizeAdvertisingName(goString(desc.Send(sel("portName"))))
			if portName == "" {
				continue
			}
			if strings.Contains(portType, "bluetooth") || bmap.IsLikelyBoseName(portName) {
				out = append(out, portName)
			}
		}
	})
	return out
}

func openPlatformBluetoothSettings() {
	apple.OnMain(func() {
		appCls := objc.GetClass("UIApplication")
		urlCls := objc.GetClass("NSURL")
		if appCls == 0 || urlCls == 0 {
			return
		}
		shared := objc.ID(appCls).Send(sel("sharedApplication"))
		if shared == 0 {
			return
		}
		u := objc.ID(urlCls).Send(sel("URLWithString:"), nsString("App-Prefs:root=Bluetooth"))
		if u == 0 || !objc.Send[bool](shared, sel("canOpenURL:"), u) {
			u = objc.ID(urlCls).Send(sel("URLWithString:"), nsString("app-settings:"))
		}
		if u != 0 {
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
