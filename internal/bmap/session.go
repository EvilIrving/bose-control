package bmap

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

const (
	MaxInFlight        = 4
	IdentifyTimeout    = 700 * time.Millisecond
	FastReadTimeout    = 500 * time.Millisecond
	bleWakeTimeout     = 1200 * time.Millisecond
	bleIdentifyTimeout = 1600 * time.Millisecond
	bleFastReadTimeout = 1400 * time.Millisecond
	RetryTimeout       = 1000 * time.Millisecond
	DetailTimeout      = 2000 * time.Millisecond
	WriteTimeout       = 2000 * time.Millisecond
	GraceWindow        = 2500 * time.Millisecond // AirSend v5 2.5s transient drop grace window
)

type LinkWire interface {
	Kind() string // "BLE" or "SPP"
	UseBLESegments() bool
	SendRaw(chunk []byte) error
	Close() error
}

type sizedLinkWire interface {
	MaxWritePayload() int
}

// DeviceState is an immutable UI snapshot emitted whenever the headphone reports or confirms state changes.
type DeviceState struct {
	Connected     bool
	Reconnecting  bool // True inside 2.5s grace window
	Ready         bool // True only after genuine valid BMAP response arrives
	TransportKind string

	ProductID    uint16
	Variant      uint8
	ProfileID    string
	Silhouette   SilhouetteKind
	IsEarbuds    bool
	Name         string
	OriginalName string
	Firmware     string
	Serial       string
	GUID         string

	// Battery
	HasBattery       bool
	MainBattery      int
	RemainingMinutes int // -1 if unknown
	LeftBattery      int // -1 if N/A
	RightBattery     int // -1 if N/A
	CaseBattery      int // -1 if N/A
	Charging         bool

	// Modes [31.x]
	HasModes        bool
	CurrentMode     uint8
	Modes           []ModeSlot
	CanCreateMode   bool
	FreeSlotIndex   int // -1 if full
	ModePersistence *bool

	// Noise Cancellation ([31.10] / [1.5] / [1.6])
	HasCNC       bool
	CncStep      int // 0..10
	CncTotal     int // 11
	AncEnabled   bool
	HasWindBlock bool
	WindBlock    bool
	HasAutoCNC   bool
	AutoCNC      bool
	HasAnr       bool  // QC35 4-mode
	AnrMode      uint8 // 0 Off, 1 High, 2 Wind, 3 Low

	// Spatial / Immersion [5.15] / [31.10]
	HasSpatial  bool
	SpatialMode uint8 // 0 Off, 1 Static, 2 Dynamic

	// Multipoint & Paired Audio Sources [1.10] + [4.4]/[4.5]
	HasMultipoint     bool
	MultipointEnabled bool
	HasSources        bool
	Sources           []PairedSource

	// Equalizer [1.7]
	HasEQ   bool
	EQBands []EQBand

	// Volume [5.5]
	HasVolume bool
	Volume    VolumeState

	// Preferences (Level 2)
	HasActionButton bool
	ActionButton    ActionButtonState
	HasTouchControl bool
	TouchEnabled    bool
	HasOnHead       bool
	OnHead          OnHeadState
	HasConversation bool
	ConversationOn  bool
	HasSidetone     bool
	Sidetone        SidetoneState
	HasVoicePrompts bool
	VoicePrompts    VoicePromptState
	HasStandby      bool
	StandbyMinutes  int
	ChirpActive     bool

	ProbeOKCount int
}

func EmptyDeviceState() DeviceState {
	return DeviceState{
		Silhouette:       SilhouetteOverEarUltra,
		RemainingMinutes: -1,
		LeftBattery:      -1,
		RightBattery:     -1,
		CaseBattery:      -1,
		FreeSlotIndex:    -1,
		CncTotal:         11,
	}
}

type pendingReq struct {
	key      string
	raw      []byte
	deadline time.Time
	replyCh  chan Packet
	errCh    chan error
}

// Session manages multiplexed BMAP request/response correlation, capability probing, and live state updates.
type Session struct {
	mu          sync.Mutex
	emitMu      sync.Mutex
	wire        LinkWire
	reassembler *Reassembler
	inFlight    map[string]*pendingReq
	queue       []*pendingReq
	closed      bool

	profile Profile
	state   DeviceState
	probe   *ProbeReport
	diag    *DiagLogger
	onState func(DeviceState)
}

func NewSession(wire LinkWire, initialName string, probe *ProbeReport, diag *DiagLogger, onState func(DeviceState)) *Session {
	if probe == nil {
		probe = NewProbeReport()
	}
	probe.Reset()
	st := EmptyDeviceState()
	st.Connected = true
	st.TransportKind = wire.Kind()
	st.Name = NormalizeAdvertisingName(initialName)
	st.Silhouette, st.IsEarbuds = InferSilhouetteByName(st.Name)
	st.ProfileID = DefaultProfile.ID

	return &Session{
		wire:        wire,
		reassembler: NewReassembler(),
		inFlight:    make(map[string]*pendingReq),
		profile:     DefaultProfile,
		state:       st,
		probe:       probe,
		diag:        diag,
		onState:     onState,
	}
}

