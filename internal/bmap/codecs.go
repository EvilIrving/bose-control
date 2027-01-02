package bmap

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
)

// Battery component IDs from official Bose ComponentId enum.
const (
	BatteryComponentMain  uint8 = 0
	BatteryComponentRight uint8 = 1
	BatteryComponentLeft  uint8 = 2
	BatteryComponentCase  uint8 = 3
	BatteryComponentBoth  uint8 = 4
)

type BatteryEntry struct {
	Component        uint8
	Level            int // 0..100
	RemainingMinutes int // -1 when 0xFFFF or unavailable
}

// ParseBattery decodes [2.2] StatusBatteryLevel GET responses: 4-byte groups [pct, remHi, remLo, compId],
// or 1..3-byte legacy single-level payloads.
func ParseBattery(payload []byte) []BatteryEntry {
	if len(payload) == 0 {
		return nil
	}
	if len(payload) < 4 {
		lvl := int(payload[0])
		if lvl > 100 {
			lvl = 100
		}
		return []BatteryEntry{{Component: BatteryComponentMain, Level: lvl, RemainingMinutes: -1}}
	}
	var out []BatteryEntry
	for i := 0; i+4 <= len(payload); i += 4 {
		lvl := int(payload[i])
		if lvl > 100 {
			continue
		}
		remRaw := binary.BigEndian.Uint16(payload[i+1 : i+3])
		rem := -1
		if remRaw != 0xFFFF && remRaw > 0 {
			rem = int(remRaw)
		}
		out = append(out, BatteryEntry{
			Component:        payload[i+3],
			Level:            lvl,
			RemainingMinutes: rem,
		})
	}
	return out
}

// ParseProductID decodes [0.3] ProductIdVariants GET response: [productIdHi, productIdLo, variant].
func ParseProductID(payload []byte) (productID uint16, variant uint8, ok bool) {
	if len(payload) < 2 {
		return 0, 0, false
	}
	pid := binary.BigEndian.Uint16(payload[:2])
	var v uint8
	if len(payload) >= 3 {
		v = payload[2]
	}
	return pid, v, pid != 0
}

func ParseCString(payload []byte) string {
	if idx := bytes.IndexByte(payload, 0); idx >= 0 {
		payload = payload[:idx]
	}
	return strings.TrimSpace(string(payload))
}

func EncodeNamePayload(name string) []byte {
	s := strings.TrimSpace(name)
	b := []byte(s)
	if len(b) > 31 {
		b = b[:31]
	}
	return b
}

// ParseGUID formats a 16-byte GUID payload as 8-4-4-4-12 UUID text.
func ParseGUID(payload []byte) string {
	if len(payload) < 16 {
		return ParseCString(payload)
	}
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		binary.BigEndian.Uint32(payload[0:4]),
		binary.BigEndian.Uint16(payload[4:6]),
		binary.BigEndian.Uint16(payload[6:8]),
		binary.BigEndian.Uint16(payload[8:10]),
		payload[10:16],
	)
}

// CNC (Controllable Noise Cancellation) [1.5]
type CncState struct {
	TotalSteps        int // typically 11 (0..10)
	CurrentStep       int // 0..10
	Enabled           bool
	UserEnableDisable bool
}

func ParseCnc(payload []byte) (CncState, bool) {
	if len(payload) < 2 {
		return CncState{}, false
	}
	total := int(payload[0])
	if total <= 0 {
		total = 11
	}
	cur := int(payload[1])
	enabled := true
	canToggle := true
	if len(payload) >= 3 {
		enabled = (payload[2] & 0x01) != 0
		canToggle = (payload[2] & 0x02) == 0
	}
	return CncState{
		TotalSteps:        total,
		CurrentStep:       cur,
		Enabled:           enabled,
		UserEnableDisable: canToggle,
	}, true
}

// CncPayload builds [1.5] SETGET payload: [cncSetting, isEnabled] (note reversed order vs GET!).
func CncPayload(step int, enabled bool) []byte {
	en := uint8(0)
	if enabled {
		en = 1
	}
	if step < 0 {
		step = 0
	}
	if step > 10 {
		step = 10
	}
	return []byte{uint8(step), en}
}

