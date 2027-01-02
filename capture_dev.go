package main

import (
	"os"
	"path/filepath"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/ui"

	"cain.com/bosecontrol/internal/bmap"
)

func parseCaptureScreensDir() string {
	if os.Getenv("BOSE_DEMO") != "1" {
		return ""
	}
	args := os.Args[1:]
	for i := 0; i < len(args)-1; i++ {
		if args[i] == "--capture-screens" {
			return args[i+1]
		}
	}
	return ""
}

// startAutomatedNativeCapture drives the real native macOS window through key UX states
// and writes genuine CoreText/AppKit/Canvas screenshots via cx.Capture for visual dogfooding.
func (a *boseApp) startAutomatedNativeCapture(root *core.Scope, outDir string) {
	if outDir == "" {
		return
	}
	_ = os.MkdirAll(outDir, 0o755)

	go func() {
		wait := func(ms int) { time.Sleep(time.Duration(ms) * time.Millisecond) }
		capture := func(win *core.Window, winScope *core.Scope, fileName string) {
			doneCh := make(chan struct{})
			winScope.Post(func() {
				winScope.Capture(nil, func(png []byte, err error) {
					if err == nil && len(png) > 0 {
						_ = os.WriteFile(filepath.Join(outDir, fileName), png, 0o644)
					}
					close(doneCh)
				})
			})
			select {
			case <-doneCh:
			case <-time.After(3 * time.Second):
			}
			_ = win
		}

		wait(700)

		if loc := os.Getenv("BOSE_CAPTURE_LOCALE"); loc != "" {
			root.Post(func() { a.setAppLocale(loc) })
			wait(250)
		}

		var phoneScope *core.Scope
		var phoneWin *core.Window
		readyCh := make(chan struct{})
		root.Post(func() {
			if a.mainWindow != nil {
				// Capture 1: Dual-column desktop workbench (840x624)
				a.resetToHome()
			}
			phoneWin = desktop.OpenWindow(root, desktop.WindowOptions{
				Title:  "Connector Mobile Preview",
				Width:  393,
				Height: 852,
				Key:    "capture-mobile",
			}, func(cx *core.Scope) core.Node {
				phoneScope = cx
				ad := ui.AdaptOf(cx)
				ad.Touch = ui.TouchOn
				ui.SetAdapt(cx, ad)
				return a.renderSurface(cx, false)
			})
			close(readyCh)
		})
		<-readyCh
		wait(600)

		if phoneScope != nil {
			// 1. Letter to Users
			root.Post(func() { a.openLetterPage() })
			wait(350)
			capture(phoneWin, phoneScope, "01_letter.png")

			// 2. Waiting / Resting Empty State
			savedDevice := bmap.EmptyDeviceState()
			root.Post(func() {
				savedDevice = a.device.GetUntracked()
				a.device.Set(bmap.EmptyDeviceState())
				a.resetToHome()
			})
			wait(350)
			capture(phoneWin, phoneScope, "02_waiting.png")

			// 3. Level 1 Direct Control (QC Ultra 2)
			root.Post(func() {
				a.device.Set(savedDevice)
				a.resetToHome()
			})
			wait(350)
			capture(phoneWin, phoneScope, "03_home_ultra2.png")

			// 4. Level 1 Inline 3-Band EQ Unfolded
			root.Post(func() { a.eqExpanded.Set(true) })
			wait(350)
			capture(phoneWin, phoneScope, "04_home_eq_expanded.png")

			// 5. Earbuds L/R/Case + Auto-Transparency
			root.Post(func() {
				a.eqExpanded.Set(false)
				peers := a.peers.GetUntracked()
				if len(peers) > 1 {
					a.selectPeer(peers[1])
				}
			})
			wait(450)
			capture(phoneWin, phoneScope, "05_home_earbuds.png")

			// 6. Mode Editor Half-Sheet
			root.Post(func() {
				peers := a.peers.GetUntracked()
				if len(peers) > 0 {
					a.selectPeer(peers[0])
				}
			})
			wait(350)
			root.Post(func() {
				wb := true
				sp := uint8(1)
				anc := true
				a.openModeEditorSheet(bmap.ModeSlot{
					Index:       4,
					PromptID:    7,
					Editable:    true,
					Configured:  true,
					Favorite:    true,
					Name:        "通勤",
					CncLevel:    9,
					SpatialMode: &sp,
					WindBlock:   &wb,
					AncToggle:   &anc,
				}, true)
			})
			wait(400)
			capture(phoneWin, phoneScope, "06_sheet_mode_editor.png")

			// 7. Level 2 Inline Hardware & Preferences
			root.Post(func() {
				a.modeSheetOpen.Set(false)
				a.forceShowPatronage = true
				a.openSettingsPage()
			})
			wait(350)
			capture(phoneWin, phoneScope, "07_settings.png")

			// 8. Chirp Anti-Ear-Damage Confirmation Sheet
			root.Post(func() {
				a.chirpSheetOpen.Set(true)
			})
			wait(400)
			capture(phoneWin, phoneScope, "08_sheet_chirp_safety.png")

			// 9. Dark Xuan-Ink Mode (Level 1 Direct Control)
			root.Post(func() {
				a.chirpSheetOpen.Set(false)
				a.resetToHome()
				root.SetAppearance(core.AppearanceDark)
			})
			wait(400)
			capture(phoneWin, phoneScope, "09_home_dark.png")

			// Restore Light appearance for desktop & popover captures
			root.Post(func() {
				root.SetAppearance(core.AppearanceLight)
			})
			wait(250)
		}

		// 10. macOS Menu Bar Popover (394x548)
		var popScope *core.Scope
		popReady := make(chan struct{})
		root.Post(func() {
			a.resetToHome()
			_ = desktop.OpenWindow(root, desktop.WindowOptions{
				Title:  "Connector Menu Bar Popover",
				Width:  394,
				Height: 548,
				Key:    "capture-popover",
			}, func(cx *core.Scope) core.Node {
				popScope = cx
				return a.renderSurface(cx, true)
			})
			close(popReady)
		})
		<-popReady
		wait(450)
		if popScope != nil {
			capture(nil, popScope, "10_macos_popover.png")
		}

		// 11. macOS 840x624 Dual-Column Desktop Workbench
		var deskScope *core.Scope
		deskReady := make(chan struct{})
		root.Post(func() {
			a.resetToHome()
			_ = desktop.OpenWindow(root, desktop.WindowOptions{
				Title:  "Connector Desktop Capture",
				Width:  880,
				Height: 654,
				Key:    "capture-desktop",
			}, func(cx *core.Scope) core.Node {
				deskScope = cx
				return a.renderSurface(cx, false)
			})
			close(deskReady)
		})
		<-deskReady
		wait(500)
		if deskScope != nil {
			capture(nil, deskScope, "11_desktop_workbench.png")
			root.Post(func() { a.eqExpanded.Set(true) })
			wait(350)
			capture(nil, deskScope, "12_desktop_eq.png")
			root.Post(func() {
				a.eqExpanded.Set(false)
				a.forceShowPatronage = true
				a.openSettingsPage()
			})
			wait(350)
			capture(nil, deskScope, "13_desktop_settings.png")
		}

		// 14. 13-inch iPad Adaptive Dual-Column Workbench (1032x774 pt -> 2064x1548 @2x)
		var ipadScope *core.Scope
		ipadReady := make(chan struct{})
		root.Post(func() {
			a.resetToHome()
			_ = desktop.OpenWindow(root, desktop.WindowOptions{
				Title:  "Connector iPad Capture",
				Width:  1032,
				Height: 774,
				Key:    "capture-ipad",
			}, func(cx *core.Scope) core.Node {
				ipadScope = cx
				ad := ui.AdaptOf(cx)
				ad.Touch = ui.TouchOn
				ui.SetAdapt(cx, ad)
				return a.renderSurface(cx, false)
			})
			close(ipadReady)
		})
		<-ipadReady
		wait(500)
		if ipadScope != nil {
			capture(nil, ipadScope, "14_ipad_workbench.png")
			root.Post(func() {
				a.eqExpanded.Set(true)
				peers := a.peers.GetUntracked()
				if len(peers) > 1 {
					a.selectPeer(peers[1])
				}
			})
			wait(450)
			capture(nil, ipadScope, "15_ipad_earbuds_eq.png")
			root.Post(func() {
				a.eqExpanded.Set(false)
				peers := a.peers.GetUntracked()
				if len(peers) > 0 {
					a.selectPeer(peers[0])
				}
				a.openSettingsPage()
			})
			wait(400)
			capture(nil, ipadScope, "16_ipad_settings.png")
		}

		root.Post(func() {
			a.shuttingDown.Store(true)
			root.Quit()
		})
	}()
}
