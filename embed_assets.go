package main

import (
	"bytes"
	"embed"
	"image"
	"image/color"
	"image/png"
	"path/filepath"
	"strings"
	"sync"

	"github.com/nsgo-dev/nsgo/core"

	"cain.com/bosecontrol/internal/bmap"
)

//go:embed assets/handdrawn/fonts/QuietSketch-Regular.ttf assets/handdrawn/fonts/QuietSketch-Bold.ttf
var handdrawnFontsFS embed.FS

//go:embed assets/handdrawn/icons/*.svg
var handdrawnIconsFS embed.FS

//go:embed assets/handdrawn/devices/*.svg
var handdrawnDevicesFS embed.FS

//go:embed assets/handdrawn/letter/*.svg
var handdrawnLetterFS embed.FS

//go:embed assets/handdrawn/letter/stamp-black.png
var stampBlackPNG []byte

//go:embed assets/handdrawn/letter/stamp-white.png
var stampWhitePNG []byte

//go:embed assets/handdrawn/letter/stamps/*.png
var handdrawnStampsFS embed.FS

//go:embed assets/handdrawn/brand/MenuBarTemplate.svg
var menuBarTemplateSVG []byte

var (
	assetsOnce     sync.Once
	iconCache      map[string]*core.SVG
	deviceLightSVG map[bmap.SilhouetteKind]*core.SVG
	deviceDarkSVG  map[bmap.SilhouetteKind]*core.SVG
	letterLightSVG map[string]*core.SVG
	letterDarkSVG  map[string]*core.SVG
	trayIconSVG    *core.SVG

	stampCacheMu   sync.Mutex
	stampInkCache  map[string][]byte
	stampDarkCache map[string][]byte
)

var darkSVGReplacer = strings.NewReplacer(
	"#111111", "#F5F5F5",
	"#111", "#F5F5F5",
	"#000000", "#F5F5F5",
	"#F2F2F2", "#222222",
	"#f2f2f2", "#222222",
	"#EFEFEF", "#202020",
	"#efefef", "#202020",
	"#EAEAEA", "#1E1E1E",
	"#eaeaea", "#1E1E1E",
	"#EBEBEB", "#212121",
	"#ebebeb", "#212121",
	"#E6E6E6", "#262626",
	"#e6e6e6", "#262626",
	"#EFEFED", "#202020",
	"#efefed", "#202020",
	"#F6F6F5", "#1A1A1A",
	"#F6F6F6", "#1A1A1A",
	"#FFFFFF", "#141414",
	"#ffffff", "#141414",
	"#767676", "#9A9A9A",
)

var currentColorReplacer = strings.NewReplacer(
	`fill="#111111"`, `fill="currentColor"`,
	`fill="#000000"`, `fill="currentColor"`,
	`stroke="#111111"`, `stroke="currentColor"`,
	`stroke="#000000"`, `stroke="currentColor"`,
)

