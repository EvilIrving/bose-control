package main

import (
	"context"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/i18n"
	"github.com/nsgo-dev/nsgo/mobile"
	"github.com/nsgo-dev/nsgo/ui"

	"cain.com/bosecontrol/internal/bmap"
	"cain.com/bosecontrol/locales"
)

type pageRoute uint8

const (
	routeLetter pageRoute = iota
	routeHome
	routeSettings
)

type rxAttacher interface {
	Attach(onRx func([]byte))
}

type bleRxAttacher interface {
	AttachBLERx(onRx func([]byte))
}

type boseApp struct {
	cx         *core.Scope
	sketchFont string
	diag       *bmap.DiagLogger
	probe      *bmap.ProbeReport
	bt         BTDriver

	sessMu     sync.Mutex
	sess       *bmap.Session
	sessCancel context.CancelFunc
	graceTimer *time.Timer

	// Reactive UI signals (read/written exclusively on NSGo engine goroutine)
	nav              *base.Nav[pageRoute]
	peers            *core.Signal[[]PeerHeadset]
	activePeerID     *core.Signal[string]
	btScanning       *core.Signal[bool]
	btConnectingID   *core.Signal[string]
	btConnectingName *core.Signal[string]
	device           *core.Signal[bmap.DeviceState]
	eqExpanded     *core.Signal[bool]
	modeSheetOpen  *core.Signal[bool]
	modeDraft      *core.Signal[bmap.ModeSlot]
	modeDraftIsNew *core.Signal[bool]
	chirpSheetOpen *core.Signal[bool]
	renameDraft    *core.Signal[string]
	diagExported   *core.Signal[bool]
	launchAtLogin  *core.Signal[bool]
	appLocale      *core.Signal[string]
	letterLangOpen *core.Signal[bool]

	// Patronage signals
	forceShowPatronage bool
	isPatron           *core.Signal[bool]
	patronPrice        *core.Signal[string]
	patronBusy         *core.Signal[bool]

	lastUnmutedVol int
	mainWindow     *core.Window
	trayPanel      *core.Window
	tray           *desktop.Tray
	openMainFn     func()
	shuttingDown   atomic.Bool
}

