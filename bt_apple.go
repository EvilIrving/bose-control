//go:build darwin

package main

import (
	"errors"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/apple"

	"cain.com/bosecontrol/internal/bmap"
)

const (
	febeUUIDShortStr = "FEBE"
	febeUUIDApkStr   = "0000FEBE-0000-0000-0000-000000000000"
	febeUUIDSigStr   = "0000FEBE-0000-1000-8000-00805F9B34FB"
	charSecureStr    = "C65B8F2F-AEE2-4C89-B758-BC4892D6F2D8"
	charPlainStr     = "D417C028-9818-4354-99D1-2AC09D074591"
	lastBLEUUIDPref  = "bose.last_ble_uuid"
)

var (
	appleCBOnce sync.Once
	appleCBOk   bool

	cbDelegateReg struct {
		mu   sync.RWMutex
		byID map[objc.ID]*appleBTDriver
	}
)

func sel(name string) objc.SEL {
	return objc.RegisterName(name)
}

func nsString(s string) objc.ID {
	cls := objc.GetClass("NSString")
	if cls == 0 {
		return 0
	}
	return objc.ID(cls).Send(sel("stringWithUTF8String:"), s)
}

func goString(nsStr objc.ID) string {
	if nsStr == 0 {
		return ""
	}
	ptr := objc.Send[*byte](nsStr, sel("UTF8String"))
	if ptr == nil {
		return ""
	}
	var buf []byte
	for i := 0; i < 512; i++ {
		b := *(*byte)(unsafe.Add(unsafe.Pointer(ptr), i))
		if b == 0 {
			break
		}
		buf = append(buf, b)
	}
	return string(buf)
}

func nsDataToBytes(nsData objc.ID) []byte {
	if nsData == 0 {
		return nil
	}
	n := int(objc.Send[uint64](nsData, sel("length")))
	if n <= 0 || n > 65536 {
		return nil
	}
	ptr := objc.Send[*byte](nsData, sel("bytes"))
	if ptr == nil {
		return nil
	}
	out := make([]byte, n)
	copy(out, unsafe.Slice(ptr, n))
	return out
}

func bytesToNSData(b []byte) objc.ID {
	cls := objc.GetClass("NSData")
	if cls == 0 {
		return 0
	}
	if len(b) == 0 {
		return objc.ID(cls).Send(sel("data"))
	}
	return objc.ID(cls).Send(sel("dataWithBytes:length:"), uintptr(unsafe.Pointer(&b[0])), uint64(len(b)))
}

func loadLastBLEUUID() string {
	var val string
	apple.WithAutoreleasePool(func() {
		cls := objc.GetClass("NSUserDefaults")
		if cls == 0 {
			return
		}
		ud := objc.ID(cls).Send(sel("standardUserDefaults"))
		if ud == 0 {
			return
		}
		val = strings.TrimSpace(goString(ud.Send(sel("stringForKey:"), nsString(lastBLEUUIDPref))))
	})
	return val
}

func saveLastBLEUUID(uuidStr string) {
	uuidStr = strings.TrimSpace(uuidStr)
	if uuidStr == "" {
		return
	}
	apple.WithAutoreleasePool(func() {
		cls := objc.GetClass("NSUserDefaults")
		if cls == 0 {
			return
		}
		ud := objc.ID(cls).Send(sel("standardUserDefaults"))
		if ud == 0 {
			return
		}
		ud.Send(sel("setObject:forKey:"), nsString(uuidStr), nsString(lastBLEUUIDPref))
	})
}

func matchesAudioRouteName(candidate string, routeNames []string) bool {
	cand := strings.ToLower(strings.TrimSpace(bmap.NormalizeAdvertisingName(candidate)))
	if cand == "" {
		return false
	}
	for _, r := range routeNames {
		rn := strings.ToLower(strings.TrimSpace(bmap.NormalizeAdvertisingName(r)))
		if rn == "" {
			continue
		}
		if cand == rn || strings.Contains(cand, rn) || strings.Contains(rn, cand) {
			return true
		}
	}
	return false
}