func (s *Session) Close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	wire := s.wire
	errClosed := errors.New("session closed")
	for k, req := range s.inFlight {
		delete(s.inFlight, k)
		select {
		case req.errCh <- errClosed:
		default:
		}
	}
	for _, req := range s.queue {
		select {
		case req.errCh <- errClosed:
		default:
		}
	}
	s.queue = nil
	s.mu.Unlock()
	if wire != nil {
		_ = wire.Close()
	}
}

// OnRawChunk feeds incoming BLE notifications or SPP chunks into the reassembler & BMAP decoder.
func (s *Session) OnRawChunk(chunk []byte) {
	if len(chunk) == 0 {
		return
	}
	if s.diag != nil {
		s.diag.Log("G", "debug", "rx", fmt.Sprintf("%dB %s", len(chunk), Hex(chunk)))
	}
	s.mu.Lock()
	var assembled []byte
	if s.wire != nil && s.wire.UseBLESegments() {
		assembled = s.reassembler.Push(chunk)
	} else {
		assembled = chunk
	}
	s.mu.Unlock()
	if len(assembled) == 0 {
		return
	}
	pkts := DecodeAll(assembled)
	for _, pkt := range pkts {
		s.dispatchPacket(pkt)
	}
}

func (s *Session) dispatchPacket(pkt Packet) {
	if pkt.Op == OpProcessing {
		return
	}
	// Apply state mutation BEFORE waking waiting callers so Snapshot() is immediately up-to-date.
	if pkt.Op == OpStatus || pkt.Op == OpResult {
		s.applyPacketToState(pkt)
	}
	key := pkt.Key()
	s.mu.Lock()
	req, waiting := s.inFlight[key]
	if waiting {
		delete(s.inFlight, key)
		s.pumpQueueLocked()
	}
	s.mu.Unlock()

	if waiting {
		select {
		case req.replyCh <- pkt:
		default:
		}
	}
}

func (s *Session) pumpQueueLocked() {
	if s.closed || s.wire == nil {
		return
	}
	i := 0
	for i < len(s.queue) && len(s.inFlight) < MaxInFlight {
		req := s.queue[i]
		if _, busy := s.inFlight[req.key]; busy {
			i++
			continue
		}
		// Remove index i from queue
		s.queue = append(s.queue[:i], s.queue[i+1:]...)
		s.inFlight[req.key] = req
		go s.transmit(req)
	}
}

func (s *Session) transmit(req *pendingReq) {
	s.mu.Lock()
	wire := s.wire
	closed := s.closed
	s.mu.Unlock()
	if closed || wire == nil {
		return
	}
	var chunks [][]byte
	if wire.UseBLESegments() {
		maxSeg := 19
		if sw, ok := wire.(sizedLinkWire); ok && sw.MaxWritePayload() > 19 {
			maxSeg = sw.MaxWritePayload()
		}
		chunks = Segment(req.raw, maxSeg)
	} else {
		chunks = [][]byte{req.raw}
	}
	for _, c := range chunks {
		if s.diag != nil {
			s.diag.Log("G", "debug", "tx", fmt.Sprintf("%dB %s", len(c), Hex(c)))
		}
		if err := wire.SendRaw(c); err != nil {
			s.failReq(req.key, req, err)
			return
		}
	}
}

func (s *Session) failReq(key string, target *pendingReq, err error) {
	s.mu.Lock()
	cur, ok := s.inFlight[key]
	if ok && cur == target {
		delete(s.inFlight, key)
		s.pumpQueueLocked()
	}
	s.mu.Unlock()
	select {
	case target.errCh <- err:
	default:
	}
}

func (s *Session) Request(ctx context.Context, raw []byte, label string, timeout time.Duration) (Packet, error) {
	decoded := DecodeAll(raw)
	if len(decoded) == 0 {
		return Packet{}, errors.New("invalid outgoing BMAP packet")
	}
	key := decoded[0].Key()
	started := time.Now()
	req := &pendingReq{
		key:      key,
		raw:      raw,
		deadline: started.Add(timeout),
		replyCh:  make(chan Packet, 1),
		errCh:    make(chan error, 1),
	}

	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return Packet{}, errors.New("session closed")
	}
	s.queue = append(s.queue, req)
	s.pumpQueueLocked()
	s.mu.Unlock()

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case pkt := <-req.replyCh:
		elapsed := time.Since(started).Milliseconds()
		if pkt.Op == OpError {
			code := ExtractErrorCode(pkt.Payload)
			s.probe.Record(ProbeEntry{
				Key: key, Label: label, TxHex: Hex(raw), RxHex: Hex(pkt.Payload),
				Verdict: VerdictError, ErrorCode: &code, ElapsedMs: elapsed,
			})
			return Packet{}, &PacketError{Label: label, Code: code}
		}
		s.probe.Record(ProbeEntry{
			Key: key, Label: label, TxHex: Hex(raw), RxHex: Hex(pkt.Payload),
			Verdict: VerdictOK, ElapsedMs: elapsed,
		})
		return pkt, nil

	case err := <-req.errCh:
		elapsed := time.Since(started).Milliseconds()
		s.probe.Record(ProbeEntry{
			Key: key, Label: label, TxHex: Hex(raw),
			Verdict: VerdictTimeout, ElapsedMs: elapsed, Detail: err.Error(),
		})
		return Packet{}, err

	case <-timer.C:
		s.removeTimedOut(req)
		elapsed := time.Since(started).Milliseconds()
		s.probe.Record(ProbeEntry{
			Key: key, Label: label, TxHex: Hex(raw),
			Verdict: VerdictTimeout, ElapsedMs: elapsed, Detail: "timeout",
		})
		return Packet{}, fmt.Errorf("%s timeout after %v", label, timeout)

	case <-ctx.Done():
		s.removeTimedOut(req)
		return Packet{}, ctx.Err()
	}
}