func newBoseApp(root *core.Scope) *boseApp {
	ensureHanddrawnAssets()
	sketchFamily := registerQuietSketchFonts(root)
	root.SetTheme(monoCoreTheme(sketchFamily))

	dataDir := root.DataDir()
	diag := bmap.NewDiagLogger(dataDir)
	probe := bmap.NewProbeReport()

	seenLetter, _ := root.Storage().GetItem("letter.seen.v1")
	initialRoutes := []pageRoute{routeHome}
	if seenLetter != "1" {
		initialRoutes = []pageRoute{routeHome, routeLetter}
	}
	patronSaved, _ := root.Storage().GetItem("patron.lifetime")
	savedLocaleRaw, _ := root.Storage().GetItem("app.locale")
	savedLocale := canonicalAppLocale(savedLocaleRaw)
	if savedLocale != "" {
		root.SetLocale(savedLocale)
	}

	a := &boseApp{
		cx:               root,
		sketchFont:       sketchFamily,
		diag:             diag,
		probe:            probe,
		nav:              base.NewNav(root, initialRoutes...),
		peers:            core.NewSignalFunc(root, []PeerHeadset(nil), nil),
		activePeerID:     core.NewSignal(root, ""),
		btScanning:       core.NewSignal(root, false),
		btConnectingID:   core.NewSignal(root, ""),
		btConnectingName: core.NewSignal(root, ""),
		device:           core.NewSignalFunc(root, bmap.EmptyDeviceState(), nil),
		eqExpanded:     core.NewSignal(root, false),
		modeSheetOpen:  core.NewSignal(root, false),
		modeDraft:      core.NewSignalFunc(root, bmap.ModeSlot{}, nil),
		modeDraftIsNew: core.NewSignal(root, false),
		chirpSheetOpen: core.NewSignal(root, false),
		renameDraft:    core.NewSignal(root, ""),
		diagExported:   core.NewSignal(root, false),
		launchAtLogin:  core.NewSignal(root, false),
		appLocale:      core.NewSignal(root, savedLocale),
		letterLangOpen: core.NewSignal(root, false),
		isPatron:       core.NewSignal(root, patronSaved == "1"),
		patronPrice:    core.NewSignal(root, ""),
		patronBusy:     core.NewSignal(root, false),
		lastUnmutedVol: 60,
	}
	liveBoseApp.Store(a)

	a.bt = newPlatformBTDriver(BTCallbacks{
		PostOnUI: func(fn func()) {
			root.Post(fn)
		},
		OnPeersChanged: func(list []PeerHeadset) {
			root.Post(func() {
				a.peers.Set(list)
				if a.activePeerID.GetUntracked() == "" && len(list) > 0 {
					a.activePeerID.Set(list[0].ID)
				}
			})
		},
		OnScanState: func(scanning bool) {
			root.Post(func() {
				a.btScanning.Set(scanning)
			})
		},
		OnConnecting: func(peer PeerHeadset) {
			root.Post(func() {
				a.activePeerID.Set(peer.ID)
				a.btConnectingID.Set(peer.ID)
				a.btConnectingName.Set(peer.Name)
			})
		},
		OnConnected: func(peer PeerHeadset, wire bmap.LinkWire) {
			a.startBMAPSession(peer, wire)
		},
		OnDisconnected: func(peerID string, reason string) {
			root.Post(func() {
				if a.btConnectingID.GetUntracked() == peerID {
					a.btConnectingID.Set("")
					a.btConnectingName.Set("")
				}
			})
			a.handleLinkDropWithGrace(peerID, reason)
		},
		OnError: func(code string, detail string) {
			a.diag.Log("D", "warn", "bt_"+code, detail)
			root.Post(func() {
				if !a.device.GetUntracked().Ready {
					a.btConnectingID.Set("")
					a.btConnectingName.Set("")
				}
			})
		},
	})

	// Automatically refresh & auto-connect whenever the user returns from System Bluetooth Settings,
	// wakes the device, or attaches a Bluetooth audio route via iOS Control Center / system picker.
	autoRefreshIfIdle := func() {
		if a.bt == nil {
			return
		}
		st := a.device.GetUntracked()
		if !st.Ready && !st.Reconnecting && a.btConnectingID.GetUntracked() == "" {
			go a.bt.RefreshPeers()
		}
	}
	var wasForeground = true
	var lastWakes = root.Env().SystemWakes()
	root.Effect(func() {
		lc := root.Env().Lifecycle()
		wakes := root.Env().SystemWakes()
		isActive := lc == core.LifecycleActive
		if (isActive && !wasForeground) || wakes != lastWakes {
			autoRefreshIfIdle()
		}
		wasForeground = isActive
		lastWakes = wakes
	})
	root.OnAudioRouteChange(func(_ core.AudioRouteChange) {
		autoRefreshIfIdle()
	})
	root.OnAudioOutputDevicesChange(func(_ []core.AudioOutputDevice) {
		autoRefreshIfIdle()
	})

	a.initPatronage(root)
	publishModesWidget(a.lastWidgetSnapshot())
	a.syncSystemShortcuts()

	// Deep links from Home Screen Widgets, Quick Action Shortcuts, and boseconnector:// URLs
	root.OnOpenLinks(func(links []string) {
		a.handleIncomingLinks(links)
	})

	// Hardware keyboard shortcuts on macOS / iPadOS
	root.OnKey("escape", func() {
		switch {
		case a.chirpSheetOpen.GetUntracked():
			a.chirpSheetOpen.Set(false)
		case a.modeSheetOpen.GetUntracked():
			a.modeSheetOpen.Set(false)
		case a.letterLangOpen.GetUntracked():
			a.letterLangOpen.Set(false)
		case a.topRouteUntracked() != routeHome:
			a.popRoute()
		}
	})
	root.OnKey("mod+,", func() {
		a.openSettingsPage()
	})
	root.OnKey("mod+o", func() {
		if a.openMainFn != nil {
			a.openMainFn()
		}
	})

	// Intercept mobile back press only when an inline popover/sheet is open; otherwise base.Nav Stack
	// owns iOS left-edge parallax swipe-back and Android 14+ left/right predictive back gestures.
	if mobile.IsAvailable(root) {
		root.OnBackPressWith(func() bool {
			if a.chirpSheetOpen.GetUntracked() {
				a.chirpSheetOpen.Set(false)
				return true
			}
			if a.modeSheetOpen.GetUntracked() {
				a.modeSheetOpen.Set(false)
				return true
			}
			if a.letterLangOpen.GetUntracked() {
				a.letterLangOpen.Set(false)
				return true
			}
			return false
		}, core.BackOptions{
			Takes: func() bool {
				return a.chirpSheetOpen.Get() || a.modeSheetOpen.Get() || a.letterLangOpen.Get()
			},
		})
	}

	root.Cleanup(func() {
		a.closeActiveSession()
		if a.bt != nil {
			a.bt.Stop()
		}
	})
	return a
}

