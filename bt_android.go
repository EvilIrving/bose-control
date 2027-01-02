//go:build android

package main

import (
	"encoding/hex"
	"os"
	"strings"
	"sync"

	"github.com/nsgo-dev/nsgo/core"

	"cain.com/bosecontrol/internal/bmap"
)

const androidBtComponentName = "bose-bt"

type androidNativeBtComp struct{}

func (androidNativeBtComp) View() any           { return "cain.com.bosecontrol.BoseBtView" }
func (androidNativeBtComp) SetProp(string, any) {}
func (androidNativeBtComp) Command(string, any) {}
func (androidNativeBtComp) Close()              {}

type androidBTWire struct {
	driver *androidBTDriver
	kind   string
}

func (w *androidBTWire) Kind() string         { return w.kind }
func (w *androidBTWire) UseBLESegments() bool { return w.kind == "BLE" }
func (w *androidBTWire) Close() error {
	w.driver.Disconnect()
	return nil
}
func (w *androidBTWire) SendRaw(chunk []byte) error {
	w.driver.command("sendHex", hex.EncodeToString(chunk))
	return nil
}

type androidBTDriver struct {
	cb     BTCallbacks
	ref    core.Ref
	mu     sync.Mutex
	onRx   func([]byte)
	peers  []PeerHeadset
	active string
}

func newPlatformBTDriver(cb BTCallbacks) BTDriver {
	if isDemoModeEnabled() {
		waiting := strings.EqualFold(strings.TrimSpace(os.Getenv("BOSE_DEMO")), "waiting")
		return *newDemoBTDriver(cb, waiting)
	}
	return &androidBTDriver{cb: cb}
}

func (d *androidBTDriver) AttachBLERx(fn func([]byte)) {
	d.mu.Lock()
	d.onRx = fn
	d.mu.Unlock()
}

func (d *androidBTDriver) command(name string, arg string) {
	if d.cb.PostOnUI != nil {
		d.cb.PostOnUI(func() {
			d.ref.Command(name, []any{arg})
		})
		return
	}
	d.ref.Command(name, []any{arg})
}

func (d *androidBTDriver) Start() {
	d.RefreshPeers()
}

func (d *androidBTDriver) RefreshPeers() {
	if d.cb.OnScanState != nil {
		d.cb.OnScanState(true)
	}
	d.command("refreshPeers", "")
}

func (d *androidBTDriver) Connect(peer PeerHeadset) {
	d.mu.Lock()
	d.active = peer.ID
	d.mu.Unlock()
	if d.cb.OnConnecting != nil {
		d.cb.OnConnecting(peer)
	}
	d.command("connectAddress", peer.Address)
}

func (d *androidBTDriver) UpdatePeerName(peerID string, name string) {
	clean := bmap.NormalizeAdvertisingName(name)
	if clean == "" {
		return
	}
	d.mu.Lock()
	changed := false
	for i := range d.peers {
		if d.peers[i].ID == peerID && d.peers[i].Name != clean {
			d.peers[i].Name = clean
			changed = true
		}
	}
	snap := append([]PeerHeadset(nil), d.peers...)
	d.mu.Unlock()
	if changed && d.cb.OnPeersChanged != nil {
		d.cb.OnPeersChanged(snap)
	}
}

func (d *androidBTDriver) Disconnect() {
	d.command("disconnectNow", "")
}

func (d *androidBTDriver) OpenSystemBluetoothSettings() {
	d.command("openBtSettings", "")
}

func (d *androidBTDriver) Stop() {
	d.Disconnect()
}

func (d *androidBTDriver) NativeMountNode() any {
	return core.Native{
		Component: androidBtComponentName,
		Ref:       &d.ref,
		Style:     core.Style{Width: core.Pt(0), Height: core.Pt(0)},
		OnEvent: func(_ string, data any) {
			switch v := data.(type) {
			case string:
				d.handleJavaEvent(v)
			case []any:
				if len(v) > 0 {
					if s, ok := v[0].(string); ok {
						d.handleJavaEvent(s)
					}
				}
			}
		},
	}
}

func (d *androidBTDriver) handleJavaEvent(msg string) {
	parts := strings.Split(msg, "|")
	if len(parts) == 0 {
		return
	}
	switch parts[0] {
	case "PEERS":
		var list []PeerHeadset
		for _, item := range parts[1:] {
			kv := strings.SplitN(item, ",", 2)
			if len(kv) != 2 || !bmap.IsLikelyBoseName(kv[1]) {
				continue
			}
			list = append(list, PeerHeadset{
				ID:        "bt:" + kv[0],
				Name:      bmap.NormalizeAdvertisingName(kv[1]),
				Address:   kv[0],
				Transport: "SPP",
				Connected: false,
				Sleeping:  true,
			})
		}
		sortPeers(list)
		d.mu.Lock()
		prevActive := d.active
		d.peers = list
		d.mu.Unlock()
		if d.cb.OnPeersChanged != nil {
			d.cb.OnPeersChanged(list)
		}
		if prevActive == "" && len(list) > 0 {
			d.Connect(list[0])
		}

	case "OPEN":
		if d.cb.OnScanState != nil {
			d.cb.OnScanState(false)
		}
		if len(parts) < 4 {
			return
		}
		kind, addr, name := parts[1], parts[2], parts[3]
		normName := bmap.NormalizeAdvertisingName(name)
		peer := PeerHeadset{
			ID:        "bt:" + addr,
			Name:      normName,
			Address:   addr,
			Transport: kind,
			Connected: true,
			Sleeping:  false,
		}
		d.mu.Lock()
		d.active = peer.ID
		found := false
		for i := range d.peers {
			isTarget := d.peers[i].ID == peer.ID
			d.peers[i].Connected = isTarget
			if isTarget {
				d.peers[i].Sleeping = false
				d.peers[i].Transport = kind
				if normName != "" {
					d.peers[i].Name = normName
				}
				found = true
			}
		}
		if !found {
			d.peers = append([]PeerHeadset{peer}, d.peers...)
		}
		sortPeers(d.peers)
		peersSnap := append([]PeerHeadset(nil), d.peers...)
		d.mu.Unlock()
		if d.cb.OnPeersChanged != nil {
			d.cb.OnPeersChanged(peersSnap)
		}
		wire := &androidBTWire{driver: d, kind: kind}
		if d.cb.OnConnected != nil {
			d.cb.OnConnected(peer, wire)
		}

	case "RX":
		if len(parts) < 2 {
			return
		}
		if raw, err := hex.DecodeString(parts[1]); err == nil && len(raw) > 0 {
			d.mu.Lock()
			fn := d.onRx
			d.mu.Unlock()
			if fn != nil {
				fn(raw)
			}
		}

	case "DISC":
		d.mu.Lock()
		id := d.active
		d.mu.Unlock()
		if d.cb.OnDisconnected != nil {
			d.cb.OnDisconnected(id, "android_bt_closed")
		}

	case "ERR":
		if d.cb.OnScanState != nil {
			d.cb.OnScanState(false)
		}
		if len(parts) >= 3 && d.cb.OnError != nil {
			d.cb.OnError(parts[1], parts[2])
		}
	}
}
