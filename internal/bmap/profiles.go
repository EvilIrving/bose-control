package bmap

// CncWritePath enumerates how different Bose firmware generations accept noise-cancellation writes.
type CncWritePath string

const (
	CncViaAudioSettings CncWritePath = "audioSettings" // [31.10] 5-byte live settings
	CncViaDirect        CncWritePath = "cncDirect"     // [1.5] 2-byte direct CNC
	CncViaAnr           CncWritePath = "anr"           // [1.6] 4-mode legacy ANR (QC35)
)

// Profile captures verified firmware-level protocol layout differences without scattering `if model == ...` across UI or session logic.
type Profile struct {
	ID              string
	ProductIDs      []uint16
	InitPacket      []byte // Required initial probe packet before firmware answers other commands (QC35/QC45: [0.1] GET)
	CncPaths        []CncWritePath
	HasAudioSetting bool // [31.10]
	ModeConfigLen   int  // 0 if block 0x1F unsupported
	ModeWriteLen    int  // 40 (with ancToggle), 39 (prince), or 0 (read-only modes)
	WindOffset      int  // 45 on verified Ultra 2 HP, 46 on official 13.4.2 / prince
	HasAncToggle    bool
	PresetSlots     []uint8
	EditableSlots   []uint8
	IsEarbuds       bool
	SkipFeatures    map[string]bool
	Evidence        string
}

var DefaultProfile = Profile{
	ID:              "default",
	CncPaths:        []CncWritePath{CncViaAudioSettings, CncViaDirect},
	HasAudioSetting: true,
	ModeConfigLen:   48,
	ModeWriteLen:    40,
	WindOffset:      46,
	HasAncToggle:    true,
	PresetSlots:     []uint8{0, 1, 2, 3},
	EditableSlots:   []uint8{4, 5, 6, 7, 8, 9, 10},
	Evidence:        "Default full-capability fallback: probe all blocks, render only features that reply",
}

var KnownProfiles = []Profile{
	{
		ID:              "ultra2",
		ProductIDs:      []uint16{0x4082, 0x4083, 0x4066},
		CncPaths:        []CncWritePath{CncViaAudioSettings, CncViaDirect},
		HasAudioSetting: true,
		ModeConfigLen:   48,
		ModeWriteLen:    40,
		WindOffset:      45,
		HasAncToggle:    true,
		PresetSlots:     []uint8{0, 1, 2, 3},
		EditableSlots:   []uint8{4, 5, 6, 7, 8, 9, 10},
		Evidence:        "Verified on QC Ultra 2 HP (8.2.20): [31.10] live CNC/Spatial/Wind, 48B [31.6] STATUS, 40B write",
	},
	{
		ID:              "ultra2-earbuds",
		ProductIDs:      []uint16{0x4062, 0x4072, 0x4064},
		CncPaths:        []CncWritePath{CncViaAudioSettings, CncViaDirect},
		HasAudioSetting: true,
		ModeConfigLen:   48,
		ModeWriteLen:    40,
		WindOffset:      45,
		HasAncToggle:    true,
		IsEarbuds:       true,
		PresetSlots:     []uint8{0, 1, 2, 3},
		EditableSlots:   []uint8{4, 5, 6, 7, 8, 9, 10},
		Evidence:        "Verified on QC Ultra Earbuds: L/R/Case component batteries + [1.16] Auto-Transparency",
	},
	{
		ID:              "prince",
		ProductIDs:      []uint16{0x4075, 0x4039},
		InitPacket:      Get(FBlockProductInfo, FuncBmapVersion),
		CncPaths:        []CncWritePath{CncViaDirect},
		HasAudioSetting: false,
		ModeConfigLen:   47,
		ModeWriteLen:    39,
		WindOffset:      46,
		HasAncToggle:    false,
		PresetSlots:     []uint8{0, 1},
		EditableSlots:   []uint8{2, 3},
		Evidence:        "QC Headphones / QC45: requires [0.1] init, 47B STATUS (wind=46), 39B write",
	},
	{
		ID:              "qc35",
		ProductIDs:      []uint16{0x400C, 0x4020},
		InitPacket:      Get(FBlockProductInfo, FuncBmapVersion),
		CncPaths:        []CncWritePath{CncViaAnr},
		HasAudioSetting: false,
		ModeConfigLen:   0,
		ModeWriteLen:    0,
		WindOffset:      46,
		HasAncToggle:    false,
		SkipFeatures: map[string]bool{
			"eq": true, "multipoint": true, "autoPlay": true, "autoAnswer": true, "modes": true, "favorites": true, "spatial": true,
		},
		Evidence: "Verified on QC35 fw 4.8.1: [1.6] 4-step ANR (Off/High/Wind/Low), no block 0x1F or EQ",
	},
	{
		ID:              "qc-earbuds",
		ProductIDs:      []uint16{0x402F},
		CncPaths:        []CncWritePath{CncViaDirect},
		HasAudioSetting: false,
		ModeConfigLen:   44,
		ModeWriteLen:    0,
		WindOffset:      46,
		HasAncToggle:    false,
		IsEarbuds:       true,
		PresetSlots:     []uint8{0, 1},
		EditableSlots:   nil,
		Evidence:        "Verified on QC Earbuds 1st Gen fw 2.0.7: [1.5] direct CNC, read-only modes",
	},
	{
		ID:              "ultra-open",
		ProductIDs:      []uint16{0x4068},
		CncPaths:        nil,
		HasAudioSetting: false,
		ModeConfigLen:   48,
		ModeWriteLen:    40,
		WindOffset:      46,
		HasAncToggle:    false,
		IsEarbuds:       true,
		SkipFeatures:    map[string]bool{"cnc": true, "anr": true},
		Evidence:        "Verified on Ultra Open Earbuds fw 4.0.22: open-ear acoustic design without ANC/CNC, supports EQ, Modes, Spatial & Multipoint",
	},
}

func ProfileFor(productID uint16) Profile {
	if productID != 0 {
		for _, p := range KnownProfiles {
			for _, id := range p.ProductIDs {
				if id == productID {
					return p
				}
			}
		}
	}
	p := DefaultProfile
	if meta, ok := LookupProduct(productID); ok && meta.IsEarbuds {
		p.IsEarbuds = true
	}
	return p
}

func (p Profile) Supports(feature string) bool {
	if p.SkipFeatures != nil && p.SkipFeatures[feature] {
		return false
	}
	switch feature {
	case "modes":
		return p.ModeConfigLen > 0
	case "audioSettings":
		return p.HasAudioSetting
	case "ancToggle":
		return p.HasAncToggle
	case "cnc":
		return len(p.CncPaths) > 0
	default:
		return true
	}
}
