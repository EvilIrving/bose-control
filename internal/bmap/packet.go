package bmap

import (
	"encoding/hex"
	"fmt"
)

// Operator IDs (low 4 bits of byte 2 in a 4-byte BMAP header).
const (
	OpSet        uint8 = 0
	OpGet        uint8 = 1
	OpSetGet     uint8 = 2
	OpStatus     uint8 = 3
	OpError      uint8 = 4
	OpStart      uint8 = 5
	OpResult     uint8 = 6
	OpProcessing uint8 = 7
)

// Function Block IDs from official Bose App 13.4.2.
const (
	FBlockProductInfo       uint8 = 0x00
	FBlockSettings          uint8 = 0x01
	FBlockStatus            uint8 = 0x02
	FBlockFirmwareUpdate    uint8 = 0x03
	FBlockDeviceManagement  uint8 = 0x04
	FBlockAudioManagement   uint8 = 0x05
	FBlockControl           uint8 = 0x07
	FBlockNotification      uint8 = 0x09
	FBlockHearingAssistance uint8 = 0x0C
	FBlockDataCollection    uint8 = 0x0D
	FBlockHeartRate         uint8 = 0x0E
	FBlockVpa               uint8 = 0x10
	FBlockWifi              uint8 = 0x11
	FBlockAuthentication    uint8 = 0x12
	FBlockCloud             uint8 = 0x14
	FBlockAugmentedReality  uint8 = 0x15
	FBlockPrint             uint8 = 0x16
	FBlockAudioModes        uint8 = 0x1F
)

// Function IDs within their respective Function Blocks.
const (
	// 0x00 ProductInfo
	FuncBmapVersion      uint8 = 0x01
	FuncAllFblocks       uint8 = 0x02
	FuncProductIDVariant uint8 = 0x03
	FuncFirmwareVersion  uint8 = 0x05
	FuncMacAddress       uint8 = 0x06
	FuncSerialNumber     uint8 = 0x07
	FuncManufactureDate  uint8 = 0x08
	FuncHardwareRevision uint8 = 0x0A
	FuncGUID             uint8 = 0x0C
	FuncOriginalName     uint8 = 0x0F
	FuncComponentID      uint8 = 0x11
	FuncLeAudioSupported uint8 = 0x17

	// 0x01 Settings
	FuncProductName      uint8 = 0x02
	FuncVoicePrompts     uint8 = 0x03
	FuncStandbyTimer     uint8 = 0x04
	FuncCnc              uint8 = 0x05
	FuncAnr              uint8 = 0x06
	FuncRangeControlEQ   uint8 = 0x07
	FuncButtons          uint8 = 0x09
	FuncMultipoint       uint8 = 0x0A
	FuncSidetone         uint8 = 0x0B
	FuncConversationMode uint8 = 0x0D
	FuncCncPersistence   uint8 = 0x0E
	FuncCncPresets       uint8 = 0x0F
	FuncOnHeadDetection  uint8 = 0x10
	FuncAutoPlayPause    uint8 = 0x18
	FuncAutoAnswer       uint8 = 0x1B
	FuncAutoAware        uint8 = 0x1D
	FuncDisableCaptouch  uint8 = 0x22
	FuncLeAudioControl   uint8 = 0x25

	// 0x02 Status
	FuncBatteryLevel  uint8 = 0x02
	FuncAuxCable      uint8 = 0x03
	FuncChargerDetect uint8 = 0x05
	FuncInEar         uint8 = 0x09
	FuncCaseLid       uint8 = 0x0A

	// 0x04 DeviceManagement
	FuncConnectDevice    uint8 = 0x01
	FuncDisconnectDevice uint8 = 0x02
	FuncRemoveDevice     uint8 = 0x03
	FuncListDevices      uint8 = 0x04
	FuncDeviceInfo       uint8 = 0x05
	FuncDeviceInfoExt    uint8 = 0x06
	FuncPairingMode      uint8 = 0x08

	// 0x05 AudioManagement
	FuncAudioSource        uint8 = 0x01
	FuncAudioControl       uint8 = 0x03
	FuncVolume             uint8 = 0x05
	FuncSpatialAudioMode   uint8 = 0x0F
	FuncSpatialAudioStatus uint8 = 0x10
	FuncSpatialCalibration uint8 = 0x11

	// 0x07 Control
	FuncPower uint8 = 0x04
	FuncChirp uint8 = 0x07

	// 0x1F AudioModes
	FuncModesGetAll      uint8 = 0x01
	FuncModesCaps        uint8 = 0x02
	FuncCurrentMode      uint8 = 0x03
	FuncDefaultMode      uint8 = 0x04
	FuncModesPersistence uint8 = 0x05
	FuncModeConfig       uint8 = 0x06
	FuncUserIndices      uint8 = 0x07
	FuncFavorites        uint8 = 0x08
	FuncModesReset       uint8 = 0x09
	FuncAudioSettings    uint8 = 0x0A
)