func (s *Session) removeTimedOut(target *pendingReq) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if cur, ok := s.inFlight[target.key]; ok && cur == target {
		delete(s.inFlight, target.key)
		s.pumpQueueLocked()
		return
	}
	for i, q := range s.queue {
		if q == target {
			s.queue = append(s.queue[:i], s.queue[i+1:]...)
			return
		}
	}
}

func (s *Session) cloneStateLocked() DeviceState {
	snap := s.state
	if len(s.state.Modes) > 0 {
		snap.Modes = append([]ModeSlot(nil), s.state.Modes...)
	}
	if len(s.state.Sources) > 0 {
		snap.Sources = append([]PairedSource(nil), s.state.Sources...)
	}
	if len(s.state.EQBands) > 0 {
		snap.EQBands = append([]EQBand(nil), s.state.EQBands...)
	}
	return snap
}

func (s *Session) emitState() {
	okN, _, _, _ := s.probe.Counts()
	s.emitMu.Lock()
	defer s.emitMu.Unlock()
	s.mu.Lock()
	s.state.ProbeOKCount = okN
	snap := s.cloneStateLocked()
	cb := s.onState
	s.mu.Unlock()
	if cb != nil {
		cb(snap)
	}
}

func (s *Session) Snapshot() DeviceState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cloneStateLocked()
}

