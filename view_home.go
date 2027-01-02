package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"

	"cain.com/bosecontrol/internal/bmap"
	"cain.com/bosecontrol/locales"
)

func modeQuietWord(cx *core.Scope) string     { return locales.ModeQuiet(cx) }
func modeAwareWord(cx *core.Scope) string     { return locales.ModeAware(cx) }
func modeImmersionWord(cx *core.Scope) string { return locales.ModeImmersion(cx) }
func modeCinemaWord(cx *core.Scope) string    { return locales.ModeCinema(cx) }

func modeIconName(m bmap.ModeSlot) string {
	low := strings.ToLower(m.DisplayName())
	switch {
	case strings.Contains(low, "quiet") || strings.Contains(low, "安静"):
		return "mode-quiet"
	case strings.Contains(low, "aware") || strings.Contains(low, "transp") || strings.Contains(low, "感知") || strings.Contains(low, "通透"):
		return "mode-aware"
	case strings.Contains(low, "immers") || strings.Contains(low, "沉浸"):
		return "mode-immersion"
	case strings.Contains(low, "cinema") || strings.Contains(low, "影院"):
		return "mode-cinema"
	case strings.Contains(low, "commute") || strings.Contains(low, "通勤"):
		return "mode-commute"
	case strings.Contains(low, "focus") || strings.Contains(low, "专注"):
		return "mode-focus"
	case strings.Contains(low, "run") || strings.Contains(low, "跑步"):
		return "mode-run"
	case strings.Contains(low, "work") || strings.Contains(low, "办公"):
		return "mode-work"
	default:
		return ""
	}
}

// renderPeerTopBar draws the AirSend-inspired top bar: horizontal 1-tap paired headphone pills
// (active solid black, sleeping/idle outlined, 2.5s reconnecting grace pill) + Letter & Settings round buttons.
func (a *boseApp) renderPeerTopBar(cx *core.Scope, m layoutMetrics) core.Node {
	btnSz := core.Points(38)
	if m.Touch {
		btnSz = m.MinHit - 2
	}
	roundAction := func(testID, iconName string, labelFn func() string, onPress func()) core.Node {
		return base.Button{
			TestID:    testID,
			LabelFunc: labelFn,
			OnPress:   func(core.PressEvent) { onPress() },
			Style: core.Style{
				Width:          core.Pt(btnSz),
				Height:         core.Pt(btnSz),
				CornerRadius:   999,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				FlexShrink:     core.NoShrink,
			},
			StyleFunc: func() core.Style {
				return core.Style{Background: paletteOf(cx).Subtle}
			},
			Children: []core.Node{
				handIconNode(iconName, 17, func() core.Color { return paletteOf(cx).Ink }),
			},
		}
	}

	return core.View{
		TestID: "nav-peer-topbar",
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Padding:        core.Symmetric(6, m.PadH),
			Gap:            8,
			Width:          core.Pct(100),
		},
		Children: []core.Node{
			core.Scroll{
				Horizontal:    true,
				HideIndicator: true,
				Style:         core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						peers := a.peers.Get()
						st := a.device.Get()
						activeID := a.activePeerID.Get()
						p := paletteOf(cx)

						if len(peers) == 0 {
							lbl := locales.PureLocalShort(cx)
							if st.Ready && st.Name != "" {
								lbl = st.Name
							}
							return a.renderSinglePeerPill(cx, "peer-pill-default", lbl, st.Ready, st.Reconnecting, nil)
						}
						pills := make([]core.Node, 0, len(peers))
						for _, peer := range peers {
							pr := peer
							isSel := pr.ID == activeID && (st.Ready || st.Reconnecting)
							label := pr.Name
							if !isSel && pr.Sleeping && !st.Ready && len(peers) > 0 && pr.ID == peers[0].ID {
								label = locales.WaitingWakeSuffix(cx, pr.Name)
							} else if pr.ID == activeID && st.Reconnecting {
								label = locales.ReconnectingSuffix(cx, pr.Name)
							}
							_ = p
							pills = append(pills, a.renderSinglePeerPill(cx, "peer-pill-"+pr.ID, label, isSel, pr.ID == activeID && st.Reconnecting, func() {
								a.selectPeer(pr)
							}))
						}
						return core.View{
							Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 7, Padding: core.Edges{Right: 8}},
							Children: pills,
						}
					}),
				},
			},
			core.View{
				Style:     core.Style{Width: core.Pt(1), Height: core.Pt(20), FlexShrink: core.NoShrink},
				StyleFunc: func() core.Style { return core.Style{Background: paletteOf(cx).Hairline} },
			},
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, FlexShrink: core.NoShrink},
				Children: []core.Node{
					roundAction("btn-open-letter", "nav-letter", func() string { return locales.LetterBtn(cx) }, func() {
						a.route.Set(routeLetter)
					}),
					roundAction("btn-open-settings", "nav-settings", func() string { return locales.SettingsBtn(cx) }, func() {
						a.openSettingsPage()
					}),
				},
			},
		},
	}
}

func (a *boseApp) renderSinglePeerPill(cx *core.Scope, testID, label string, active, grace bool, onPress func()) core.Node {
	return base.Button{
		TestID:  testID,
		Label:   label,
		OnPress: func(core.PressEvent) { if onPress != nil { onPress() } },
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			Gap:            6,
			MinHeight:      core.Pt(31),
			Padding:        core.Symmetric(5.5, 10.5),
			CornerRadius:   999,
			BorderWidth:    1,
			FlexShrink:     core.NoShrink,
		},
		StyleFunc: func() core.Style {
			p := paletteOf(cx)
			if active {
				return core.Style{Background: p.FillActive, BorderColor: p.FillActive}
			}
			if grace {
				return core.Style{Background: p.Subtle, BorderColor: p.BorderInk}
			}
			return core.Style{Background: p.Canvas, BorderColor: p.Hairline}
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{Width: core.Pt(6), Height: core.Pt(6), CornerRadius: 99, FlexShrink: core.NoShrink},
				StyleFunc: func() core.Style {
					p := paletteOf(cx)
					if active {
						return core.Style{Background: p.OnFill}
					}
					return core.Style{Background: p.Secondary}
				},
			},
			core.Text{
				Content:  label,
				MaxLines: 1,
				Style: core.Style{
					FontSize: 12.5,
					FontWeight: func() core.FontWeight {
						if active {
							return core.FontWeightBold
						}
						return core.FontWeightMedium
					}(),
				},
				StyleFunc: func() core.Style {
					p := paletteOf(cx)
					if active {
						return core.Style{Color: p.OnFill}
					}
					return core.Style{Color: p.Ink}
				},
			},
		},
	}
}

