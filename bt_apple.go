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
	febeUUIDApkStr = "0000FEBE-0000-0000-0000-000000000000"
	febeUUIDSigStr = "0000FEBE-0000-1000-8000-00805F9B34FB"
	charSecureStr  = "C65B8F2F-AEE2-4C89-B758-BC4892D6F2D8"
	charPlainStr   = "D417C028-9818-4354-99D1-2AC09D074591"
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
			Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, _ objc.ID, _ objc.ID) {
				if d := lookup(self); d != nil {
					d.onBLEFail("connect_failed")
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
			Fn: func(self objc.ID, _ objc.SEL, peripheral objc.ID, _ objc.ID) {
				if d := lookup(self); d != nil {
					d.onDidDiscoverServices(peripheral)
				}
			},
		},
		{
			Cmd: sel("peripheral:didDiscoverCharacteristicsForService:error:"),
			Fn: func(self objc.ID, _ objc.SEL, peripheral, service, _ objc.ID) {
				if d := lookup(self); d != nil {
					d.onDidDiscoverCharacteristics(peripheral, service)
				}
			},
		},
		{
			Cmd: sel("peripheral:didUpdateNotificationStateForCharacteristic:error:"),
			Fn: func(self objc.ID, _ objc.SEL, peripheral, characteristic, errObj objc.ID) {
				if d := lookup(self); d != nil && errObj == 0 {
					d.onCharacteristicReady(peripheral, characteristic)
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
	writeChar    objc.ID
	writeNoResp  bool
	bleReported  bool
	onRx         func([]byte)

	seenPeriphs map[string]objc.ID
	peers       map[string]PeerHeadset
	activePeer  string
	spp         macosSPPBridge
}

func newPlatformBTDriver(cb BTCallbacks) BTDriver {
	if isDemoModeEnabled() {
		waiting := strings.EqualFold(strings.TrimSpace(getenvDefault("BOSE_DEMO", "")), "waiting")
		return *newDemoBTDriver(cb, waiting)
	}
	d := &appleBTDriver{
		cb:          cb,
		seenPeriphs: make(map[string]objc.ID),
		peers:       make(map[string]PeerHeadset),
	}
	d.spp = newMacOSSPPBridge(d)
	return d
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
	// Enumerate Classic Bluetooth paired headsets on macOS immediately
	d.RefreshPeers()
	if !ensureCoreBluetooth() {
		return
	}
	apple.OnMain(func() {
		cls := registerCBDelegateClass()
		if cls == 0 {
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

func (d *appleBTDriver) RefreshPeers() {
	if d.spp != nil {
		for _, p := range d.spp.ListPairedBose() {
			d.mu.Lock()
			d.peers[p.ID] = p
			d.mu.Unlock()
		}
	}
	d.publishPeers()

	d.mu.Lock()
	cm := d.central
	d.mu.Unlock()
	if cm != 0 {
		apple.OnMain(func() {
			st := objc.Send[int64](cm, sel("state"))
			if st == 5 { // CBManagerStatePoweredOn
				d.retrieveAndScanOnMain(cm)
			}
		})
	}
}

func (d *appleBTDriver) onCentralStateUpdated(cm objc.ID) {
	st := objc.Send[int64](cm, sel("state"))
	if st == 5 {
		d.retrieveAndScanOnMain(cm)
	} else if st == 4 { // PoweredOff
		if d.cb.OnError != nil {
			d.cb.OnError("off", "bluetooth_powered_off")
		}
	} else if st == 3 { // Unauthorized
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

func (d *appleBTDriver) retrieveAndScanOnMain(cm objc.ID) {
	arrCls := objc.GetClass("NSMutableArray")
	if arrCls != 0 {
		svcs := objc.ID(arrCls).Send(sel("array"))
		svcs.Send(sel("addObject:"), cbUUID(febeUUIDSigStr))
		svcs.Send(sel("addObject:"), cbUUID(febeUUIDApkStr))
		known := cm.Send(sel("retrieveConnectedPeripheralsWithServices:"), svcs)
		if known != 0 {
			cnt := objc.Send[uint64](known, sel("count"))
			for i := uint64(0); i < cnt; i++ {
				p := known.Send(sel("objectAtIndex:"), i)
				d.registerBLEPeripheral(p, "", -45, nil, true)
			}
		}
	}
	cm.Send(sel("scanForPeripheralsWithServices:options:"), uintptr(0), uintptr(0))
	time.AfterFunc(6*time.Second, func() {
		apple.OnMain(func() {
			cm.Send(sel("stopScan"))
		})
	})
}

func (d *appleBTDriver) onDiscoverPeripheral(periph, advData, rssiObj objc.ID) {
	var advName string
	var bcast *bmap.BroadcastInfo
	hasFebe := false

	if advData != 0 {
		localName := advData.Send(sel("objectForKey:"), nsString("kCBAdvDataLocalName"))
		advName = goString(localName)
		mfg := advData.Send(sel("objectForKey:"), nsString("kCBAdvDataManufacturerData"))
		if raw := nsDataToBytes(mfg); len(raw) > 0 {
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
	if !hasFebe && bcast == nil && !bmap.IsLikelyBoseName(advName) {
		return
	}
	rssi := -70
	if rssiObj != 0 {
		rssi = int(objc.Send[int64](rssiObj, sel("integerValue")))
	}
	d.registerBLEPeripheral(periph, advName, rssi, bcast, false)
}

func (d *appleBTDriver) registerBLEPeripheral(periph objc.ID, rawName string, rssi int, bcast *bmap.BroadcastInfo, alreadyConnected bool) {
	if periph == 0 {
		return
	}
	idObj := periph.Send(sel("identifier"))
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
	if cleanName == "" {
		return
	}

	periph.Send(sel("retain"))
	peer := PeerHeadset{
		ID:        "ble:" + uuidStr,
		Name:      cleanName,
		Address:   uuidStr,
		Transport: "BLE",
		Connected: alreadyConnected,
		Sleeping:  !alreadyConnected,
		RSSI:      rssi,
		Broadcast: bcast,
	}

	var shouldAutoConnect bool
	d.mu.Lock()
	d.seenPeriphs[peer.ID] = periph
	// Skip duplicate BLE entry if macOS Classic SPP already lists the exact same headset name
	dupSPP := false
	for _, existing := range d.peers {
		if existing.Transport == "SPP" && strings.EqualFold(existing.Name, cleanName) {
			dupSPP = true
			break
		}
	}
	if !dupSPP {
		if prev, ok := d.peers[peer.ID]; ok && prev.Connected {
			peer.Connected = true
			peer.Sleeping = false
		}
		d.peers[peer.ID] = peer
	}
	if d.activePeer == "" && alreadyConnected && !dupSPP {
		shouldAutoConnect = true
	}
	d.mu.Unlock()

	d.publishPeers()
	if shouldAutoConnect {
		d.Connect(peer)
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
	if d.activePeer == "" && len(list) > 0 && list[0].Connected {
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

func (d *appleBTDriver) Connect(peer PeerHeadset) {
	d.mu.Lock()
	d.activePeer = peer.ID
	d.mu.Unlock()

	// On macOS, try Classic RFCOMM SPP first when an SPP address is selected
	if peer.Transport == "SPP" && d.spp != nil {
		if wire, err := d.spp.ConnectSPP(peer.Address); err == nil && wire != nil {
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
	}
	cm := d.central
	del := d.delegateObj
	d.bleReported = false
	d.activePeriph = periph
	d.writeChar = 0
	d.mu.Unlock()

	if cm == 0 || periph == 0 {
		d.RefreshPeers()
		return
	}
	apple.OnMain(func() {
		periph.Send(sel("setDelegate:"), del)
		cm.Send(sel("connectPeripheral:options:"), periph, uintptr(0))
	})
}

func (d *appleBTDriver) onDidConnectPeripheral(periph objc.ID) {
	periph.Send(sel("discoverServices:"), uintptr(0))
}

func (d *appleBTDriver) onDidDiscoverServices(periph objc.ID) {
	svcs := periph.Send(sel("services"))
	if svcs == 0 {
		return
	}
	cnt := objc.Send[uint64](svcs, sel("count"))
	for i := uint64(0); i < cnt; i++ {
		svc := svcs.Send(sel("objectAtIndex:"), i)
		uuidStr := strings.ToUpper(goString(svc.Send(sel("UUID")).Send(sel("UUIDString"))))
		if strings.Contains(uuidStr, "FEBE") {
			periph.Send(sel("discoverCharacteristics:forService:"), uintptr(0), svc)
			return
		}
	}
}

func (d *appleBTDriver) onDidDiscoverCharacteristics(periph, svc objc.ID) {
	chars := svc.Send(sel("characteristics"))
	if chars == 0 {
		return
	}
	cnt := objc.Send[uint64](chars, sel("count"))
	var chosen objc.ID
	for i := uint64(0); i < cnt; i++ {
		ch := chars.Send(sel("objectAtIndex:"), i)
		us := strings.ToUpper(goString(ch.Send(sel("UUID")).Send(sel("UUIDString"))))
		if us == charSecureStr {
			chosen = ch
			break
		}
		if us == charPlainStr {
			chosen = ch
		}
	}
	if chosen == 0 {
		return
	}
	props := objc.Send[uint64](chosen, sel("properties"))
	d.mu.Lock()
	d.writeChar = chosen
	d.writeNoResp = (props & 0x04) != 0 // CBCharacteristicPropertyWriteWithoutResponse
	d.mu.Unlock()
	periph.Send(sel("setNotifyValue:forCharacteristic:"), true, chosen)
}

func (d *appleBTDriver) onCharacteristicReady(periph, _ objc.ID) {
	d.mu.Lock()
	if d.bleReported {
		d.mu.Unlock()
		return
	}
	d.bleReported = true
	activeID := d.activePeer
	peer := d.peers[activeID]
	if peer.Name == "" {
		peer = PeerHeadset{
			ID:        activeID,
			Name:      bmap.NormalizeAdvertisingName(goString(periph.Send(sel("name")))),
			Transport: "BLE",
			Connected: true,
		}
	}
	peer.Transport = "BLE"
	peer.Connected = true
	peer.Sleeping = false
	d.mu.Unlock()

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

func (d *appleBTDriver) onDidDisconnectPeripheral(_ objc.ID) {
	d.mu.Lock()
	id := d.activePeer
	d.activePeriph = 0
	d.writeChar = 0
	d.bleReported = false
	d.mu.Unlock()

	d.markConnected(id, false)
	if id != "" && d.cb.OnDisconnected != nil {
		d.cb.OnDisconnected(id, "ble_disconnected")
	}
}

func (d *appleBTDriver) onBLEFail(reason string) {
	if d.cb.OnError != nil {
		d.cb.OnError("connect", reason)
	}
}

func (d *appleBTDriver) markConnected(id string, connected bool) {
	d.mu.Lock()
	if p, ok := d.peers[id]; ok {
		p.Connected = connected
		p.Sleeping = !connected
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
	d.writeChar = 0
	d.bleReported = false
	d.mu.Unlock()
	if cm != 0 && p != 0 {
		apple.OnMain(func() {
			cm.Send(sel("cancelPeripheralConnection:"), p)
		})
	}
}

func (d *appleBTDriver) Disconnect() {
	if d.spp != nil {
		d.spp.CloseSPP()
	}
	d.closeBLEOnly()
	d.mu.Lock()
	prev := d.activePeer
	d.activePeer = ""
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
