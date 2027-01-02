package main

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"

	"cain.com/bosecontrol/internal/bmap"
	"cain.com/bosecontrol/locales"
)

// renderTrayIcon renders the monochrome headphone template icon + optional battery % in the macOS menu bar.
func (a *boseApp) renderTrayIcon(cx *core.Scope) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		st := a.device.Get()
		ensureHanddrawnAssets()
		svg := trayIconSVG
		if svg == nil {
			svg = handIcon("nav-devices")
		}
		kids := []core.Node{
			core.Icon{
				SVG:   svg,
				Style: core.Style{Width: core.Pt(16), Height: core.Pt(16)},
			},
		}
		if st.Ready && st.HasBattery {
			kids = append(kids, core.Text{
				Content: fmt.Sprintf("%d%%", st.MainBattery),
				Style:   core.Style{FontSize: 11, FontWeight: core.FontWeightBold, FontVariant: core.FontTabularNums},
			})
		}
		return core.View{
			Style:    core.Style{FontFamily: a.sketchFont, Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 4, Padding: core.Symmetric(0, 4)},
			Children: kids,
		}
	})
}

// renderPopoverFooter draws the bottom strip of Screen 12 ("macOS 状态栏常驻直控弹窗"): SPP/BLE status + "双栏主窗 ⌘O".
func (a *boseApp) renderPopoverFooter(cx *core.Scope) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		st := a.device.Get()
		p := paletteOf(cx)
		statusLine := locales.PureLocalShort(cx)
		if st.Ready {
			statusLine = fmtTransportLine(st)
		}
		return core.View{
			TestID: "macos-popover-footer",
			Style:  core.Style{Direction: core.Column, Width: core.Pct(100)},
			Children: []core.Node{
				core.View{
					Style: core.Style{Height: core.Pt(1), Width: core.Pct(100), Background: p.Hairline},
				},
				core.View{
					Style: core.Style{
						Direction:      core.Row,
						AlignItems:     core.AlignCenter,
						JustifyContent: core.JustifySpaceBetween,
						Padding:        core.Symmetric(10, 14),
						Background:     p.Subtle,
						Width:          core.Pct(100),
					},
					Children: []core.Node{
						core.Text{
							Content: statusLine,
							Style:   core.Style{FontSize: 11.5, FontVariant: core.FontTabularNums, Color: p.Secondary},
						},
						base.Button{
							TestID:    "btn-open-dual-window",
							LabelFunc: func() string { return locales.MacOpenWindowBtn(cx) },
							OnPress: func(core.PressEvent) {
								if a.openMainFn != nil {
									a.openMainFn()
								}
							},
							Children: []core.Node{
								core.Text{
									ContentFunc: func() string { return locales.MacOpenWindowBtn(cx) },
									Style:       core.Style{FontSize: 11.5, FontWeight: core.FontWeightBold, Color: p.Ink},
								},
							},
						},
					},
				},
			},
		}
	})
}