// renderCompactDeviceHero draws the 100pt compact horizontal device hero (Name + Battery/Hours or L/R/Case pills + Hand-drawn hardware sketch).
func (a *boseApp) renderCompactDeviceHero(cx *core.Scope, m layoutMetrics) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		st := a.device.Get()
		p := paletteOf(cx)

		var batteryRow core.Node
		if st.IsEarbuds && (st.LeftBattery >= 0 || st.RightBattery >= 0 || st.CaseBattery >= 0) {
			var badges []core.Node
			addBadge := func(iconName, txt string) {
				badges = append(badges, core.View{
					Style: core.Style{
						Direction:    core.Row,
						AlignItems:   core.AlignCenter,
						Gap:          4,
						Padding:      core.Symmetric(3.5, 7.5),
						CornerRadius: 999,
						BorderWidth:  1,
						Background:   p.Subtle,
						BorderColor:  p.Hairline,
					},
					Children: []core.Node{
						handIconNode(iconName, 13, func() core.Color { return paletteOf(cx).Ink }),
						core.Text{
							Content: txt,
							Style:   core.Style{FontSize: 11.5, FontWeight: core.FontWeightBold, FontVariant: core.FontTabularNums, Color: p.Ink},
						},
					},
				})
			}
			if st.LeftBattery >= 0 {
				addBadge("status-earbud-l", fmt.Sprintf("%d%%", st.LeftBattery))
			}
			if st.RightBattery >= 0 {
				addBadge("status-earbud-r", fmt.Sprintf("%d%%", st.RightBattery))
			}
			if st.CaseBattery >= 0 {
				addBadge("status-case", fmt.Sprintf("%d%%", st.CaseBattery))
			}
			batteryRow = core.View{
				TestID:   "hero-earbuds-battery",
				Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, Wrap: core.Wrap},
				Children: badges,
			}
		} else if st.HasBattery {
			batIcon := "status-battery-full"
			if st.Charging {
				batIcon = "status-charging"
			} else if st.MainBattery <= 20 {
				batIcon = "status-battery-low"
			} else if st.MainBattery <= 55 {
				batIcon = "status-battery-mid"
			}
			batText := locales.BatteryPctOnly(cx, strconv.Itoa(st.MainBattery))
			if st.RemainingMinutes >= 60 {
				batText = locales.BatteryHours(cx, strconv.Itoa(st.MainBattery), strconv.Itoa((st.RemainingMinutes+30)/60))
			}
			batteryRow = core.View{
				TestID: "hero-overear-battery",
				Style:  core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6},
				Children: []core.Node{
					handIconNode(batIcon, 16, func() core.Color { return paletteOf(cx).Ink }),
					core.Text{
						Content: batText,
						Style:   core.Style{FontSize: 12.5, FontWeight: core.FontWeightSemibold, FontVariant: core.FontTabularNums, Color: p.Secondary},
					},
				},
			}
		}

		return core.View{
			TestID: "hero-compact-device",
			Style: core.Style{
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
				Padding:        core.Edges{Top: 4, Right: m.PadH + 2, Bottom: 6, Left: m.PadH + 2},
				Gap:            10,
				Width:          core.Pct(100),
			},
			Children: []core.Node{
				core.View{
					Style: core.Style{Direction: core.Column, Gap: 6, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
					Children: []core.Node{
						core.Text{
							TestID:   "hero-device-name",
							Content:  st.Name,
							MaxLines: 1,
							Style:    core.Style{FontSize: m.TitleSize, FontWeight: core.FontWeightBold, Color: p.Ink},
						},
						batteryRow,
					},
				},
				core.SVGView{
					TestID: "hero-device-sketch",
					SVG:    deviceIllustrationSVG(st.Silhouette, p.Dark),
					Style:  core.Style{Width: core.Pt(116), Height: core.Pt(80), FlexShrink: core.NoShrink},
				},
			},
		}
	})
}

// renderDirectControlStream draws the cardless 1px hairline Level 1 direct-manipulation surface.
func (a *boseApp) renderDirectControlStream(cx *core.Scope, m layoutMetrics, includeHero bool) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		st := a.device.Get()
		var rows []core.Node

		if includeHero {
			rows = append(rows, a.renderCompactDeviceHero(cx, m))
		}
		if st.HasModes {
			rows = append(rows, a.renderModeStrip(cx, m, st))
		}
		if st.HasCNC || st.HasAnr {
			if len(rows) > 0 {
				rows = append(rows, hairlineDivider(cx, m.PadH))
			}
			rows = append(rows, a.renderDirectAncBlock(cx, m, st))
		}
		if st.HasSpatial {
			if len(rows) > 0 {
				rows = append(rows, hairlineDivider(cx, m.PadH))
			}
			rows = append(rows, a.renderDirectSpatialRow(cx, m, st))
		}
		if st.IsEarbuds && st.HasOnHead && st.OnHead.SupportsAutoTrans {
			if len(rows) > 0 {
				rows = append(rows, hairlineDivider(cx, m.PadH))
			}
			rows = append(rows, a.renderDirectAutoTransRow(cx, m, st))
		}
		if st.HasSources {
			if len(rows) > 0 {
				rows = append(rows, hairlineDivider(cx, m.PadH))
			}
			rows = append(rows, a.renderDirectSourcesBlock(cx, m, st))
		}
		if st.HasEQ {
			if len(rows) > 0 {
				rows = append(rows, hairlineDivider(cx, m.PadH))
			}
			rows = append(rows, a.renderDirectEQBlock(cx, m, st))
		}
		if st.HasVolume {
			if len(rows) > 0 {
				rows = append(rows, hairlineDivider(cx, m.PadH))
			}
			rows = append(rows, a.renderDirectVolumeRow(cx, m, st))
		}

		return core.View{
			TestID:   "direct-control-stream",
			Style:    core.Style{Direction: core.Column, Width: core.Pct(100)},
			Children: rows,
		}
	})
}