// Bootstrap runs the two-stage official capability probe:
// Stage 1: Identify [0.3] Product ID + [2.2] Battery + [1.2] Name in parallel (<= 700ms).
// Stage 2: Load profile-supported daily controls in parallel, then fetch slow hardware details & paired source names in background.
func (s *Session) Bootstrap(ctx context.Context) error {
	s.mu.Lock()
	isBLE := s.wire != nil && s.wire.Kind() == "BLE"
	s.mu.Unlock()

	idTimeout := IdentifyTimeout
	fastTimeout := FastReadTimeout
	if isBLE {
		idTimeout = bleIdentifyTimeout
		fastTimeout = bleFastReadTimeout
		// Official BLE session handshake: wake the headset BMAP processor with [0.1] BMAP Version first
		// (with 1 fast retry on BLE ATT startup lag) before bursting concurrent queries.
		if _, err := s.Request(ctx, Get(FBlockProductInfo, FuncBmapVersion), "bmapVersion", bleWakeTimeout); err != nil && ctx.Err() == nil {
			_, _ = s.Request(ctx, Get(FBlockProductInfo, FuncBmapVersion), "bmapVersionRetry", bleIdentifyTimeout)
		}
	}

	// Stage 1: Identify [0.3] ProductID, [2.2] Battery, [1.2] Name (and [0.1] BMAP Version on SPP)
	stage1Items := []struct {
		pkt   []byte
		label string
	}{
		{Get(FBlockProductInfo, FuncProductIDVariant), "productId"},
		{Get(FBlockStatus, FuncBatteryLevel), "battery"},
		{Get(FBlockSettings, FuncProductName), "productName"},
	}
	if !isBLE {
		stage1Items = append([]struct {
			pkt   []byte
			label string
		}{{Get(FBlockProductInfo, FuncBmapVersion), "bmapVersion"}}, stage1Items...)
	}
	var wg1 sync.WaitGroup
	for _, item := range stage1Items {
		it := item
		wg1.Add(1)
		go func() {
			defer wg1.Done()
			_, _ = s.Request(ctx, it.pkt, it.label, idTimeout)
		}()
	}
	wg1.Wait()

	// Stage 2: Profile is now locked from [0.3] (or DefaultProfile on unknown new models).
	s.mu.Lock()
	prof := s.profile
	s.mu.Unlock()

	type probeSpec struct {
		feature string
		pkt     []byte
		label   string
	}
	fastProbes := []probeSpec{
		{"audioSettings", Get(FBlockAudioModes, FuncAudioSettings), "audioSettings"},
		{"cnc", Get(FBlockSettings, FuncCnc), "cnc"},
		{"anr", Get(FBlockSettings, FuncAnr), "anr"},
		{"spatial", Get(FBlockAudioManagement, FuncSpatialAudioMode), "spatialMode"},
		{"eq", Get(FBlockSettings, FuncRangeControlEQ), "eq"},
		{"volume", Get(FBlockAudioManagement, FuncVolume), "volume"},
		{"multipoint", Get(FBlockSettings, FuncMultipoint), "multipoint"},
		{"multipoint", Get(FBlockDeviceManagement, FuncListDevices), "pairedSources"},
		{"modes", Get(FBlockAudioModes, FuncCurrentMode), "currentMode"},
		{"modes", Get(FBlockAudioModes, FuncModesPersistence), "modePersistence"},
		{"favorites", Get(FBlockAudioModes, FuncFavorites), "modeFavorites"},
		{"buttons", Get(FBlockSettings, FuncButtons), "actionButton"},
		{"touch", Get(FBlockSettings, FuncDisableCaptouch), "touchSurface"},
		{"onHead", Get(FBlockSettings, FuncOnHeadDetection), "onHeadDetect"},
		{"conversation", Get(FBlockSettings, FuncConversationMode), "conversationMode"},
		{"sidetone", Get(FBlockSettings, FuncSidetone), "sidetone"},
		{"voice", Get(FBlockSettings, FuncVoicePrompts), "voicePrompts"},
		{"standby", Get(FBlockSettings, FuncStandbyTimer), "standbyTimer"},
	}

	var wg2 sync.WaitGroup
	for _, sp := range fastProbes {
		spec := sp
		if !prof.Supports(spec.feature) {
			s.probe.Record(ProbeEntry{
				Key: DecodeAll(spec.pkt)[0].Key(), Label: spec.label,
				Verdict: VerdictSkipped, Detail: "skipped by profile " + prof.ID,
			})
			continue
		}
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			_, _ = s.Request(ctx, spec.pkt, spec.label, fastTimeout)
		}()
	}
	wg2.Wait()

	// Query Mode slots sequentially only if block 0x1F is supported
	if prof.Supports("modes") {
		slots := append([]uint8{}, prof.PresetSlots...)
		slots = append(slots, prof.EditableSlots...)
		for _, idx := range slots {
			if ctx.Err() != nil {
				break
			}
			_, err := s.Request(ctx, Get(FBlockAudioModes, FuncModeConfig, idx), fmt.Sprintf("modeSlot_%d", idx), fastTimeout)
			if err != nil {
				var pe *PacketError
				if errors.As(err, &pe) && (pe.Code == 3 || pe.Code == 4 || pe.Code == 5) {
					break
				}
			}
		}
	}

	s.mu.Lock()
	ready := s.state.Ready
	sources := append([]PairedSource(nil), s.state.Sources...)
	s.mu.Unlock()
	if !ready {
		return errors.New("connected device returned zero supported BMAP responses")
	}
	s.emitState()

	// Background Stage 3: Resolve paired source friendly names [4.5] + firmware/serial/GUID [0.5, 0.7, 0.12]
	go func() {
		for _, src := range sources {
			if ctx.Err() != nil {
				return
			}
			_, _ = s.Request(ctx, Get(FBlockDeviceManagement, FuncDeviceInfo, src.MAC[:]...), "sourceInfo", DetailTimeout)
		}
		for _, det := range []struct {
			pkt   []byte
			label string
		}{
			{Get(FBlockProductInfo, FuncFirmwareVersion), "firmware"},
			{Get(FBlockProductInfo, FuncSerialNumber), "serial"},
			{Get(FBlockProductInfo, FuncGUID), "guid"},
			{Get(FBlockProductInfo, FuncOriginalName), "originalName"},
		} {
			if ctx.Err() != nil {
				return
			}
			_, _ = s.Request(ctx, det.pkt, det.label, DetailTimeout)
		}
		s.emitState()
	}()
	return nil
}

