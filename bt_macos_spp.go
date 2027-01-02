//go:build darwin && !ios

package main

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"sync"
	"unsafe"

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

var (
	ioBTOnce sync.Once
	ioBTOk   bool

	rfcommReg struct {
		mu   sync.RWMutex
		byID map[objc.ID]*macSPPImpl
	}
)

func ensureIOBluetooth() bool {
	ioBTOnce.Do(func() {
		_, err := purego.Dlopen("/System/Library/Frameworks/IOBluetooth.framework/IOBluetooth", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		ioBTOk = err == nil && objc.GetClass("IOBluetoothDevice") != 0
		rfcommReg.byID = make(map[objc.ID]*macSPPImpl)
	})
	return ioBTOk
}

func registerRFCOMMDelegateClass() objc.Class {
	if existing := objc.GetClass("BoseConnectorRFCOMMDelegate"); existing != 0 {
		return existing
	}
	lookup := func(self objc.ID) *macSPPImpl {
		rfcommReg.mu.RLock()
		defer rfcommReg.mu.RUnlock()
		return rfcommReg.byID[self]
	}
	cls, err := objc.RegisterClass("BoseConnectorRFCOMMDelegate", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{
			Cmd: sel("rfcommChannelData:data:length:"),
			Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, dataPtr *byte, dataLen uintptr) {
				if dataPtr == nil || dataLen == 0 || dataLen > 65536 {
					return
				}
				cp := make([]byte, int(dataLen))
				copy(cp, unsafe.Slice(dataPtr, int(dataLen)))
				if m := lookup(self); m != nil {
					m.parent.deliverBLERx(cp)
				}
			},
		},
		{
			Cmd: sel("rfcommChannelClosed:"),
			Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
				if m := lookup(self); m != nil {
					m.onClosed()
				}
			},
		},
	})
	if err != nil {
		return objc.GetClass("BoseConnectorRFCOMMDelegate")
	}
	return cls
}

type macSPPWire struct {
	impl *macSPPImpl
}

func (w *macSPPWire) Kind() string         { return "SPP" }
func (w *macSPPWire) UseBLESegments() bool { return false }
func (w *macSPPWire) Close() error {
	w.impl.CloseSPP()
	return nil
}
func (w *macSPPWire) SendRaw(chunk []byte) error {
	return w.impl.writeSync(chunk)
}

type macSPPImpl struct {
	mu      sync.Mutex
	parent  *appleBTDriver
	delObj  objc.ID
	channel objc.ID
}

func newMacOSSPPBridge(parent *appleBTDriver) macosSPPBridge {
	return &macSPPImpl{parent: parent}
}

func (m *macSPPImpl) ListPairedBose() []PeerHeadset {
	if !ensureIOBluetooth() {
		return nil
	}
	var out []PeerHeadset
	apple.WithAutoreleasePool(func() {
		devCls := objc.GetClass("IOBluetoothDevice")
		if devCls == 0 {
			return
		}
		arr := objc.ID(devCls).Send(sel("pairedDevices"))
		if arr == 0 {
			return
		}
		n := objc.Send[uint64](arr, sel("count"))
		for i := uint64(0); i < n; i++ {
			dev := arr.Send(sel("objectAtIndex:"), i)
			if dev == 0 {
				continue
			}
			name := strings.TrimSpace(goString(dev.Send(sel("name"))))
			addr := strings.TrimSpace(goString(dev.Send(sel("addressString"))))
			if name == "" || addr == "" || !bmap.IsLikelyBoseName(name) {
				continue
			}
			isConn := objc.Send[bool](dev, sel("isConnected"))
			out = append(out, PeerHeadset{
				ID:        "spp:" + strings.ToUpper(addr),
				Name:      bmap.NormalizeAdvertisingName(name),
				Address:   addr,
				Transport: "SPP",
				Connected: isConn,
				Sleeping:  !isConn,
			})
		}
	})
	sortPeers(out)
	return out
}

