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

	// 1. First launch pushes Letter to Users on top of Home in base.Nav stack (no stamp, back button available)
	app.WaitFor("id:screen-letter", 3*time.Second)
	app.WaitFor("id:btn-letter-back", 2*time.Second)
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
	diagPath := filepath.Join(dataDir, "diagnostics", "connector-diagnostics.txt")
	raw, err := os.ReadFile(diagPath)
	if err != nil || len(raw) < 200 {
		t.Fatalf("expected exported diagnostics file >= 200B, err=%v len=%d", err, len(raw))
	}
}

func TestMacOSDualColumnWorkbenchAndMenuBarPopover(t *testing.T) {
	t.Setenv("BOSE_DEMO", "1")

	var inst *boseApp
	var actualWidth core.Points
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		actualWidth = cx.Env().Window().Width
		cx.SetTheme(monoCoreTheme())
		_ = cx.Storage().SetItem("letter.seen.v1", "1")
		inst = newBoseApp(cx)
		go inst.bt.Start()
		return inst.renderSurface(cx, false)
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS}), nsgotest.Size(840, 624))

	if actualWidth < 700 {
		t.Skip("skipping 840pt macOS dual-column layout check on fixed-viewport mobile hardware")
	}

	// At 840x624 on macOS, renders Dual-Column Workbench with always-open 3-band EQ & Quick Prefs bar (including macOS menu-bar resident pill)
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

func TestFoldableIPhoneDuoAndIPadAdaptiveWorkbench(t *testing.T) {
	t.Setenv("BOSE_DEMO", "1")

	var inst *boseApp
	var actualWidth core.Points
	// Start on iPhone Duo folded outer display: 466x678pt (@3x 1398x2034px, idiom=phone)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		actualWidth = cx.Env().Window().Width
		cx.SetTheme(monoCoreTheme())
		_ = cx.Storage().SetItem("letter.seen.v1", "1")
		inst = newBoseApp(cx)
		go inst.bt.Start()
		return inst.renderSurface(cx, false)
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS, SafeArea: core.Edges{Top: 54, Bottom: 34}}), nsgotest.Size(466, 678))

	if actualWidth != 466 {
		t.Skip("skipping dynamic resizable viewport test on fixed-viewport device runner")
	}

	// 1. Folded outer display (466x678pt < 700pt): renders single-column thumb stream
	app.WaitFor("id:screen-home", 3*time.Second)
	app.WaitFor("id:nav-peer-topbar", 2*time.Second)
	app.WaitFor("id:direct-control-stream", 2*time.Second)

	// Set ANC to 7 on folded screen and verify live state persists seamlessly across fold/unfold transitions
	app.Press("id:anc-tick-7")
	app.WaitFor("text:7 / 10", 2*time.Second)

	// 2. Unfold iPhone Duo to inner book-fold display (951x669pt @3x 2853x2007px):
	//    transitions live to Dual-Column Workbench with auto-expanded EQ and omits macOS-only menu bar resident pill!
	app.Resize(951, 669)
	app.WaitFor("id:desktop-dual-workbench", 2*time.Second)
	app.WaitFor("id:desktop-sidebar", 2*time.Second)
	app.WaitFor("id:eq-inline-faders", 2*time.Second)
	app.WaitFor("id:desktop-quick-prefs-bar", 2*time.Second)
	app.WaitForGone("id:desk-quick-resident", 1*time.Second)
	if got := readDeviceOnEngine(app, inst).CncStep; got != 7 {
		t.Fatalf("expected CncStep=7 preserved across unfold transition, got %d", got)
	}

	// 3. Rotate unfolded iPhone Duo vertically (669x951pt < 700pt) -> centered 560pt single-column stream
	app.Resize(669, 951)
	app.WaitFor("id:screen-home", 2*time.Second)
	app.WaitFor("id:nav-peer-topbar", 2*time.Second)

	// 4. iPad Pro 13-inch landscape (1366x1024pt) -> Dual-Column Workbench, then narrow Split View (420x1024pt) -> single-column
	app.Resize(1366, 1024)
	app.WaitFor("id:desktop-dual-workbench", 2*time.Second)
	app.WaitForGone("id:desk-quick-resident", 1*time.Second)
	app.Resize(420, 1024)
	app.WaitFor("id:screen-home", 2*time.Second)
}

