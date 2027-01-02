package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode"

	_ "github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"

	"cain.com/bosecontrol/internal/bmap"
)

func TestMain(m *testing.M) {
	nsgotest.Main(m)
}

func readDeviceOnEngine(app *nsgotest.App, inst *boseApp) bmap.DeviceState {
	var snap atomic.Value
	snap.Store(bmap.EmptyDeviceState())
	app.Post(func() {
		snap.Store(inst.device.GetUntracked())
	})
	app.Settle()
	return snap.Load().(bmap.DeviceState)
}

func TestFirstLaunchLetterAndDirectLevel1ControlsIOS(t *testing.T) {
	t.Setenv("BOSE_DEMO", "1")

	var inst *boseApp
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.SetTheme(monoCoreTheme())
		cx.Storage().RemoveItem("letter.seen.v1")
		inst = newBoseApp(cx)
		go inst.bt.Start()
		return inst.renderSurface(cx, false)
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS, SafeArea: core.Edges{Top: 59, Bottom: 34}}), nsgotest.Size(393, 852))

	// 1. First launch displays Letter to Users ("给用户的一封信") with stamp & CTA
	app.WaitFor("id:screen-letter", 3*time.Second)
	app.WaitFor("id:letter-stamp", 2*time.Second)
	app.Screenshot("01_letter")
	app.Press("id:btn-letter-start")

	// 2. Immediately lands on Level 1 cardless direct-control stream (zero launcher tiles!)
	app.WaitFor("id:screen-home", 3*time.Second)
	app.WaitFor("id:direct-control-stream", 3*time.Second)
	app.WaitFor("id:control-mode-strip", 2*time.Second)
	app.WaitFor("id:control-direct-anc", 2*time.Second)
	app.WaitFor("id:control-direct-spatial", 2*time.Second)
	app.WaitFor("id:control-direct-sources", 2*time.Second)
	app.WaitFor("id:control-direct-eq", 2*time.Second)
	app.WaitFor("id:control-direct-volume", 2*time.Second)
	app.Screenshot("02_home_ultra2")

	// 3. Direct 1-tap Noise tick & Wind Block toggle on Level 1
	app.Press("id:anc-tick-5")
	app.WaitFor("text:5 / 10", 2*time.Second)
	prevWind := readDeviceOnEngine(app, inst).WindBlock
	app.Press("id:btn-toggle-wind")
	if got := readDeviceOnEngine(app, inst).WindBlock; got == prevWind {
		t.Fatalf("expected wind block toggle to flip from %v", prevWind)
	}

	// 4. Direct 1-tap Spatial Audio switch on Level 1
	app.Press("id:btn-spatial-dynamic")
	if got := readDeviceOnEngine(app, inst).SpatialMode; got != 2 {
		t.Fatalf("expected SpatialMode=2, got %d", got)
	}

	// 5. Direct 1-tap Multipoint Audio Source connect/disconnect on Level 1
	app.Press("id:btn-source-2")
	srcs := readDeviceOnEngine(app, inst).Sources
	if len(srcs) < 3 || !srcs[2].Connected {
		t.Fatalf("expected 3rd audio source connected, got %+v", srcs)
	}

	// 6. Inline spatial unfold of 3-Band EQ while keeping Volume bar mounted!
	app.Press("id:btn-eq-expand")
	app.WaitFor("id:eq-inline-faders", 2*time.Second)
	app.WaitFor("id:control-direct-volume", 2*time.Second)
	app.Screenshot("03_home_eq_expanded")
	app.Press("id:btn-eq-collapse")

	// 7. Open New Custom Scene Mode Editor Half-Sheet & verify custom UTF-8 name input
	app.Press("id:btn-mode-add")
	app.WaitFor("id:sheet-mode-editor", 2*time.Second)
	app.WaitFor("id:input-scene-name", 2*time.Second)
	app.Type("id:input-scene-name", "深夜书房")
	app.Screenshot("04_sheet_mode_editor")
	app.Press("id:btn-scene-save")

	// 7b. Verify boseconnector://mode/* deep link switches active mode directly
	app.Post(func() {
		inst.handleIncomingLinks([]string{"boseconnector://mode/aware"})
	})
	app.Settle()
	if got := readDeviceOnEngine(app, inst).CurrentMode; got != 1 {
		t.Fatalf("expected CurrentMode=1 after deep link boseconnector://mode/aware, got %d", got)
	}

	// 8. Top-bar AirSend-style 1-tap peer switch to Earbuds -> renders L/R/Case battery & Single-Bud Auto Transparency!
	app.Press("id:peer-pill-demo-earbuds")
	app.WaitFor("id:hero-earbuds-battery", 3*time.Second)
	app.WaitFor("id:control-direct-autotrans", 2*time.Second)
	app.Screenshot("05_home_earbuds")

	// 9. Top-bar 1-tap switch to Ultra Open -> capability-driven UI hides ANC block completely!
	app.Press("id:peer-pill-demo-open")
	app.WaitForGone("id:control-direct-anc", 3*time.Second)
	app.Screenshot("06_home_ultra_open")
}

