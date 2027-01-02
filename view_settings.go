package main

import (
	"fmt"
	"strconv"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"cain.com/bosecontrol/internal/bmap"
	"cain.com/bosecontrol/locales"
)

// renderSettingsScreen draws Screen 07/10 ("二级 · 硬件与偏好") with inline switches & inline choice pills
// so zero Level-3 sub-pages exist anywhere in the product.
func (a *boseApp) renderSettingsScreen(cx *core.Scope, m layoutMetrics) core.Node {
	return a.renderSettingsPane(cx, m, true)
}

func (a *boseApp) renderSettingsPane(cx *core.Scope, m layoutMetrics, showBack bool) core.Node {
	btnSz := core.Points(38)
	if m.Touch {
		btnSz = m.MinHit - 2
	}
	var leftHeaderKids []core.Node
	if showBack {
		leftHeaderKids = append(leftHeaderKids, base.Button{
			TestID:    "btn-settings-back",
			LabelFunc: func() string { return locales.BackBtn(cx) },
			OnPress:   func(core.PressEvent) { a.route.Set(routeHome) },
			Style: core.Style{
				Width:          core.Pt(btnSz),
				Height:         core.Pt(btnSz),
				CornerRadius:   999,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
			},
			StyleFunc: func() core.Style { return core.Style{Background: paletteOf(cx).Subtle} },
			Children: []core.Node{
				handIconNode("nav-back", 17, func() core.Color { return paletteOf(cx).Ink }),
			},
		})
	}
	leftHeaderKids = append(leftHeaderKids, core.Text{
		ContentFunc: func() string { return locales.SettingsTitle(cx) },
		Style:       core.Style{FontSize: 16, FontWeight: core.FontWeightBold},
		StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
	})

	return core.View{
		TestID: "screen-settings",
		Style:  core.Style{Direction: core.Column, Width: core.Pct(100), Height: core.Pct(100)},
		StyleFunc: func() core.Style {
			return core.Style{Background: paletteOf(cx).Canvas}
		},
		Children: []core.Node{
			// Secondary Bar
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
					Padding:        core.Symmetric(8, m.PadH),
					Width:          core.Pct(100),
				},
				Children: []core.Node{
					core.View{
						Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10},
						Children: leftHeaderKids,
					},
					core.Dynamic(func(cx *core.Scope) core.Node {
						st := a.device.Get()
						tag := locales.PureLocalShort(cx)
						if st.Firmware != "" {
							fw := st.Firmware
							if idx := indexPlus(fw); idx > 0 {
								fw = fw[:idx]
							}
							tag = locales.PureLocalTag(cx, fw)
						}
						return core.View{
							Style:     core.Style{Padding: core.Symmetric(4.5, 10), CornerRadius: 999},
							StyleFunc: func() core.Style { return core.Style{Background: paletteOf(cx).Subtle} },
							Children: []core.Node{
								core.Text{
									Content:   tag,
									Style:     core.Style{FontSize: 11, FontVariant: core.FontTabularNums},
									StyleFunc: func() core.Style { return core.Style{Color: paletteOf(cx).Secondary} },
								},
							},
						}
					}),
				},
			},
			// Grouped preference sections
			core.Scroll{
				Style: core.Style{FlexGrow: 1, Width: core.Pct(100)},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						st := a.device.Get()
						var sections []core.Node

						// Group 1: Earcup Controls
						var g1 []core.Node
						if st.HasActionButton {
							curAct := st.ActionButton.CurrentAction
							g1 = append(g1, a.prefRowChips(cx, func() string { return locales.PrefShortcut(cx) }, []prefChipOpt{
								{id: "sc-anc", active: curAct == bmap.ActionAnr || curAct == bmap.ActionModesCarousel, label: func() string { return locales.ShortcutAnc(cx) }, onTap: func() { a.setShortcutAction(bmap.ActionAnr) }},
								{id: "sc-sp", active: curAct == bmap.ActionSpatialAudioCycle, label: func() string { return locales.ShortcutSpatial(cx) }, onTap: func() { a.setShortcutAction(bmap.ActionSpatialAudioCycle) }},
								{id: "sc-bat", active: curAct == bmap.ActionBatteryLevel, label: func() string { return locales.ShortcutBattery(cx) }, onTap: func() { a.setShortcutAction(bmap.ActionBatteryLevel) }},
								{id: "sc-src", active: curAct == bmap.ActionSwitchSource, label: func() string { return locales.ShortcutSource(cx) }, onTap: func() { a.setShortcutAction(bmap.ActionSwitchSource) }},
							}))
						}
						if st.HasTouchControl {
							g1 = append(g1, a.prefRowSwitch(cx, "switch-touch", func() string { return locales.PrefTouch(cx) }, st.TouchEnabled, a.setTouchAction))
						}
						if st.ModePersistence != nil {
							g1 = append(g1, a.prefRowSwitch(cx, "switch-persist-mode", func() string { return locales.PrefRememberMode(cx) }, *st.ModePersistence, a.setModePersistAction))
						}
						if st.HasMultipoint {
							g1 = append(g1, a.prefRowSwitch(cx, "switch-multipoint", func() string { return locales.PrefMultipoint(cx) }, st.MultipointEnabled, a.setMultipointAction))
						}
						if len(g1) > 0 {
							sections = append(sections, a.renderPrefGroup(cx, func() string { return locales.GroupControls(cx) }, g1))
						}

						// Group 2: Wear Detection & Calls
						var g2 []core.Node
						if st.HasOnHead {
							if st.OnHead.SupportsAutoPlay {
								g2 = append(g2, a.prefRowSwitch(cx, "switch-autoplay", func() string { return locales.PrefAutoPlay(cx) }, st.OnHead.AutoPlay, func(next bool) {
									a.setOnHeadAction(next, st.OnHead.AutoAnswer, st.OnHead.AutoTransparency)
								}))
							}
							if st.OnHead.SupportsAutoAnswer {
								g2 = append(g2, a.prefRowSwitch(cx, "switch-autoanswer", func() string { return locales.PrefAutoAnswer(cx) }, st.OnHead.AutoAnswer, func(next bool) {
									a.setOnHeadAction(st.OnHead.AutoPlay, next, st.OnHead.AutoTransparency)
								}))
							}
						}
						if st.HasConversation {
							g2 = append(g2, a.prefRowSwitch(cx, "switch-conversation", func() string { return locales.PrefConversation(cx) }, st.ConversationOn, a.setConversationAction))
						}
						if st.HasSidetone {
							cur := st.Sidetone.Mode
							g2 = append(g2, a.prefRowChips(cx, func() string { return locales.PrefSidetone(cx) }, []prefChipOpt{
								{id: "st-off", active: cur == bmap.SidetoneOff, label: func() string { return locales.SidetoneOff(cx) }, onTap: func() { a.setSidetoneAction(bmap.SidetoneOff) }},
								{id: "st-low", active: cur == bmap.SidetoneLow, label: func() string { return locales.SidetoneLow(cx) }, onTap: func() { a.setSidetoneAction(bmap.SidetoneLow) }},
								{id: "st-med", active: cur == bmap.SidetoneMedium, label: func() string { return locales.SidetoneMed(cx) }, onTap: func() { a.setSidetoneAction(bmap.SidetoneMedium) }},
								{id: "st-high", active: cur == bmap.SidetoneHigh, label: func() string { return locales.SidetoneHigh(cx) }, onTap: func() { a.setSidetoneAction(bmap.SidetoneHigh) }},
							}))
						}
						if len(g2) > 0 {
							sections = append(sections, a.renderPrefGroup(cx, func() string { return locales.GroupWearCall(cx) }, g2))
						}

						// Group 3: Voice, Power & Find Chirp
						var g3 []core.Node
						if st.HasVoicePrompts {
							vp := st.VoicePrompts
							g3 = append(g3, a.prefRowChips(cx, func() string { return locales.PrefVoice(cx) }, []prefChipOpt{
								{id: "vp-zh", active: vp.Enabled && vp.LanguageID == 8, label: func() string { return "中文" }, onTap: func() { a.setVoiceAction(true, 8) }},
								{id: "vp-en", active: vp.Enabled && (vp.LanguageID == 1 || vp.LanguageID == 0), label: func() string { return "EN" }, onTap: func() { a.setVoiceAction(true, 1) }},
								{id: "vp-ja", active: vp.Enabled && vp.LanguageID == 15, label: func() string { return "日本語" }, onTap: func() { a.setVoiceAction(true, 15) }},
								{id: "vp-off", active: !vp.Enabled, label: func() string { return locales.VoiceOff(cx) }, onTap: func() { a.setVoiceAction(false, vp.LanguageID) }},
							}))
						}
						if st.HasStandby {
							sb := st.StandbyMinutes
							g3 = append(g3, a.prefRowChips(cx, func() string { return locales.PrefStandby(cx) }, []prefChipOpt{
								{id: "sb-20", active: sb == 20, label: func() string { return locales.Standby20m(cx) }, onTap: func() { a.setStandbyAction(20) }},
								{id: "sb-60", active: sb == 60, label: func() string { return locales.Standby1h(cx) }, onTap: func() { a.setStandbyAction(60) }},
								{id: "sb-180", active: sb == 180, label: func() string { return locales.Standby3h(cx) }, onTap: func() { a.setStandbyAction(180) }},
								{id: "sb-0", active: sb == 0, label: func() string { return locales.StandbyNever(cx) }, onTap: func() { a.setStandbyAction(0) }},
							}))
						}
						if st.Ready {
							if st.ChirpActive {
								g3 = append(g3, a.prefRowAction(cx, "btn-chirp-stop", func() string { return locales.PrefChirp(cx) }, func() string { return locales.ChirpStopBtn(cx) }, true, func() {
									a.triggerChirpConfirmed(false)
								}))
							} else {
								g3 = append(g3, a.prefRowAction(cx, "btn-chirp-open-confirm", func() string { return locales.PrefChirp(cx) }, func() string { return locales.ChirpTriggerBtn(cx) }, false, func() {
									a.chirpSheetOpen.Set(true)
								}))
							}
						}
						if len(g3) > 0 {
							sections = append(sections, a.renderPrefGroup(cx, func() string { return locales.GroupVoicePower(cx) }, g3))
						}

						// Group 4: About, Rename, Patronage & Diagnostics
						var g4 []core.Node
						if st.Ready {
							g4 = append(g4, core.View{
								Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, Padding: core.Symmetric(7, 0)},
								Children: []core.Node{
									handIconNode("action-edit", 15, func() core.Color { return paletteOf(cx).Secondary }),
									ui.Input{
										TestID:      "input-headphone-name",
										Placeholder: st.Name,
										Value:       a.renameDraft.Get,
										OnChange:    a.renameDraft.Set,
										Style:       core.Style{FlexGrow: 1},
									},
									a.renderSmallChoicePill(cx, "btn-rename-apply", func() string { return locales.RenameSaveBtn(cx) }, true, func() {
										a.applyRenameAction()
									}),
								},
							})
						}
						g4 = append(g4, a.prefRowAction(cx, "btn-reopen-letter", func() string { return locales.LetterTitle(cx) }, func() string { return locales.LetterBtn(cx) }, false, func() {
							a.route.Set(routeLetter)
						}))
						if a.canPurchasePatronage(cx) {
							if a.isPatron.Get() {
								g4 = append(g4, core.View{
									TestID: "patron-thanks-row",
									Style:  core.Style{Padding: core.Symmetric(9, 0)},
									Children: []core.Node{
										core.Text{
											ContentFunc: func() string { return locales.PrefSupportThanks(cx) },
											Style:       core.Style{FontSize: 13, FontWeight: core.FontWeightSemibold},
											StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
										},
									},
								})
							} else {
								g4 = append(g4, core.View{
									Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Gap: 8, Padding: core.Symmetric(8, 0)},
									Children: []core.Node{
										core.View{
											Style: core.Style{Direction: core.Column, Gap: 1, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
											Children: []core.Node{
												core.Text{
													ContentFunc: func() string { return locales.PrefSupportShortTitle(cx) },
													MaxLines:    1,
													Style:       core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
													StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
												},
												core.Text{
													ContentFunc: func() string { return locales.PrefSupportShortSub(cx) },
													MaxLines:    1,
													Style:       core.Style{FontSize: 11},
													StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Secondary} },
												},
											},
										},
										core.View{
											Style: core.Style{Direction: core.Row, Gap: 5, FlexShrink: core.NoShrink},
											Children: []core.Node{
												a.renderSmallChoicePill(cx, "btn-patron-restore", func() string { return locales.PrefSupportRestoreBtn(cx) }, false, a.restorePatronage),
												a.renderSmallChoicePill(cx, "btn-patron-buy", func() string { return a.patronButtonLabel(cx) }, true, a.purchaseLifetimeTip),
											},
										},
									},
								})
							}
						}
						diagLabelFn := func() string {
							cur := a.device.Get()
							if !cur.Ready {
								return locales.PrefDiagIdleSummary(cx)
							}
							tr := cur.TransportKind
							if tr == "" {
								tr = "BLE"
							}
							return locales.PrefDiagSummary(cx, cur.Name, tr, strconv.Itoa(cur.ProbeOKCount))
						}
						exportBtnFn := func() string {
							if a.diagExported.Get() {
								return locales.ExportDiagDone(cx)
							}
							return locales.ExportDiagBtn(cx)
						}
						g4 = append(g4, a.prefRowAction(cx, "btn-export-diag", diagLabelFn, exportBtnFn, a.diagExported.Get(), func() {
							a.exportDiagnosticsReport()
						}))

						sections = append(sections, a.renderPrefGroup(cx, func() string { return locales.GroupAboutDiag(cx) }, g4))

						return core.View{
							Style:    core.Style{Direction: core.Column, Gap: 12, Padding: core.Edges{Top: 6, Right: m.PadH, Bottom: 22, Left: m.PadH}},
							Children: sections,
						}
					}),
				},
			},
		},
	}
}