func ensureCoreBluetooth() bool {
	appleCBOnce.Do(func() {
		_, err := purego.Dlopen("/System/Library/Frameworks/CoreBluetooth.framework/CoreBluetooth", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		appleCBOk = err == nil && objc.GetClass("CBCentralManager") != 0
		cbDelegateReg.byID = make(map[objc.ID]*appleBTDriver)
	})
	return appleCBOk
}

func registerCBDelegateClass() objc.Class {
	if existing := objc.GetClass("BoseConnectorCBDelegate"); existing != 0 {
		return existing
	}
	lookup := func(self objc.ID) *appleBTDriver {
		cbDelegateReg.mu.RLock()
		defer cbDelegateReg.mu.RUnlock()
		return cbDelegateReg.byID[self]
	}

	cls, err := objc.RegisterClass("BoseConnectorCBDelegate", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{
			Cmd: sel("centralManagerDidUpdateState:"),
			Fn: func(self objc.ID, _ objc.SEL, central objc.ID) {
				if d := lookup(self); d != nil {
					d.onCentralStateUpdated(central)
				}
			},
		},
		{
			Cmd: sel("centralManager:didDiscoverPeripheral:advertisementData:RSSI:"),
			Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, peripheral, advData, rssiObj objc.ID) {
				if d := lookup(self); d != nil {
					d.onDiscoverPeripheral(peripheral, advData, rssiObj)
				}
			},
		},
		{
			Cmd: sel("centralManager:didConnectPeripheral:"),
			Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, peripheral objc.ID) {
				if d := lookup(self); d != nil {
					d.onDidConnectPeripheral(peripheral)
				}
			},
		},
		{
			Cmd: sel("centralManager:didFailToConnectPeripheral:error:"),
			Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, peripheral, errObj objc.ID) {
				if d := lookup(self); d != nil {
					d.onDidFailToConnect(peripheral, errObj)
				}
			},
		},
		{
			Cmd: sel("centralManager:didDisconnectPeripheral:error:"),
			Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, peripheral objc.ID, _ objc.ID) {
				if d := lookup(self); d != nil {
					d.onDidDisconnectPeripheral(peripheral)
				}
			},
		},
		{
			Cmd: sel("peripheral:didDiscoverServices:"),
			Fn: func(self objc.ID, _ objc.SEL, peripheral, errObj objc.ID) {
				if d := lookup(self); d != nil {
					d.onDidDiscoverServices(peripheral, errObj)
				}
			},
		},
		{
			Cmd: sel("peripheral:didDiscoverCharacteristicsForService:error:"),
			Fn: func(self objc.ID, _ objc.SEL, peripheral, service, errObj objc.ID) {
				if d := lookup(self); d != nil {
					d.onDidDiscoverCharacteristics(peripheral, service, errObj)
				}
			},
		},
		{
			Cmd: sel("peripheral:didUpdateNotificationStateForCharacteristic:error:"),
			Fn: func(self objc.ID, _ objc.SEL, peripheral, characteristic, errObj objc.ID) {
				if d := lookup(self); d != nil {
					d.onDidUpdateNotificationState(peripheral, characteristic, errObj)
				}
			},
		},
		{
			Cmd: sel("peripheral:didUpdateValueForCharacteristic:error:"),
			Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, characteristic, errObj objc.ID) {
				if d := lookup(self); d != nil && errObj == 0 {
					val := characteristic.Send(sel("value"))
					if raw := nsDataToBytes(val); len(raw) > 0 {
						d.deliverBLERx(raw)
					}
				}
			},
		},
	})
	if err != nil {
		return objc.GetClass("BoseConnectorCBDelegate")
	}
	return cls
}

type appleBLEWire struct {
	driver *appleBTDriver
}

func (w *appleBLEWire) Kind() string         { return "BLE" }
func (w *appleBLEWire) UseBLESegments() bool { return true }
func (w *appleBLEWire) MaxWritePayload() int { return w.driver.bleMaxPayload() }
func (w *appleBLEWire) Close() error {
	w.driver.closeBLEOnly()
	return nil
}
func (w *appleBLEWire) SendRaw(chunk []byte) error {
	return w.driver.writeBLEChunk(chunk)
}

type appleBTDriver struct {
	cb           BTCallbacks
	mu           sync.Mutex
	delegateObj  objc.ID
	central      objc.ID
	activePeriph objc.ID
	secChar      objc.ID
	plainChar    objc.ID
	writeChar    objc.ID
	writeNoResp  bool
	maxPayload   int
	bleConnected bool
	bleReported  bool
	sppConnected bool
	manualDisc   bool

	triedFullSvc       bool
	triedFullChars     bool
	triedPlainFallback bool
	scanGen            uint64
	connGen            uint64
	wantBLEFallbackFor string
	onRx               func([]byte)

	seenPeriphs map[string]objc.ID
	peers       map[string]PeerHeadset
	activePeer  string
	activeMatch bool
	spp         macosSPPBridge
}

func newPlatformBTDriver(cb BTCallbacks) BTDriver {
	if isDemoModeEnabled() {
		waiting := strings.EqualFold(strings.TrimSpace(getenvDefault("BOSE_DEMO", "")), "waiting")
		return *newDemoBTDriver(cb, waiting)
	}
	d := &appleBTDriver{
		cb:          cb,
		maxPayload:  19,
		seenPeriphs: make(map[string]objc.ID),
		peers:       make(map[string]PeerHeadset),
	}
	d.spp = newMacOSSPPBridge(d)
	return d
}

func (d *appleBTDriver) bleMaxPayload() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.maxPayload > 19 {
		return d.maxPayload
	}
	return 19
}

func (d *appleBTDriver) setScanning(scanning bool) {
	if d.cb.OnScanState != nil {
		d.cb.OnScanState(scanning)
	}
}

func (d *appleBTDriver) isConnectingOrConnectedLocked() bool {
	return d.sppConnected || d.bleReported || (d.activePeriph != 0 && d.activePeer != "")
}

