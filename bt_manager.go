package main

import (
	"os"
	"sort"
	"strings"
	"sync"

	"cain.com/bosecontrol/internal/bmap"
)

// PeerHeadset represents a paired or nearby Bose device shown in the AirSend-style top bar pills & macOS sidebar.
type PeerHeadset struct {
	ID        string
	Name      string
	Address   string
	Transport string // "SPP" or "BLE"
	Connected bool
	Sleeping  bool
	RSSI      int
	SimPreset bmap.SimPreset
	Broadcast *bmap.BroadcastInfo
}

type BTCallbacks struct {
	PostOnUI       func(func())
	OnPeersChanged func([]PeerHeadset)
	OnScanState    func(scanning bool)
	OnConnecting   func(peer PeerHeadset)
	OnConnected    func(peer PeerHeadset, wire bmap.LinkWire)
	OnDisconnected func(peerID string, reason string)
	OnError        func(code string, detail string)
}

type BTDriver interface {
	Start()
	RefreshPeers()
	Connect(peer PeerHeadset)
	Disconnect()
	UpdatePeerName(peerID string, name string)
	OpenSystemBluetoothSettings()
	NativeMountNode() any // Optional hidden core.Native node on Android
	Stop()
}

// sortPeers enforces deterministic ordering: connected first, then natural case-insensitive name order.
func sortPeers(list []PeerHeadset) {
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].Connected != list[j].Connected {
			return list[i].Connected
		}
		if list[i].Sleeping != list[j].Sleeping {
			return !list[i].Sleeping
		}
		return strings.ToLower(list[i].Name) < strings.ToLower(list[j].Name)
	})
}

func isDemoModeEnabled() bool {
	v := strings.TrimSpace(os.Getenv("BOSE_DEMO"))
	return v == "1" || strings.EqualFold(v, "true") || v == "waiting"
}

// demoBTDriver runs genuine BMAP wire sessions against SimulatedHeadset presets when BOSE_DEMO=1 or in nsgotest.
type demoBTDriver struct {
	mu     sync.Mutex
	cb     BTCallbacks
	peers  []PeerHeadset
	active string
	sim    *bmap.SimulatedHeadset
}

func newDemoBTDriver(cb BTCallbacks, startWaiting bool) *BTDriver {
	d := &demoBTDriver{
		cb: cb,
		peers: []PeerHeadset{
			{ID: "demo-ultra2", Name: "QC Ultra 2", Address: "AC:BF:71:00:40:82", Transport: "SPP", Connected: !startWaiting, Sleeping: startWaiting, SimPreset: bmap.SimPresetUltra2},
			{ID: "demo-earbuds", Name: "QC Ultra Earbuds", Address: "AC:BF:71:00:40:62", Transport: "BLE", Connected: false, Sleeping: true, SimPreset: bmap.SimPresetUltraEarbuds},
			{ID: "demo-open", Name: "Ultra Open", Address: "AC:BF:71:00:40:68", Transport: "BLE", Connected: false, Sleeping: true, SimPreset: bmap.SimPresetUltraOpen},
			{ID: "demo-qc35", Name: "QC35 II", Address: "AC:BF:71:00:40:0C", Transport: "SPP", Connected: false, Sleeping: true, SimPreset: bmap.SimPresetQC35},
		},
	}
	var iface BTDriver = d
	return &iface
}

func (d *demoBTDriver) Start() {
	d.mu.Lock()
	peersCopy := append([]PeerHeadset(nil), d.peers...)
	autoConnect := !peersCopy[0].Sleeping
	first := peersCopy[0]
	d.mu.Unlock()

	if d.cb.OnPeersChanged != nil {
		d.cb.OnPeersChanged(peersCopy)
	}
	if autoConnect {
		d.Connect(first)
	}
}

func (d *demoBTDriver) RefreshPeers() {
	if d.cb.OnScanState != nil {
		d.cb.OnScanState(true)
	}
	d.mu.Lock()
	peersCopy := append([]PeerHeadset(nil), d.peers...)
	needConnect := d.active == "" && len(peersCopy) > 0
	var first PeerHeadset
	if needConnect {
		first = peersCopy[0]
	}
	d.mu.Unlock()
	if d.cb.OnPeersChanged != nil {
		d.cb.OnPeersChanged(peersCopy)
	}
	if d.cb.OnScanState != nil {
		d.cb.OnScanState(false)
	}
	if needConnect {
		d.Connect(first)
	}
}

func (d *demoBTDriver) Connect(peer PeerHeadset) {
	if d.cb.OnConnecting != nil {
		d.cb.OnConnecting(peer)
	}
	d.mu.Lock()
	preset := peer.SimPreset
	if preset == "" {
		preset = bmap.SimPresetUltra2
	}
	sim := bmap.NewSimulatedHeadset(preset)
	d.sim = sim
	d.active = peer.ID
	for i := range d.peers {
		isTarget := d.peers[i].ID == peer.ID
		d.peers[i].Connected = isTarget
		d.peers[i].Sleeping = !isTarget
		if isTarget {
			peer = d.peers[i]
		}
	}
	peersCopy := append([]PeerHeadset(nil), d.peers...)
	d.mu.Unlock()

	if d.cb.OnPeersChanged != nil {
		d.cb.OnPeersChanged(peersCopy)
	}
	if d.cb.OnConnected != nil {
		d.cb.OnConnected(peer, sim)
	}
}

func (d *demoBTDriver) Disconnect() {
	d.mu.Lock()
	prev := d.active
	d.active = ""
	d.sim = nil
	for i := range d.peers {
		d.peers[i].Connected = false
		d.peers[i].Sleeping = true
	}
	peersCopy := append([]PeerHeadset(nil), d.peers...)
	d.mu.Unlock()

	if d.cb.OnPeersChanged != nil {
		d.cb.OnPeersChanged(peersCopy)
	}
	if prev != "" && d.cb.OnDisconnected != nil {
		d.cb.OnDisconnected(prev, "manual")
	}
}

func (d *demoBTDriver) UpdatePeerName(peerID string, name string) {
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
	peersCopy := append([]PeerHeadset(nil), d.peers...)
	d.mu.Unlock()
	if changed && d.cb.OnPeersChanged != nil {
		d.cb.OnPeersChanged(peersCopy)
	}
}

func (d *demoBTDriver) OpenSystemBluetoothSettings() {}
func (d *demoBTDriver) NativeMountNode() any         { return nil }
func (d *demoBTDriver) Stop()                        {}
