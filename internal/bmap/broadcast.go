package bmap

import (
	"encoding/binary"
	"strings"
)

// BroadcastInfo holds decoded Bose BLE manufacturer advertisement metadata (formats 0x9E, 0x00..0x05, 0x10, 0x41).
type BroadcastInfo struct {
	Format           uint8
	BLEProductID     int
	ProductID        uint16
	Variant          uint8
	AvailableConnect bool
	InPairing        bool
	ChargerConnected bool
	LEAudioSupported bool

	// Format 0x04 ChargingCase live battery broadcast (available before GATT connection!)
	IsChargingCase bool
	CaseBattery    int // -1 if unknown
	LeftBattery    int // -1 if unknown
	RightBattery   int // -1 if unknown
	LidOpen        bool
	LeftInCase     bool
	RightInCase    bool
}

// NormalizeAdvertisingName strips the "LE-" BLE prefix added by Bose firmware so BLE and Classic names match cleanly.
func NormalizeAdvertisingName(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) > 3 && strings.EqualFold(s[:3], "LE-") {
		return strings.TrimSpace(s[3:])
	}
	return s
}

// ParseManufacturerData decodes Bose BLE manufacturer-specific data (AD type 0xFF) per official 13.4.2 ManufacturerDataParser.
// Note: on Apple CoreBluetooth, CBAdvertisementDataManufacturerDataKey starts with the 2-byte Bluetooth SIG Company ID (Bose = 0x009E little-endian: 0x9E, 0x00)
// or directly with the format byte depending on platform stripping; we handle both transparently.
func ParseManufacturerData(raw []byte) (BroadcastInfo, bool) {
	info := BroadcastInfo{
		BLEProductID: -1,
		CaseBattery:  -1,
		LeftBattery:  -1,
		RightBattery: -1,
	}
	if len(raw) < 4 {
		return info, false
	}
	data := raw
	// If prefixed by Bose SIG Company ID 0x009E (little-endian 0x9E 0x00) and remaining payload matches a valid format:
	if len(data) >= 6 && data[0] == 0x9E && data[1] == 0x00 && data[2] != 0x00 {
		// Distinguish 2-byte company ID wrapper around 0x01..0x05/0x41/0x9E vs native 0x9E Spitfire header (where +2 is Spitfire format 0x00)
		if data[2] == 0x01 || data[2] == 0x02 || data[2] == 0x03 || data[2] == 0x04 || data[2] == 0x05 || data[2] == 0x41 || data[2] == 0x9E {
			data = data[2:]
		}
	}

	info.Format = data[0]
	switch data[0] {
	case 0x9E: // BMAP 1.2.0 Spitfire format (+3 low 5 bits + 100 = bleProductId, high 3 bits = variant)
		if len(data) < 5 {
			return info, false
		}
		info.BLEProductID = int(data[3]&0x1F) + 100
		info.Variant = (data[3] >> 5) & 0x07
		flags := data[4]
		info.ChargerConnected = (flags & (1 << 0)) != 0
		info.AvailableConnect = (flags & (1 << 1)) != 0
		info.InPairing = (flags & (1 << 3)) != 0
		info.LEAudioSupported = (flags & (1 << 6)) != 0
		if pid, ok := ProductIDByBLEValue(info.BLEProductID); ok {
			info.ProductID = pid
		}
		return info, true

	case 0x00, 0x10: // Legacy format (+2..3 big-endian ProductID, +4 variant, +5 flags)
		if len(data) < 6 {
			return info, false
		}
		info.ProductID = binary.BigEndian.Uint16(data[2:4])
		info.Variant = data[4]
		info.InPairing = (data[5] & (1 << 7)) != 0
		info.AvailableConnect = true
		return info, info.ProductID != 0

	case 0x01: // BMAP 1.0.4 (+1 bleProductId, +2 low 4 bits variant, bit7 pairing)
		info.BLEProductID = int(data[1])
		info.Variant = data[2] & 0x0F
		info.InPairing = (data[2] & (1 << 7)) != 0
		info.AvailableConnect = true
		if pid, ok := ProductIDByBLEValue(info.BLEProductID); ok {
			info.ProductID = pid
		}
		return info, true

	case 0x02: // ITH 1.1.0 (+1 bleProductId, +2 low 4 bits variant, +3..18 16B GUID)
		info.BLEProductID = int(data[1])
		info.Variant = data[2] & 0x0F
		info.AvailableConnect = true
		if pid, ok := ProductIDByBLEValue(info.BLEProductID); ok {
			info.ProductID = pid
		}
		return info, true

	case 0x03: // Rio 1.1.0 (+1 bleProductId, +2 variant/pairing, +3 bit4 availableToConnect)
		info.BLEProductID = int(data[1])
		info.Variant = data[2] & 0x0F
		info.InPairing = (data[2] & (1 << 7)) != 0
		info.AvailableConnect = (data[3] & (1 << 4)) != 0
		if pid, ok := ProductIDByBLEValue(info.BLEProductID); ok {
			info.ProductID = pid
		}
		return info, true

	case 0x04: // ChargingCase broadcast (+1 bleProductId, +2 flags, +3 case%, +4 left%, +5 right%)
		if len(data) < 6 {
			return info, false
		}
		info.IsChargingCase = true
		info.BLEProductID = int(data[1])
		info.Variant = data[2] & 0x0F
		info.LeftInCase = (data[2] & (1 << 4)) != 0
		info.RightInCase = (data[2] & (1 << 5)) != 0
		info.LidOpen = (data[2] & (1 << 6)) != 0
		info.ChargerConnected = (data[2] & (1 << 7)) != 0
		if data[3] <= 100 {
			info.CaseBattery = int(data[3])
		}
		if data[4] <= 100 {
			info.LeftBattery = int(data[4])
		}
		if data[5] <= 100 {
			info.RightBattery = int(data[5])
		}
		if pid, ok := ProductIDByBLEValue(info.BLEProductID); ok {
			info.ProductID = pid
		}
		return info, true

	case 0x05: // Indy Hearing Assistance
		info.BLEProductID = int(data[1])
		info.Variant = data[2] & 0x0F
		info.InPairing = (data[2] & (1 << 7)) != 0
		if pid, ok := ProductIDByBLEValue(info.BLEProductID); ok {
			info.ProductID = pid
		}
		return info, true

	case 0x41: // Bragi 1.0.0 (+2 bleProductId + 200)
		info.BLEProductID = int(data[2]) + 200
		if pid, ok := ProductIDByBLEValue(info.BLEProductID); ok {
			info.ProductID = pid
		}
		return info, true
	}
	return info, false
}