func (d *appleBTDriver) AttachBLERx(fn func([]byte)) {
	d.mu.Lock()
	d.onRx = fn
	d.mu.Unlock()
}

func (d *appleBTDriver) deliverBLERx(raw []byte) {
	d.mu.Lock()
	fn := d.onRx
	d.mu.Unlock()
	if fn != nil {
		fn(raw)
	}
}

func (d *appleBTDriver) Start() {
	d.setScanning(true)
	d.refreshPairedSPPPeers()
	if !ensureCoreBluetooth() {
		d.setScanning(false)
		return
	}
	apple.OnMain(func() {
		cls := registerCBDelegateClass()
		if cls == 0 {
			d.setScanning(false)
			return
		}
		del := objc.ID(cls).Send(sel("new"))
		cbDelegateReg.mu.Lock()
		cbDelegateReg.byID[del] = d
		cbDelegateReg.mu.Unlock()

		cm := objc.ID(objc.GetClass("CBCentralManager")).Send(sel("alloc")).Send(sel("initWithDelegate:queue:"), del, uintptr(0))
		d.mu.Lock()
		d.delegateObj = del
		d.central = cm
		d.mu.Unlock()
	})
}

func (d *appleBTDriver) refreshPairedSPPPeers() {
	if d.spp != nil {
		for _, p := range d.spp.ListPairedBose() {
			d.mu.Lock()
			if prev, ok := d.peers[p.ID]; ok && prev.Connected && (d.sppConnected || d.bleReported) {
				p.Connected = true
				p.Sleeping = false
			}
			d.peers[p.ID] = p
			d.mu.Unlock()
		}
	}
	d.publishPeers()
}

func (d *appleBTDriver) RefreshPeers() {
	d.mu.Lock()
	d.manualDisc = false
	// Unstick stale half-failed connection state so rescan always retries cleanly
	if !d.sppConnected && !d.bleReported && d.activePeriph == 0 && d.activePeer != "" {
		d.activePeer = ""
		d.activeMatch = false
	}
	cm := d.central
	d.mu.Unlock()

	d.setScanning(true)
	d.refreshPairedSPPPeers()

	if cm == 0 {
		d.setScanning(false)
		return
	}
	apple.OnMain(func() {
		st := objc.Send[int64](cm, sel("state"))
		if st == 5 { // CBManagerStatePoweredOn
			d.retrieveAndScanOnMain(cm, true)
		} else {
			d.setScanning(false)
			if st == 4 && d.cb.OnError != nil {
				d.cb.OnError("off", "bluetooth_powered_off")
			} else if st == 3 && d.cb.OnError != nil {
				d.cb.OnError("denied", "bluetooth_permission_denied")
			}
		}
	})
}

func (d *appleBTDriver) onCentralStateUpdated(cm objc.ID) {
	st := objc.Send[int64](cm, sel("state"))
	switch st {
	case 5: // PoweredOn
		d.retrieveAndScanOnMain(cm, false)
	case 4: // PoweredOff
		d.setScanning(false)
		if d.cb.OnError != nil {
			d.cb.OnError("off", "bluetooth_powered_off")
		}
	case 3: // Unauthorized
		d.setScanning(false)
		if d.cb.OnError != nil {
			d.cb.OnError("denied", "bluetooth_permission_denied")
		}
	}
}

func cbUUID(str string) objc.ID {
	cls := objc.GetClass("CBUUID")
	if cls == 0 {
		return 0
	}
	return objc.ID(cls).Send(sel("UUIDWithString:"), nsString(str))
}

func febeServiceUUIDArray() objc.ID {
	arrCls := objc.GetClass("NSMutableArray")
	if arrCls == 0 {
		return 0
	}
	arr := objc.ID(arrCls).Send(sel("array"))
	for _, s := range []string{febeUUIDShortStr, febeUUIDSigStr, febeUUIDApkStr} {
		if u := cbUUID(s); u != 0 {
			arr.Send(sel("addObject:"), u)
		}
	}
	return arr
}

func febeCharUUIDArray() objc.ID {
	arrCls := objc.GetClass("NSMutableArray")
	if arrCls == 0 {
		return 0
	}
	arr := objc.ID(arrCls).Send(sel("array"))
	for _, s := range []string{charSecureStr, charPlainStr} {
		if u := cbUUID(s); u != 0 {
			arr.Send(sel("addObject:"), u)
		}
	}
	return arr
}