func TestLevel2InlinePreferencesSafetyChirpAndDiagnosticsAndroid(t *testing.T) {
	t.Setenv("BOSE_DEMO", "1")
	t.Setenv("BOSE_NO_SHARE_MODAL", "1")

	var inst *boseApp
	var dataDir string
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.SetTheme(monoCoreTheme())
		_ = cx.Storage().SetItem("letter.seen.v1", "1")
		dataDir = cx.DataDir()
		inst = newBoseApp(cx)
		go inst.bt.Start()
		return inst.renderSurface(cx, false)
	}, nsgotest.Environment(core.Environment{OS: core.OSAndroid, SafeArea: core.Edges{Top: 40, Bottom: 24}}), nsgotest.Size(412, 892))

	app.WaitFor("id:direct-control-stream", 3*time.Second)

	// Open Level 2 Preferences
	app.Press("id:btn-open-settings")
	app.WaitFor("id:screen-settings", 2*time.Second)
	app.Screenshot("07_settings")

	// Inline 1-tap Sidetone change without any Level 3 page
	app.ScrollIntoView("id:pref-chip-st-high")
	app.Press("id:pref-chip-st-high")
	if got := readDeviceOnEngine(app, inst).Sidetone.Mode; got != 1 {
		t.Fatalf("expected Sidetone.Mode=1, got %d", got)
	}

	// Safety Chirp gate: tapping Play Chirp opens anti-ear-hurt confirmation sheet before activating chirp!
	app.ScrollIntoView("id:btn-chirp-open-confirm")
	app.Press("id:btn-chirp-open-confirm")
	app.WaitFor("id:sheet-chirp-confirm", 2*time.Second)
	app.Screenshot("08_sheet_chirp_safety")
	if readDeviceOnEngine(app, inst).ChirpActive {
		t.Fatalf("chirp must NOT fire before user confirms headphones are off ears")
	}
	app.Press("id:btn-chirp-confirm-play")
	if !readDeviceOnEngine(app, inst).ChirpActive {
		t.Fatalf("expected ChirpActive=true after confirmation")
	}
	// Turn chirp back off immediately
	app.ScrollIntoView("id:btn-chirp-stop")
	app.Press("id:btn-chirp-stop")

	// Export diagnostics writes complete probe + JSONL log report
	app.ScrollIntoView("id:btn-export-diag")
	app.Press("id:btn-export-diag")
	diagPath := filepath.Join(dataDir, "diagnostics", "bose-connector-diagnostics.txt")
	raw, err := os.ReadFile(diagPath)
	if err != nil || len(raw) < 200 {
		t.Fatalf("expected exported diagnostics file >= 200B, err=%v len=%d", err, len(raw))
	}
}

func TestMacOSDualColumnWorkbenchAndMenuBarPopover(t *testing.T) {
	t.Setenv("BOSE_DEMO", "1")

	var inst *boseApp
	var actualDesktop bool
	var actualWidth core.Points
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		actualDesktop = cx.Env().Desktop() || cx.Env().Simulated()
		actualWidth = cx.Env().Window().Width
		cx.SetTheme(monoCoreTheme())
		_ = cx.Storage().SetItem("letter.seen.v1", "1")
		inst = newBoseApp(cx)
		go inst.bt.Start()
		return inst.renderSurface(cx, false)
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS}), nsgotest.Size(840, 624))

	if !actualDesktop || actualWidth < 700 {
		t.Skip("skipping 840pt macOS dual-column layout check on fixed-viewport mobile hardware")
	}

	// At 840x624 on macOS, renders Dual-Column Workbench with always-open 3-band EQ & Quick Prefs bar
	app.WaitFor("id:desktop-dual-workbench", 3*time.Second)
	app.WaitFor("id:desktop-sidebar", 2*time.Second)
	app.WaitFor("id:eq-inline-faders", 3*time.Second)
	app.WaitFor("id:desktop-quick-prefs-bar", 2*time.Second)
	app.WaitFor("id:desk-quick-resident", 2*time.Second)

	// Resize narrower to 394x548 -> smoothly adapts to single-column Menu Bar Popover layout!
	app.Resize(394, 548)
	app.WaitFor("id:screen-home", 2*time.Second)
	app.WaitFor("id:nav-peer-topbar", 2*time.Second)
}

