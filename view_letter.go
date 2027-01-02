package main

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"

	"cain.com/bosecontrol/locales"
)

// renderLetterScreen draws Screen 01 ("给用户的一封信"): white paper monochrome hand-drawn stationery,
// 3 step illustrations + free-forever card + Xuan-black physical stamp + bottom ink CTA.
func (a *boseApp) renderLetterScreen(cx *core.Scope, m layoutMetrics) core.Node {
	return core.View{
		TestID: "screen-letter",
		Style:  core.Style{Direction: core.Column, Width: core.Pct(100), Height: core.Pct(100)},
		StyleFunc: func() core.Style {
			return core.Style{Background: paletteOf(cx).Canvas}
		},
		Children: []core.Node{
			core.Scroll{
				HideIndicator: true,
				Style:         core.Style{FlexGrow: 1, Width: core.Pct(100)},
				Children: []core.Node{
					core.View{
						Style: core.Style{
							Direction: core.Column,
							Padding:   core.Edges{Top: 20, Right: 22, Bottom: 16, Left: 22},
							Gap:       13,
							MaxWidth:  core.Pt(520),
						},
						Children: []core.Node{
							core.Text{
								TestID:      "letter-title",
								ContentFunc: func() string { return locales.LetterTitle(cx) },
								Style: core.Style{
									FontFamily: a.sketchFont,
									FontSize:   26,
									FontWeight: core.FontWeightBold,
								},
								StyleFunc: func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
							},
							core.Text{
								ContentFunc: func() string { return locales.LetterIntro(cx) },
								Style:       core.Style{FontSize: 13, LineHeight: 20},
								StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Secondary} },
							},
							a.renderLetterIllustrationCard(cx, "letter-step1-bluetooth",
								func() string { return locales.LetterStep1Title(cx) },
								func() string { return locales.LetterStep1Desc(cx) }),
							a.renderLetterIllustrationCard(cx, "letter-step2-direct-tune",
								func() string { return locales.LetterStep2Title(cx) },
								func() string { return locales.LetterStep2Desc(cx) }),
							a.renderLetterIllustrationCard(cx, "letter-step3-pure-local",
								func() string { return locales.LetterStep3Title(cx) },
								func() string { return locales.LetterStep3Desc(cx) }),
							a.renderLetterFreeCard(cx),
							core.View{
								Style: core.Style{
									Direction:      core.Row,
									AlignItems:     core.AlignCenter,
									JustifyContent: core.JustifySpaceBetween,
									Padding:        core.Edges{Top: 6, Bottom: 2},
								},
								Children: []core.Node{
									core.Text{
										ContentFunc: func() string { return locales.LetterSign(cx) },
										Style:       core.Style{FontSize: 12.5, FontWeight: core.FontWeightMedium},
										StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Secondary} },
									},
									core.Dynamic(func(cx *core.Scope) core.Node {
										p := paletteOf(cx)
										stampBytes := localizedStampPNG(cx, p.Dark)
										return core.Image{
											TestID: "letter-stamp",
											Source: core.ImageSource{Data: stampBytes},
											Style: core.Style{
												Width:     core.Pt(98),
												Height:    core.Pt(98),
												Transform: core.Transform{Rotate: -4},
											},
										}
									}),
								},
							},
						},
					},
				},
			},
			core.View{
				Style: core.Style{Padding: core.Edges{Top: 8, Right: 22, Bottom: 18, Left: 22}},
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

func (a *boseApp) renderLetterIllustrationCard(cx *core.Scope, artName string, titleFn, descFn func() string) core.Node {
	return core.View{
		Style: core.Style{
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Gap:          12,
			Padding:      core.Symmetric(12, 12),
			CornerRadius: 14,
			BorderCurve:  core.BorderCurveContinuous,
			BorderWidth:  1,
		},
		StyleFunc: func() core.Style {
			p := paletteOf(cx)
			return core.Style{Background: p.Subtle, BorderColor: p.Hairline}
		},
		Children: []core.Node{
			core.SVGView{
				SVGFunc: func() *core.SVG {
					return letterIllustrationSVG(artName, paletteOf(cx).Dark)
				},
				Style: core.Style{Width: core.Pt(88), Height: core.Pt(56), FlexShrink: core.NoShrink},
			},
			core.View{
				Style: core.Style{Direction: core.Column, Gap: 3, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
				Children: []core.Node{
					core.Text{
						ContentFunc: titleFn,
						Style:       core.Style{FontSize: 13.5, FontWeight: core.FontWeightBold},
						StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
					},
					core.Text{
						ContentFunc: descFn,
						Style:       core.Style{FontSize: 11.5, LineHeight: 16.5},
						StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Secondary} },
					},
				},
			},
		},
	}
}