func App(root *core.Scope) {
	sketchFamily := registerQuietSketchFonts(root)
	root.SetTheme(monoCoreTheme(sketchFamily))
	compactMode := ui.CompactAuto
	if desktop.IsAvailable(root) {
		compactMode = ui.CompactOff
	}
	ui.SetAdapt(root, ui.Adapt{Touch: ui.TouchAuto, Compact: compactMode, System: ui.SystemOn})
	a := newBoseApp(root)

	if desktop.IsAvailable(root) {
		desktop.SetShutdownMode(root, desktop.ShutdownOnExplicit)
		isMac := root.Env().OS() == core.OSMacOS
		desktop.LaunchAtLogin(root, func(on bool) {
			a.launchAtLogin.Set(on)
		})

		openMain := func() {
			if isMac {
				desktop.SetDockVisible(root, true)
			}
			win := desktop.OpenWindow(root, desktop.WindowOptions{
				Title:       locales.AppName(root),
				Width:       840,
				Height:      624,
				Key:         "main",
				Constraints: core.WindowConstraints{MinWidth: 393, MinHeight: 520},
			}, func(cx *core.Scope) core.Node {
				return a.renderSurface(cx, false)
			})
			a.mainWindow = win
			if win != nil {
				win.OnClose(root, func() {
					if a.mainWindow == win {
						a.mainWindow = nil
					}
					if isMac && !a.shuttingDown.Load() {
						desktop.SetDockVisible(root, false)
					}
				})
			}
		}
		a.openMainFn = openMain

		panel := desktop.OpenPanel(root, desktop.PanelOptions{
			Width:      394,
			Height:     548,
			HideOnBlur: true,
		}, func(cx *core.Scope) core.Node {
			return a.renderSurface(cx, true)
		})
		a.trayPanel = panel
		a.tray = desktop.NewTray(root, desktop.TrayOptions{
			Tooltip: locales.AppName(root),
			Width:   54,
			View:    func(cx *core.Scope) core.Node { return a.renderTrayIcon(cx) },
			Panel:   panel,
			Menu: func() []desktop.MenuItem {
				return []desktop.MenuItem{
					{Label: locales.MacOpenWindowBtn(root), Shortcut: "mod+o", OnSelect: openMain},
					{Label: locales.SettingsBtn(root), Shortcut: "mod+,", OnSelect: func() {
						openMain()
						a.openSettingsPage()
					}},
					{
						Label:     locales.MacTrayResident(root),
						Checkable: true,
						Checked:   a.launchAtLogin.GetUntracked(),
						OnSelect:  a.toggleLaunchAtLogin,
					},
					{Label: locales.ExportDiagBtn(root), OnSelect: a.exportDiagnosticsReport},
					{Separator: true},
					{Label: locales.MacQuitMenu(root), Shortcut: "mod+q", OnSelect: func() {
						a.shuttingDown.Store(true)
						root.Quit()
					}},
				}
			},
		})
		desktop.RegisterHotKey(root, "alt+b", func() {
			if panel != nil {
				panel.Toggle()
			}
		})
		desktop.OnReopen(root, openMain)
		if !desktop.LaunchedAtLogin(root) {
			openMain()
		}
	} else {
		nsgo.SetMainView(root, func(cx *core.Scope) core.Node {
			return a.renderSurface(cx, false)
		})
	}

	if a.bt != nil {
		go a.bt.Start()
	}
	if capDir := parseCaptureScreensDir(); capDir != "" {
		a.startAutomatedNativeCapture(root, capDir)
	}
}