func (d *appleBTDriver) retrieveAndScanOnMain(cm objc.ID, manualTrigger bool) {
	audioNames := activePlatformBluetoothAudioNames()

	// 1. Check peripherals already connected to FEBE GATT at the iOS/macOS system level
	if svcs := febeServiceUUIDArray(); svcs != 0 {
		known := cm.Send(sel("retrieveConnectedPeripheralsWithServices:"), svcs)
		if known != 0 {
			cnt := objc.Send[uint64](known, sel("count"))
			for i := uint64(0); i < cnt; i++ {
				p := known.Send(sel("objectAtIndex:"), i)
				d.registerBLEPeripheral(p, "", -42, nil, true, audioNames)
			}
		}
	}

	// 2. Fast-path reconnect to last remembered BLE peripheral UUID when GATT is already open
	// or iOS AVAudioSession confirms that exact headphone is currently routed for Bluetooth audio.
	if savedUUID := loadLastBLEUUID(); savedUUID != "" {
		uuidCls := objc.GetClass("NSUUID")
		arrCls := objc.GetClass("NSMutableArray")
		if uuidCls != 0 && arrCls != 0 {
			nsID := objc.ID(uuidCls).Send(sel("alloc")).Send(sel("initWithUUIDString:"), nsString(savedUUID))
			if nsID != 0 {
				ids := objc.ID(arrCls).Send(sel("array"))
				ids.Send(sel("addObject:"), nsID)
				nsID.Send(sel("release"))
				cached := cm.Send(sel("retrievePeripheralsWithIdentifiers:"), ids)
				if cached != 0 && objc.Send[uint64](cached, sel("count")) > 0 {
					p := cached.Send(sel("objectAtIndex:"), uint64(0))
					if p != 0 {
						pState := objc.Send[int64](p, sel("state"))
						pName := bmap.NormalizeAdvertisingName(goString(p.Send(sel("name"))))
						if pState == 2 || matchesAudioRouteName(pName, audioNames) {
							d.registerBLEPeripheral(p, pName, -45, nil, pState == 2, audioNames)
						}
					}
				}
			}
		}
	}

	// 3. On explicit user Rescan, if we already have a discovered Bose headset and aren't connected yet,
	// kick off connection immediately rather than forcing the user to tap the small top-bar pill.
	if manualTrigger {
		var candidate *PeerHeadset
		d.mu.Lock()
		if !d.isConnectingOrConnectedLocked() && len(d.peers) > 0 {
			list := make([]PeerHeadset, 0, len(d.peers))
			for _, p := range d.peers {
				list = append(list, p)
			}
			sortPeers(list)
			if d.spp == nil || !list[0].Sleeping {
				cp := list[0]
				candidate = &cp
			}
		}
		d.mu.Unlock()
		if candidate != nil {
			go d.Connect(*candidate)
			return
		}
	}

	// 4. Do not run an unfiltered BLE scan while a GATT connect handshake is actively in flight,
	// because scan + connect contention stalls iOS 2.4 GHz radio connection establishment for seconds.
	d.mu.Lock()
	busyConnecting := d.activePeriph != 0 && !d.bleReported
	if busyConnecting && !manualTrigger {
		d.mu.Unlock()
		return
	}
	d.scanGen++
	gen := d.scanGen
	d.mu.Unlock()

	d.setScanning(true)
	cm.Send(sel("scanForPeripheralsWithServices:options:"), uintptr(0), uintptr(0))
	time.AfterFunc(5*time.Second, func() {
		d.mu.Lock()
		stillCurrent := d.scanGen == gen
		d.mu.Unlock()
		if !stillCurrent {
			return
		}
		apple.OnMain(func() {
			cm.Send(sel("stopScan"))
		})
		d.setScanning(false)
	})
}

func (d *appleBTDriver) onDiscoverPeripheral(periph, advData, rssiObj objc.ID) {
	var advName string
	var bcast *bmap.BroadcastInfo
	hasFebe := false
	hasBoseMfg := false

	if advData != 0 {
		localName := advData.Send(sel("objectForKey:"), nsString("kCBAdvDataLocalName"))
		advName = goString(localName)
		mfg := advData.Send(sel("objectForKey:"), nsString("kCBAdvDataManufacturerData"))
		if raw := nsDataToBytes(mfg); len(raw) > 0 {
			if len(raw) >= 2 && raw[0] == 0x9E && raw[1] == 0x00 {
				hasBoseMfg = true
			}
			if info, ok := bmap.ParseManufacturerData(raw); ok {
				bcast = &info
			}
		}
		uuids := advData.Send(sel("objectForKey:"), nsString("kCBAdvDataServiceUUIDs"))
		if uuids != 0 {
			n := objc.Send[uint64](uuids, sel("count"))
			for i := uint64(0); i < n; i++ {
				u := uuids.Send(sel("objectAtIndex:"), i)
				us := strings.ToUpper(goString(u.Send(sel("UUIDString"))))
				if strings.Contains(us, "FEBE") {
					hasFebe = true
				}
			}
		}
	}
	pName := goString(periph.Send(sel("name")))
	if advName == "" {
		advName = pName
	}
	if !hasFebe && bcast == nil && !hasBoseMfg && !bmap.IsLikelyBoseName(advName) {
		return
	}
	rssi := -70
	if rssiObj != 0 {
		rssi = int(objc.Send[int64](rssiObj, sel("integerValue")))
	}
	d.registerBLEPeripheral(periph, advName, rssi, bcast, false, activePlatformBluetoothAudioNames())
}