// ANR (QC35 legacy 4-step noise cancellation) [1.6]: 0 Off, 1 High, 2 Wind, 3 Low
const (
	AnrOff  uint8 = 0
	AnrHigh uint8 = 1
	AnrWind uint8 = 2
	AnrLow  uint8 = 3
)

type AnrState struct {
	Mode          uint8
	SupportedMask uint8
}

func ParseAnr(payload []byte) (AnrState, bool) {
	if len(payload) == 0 {
		return AnrState{}, false
	}
	mask := uint8(0x0F)
	if len(payload) >= 2 && payload[1] != 0 {
		mask = payload[1]
	}
	return AnrState{Mode: payload[0], SupportedMask: mask}, true
}

// AudioModesSettingsConfig [31.10]: 5-byte global live audio settings on Ultra series
type AudioSettingsState struct {
	CncLevel   int
	AutoCNC    bool
	Spatial    uint8 // 0 Off, 1 Static (Still), 2 Dynamic (Motion)
	WindBlock  bool
	AncEnabled bool
}

func ParseAudioSettings(payload []byte) (AudioSettingsState, bool) {
	if len(payload) < 5 {
		return AudioSettingsState{}, false
	}
	return AudioSettingsState{
		CncLevel:   int(payload[0]),
		AutoCNC:    payload[1] != 0,
		Spatial:    payload[2],
		WindBlock:  payload[3] != 0,
		AncEnabled: payload[4] != 0,
	}, true
}

func (s AudioSettingsState) Payload() []byte {
	b := func(v bool) uint8 {
		if v {
			return 1
		}
		return 0
	}
	return []byte{uint8(s.CncLevel), b(s.AutoCNC), s.Spatial, b(s.WindBlock), b(s.AncEnabled)}
}

// Spatial Audio [5.15]: 0 Off, 1 Static, 2 Dynamic
const (
	SpatialOff     uint8 = 0
	SpatialStatic  uint8 = 1
	SpatialDynamic uint8 = 2
)

// AudioModes Capabilities [31.2]
type ModeCapabilities struct {
	BoseModes       int
	UserModes       int
	SupportsCNC     bool
	SupportsAutoCNC bool
	SupportsSpatial bool
	SupportsWind    bool
	SupportsFavs    bool
	SupportsANC     bool
	MinFavorites    int
}

func ParseModeCaps(payload []byte) (ModeCapabilities, bool) {
	if len(payload) < 2 {
		return ModeCapabilities{}, false
	}
	c := ModeCapabilities{
		BoseModes:    int(payload[0]),
		UserModes:    int(payload[1]),
		MinFavorites: 2,
	}
	if len(payload) >= 6 {
		bits := payload[5]
		c.SupportsCNC = (bits & (1 << 0)) != 0
		c.SupportsAutoCNC = (bits & (1 << 1)) != 0
		c.SupportsSpatial = (bits & (1 << 2)) != 0
		c.SupportsWind = (bits & (1 << 3)) != 0
		c.SupportsFavs = (bits & (1 << 4)) != 0
		c.SupportsANC = (bits & (1 << 5)) != 0
	}
	if len(payload) >= 7 && payload[6] > 0 {
		c.MinFavorites = int(payload[6])
	}
	return c, true
}

// Official AudioModesPrompt IDs (1..36)
var ModePromptNames = map[uint8]string{
	1: "Quiet", 2: "Aware", 3: "Transparent", 4: "Transparency",
	7: "Commute", 8: "Outdoor", 9: "Workout", 10: "Home",
	11: "Work", 12: "Music", 13: "Focus", 14: "Rest",
	15: "Flight", 20: "Run", 34: "Immersion", 36: "Cinema",
}

// ModeConfig [31.6]: optional fields use pointers so missing offsets on shorter firmware
// payloads stay nil and are never overwritten with false/0!
type ModeSlot struct {
	Index          uint8
	PromptHi       uint8
	PromptID       uint8
	Editable       bool
	Configured     bool
	Favorite       bool
	Name           string
	MutabilityMask uint8
	CncLevel       int
	AutoCNC        bool
	SpatialMode    *uint8
	WindBlock      *bool
	AncToggle      *bool
}

