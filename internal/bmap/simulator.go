package bmap

import (
	"bytes"
	"encoding/binary"
	"sync"
)

type SimPreset string

const (
	SimPresetUltra2       SimPreset = "ultra2"
	SimPresetUltraEarbuds SimPreset = "ultra2-earbuds"
	SimPresetUltraOpen    SimPreset = "ultra-open"
	SimPresetQC35         SimPreset = "qc35"
)

// SimulatedHeadset implements LinkWire with genuine BMAP wire framing (including BLE 19B segmentation)
// for deterministic unit testing and explicit BOSE_DEMO visual verification.
type SimulatedHeadset struct {
	mu          sync.Mutex
	preset      SimPreset
	reassembler *Reassembler
	onRx        func([]byte)

	productID   uint16
	name        string
	firmware    string
	serial      string
	cncStep     int
	windBlock   bool
	autoCNC     bool
	spatial     uint8
	anrMode     uint8
	currentMode uint8
	persistMode bool
	multipoint  bool
	touchOn     bool
	onHead      OnHeadState
	convOn      bool
	sidetone    uint8
	voiceLang   uint8
	voiceOn     bool
	standbyMins int
	shortcut    uint8
	volume      int
	eq          [3]int
	modes       map[uint8]ModeSlot
	sources     []PairedSource
}

func NewSimulatedHeadset(preset SimPreset) *SimulatedHeadset {
	s := &SimulatedHeadset{
		preset:      preset,
		reassembler: NewWriteReassembler(),
		productID:   0x4082,
		name:        "Bose QC Ultra 2",
		firmware:    "8.2.20+g34cf029",
		serial:      "084721Z4190042AE",
		cncStep:     8,
		windBlock:   true,
		spatial:     SpatialStatic,
		anrMode:     AnrHigh,
		currentMode: 0,
		persistMode: true,
		multipoint:  true,
		touchOn:     true,
		onHead: OnHeadState{
			Enabled: true, SupportsAutoPlay: true, SupportsAutoAnswer: true,
			SupportsAutoTrans: preset == SimPresetUltraEarbuds,
			AutoPlay:          true, AutoAnswer: false, AutoTransparency: preset == SimPresetUltraEarbuds,
		},
		sidetone:    SidetoneMedium,
		voiceLang:   8, // Mandarin
		voiceOn:     true,
		standbyMins: 60,
		shortcut:    ActionAnr,
		volume:      20, // ~63% of 32
		eq:          [3]int{4, 0, 2},
		modes:       make(map[uint8]ModeSlot),
		sources: []PairedSource{
			{MAC: [6]byte{0xAC, 0xDE, 0x48, 0x11, 0x22, 0x01}, MACString: "AC:DE:48:11:22:01", Name: "MacBook Pro", Connected: true},
			{MAC: [6]byte{0xAC, 0xDE, 0x48, 0x11, 0x22, 0x02}, MACString: "AC:DE:48:11:22:02", Name: "iPhone", Connected: true},
			{MAC: [6]byte{0xAC, 0xDE, 0x48, 0x11, 0x22, 0x03}, MACString: "AC:DE:48:11:22:03", Name: "iPad mini", Connected: false},
		},
	}

	switch preset {
	case SimPresetUltraEarbuds:
		s.productID = 0x4062
		s.name = "QC Ultra Earbuds"
	case SimPresetUltraOpen:
		s.productID = 0x4068
		s.name = "Ultra Open Earbuds"
	case SimPresetQC35:
		s.productID = 0x400C
		s.name = "Bose QC35 II"
		s.firmware = "4.8.1"
	}

	wbT, wbF := true, false
	ancT := true
	spOff, spStat := uint8(0), uint8(1)
	s.modes[0] = ModeSlot{Index: 0, PromptID: 1, Editable: false, Configured: true, Favorite: true, Name: "Quiet", CncLevel: 10, SpatialMode: &spOff, WindBlock: &wbT, AncToggle: &ancT}
	s.modes[1] = ModeSlot{Index: 1, PromptID: 2, Editable: false, Configured: true, Favorite: true, Name: "Aware", CncLevel: 0, SpatialMode: &spOff, WindBlock: &wbF, AncToggle: &ancT}
	s.modes[2] = ModeSlot{Index: 2, PromptID: 34, Editable: false, Configured: true, Favorite: true, Name: "Immersion", CncLevel: 10, SpatialMode: &spStat, WindBlock: &wbF, AncToggle: &ancT}
	s.modes[4] = ModeSlot{Index: 4, PromptID: 13, Editable: true, Configured: true, Favorite: true, Name: "专注", CncLevel: 8, SpatialMode: &spStat, WindBlock: &wbT, AncToggle: &ancT}
	for idx := uint8(5); idx <= 10; idx++ {
		s.modes[idx] = ModeSlot{Index: idx, Editable: true, Configured: false, Name: "None"}
	}
	return s
}