func (a *boseApp) renderSurface(cx *core.Scope, compactPopover bool) core.Node {
	m := metricsOf(cx, compactPopover)
	var nativeBridge core.Node
	if a.bt != nil {
		if n, ok := a.bt.NativeMountNode().(core.Node); ok {
			nativeBridge = n
		}
	}

	var padEnv core.EnvEdges
	if !isDesktopEnv(cx) {
		padEnv = core.EnvEdges{
			Top:    core.EnvSafeArea,
			Right:  core.EnvSafeArea,
			Bottom: core.EnvSafeArea,
			Left:   core.EnvSafeArea,
		}
	}

	return core.View{
		TestID: "app-surface",
		Style: core.Style{
			FontFamily: a.sketchFont,
			Direction:  core.Column,
			Width:      core.Pct(100),
			Height:     core.Pct(100),
		},
		StyleFunc: func() core.Style {
			return core.Style{Background: paletteOf(cx).Canvas}
		},
		Children: []core.Node{
			nativeBridge,
			core.Dynamic(func(cx *core.Scope) core.Node {
				// Wide Dual-Column Workbench (>= 700pt across macOS window, iPhone Duo unfolded 951x669, iPad, and Android foldables)
				if isWideDualWorkbench(cx, compactPopover) {
					return core.View{
						Style:    core.Style{Direction: core.Column, Width: core.Pct(100), Height: core.Pct(100), PaddingEnv: padEnv},
						Children: []core.Node{a.renderDesktopDualColumn(cx, m)},
					}
				}
				return a.nav.Stack(
					core.Style{FlexGrow: 1, Width: core.Pct(100), Height: core.Pct(100)},
					func(cx *core.Scope, rt pageRoute, depth func() int) base.NavPage {
						switch rt {
						case routeLetter:
							return core.Screen{
								HeaderHidden: true,
								Style: core.Style{
									FontFamily: a.sketchFont,
									Direction:  core.Column,
									Width:      core.Pct(100),
									Height:     core.Pct(100),
									PaddingEnv: padEnv,
								},
								StyleFunc: func() core.Style {
									return core.Style{Background: paletteOf(cx).Canvas}
								},
								OnDismiss: func() {
									a.letterLangOpen.Set(false)
									_ = a.cx.Storage().SetItem("letter.seen.v1", "1")
								},
								Children: []core.Node{
									a.renderLetterScreen(cx, m, true),
								},
							}
						case routeSettings:
							return core.Screen{
								HeaderHidden: true,
								Style: core.Style{
									FontFamily: a.sketchFont,
									Direction:  core.Column,
									Width:      core.Pct(100),
									Height:     core.Pct(100),
									PaddingEnv: padEnv,
								},
								StyleFunc: func() core.Style {
									return core.Style{Background: paletteOf(cx).Canvas}
								},
								Children: []core.Node{
									a.renderSettingsScreen(cx, m),
								},
							}
						default:
							return core.Screen{
								HeaderHidden: true,
								Style: core.Style{
									FontFamily: a.sketchFont,
									Direction:  core.Column,
									Width:      core.Pct(100),
									Height:     core.Pct(100),
									PaddingEnv: padEnv,
								},
								StyleFunc: func() core.Style {
									return core.Style{Background: paletteOf(cx).Canvas}
								},
								Children: []core.Node{
									a.renderHomePane(cx, m, compactPopover),
								},
							}
						}
					},
				)
			}),
			a.renderModeEditorSheet(cx, m),
			a.renderChirpConfirmSheet(cx, m),
		},
	}
}

func (a *boseApp) renderHomePane(cx *core.Scope, m layoutMetrics, compactPopover bool) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		st := a.device.Get()
		var body core.Node
		if !st.Ready && !st.Reconnecting {
			body = a.renderWaitingEmptyBody(cx, m)
		} else {
			stream := a.renderDirectControlStream(cx, m, !compactPopover)
			if !compactPopover {
				stream = core.View{
					Style: core.Style{Width: core.Pct(100), AlignItems: core.AlignCenter},
					Children: []core.Node{
						core.View{
							Style:    core.Style{Direction: core.Column, Width: core.Pct(100), MaxWidth: core.Pt(singleColumnMaxWidth)},
							Children: []core.Node{stream},
						},
					},
				}
			}
			body = core.Scroll{
				Style:    core.Style{FlexGrow: 1, Width: core.Pct(100)},
				Children: []core.Node{stream},
			}
		}

		topBar := a.renderPeerTopBar(cx, m)
		if !compactPopover {
			topBar = core.View{
				Style: core.Style{Width: core.Pct(100), AlignItems: core.AlignCenter},
				Children: []core.Node{
					core.View{
						Style:    core.Style{Width: core.Pct(100), MaxWidth: core.Pt(singleColumnMaxWidth)},
						Children: []core.Node{topBar},
					},
				},
			}
		}

		kids := []core.Node{
			topBar,
			body,
		}
		if compactPopover {
			kids = append(kids, a.renderPopoverFooter(cx))
		}
		return core.View{
			TestID:   "screen-home",
			Style:    core.Style{Direction: core.Column, FlexGrow: 1, Width: core.Pct(100), Height: core.Pct(100)},
			Children: kids,
		}
	})
}

func (a *boseApp) topRoute() pageRoute {
	rs := a.nav.Routes()
	if len(rs) == 0 {
		return routeHome
	}
	return rs[len(rs)-1]
}

func (a *boseApp) topRouteUntracked() pageRoute {
	return core.Untracked(a.cx, a.topRoute)
}

func (a *boseApp) openLetterPage() {
	a.letterLangOpen.Set(false)
	if a.topRouteUntracked() == routeLetter {
		return
	}
	a.nav.Push(routeLetter)
}

func (a *boseApp) popRoute() {
	a.letterLangOpen.Set(false)
	if a.topRouteUntracked() == routeLetter {
		_ = a.cx.Storage().SetItem("letter.seen.v1", "1")
	}
	if a.nav.Depth() > 0 {
		a.nav.Pop(1)
	} else if a.topRouteUntracked() != routeHome {
		a.nav.SetRoutes(routeHome)
	}
}

func (a *boseApp) resetToHome() {
	a.letterLangOpen.Set(false)
	_ = a.cx.Storage().SetItem("letter.seen.v1", "1")
	a.nav.SetRoutesKeeping(func(x, y pageRoute) bool { return x == y }, routeHome)
}