func (m ModeSlot) DisplayName() string {
	n := strings.TrimSpace(m.Name)
	if n != "" && !strings.EqualFold(n, "none") {
		return n
	}
	if p, ok := ModePromptNames[m.PromptID]; ok {
		return p
	}
	return ""
}

func (m ModeSlot) Usable() bool {
	name := m.DisplayName()
	if name == "" || name == "未命名" {
		return false
	}
	return m.Configured || !m.Editable
}

// ParseModeConfig decodes [31.6] GET responses (40B SETGET echo or 44..48B STATUS).
// windOffset defaults to 46 per official 13.4.2 decompile, or 45 when profile marks Ultra 2 45-offset.
func ParseModeConfig(payload []byte, windOffset int) (ModeSlot, bool) {
	if len(payload) < 37 {
		return ModeSlot{}, false
	}
	// 37..40B SETGET echo layout: [0]=idx, [1..2]=prompt, [3..34]=name, [35]=cnc, [36]=auto, [37]=spatial, [38]=wind, [39]=anc
	if len(payload) <= 40 {
		m := ModeSlot{
			Index:      payload[0],
			PromptHi:   payload[1],
			PromptID:   payload[2],
			Editable:   true,
			Configured: true,
			Name:       ParseCString(payload[3:35]),
			CncLevel:   int(payload[35]),
			AutoCNC:    payload[36] != 0,
		}
		if len(payload) >= 38 {
			sp := payload[37]
			m.SpatialMode = &sp
		}
		if len(payload) >= 39 {
			wb := payload[38] != 0
			m.WindBlock = &wb
		}
		if len(payload) >= 40 {
			anc := payload[39] != 0
			m.AncToggle = &anc
		}
		return m, true
	}

	if len(payload) < 44 {
		return ModeSlot{}, false
	}
	m := ModeSlot{
		Index:          payload[0],
		PromptHi:       payload[1],
		PromptID:       payload[2],
		Editable:       payload[3] != 0,
		Configured:     payload[4] != 0,
		Favorite:       payload[5] != 0,
		Name:           ParseCString(payload[6:38]),
		MutabilityMask: payload[41],
		CncLevel:       int(payload[42]),
		AutoCNC:        payload[43] != 0,
	}
	if len(payload) >= 45 {
		sp := payload[44]
		m.SpatialMode = &sp
	}
	wOff := windOffset
	if wOff <= 0 {
		wOff = 46
	}
	if len(payload) > wOff {
		wb := payload[wOff] != 0
		m.WindBlock = &wb
	}
	if len(payload) >= 48 {
		anc := payload[47] != 0
		m.AncToggle = &anc
	}
	return m, true
}

// EncodeModeConfig builds the 37..40 byte [31.6] SETGET payload trimmed to device capabilities.
func EncodeModeConfig(m ModeSlot, writeLen int) []byte {
	if writeLen < 37 {
		writeLen = 40
	}
	buf := make([]byte, 37, 40)
	buf[0] = m.Index
	buf[1] = m.PromptHi
	if m.PromptID == 0 {
		buf[2] = 13 // Focus prompt fallback
	} else {
		buf[2] = m.PromptID
	}
	nameBytes := []byte(strings.TrimSpace(m.Name))
	if len(nameBytes) > 31 {
		nameBytes = nameBytes[:31]
	}
	copy(buf[3:35], nameBytes)
	buf[35] = uint8(m.CncLevel)
	if m.AutoCNC {
		buf[36] = 1
	}
	if writeLen >= 38 {
		sp := uint8(0)
		if m.SpatialMode != nil {
			sp = *m.SpatialMode
		}
		buf = append(buf, sp)
	}
	if writeLen >= 39 {
		wb := uint8(0)
		if m.WindBlock != nil && *m.WindBlock {
			wb = 1
		}
		buf = append(buf, wb)
	}
	if writeLen >= 40 {
		anc := uint8(1)
		if m.AncToggle != nil && !*m.AncToggle {
			anc = 0
		}
		buf = append(buf, anc)
	}
	return buf
}