func (a *boseApp) renderModeStrip(cx *core.Scope, m layoutMetrics, st bmap.DeviceState) core.Node {
	var pills []core.Node
	for _, slot := range st.Modes {
		if !slot.Usable() {
			continue
		}
		sl := slot
		active := sl.Index == st.CurrentMode
		lbl := modeDisplayLabel(cx, sl)
		icName := modeIconName(sl)

		var kids []core.Node
		if icName != "" {
			kids = append(kids, handIconNode(icName, 14, func() core.Color {
				p := paletteOf(cx)
				if active {
					return p.OnFill
				}
				return p.Ink
			}))
		}
		kids = append(kids, core.Text{
			Content:  lbl,
			MaxLines: 1,
			Style: core.Style{
				FontSize: 12.5,
				FontWeight: func() core.FontWeight {
					if active {
						return core.FontWeightBold
					}
					return core.FontWeightMedium
				}(),
			},
			StyleFunc: func() core.Style {
				p := paletteOf(cx)
				if active {
					return core.Style{Color: p.OnFill}
				}
				return core.Style{Color: p.Ink}
			},
		})
		if sl.Editable {
			kids = append(kids, handIconNode("action-edit", 12, func() core.Color {
				p := paletteOf(cx)
				if active {
					return p.OnFill
				}
				return p.Secondary
			}))
		}

		pills = append(pills, base.Button{
			TestID: fmt.Sprintf("btn-mode-%d", sl.Index),
			Label:  lbl,
			OnPress: func(core.PressEvent) {
				if sl.Editable && active {
					a.openModeEditorSheet(sl, false)
				} else {
					a.switchModeAction(sl.Index)
				}
			},
			Style: core.Style{
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Gap:          5,
				MinHeight:    core.Pt(34),
				Padding:      core.Symmetric(7, 11),
				CornerRadius: 999,
				BorderWidth:  1,
				FlexShrink:   core.NoShrink,
			},
			StyleFunc: func() core.Style {
				p := paletteOf(cx)
				if active {
					return core.Style{Background: p.FillActive, BorderColor: p.FillActive}
				}
				return core.Style{Background: p.Subtle, BorderColor: p.Hairline}
			},
			Children: kids,
		})
	}

	if st.CanCreateMode && st.FreeSlotIndex >= 0 {
		freeIdx := uint8(st.FreeSlotIndex)
		pills = append(pills, base.Button{
			TestID:    "btn-mode-add",
			LabelFunc: func() string { return locales.SheetModeNewTitle(cx) },
			OnPress: func(core.PressEvent) {
				wb := false
				sp := uint8(0)
				anc := true
				a.openModeEditorSheet(bmap.ModeSlot{
					Index:       freeIdx,
					PromptID:    7,
					Editable:    true,
					Configured:  true,
					Favorite:    true,
					Name:        locales.ModeCommute(cx),
					CncLevel:    8,
					SpatialMode: &sp,
					WindBlock:   &wb,
					AncToggle:   &anc,
				}, true)
			},
			Style: core.Style{
				Width:          core.Pt(34),
				Height:         core.Pt(34),
				CornerRadius:   999,
				BorderWidth:    1,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				FlexShrink:     core.NoShrink,
			},
			StyleFunc: func() core.Style {
				p := paletteOf(cx)
				return core.Style{Background: p.Subtle, BorderColor: p.Hairline}
			},
			Children: []core.Node{
				handIconNode("nav-plus", 14, func() core.Color { return paletteOf(cx).Ink }),
			},
		})
	}

	return core.Scroll{
		TestID:        "control-mode-strip",
		Horizontal:    true,
		HideIndicator: true,
		Style:         core.Style{Width: core.Pct(100)},
		Children: []core.Node{
			core.View{
				Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, Padding: core.Edges{Top: 2, Right: m.PadH, Bottom: 10, Left: m.PadH}},
				Children: pills,
			},
		},
	}
}