func (d *appleBTDriver) registerBLEPeripheral(periph objc.ID, rawName string, rssi int, bcast *bmap.BroadcastInfo, systemConnected bool, audioNames []string) {
	if periph == 0 {
		return
	}
	idObj := periph.Send(sel("identifier"))
	if idObj == 0 {
		return
	}
	uuidStr := goString(idObj.Send(sel("UUIDString")))
	if uuidStr == "" {
		return
	}
	cleanName := bmap.NormalizeAdvertisingName(rawName)
	if cleanName == "" {
		cleanName = bmap.NormalizeAdvertisingName(goString(periph.Send(sel("name"))))
	}
	if cleanName == "" && bcast != nil && bcast.ProductID != 0 {
		if meta, ok := bmap.LookupProduct(bcast.ProductID); ok {
			cleanName = meta.OriginalName
		}
	}
	if cleanName == "" && len(audioNames) == 1 {
		cleanName = audioNames[0]
	}
	if cleanName == "" {
		cleanName = "Bose Headphones"
	}

	isIOS := d.spp == nil
	inClosedCase := bcast != nil && bcast.IsChargingCase && bcast.LeftInCase && bcast.RightInCase && !bcast.LidOpen
	routeMatched := matchesAudioRouteName(cleanName, audioNames)
	awake := systemConnected || routeMatched || (isIOS && !inClosedCase)

	periph.Send(sel("retain"))
	peer := PeerHeadset{
		ID:        "ble:" + uuidStr,
		Name:      cleanName,
		Address:   uuidStr,
		Transport: "BLE",
		Connected: systemConnected,
		Sleeping:  !awake,
		RSSI:      rssi,
		Broadcast: bcast,
	}

	var connectTarget *PeerHeadset
	d.mu.Lock()
	if prevP := d.seenPeriphs[peer.ID]; prevP != 0 && prevP != periph {
		prevP.Send(sel("release"))
	}
	d.seenPeriphs[peer.ID] = periph

	// On macOS, skip duplicate BLE pill if Classic SPP already lists the exact same headset name,
	// while still keeping seenPeriphs populated for automatic SPP->BLE fallback.
	dupSPP := false
	var fallbackSPPID string
	for id, existing := range d.peers {
		if existing.Transport == "SPP" && strings.EqualFold(existing.Name, cleanName) {
			dupSPP = true
			if d.wantBLEFallbackFor != "" && strings.EqualFold(d.wantBLEFallbackFor, cleanName) {
				fallbackSPPID = id
			}
			break
		}
	}
	if !dupSPP {
		if prev, ok := d.peers[peer.ID]; ok {
			if prev.Connected && (d.bleReported || systemConnected) {
				peer.Connected = true
				peer.Sleeping = false
			}
			if peer.Name == "Bose Headphones" && prev.Name != "" && prev.Name != "Bose Headphones" {
				peer.Name = prev.Name
			}
		}
		d.peers[peer.ID] = peer
	}

	switch {
	case fallbackSPPID != "":
		// macOS Classic SPP failed earlier and was waiting for BLE advertisement to complete fallback
		d.wantBLEFallbackFor = ""
		sppPeer := d.peers[fallbackSPPID]
		connectTarget = &sppPeer
	case !d.manualDisc && !dupSPP && !d.isConnectingOrConnectedLocked() && awake:
		cp := peer
		connectTarget = &cp
	case isIOS && !d.manualDisc && routeMatched && !d.bleReported && !d.activeMatch && d.activePeer != "" && d.activePeer != peer.ID:
		// Switch immediately to the headphone actively routed in iOS system audio if a background device advertised first
		cp := peer
		connectTarget = &cp
	}
	d.mu.Unlock()

	d.publishPeers()
	if connectTarget != nil {
		go d.Connect(*connectTarget)
	}
}

func (d *appleBTDriver) publishPeers() {
	d.mu.Lock()
	list := make([]PeerHeadset, 0, len(d.peers))
	var autoCandidate *PeerHeadset
	for _, p := range d.peers {
		list = append(list, p)
	}
	sortPeers(list)
	if !d.manualDisc && !d.isConnectingOrConnectedLocked() && len(list) > 0 && list[0].Connected {
		cp := list[0]
		autoCandidate = &cp
	}
	d.mu.Unlock()

	if d.cb.OnPeersChanged != nil {
		d.cb.OnPeersChanged(list)
	}
	if autoCandidate != nil {
		go d.Connect(*autoCandidate)
	}
}

func (d *appleBTDriver) UpdatePeerName(peerID string, name string) {
	clean := bmap.NormalizeAdvertisingName(name)
	if clean == "" {
		return
	}
	d.mu.Lock()
	p, ok := d.peers[peerID]
	if !ok || p.Name == clean {
		d.mu.Unlock()
		return
	}
	p.Name = clean
	d.peers[peerID] = p
	d.mu.Unlock()
	d.publishPeers()
}

