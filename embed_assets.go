package main

import (
	"embed"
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

//go:embed assets/handdrawn/letter/letter-empty-resting.svg
var handdrawnLetterFS embed.FS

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

		letterLightSVG = make(map[string]*core.SVG, 1)
		letterDarkSVG = make(map[string]*core.SVG, 1)
		if raw, err := handdrawnLetterFS.ReadFile("assets/handdrawn/letter/letter-empty-resting.svg"); err == nil {
			if lsvg, err := core.ParseSVG(raw); err == nil {
				letterLightSVG["letter-empty-resting"] = lsvg
			}
			if dsvg, err := core.ParseSVG([]byte(darkSVGReplacer.Replace(string(raw)))); err == nil {
				letterDarkSVG["letter-empty-resting"] = dsvg
			}
		}

		if len(menuBarTemplateSVG) > 0 {
			norm := currentColorReplacer.Replace(string(menuBarTemplateSVG))
			if svg, err := core.ParseSVG([]byte(norm)); err == nil {
				trayIconSVG = svg
			}
		}
	})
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
