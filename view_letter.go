package main

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"

	"cain.com/bosecontrol/internal/bmap"
	"cain.com/bosecontrol/locales"
)

// renderLetterScreen draws the plain white-paper intro note: three short conversational paragraphs,
// zero step cards, zero subtitles, zero stamp, with a top-left back button and swipe-back support.
func (a *boseApp) renderLetterScreen(cx *core.Scope, m layoutMetrics, showBack bool) core.Node {
	btnSz := core.Points(38)
	if m.Touch {
		btnSz = m.MinHit - 2
	}

	var leftBack core.Node
	if showBack {
		leftBack = base.Button{
			TestID:    "btn-letter-back",
			LabelFunc: func() string { return locales.BackBtn(cx) },
			OnPress:   func(core.PressEvent) { a.dismissLetter() },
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
		}
	} else {
		leftBack = core.View{Style: core.Style{Width: core.Pt(1)}}
	}

	topBar := core.View{
		Style: core.Style{Width: core.Pct(100), AlignItems: core.AlignCenter},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
					Padding:        core.Symmetric(8, m.PadH),
					Width:          core.Pct(100),
					MaxWidth:       core.Pt(singleColumnMaxWidth),
				},
				Children: []core.Node{
					leftBack,
					base.Button{
						TestID:    "btn-letter-lang",
						LabelFunc: func() string { return resolvedLanguageDisplayLabel(cx) },
						OnPress: func(core.PressEvent) {
							a.letterLangOpen.Set(!a.letterLangOpen.GetUntracked())
						},
						Style: core.Style{
							Direction:    core.Row,
							AlignItems:   core.AlignCenter,
							Gap:          5,
							Padding:      core.Symmetric(6, 11),
							CornerRadius: 999,
							BorderWidth:  1,
						},
						StyleFunc: func() core.Style {
							p := paletteOf(cx)
							return core.Style{Background: p.Subtle, BorderColor: p.Hairline}
						},
						Children: []core.Node{
							handIconNode("nav-language", 14, func() core.Color { return paletteOf(cx).Ink }),
							core.Text{
								ContentFunc: func() string { return resolvedLanguageDisplayLabel(cx) },
								Style:       core.Style{FontSize: 12, FontWeight: core.FontWeightMedium},
								StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
							},
						},
					},
				},
			},
			core.Dynamic(func(cx *core.Scope) core.Node {
				if !a.letterLangOpen.Get() {
					return nil
				}
				curLoc := a.appLocale.Get()
				chips := make([]core.Node, 0, len(supportedAppLanguages)+1)
				chips = append(chips, a.renderSmallChoicePill(cx, "letter-lang-system", func() string { return locales.PrefLangSystem(cx) }, curLoc == "", func() {
					a.setAppLocale("")
				}))
				for _, item := range supportedAppLanguages {
					opt := item
					chips = append(chips, a.renderSmallChoicePill(cx, "letter-lang-"+opt.Code, func() string { return opt.Label }, curLoc == opt.Code, func() {
						a.setAppLocale(opt.Code)
					}))
				}
				return core.View{
					TestID: "letter-lang-picker",
					Style: core.Style{
						Direction: core.Row,
						Wrap:      core.Wrap,
						Gap:       6,
						Padding:   core.Edges{Top: 2, Right: m.PadH, Bottom: 8, Left: m.PadH},
						Width:     core.Pct(100),
						MaxWidth:  core.Pt(singleColumnMaxWidth),
					},
					Children: chips,
				}
			}),
		},
	}

	para := func(fn func() string) core.Node {
		return core.Text{
			ContentFunc: fn,
			Style:       core.Style{FontSize: 15, LineHeight: 24},
			StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
		}
	}

	return core.View{
		TestID: "screen-letter",
		Style:  core.Style{Direction: core.Column, AlignItems: core.AlignCenter, Width: core.Pct(100), Height: core.Pct(100)},
		StyleFunc: func() core.Style {
			return core.Style{Background: paletteOf(cx).Canvas}
		},
		Children: []core.Node{
			topBar,
			core.Scroll{
				HideIndicator: true,
				Style:         core.Style{FlexGrow: 1, Width: core.Pct(100)},
				Children: []core.Node{
					core.View{
						Style: core.Style{Width: core.Pct(100), AlignItems: core.AlignCenter},
						Children: []core.Node{
							core.View{
								Style: core.Style{
									Direction: core.Column,
									Padding:   core.Edges{Top: 14, Right: 24, Bottom: 20, Left: 24},
									Gap:       16,
									Width:     core.Pct(100),
									MaxWidth:  core.Pt(480),
								},
								Children: []core.Node{
									core.Text{
										TestID:      "letter-title",
										ContentFunc: func() string { return locales.LetterTitle(cx) },
										Style: core.Style{
											FontFamily: a.sketchFont,
											FontSize:   23,
											FontWeight: core.FontWeightBold,
										},
										StyleFunc: func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
									},
									para(func() string { return locales.LetterBody1(cx) }),
									para(func() string { return locales.LetterBody2(cx) }),
									para(func() string { return locales.LetterBody3(cx) }),
								},
							},
						},
					},
				},
			},
			core.View{
				Style: core.Style{Padding: core.Edges{Top: 8, Right: 24, Bottom: 20, Left: 24}, MaxWidth: core.Pt(480), Width: core.Pct(100)},
				Children: []core.Node{
					base.Button{
						TestID:    "btn-letter-start",
						LabelFunc: func() string { return locales.LetterStartBtn(cx) },
						OnPress: func(core.PressEvent) {
							a.dismissLetter()
						},
						Style: core.Style{
							Width:          core.Pct(100),
							MinHeight:      core.Pt(max(46, m.MinHit)),
							CornerRadius:   999,
							AlignItems:     core.AlignCenter,
							JustifyContent: core.JustifyCenter,
						},
						StyleFunc: func() core.Style {
							return core.Style{Background: paletteOf(cx).FillActive}
						},
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string { return locales.LetterStartBtn(cx) },
								Style:       core.Style{FontSize: 14, FontWeight: core.FontWeightBold},
								StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).OnFill} },
							},
						},
					},
				},
			},
		},
	}
}