func (s *Session) applyPacketToState(pkt Packet) {
	s.mu.Lock()
	changed := false

	switch pkt.FBlock {
	case FBlockProductInfo:
		switch pkt.Func {
		case FuncBmapVersion:
			if len(pkt.Payload) > 0 && !s.state.Ready {
				s.state.Ready = true
				changed = true
			}
		case FuncProductIDVariant:
			if pid, v, ok := ParseProductID(pkt.Payload); ok {
				s.state.ProductID = pid
				s.state.Variant = v
				s.profile = ProfileFor(pid)
				s.state.ProfileID = s.profile.ID
				s.state.IsEarbuds = s.profile.IsEarbuds
				if meta, found := LookupProduct(pid); found {
					s.state.Silhouette = meta.Silhouette
					s.state.IsEarbuds = s.state.IsEarbuds || meta.IsEarbuds
					if s.state.Name == "" {
						s.state.Name = meta.OriginalName
					}
				}
				s.state.Ready = true
				changed = true
			}
		case FuncFirmwareVersion:
			if fw := ParseCString(pkt.Payload); fw != "" {
				s.state.Firmware = fw
				changed = true
			}
		case FuncSerialNumber:
			if sn := ParseCString(pkt.Payload); sn != "" {
				s.state.Serial = sn
				changed = true
			}
		case FuncGUID:
			if g := ParseGUID(pkt.Payload); g != "" {
				s.state.GUID = g
				changed = true
			}
		case FuncOriginalName:
			if on := ParseCString(pkt.Payload); on != "" {
				s.state.OriginalName = on
				if s.state.Name == "" {
					s.state.Name = on
				}
				changed = true
			}
		}

	case FBlockStatus:
		switch pkt.Func {
		case FuncBatteryLevel:
			entries := ParseBattery(pkt.Payload)
			if len(entries) > 0 {
				s.state.HasBattery = true
				s.state.Ready = true
				for _, e := range entries {
					switch e.Component {
					case BatteryComponentMain, BatteryComponentBoth:
						s.state.MainBattery = e.Level
						if e.RemainingMinutes > 0 {
							s.state.RemainingMinutes = e.RemainingMinutes
						}
					case BatteryComponentLeft:
						s.state.LeftBattery = e.Level
						s.state.IsEarbuds = true
					case BatteryComponentRight:
						s.state.RightBattery = e.Level
						s.state.IsEarbuds = true
					case BatteryComponentCase:
						s.state.CaseBattery = e.Level
						s.state.IsEarbuds = true
					}
				}
				if s.state.MainBattery == 0 && (s.state.LeftBattery >= 0 || s.state.RightBattery >= 0) {
					switch {
					case s.state.LeftBattery >= 0 && s.state.RightBattery >= 0:
						if s.state.LeftBattery < s.state.RightBattery {
							s.state.MainBattery = s.state.LeftBattery
						} else {
							s.state.MainBattery = s.state.RightBattery
						}
					case s.state.LeftBattery >= 0:
						s.state.MainBattery = s.state.LeftBattery
					case s.state.RightBattery >= 0:
						s.state.MainBattery = s.state.RightBattery
					}
				}
				changed = true
			}
		case FuncChargerDetect:
			if len(pkt.Payload) > 0 {
				s.state.Charging = pkt.Payload[0] == 1
				changed = true
			}
		}

	case FBlockSettings:
		switch pkt.Func {
		case FuncProductName:
			if nm := ParseCString(pkt.Payload); nm != "" {
				s.state.Name = nm
				s.state.Ready = true
				changed = true
			}
		case FuncCnc:
			if cnc, ok := ParseCnc(pkt.Payload); ok {
				s.state.HasCNC = true
				s.state.CncTotal = cnc.TotalSteps
				s.state.CncStep = cnc.CurrentStep
				s.state.AncEnabled = cnc.Enabled
				s.state.Ready = true
				changed = true
			}
		case FuncAnr:
			if anr, ok := ParseAnr(pkt.Payload); ok {
				s.state.HasAnr = true
				s.state.AnrMode = anr.Mode
				s.state.Ready = true
				changed = true
			}
		case FuncRangeControlEQ:
			if bands := ParseEQ(pkt.Payload); len(bands) > 0 {
				s.state.HasEQ = true
				s.state.EQBands = bands
				s.state.Ready = true
				changed = true
			}
		case FuncButtons:
			if btn, ok := ParseActionButton(pkt.Payload); ok {
				s.state.HasActionButton = true
				s.state.ActionButton = btn
				changed = true
			}
		case FuncMultipoint:
			if mp, ok := ParseMultipoint(pkt.Payload); ok && mp.Supported {
				s.state.HasMultipoint = true
				s.state.MultipointEnabled = mp.Enabled
				changed = true
			}
		case FuncSidetone:
			if st, ok := ParseSidetone(pkt.Payload); ok {
				s.state.HasSidetone = true
				s.state.Sidetone = st
				changed = true
			}
		case FuncConversationMode:
			if len(pkt.Payload) > 0 {
				s.state.HasConversation = true
				s.state.ConversationOn = pkt.Payload[0] != 0
				changed = true
			}
		case FuncOnHeadDetection:
			if oh, ok := ParseOnHead(pkt.Payload); ok {
				s.state.HasOnHead = true
				s.state.OnHead = oh
				changed = true
			}
		case FuncDisableCaptouch:
			if len(pkt.Payload) > 0 {
				s.state.HasTouchControl = true
				s.state.TouchEnabled = pkt.Payload[0] == 0 // Wire 1 = disabled, UI inverted!
				changed = true
			}
		case FuncVoicePrompts:
			if vp, ok := ParseVoicePrompts(pkt.Payload); ok {
				s.state.HasVoicePrompts = true
				s.state.VoicePrompts = vp
				changed = true
			}
		case FuncStandbyTimer:
			if mins, _, ok := ParseStandbyMinutes(pkt.Payload); ok {
				s.state.HasStandby = true
				s.state.StandbyMinutes = mins
				changed = true
			}
		}

	case FBlockDeviceManagement:
		switch pkt.Func {
		case FuncListDevices:
			list := ParseDeviceList(pkt.Payload)
			if len(list) > 0 {
				// Preserve already-resolved names if MAC matches
				existing := make(map[string]string, len(s.state.Sources))
				for _, prev := range s.state.Sources {
					if prev.Name != "" {
						existing[prev.MACString] = prev.Name
					}
				}
				for i := range list {
					if nm := existing[list[i].MACString]; nm != "" {
						list[i].Name = nm
					} else {
						list[i].Name = list[i].MACString
					}
				}
				s.state.HasSources = true
				s.state.Sources = list
				changed = true
			}
		case FuncDeviceInfo:
			if mac, name, conn, ok := ParseDeviceInfo(pkt.Payload); ok {
				macStr := FormatMAC(mac)
				for i := range s.state.Sources {
					if s.state.Sources[i].MACString == macStr {
						if name != "" {
							s.state.Sources[i].Name = name
						}
						s.state.Sources[i].Connected = conn
						changed = true
					}
				}
			}
		}

	case FBlockAudioManagement:
		switch pkt.Func {
		case FuncVolume:
			if vol, ok := ParseVolume(pkt.Payload); ok {
				s.state.HasVolume = true
				s.state.Volume = vol
				s.state.Ready = true
				changed = true
			}
		case FuncSpatialAudioMode:
			if len(pkt.Payload) > 0 {
				s.state.HasSpatial = true
				s.state.SpatialMode = pkt.Payload[0]
				changed = true
			}
		}

	case FBlockAudioModes:
		switch pkt.Func {
		case FuncCurrentMode:
			if len(pkt.Payload) > 0 {
				s.state.CurrentMode = pkt.Payload[0]
				s.state.HasModes = true
				s.state.Ready = true
				changed = true
			}
		case FuncModesPersistence:
			if len(pkt.Payload) > 0 {
				v := pkt.Payload[0] != 0
				s.state.ModePersistence = &v
				changed = true
			}
		case FuncAudioSettings:
			if as, ok := ParseAudioSettings(pkt.Payload); ok {
				if s.profile.Supports("cnc") {
					s.state.HasCNC = true
					s.state.CncStep = as.CncLevel
					s.state.AncEnabled = as.AncEnabled
					s.state.HasWindBlock = true
					s.state.WindBlock = as.WindBlock
					s.state.HasAutoCNC = true
					s.state.AutoCNC = as.AutoCNC
				}
				s.state.HasSpatial = true
				s.state.SpatialMode = as.Spatial
				s.state.Ready = true
				changed = true
			}
		case FuncModeConfig:
			if slot, ok := ParseModeConfig(pkt.Payload, s.profile.WindOffset); ok {
				found := false
				for i := range s.state.Modes {
					if s.state.Modes[i].Index == slot.Index {
						s.state.Modes[i] = slot
						found = true
						break
					}
				}
				if !found {
					s.state.Modes = append(s.state.Modes, slot)
					sort.Slice(s.state.Modes, func(i, j int) bool { return s.state.Modes[i].Index < s.state.Modes[j].Index })
				}
				s.recomputeModeAvailabilityLocked()
				s.state.HasModes = true
				s.state.Ready = true
				changed = true
			}
		case FuncFavorites:
			_, favs := ParseFavorites(pkt.Payload)
			for i := range s.state.Modes {
				s.state.Modes[i].Favorite = favs[s.state.Modes[i].Index]
			}
			changed = true
		}
	}
	s.mu.Unlock()
	if changed {
		s.emitState()
	}
}