func (s *SimulatedHeadset) Attach(onRx func([]byte)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onRx = onRx
}

func (s *SimulatedHeadset) Kind() string         { return "BLE" }
func (s *SimulatedHeadset) UseBLESegments() bool { return true }
func (s *SimulatedHeadset) Close() error         { return nil }

func (s *SimulatedHeadset) SendRaw(chunk []byte) error {
	s.mu.Lock()
	assembled := s.reassembler.Push(chunk)
	if len(assembled) == 0 {
		s.mu.Unlock()
		return nil
	}
	pkts := DecodeAll(assembled)
	var replies [][]byte
	for _, pkt := range pkts {
		if rep := s.handlePacketLocked(pkt); len(rep) > 0 {
			replies = append(replies, rep)
		}
	}
	cb := s.onRx
	s.mu.Unlock()

	if cb != nil {
		for _, rep := range replies {
			// Deliver asynchronously on a goroutine just like a real GATT notification callback
			r := rep
			go cb(r)
		}
	}
	return nil
}

func (s *SimulatedHeadset) replyStatus(pkt Packet, payload ...byte) []byte {
	return Encode(pkt.FBlock, pkt.Func, OpStatus, payload...)
}

func (s *SimulatedHeadset) replyResult(pkt Packet, payload ...byte) []byte {
	return Encode(pkt.FBlock, pkt.Func, OpResult, payload...)
}

func (s *SimulatedHeadset) replyError(pkt Packet, code uint8) []byte {
	return Encode(pkt.FBlock, pkt.Func, OpError, code)
}