// ParseFavorites & EncodeFavorites handle [31.8] earcup mode loop bitmap.
func ParseFavorites(payload []byte) (numModes int, favSet map[uint8]bool) {
	favSet = make(map[uint8]bool)
	if len(payload) < 2 {
		return 0, favSet
	}
	numModes = int(payload[0])
	bmapBytes := payload[1:]
	arrLen := len(bmapBytes)
	for d := 0; d < numModes; d++ {
		byteIdx := arrLen - (d / 8) - 1
		if byteIdx >= 0 && byteIdx < arrLen {
			if (bmapBytes[byteIdx] & (1 << uint(d%8))) != 0 {
				favSet[uint8(d)] = true
			}
		}
	}
	return numModes, favSet
}

func EncodeFavorites(numModes int, favSet map[uint8]bool) []byte {
	if numModes <= 0 {
		numModes = 11
	}
	arrLen := (numModes + 7) / 8
	out := make([]byte, 1+arrLen)
	out[0] = uint8(numModes)
	for d := 0; d < numModes; d++ {
		if favSet[uint8(d)] {
			byteIdx := arrLen - (d / 8) - 1
			if byteIdx >= 0 && byteIdx < arrLen {
				out[1+byteIdx] |= 1 << uint(d%8)
			}
		}
	}
	return out
}

// EQ RangeControl [1.7]: 3-band (0 Bass, 1 Mid, 2 Treble) or 5-band (+ 3 LowMid, 4 HighMid)
const (
	EQBandBass    uint8 = 0
	EQBandMid     uint8 = 1
	EQBandTreble  uint8 = 2
	EQBandLowMid  uint8 = 3
	EQBandHighMid uint8 = 4
)

type EQBand struct {
	ID      uint8
	Min     int
	Max     int
	Current int
}

func asInt8(b uint8) int {
	return int(int8(b))
}

func ParseEQ(payload []byte) []EQBand {
	var bands []EQBand
	for i := 0; i+4 <= len(payload); i += 4 {
		bands = append(bands, EQBand{
			Min:     asInt8(payload[i]),
			Max:     asInt8(payload[i+1]),
			Current: asInt8(payload[i+2]),
			ID:      payload[i+3],
		})
	}
	return bands
}

func EncodeEQBand(bandID uint8, step int) []byte {
	if step < -10 {
		step = -10
	}
	if step > 10 {
		step = 10
	}
	return []byte{uint8(int8(step)), bandID}
}

type EQPreset struct {
	ID     string
	Bass   int
	Mid    int
	Treble int
}

var OfficialEQPresets = []EQPreset{
	{ID: "flat", Bass: 0, Mid: 0, Treble: 0},
	{ID: "bass_up", Bass: 4, Mid: 0, Treble: 1},
	{ID: "treble_up", Bass: 0, Mid: 1, Treble: 4},
	{ID: "vocal", Bass: -2, Mid: 4, Treble: 2},
	{ID: "bass_down", Bass: -5, Mid: 0, Treble: 0},
}

// Volume [5.5]
type VolumeState struct {
	Max     int
	Current int
}

func ParseVolume(payload []byte) (VolumeState, bool) {
	if len(payload) < 2 || payload[0] == 0 {
		return VolumeState{}, false
	}
	return VolumeState{Max: int(payload[0]), Current: int(payload[1])}, true
}

func (v VolumeState) Percent() int {
	if v.Max <= 0 {
		return 0
	}
	pct := (v.Current*100 + v.Max/2) / v.Max
	if pct < 0 {
		return 0
	}
	if pct > 100 {
		return 100
	}
	return pct
}

// Paired Multipoint Sources [4.4] & [4.5]
type PairedSource struct {
	MAC       [6]byte
	MACString string
	Name      string
	Connected bool
}

func FormatMAC(m [6]byte) string {
	return fmt.Sprintf("%02X:%02X:%02X:%02X:%02X:%02X", m[0], m[1], m[2], m[3], m[4], m[5])
}