// Packet represents a single 4-byte-header BMAP frame.
type Packet struct {
	FBlock   uint8
	Func     uint8
	DeviceID uint8
	Port     uint8
	Op       uint8
	Payload  []byte
}

// Key returns the canonical "fblock.func" decimal address used to match requests & responses.
func (p Packet) Key() string {
	return fmt.Sprintf("%d.%d", p.FBlock, p.Func)
}

// KeyOf formats a (fblock, fn) pair into its canonical decimal key.
func KeyOf(fblock, fn uint8) string {
	return fmt.Sprintf("%d.%d", fblock, fn)
}

// Bytes serializes a Packet into wire BMAP format: [fblock, func, (dev<<6)|(port<<4)|op, len, payload...].
func (p Packet) Bytes() []byte {
	n := len(p.Payload)
	if n > 255 {
		n = 255
	}
	out := make([]byte, 4+n)
	out[0] = p.FBlock
	out[1] = p.Func
	out[2] = ((p.DeviceID & 0x03) << 6) | ((p.Port & 0x03) << 4) | (p.Op & 0x0F)
	out[3] = uint8(n)
	copy(out[4:], p.Payload[:n])
	return out
}

func Encode(fblock, fn, op uint8, payload ...byte) []byte {
	return Packet{FBlock: fblock, Func: fn, Op: op, Payload: payload}.Bytes()
}

func Get(fblock, fn uint8, payload ...byte) []byte {
	return Encode(fblock, fn, OpGet, payload...)
}

func SetGet(fblock, fn uint8, payload ...byte) []byte {
	return Encode(fblock, fn, OpSetGet, payload...)
}

func Start(fblock, fn uint8, payload ...byte) []byte {
	return Encode(fblock, fn, OpStart, payload...)
}

// DecodeAll parses one or more back-to-back BMAP packets from a raw GATT notification or SPP read buffer.
func DecodeAll(raw []byte) []Packet {
	var out []Packet
	pos := 0
	for pos+4 <= len(raw) {
		n := int(raw[pos+3])
		if pos+4+n > len(raw) {
			break
		}
		body := make([]byte, n)
		copy(body, raw[pos+4:pos+4+n])
		out = append(out, Packet{
			FBlock:   raw[pos],
			Func:     raw[pos+1],
			DeviceID: (raw[pos+2] >> 6) & 0x03,
			Port:     (raw[pos+2] >> 4) & 0x03,
			Op:       raw[pos+2] & 0x0F,
			Payload:  body,
		})
		pos += 4 + n
	}
	return out
}

// Official 13.4.2 BmapPacketError table (0..22 + 0xFF FblockSpecific).
var bmapErrorNames = map[uint8]string{
	0:    "Unknown",
	1:    "Length",
	2:    "Chksum",
	3:    "FblockNotSupp",
	4:    "FuncNotSupp",
	5:    "OpNotSupp",
	6:    "InvalidData",
	7:    "DataUnavailable",
	8:    "Runtime",
	9:    "Timeout",
	10:   "InvalidState",
	11:   "DeviceNotFound",
	12:   "Busy",
	13:   "NoconnTimeout",
	14:   "NoconnKey",
	15:   "OtaUpdate",
	16:   "OtaLowBatt",
	17:   "OtaNoCharger",
	18:   "OtaUpdateNotAllowed",
	19:   "UnknownPortNumber",
	20:   "InsecureTransport",
	21:   "InvalidOtpKey",
	22:   "OutOfMemory",
	0xFF: "FblockSpecific",
}