func (a *boseApp) renderDirectAncBlock(cx *core.Scope, m layoutMetrics, st bmap.DeviceState) core.Node {
	// Legacy QC35 4-mode ANR renders inline 4-pill selector without slider
	if st.HasAnr && !st.HasCNC {
		opts := []struct {
			mode uint8
			lbl  func() string
		}{
			{bmap.AnrOff, func() string { return locales.AnrOff(cx) }},
			{bmap.AnrLow, func() string { return locales.AnrLow(cx) }},
			{bmap.AnrWind, func() string { return locales.AnrWind(cx) }},
			{bmap.AnrHigh, func() string { return locales.AnrHigh(cx) }},
		}
		var segs []core.Node
		for _, o := range opts {
			opt := o
			on := st.AnrMode == opt.mode
			segs = append(segs, a.renderSmallChoicePill(cx, fmt.Sprintf("btn-anr-%d", opt.mode), opt.lbl, on, func() {
				a.setAnrAction(opt.mode)
			}))
		}
		return core.View{
			TestID: "control-direct-anr",
			Style: core.Style{
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
				Padding:        core.Symmetric(10, m.PadH),
				Width:          core.Pct(100),
			},
			Children: []core.Node{
				a.renderSectionLead(cx, "ctrl-anc", func() string { return locales.AncTitle(cx) }, ""),
				core.View{Style: core.Style{Direction: core.Row, Gap: 5}, Children: segs},
			},
		}
	}

	var rightCtrl core.Node
	if st.HasWindBlock {
		wbOn := st.WindBlock
		rightCtrl = base.Button{
			TestID:    "btn-toggle-wind",
			LabelFunc: func() string { return locales.WindBlock(cx) },
			OnPress: func(core.PressEvent) {
				a.setNoiseAction(st.CncStep, !wbOn)
			},
			Style: core.Style{
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Gap:          4,
				Padding:      core.Symmetric(5, 10),
				CornerRadius: 999,
				BorderWidth:  1,
			},
			StyleFunc: func() core.Style {
				p := paletteOf(cx)
				if wbOn {
					return core.Style{Background: p.FillActive, BorderColor: p.FillActive}
				}
				return core.Style{Background: p.Subtle, BorderColor: p.Hairline}
			},
			Children: []core.Node{
				handIconNode("ctrl-wind", 13, func() core.Color {
					p := paletteOf(cx)
					if wbOn {
						return p.OnFill
					}
					return p.Ink
				}),
				core.Text{
					ContentFunc: func() string { return locales.WindBlock(cx) },
					Style:       core.Style{FontSize: 11, FontWeight: core.FontWeightBold},
					StyleFunc: func() core.Style {
						p := paletteOf(cx)
						if wbOn {
							return core.Style{Color: p.OnFill}
						}
						return core.Style{Color: p.Ink}
					},
				},
			},
		}
	}

	// 11-step tactile clickable ruler (0..10 with major 0 / 5 / 10 labels) directly beneath the monochrome ink scrubber
	var ticks []core.Node
	for i := 0; i <= 10; i++ {
		step := i
		lit := step <= st.CncStep
		tall := step%5 == 0
		h := core.Points(4.5)
		if tall {
			h = 7.5
		}
		var tickKids []core.Node
		tickKids = append(tickKids, core.View{
			Style: core.Style{Width: core.Pt(1.5), Height: core.Pt(h), CornerRadius: 1},
			StyleFunc: func() core.Style {
				p := paletteOf(cx)
				if lit {
					return core.Style{Background: p.Ink}
				}
				return core.Style{Background: p.Hairline}
			},
		})
		if tall {
			tickKids = append(tickKids, core.Text{
				Content: strconv.Itoa(step),
				Style:   core.Style{FontSize: 9.5, FontWeight: core.FontWeightSemibold, FontVariant: core.FontTabularNums},
				StyleFunc: func() core.Style {
					p := paletteOf(cx)
					if step == st.CncStep {
						return core.Style{Color: p.Ink}
					}
					return core.Style{Color: p.Secondary}
				},
			})
		}
		ticks = append(ticks, base.Button{
			TestID:  fmt.Sprintf("anc-tick-%d", step),
			Label:   fmt.Sprintf("ANC %d", step),
			OnPress: func(core.PressEvent) { a.setNoiseAction(step, a.device.GetUntracked().WindBlock) },
			Style: core.Style{
				Width:          core.Pt(18),
				Direction:      core.Column,
				Gap:            2,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyStart,
				FlexShrink:     core.NoShrink,
			},
			Children: tickKids,
		})
	}

	return core.View{
		TestID: "control-direct-anc",
		Style: core.Style{
			Direction: core.Column,
			Gap:       2,
			Padding:   core.Symmetric(10, m.PadH),
			Width:     core.Pct(100),
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Width: core.Pct(100)},
				Children: []core.Node{
					a.renderSectionLead(cx, "ctrl-anc", func() string { return locales.AncTitle(cx) }, fmt.Sprintf("%d / 10", st.CncStep)),
					rightCtrl,
				},
			},
			renderMonoSlider(cx, monoSliderConfig{
				TestID:    "slider-anc",
				LabelFunc: func() string { return locales.AncTitle(cx) },
				Min:       0,
				Max:       10,
				Step:      1,
				MarksKind: monoMarksNone,
				Value:     func() float64 { return float64(a.device.Get().CncStep) },
				OnChange: func(v float64) {
					a.setNoiseAction(int(v+0.5), a.device.GetUntracked().WindBlock)
				},
				Style: core.Style{Width: core.Pct(100)},
			}),
			core.View{
				Style:    core.Style{Direction: core.Row, AlignItems: core.AlignStart, JustifyContent: core.JustifySpaceBetween, Width: core.Pct(100)},
				Children: ticks,
			},
		},
	}
}

func (a *boseApp) renderDirectSpatialRow(cx *core.Scope, m layoutMetrics, st bmap.DeviceState) core.Node {
	choices := []struct {
		id    string
		val   uint8
		label func() string
	}{
		{"off", bmap.SpatialOff, func() string { return locales.SpatialOff(cx) }},
		{"static", bmap.SpatialStatic, func() string { return locales.SpatialStatic(cx) }},
		{"dynamic", bmap.SpatialDynamic, func() string { return locales.SpatialDynamic(cx) }},
	}
	var buttons []core.Node
	for _, c := range choices {
		ch := c
		on := st.SpatialMode == ch.val
		buttons = append(buttons, base.Button{
			TestID:    "btn-spatial-" + ch.id,
			LabelFunc: ch.label,
			OnPress:   func(core.PressEvent) { a.setSpatialAction(ch.val) },
			Style: core.Style{
				Padding:        core.Symmetric(5, 12),
				CornerRadius:   999,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
			},
			StyleFunc: func() core.Style {
				p := paletteOf(cx)
				if on {
					return core.Style{Background: p.FillActive}
				}
				return core.Style{}
			},
			Children: []core.Node{
				core.Text{
					ContentFunc: ch.label,
					Style: core.Style{
						FontSize: 12,
						FontWeight: func() core.FontWeight {
							if on {
								return core.FontWeightBold
							}
							return core.FontWeightMedium
						}(),
					},
					StyleFunc: func() core.Style {
						p := paletteOf(cx)
						if on {
							return core.Style{Color: p.OnFill}
						}
						return core.Style{Color: p.Secondary}
					},
				},
			},
		})
	}

	return core.View{
		TestID: "control-direct-spatial",
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Padding:        core.Symmetric(9, m.PadH),
			Width:          core.Pct(100),
		},
		Children: []core.Node{
			a.renderSectionLead(cx, "mode-immersion", func() string { return locales.SpatialTitle(cx) }, ""),
			core.View{
				Style: core.Style{
					Direction:    core.Row,
					AlignItems:   core.AlignCenter,
					Gap:          2,
					Padding:      core.All(3),
					CornerRadius: 999,
					BorderWidth:  1,
				},
				StyleFunc: func() core.Style {
					p := paletteOf(cx)
					return core.Style{Background: p.Subtle, BorderColor: p.Hairline}
				},
				Children: buttons,
			},
		},
	}
}