func (d *appleBTDriver) Connect(peer PeerHeadset) {
	audioNames := activePlatformBluetoothAudioNames()
	matched := matchesAudioRouteName(peer.Name, audioNames)

	d.mu.Lock()
	d.manualDisc = false
	d.activePeer = peer.ID
	d.activeMatch = matched
	d.wantBLEFallbackFor = ""
	d.mu.Unlock()

	if d.cb.OnConnecting != nil {
		d.cb.OnConnecting(peer)
	}

	// On macOS, try Classic RFCOMM SPP first when an SPP address is selected
	if peer.Transport == "SPP" && d.spp != nil {
		if wire, err := d.spp.ConnectSPP(peer.Address); err == nil && wire != nil {
			d.mu.Lock()
			d.sppConnected = true
			d.scanGen++
			cm := d.central
			d.mu.Unlock()
			if cm != 0 {
				apple.OnMain(func() { cm.Send(sel("stopScan")) })
			}
			d.setScanning(false)
			d.markConnected(peer.ID, true)
			if d.cb.OnConnected != nil {
				d.cb.OnConnected(peer, wire)
			}
			return
		}
	}

	// Fallback or direct BLE connection
	d.mu.Lock()
	periph := d.seenPeriphs[peer.ID]
	if periph == 0 {
		for id, p := range d.peers {
			if strings.EqualFold(p.Name, peer.Name) && d.seenPeriphs[id] != 0 {
				periph = d.seenPeriphs[id]
				break
			}
		}
		if periph == 0 {
			for id, sp := range d.seenPeriphs {
				if sp == 0 {
					continue
				}
				nm := bmap.NormalizeAdvertisingName(goString(sp.Send(sel("name"))))
				if strings.EqualFold(nm, peer.Name) {
					periph = d.seenPeriphs[id]
					break
				}
			}
		}
	}
	cm := d.central
	del := d.delegateObj
	if cm == 0 || periph == 0 {
		if peer.Name != "" {
			d.wantBLEFallbackFor = peer.Name
		}
		d.activePeriph = 0
		d.mu.Unlock()
		if cm != 0 {
			apple.OnMain(func() {
				if objc.Send[int64](cm, sel("state")) == 5 {
					d.retrieveAndScanOnMain(cm, false)
				}
			})
		}
		return
	}

	prevPeriph := d.activePeriph
	d.connGen++
	cGen := d.connGen
	d.scanGen++
	d.bleConnected = false
	d.bleReported = false
	d.triedFullSvc = false
	d.triedFullChars = false
	d.triedPlainFallback = false
	d.activePeriph = periph
	d.secChar = 0
	d.plainChar = 0
	d.writeChar = 0
	d.maxPayload = 19
	d.mu.Unlock()

	d.setScanning(false)
	apple.OnMain(func() {
		// Always stop BLE scan before connectPeripheral: so iOS dedicates radio time to GATT handshake
		cm.Send(sel("stopScan"))
		if prevPeriph != 0 && prevPeriph != periph {
			cm.Send(sel("cancelPeripheralConnection:"), prevPeriph)
		}
		periph.Send(sel("setDelegate:"), del)
		cm.Send(sel("connectPeripheral:options:"), periph, uintptr(0))
	})

	// 5s connection watchdog so a stalled radio link never hangs indefinitely in Connecting state
	time.AfterFunc(5*time.Second, func() {
		d.mu.Lock()
		stalled := d.connGen == cGen && !d.bleReported && !d.sppConnected && !d.manualDisc
		if stalled {
			d.activePeer = ""
			d.activeMatch = false
			d.activePeriph = 0
			d.writeChar = 0
		}
		d.mu.Unlock()
		if !stalled {
			return
		}
		apple.OnMain(func() {
			cm.Send(sel("cancelPeripheralConnection:"), periph)
		})
		if d.cb.OnError != nil {
			d.cb.OnError("timeout", "ble_connect_watchdog_retry")
		}
		d.RefreshPeers()
	})
}

func (d *appleBTDriver) onDidConnectPeripheral(periph objc.ID) {
	d.mu.Lock()
	d.bleConnected = true
	d.triedFullSvc = false
	d.mu.Unlock()

	// Discover only FEBE service UUIDs first instead of enumerating all 10+ GATT services on the headset
	if svcs := febeServiceUUIDArray(); svcs != 0 {
		periph.Send(sel("discoverServices:"), svcs)
		return
	}
	periph.Send(sel("discoverServices:"), uintptr(0))
}

func (d *appleBTDriver) onDidDiscoverServices(periph, _ objc.ID) {
	svcs := periph.Send(sel("services"))
	if svcs != 0 {
		cnt := objc.Send[uint64](svcs, sel("count"))
		for i := uint64(0); i < cnt; i++ {
			svc := svcs.Send(sel("objectAtIndex:"), i)
			uuidStr := strings.ToUpper(goString(svc.Send(sel("UUID")).Send(sel("UUIDString"))))
			if strings.Contains(uuidStr, "FEBE") {
				if chars := febeCharUUIDArray(); chars != 0 {
					periph.Send(sel("discoverCharacteristics:forService:"), chars, svc)
				} else {
					periph.Send(sel("discoverCharacteristics:forService:"), uintptr(0), svc)
				}
				return
			}
		}
	}
	d.mu.Lock()
	shouldRetryAll := !d.triedFullSvc
	d.triedFullSvc = true
	d.mu.Unlock()
	if shouldRetryAll {
		periph.Send(sel("discoverServices:"), uintptr(0))
	}
}