// renderDesktopDualColumn draws Screen 13 ("macOS · 桌面双栏工作台 840x624") when desktop window width >= 700pt.
func (a *boseApp) renderDesktopDualColumn(cx *core.Scope, m layoutMetrics) core.Node {
	return core.View{
		TestID: "desktop-dual-workbench",
		Style:  core.Style{Direction: core.Row, Width: core.Pct(100), Height: core.Pct(100)},
		StyleFunc: func() core.Style {
			return core.Style{Background: paletteOf(cx).Canvas}
		},
		Children: []core.Node{
			// Left Sidebar (288pt): Sketch Hero + Paired Headsets Catalog + Letter & Diagnostics actions
			core.View{
				TestID: "desktop-sidebar",
				Style: core.Style{
					Direction:      core.Column,
					Width:          core.Pt(288),
					Height:         core.Pct(100),
					Padding:        core.Edges{Top: 18, Right: 16, Bottom: 16, Left: 16},
					Gap:            12,
					FlexShrink:     core.NoShrink,
					JustifyContent: core.JustifySpaceBetween,
				},
				StyleFunc: func() core.Style {
					return core.Style{Background: paletteOf(cx).Subtle}
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Column, Gap: 12, Width: core.Pct(100)},
						Children: []core.Node{
							core.Dynamic(func(cx *core.Scope) core.Node {
								st := a.device.Get()
								p := paletteOf(cx)
								title := st.Name
								if title == "" {
									title = locales.AppName(cx)
								}
								sub := locales.PureLocalShort(cx)
								if st.Firmware != "" {
									fw := st.Firmware
									if idx := indexPlus(fw); idx > 0 {
										fw = fw[:idx]
									}
									sub = locales.PureLocalTag(cx, fw)
								}
								return core.View{
									Style: core.Style{Direction: core.Column, AlignItems: core.AlignCenter, Gap: 4, Padding: core.Symmetric(4, 0), Width: core.Pct(100)},
									Children: []core.Node{
										core.SVGView{
											SVG:   deviceIllustrationSVG(st.Silhouette, p.Dark),
											Style: core.Style{Width: core.Pt(176), Height: core.Pt(112)},
										},
										core.Text{
											Content:  title,
											MaxLines: 1,
											Style:    core.Style{FontSize: 15, FontWeight: core.FontWeightBold, Color: p.Ink},
										},
										core.Text{
											Content:  sub,
											MaxLines: 1,
											Style:    core.Style{FontSize: 11, FontVariant: core.FontTabularNums, Color: p.Secondary},
										},
									},
								}
							}),
							core.Text{
								ContentFunc: func() string { return locales.MacPairedHeader(cx) },
								Style:       core.Style{FontSize: 11.5, FontWeight: core.FontWeightBold},
								StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Secondary} },
							},
							core.Dynamic(func(cx *core.Scope) core.Node {
								peers := a.peers.Get()
								activeID := a.activePeerID.Get()
								st := a.device.Get()
								p := paletteOf(cx)
								if len(peers) == 0 {
									return core.Text{
										ContentFunc: func() string { return locales.EmptyTitle(cx) },
										Style:       core.Style{FontSize: 12.5, Color: p.Secondary},
									}
								}
								var cards []core.Node
								for _, pr := range peers {
									peer := pr
									sel := peer.ID == activeID && (st.Ready || st.Reconnecting)
									meta := peer.Transport
									if sel {
										meta = fmtTransportLine(st)
									} else if peer.Sleeping {
										meta = locales.WaitingWakeSuffix(cx, peer.Transport)
									}
									cards = append(cards, base.Button{
										TestID: "sidebar-peer-" + peer.ID,
										Label:  peer.Name,
										OnPress: func(core.PressEvent) {
											a.route.Set(routeHome)
											a.selectPeer(peer)
										},
										Style: core.Style{
											Direction:    core.Column,
											AlignItems:   core.AlignStart,
											Gap:          2,
											Padding:      core.Symmetric(9, 12),
											CornerRadius: 12,
											BorderWidth:  1,
											Width:        core.Pct(100),
										},
										StyleFunc: func() core.Style {
											pal := paletteOf(cx)
											if sel {
												return core.Style{Background: pal.FillActive, BorderColor: pal.FillActive}
											}
											return core.Style{Background: pal.Canvas, BorderColor: pal.Hairline}
										},
										Children: []core.Node{
											core.Text{
												Content:  peer.Name,
												MaxLines: 1,
												Style:    core.Style{FontSize: 13, FontWeight: core.FontWeightBold},
												StyleFunc: func() core.Style {
													pal := paletteOf(cx)
													if sel {
														return core.Style{Color: pal.OnFill}
													}
													return core.Style{Color: pal.Ink}
												},
											},
											core.Text{
												Content:  meta,
												MaxLines: 1,
												Style:    core.Style{FontSize: 11, FontVariant: core.FontTabularNums},
												StyleFunc: func() core.Style {
													pal := paletteOf(cx)
													if sel {
														return core.Style{Color: pal.OnFill}
													}
													return core.Style{Color: pal.Secondary}
												},
											},
										},
									})
								}
								return core.View{
									Style:    core.Style{Direction: core.Column, Gap: 7, Width: core.Pct(100)},
									Children: cards,
								}
							}),
						},
					},
					core.Dynamic(func(cx *core.Scope) core.Node {
						rt := a.route.Get()
						return core.View{
							Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 6},
							Children: []core.Node{
								a.renderSmallChoicePill(cx, "sidebar-btn-letter", func() string { return locales.LetterBtn(cx) }, rt == routeLetter, func() {
									if a.route.GetUntracked() == routeLetter {
										a.dismissLetter()
									} else {
										a.route.Set(routeLetter)
									}
								}),
								a.renderSmallChoicePill(cx, "sidebar-btn-settings", func() string { return locales.SettingsBtn(cx) }, rt == routeSettings, func() {
									if a.route.GetUntracked() == routeSettings {
										a.route.Set(routeHome)
									} else {
										a.openSettingsPage()
									}
								}),
								a.renderSmallChoicePill(cx, "sidebar-btn-diag", func() string {
									if a.diagExported.Get() {
										return locales.ExportDiagDone(cx)
									}
									return locales.ExportDiagBtn(cx)
								}, a.diagExported.Get(), func() {
									a.exportDiagnosticsReport()
								}),
							},
						}
					}),
				},
			},
			// 1px vertical hairline
			core.View{
				Style:     core.Style{Width: core.Pt(1), Height: core.Pct(100)},
				StyleFunc: func() core.Style { return core.Style{Background: paletteOf(cx).Hairline} },
			},
			// Right Main Pane: switches cleanly between Direct Control Stream, Settings, and Letter while keeping Sidebar anchored!
			core.Dynamic(func(cx *core.Scope) core.Node {
				rt := a.route.Get()
				if rt == routeSettings {
					return core.View{
						Style:    core.Style{FlexGrow: 1, Height: core.Pct(100)},
						Children: []core.Node{a.renderSettingsPane(cx, m, true)},
					}
				}
				if rt == routeLetter {
					return core.View{
						Style:    core.Style{FlexGrow: 1, Height: core.Pct(100), AlignItems: core.AlignCenter},
						Children: []core.Node{a.renderLetterScreen(cx, m)},
					}
				}
				return core.Scroll{
					Style: core.Style{FlexGrow: 1, Height: core.Pct(100)},
					Children: []core.Node{
						core.Dynamic(func(cx *core.Scope) core.Node {
							st := a.device.Get()
							if !st.Ready && !st.Reconnecting {
								return a.renderWaitingEmptyBody(cx, m)
							}
							return core.View{
								Style: core.Style{Direction: core.Column, Padding: core.Symmetric(12, 6), Gap: 2, Width: core.Pct(100)},
								Children: []core.Node{
									a.renderDirectControlStream(cx, m, false),
									a.renderDesktopQuickBar(cx, m, st),
								},
							}
						}),
					},
				}
			}),
		},
	}
}