func TestTenLanguageStampsAndUTF8ByteClamping(t *testing.T) {
	ensureHanddrawnAssets()
	for _, loc := range []string{"zh-Hans", "zh-Hant", "en-US", "ja-JP", "ko-KR", "de-DE", "fr-FR", "es-ES", "pl-PL", "ru-RU"} {
		tag := resolveStampLocaleTag(loc)
		raw, err := handdrawnStampsFS.ReadFile("assets/handdrawn/letter/stamps/stamp-" + tag + ".png")
		if err != nil || len(raw) < 1024 {
			t.Fatalf("missing embedded stamp for %s (%s): err=%v len=%d", loc, tag, err, len(raw))
		}
		if ink := darkenStampToObsidian(raw); len(ink) < 1024 {
			t.Fatalf("expected darkened obsidian stamp for %s", tag)
		}
		if chalk := invertStampToChalk(raw, stampWhitePNG); len(chalk) < 1024 {
			t.Fatalf("expected inverted chalk stamp for %s", tag)
		}
	}

	// Verify 32-byte UTF-8 mode name clamping never splits multi-byte CJK or Cyrillic runes
	cjkLong := "一二三四五六七八九十十一十二" // 14 * 3 = 42 bytes
	clamped := clampUTF8Bytes(cjkLong, 32)
	if len(clamped) != 30 || clamped != "一二三四五六七八九十" {
		t.Fatalf("expected 30-byte clean CJK clamp, got len=%d %q", len(clamped), clamped)
	}
	mixed := "AB" + "一二三四五六七八九十" + "中" // 2 + 30 + 3 = 35 bytes
	if got := clampUTF8Bytes(mixed, 32); len(got) != 32 || got != "AB一二三四五六七八九十" {
		t.Fatalf("expected exact 32-byte mixed clamp, got len=%d %q", len(got), got)
	}
}

func parseBMPCodepointsFromTTF(t *testing.T, data []byte) map[rune]bool {
	t.Helper()
	if len(data) < 12 {
		t.Fatalf("ttf too short: %d", len(data))
	}
	numTables := int(binary.BigEndian.Uint16(data[4:6]))
	var cmapOffset, cmapLen uint32
	for i := 0; i < numTables; i++ {
		rec := 12 + i*16
		tag := string(data[rec : rec+4])
		if tag == "cmap" {
			cmapOffset = binary.BigEndian.Uint32(data[rec+8 : rec+12])
			cmapLen = binary.BigEndian.Uint32(data[rec+12 : rec+16])
			break
		}
	}
	if cmapOffset == 0 || int(cmapOffset+cmapLen) > len(data) {
		t.Fatalf("missing or invalid cmap table")
	}
	cmap := data[cmapOffset : cmapOffset+cmapLen]
	numSub := int(binary.BigEndian.Uint16(cmap[2:4]))
	covered := make(map[rune]bool, 9200)
	for i := 0; i < numSub; i++ {
		rec := 4 + i*8
		subOff := int(binary.BigEndian.Uint32(cmap[rec+4 : rec+8]))
		if subOff+14 > len(cmap) {
			continue
		}
		format := binary.BigEndian.Uint16(cmap[subOff : subOff+2])
		if format != 4 {
			continue
		}
		segCount := int(binary.BigEndian.Uint16(cmap[subOff+6:subOff+8])) / 2
		endOff := subOff + 14
		startOff := endOff + 2 + segCount*2
		deltaOff := startOff + segCount*2
		rangeOff := deltaOff + segCount*2
		if rangeOff+segCount*2 > len(cmap) {
			continue
		}
		for s := 0; s < segCount; s++ {
			endCode := int(binary.BigEndian.Uint16(cmap[endOff+s*2 : endOff+s*2+2]))
			startCode := int(binary.BigEndian.Uint16(cmap[startOff+s*2 : startOff+s*2+2]))
			idDelta := int(int16(binary.BigEndian.Uint16(cmap[deltaOff+s*2 : deltaOff+s*2+2])))
			idRangeOffset := int(binary.BigEndian.Uint16(cmap[rangeOff+s*2 : rangeOff+s*2+2]))
			if startCode == 0xFFFF && endCode == 0xFFFF {
				continue
			}
			for cp := startCode; cp <= endCode; cp++ {
				var gid int
				if idRangeOffset == 0 {
					gid = (cp + idDelta) & 0xFFFF
				} else {
					glyphIdxOff := rangeOff + s*2 + idRangeOffset + (cp-startCode)*2
					if glyphIdxOff+2 <= len(cmap) {
						gid = int(binary.BigEndian.Uint16(cmap[glyphIdxOff : glyphIdxOff+2]))
						if gid != 0 {
							gid = (gid + idDelta) & 0xFFFF
						}
					}
				}
				if gid != 0 {
					covered[rune(cp)] = true
				}
			}
		}
		break
	}
	return covered
}