func ensureHanddrawnAssets() {
	assetsOnce.Do(func() {
		iconCache = make(map[string]*core.SVG, 64)
		if entries, err := handdrawnIconsFS.ReadDir("assets/handdrawn/icons"); err == nil {
			for _, e := range entries {
				if e.IsDir() || !strings.HasSuffix(e.Name(), ".svg") {
					continue
				}
				raw, rerr := handdrawnIconsFS.ReadFile(filepath.Join("assets/handdrawn/icons", e.Name()))
				if rerr != nil {
					continue
				}
				norm := currentColorReplacer.Replace(string(raw))
				if svg, perr := core.ParseSVG([]byte(norm)); perr == nil {
					key := strings.TrimSuffix(e.Name(), ".svg")
					iconCache[key] = svg
				}
			}
		}

		deviceLightSVG = make(map[bmap.SilhouetteKind]*core.SVG, 8)
		deviceDarkSVG = make(map[bmap.SilhouetteKind]*core.SVG, 8)
		for _, kind := range []bmap.SilhouetteKind{
			bmap.SilhouetteOverEarUltra,
			bmap.SilhouetteOverEarClassic,
			bmap.SilhouetteOverEar700,
			bmap.SilhouetteEarbudsInEar,
			bmap.SilhouetteEarbudsOpenClip,
			bmap.SilhouetteAudioFrames,
			bmap.SilhouetteNeckband,
			bmap.SilhouettePortableSpeaker,
		} {
			raw, err := handdrawnDevicesFS.ReadFile("assets/handdrawn/devices/" + string(kind) + ".svg")
			if err != nil {
				continue
			}
			if lsvg, err := core.ParseSVG(raw); err == nil {
				deviceLightSVG[kind] = lsvg
			}
			if dsvg, err := core.ParseSVG([]byte(darkSVGReplacer.Replace(string(raw)))); err == nil {
				deviceDarkSVG[kind] = dsvg
			}
		}

		letterLightSVG = make(map[string]*core.SVG, 4)
		letterDarkSVG = make(map[string]*core.SVG, 4)
		for _, name := range []string{
			"letter-step1-bluetooth",
			"letter-step2-direct-tune",
			"letter-step3-pure-local",
			"letter-empty-resting",
		} {
			raw, err := handdrawnLetterFS.ReadFile("assets/handdrawn/letter/" + name + ".svg")
			if err != nil {
				continue
			}
			if lsvg, err := core.ParseSVG(raw); err == nil {
				letterLightSVG[name] = lsvg
			}
			if dsvg, err := core.ParseSVG([]byte(darkSVGReplacer.Replace(string(raw)))); err == nil {
				letterDarkSVG[name] = dsvg
			}
		}

		if len(menuBarTemplateSVG) > 0 {
			norm := currentColorReplacer.Replace(string(menuBarTemplateSVG))
			if svg, err := core.ParseSVG([]byte(norm)); err == nil {
				trayIconSVG = svg
			}
		}
		stampInkCache = make(map[string][]byte, 10)
		stampDarkCache = make(map[string][]byte, 10)
	})
}

func darkenStampToObsidian(srcPNG []byte) []byte {
	if len(srcPNG) == 0 {
		return srcPNG
	}
	img, err := png.Decode(bytes.NewReader(srcPNG))
	if err != nil {
		return srcPNG
	}
	b := img.Bounds()
	out := image.NewNRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if c.A == 0 {
				continue
			}
			lum := (int(c.R)*299 + int(c.G)*587 + int(c.B)*114) / 1000
			ink := 255 - lum
			boosted := min(255, ink*145/100)
			alpha := uint8((int(c.A) * boosted) / 255)
			if alpha < 16 && c.A > 180 && lum < 225 {
				alpha = uint8(min(255, int(c.A)*75/100))
			}
			out.SetNRGBA(x, y, color.NRGBA{R: 0x11, G: 0x11, B: 0x11, A: alpha})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, out); err != nil {
		return srcPNG
	}
	return buf.Bytes()
}

func invertStampToChalk(srcPNG, fallback []byte) []byte {
	if len(srcPNG) == 0 {
		return fallback
	}
	img, err := png.Decode(bytes.NewReader(srcPNG))
	if err != nil {
		return fallback
	}
	b := img.Bounds()
	out := image.NewNRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if c.A == 0 {
				continue
			}
			// Convert dark Xuan-ink strokes to crisp #F5F5F5 chalk white while keeping textured alpha
			lum := (int(c.R)*299 + int(c.G)*587 + int(c.B)*114) / 1000
			inkDensity := uint8(255 - lum)
			alpha := uint8((int(c.A) * int(inkDensity)) / 255)
			if alpha < 12 && c.A > 180 && lum < 220 {
				alpha = c.A
			}
			out.SetNRGBA(x, y, color.NRGBA{R: 0xF5, G: 0xF5, B: 0xF5, A: alpha})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, out); err != nil {
		return fallback
	}
	return buf.Bytes()
}