func (s *Session) recomputeModeAvailabilityLocked() {
	s.state.FreeSlotIndex = -1
	s.state.CanCreateMode = false
	if s.profile.ModeWriteLen == 0 {
		return
	}
	for _, m := range s.state.Modes {
		if m.Editable && !m.Usable() {
			s.state.FreeSlotIndex = int(m.Index)
			s.state.CanCreateMode = true
			return
		}
	}
}

// High-frequency 1st-level write actions (all verify reply before confirming state!)

func (s *Session) SwitchMode(ctx context.Context, modeIndex uint8) error {
	_, err := s.Request(ctx, Start(FBlockAudioModes, FuncCurrentMode, modeIndex, 0), "switchMode", WriteTimeout)
	if err == nil {
		// Re-read live AudioSettings & Mode so CNC/Spatial stay synced to the new mode
		_, _ = s.Request(ctx, Get(FBlockAudioModes, FuncCurrentMode), "readCurrentMode", FastReadTimeout)
		if s.profile.HasAudioSetting {
			_, _ = s.Request(ctx, Get(FBlockAudioModes, FuncAudioSettings), "readAudioSettings", FastReadTimeout)
		}
	}
	return err
}

func (s *Session) SetNoiseLevel(ctx context.Context, step int, windBlock bool) error {
	if step < 0 {
		step = 0
	}
	if step > 10 {
		step = 10
	}
	s.mu.Lock()
	paths := s.profile.CncPaths
	curSpatial := s.state.SpatialMode
	curAuto := s.state.AutoCNC
	s.mu.Unlock()

	for _, p := range paths {
		switch p {
		case CncViaAudioSettings:
			as := AudioSettingsState{
				CncLevel:   step,
				AutoCNC:    curAuto,
				Spatial:    curSpatial,
				WindBlock:  windBlock,
				AncEnabled: true,
			}
			if _, err := s.Request(ctx, SetGet(FBlockAudioModes, FuncAudioSettings, as.Payload()...), "setAudioSettingsCNC", WriteTimeout); err == nil {
				return nil
			}
		case CncViaDirect:
			if _, err := s.Request(ctx, SetGet(FBlockSettings, FuncCnc, CncPayload(step, true)...), "setDirectCNC", WriteTimeout); err == nil {
				return nil
			}
		}
	}
	return errors.New("noise level adjustment unsupported on this headset")
}