func TestAppLanguageInlineSwitchingAndPersistence(t *testing.T) {
	t.Setenv("BOSE_DEMO", "1")

	var inst *boseApp
	var storedLocale atomic.Value
	storedLocale.Store("")
	var rootScope *core.Scope

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		rootScope = cx
		cx.SetTheme(monoCoreTheme())
		cx.Storage().RemoveItem("letter.seen.v1")
		cx.Storage().RemoveItem("app.locale")
		inst = newBoseApp(cx)
		go inst.bt.Start()
		return inst.renderSurface(cx, false)
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Locale: "en-US", SafeArea: core.Edges{Top: 59, Bottom: 34}}), nsgotest.Size(393, 852))

	readStored := func() string {
		app.Post(func() {
			v, _ := rootScope.Storage().GetItem("app.locale")
			storedLocale.Store(v)
		})
		app.Settle()
		return storedLocale.Load().(string)
	}

	// 1. Switch language inline directly on First-Launch Letter screen
	app.WaitFor("id:screen-letter", 3*time.Second)
	app.Press("id:btn-letter-lang")
	app.WaitFor("id:letter-lang-picker", 2*time.Second)
	app.Press("id:letter-lang-ja")
	app.WaitFor("text:使い始める前に", 2*time.Second)
	app.WaitForGone("id:letter-lang-picker", 2*time.Second)
	if got := readStored(); got != "ja" {
		t.Fatalf("expected stored app.locale='ja', got %q", got)
	}

	// 2. Enter Level 1 Home (still in Japanese) -> open Level 2 Settings and switch across all 10 languages + System
	app.Press("id:btn-letter-start")
	app.WaitFor("text:ノイズ制御", 3*time.Second)
	app.Press("id:btn-open-settings")
	app.WaitFor("id:screen-settings", 2*time.Second)
	app.WaitFor("id:pref-row-language", 2*time.Second)

	cases := []struct {
		id       string
		code     string
		expected string
	}{
		{"pref-lang-zh-Hans", "zh-Hans", "操控与连接"},
		{"pref-lang-zh-Hant", "zh-Hant", "操控與連線"},
		{"pref-lang-ko", "ko", "조작 및 연결"},
		{"pref-lang-de", "de", "Steuerung & Verbindung"},
		{"pref-lang-fr", "fr", "Commandes et connexion"},
		{"pref-lang-es", "es", "Controles y conexión"},
		{"pref-lang-pl", "pl", "Sterowanie i połączenie"},
		{"pref-lang-ru", "ru", "Управление и связь"},
		{"pref-lang-en", "en", "Controls & Connection"},
	}
	for _, tc := range cases {
		app.ScrollIntoView("id:" + tc.id)
		app.Press("id:" + tc.id)
		app.WaitFor("text:"+tc.expected, 2*time.Second)
		if got := readStored(); got != tc.code {
			t.Fatalf("expected stored app.locale=%q, got %q", tc.code, got)
		}
	}

	// Reset to Follow System -> clears storage key and falls back to host en-US
	app.ScrollIntoView("id:pref-lang-system")
	app.Press("id:pref-lang-system")
	app.WaitFor("text:Controls & Connection", 2*time.Second)
	if got := readStored(); got != "" {
		t.Fatalf("expected empty stored app.locale for Follow System, got %q", got)
	}

	// 3. Verify saved locale restores immediately on cold boot
	app2 := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.SetTheme(monoCoreTheme())
		_ = cx.Storage().SetItem("letter.seen.v1", "1")
		_ = cx.Storage().SetItem("app.locale", "zh-Hans")
		inst2 := newBoseApp(cx)
		go inst2.bt.Start()
		return inst2.renderSurface(cx, false)
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Locale: "en-US"}), nsgotest.Size(393, 852))

	app2.WaitFor("text:消噪", 3*time.Second)
	app2.WaitFor("text:沉浸音频", 2*time.Second)
}