// ExtractErrorCode parses an OpError packet payload following official BmapPacketError rules.
func ExtractErrorCode(payload []byte) uint8 {
	if len(payload) == 0 {
		return 0
	}
	if len(payload) > 1 && payload[0] == 0xFF {
		return payload[1]
	}
	return payload[0]
}

func ErrorName(code uint8) string {
	if name, ok := bmapErrorNames[code]; ok {
		return name
	}
	return fmt.Sprintf("Error%d", code)
}

// IsRetryableError returns true only for transient device conditions (DataUnavailable, Runtime, Timeout, Busy).
func IsRetryableError(code uint8) bool {
	return code == 7 || code == 8 || code == 9 || code == 12
}

type PacketError struct {
	Label string
	Code  uint8
}

func (e *PacketError) Error() string {
	return fmt.Sprintf("%s %s(%d)", e.Label, ErrorName(e.Code), e.Code)
}

func (e *PacketError) Retryable() bool {
	return IsRetryableError(e.Code)
}

// Segment splits a BMAP packet for BLE FEBE writing: single packet gets 0x00 prefix;
// multi-segment packets get `(lastSegmentIndex << 4) | segmentIndex` header byte.
func Segment(packet []byte, maxDataPerSegment int) [][]byte {
	if maxDataPerSegment <= 0 {
		maxDataPerSegment = 19
	}
	if len(packet) <= maxDataPerSegment {
		out := make([]byte, 1+len(packet))
		out[0] = 0x00
		copy(out[1:], packet)
		return [][]byte{out}
	}
	lastIdx := (len(packet) + maxDataPerSegment - 1) / maxDataPerSegment
	if lastIdx > 16 {
		lastIdx = 16
	}
	maxSeg := lastIdx - 1
	chunks := make([][]byte, 0, lastIdx)
	for i := 0; i <= maxSeg; i++ {
		start := i * maxDataPerSegment
		if start >= len(packet) {
			break
		}
		end := start + maxDataPerSegment
		if end > len(packet) {
			end = len(packet)
		}
		seg := make([]byte, 1+(end-start))
		seg[0] = uint8((maxSeg << 4) | i)
		copy(seg[1:], packet[start:end])
		chunks = append(chunks, seg)
	}
	return chunks
}

// NewWriteReassembler reassembles client-to-headset BLE FEBE writes (which always carry the 1-byte segment header).
func NewWriteReassembler() *Reassembler {
	return &Reassembler{alwaysSegmented: true}
}

type Reassembler struct {
	parts           [][]byte
	expected        int
	alwaysSegmented bool
}

func NewReassembler() *Reassembler {
	return &Reassembler{}
}

func isValidBareResponseBMAP(chunk []byte) bool {
	if len(chunk) < 4 {
		return false
	}
	pos := 0
	for pos+4 <= len(chunk) {
		op := chunk[pos+2] & 0x0F
		if op != OpStatus && op != OpError && op != OpResult && op != OpProcessing {
			return false
		}
		n := int(chunk[pos+3])
		if pos+4+n > len(chunk) {
			return false
		}
		pos += 4 + n
	}
	return pos == len(chunk)
}

func (r *Reassembler) Push(chunk []byte) []byte {
	if len(chunk) == 0 {
		return nil
	}
	maxIdx := int(chunk[0] >> 4)
	curIdx := int(chunk[0] & 0x0F)

	if !r.alwaysSegmented && r.expected == 0 && isValidBareResponseBMAP(chunk) {
		return chunk
	}
	if curIdx > maxIdx {
		return chunk
	}
	body := chunk[1:]
	if maxIdx == 0 {
		return body
	}
	if curIdx == 0 {
		r.expected = maxIdx
		r.parts = make([][]byte, maxIdx+1)
	}
	if curIdx >= len(r.parts) {
		return chunk
	}
	cp := make([]byte, len(body))
	copy(cp, body)
	r.parts[curIdx] = cp

	total := 0
	for _, p := range r.parts {
		if p == nil {
			return nil
		}
		total += len(p)
	}
	out := make([]byte, 0, total)
	for _, p := range r.parts {
		out = append(out, p...)
	}
	r.parts = nil
	r.expected = 0
	return out
}

func Hex(b []byte) string {
	return hex.EncodeToString(b)
}