func (s *Session) SetAnrMode(ctx context.Context, mode uint8) error {
	_, err := s.Request(ctx, SetGet(FBlockSettings, FuncAnr, mode), "setAnr", WriteTimeout)
	return err
}

func (s *Session) SetSpatialMode(ctx context.Context, spatial uint8) error {
	s.mu.Lock()
	hasAS := s.profile.HasAudioSetting
	as := AudioSettingsState{
		CncLevel:   s.state.CncStep,
		AutoCNC:    s.state.AutoCNC,
		Spatial:    spatial,
		WindBlock:  s.state.WindBlock,
		AncEnabled: s.state.AncEnabled || true,
	}
	s.mu.Unlock()
	if hasAS {
		if _, err := s.Request(ctx, SetGet(FBlockAudioModes, FuncAudioSettings, as.Payload()...), "setAudioSettingsSpatial", WriteTimeout); err == nil {
			return nil
		}
	}
	_, err := s.Request(ctx, SetGet(FBlockAudioManagement, FuncSpatialAudioMode, spatial), "setSpatialMode", WriteTimeout)
	return err
}

func (s *Session) TogglePairedSource(ctx context.Context, mac [6]byte, connect bool) error {
	fn := FuncConnectDevice
	lbl := "connectSource"
	if !connect {
		fn = FuncDisconnectDevice
		lbl = "disconnectSource"
	}
	if _, err := s.Request(ctx, Start(FBlockDeviceManagement, fn, mac[:]...), lbl, WriteTimeout); err != nil {
		return err
	}
	_, _ = s.Request(ctx, Get(FBlockDeviceManagement, FuncListDevices), "refreshSources", FastReadTimeout)
	return nil
}

func (s *Session) StartPairingMode(ctx context.Context) error {
	_, err := s.Request(ctx, Start(FBlockDeviceManagement, FuncPairingMode, 1), "startPairing", WriteTimeout)
	return err
}

func (s *Session) SetEQBand(ctx context.Context, bandID uint8, step int) error {
	_, err := s.Request(ctx, SetGet(FBlockSettings, FuncRangeControlEQ, EncodeEQBand(bandID, step)...), "setEQBand", WriteTimeout)
	return err
}

func (s *Session) ApplyEQPreset(ctx context.Context, bass, mid, treble int) error {
	for _, pair := range []struct {
		id  uint8
		val int
	}{
		{EQBandBass, bass},
		{EQBandMid, mid},
		{EQBandTreble, treble},
	} {
		if err := s.SetEQBand(ctx, pair.id, pair.val); err != nil {
			return err
		}
	}
	return nil
}

func (s *Session) SetVolumePercent(ctx context.Context, pct int) error {
	s.mu.Lock()
	maxV := s.state.Volume.Max
	s.mu.Unlock()
	if maxV <= 0 {
		maxV = 32
	}
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	target := (pct*maxV + 50) / 100
	_, err := s.Request(ctx, SetGet(FBlockAudioManagement, FuncVolume, uint8(target)), "setVolume", WriteTimeout)
	return err
}

func (s *Session) SaveCustomMode(ctx context.Context, slot ModeSlot, inButtonLoop bool) error {
	s.mu.Lock()
	wLen := s.profile.ModeWriteLen
	modes := append([]ModeSlot(nil), s.state.Modes...)
	s.mu.Unlock()
	if wLen == 0 {
		return errors.New("custom modes not editable on this headset")
	}
	payload := EncodeModeConfig(slot, wLen)
	if _, err := s.Request(ctx, SetGet(FBlockAudioModes, FuncModeConfig, payload...), "saveModeConfig", WriteTimeout); err != nil {
		return err
	}
	favMap := make(map[uint8]bool)
	maxIdx := int(slot.Index) + 1
	for _, m := range modes {
		if int(m.Index)+1 > maxIdx {
			maxIdx = int(m.Index) + 1
		}
		if m.Favorite {
			favMap[m.Index] = true
		}
	}
	favMap[slot.Index] = inButtonLoop
	_, _ = s.Request(ctx, SetGet(FBlockAudioModes, FuncFavorites, EncodeFavorites(maxIdx, favMap)...), "saveModeFavorites", WriteTimeout)
	return s.SwitchMode(ctx, slot.Index)
}