func (a *boseApp) renderDirectAutoTransRow(cx *core.Scope, m layoutMetrics, st bmap.DeviceState) core.Node {
	return core.View{
		TestID: "control-direct-autotrans",
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Padding:        core.Symmetric(9, m.PadH),
			Width:          core.Pct(100),
		},
		Children: []core.Node{
			a.renderSectionLead(cx, "ctrl-head-detect", func() string { return locales.AutoTransTitle(cx) }, ""),
			a.renderMonoSwitch(cx, "switch-autotrans", st.OnHead.AutoTransparency, func(next bool) {
				a.setOnHeadAction(st.OnHead.AutoPlay, st.OnHead.AutoAnswer, next)
			}),
		},
	}
}

func (a *boseApp) renderDirectSourcesBlock(cx *core.Scope, m layoutMetrics, st bmap.DeviceState) core.Node {
	mpSub := locales.SourcesMultipointOn(cx)
	if st.HasMultipoint && !st.MultipointEnabled {
		mpSub = locales.SourcesSingleOnly(cx)
	}

	var srcPills []core.Node
	for i, src := range st.Sources {
		s := src
		idx := i
		srcPills = append(srcPills, a.renderSinglePeerPill(cx, fmt.Sprintf("btn-source-%d", idx), s.Name, s.Connected, false, func() {
			a.toggleSourceAction(s.MAC, !s.Connected)
		}))
	}

	return core.View{
		TestID: "control-direct-sources",
		Style: core.Style{
			Direction: core.Column,
			Gap:       8,
			Padding:   core.Symmetric(10, m.PadH),
			Width:     core.Pct(100),
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Width: core.Pct(100)},
				Children: []core.Node{
					a.renderSectionLead(cx, "ctrl-multipoint", func() string { return locales.SourcesTitle(cx) }, mpSub),
					base.Button{
						TestID:    "btn-pair-new-source",
						LabelFunc: func() string { return locales.NewPairingBtn(cx) },
						OnPress:   func(core.PressEvent) { a.startPairingAction() },
						Style: core.Style{
							Padding:      core.Symmetric(4, 10),
							CornerRadius: 999,
							BorderWidth:  1,
						},
						StyleFunc: func() core.Style {
							p := paletteOf(cx)
							return core.Style{Background: p.Subtle, BorderColor: p.Hairline}
						},
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string { return locales.NewPairingBtn(cx) },
								Style:       core.Style{FontSize: 11, FontWeight: core.FontWeightMedium},
								StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Secondary} },
							},
						},
					},
				},
			},
			core.Scroll{
				Horizontal:    true,
				HideIndicator: true,
				Style:         core.Style{Width: core.Pct(100)},
				Children: []core.Node{
					core.View{
						Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 7},
						Children: srcPills,
					},
				},
			},
		},
	}
}

func formatSignedStep(v int) string {
	if v > 0 {
		return fmt.Sprintf("+%d", v)
	}
	return fmt.Sprintf("%d", v)
}