func TestUnifiedSingleFontFamilyAndFullLocaleCoverage(t *testing.T) {
	theme := monoCoreTheme()
	if theme.Sans != "Quiet Sketch" || theme.Mono != "Quiet Sketch" {
		t.Fatalf("expected single unified font family 'Quiet Sketch' for both Sans and Mono, got Sans=%q Mono=%q", theme.Sans, theme.Mono)
	}
	if strings.Contains(theme.Sans, ",") || strings.Contains(theme.Mono, ",") {
		t.Fatalf("multi-font fallback stack is prohibited: Sans=%q Mono=%q", theme.Sans, theme.Mono)
	}

	var registeredFamily string
	_ = nsgotest.Start(t, func(cx *core.Scope) core.Node {
		registeredFamily = registerQuietSketchFonts(cx)
		return core.Text{Content: "Quiet Sketch"}
	})
	if registeredFamily != "Quiet Sketch" {
		t.Fatalf("expected registerQuietSketchFonts to return 'Quiet Sketch', got %q", registeredFamily)
	}

	regBytes, err := handdrawnFontsFS.ReadFile("assets/handdrawn/fonts/QuietSketch-Regular.ttf")
	if err != nil {
		t.Fatalf("read QuietSketch-Regular.ttf: %v", err)
	}
	boldBytes, err := handdrawnFontsFS.ReadFile("assets/handdrawn/fonts/QuietSketch-Bold.ttf")
	if err != nil {
		t.Fatalf("read QuietSketch-Bold.ttf: %v", err)
	}
	regCmap := parseBMPCodepointsFromTTF(t, regBytes)
	boldCmap := parseBMPCodepointsFromTTF(t, boldBytes)
	if len(regCmap) < 8500 || len(boldCmap) < 8500 {
		t.Fatalf("expected >=8500 unified glyphs in Regular & Bold, got reg=%d bold=%d", len(regCmap), len(boldCmap))
	}

	scanGlobs := []string{"locales/*.yaml", "*.go", "internal/bmap/*.go"}
	var missingReg, missingBold []string
	seen := make(map[rune]bool)
	for _, pat := range scanGlobs {
		files, err := filepath.Glob(pat)
		if err != nil {
			t.Fatalf("glob %s: %v", pat, err)
		}
		for _, fp := range files {
			raw, err := os.ReadFile(fp)
			if err != nil {
				t.Fatalf("read %s: %v", fp, err)
			}
			for _, r := range string(raw) {
				if r <= 0x20 || unicode.IsControl(r) || r > 0xFFFF || seen[r] {
					continue
				}
				seen[r] = true
				if !regCmap[r] {
					missingReg = append(missingReg, string(r))
				}
				if !boldCmap[r] {
					missingBold = append(missingBold, string(r))
				}
			}
		}
	}
	if len(missingReg) > 0 || len(missingBold) > 0 {
		t.Fatalf("missing glyphs in Quiet Sketch! reg=%v bold=%v", missingReg, missingBold)
	}
}