func indexPlus(s string) int {
	for i := 0; i < len(s); i++ {
		if s[i] == '+' {
			return i
		}
	}
	return -1
}

type prefChipOpt struct {
	id     string
	active bool
	label  func() string
	onTap  func()
}

func (a *boseApp) renderPrefGroup(cx *core.Scope, titleFn func() string, rows []core.Node) core.Node {
	var body []core.Node
	for i, r := range rows {
		body = append(body, r)
		if i < len(rows)-1 {
			body = append(body, core.View{
				Style:     core.Style{Height: core.Pt(1), Width: core.Pct(100)},
				StyleFunc: func() core.Style { return core.Style{Background: paletteOf(cx).Hairline} },
			})
		}
	}
	return core.View{
		Style: core.Style{Direction: core.Column, Gap: 5, Width: core.Pct(100)},
		Children: []core.Node{
			core.Text{
				ContentFunc: titleFn,
				Style:       core.Style{FontSize: 11.5, FontWeight: core.FontWeightBold},
				StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Secondary} },
			},
			core.View{
				Style: core.Style{
					Direction:    core.Column,
					Padding:      core.Symmetric(4, 12),
					CornerRadius: 14,
					BorderCurve:  core.BorderCurveContinuous,
					BorderWidth:  1,
					Width:        core.Pct(100),
				},
				StyleFunc: func() core.Style {
					p := paletteOf(cx)
					return core.Style{Background: p.Subtle, BorderColor: p.Hairline}
				},
				Children: body,
			},
		},
	}
}