func (d *appleBTDriver) onDidDiscoverCharacteristics(periph, svc, _ objc.ID) {
	chars := svc.Send(sel("characteristics"))
	var sec, plain objc.ID
	if chars != 0 {
		cnt := objc.Send[uint64](chars, sel("count"))
		for i := uint64(0); i < cnt; i++ {
			ch := chars.Send(sel("objectAtIndex:"), i)
			us := strings.ToUpper(goString(ch.Send(sel("UUID")).Send(sel("UUIDString"))))
			switch us {
			case charSecureStr:
				sec = ch
			case charPlainStr:
				plain = ch
			}
		}
	}
	if sec == 0 && plain == 0 {
		d.mu.Lock()
		retryAll := !d.triedFullChars
		d.triedFullChars = true
		d.mu.Unlock()
		if retryAll {
			periph.Send(sel("discoverCharacteristics:forService:"), uintptr(0), svc)
		} else {
			d.onBLEFail("bmap_characteristic_missing")
		}
		return
	}

	d.mu.Lock()
	d.secChar = sec
	d.plainChar = plain
	cGen := d.connGen
	d.mu.Unlock()

	chosen := sec
	armPlainFallback := sec != 0 && plain != 0
	if chosen == 0 {
		chosen = plain
	}
	d.subscribeCharacteristicOnMain(periph, chosen, cGen, armPlainFallback)
}

func (d *appleBTDriver) subscribeCharacteristicOnMain(periph, ch objc.ID, cGen uint64, armPlainFallback bool) {
	if periph == 0 || ch == 0 {
		return
	}
	props := objc.Send[uint64](ch, sel("properties"))
	// Match official Bose App writeType=WRITE_TYPE_DEFAULT (Write With Response = 0) whenever CBCharacteristicPropertyWrite (0x08) is supported.
	hasWriteWithResp := (props & 0x08) != 0
	noResp := !hasWriteWithResp && (props&0x04) != 0
	wType := int64(0)
	if noResp {
		wType = 1
	}
	maxWrite := int(objc.Send[uint64](periph, sel("maximumWriteValueLengthForType:"), wType))
	maxSeg := 19
	if maxWrite > 24 {
		maxSeg = maxWrite - 1
		if maxSeg > 240 {
			maxSeg = 240
		}
	}

	d.mu.Lock()
	d.writeChar = ch
	d.writeNoResp = noResp
	d.maxPayload = maxSeg
	plain := d.plainChar
	d.mu.Unlock()

	periph.Send(sel("setNotifyValue:forCharacteristic:"), true, ch)

	// If Secure characteristic stalls on iOS BLE SMP negotiation for >1.2s, fall back cleanly to Plain RWN characteristic
	if armPlainFallback && plain != 0 {
		time.AfterFunc(1200*time.Millisecond, func() {
			d.mu.Lock()
			needFallback := d.connGen == cGen && !d.bleReported && !d.triedPlainFallback && d.activePeriph == periph
			if needFallback {
				d.triedPlainFallback = true
			}
			d.mu.Unlock()
			if needFallback {
				apple.OnMain(func() {
					d.subscribeCharacteristicOnMain(periph, plain, cGen, false)
				})
			}
		})
	}
}

func (d *appleBTDriver) onDidUpdateNotificationState(periph, ch, errObj objc.ID) {
	if errObj != 0 {
		d.mu.Lock()
		canFallback := !d.bleReported && !d.triedPlainFallback && d.plainChar != 0 && ch != d.plainChar
		plain := d.plainChar
		cGen := d.connGen
		if canFallback {
			d.triedPlainFallback = true
		}
		d.mu.Unlock()

		if canFallback {
			d.subscribeCharacteristicOnMain(periph, plain, cGen, false)
			return
		}
		desc := goString(errObj.Send(sel("localizedDescription")))
		if desc == "" {
			desc = "notify_enable_failed"
		}
		d.onBLEFail(desc)
		return
	}
	d.onCharacteristicReady(periph, ch)
}

func (d *appleBTDriver) onCharacteristicReady(periph, _ objc.ID) {
	var uuidStr string
	if idObj := periph.Send(sel("identifier")); idObj != 0 {
		uuidStr = goString(idObj.Send(sel("UUIDString")))
	}
	if uuidStr != "" {
		saveLastBLEUUID(uuidStr)
	}

	d.mu.Lock()
	if d.bleReported {
		d.mu.Unlock()
		return
	}
	d.bleReported = true
	activeID := d.activePeer
	if activeID == "" && uuidStr != "" {
		activeID = "ble:" + uuidStr
		d.activePeer = activeID
	}
	peer := d.peers[activeID]
	if peer.Name == "" {
		nm := bmap.NormalizeAdvertisingName(goString(periph.Send(sel("name"))))
		if nm == "" {
			nm = "Bose Headphones"
		}
		peer = PeerHeadset{
			ID:        activeID,
			Name:      nm,
			Address:   uuidStr,
			Transport: "BLE",
			Connected: true,
		}
	}
	peer.Transport = "BLE"
	peer.Connected = true
	peer.Sleeping = false
	d.peers[activeID] = peer
	d.mu.Unlock()

	d.setScanning(false)
	d.markConnected(activeID, true)
	wire := &appleBLEWire{driver: d}
	if d.cb.OnConnected != nil {
		d.cb.OnConnected(peer, wire)
	}
}