func resolveStampLocaleTag(loc string) string {
	low := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(loc), "_", "-"))
	switch {
	case strings.HasPrefix(low, "zh-hant"), strings.HasPrefix(low, "zh-tw"), strings.HasPrefix(low, "zh-hk"), strings.HasPrefix(low, "zh-mo"):
		return "zh-Hant"
	case strings.HasPrefix(low, "zh"):
		return "zh-Hans"
	case strings.HasPrefix(low, "ja"):
		return "ja"
	case strings.HasPrefix(low, "ko"):
		return "ko"
	case strings.HasPrefix(low, "de"):
		return "de"
	case strings.HasPrefix(low, "fr"):
		return "fr"
	case strings.HasPrefix(low, "es"):
		return "es"
	case strings.HasPrefix(low, "pl"):
		return "pl"
	case strings.HasPrefix(low, "ru"), strings.HasPrefix(low, "uk"), strings.HasPrefix(low, "be"):
		return "ru"
	default:
		return "en"
	}
}

func localizedStampPNG(cx *core.Scope, dark bool) []byte {
	ensureHanddrawnAssets()
	loc := ""
	if cx != nil {
		loc = cx.Env().Locale()
	}
	tag := resolveStampLocaleTag(loc)

	stampCacheMu.Lock()
	defer stampCacheMu.Unlock()

	if dark {
		if b, ok := stampDarkCache[tag]; ok && len(b) > 0 {
			return b
		}
	} else {
		if b, ok := stampInkCache[tag]; ok && len(b) > 0 {
			return b
		}
	}

	raw, err := handdrawnStampsFS.ReadFile("assets/handdrawn/letter/stamps/stamp-" + tag + ".png")
	if err != nil || len(raw) == 0 {
		raw, _ = handdrawnStampsFS.ReadFile("assets/handdrawn/letter/stamps/stamp-en.png")
	}
	if len(raw) > 0 {
		ink := darkenStampToObsidian(raw)
		chalk := invertStampToChalk(raw, stampWhitePNG)
		stampInkCache[tag] = ink
		stampDarkCache[tag] = chalk
		if dark {
			return chalk
		}
		return ink
	}
	if dark {
		return stampWhitePNG
	}
	return stampBlackPNG
}

func handIcon(name string) *core.SVG {
	ensureHanddrawnAssets()
	if svg := iconCache[name]; svg != nil {
		return svg
	}
	return iconCache["nav-devices"]
}

func deviceIllustrationSVG(kind bmap.SilhouetteKind, dark bool) *core.SVG {
	ensureHanddrawnAssets()
	if kind == "" {
		kind = bmap.SilhouetteOverEarUltra
	}
	if dark {
		if svg := deviceDarkSVG[kind]; svg != nil {
			return svg
		}
	}
	if svg := deviceLightSVG[kind]; svg != nil {
		return svg
	}
	return deviceLightSVG[bmap.SilhouetteOverEarUltra]
}

func letterIllustrationSVG(name string, dark bool) *core.SVG {
	ensureHanddrawnAssets()
	if dark {
		if svg := letterDarkSVG[name]; svg != nil {
			return svg
		}
	}
	return letterLightSVG[name]
}

func registerQuietSketchFonts(cx *core.Scope) string {
	var families []string
	seen := make(map[string]bool, 2)
	for _, path := range []string{
		"assets/handdrawn/fonts/QuietSketch-Regular.ttf",
		"assets/handdrawn/fonts/QuietSketch-Bold.ttf",
	} {
		if raw, err := handdrawnFontsFS.ReadFile(path); err == nil {
			if names, rerr := cx.RegisterFont(raw); rerr == nil {
				for _, nm := range names {
					nm = strings.TrimSpace(nm)
					if nm != "" && !seen[nm] {
						seen[nm] = true
						families = append(families, nm)
					}
				}
			}
		}
	}
	if len(families) == 0 {
		return unifiedAppFontFamily
	}
	return strings.Join(families, ", ")
}