func (a *boseApp) renderLetterFreeCard(cx *core.Scope) core.Node {
	return core.View{
		Style: core.Style{
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Gap:          12,
			Padding:      core.Symmetric(12, 12),
			CornerRadius: 14,
			BorderCurve:  core.BorderCurveContinuous,
			BorderWidth:  1,
		},
		StyleFunc: func() core.Style {
			p := paletteOf(cx)
			return core.Style{Background: p.Subtle, BorderColor: p.Hairline}
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Width:          core.Pt(88),
					Height:         core.Pt(52),
					CornerRadius:   10,
					BorderWidth:    1,
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					Gap:            5,
					FlexShrink:     core.NoShrink,
				},
				StyleFunc: func() core.Style {
					p := paletteOf(cx)
					return core.Style{Background: p.Canvas, BorderColor: p.Hairline}
				},
				Children: []core.Node{
					handIconNode("status-offline-shield", 22, func() core.Color { return paletteOf(cx).Ink }),
					core.Text{
						Content:   "FREE",
						Style:     core.Style{FontFamily: a.sketchFont, FontSize: 13, FontWeight: core.FontWeightBold},
						StyleFunc: func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
					},
				},
			},
			core.View{
				Style: core.Style{Direction: core.Column, Gap: 3, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
				Children: []core.Node{
					core.Text{
						ContentFunc: func() string { return locales.LetterFreeTitle(cx) },
						Style:       core.Style{FontSize: 13.5, FontWeight: core.FontWeightBold},
						StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
					},
					core.Text{
						ContentFunc: func() string { return locales.LetterFreeDesc(cx) },
						Style:       core.Style{FontSize: 11.5, LineHeight: 16.5},
						StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Secondary} },
					},
				},
			},
		},
	}
}

// renderWaitingEmptyBody draws Screen 02 ("等待连接与重连宽限") underneath the consistent PeerTopBar.
func (a *boseApp) renderWaitingEmptyBody(cx *core.Scope, m layoutMetrics) core.Node {
	return core.View{
		TestID: "screen-waiting",
		Style: core.Style{
			Direction:      core.Column,
			FlexGrow:       1,
			Width:          core.Pct(100),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Padding:        core.Symmetric(24, 28),
			Gap:            16,
		},
		Children: []core.Node{
			core.SVGView{
				SVGFunc: func() *core.SVG {
					return letterIllustrationSVG("letter-empty-resting", paletteOf(cx).Dark)
				},
				Style: core.Style{Width: core.Pt(236), Height: core.Pt(144)},
			},
			core.Text{
				ContentFunc: func() string { return locales.EmptyTitle(cx) },
				Style: core.Style{
					FontFamily: a.sketchFont,
					FontSize:   25,
					FontWeight: core.FontWeightBold,
					TextAlign:  core.TextAlignCenter,
				},
				StyleFunc: func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
			},
			core.Text{
				ContentFunc: func() string { return locales.EmptyBody(cx) },
				Style: core.Style{
					FontSize:   13,
					LineHeight: 20,
					TextAlign:  core.TextAlignCenter,
					MaxWidth:   core.Pt(310),
				},
				StyleFunc: func() core.Style { return core.Style{Color: paletteOf(cx).Secondary} },
			},
			core.View{
				Style: core.Style{Direction: core.Row, Gap: 10, AlignItems: core.AlignCenter},
				Children: []core.Node{
					base.Button{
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
					},
					base.Button{
						TestID:    "btn-scan-now",
						LabelFunc: func() string { return locales.ScanNowBtn(cx) },
						OnPress: func(core.PressEvent) {
							if a.bt != nil {
								a.bt.RefreshPeers()
							}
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
							return core.Style{Background: p.Subtle, BorderColor: p.Hairline}
						},
						Children: []core.Node{
							core.Text{
								ContentFunc: func() string { return locales.ScanNowBtn(cx) },
								Style:       core.Style{FontSize: 13, FontWeight: core.FontWeightMedium},
								StyleFunc:   func() core.Style { return core.Style{Color: paletteOf(cx).Ink} },
							},
						},
					},
				},
			},
		},
	}
}