func (s *SimulatedHeadset) handlePacketLocked(pkt Packet) []byte {
	switch pkt.FBlock {
	case FBlockProductInfo:
		switch pkt.Func {
		case FuncBmapVersion:
			return s.replyStatus(pkt, []byte("1.2.0")...)
		case FuncProductIDVariant:
			var buf [3]byte
			binary.BigEndian.PutUint16(buf[:2], s.productID)
			buf[2] = 1
			return s.replyStatus(pkt, buf[:]...)
		case FuncFirmwareVersion:
			return s.replyStatus(pkt, []byte(s.firmware)...)
		case FuncSerialNumber:
			return s.replyStatus(pkt, []byte(s.serial)...)
		case FuncOriginalName:
			return s.replyStatus(pkt, []byte(s.name)...)
		case FuncGUID:
			return s.replyStatus(pkt, 0x68, 0x27, 0x71, 0x42, 0x00, 0x01, 0x40, 0x82, 0x99, 0x00, 0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF)
		}

	case FBlockStatus:
		switch pkt.Func {
		case FuncBatteryLevel:
			if s.preset == SimPresetUltraEarbuds || s.preset == SimPresetUltraOpen {
				return s.replyStatus(pkt,
					90, 0xFF, 0xFF, BatteryComponentLeft,
					88, 0xFF, 0xFF, BatteryComponentRight,
					100, 0xFF, 0xFF, BatteryComponentCase,
				)
			}
			// 90%, 1260 mins (21h), Main component
			return s.replyStatus(pkt, 90, 0x04, 0xEC, BatteryComponentMain)
		}

	case FBlockSettings:
		switch pkt.Func {
		case FuncProductName:
			if pkt.Op == OpSetGet && len(pkt.Payload) > 0 {
				s.name = ParseCString(pkt.Payload)
			}
			return s.replyStatus(pkt, []byte(s.name)...)
		case FuncCnc:
			if s.preset == SimPresetUltraOpen || s.preset == SimPresetQC35 {
				return s.replyError(pkt, 4)
			}
			if pkt.Op == OpSetGet && len(pkt.Payload) >= 2 {
				s.cncStep = int(pkt.Payload[0])
			}
			return s.replyStatus(pkt, 11, uint8(s.cncStep), 0x01)
		case FuncAnr:
			if s.preset != SimPresetQC35 {
				return s.replyError(pkt, 4)
			}
			if pkt.Op == OpSetGet && len(pkt.Payload) >= 1 {
				s.anrMode = pkt.Payload[0]
			}
			return s.replyStatus(pkt, s.anrMode, 0x0F)
		case FuncRangeControlEQ:
			if s.preset == SimPresetQC35 {
				return s.replyError(pkt, 4)
			}
			if pkt.Op == OpSetGet && len(pkt.Payload) >= 2 {
				val := int(int8(pkt.Payload[0]))
				id := int(pkt.Payload[1])
				if id >= 0 && id < 3 {
					s.eq[id] = val
				}
			}
			return s.replyStatus(pkt,
				0xF6, 0x0A, uint8(int8(s.eq[0])), EQBandBass,
				0xF6, 0x0A, uint8(int8(s.eq[1])), EQBandMid,
				0xF6, 0x0A, uint8(int8(s.eq[2])), EQBandTreble,
			)
		case FuncButtons:
			if pkt.Op == OpSetGet && len(pkt.Payload) >= 3 {
				s.shortcut = pkt.Payload[2]
			}
			return s.replyStatus(pkt, 3, 4, s.shortcut, 0x00, 0x09, 0x01, 0x1E)
		case FuncMultipoint:
			if s.preset == SimPresetQC35 {
				return s.replyError(pkt, 4)
			}
			if pkt.Op == OpSetGet && len(pkt.Payload) >= 1 {
				s.multipoint = pkt.Payload[0] != 0
			}
			b := uint8(0x06) // supported + disableSupported
			if s.multipoint {
				b |= 0x01
			}
			return s.replyStatus(pkt, b)
		case FuncSidetone:
			if pkt.Op == OpSetGet && len(pkt.Payload) >= 2 {
				s.sidetone = pkt.Payload[1]
			}
			return s.replyStatus(pkt, 1, s.sidetone, 0x0F)
		case FuncConversationMode:
			if pkt.Op == OpSetGet && len(pkt.Payload) >= 1 {
				s.convOn = pkt.Payload[0] != 0
			}
			v := uint8(0)
			if s.convOn {
				v = 1
			}
			return s.replyStatus(pkt, v)
		case FuncOnHeadDetection:
			if pkt.Op == OpSetGet && len(pkt.Payload) >= 2 {
				s.onHead.Enabled = pkt.Payload[0] != 0
				s.onHead.AutoPlay = (pkt.Payload[1] & 1) != 0
				s.onHead.AutoAnswer = (pkt.Payload[1] & 2) != 0
				s.onHead.AutoTransparency = (pkt.Payload[1] & 4) != 0
			}
			b0 := uint8(0x06) // AutoPlay + AutoAnswer supported
			if s.onHead.Enabled {
				b0 |= 0x01
			}
			if s.onHead.SupportsAutoTrans {
				b0 |= 0x08
			}
			p := s.onHead.Payload()
			return s.replyStatus(pkt, b0, p[1])
		case FuncDisableCaptouch:
			if pkt.Op == OpSetGet && len(pkt.Payload) >= 1 {
				s.touchOn = pkt.Payload[0] == 0
			}
			dis := uint8(1)
			if s.touchOn {
				dis = 0
			}
			return s.replyStatus(pkt, dis)
		case FuncVoicePrompts:
			if pkt.Op == OpSetGet && len(pkt.Payload) >= 1 {
				s.voiceLang = pkt.Payload[0] & 0x1F
				s.voiceOn = (pkt.Payload[0] & (1 << 5)) != 0
			}
			b0 := (s.voiceLang & 0x1F) | (1 << 7)
			if s.voiceOn {
				b0 |= 1 << 5
			}
			return s.replyStatus(pkt, b0, 0x00, 0x00, 0x81, 0x03)
		case FuncStandbyTimer:
			if pkt.Op == OpSetGet && len(pkt.Payload) >= 1 {
				if len(pkt.Payload) >= 2 {
					s.standbyMins = int(binary.BigEndian.Uint16(pkt.Payload[:2]))
				} else {
					s.standbyMins = int(pkt.Payload[0])
				}
			}
			return s.replyStatus(pkt, uint8(s.standbyMins&0xFF), 0x00, uint8((s.standbyMins>>8)&0xFF))
		}

	case FBlockDeviceManagement:
		switch pkt.Func {
		case FuncListDevices:
			if s.preset == SimPresetQC35 {
				return s.replyError(pkt, 4)
			}
			var mask uint8
			buf := []byte{0}
			for i, src := range s.sources {
				if src.Connected {
					mask |= 1 << uint(i)
				}
				buf = append(buf, src.MAC[:]...)
			}
			buf[0] = mask
			return s.replyStatus(pkt, buf...)
		case FuncDeviceInfo:
			if len(pkt.Payload) >= 6 {
				for _, src := range s.sources {
					if bytes.Equal(src.MAC[:], pkt.Payload[:6]) {
						conn := uint8(0)
						if src.Connected {
							conn = 1
						}
						out := append([]byte{}, src.MAC[:]...)
						out = append(out, conn, 0, 0)
						out = append(out, []byte(src.Name)...)
						return s.replyStatus(pkt, out...)
					}
				}
			}
			return s.replyError(pkt, 11)
		case FuncConnectDevice, FuncDisconnectDevice:
			if len(pkt.Payload) >= 6 {
				want := pkt.Func == FuncConnectDevice
				for i := range s.sources {
					if bytes.Equal(s.sources[i].MAC[:], pkt.Payload[:6]) {
						s.sources[i].Connected = want
					}
				}
			}
			return s.replyResult(pkt, pkt.Payload...)
		case FuncPairingMode:
			return s.replyResult(pkt, 1)
		}

	case FBlockAudioManagement:
		switch pkt.Func {
		case FuncVolume:
			if pkt.Op == OpSetGet && len(pkt.Payload) >= 1 {
				s.volume = int(pkt.Payload[0])
			}
			return s.replyStatus(pkt, 32, uint8(s.volume))
		case FuncSpatialAudioMode:
			if s.preset == SimPresetQC35 {
				return s.replyError(pkt, 4)
			}
			if pkt.Op == OpSetGet && len(pkt.Payload) >= 1 {
				s.spatial = pkt.Payload[0]
			}
			return s.replyStatus(pkt, s.spatial)
		}

	case FBlockControl:
		if pkt.Func == FuncChirp {
			return s.replyResult(pkt, pkt.Payload...)
		}

	case FBlockAudioModes:
		if s.preset == SimPresetQC35 {
			return s.replyError(pkt, 3)
		}
		switch pkt.Func {
		case FuncCurrentMode:
			if pkt.Op == OpStart && len(pkt.Payload) >= 1 {
				idx := pkt.Payload[0]
				s.currentMode = idx
				if m, ok := s.modes[idx]; ok {
					s.cncStep = m.CncLevel
					if m.WindBlock != nil {
						s.windBlock = *m.WindBlock
					}
					if m.SpatialMode != nil {
						s.spatial = *m.SpatialMode
					}
				}
				return s.replyResult(pkt, s.currentMode)
			}
			return s.replyStatus(pkt, s.currentMode)
		case FuncModesPersistence:
			if pkt.Op == OpSetGet && len(pkt.Payload) >= 1 {
				s.persistMode = pkt.Payload[0] != 0
			}
			v := uint8(0)
			if s.persistMode {
				v = 1
			}
			return s.replyStatus(pkt, v)
		case FuncAudioSettings:
			if s.preset == SimPresetUltraOpen {
				return s.replyError(pkt, 4)
			}
			if pkt.Op == OpSetGet && len(pkt.Payload) >= 5 {
				s.cncStep = int(pkt.Payload[0])
				s.autoCNC = pkt.Payload[1] != 0
				s.spatial = pkt.Payload[2]
				s.windBlock = pkt.Payload[3] != 0
			}
			as := AudioSettingsState{
				CncLevel: s.cncStep, AutoCNC: s.autoCNC, Spatial: s.spatial, WindBlock: s.windBlock, AncEnabled: true,
			}
			return s.replyStatus(pkt, as.Payload()...)
		case FuncModeConfig:
			if pkt.Op == OpSetGet && len(pkt.Payload) >= 37 {
				parsed, ok := ParseModeConfig(pkt.Payload, 45)
				if ok {
					if parsed.Name == "None" {
						parsed.Configured = false
					}
					s.modes[parsed.Index] = parsed
					return s.replyStatus(pkt, s.encode48BModeStatus(parsed)...)
				}
			}
			if len(pkt.Payload) >= 1 {
				idx := pkt.Payload[0]
				if m, ok := s.modes[idx]; ok {
					return s.replyStatus(pkt, s.encode48BModeStatus(m)...)
				}
			}
			return s.replyError(pkt, 6)
		case FuncFavorites:
			favs := make(map[uint8]bool)
			if pkt.Op == OpSetGet && len(pkt.Payload) >= 2 {
				_, parsed := ParseFavorites(pkt.Payload)
				for idx, slot := range s.modes {
					slot.Favorite = parsed[idx]
					s.modes[idx] = slot
					favs[idx] = slot.Favorite
				}
			} else {
				for idx, slot := range s.modes {
					favs[idx] = slot.Favorite
				}
			}
			return s.replyStatus(pkt, EncodeFavorites(11, favs)...)
		}
	}
	return s.replyError(pkt, 4)
}

func (s *SimulatedHeadset) encode48BModeStatus(m ModeSlot) []byte {
	buf := make([]byte, 48)
	buf[0] = m.Index
	buf[1] = m.PromptHi
	buf[2] = m.PromptID
	if m.Editable {
		buf[3] = 1
	}
	if m.Configured {
		buf[4] = 1
	}
	if m.Favorite {
		buf[5] = 1
	}
	copy(buf[6:38], []byte(m.Name))
	buf[41] = 0x1F
	buf[42] = uint8(m.CncLevel)
	if m.AutoCNC {
		buf[43] = 1
	}
	if m.SpatialMode != nil {
		buf[44] = *m.SpatialMode
	}
	if m.WindBlock != nil && *m.WindBlock {
		buf[45] = 1
		buf[46] = 1
	}
	buf[47] = 1
	return buf
}