func (s *Session) DeleteCustomMode(ctx context.Context, index uint8) error {
	empty := ModeSlot{Index: index, PromptID: 0, Name: "None", CncLevel: 0}
	s.mu.Lock()
	wLen := s.profile.ModeWriteLen
	s.mu.Unlock()
	if wLen == 0 {
		return nil
	}
	if _, err := s.Request(ctx, SetGet(FBlockAudioModes, FuncModeConfig, EncodeModeConfig(empty, wLen)...), "deleteModeConfig", WriteTimeout); err != nil {
		return err
	}
	return s.SwitchMode(ctx, 0)
}

// Level 2 preference setters

func (s *Session) SetShortcutAction(ctx context.Context, action uint8) error {
	s.mu.Lock()
	cur := s.state.ActionButton
	s.mu.Unlock()
	_, err := s.Request(ctx, SetGet(FBlockSettings, FuncButtons, EncodeActionButton(cur.ButtonID, cur.EventType, action)...), "setShortcut", WriteTimeout)
	return err
}

func (s *Session) SetTouchSurface(ctx context.Context, enabled bool) error {
	disabledByte := uint8(1)
	if enabled {
		disabledByte = 0
	}
	_, err := s.Request(ctx, SetGet(FBlockSettings, FuncDisableCaptouch, disabledByte), "setTouchSurface", WriteTimeout)
	return err
}

func (s *Session) SetModePersistence(ctx context.Context, on bool) error {
	v := uint8(0)
	if on {
		v = 1
	}
	_, err := s.Request(ctx, SetGet(FBlockAudioModes, FuncModesPersistence, v), "setModePersistence", WriteTimeout)
	return err
}

func (s *Session) SetMultipoint(ctx context.Context, on bool) error {
	v := uint8(0)
	if on {
		v = 1
	}
	_, err := s.Request(ctx, SetGet(FBlockSettings, FuncMultipoint, v), "setMultipoint", WriteTimeout)
	return err
}

func (s *Session) SetOnHeadFlags(ctx context.Context, autoPlay, autoAnswer, autoTrans bool) error {
	s.mu.Lock()
	next := s.state.OnHead
	s.mu.Unlock()
	next.Enabled = autoPlay || autoAnswer || autoTrans
	next.AutoPlay = autoPlay
	next.AutoAnswer = autoAnswer
	next.AutoTransparency = autoTrans
	_, err := s.Request(ctx, SetGet(FBlockSettings, FuncOnHeadDetection, next.Payload()...), "setOnHead", WriteTimeout)
	return err
}

func (s *Session) SetConversationMode(ctx context.Context, on bool) error {
	v := uint8(0)
	if on {
		v = 1
	}
	_, err := s.Request(ctx, SetGet(FBlockSettings, FuncConversationMode, v), "setConversation", WriteTimeout)
	return err
}

func (s *Session) SetSidetone(ctx context.Context, mode uint8) error {
	_, err := s.Request(ctx, SetGet(FBlockSettings, FuncSidetone, EncodeSidetone(mode)...), "setSidetone", WriteTimeout)
	return err
}

func (s *Session) SetVoicePrompt(ctx context.Context, enabled bool, langID uint8) error {
	s.mu.Lock()
	vp := s.state.VoicePrompts
	s.mu.Unlock()
	vp.Enabled = enabled
	vp.LanguageID = langID
	_, err := s.Request(ctx, SetGet(FBlockSettings, FuncVoicePrompts, vp.Payload()...), "setVoicePrompts", WriteTimeout)
	return err
}

func (s *Session) SetStandbyTimer(ctx context.Context, minutes int) error {
	_, err := s.Request(ctx, SetGet(FBlockSettings, FuncStandbyTimer, EncodeStandbyMinutes(minutes)...), "setStandby", WriteTimeout)
	return err
}

func (s *Session) SetProductName(ctx context.Context, name string) error {
	payload := EncodeNamePayload(name)
	if len(payload) == 0 {
		return errors.New("empty name")
	}
	_, err := s.Request(ctx, SetGet(FBlockSettings, FuncProductName, payload...), "renameHeadset", WriteTimeout)
	return err
}

func (s *Session) TriggerChirp(ctx context.Context, start bool) error {
	v := uint8(0)
	if start {
		v = 1
	}
	_, err := s.Request(ctx, Start(FBlockControl, FuncChirp, v), "findChirp", WriteTimeout)
	if err == nil {
		s.mu.Lock()
		s.state.ChirpActive = start
		s.mu.Unlock()
		s.emitState()
	}
	return err
}