func (a *boseApp) renderDirectEQBlock(cx *core.Scope, m layoutMetrics, st bmap.DeviceState) core.Node {
	expanded := a.eqExpanded.Get() || a.alwaysExpandDesktopEQ(cx, m)
	bass, mid, treble := 0, 0, 0
	for _, b := range st.EQBands {
		switch b.ID {
		case bmap.EQBandBass:
			bass = b.Current
		case bmap.EQBandMid:
			mid = b.Current
		case bmap.EQBandTreble:
			treble = b.Current
		}
	}
	summaryStr := fmt.Sprintf("%s / %s / %s", formatSignedStep(bass), formatSignedStep(mid), formatSignedStep(treble))

	var headRight core.Node
	if expanded {
		var rightBtns []core.Node
		rightBtns = append(rightBtns, base.Button{
			TestID:    "btn-eq-reset",
			LabelFunc: func() string { return locales.EqResetBtn(cx) },
			OnPress:   func(core.PressEvent) { a.applyEQPresetAction(0, 0, 0) },
			Style: core.Style{
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Gap:          4,
				Padding:      core.Symmetric(4, 9),
				CornerRadius: 999,
				BorderWidth:  1,
			},
			StyleFunc: func() core.Style {
				p := paletteOf(cx)
				return core.Style{Background: p.Subtle, BorderColor: p.Hairline}
			},
			Children: []core.Node{
				handIconNode("action-reset", 11, func() core.Color { return paletteOf(cx).Secondary }),
				core.Text{
					ContentFunc: func() string { return locales.EqResetBtn(cx) },
					Style:       core.Style{FontSize: 11},
					StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Secondary} },
				},
			},
		})
		if !a.alwaysExpandDesktopEQ(cx, m) {
			rightBtns = append(rightBtns, base.Button{
				TestID:    "btn-eq-collapse",
				LabelFunc: func() string { return locales.EqCollapseBtn(cx) },
				OnPress:   func(core.PressEvent) { a.eqExpanded.Set(false) },
				Style:     core.Style{Padding: core.Symmetric(4, 10), CornerRadius: 999},
				StyleFunc: func() core.Style { return core.Style{Background: paletteOf(cx).FillActive} },
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string { return locales.EqCollapseBtn(cx) },
						Style:       core.Style{FontSize: 11, FontWeight: core.FontWeightBold},
						StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).OnFill} },
					},
				},
			})
		}
		headRight = core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6}, Children: rightBtns}
	} else {
		headRight = base.Button{
			TestID:    "btn-eq-expand",
			LabelFunc: func() string { return locales.EqBandsSummary(cx, summaryStr) },
			OnPress:   func(core.PressEvent) { a.eqExpanded.Set(true) },
			Style:     core.Style{Padding: core.Symmetric(4, 10), CornerRadius: 999, BorderWidth: 1},
			StyleFunc: func() core.Style {
				p := paletteOf(cx)
				return core.Style{Background: p.Subtle, BorderColor: p.Hairline}
			},
			Children: []core.Node{
				core.Text{
					ContentFunc: func() string { return locales.EqBandsSummary(cx, summaryStr) },
					Style:       core.Style{FontSize: 11, FontWeight: core.FontWeightMedium, FontVariant: core.FontTabularNums},
					StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Secondary} },
				},
			},
		}
	}

	presetDefs := []struct {
		id         string
		b, md, trb int
		lbl        func() string
	}{
		{"flat", 0, 0, 0, func() string { return locales.EqPresetFlat(cx) }},
		{"bass_up", 4, 0, 2, func() string { return locales.EqPresetBassUp(cx) }},
		{"treble_up", 0, 1, 4, func() string { return locales.EqPresetTrebleUp(cx) }},
		{"vocal", -2, 4, 2, func() string { return locales.EqPresetVocal(cx) }},
		{"bass_down", -5, 0, 0, func() string { return locales.EqPresetBassDown(cx) }},
	}
	var presetChips []core.Node
	for _, pd := range presetDefs {
		pr := pd
		matched := bass == pr.b && mid == pr.md && treble == pr.trb
		presetChips = append(presetChips, a.renderSmallChoicePill(cx, "btn-eq-preset-"+pr.id, pr.lbl, matched, func() {
			a.applyEQPresetAction(pr.b, pr.md, pr.trb)
		}))
	}

	children := []core.Node{
		core.View{
			Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Width: core.Pct(100)},
			Children: []core.Node{a.renderSectionLead(cx, "ctrl-eq", func() string { return locales.EqTitle(cx) }, ""), headRight},
		},
		core.Scroll{
			Horizontal:    true,
			HideIndicator: true,
			Style:         core.Style{Width: core.Pct(100)},
			Children: []core.Node{
				core.View{Style: core.Style{Direction: core.Row, Gap: 6}, Children: presetChips},
			},
		},
	}

	if expanded {
		var faderRows []core.Node
		for _, band := range st.EQBands {
			bd := band
			bandLabelFn := func() string {
				switch bd.ID {
				case bmap.EQBandBass:
					return locales.EqBandBass(cx)
				case bmap.EQBandLowMid:
					return locales.EqBandLowMid(cx)
				case bmap.EQBandMid:
					return locales.EqBandMid(cx)
				case bmap.EQBandHighMid:
					return locales.EqBandHighMid(cx)
				default:
					return locales.EqBandTreble(cx)
				}
			}
			faderRows = append(faderRows, core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, Width: core.Pct(100)},
				Children: []core.Node{
					core.Text{
						ContentFunc: bandLabelFn,
						Style:       core.Style{FontSize: 12, FontWeight: core.FontWeightMedium, Width: core.Pt(42)},
						StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
					},
					renderMonoSlider(cx, monoSliderConfig{
						TestID:    fmt.Sprintf("slider-eq-%d", bd.ID),
						LabelFunc: bandLabelFn,
						Min:       float64(bd.Min),
						Max:       float64(bd.Max),
						Step:      1,
						MarksKind: monoMarksCenterZero,
						Value: func() float64 {
							for _, eb := range a.device.Get().EQBands {
								if eb.ID == bd.ID {
									return float64(eb.Current)
								}
							}
							return float64(bd.Current)
						},
						OnChange: func(v float64) {
							a.setEQBandAction(bd.ID, int(v))
						},
						Style: core.Style{FlexGrow: 1},
					}),
					core.Text{
						ContentFunc: func() string {
							for _, eb := range a.device.Get().EQBands {
								if eb.ID == bd.ID {
									return formatSignedStep(eb.Current)
								}
							}
							return formatSignedStep(bd.Current)
						},
						Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightBold, FontVariant: core.FontTabularNums, Width: core.Pt(28), TextAlign: core.TextAlignRight},
						StyleFunc: func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
					},
				},
			})
		}
		children = append(children, core.View{
			TestID: "eq-inline-faders",
			Style: core.Style{
				Direction:    core.Column,
				Gap:          8,
				Padding:      core.Symmetric(10, 12),
				CornerRadius: 14,
				BorderWidth:  1,
				Width:        core.Pct(100),
			},
			StyleFunc: func() core.Style {
				p := paletteOf(cx)
				return core.Style{Background: p.Subtle, BorderColor: p.Hairline}
			},
			Children: faderRows,
		})
	}

	return core.View{
		TestID: "control-direct-eq",
		Style: core.Style{
			Direction: core.Column,
			Gap:       8,
			Padding:   core.Symmetric(10, m.PadH),
			Width:     core.Pct(100),
		},
		Children: children,
	}
}

func (a *boseApp) renderDirectVolumeRow(cx *core.Scope, m layoutMetrics, st bmap.DeviceState) core.Node {
	pct := st.Volume.Percent()
	volIcon := "ctrl-volume"
	if pct == 0 {
		volIcon = "ctrl-mute"
	}
	return core.View{
		TestID: "control-direct-volume",
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignCenter,
			Gap:        10,
			Padding:    core.Symmetric(9, m.PadH),
			Width:      core.Pct(100),
		},
		Children: []core.Node{
			base.Button{
				TestID:    "btn-mute-toggle",
				LabelFunc: func() string { return locales.VolumeTitle(cx) },
				OnPress: func(core.PressEvent) {
					if pct > 0 {
						a.lastUnmutedVol = pct
						a.setVolumeAction(0)
					} else {
						restore := a.lastUnmutedVol
						if restore <= 0 {
							restore = 50
						}
						a.setVolumeAction(restore)
					}
				},
				Style:    core.Style{Width: core.Pt(28), Height: core.Pt(28), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
				Children: []core.Node{handIconNode(volIcon, 18, func() core.Color { return paletteOf(cx).Ink })},
			},
			renderMonoSlider(cx, monoSliderConfig{
				TestID:    "slider-volume",
				LabelFunc: func() string { return locales.VolumeTitle(cx) },
				Min:       0,
				Max:       100,
				Step:      1,
				MarksKind: monoMarksNone,
				Value:     func() float64 { return float64(a.device.Get().Volume.Percent()) },
				OnChange: func(v float64) {
					a.setVolumeAction(int(v + 0.5))
				},
				Style: core.Style{FlexGrow: 1},
			}),
			core.Text{
				Content:   fmt.Sprintf("%d%%", pct),
				Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightBold, FontVariant: core.FontTabularNums, Width: core.Pt(34), TextAlign: core.TextAlignRight},
				StyleFunc: func() core.Style { return core.Style{Color: paletteOf(cx).Secondary} },
			},
		},
	}
}