func (a *boseApp) dismissLetter() {
	a.letterLangOpen.Set(false)
	_ = a.cx.Storage().SetItem("letter.seen.v1", "1")
	if a.topRouteUntracked() == routeLetter {
		if a.nav.Depth() > 0 {
			a.nav.Pop(1)
		} else {
			a.nav.SetRoutes(routeHome)
		}
	}
}

type appLanguageOption struct {
	Code  string
	Label string
}

var supportedAppLanguages = []appLanguageOption{
	{Code: "zh-Hans", Label: "简体中文"},
	{Code: "zh-Hant", Label: "繁體中文"},
	{Code: "en", Label: "English"},
	{Code: "ja", Label: "日本語"},
	{Code: "ko", Label: "한국어"},
	{Code: "de", Label: "Deutsch"},
	{Code: "fr", Label: "Français"},
	{Code: "es", Label: "Español"},
	{Code: "pl", Label: "Polski"},
	{Code: "ru", Label: "Русский"},
}

func canonicalAppLocale(raw string) string {
	low := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(raw), "_", "-"))
	switch {
	case low == "", low == "system", low == "auto", low == "default":
		return ""
	case strings.HasPrefix(low, "zh-hant"), strings.HasPrefix(low, "zh-tw"), strings.HasPrefix(low, "zh-hk"), strings.HasPrefix(low, "zh-mo"):
		return "zh-Hant"
	case strings.HasPrefix(low, "zh"):
		return "zh-Hans"
	case strings.HasPrefix(low, "en"):
		return "en"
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
		return ""
	}
}

func resolvedLanguageDisplayLabel(cx *core.Scope) string {
	active := canonicalAppLocale(i18n.Language(cx))
	for _, opt := range supportedAppLanguages {
		if opt.Code == active {
			return opt.Label
		}
	}
	return "English"
}

func (a *boseApp) setAppLocale(code string) {
	norm := canonicalAppLocale(code)
	a.appLocale.Set(norm)
	a.letterLangOpen.Set(false)
	if a.cx != nil {
		if norm == "" {
			a.cx.Storage().RemoveItem("app.locale")
		} else {
			_ = a.cx.Storage().SetItem("app.locale", norm)
		}
		a.cx.SetLocale(norm)
	}
	publishModesWidget(a.lastWidgetSnapshot())
	a.syncSystemShortcuts()
}

func (a *boseApp) toggleLaunchAtLogin() {
	next := !a.launchAtLogin.GetUntracked()
	a.launchAtLogin.Set(next)
	if desktop.IsAvailable(a.cx) {
		desktop.SetLaunchAtLogin(a.cx, next)
	}
}

func (a *boseApp) syncSystemShortcuts() {
	if a.cx == nil || !a.cx.Env().CanSetShortcuts() {
		return
	}
	isIOS := a.cx.Env().OS() == core.OSIOS
	icQuiet, icAware, icImmers := "", "", ""
	if isIOS {
		icQuiet = "waveform.slash"
		icAware = "ear"
		icImmers = "waveform.path"
	}
	_ = core.SetShortcuts(
		core.Shortcut{
			ID:    "mode.quiet",
			Title: locales.ModeQuiet(a.cx),
			Icon:  icQuiet,
			Link:  "boseconnector://mode/0",
		},
		core.Shortcut{
			ID:    "mode.aware",
			Title: locales.ModeAware(a.cx),
			Icon:  icAware,
			Link:  "boseconnector://mode/1",
		},
		core.Shortcut{
			ID:    "mode.immersion",
			Title: locales.ModeImmersion(a.cx),
			Icon:  icImmers,
			Link:  "boseconnector://mode/2",
		},
	)
}

func (a *boseApp) handleIncomingLinks(links []string) {
	for _, raw := range links {
		u, err := url.Parse(strings.TrimSpace(raw))
		if err != nil || !strings.EqualFold(u.Scheme, "boseconnector") {
			continue
		}
		host := strings.ToLower(strings.TrimSpace(u.Host))
		seg := strings.Trim(strings.ToLower(u.Path), "/")
		switch host {
		case "letter":
			a.chirpSheetOpen.Set(false)
			a.modeSheetOpen.Set(false)
			a.openLetterPage()
		case "settings", "preferences":
			a.chirpSheetOpen.Set(false)
			a.modeSheetOpen.Set(false)
			a.openSettingsPage()
		case "locale", "lang", "language":
			a.setAppLocale(seg)
		case "mode":
			a.chirpSheetOpen.Set(false)
			a.modeSheetOpen.Set(false)
			a.resetToHome()
			switch seg {
			case "0", "quiet":
				a.switchModeAction(0)
			case "1", "aware":
				a.switchModeAction(1)
			case "2", "immersion":
				a.switchModeAction(2)
			}
			publishModesWidget(a.lastWidgetSnapshot())
		default:
			a.chirpSheetOpen.Set(false)
			a.modeSheetOpen.Set(false)
			if seen, _ := a.cx.Storage().GetItem("letter.seen.v1"); seen == "1" {
				a.resetToHome()
			}
		}
	}
}