func (m *macSPPImpl) ConnectSPP(address string) (bmap.LinkWire, error) {
	if !ensureIOBluetooth() {
		return nil, errors.New("IOBluetooth unavailable")
	}
	m.CloseSPP()

	var opened objc.ID
	var del objc.ID
	var skipReason error
	apple.OnMain(func() {
		devCls := objc.GetClass("IOBluetoothDevice")
		sdpCls := objc.GetClass("IOBluetoothSDPUUID")
		delCls := registerRFCOMMDelegateClass()
		if devCls == 0 || delCls == 0 {
			skipReason = errors.New("IOBluetooth classes unavailable")
			return
		}
		dev := objc.ID(devCls).Send(sel("deviceWithAddressString:"), nsString(address))
		if dev == 0 {
			skipReason = errors.New("IOBluetooth device not found")
			return
		}
		// Never call openRFCOMMChannelSync: when the Classic ACL link is sleeping/disconnected,
		// otherwise IOBluetooth blocks the macOS main thread waiting for baseband page timeout.
		if !objc.Send[bool](dev, sel("isConnected")) {
			skipReason = errors.New("classic bluetooth peer is sleeping")
			return
		}

		// Resolve standard SPP UUID 0x1101 channel ID strictly from SDP record (never probe HFP/audio channels).
		var sppChannel uint8
		if sdpCls != 0 {
			sppUUID := objc.ID(sdpCls).Send(sel("uuid16:"), uint16(0x1101))
			if sppUUID != 0 {
				rec := dev.Send(sel("getServiceRecordForUUID:"), sppUUID)
				if rec != 0 {
					var chID uint8
					if st := objc.Send[int32](rec, sel("getRFCOMMChannelID:"), uintptr(unsafe.Pointer(&chID))); st == 0 && chID > 0 {
						sppChannel = chID
					}
				}
			}
		}
		if sppChannel == 0 {
			skipReason = errors.New("no SPP 0x1101 SDP channel advertised")
			return
		}

		del = objc.ID(delCls).Send(sel("new"))
		rfcommReg.mu.Lock()
		rfcommReg.byID[del] = m
		rfcommReg.mu.Unlock()

		var chObj objc.ID
		status := objc.Send[int32](dev, sel("openRFCOMMChannelSync:withChannelID:delegate:"), uintptr(unsafe.Pointer(&chObj)), sppChannel, del)
		if status == 0 && chObj != 0 {
			chObj.Send(sel("retain"))
			opened = chObj
		}
	})

	if opened == 0 {
		if del != 0 {
			rfcommReg.mu.Lock()
			delete(rfcommReg.byID, del)
			rfcommReg.mu.Unlock()
		}
		if skipReason != nil {
			return nil, skipReason
		}
		return nil, errors.New("SPP RFCOMM channel could not be opened")
	}
	m.mu.Lock()
	m.delObj = del
	m.channel = opened
	m.mu.Unlock()
	return &macSPPWire{impl: m}, nil
}

func (m *macSPPImpl) writeSync(data []byte) error {
	if len(data) == 0 {
		return nil
	}
	m.mu.Lock()
	ch := m.channel
	m.mu.Unlock()
	if ch == 0 {
		return errors.New("RFCOMM channel closed")
	}
	cp := append([]byte(nil), data...)
	var rc int32
	apple.OnMain(func() {
		rc = objc.Send[int32](ch, sel("writeSync:length:"), uintptr(unsafe.Pointer(&cp[0])), uint16(len(cp)))
	})
	if rc != 0 {
		return errors.New("RFCOMM writeSync failed")
	}
	return nil
}

func (m *macSPPImpl) onClosed() {
	m.mu.Lock()
	wasOpen := m.channel != 0
	m.channel = 0
	m.mu.Unlock()
	if wasOpen && m.parent != nil {
		m.parent.onSPPDisconnected()
	}
}

func (m *macSPPImpl) CloseSPP() {
	m.mu.Lock()
	ch := m.channel
	del := m.delObj
	m.channel = 0
	m.delObj = 0
	m.mu.Unlock()
	if del != 0 {
		rfcommReg.mu.Lock()
		delete(rfcommReg.byID, del)
		rfcommReg.mu.Unlock()
	}
	if ch != 0 {
		apple.OnMain(func() {
			ch.Send(sel("setDelegate:"), uintptr(0))
			ch.Send(sel("closeChannel"))
			ch.Send(sel("release"))
		})
	}
}

func activePlatformBluetoothAudioNames() []string {
	return nil
}

func openPlatformBluetoothSettings() {
	_ = exec.Command("/usr/bin/open", "x-apple.systempreferences:com.apple.BluetoothSettings").Start()
}

func getenvDefault(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