func (a *boseApp) renderSectionLead(cx *core.Scope, iconName string, titleFn func() string, trailingMeta string) core.Node {
	kids := []core.Node{
		handIconNode(iconName, 16, func() core.Color { return paletteOf(cx).Ink }),
		core.Text{
			ContentFunc: titleFn,
			Style:       core.Style{FontSize: 14, FontWeight: core.FontWeightBold},
			StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
		},
	}
	if trailingMeta != "" {
		kids = append(kids, core.Text{
			Content:   trailingMeta,
			Style:     core.Style{FontSize: 12, FontWeight: core.FontWeightSemibold, FontVariant: core.FontTabularNums},
			StyleFunc: func() core.Style { return core.Style{Color: paletteOf(cx).Secondary} },
		})
	}
	return core.View{
		Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 7},
		Children: kids,
	}
}

func (a *boseApp) renderSmallChoicePill(cx *core.Scope, testID string, labelFn func() string, active bool, onPress func()) core.Node {
	return base.Button{
		TestID:    testID,
		LabelFunc: labelFn,
		OnPress:   func(core.PressEvent) { onPress() },
		Style: core.Style{
			Padding:      core.Symmetric(5.5, 11),
			CornerRadius: 999,
			BorderWidth:  1,
			FlexShrink:   core.NoShrink,
		},
		StyleFunc: func() core.Style {
			p := paletteOf(cx)
			if active {
				return core.Style{Background: p.FillActive, BorderColor: p.FillActive}
			}
			return core.Style{Background: p.Subtle, BorderColor: p.Hairline}
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: labelFn,
				MaxLines:    1,
				Style: core.Style{
					FontSize: 12,
					FontWeight: func() core.FontWeight {
						if active {
							return core.FontWeightBold
						}
						return core.FontWeightMedium
					}(),
				},
				StyleFunc: func() core.Style {
					p := paletteOf(cx)
					if active {
						return core.Style{Color: p.OnFill}
					}
					return core.Style{Color: p.Ink}
				},
			},
		},
	}
}

func (a *boseApp) renderMonoSwitch(cx *core.Scope, testID string, on bool, onToggle func(bool)) core.Node {
	return base.Button{
		TestID:  testID,
		Role:    core.RoleSwitch,
		Label:   testID,
		OnPress: func(core.PressEvent) { onToggle(!on) },
		Style: core.Style{
			Width:        core.Pt(46),
			Height:       core.Pt(27),
			Padding:      core.All(3),
			CornerRadius: 999,
			BorderWidth:  1,
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			JustifyContent: func() core.Justify {
				if on {
					return core.JustifyEnd
				}
				return core.JustifyStart
			}(),
		},
		StyleFunc: func() core.Style {
			p := paletteOf(cx)
			if on {
				return core.Style{Background: p.FillActive, BorderColor: p.FillActive}
			}
			return core.Style{Background: p.Wash, BorderColor: p.Hairline}
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{Width: core.Pt(21), Height: core.Pt(21), CornerRadius: 999, BorderWidth: 1.5},
				StyleFunc: func() core.Style {
					p := paletteOf(cx)
					if on {
						return core.Style{Background: p.OnFill, BorderColor: p.OnFill}
					}
					return core.Style{Background: p.Canvas, BorderColor: p.BorderInk}
				},
			},
		},
	}
}

func clampUTF8Bytes(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	for i, r := range s {
		sz := utf8.RuneLen(r)
		if sz < 0 || i+sz > maxBytes {
			return s[:i]
		}
	}
	return s
}