// ParseDeviceList decodes [4.4] DeviceManagementListDevices: [connectedBitmap, mac0(6B), mac1(6B), ...].
func ParseDeviceList(payload []byte) []PairedSource {
	if len(payload) < 7 {
		return nil
	}
	connMask := payload[0]
	var list []PairedSource
	idx := 0
	for pos := 1; pos+6 <= len(payload); pos += 6 {
		var mac [6]byte
		copy(mac[:], payload[pos:pos+6])
		list = append(list, PairedSource{
			MAC:       mac,
			MACString: FormatMAC(mac),
			Connected: (connMask & (1 << uint(idx))) != 0,
		})
		idx++
	}
	return list
}

// ParseDeviceInfo decodes [4.5] DeviceManagementDeviceInfo: [mac(6B), statusFlags..., utf8Name...].
func ParseDeviceInfo(payload []byte) (mac [6]byte, name string, connected bool, ok bool) {
	if len(payload) < 7 {
		return mac, "", false, false
	}
	copy(mac[:], payload[:6])
	connected = (payload[6] & 0x01) != 0
	// Official DeviceInfo places UTF-8 name starting at offset 9 (or offset 7/8 on older firmware); scan first printable UTF-8 slice.
	nameStart := 9
	if len(payload) <= 9 {
		nameStart = 7
	}
	if nameStart < len(payload) {
		name = ParseCString(payload[nameStart:])
	}
	if name == "" && len(payload) > 7 {
		name = ParseCString(payload[7:])
	}
	return mac, name, connected, true
}

// On-Head / In-Ear Detection [1.16] (2 bytes)
type OnHeadState struct {
	Enabled              bool
	SupportsAutoPlay     bool
	SupportsAutoAnswer   bool
	SupportsAutoTrans    bool
	AutoPlay             bool
	AutoAnswer           bool
	AutoTransparency     bool
}

func ParseOnHead(payload []byte) (OnHeadState, bool) {
	if len(payload) < 2 {
		return OnHeadState{}, false
	}
	b0, b1 := payload[0], payload[1]
	return OnHeadState{
		Enabled:            (b0 & (1 << 0)) != 0,
		SupportsAutoPlay:   (b0 & (1 << 1)) != 0,
		SupportsAutoAnswer: (b0 & (1 << 2)) != 0,
		SupportsAutoTrans:  (b0 & (1 << 3)) != 0,
		AutoPlay:           (b1 & (1 << 0)) != 0,
		AutoAnswer:         (b1 & (1 << 1)) != 0,
		AutoTransparency:   (b1 & (1 << 2)) != 0,
	}, true
}

func (s OnHeadState) Payload() []byte {
	en := uint8(0)
	if s.Enabled {
		en = 1
	}
	var flags uint8
	if s.AutoPlay {
		flags |= 1 << 0
	}
	if s.AutoAnswer {
		flags |= 1 << 1
	}
	if s.AutoTransparency {
		flags |= 1 << 2
	}
	return []byte{en, flags}
}

// Sidetone (Self Voice) [1.11]: 0 Off, 1 High, 2 Medium, 3 Low
const (
	SidetoneOff    uint8 = 0
	SidetoneHigh   uint8 = 1
	SidetoneMedium uint8 = 2
	SidetoneLow    uint8 = 3
)

type SidetoneState struct {
	Persisted     bool
	Mode          uint8
	SupportedMask uint8
}

func ParseSidetone(payload []byte) (SidetoneState, bool) {
	if len(payload) < 2 {
		return SidetoneState{}, false
	}
	mask := uint8(0x0F)
	if len(payload) >= 3 && payload[2] != 0 {
		mask = payload[2]
	}
	return SidetoneState{
		Persisted:     (payload[0] & 0x01) != 0,
		Mode:          payload[1],
		SupportedMask: mask,
	}, true
}

func EncodeSidetone(mode uint8) []byte {
	return []byte{1, mode}
}

// Multipoint [1.10]
type MultipointState struct {
	Enabled          bool
	Supported        bool
	DisableSupported bool
}