func (a *boseApp) prefRowSwitch(cx *core.Scope, testID string, labelFn func() string, on bool, onToggle func(bool)) core.Node {
	return core.View{
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Padding:        core.Symmetric(8, 0),
			Gap:            10,
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: labelFn,
				Style:       core.Style{FontSize: 13.5, FontWeight: core.FontWeightMedium, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
				StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
			},
			a.renderMonoSwitch(cx, testID, on, onToggle),
		},
	}
}

func (a *boseApp) prefRowChips(cx *core.Scope, labelFn func() string, opts []prefChipOpt) core.Node {
	var chips []core.Node
	for _, o := range opts {
		opt := o
		chips = append(chips, base.Button{
			TestID:    "pref-chip-" + opt.id,
			LabelFunc: opt.label,
			OnPress:   func(core.PressEvent) { opt.onTap() },
			Style: core.Style{
				Padding:      core.Symmetric(4, 8.5),
				CornerRadius: 999,
				BorderWidth:  1,
			},
			StyleFunc: func() core.Style {
				p := paletteOf(cx)
				if opt.active {
					return core.Style{Background: p.FillActive, BorderColor: p.FillActive}
				}
				return core.Style{Background: p.Canvas, BorderColor: p.Hairline}
			},
			Children: []core.Node{
				core.Text{
					ContentFunc: opt.label,
					Style: core.Style{
						FontSize: 11,
						FontWeight: func() core.FontWeight {
							if opt.active {
								return core.FontWeightBold
							}
							return core.FontWeightMedium
						}(),
					},
					StyleFunc: func() core.Style {
						p := paletteOf(cx)
						if opt.active {
							return core.Style{Color: p.OnFill}
						}
						return core.Style{Color: p.Secondary}
					},
				},
			},
		})
	}
	return core.View{
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Padding:        core.Symmetric(8, 0),
			Gap:            8,
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: labelFn,
				Style:       core.Style{FontSize: 13.5, FontWeight: core.FontWeightMedium},
				StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
			},
			core.View{
				Style:    core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 4, JustifyContent: core.JustifyEnd},
				Children: chips,
			},
		},
	}
}