// renderModeEditorSheet draws Screen 06 ("半屏 · 新建与编辑场景模式") when user taps '+' or custom mode edit.
func (a *boseApp) renderModeEditorSheet(cx *core.Scope, m layoutMetrics) core.Node {
	return ui.Sheet{
		TestID:       "sheet-mode-editor",
		Open:         a.modeSheetOpen.Get,
		CloseOnSwipe: true,
		OnClose:      func() { a.modeSheetOpen.Set(false) },
		LabelFunc:    func() string { return locales.SheetModeNewTitle(cx) },
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				draft := a.modeDraft.Get()
				isNew := a.modeDraftIsNew.Get()

				sceneNames := []struct {
					prompt uint8
					lbl    func() string
				}{
					{13, func() string { return locales.ModeFocus(cx) }},
					{7, func() string { return locales.ModeCommute(cx) }},
					{15, func() string { return locales.ModeFlight(cx) }},
					{11, func() string { return locales.ModeWork(cx) }},
					{20, func() string { return locales.ModeRun(cx) }},
					{8, func() string { return locales.ModeOutdoor(cx) }},
				}
				var nameChips []core.Node
				for _, sn := range sceneNames {
					sc := sn
					txt := sc.lbl()
					sel := draft.Name == txt || draft.PromptID == sc.prompt
					nameChips = append(nameChips, a.renderSmallChoicePill(cx, fmt.Sprintf("scene-chip-%d", sc.prompt), sc.lbl, sel, func() {
						d := a.modeDraft.GetUntracked()
						d.PromptID = sc.prompt
						d.Name = sc.lbl()
						a.modeDraft.Set(d)
					}))
				}

				wb := draft.WindBlock != nil && *draft.WindBlock
				sp := uint8(0)
				if draft.SpatialMode != nil {
					sp = *draft.SpatialMode
				}

				var footerBtns []core.Node
				if !isNew {
					footerBtns = append(footerBtns, base.Button{
						TestID:    "btn-scene-delete",
						LabelFunc: func() string { return locales.SheetModeDeleteBtn(cx) },
						OnPress: func(core.PressEvent) {
							a.deleteCustomModeAction(draft.Index)
							a.modeSheetOpen.Set(false)
						},
						Style: core.Style{
							MinHeight:      core.Pt(max(44, m.MinHit)),
							Padding:        core.Symmetric(10, 18),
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
								ContentFunc: func() string { return locales.SheetModeDeleteBtn(cx) },
								Style:       core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
								StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Secondary} },
							},
						},
					})
				}
				footerBtns = append(footerBtns, base.Button{
					TestID:    "btn-scene-save",
					LabelFunc: func() string { return locales.SheetModeSaveBtn(cx) },
					OnPress: func(core.PressEvent) {
						a.saveCustomModeAction(a.modeDraft.GetUntracked())
						a.modeSheetOpen.Set(false)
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
							ContentFunc: func() string { return locales.SheetModeSaveBtn(cx) },
							Style:       core.Style{FontSize: 13.5, FontWeight: core.FontWeightBold},
							StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).OnFill} },
						},
					},
				})

				return core.View{
					Style: core.Style{Direction: core.Column, Gap: 14, Padding: core.Symmetric(12, 18)},
					Children: []core.Node{
						core.View{
							Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween},
							Children: []core.Node{
								core.Text{
									ContentFunc: func() string {
										if isNew {
											return locales.SheetModeNewTitle(cx)
										}
										return locales.SheetModeEditTitle(cx, draft.Name)
									},
									Style:     core.Style{FontSize: 17, FontWeight: core.FontWeightBold},
									StyleFunc: func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
								},
								core.Text{
									ContentFunc: func() string { return locales.SheetModeSlotTag(cx, strconv.Itoa(int(draft.Index))) },
									Style:       core.Style{FontSize: 11.5},
									StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Secondary} },
								},
							},
						},
						core.View{
							Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, Width: core.Pct(100)},
							Children: []core.Node{
								handIconNode("action-edit", 14, func() core.Color { return paletteOf(cx).Secondary }),
								ui.Input{
									TestID:      "input-scene-name",
									Placeholder: locales.ModeFocus(cx),
									Value:       func() string { return a.modeDraft.Get().Name },
									OnChange: func(val string) {
										d := a.modeDraft.GetUntracked()
										d.Name = clampUTF8Bytes(val, 32)
										a.modeDraft.Set(d)
									},
									Style: core.Style{FlexGrow: 1},
								},
								core.Text{
									ContentFunc: func() string {
										return fmt.Sprintf("%d/32B", len(a.modeDraft.Get().Name))
									},
									Style:     core.Style{FontSize: 11, FontVariant: core.FontTabularNums},
									StyleFunc: func() core.Style { return core.Style{Color: paletteOf(cx).Secondary} },
								},
							},
						},
						core.View{
							Style:    core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 6},
							Children: nameChips,
						},
						core.View{
							Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween},
							Children: []core.Node{
								a.renderSectionLead(cx, "ctrl-anc", func() string { return locales.AncTitle(cx) }, fmt.Sprintf("%d / 10", draft.CncLevel)),
								a.renderSmallChoicePill(cx, "btn-draft-wind", func() string { return locales.WindBlock(cx) }, wb, func() {
									d := a.modeDraft.GetUntracked()
									next := !wb
									d.WindBlock = &next
									a.modeDraft.Set(d)
								}),
							},
						},
						renderMonoSlider(cx, monoSliderConfig{
							TestID:    "slider-draft-anc",
							LabelFunc: func() string { return locales.AncTitle(cx) },
							Min:       0,
							Max:       10,
							Step:      1,
							MarksKind: monoMarksANC11,
							Value:     func() float64 { return float64(a.modeDraft.Get().CncLevel) },
							OnChange: func(v float64) {
								d := a.modeDraft.GetUntracked()
								d.CncLevel = int(v + 0.5)
								a.modeDraft.Set(d)
							},
							Style: core.Style{Width: core.Pct(100)},
						}),
						core.View{
							Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween},
							Children: []core.Node{
								core.Text{
									ContentFunc: func() string { return locales.SpatialTitle(cx) },
									Style:       core.Style{FontSize: 13.5, FontWeight: core.FontWeightBold},
									StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
								},
								core.View{
									Style: core.Style{Direction: core.Row, Gap: 5},
									Children: []core.Node{
										a.renderSmallChoicePill(cx, "draft-sp-0", func() string { return locales.SpatialOff(cx) }, sp == 0, func() {
											d := a.modeDraft.GetUntracked(); v := uint8(0); d.SpatialMode = &v; a.modeDraft.Set(d)
										}),
										a.renderSmallChoicePill(cx, "draft-sp-1", func() string { return locales.SpatialStatic(cx) }, sp == 1, func() {
											d := a.modeDraft.GetUntracked(); v := uint8(1); d.SpatialMode = &v; a.modeDraft.Set(d)
										}),
										a.renderSmallChoicePill(cx, "draft-sp-2", func() string { return locales.SpatialDynamic(cx) }, sp == 2, func() {
											d := a.modeDraft.GetUntracked(); v := uint8(2); d.SpatialMode = &v; a.modeDraft.Set(d)
										}),
									},
								},
							},
						},
						core.View{
							Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween},
							Children: []core.Node{
								core.Text{
									ContentFunc: func() string { return locales.SheetModeLoopLabel(cx) },
									Style:       core.Style{FontSize: 13.5, FontWeight: core.FontWeightMedium},
									StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
								},
								a.renderMonoSwitch(cx, "switch-draft-loop", draft.Favorite, func(next bool) {
									d := a.modeDraft.GetUntracked()
									d.Favorite = next
									a.modeDraft.Set(d)
								}),
							},
						},
						core.View{
							Style:    core.Style{Direction: core.Row, Gap: 10, Padding: core.Edges{Top: 4, Bottom: 6}},
							Children: footerBtns,
						},
					},
				}
			}),
		},
	}
}