func ParseMultipoint(payload []byte) (MultipointState, bool) {
	if len(payload) == 0 {
		return MultipointState{}, false
	}
	b := payload[0]
	return MultipointState{
		Enabled:          (b & (1 << 0)) != 0,
		Supported:        (b & (1 << 1)) != 0 || b <= 1,
		DisableSupported: (b & (1 << 2)) != 0 || b <= 1,
	}, true
}

// Voice Prompts [1.3] (5-byte or 7-byte extended)
type VoicePromptState struct {
	LanguageID          uint8 // 0 UK, 1 US, 8 Mandarin, 9 Korean, 15 Japanese, 16 Cantonese...
	Enabled             bool
	CanToggle           bool
	SupportedBitmap     uint32
	HasBootBatteryAlert bool
	BootBatteryAlertOn  bool
}

func ParseVoicePrompts(payload []byte) (VoicePromptState, bool) {
	if len(payload) == 0 {
		return VoicePromptState{}, false
	}
	b0 := payload[0]
	st := VoicePromptState{
		LanguageID: b0 & 0x1F,
		Enabled:    (b0 & (1 << 5)) != 0,
		CanToggle:  (b0 & (1 << 7)) != 0 || (b0 & (1 << 6)) != 0,
	}
	if len(payload) >= 5 {
		st.SupportedBitmap = binary.BigEndian.Uint32(payload[1:5])
	}
	if len(payload) >= 7 {
		st.HasBootBatteryAlert = (payload[5] & 0x01) != 0
		st.BootBatteryAlertOn = (payload[6] & 0x01) != 0
	}
	return st, true
}

func (s VoicePromptState) Payload() []byte {
	b0 := s.LanguageID & 0x1F
	if s.Enabled {
		b0 |= 1 << 5
	}
	if s.HasBootBatteryAlert {
		alert := uint8(0)
		if s.BootBatteryAlertOn {
			alert = 1
		}
		return []byte{b0, alert}
	}
	return []byte{b0}
}

// Standby Auto-Off Timer [1.4] (minutes; 0 = Never)
func ParseStandbyMinutes(payload []byte) (minutes int, readOnly bool, ok bool) {
	if len(payload) == 0 {
		return 0, false, false
	}
	if len(payload) >= 3 {
		minutes = int(payload[0]) | (int(payload[2]) << 8)
		readOnly = (payload[1] & 0x01) != 0
		return minutes, readOnly, true
	}
	if len(payload) == 2 {
		return int(payload[0]), (payload[1] & 0x01) != 0, true
	}
	return int(payload[0]), false, true
}

func EncodeStandbyMinutes(minutes int) []byte {
	if minutes < 0 {
		minutes = 0
	}
	if minutes <= 255 {
		return []byte{uint8(minutes)}
	}
	out := make([]byte, 2)
	binary.BigEndian.PutUint16(out, uint16(minutes))
	return out
}

// Action Shortcut Button [1.9]
const (
	ActionVpa               uint8 = 1
	ActionAnr               uint8 = 2
	ActionBatteryLevel      uint8 = 3
	ActionSwitchSource      uint8 = 8
	ActionSpotifyTap        uint8 = 16
	ActionModesCarousel     uint8 = 17
	ActionSpatialAudioCycle uint8 = 19
)

type ActionButtonState struct {
	ButtonID      uint8
	EventType     uint8
	CurrentAction uint8
	SupportedMask uint32
}

func ParseActionButton(payload []byte) (ActionButtonState, bool) {
	if len(payload) < 3 {
		return ActionButtonState{}, false
	}
	st := ActionButtonState{
		ButtonID:      payload[0],
		EventType:     payload[1],
		CurrentAction: payload[2],
	}
	if len(payload) >= 7 {
		st.SupportedMask = binary.BigEndian.Uint32(payload[3:7])
	}
	return st, true
}

func EncodeActionButton(buttonID, eventType, action uint8) []byte {
	if buttonID == 0 {
		buttonID = 3 // RightShortcut default on Ultra HP/Earbuds
	}
	if eventType == 0 {
		eventType = 4 // Long-press hold
	}
	return []byte{buttonID, eventType, action}
}