func (a *boseApp) openSettingsPage() {
	st := a.device.GetUntracked()
	a.renameDraft.Set(st.Name)
	a.diagExported.Set(false)
	if a.topRouteUntracked() == routeSettings {
		return
	}
	a.nav.Push(routeSettings)
}

func (a *boseApp) openModeEditorSheet(slot bmap.ModeSlot, isNew bool) {
	a.modeDraft.Set(slot)
	a.modeDraftIsNew.Set(isNew)
	a.modeSheetOpen.Set(true)
}

func (a *boseApp) rescanAction() {
	if mobile.IsAvailable(a.cx) {
		mobile.PlayHaptic(a.cx, mobile.HapticSelection)
	}
	a.btScanning.Set(true)
	if a.bt != nil {
		go a.bt.RefreshPeers()
	}
}

func (a *boseApp) selectPeer(peer PeerHeadset) {
	if mobile.IsAvailable(a.cx) {
		mobile.PlayHaptic(a.cx, mobile.HapticSelection)
	}
	a.activePeerID.Set(peer.ID)
	a.btConnectingID.Set(peer.ID)
	a.btConnectingName.Set(peer.Name)
	if a.bt != nil {
		go a.bt.Connect(peer)
	}
}

func (a *boseApp) startBMAPSession(peer PeerHeadset, wire bmap.LinkWire) {
	a.sessMu.Lock()
	if a.graceTimer != nil {
		a.graceTimer.Stop()
		a.graceTimer = nil
	}
	if a.sessCancel != nil {
		a.sessCancel()
	}
	if a.sess != nil {
		a.sess.Close()
	}

	ctx, cancel := context.WithCancel(context.Background())
	sess := bmap.NewSession(wire, peer.Name, a.probe, a.diag, func(st bmap.DeviceState) {
		a.cx.Post(func() {
			if st.Ready {
				a.btScanning.Set(false)
				a.btConnectingID.Set("")
				a.btConnectingName.Set("")
				if st.Name != "" && a.bt != nil {
					go a.bt.UpdatePeerName(peer.ID, st.Name)
				}
			}
			a.device.Set(st)
			publishModesWidget(a.lastWidgetSnapshot())
		})
	})
	if att, ok := wire.(rxAttacher); ok {
		att.Attach(sess.OnRawChunk)
	}
	if btAtt, ok := a.bt.(bleRxAttacher); ok {
		btAtt.AttachBLERx(sess.OnRawChunk)
	}
	a.sess = sess
	a.sessCancel = cancel
	a.sessMu.Unlock()

	a.cx.Post(func() {
		a.activePeerID.Set(peer.ID)
	})

	go func() {
		if err := sess.Bootstrap(ctx); err != nil && ctx.Err() == nil {
			a.diag.Log("G", "warn", "bootstrap_incomplete", err.Error())
			a.cx.Post(func() {
				if !a.device.GetUntracked().Ready && a.btConnectingID.GetUntracked() == peer.ID {
					a.btConnectingID.Set("")
					a.btConnectingName.Set("")
				}
			})
		}
	}()
}

// handleLinkDropWithGrace implements AirSend v5's 2.5-second Reconnecting grace state so transient Bluetooth
// drops or A2DP/BLE handoffs never blank out the UI or drop user sliders.
func (a *boseApp) handleLinkDropWithGrace(peerID, reason string) {
	a.diag.Log("H", "info", "link_drop_grace", reason)
	a.cx.Post(func() {
		cur := a.device.GetUntracked()
		if cur.Ready {
			cur.Reconnecting = true
			a.device.Set(cur)
		}
	})

	a.sessMu.Lock()
	if a.graceTimer != nil {
		a.graceTimer.Stop()
	}
	a.graceTimer = time.AfterFunc(bmap.GraceWindow, func() {
		a.sessMu.Lock()
		a.graceTimer = nil
		if a.sess != nil {
			a.sess.Close()
			a.sess = nil
		}
		a.sessMu.Unlock()

		a.cx.Post(func() {
			a.device.Set(bmap.EmptyDeviceState())
		})
		_ = peerID
	})
	a.sessMu.Unlock()
}

func (a *boseApp) closeActiveSession() {
	a.sessMu.Lock()
	if a.graceTimer != nil {
		a.graceTimer.Stop()
		a.graceTimer = nil
	}
	if a.sessCancel != nil {
		a.sessCancel()
		a.sessCancel = nil
	}
	sess := a.sess
	a.sess = nil
	a.sessMu.Unlock()
	if sess != nil {
		sess.Close()
	}
}