func (d *appleBTDriver) writeBLEChunk(chunk []byte) error {
	d.mu.Lock()
	periph := d.activePeriph
	ch := d.writeChar
	noResp := d.writeNoResp
	d.mu.Unlock()
	if periph == 0 || ch == 0 {
		return errors.New("BLE characteristic unavailable")
	}
	cp := append([]byte(nil), chunk...)
	wType := int64(0) // CBCharacteristicWriteWithResponse
	if noResp {
		wType = 1 // CBCharacteristicWriteWithoutResponse
	}
	apple.OnMain(func() {
		data := bytesToNSData(cp)
		if data != 0 {
			periph.Send(sel("writeValue:forCharacteristic:type:"), data, ch, wType)
		}
	})
	return nil
}

func (d *appleBTDriver) onDidFailToConnect(_ objc.ID, errObj objc.ID) {
	reason := "connect_failed"
	if errObj != 0 {
		if s := goString(errObj.Send(sel("localizedDescription"))); s != "" {
			reason = s
		}
	}
	d.onBLEFail(reason)
}

func (d *appleBTDriver) onSPPDisconnected() {
	d.mu.Lock()
	id := d.activePeer
	d.sppConnected = false
	d.activePeer = ""
	d.activeMatch = false
	d.mu.Unlock()
	if id != "" {
		d.markConnected(id, false)
		if d.cb.OnDisconnected != nil {
			d.cb.OnDisconnected(id, "spp_closed")
		}
	}
}

func (d *appleBTDriver) onDidDisconnectPeripheral(periph objc.ID) {
	d.mu.Lock()
	if d.activePeriph != 0 && periph != 0 && d.activePeriph != periph {
		d.mu.Unlock()
		return
	}
	id := d.activePeer
	d.activePeer = ""
	d.activeMatch = false
	d.activePeriph = 0
	d.secChar = 0
	d.plainChar = 0
	d.writeChar = 0
	d.bleConnected = false
	d.bleReported = false
	d.mu.Unlock()

	if id != "" {
		d.markConnected(id, false)
		if d.cb.OnDisconnected != nil {
			d.cb.OnDisconnected(id, "ble_disconnected")
		}
	}
}

func (d *appleBTDriver) onBLEFail(reason string) {
	d.mu.Lock()
	id := d.activePeer
	p := d.activePeriph
	cm := d.central
	d.activePeer = ""
	d.activeMatch = false
	d.activePeriph = 0
	d.secChar = 0
	d.plainChar = 0
	d.writeChar = 0
	d.bleConnected = false
	d.bleReported = false
	d.mu.Unlock()

	if cm != 0 && p != 0 {
		apple.OnMain(func() {
			cm.Send(sel("cancelPeripheralConnection:"), p)
		})
	}
	if id != "" {
		d.markConnected(id, false)
	}
	if d.cb.OnError != nil {
		d.cb.OnError("connect", reason)
	}
}

func (d *appleBTDriver) markConnected(id string, connected bool) {
	isIOS := d.spp == nil
	d.mu.Lock()
	if p, ok := d.peers[id]; ok {
		p.Connected = connected
		if connected {
			p.Sleeping = false
		} else if !isIOS {
			p.Sleeping = true
		}
		d.peers[id] = p
	}
	d.mu.Unlock()
	d.publishPeers()
}

func (d *appleBTDriver) closeBLEOnly() {
	d.mu.Lock()
	cm := d.central
	p := d.activePeriph
	d.activePeriph = 0
	d.secChar = 0
	d.plainChar = 0
	d.writeChar = 0
	d.bleConnected = false
	d.bleReported = false
	d.mu.Unlock()
	if cm != 0 && p != 0 {
		apple.OnMain(func() {
			cm.Send(sel("cancelPeripheralConnection:"), p)
		})
	}
}

func (d *appleBTDriver) Disconnect() {
	d.mu.Lock()
	d.manualDisc = true
	d.sppConnected = false
	d.wantBLEFallbackFor = ""
	d.mu.Unlock()

	if d.spp != nil {
		d.spp.CloseSPP()
	}
	d.closeBLEOnly()
	d.mu.Lock()
	prev := d.activePeer
	d.activePeer = ""
	d.activeMatch = false
	d.mu.Unlock()
	if prev != "" {
		d.markConnected(prev, false)
	}
}

func (d *appleBTDriver) OpenSystemBluetoothSettings() {
	openPlatformBluetoothSettings()
}

func (d *appleBTDriver) NativeMountNode() any { return nil }

func (d *appleBTDriver) Stop() {
	d.Disconnect()
}