func (a *boseApp) renderDesktopQuickBar(cx *core.Scope, m layoutMetrics, st bmap.DeviceState) core.Node {
	var chips []core.Node
	if st.HasOnHead && st.OnHead.SupportsAutoPlay {
		on := st.OnHead.AutoPlay
		chips = append(chips, a.renderSmallChoicePill(cx, "desk-quick-autoplay", func() string { return locales.PrefAutoPlay(cx) }, on, func() {
			a.setOnHeadAction(!on, st.OnHead.AutoAnswer, st.OnHead.AutoTransparency)
		}))
	}
	if st.HasMultipoint {
		on := st.MultipointEnabled
		chips = append(chips, a.renderSmallChoicePill(cx, "desk-quick-multipoint", func() string { return locales.SourcesMultipointOn(cx) }, on, func() {
			a.setMultipointAction(!on)
		}))
	}
	if st.HasTouchControl {
		on := st.TouchEnabled
		chips = append(chips, a.renderSmallChoicePill(cx, "desk-quick-touch", func() string { return locales.PrefTouch(cx) }, on, func() {
			a.setTouchAction(!on)
		}))
	}
	chips = append(chips, a.renderSmallChoicePill(cx, "desk-quick-chirp", func() string { return locales.ChirpTriggerBtn(cx) }, st.ChirpActive, func() {
		if st.ChirpActive {
			a.triggerChirpConfirmed(false)
		} else {
			a.chirpSheetOpen.Set(true)
		}
	}))
	residentOn := a.launchAtLogin.Get()
	chips = append(chips, a.renderSmallChoicePill(cx, "desk-quick-resident", func() string { return locales.MacTrayResident(cx) }, residentOn, func() {
		a.toggleLaunchAtLogin()
	}))

	allItems := make([]core.Node, 0, len(chips)+1)
	allItems = append(allItems, core.Text{
		ContentFunc: func() string { return locales.MacQuickPrefs(cx) },
		Style:       core.Style{FontSize: 12, FontWeight: core.FontWeightBold, Margin: core.Edges{Right: 4}},
		StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Secondary} },
	})
	allItems = append(allItems, chips...)

	return core.View{
		TestID: "desktop-quick-prefs-bar",
		Style: core.Style{
			Direction:    core.Row,
			Wrap:         core.Wrap,
			AlignItems:   core.AlignCenter,
			Margin:       core.Edges{Top: 6, Right: m.PadH, Bottom: 4, Left: m.PadH},
			Padding:      core.Symmetric(9, 14),
			CornerRadius: 12,
			BorderWidth:  1,
			Gap:          6,
		},
		StyleFunc: func() core.Style {
			p := paletteOf(cx)
			return core.Style{Background: p.Subtle, BorderColor: p.Hairline}
		},
		Children: allItems,
	}
}