func (a *boseApp) withSession(run func(ctx context.Context, sess *bmap.Session)) {
	a.sessMu.Lock()
	sess := a.sess
	a.sessMu.Unlock()
	if sess == nil {
		return
	}
	go run(context.Background(), sess)
}

// Optimistic + verified hardware action dispatchers

func (a *boseApp) switchModeAction(idx uint8) {
	cur := a.device.GetUntracked()
	cur.CurrentMode = idx
	a.device.Set(cur)
	publishModesWidget(a.lastWidgetSnapshot())
	a.withSession(func(ctx context.Context, sess *bmap.Session) {
		_ = sess.SwitchMode(ctx, idx)
	})
}

func (a *boseApp) setNoiseAction(step int, wind bool) {
	cur := a.device.GetUntracked()
	cur.CncStep = step
	cur.WindBlock = wind
	a.device.Set(cur)
	a.withSession(func(ctx context.Context, sess *bmap.Session) {
		_ = sess.SetNoiseLevel(ctx, step, wind)
	})
}

func (a *boseApp) setAnrAction(mode uint8) {
	cur := a.device.GetUntracked()
	cur.AnrMode = mode
	a.device.Set(cur)
	a.withSession(func(ctx context.Context, sess *bmap.Session) {
		_ = sess.SetAnrMode(ctx, mode)
	})
}

func (a *boseApp) setSpatialAction(spatial uint8) {
	cur := a.device.GetUntracked()
	cur.SpatialMode = spatial
	a.device.Set(cur)
	a.withSession(func(ctx context.Context, sess *bmap.Session) {
		_ = sess.SetSpatialMode(ctx, spatial)
	})
}

func (a *boseApp) toggleSourceAction(mac [6]byte, connect bool) {
	cur := a.device.GetUntracked()
	srcs := make([]bmap.PairedSource, len(cur.Sources))
	copy(srcs, cur.Sources)
	for i := range srcs {
		if srcs[i].MAC == mac {
			srcs[i].Connected = connect
		}
	}
	cur.Sources = srcs
	a.device.Set(cur)
	a.withSession(func(ctx context.Context, sess *bmap.Session) {
		_ = sess.TogglePairedSource(ctx, mac, connect)
	})
}

func (a *boseApp) startPairingAction() {
	a.withSession(func(ctx context.Context, sess *bmap.Session) {
		_ = sess.StartPairingMode(ctx)
	})
}

func (a *boseApp) setEQBandAction(bandID uint8, step int) {
	cur := a.device.GetUntracked()
	bands := make([]bmap.EQBand, len(cur.EQBands))
	copy(bands, cur.EQBands)
	for i := range bands {
		if bands[i].ID == bandID {
			bands[i].Current = step
		}
	}
	cur.EQBands = bands
	a.device.Set(cur)
	a.withSession(func(ctx context.Context, sess *bmap.Session) {
		_ = sess.SetEQBand(ctx, bandID, step)
	})
}

func (a *boseApp) applyEQPresetAction(bass, mid, treble int) {
	cur := a.device.GetUntracked()
	bands := make([]bmap.EQBand, len(cur.EQBands))
	copy(bands, cur.EQBands)
	for i := range bands {
		switch bands[i].ID {
		case bmap.EQBandBass:
			bands[i].Current = bass
		case bmap.EQBandMid:
			bands[i].Current = mid
		case bmap.EQBandTreble:
			bands[i].Current = treble
		}
	}
	cur.EQBands = bands
	a.device.Set(cur)
	a.withSession(func(ctx context.Context, sess *bmap.Session) {
		_ = sess.ApplyEQPreset(ctx, bass, mid, treble)
	})
}

func (a *boseApp) setVolumeAction(pct int) {
	cur := a.device.GetUntracked()
	maxV := int(cur.Volume.Max)
	if maxV <= 0 {
		maxV = 31
	}
	cur.Volume.Current = (pct*maxV + 50) / 100
	a.device.Set(cur)
	a.withSession(func(ctx context.Context, sess *bmap.Session) {
		_ = sess.SetVolumePercent(ctx, pct)
	})
}

func (a *boseApp) saveCustomModeAction(slot bmap.ModeSlot) {
	a.withSession(func(ctx context.Context, sess *bmap.Session) {
		_ = sess.SaveCustomMode(ctx, slot, slot.Favorite)
	})
}

func (a *boseApp) deleteCustomModeAction(idx uint8) {
	a.withSession(func(ctx context.Context, sess *bmap.Session) {
		_ = sess.DeleteCustomMode(ctx, idx)
	})
}

func (a *boseApp) setShortcutAction(action uint8) {
	cur := a.device.GetUntracked()
	cur.ActionButton.CurrentAction = action
	a.device.Set(cur)
	a.withSession(func(ctx context.Context, sess *bmap.Session) {
		_ = sess.SetShortcutAction(ctx, action)
	})
}