// renderWaitingEmptyBody draws the unconnected or connecting state underneath PeerTopBar:
// live scanning / connecting feedback when discovering a headset, or a single self-explanatory resting prompt.
func (a *boseApp) renderWaitingEmptyBody(cx *core.Scope, m layoutMetrics) core.Node {
	return core.Dynamic(func(cx *core.Scope) core.Node {
		connectingID := a.btConnectingID.Get()
		connectingName := a.btConnectingName.Get()
		scanning := a.btScanning.Get()
		isConnecting := connectingID != ""
		if isConnecting && connectingName == "" {
			connectingName = locales.AppName(cx)
		}

		var illustration core.Node
		if isConnecting {
			sil, _ := bmap.InferSilhouetteByName(connectingName)
			illustration = core.SVGView{
				SVGFunc: func() *core.SVG {
					return deviceIllustrationSVG(sil, paletteOf(cx).Dark)
				},
				Style: core.Style{Width: core.Pt(188), Height: core.Pt(120)},
			}
		} else {
			illustration = core.SVGView{
				SVGFunc: func() *core.SVG {
					return letterIllustrationSVG("letter-empty-resting", paletteOf(cx).Dark)
				},
				Style: core.Style{Width: core.Pt(204), Height: core.Pt(124)},
			}
		}

		titleFn := func() string {
			if isConnecting {
				return locales.ConnectingHeadphones(cx, connectingName)
			}
			if scanning {
				return locales.SearchingHeadphones(cx)
			}
			return locales.EmptyTitle(cx)
		}

		var actions []core.Node
		if !isConnecting {
			actions = append(actions, base.Button{
				TestID:    "btn-open-system-bt",
				LabelFunc: func() string { return locales.OpenBluetoothBtn(cx) },
				OnPress: func(core.PressEvent) {
					if a.bt != nil {
						a.bt.OpenSystemBluetoothSettings()
					}
				},
				Style: core.Style{
					MinHeight:      core.Pt(max(44, m.MinHit)),
					Padding:        core.Symmetric(10, 20),
					CornerRadius:   999,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
				},
				StyleFunc: func() core.Style { return core.Style{Background: paletteOf(cx).FillActive} },
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string { return locales.OpenBluetoothBtn(cx) },
						Style:       core.Style{FontSize: 13.5, FontWeight: core.FontWeightBold},
						StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).OnFill} },
					},
				},
			})
		}
		actions = append(actions, base.Button{
			TestID:    "btn-scan-now",
			LabelFunc: func() string { return locales.ScanNowBtn(cx) },
			OnPress: func(core.PressEvent) {
				a.rescanAction()
			},
			Style: core.Style{
				MinHeight:      core.Pt(max(44, m.MinHit)),
				Padding:        core.Symmetric(10, 16),
				CornerRadius:   999,
				BorderWidth:    1,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
			},
			StyleFunc: func() core.Style {
				p := paletteOf(cx)
				if scanning {
					return core.Style{Background: p.Subtle, BorderColor: p.BorderInk}
				}
				return core.Style{Background: p.Subtle, BorderColor: p.Hairline}
			},
			Children: []core.Node{
				core.Text{
					ContentFunc: func() string { return locales.ScanNowBtn(cx) },
					Style:       core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
					StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
				},
			},
		})

		return core.View{
			TestID: "screen-waiting",
			Style: core.Style{
				Direction:      core.Column,
				FlexGrow:       1,
				Width:          core.Pct(100),
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				Padding:        core.Symmetric(24, 28),
				Gap:            18,
			},
			Children: []core.Node{
				illustration,
				core.Text{
					TestID:      "waiting-status-title",
					ContentFunc: titleFn,
					Style: core.Style{
						FontFamily: a.sketchFont,
						FontSize:   16,
						FontWeight: core.FontWeightBold,
						TextAlign:  core.TextAlignCenter,
						MaxWidth:   core.Pt(300),
					},
					StyleFunc: func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
				},
				core.View{
					Style:    core.Style{Direction: core.Row, Gap: 10, AlignItems: core.AlignCenter},
					Children: actions,
				},
			},
		}
	})
}