func TestNavigationStackBackFromLetterAndSettings(t *testing.T) {
	t.Setenv("BOSE_DEMO", "1")

	var inst *boseApp
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.SetTheme(monoCoreTheme())
		_ = cx.Storage().SetItem("letter.seen.v1", "1")
		inst = newBoseApp(cx)
		go inst.bt.Start()
		return inst.renderSurface(cx, false)
	}, nsgotest.Environment(core.Environment{OS: core.OSAndroid, SafeArea: core.Edges{Top: 40, Bottom: 24}}), nsgotest.Size(412, 892))

	app.WaitFor("id:screen-home", 3*time.Second)

	// Push Letter from Home top bar, then pop back via top-left back button
	app.Press("id:btn-open-letter")
	app.WaitFor("id:screen-letter", 2*time.Second)
	var depth int
	app.Post(func() { depth = inst.nav.Depth() })
	app.Settle()
	if depth != 1 {
		t.Fatalf("expected nav stack depth=1 on Letter, got %d", depth)
	}
	app.Press("id:btn-letter-back")
	app.WaitFor("id:screen-home", 2*time.Second)

	// Push Settings -> Push Letter (depth=2), then pop Letter back to Settings, then pop Settings back to Home
	app.Press("id:btn-open-settings")
	app.WaitFor("id:screen-settings", 2*time.Second)
	app.ScrollIntoView("id:btn-reopen-letter")
	app.Press("id:btn-reopen-letter")
	app.WaitFor("id:screen-letter", 2*time.Second)
	app.Post(func() { depth = inst.nav.Depth() })
	app.Settle()
	if depth != 2 {
		t.Fatalf("expected nav stack depth=2 on Home->Settings->Letter, got %d", depth)
	}

	// Simulate swipe-back pop (nav.Pop(1)) from Letter -> lands back on Settings
	app.Post(func() { inst.popRoute() })
	app.Settle()
	app.WaitFor("id:screen-settings", 2*time.Second)

	// Pop Settings -> lands back on Home (depth=0)
	app.Press("id:btn-settings-back")
	app.WaitFor("id:screen-home", 2*time.Second)
	app.Post(func() { depth = inst.nav.Depth() })
	app.Settle()
	if depth != 0 {
		t.Fatalf("expected nav stack depth=0 after returning Home, got %d", depth)
	}
}

func TestIOSWaitingScanConnectingAndRescanConnectFlow(t *testing.T) {
	t.Setenv("BOSE_DEMO", "waiting")

	var inst *boseApp
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.SetTheme(monoCoreTheme())
		_ = cx.Storage().SetItem("letter.seen.v1", "1")
		_ = cx.Storage().SetItem("app.locale", "zh-Hans")
		inst = newBoseApp(cx)
		go inst.bt.Start()
		return inst.renderSurface(cx, false)
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Locale: "zh-Hans", SafeArea: core.Edges{Top: 59, Bottom: 34}}), nsgotest.Size(393, 852))

	app.WaitFor("id:screen-waiting", 2*time.Second)

	// 1. Live scanning state updates empty body title immediately
	app.Post(func() {
		inst.btScanning.Set(true)
	})
	app.Settle()
	app.WaitFor("text:正在搜索耳机", 2*time.Second)

	// 2. Live connecting state transitions both top pill & main waiting view out of sleeping state
	app.Post(func() {
		inst.btScanning.Set(false)
		inst.btConnectingID.Set("demo-ultra2")
		inst.btConnectingName.Set("QC Ultra 2")
	})
	app.Settle()
	app.WaitFor("text:QC Ultra 2 · 连接中", 2*time.Second)
	app.WaitFor("text:正在连接 QC Ultra 2", 2*time.Second)

	// 3. Pressing Rescan actively connects the discovered headset and lands on Level 1 direct controls
	app.Press("id:btn-scan-now")
	app.WaitFor("id:direct-control-stream", 3*time.Second)
	if !readDeviceOnEngine(app, inst).Ready {
		t.Fatalf("expected device Ready=true after pressing Rescan")
	}
}

func TestUTF8ByteClampingAndCleanUserCopy(t *testing.T) {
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

	// Guard against internal developer jargon leaking back into user-facing locale files
	bannedSubstrings := []string{
		"2.5", "2,5", "宽限", "寬限", "grace window",
		"本地日志就绪", "本地日誌就緒", "local logs ready",
		"项回包正常", "項回包正常", "probes ready",
		"纯本地直连", "純本地直連", "槽位 {", "Slot {",
	}
	files, err := filepath.Glob("locales/*.yaml")
	if err != nil || len(files) != 10 {
		t.Fatalf("expected 10 locale yaml files, err=%v count=%d", err, len(files))
	}
	for _, fp := range files {
		raw, err := os.ReadFile(fp)
		if err != nil {
			t.Fatalf("read %s: %v", fp, err)
		}
		txt := string(raw)
		for _, bad := range bannedSubstrings {
			if strings.Contains(txt, bad) {
				t.Fatalf("forbidden developer jargon %q found in %s", bad, fp)
			}
		}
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
