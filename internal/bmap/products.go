package bmap

import (
	_ "embed"
	"encoding/json"
	"strings"
	"sync"
)

//go:embed products_13_4_2.json
var embeddedProductsJSON []byte

type SilhouetteKind string

const (
	SilhouetteOverEarUltra    SilhouetteKind = "over-ear-ultra"
	SilhouetteOverEarClassic  SilhouetteKind = "over-ear-classic"
	SilhouetteOverEar700      SilhouetteKind = "over-ear-700"
	SilhouetteEarbudsInEar    SilhouetteKind = "earbuds-in-ear"
	SilhouetteEarbudsOpenClip SilhouetteKind = "earbuds-open-clip"
	SilhouetteAudioFrames     SilhouetteKind = "audio-frames"
	SilhouetteNeckband        SilhouetteKind = "neckband"
	SilhouettePortableSpeaker SilhouetteKind = "portable-speaker"
)

type ProductMeta struct {
	CodeName     string         `json:"name"`
	BLEValue     int            `json:"bleValue"`
	ProductID    uint16         `json:"productId"`
	OriginalName string         `json:"originalName"`
	ProductIDHex string         `json:"productIdHex"`
	Silhouette   SilhouetteKind `json:"-"`
	IsEarbuds    bool           `json:"-"`
}

var (
	catalogOnce sync.Once
	byProductID map[uint16]ProductMeta
	byBLEValue  map[int]uint16
)

func classifySilhouette(name, code string) (SilhouetteKind, bool) {
	low := strings.ToLower(name + " " + code)
	switch {
	case strings.Contains(low, "open"):
		return SilhouetteEarbudsOpenClip, true
	case strings.Contains(low, "frames") || strings.Contains(low, "tempo") || strings.Contains(low, "soprano") || strings.Contains(low, "tenor") || strings.Contains(low, "alto") || strings.Contains(low, "rondo"):
		return SilhouetteAudioFrames, false
	case strings.Contains(low, "earbuds") || strings.Contains(low, "sleepbuds") || strings.Contains(low, "soundsport free") || strings.Contains(low, "hearphones") && strings.Contains(low, "bud"):
		return SilhouetteEarbudsInEar, true
	case strings.Contains(low, "quietcontrol") || strings.Contains(low, "neck") || strings.Contains(low, "hearphones") || strings.Contains(low, "soundsport wireless"):
		return SilhouetteNeckband, false
	case strings.Contains(low, "700"):
		return SilhouetteOverEar700, false
	case strings.Contains(low, "ultra"):
		return SilhouetteOverEarUltra, false
	case strings.Contains(low, "soundlink") && !strings.Contains(low, "ae2") && !strings.Contains(low, "around-ear") && !strings.Contains(low, "on-ear") ||
		strings.Contains(low, "speaker") || strings.Contains(low, "soundbar") || strings.Contains(low, "revolve") || strings.Contains(low, "flex") || strings.Contains(low, "micro") || strings.Contains(low, "max") || strings.Contains(low, "portable") || strings.Contains(low, "s1") || strings.Contains(low, "l1"):
		return SilhouettePortableSpeaker, false
	default:
		return SilhouetteOverEarClassic, false
	}
}

func ensureCatalog() {
	catalogOnce.Do(func() {
		byProductID = make(map[uint16]ProductMeta, 128)
		byBLEValue = make(map[int]uint16, 128)
		var doc struct {
			Products []ProductMeta `json:"products"`
		}
		if err := json.Unmarshal(embeddedProductsJSON, &doc); err == nil {
			for _, p := range doc.Products {
				p.Silhouette, p.IsEarbuds = classifySilhouette(p.OriginalName, p.CodeName)
				if p.ProductID != 0 {
					byProductID[p.ProductID] = p
				}
				if p.BLEValue >= 0 && p.ProductID != 0 {
					byBLEValue[p.BLEValue] = p.ProductID
				}
			}
		}
	})
}

func LookupProduct(productID uint16) (ProductMeta, bool) {
	ensureCatalog()
	p, ok := byProductID[productID]
	return p, ok
}

func ProductIDByBLEValue(bleVal int) (uint16, bool) {
	ensureCatalog()
	pid, ok := byBLEValue[bleVal]
	return pid, ok
}

func InferSilhouetteByName(deviceName string) (SilhouetteKind, bool) {
	return classifySilhouette(deviceName, "")
}

func IsLikelyBoseName(name string) bool {
	low := strings.ToLower(NormalizeAdvertisingName(name))
	for _, kw := range []string{"bose", "quietcomfort", "qc35", "qc45", "qc ultra", "nc 700", "700", "soundsport", "soundlink", "ultra open"} {
		if strings.Contains(low, kw) {
			return true
		}
	}
	return false
}