func (a *boseApp) setTouchAction(enabled bool) {
	cur := a.device.GetUntracked()
	cur.TouchEnabled = enabled
	a.device.Set(cur)
	a.withSession(func(ctx context.Context, sess *bmap.Session) {
		_ = sess.SetTouchSurface(ctx, enabled)
	})
}

func (a *boseApp) setModePersistAction(on bool) {
	cur := a.device.GetUntracked()
	v := on
	cur.ModePersistence = &v
	a.device.Set(cur)
	a.withSession(func(ctx context.Context, sess *bmap.Session) {
		_ = sess.SetModePersistence(ctx, on)
	})
}

func (a *boseApp) setMultipointAction(on bool) {
	cur := a.device.GetUntracked()
	cur.MultipointEnabled = on
	a.device.Set(cur)
	a.withSession(func(ctx context.Context, sess *bmap.Session) {
		_ = sess.SetMultipoint(ctx, on)
	})
}

func (a *boseApp) setOnHeadAction(autoPlay, autoAnswer, autoTrans bool) {
	cur := a.device.GetUntracked()
	cur.OnHead.AutoPlay = autoPlay
	cur.OnHead.AutoAnswer = autoAnswer
	cur.OnHead.AutoTransparency = autoTrans
	a.device.Set(cur)
	a.withSession(func(ctx context.Context, sess *bmap.Session) {
		_ = sess.SetOnHeadFlags(ctx, autoPlay, autoAnswer, autoTrans)
	})
}

func (a *boseApp) setConversationAction(on bool) {
	cur := a.device.GetUntracked()
	cur.ConversationOn = on
	a.device.Set(cur)
	a.withSession(func(ctx context.Context, sess *bmap.Session) {
		_ = sess.SetConversationMode(ctx, on)
	})
}

func (a *boseApp) setSidetoneAction(mode uint8) {
	cur := a.device.GetUntracked()
	cur.Sidetone.Mode = mode
	a.device.Set(cur)
	a.withSession(func(ctx context.Context, sess *bmap.Session) {
		_ = sess.SetSidetone(ctx, mode)
	})
}

func (a *boseApp) setVoiceAction(enabled bool, langID uint8) {
	cur := a.device.GetUntracked()
	cur.VoicePrompts.Enabled = enabled
	cur.VoicePrompts.LanguageID = langID
	a.device.Set(cur)
	a.withSession(func(ctx context.Context, sess *bmap.Session) {
		_ = sess.SetVoicePrompt(ctx, enabled, langID)
	})
}

func (a *boseApp) setStandbyAction(mins int) {
	cur := a.device.GetUntracked()
	cur.StandbyMinutes = mins
	a.device.Set(cur)
	a.withSession(func(ctx context.Context, sess *bmap.Session) {
		_ = sess.SetStandbyTimer(ctx, mins)
	})
}

func (a *boseApp) applyRenameAction() {
	nm := strings.TrimSpace(a.renameDraft.GetUntracked())
	if nm == "" {
		return
	}
	cur := a.device.GetUntracked()
	cur.Name = nm
	a.device.Set(cur)
	a.withSession(func(ctx context.Context, sess *bmap.Session) {
		_ = sess.SetProductName(ctx, nm)
	})
}

func (a *boseApp) triggerChirpConfirmed(start bool) {
	cur := a.device.GetUntracked()
	cur.ChirpActive = start
	a.device.Set(cur)
	a.withSession(func(ctx context.Context, sess *bmap.Session) {
		_ = sess.TriggerChirp(ctx, start)
	})
}

func (a *boseApp) exportDiagnosticsReport() {
	st := a.device.GetUntracked()
	header := a.probe.FormatSummary(st.Name, st.ProfileID, st.TransportKind)
	fullText := a.diag.Dump(header)

	fileName := "connector-diagnostics.txt"
	// Write local copy in DataDir/diagnostics and share or save via platform dialog
	outPath := filepath.Join(a.cx.DataDir(), "diagnostics", fileName)
	_ = os.MkdirAll(filepath.Dir(outPath), 0o700)
	_ = os.WriteFile(outPath, []byte(fullText), 0o600)
	a.diagExported.Set(true)

	if os.Getenv("BOSE_NO_SHARE_MODAL") == "1" {
		return
	}
	if isDesktopEnv(a.cx) {
		a.cx.SaveFile(core.SaveOptions{
			Name: fileName,
			Data: []byte(fullText),
		}, func(_ bool, _ string, _ error) {})
	} else {
		a.cx.Share(core.ShareOptions{
			Files: []core.SharedFile{{Path: outPath}},
		}, func(_ bool, _ error) {})
	}
}