func (a *boseApp) prefRowAction(cx *core.Scope, testID string, labelFn, btnFn func() string, inverted bool, onPress func()) core.Node {
	return core.View{
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Padding:        core.Symmetric(8, 0),
			Gap:            8,
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: labelFn,
				MaxLines:    1,
				Style:       core.Style{FontSize: 13, FontWeight: core.FontWeightMedium, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), FontVariant: core.FontTabularNums},
				StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
			},
			a.renderSmallChoicePill(cx, testID, btnFn, inverted, onPress),
		},
	}
}

// renderChirpConfirmSheet draws Screen 08 ("半屏 · 查找耳机防伤耳确认").
func (a *boseApp) renderChirpConfirmSheet(cx *core.Scope, m layoutMetrics) core.Node {
	return ui.Sheet{
		TestID:       "sheet-chirp-confirm",
		Open:         a.chirpSheetOpen.Get,
		CloseOnSwipe: true,
		OnClose:      func() { a.chirpSheetOpen.Set(false) },
		LabelFunc:    func() string { return locales.ChirpConfirmTitle(cx) },
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Column, Gap: 14, Padding: core.Symmetric(16, 20)},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
						Children: []core.Node{
							handIconNode("ctrl-find-chirp", 22, func() core.Color { return paletteOf(cx).Ink }),
							core.Text{
								ContentFunc: func() string { return locales.ChirpConfirmTitle(cx) },
								Style:       core.Style{FontSize: 16.5, FontWeight: core.FontWeightBold, FlexGrow: 1},
								StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
							},
						},
					},
					core.Text{
						ContentFunc: func() string { return locales.ChirpConfirmBody(cx) },
						Style:       core.Style{FontSize: 13, LineHeight: 20},
						StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Secondary} },
					},
					core.View{
						Style: core.Style{Direction: core.Row, Gap: 10, Padding: core.Edges{Top: 4, Bottom: 6}},
						Children: []core.Node{
							base.Button{
								TestID:    "btn-chirp-cancel",
								LabelFunc: func() string { return locales.CancelBtn(cx) },
								OnPress:   func(core.PressEvent) { a.chirpSheetOpen.Set(false) },
								Style: core.Style{
									MinHeight:      core.Pt(max(44, m.MinHit)),
									Padding:        core.Symmetric(10, 22),
									CornerRadius:   999,
									BorderWidth:    1,
									AlignItems:     core.AlignCenter,
									JustifyContent: core.JustifyCenter,
								},
								StyleFunc: func() core.Style {
									p := paletteOf(cx)
									return core.Style{Background: p.Subtle, BorderColor: p.Hairline}
								},
								Children: []core.Node{
									core.Text{
										ContentFunc: func() string { return locales.CancelBtn(cx) },
										Style:       core.Style{FontSize: 13.5, FontWeight: core.FontWeightMedium},
										StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
									},
								},
							},
							base.Button{
								TestID:    "btn-chirp-confirm-play",
								LabelFunc: func() string { return locales.ChirpConfirmBtn(cx) },
								OnPress: func(core.PressEvent) {
									a.chirpSheetOpen.Set(false)
									a.triggerChirpConfirmed(true)
								},
								Style: core.Style{
									FlexGrow:       1,
									MinHeight:      core.Pt(max(44, m.MinHit)),
									Padding:        core.Symmetric(10, 20),
									CornerRadius:   999,
									AlignItems:     core.AlignCenter,
									JustifyContent: core.JustifyCenter,
								},
								StyleFunc: func() core.Style { return core.Style{Background: paletteOf(cx).FillActive} },
								Children: []core.Node{
									core.Text{
										ContentFunc: func() string { return locales.ChirpConfirmBtn(cx) },
										Style:       core.Style{FontSize: 13.5, FontWeight: core.FontWeightBold},
										StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).OnFill} },
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func (a *boseApp) alwaysExpandDesktopEQ(cx *core.Scope, m layoutMetrics) bool {
	return isDesktopEnv(cx) && !m.CompactPane && cx.Env().Window().Width >= 700
}

func fmtTransportLine(st bmap.DeviceState) string {
	tr := st.TransportKind
	if tr == "" {
		tr = "BLE"
	}
	if st.HasBattery {
		if st.RemainingMinutes >= 60 {
			return fmt.Sprintf("%s · %d%% (%dh)", tr, st.MainBattery, (st.RemainingMinutes+30)/60)
		}
		return fmt.Sprintf("%s · %d%%", tr, st.MainBattery)
	}
	return tr
}
