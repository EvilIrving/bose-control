package main

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/mobile"
	"github.com/nsgo-dev/nsgo/ui"
)

// Pure Black & White Monochrome Tokens matching design.md & Figma VariableCollectionId:155:211 1:1.
type monoPalette struct {
	Dark       bool
	Canvas     core.Color
	Subtle     core.Color
	Wash       core.Color
	FillActive core.Color
	Ink        core.Color
	Secondary  core.Color
	OnFill     core.Color
	BorderInk  core.Color
	Hairline   core.Color
}

const (
	unifiedAppFontFamily    = "Quiet Sketch"
	dualWorkbenchBreakpoint = core.Points(700)
	singleColumnMaxWidth    = core.Points(560)
	dualRightPaneMaxWidth   = core.Points(760)
)

func paletteOf(cx *core.Scope) monoPalette {
	if cx.Dark() {
		return monoPalette{
			Dark:       true,
			Canvas:     core.RGB(0x0D0D0D),
			Subtle:     core.RGB(0x171717),
			Wash:       core.RGB(0x222222),
			FillActive: core.RGB(0xF5F5F5),
			Ink:        core.RGB(0xF5F5F5),
			Secondary:  core.RGB(0x8E8E8E),
			OnFill:     core.RGB(0x0D0D0D),
			BorderInk:  core.RGB(0xF5F5F5),
			Hairline:   core.RGB(0x262626),
		}
	}
	return monoPalette{
		Dark:       false,
		Canvas:     core.RGB(0xFFFFFF),
		Subtle:     core.RGB(0xF6F6F6),
		Wash:       core.RGB(0xEFEFEF),
		FillActive: core.RGB(0x111111),
		Ink:        core.RGB(0x111111),
		Secondary:  core.RGB(0x767676),
		OnFill:     core.RGB(0xFFFFFF),
		BorderInk:  core.RGB(0x111111),
		Hairline:   core.RGB(0xE6E6E6),
	}
}

type layoutMetrics struct {
	Touch       bool
	CompactPane bool
	MinHit      core.Points // 44pt iOS, 48dp Android, 30pt Desktop
	PadH        core.Points
	TitleSize   core.Points
	SectionSize core.Points
	BodySize    core.Points
	SubSize     core.Points
}

func isDesktopEnv(cx *core.Scope) bool {
	return desktop.IsAvailable(cx) && ui.AdaptOf(cx).Touch != ui.TouchOn
}

func isMobileEnv(cx *core.Scope) bool {
	return mobile.IsAvailable(cx) || !isDesktopEnv(cx)
}

// isWideDualWorkbench unifies wide viewports (>= 700pt) across macOS windows (840x624),
// iPhone Duo unfolded inner screen (951x669), iPad full-screen / wide Split View, and Android foldables.
func isWideDualWorkbench(cx *core.Scope, compactPopover bool) bool {
	return !compactPopover && cx.Env().Window().Width >= dualWorkbenchBreakpoint
}

func metricsOf(cx *core.Scope, compactPopover bool) layoutMetrics {
	if isMobileEnv(cx) {
		hit := core.Points(44)
		if cx.Env().OS() == core.OSAndroid {
			hit = 48
		}
		return layoutMetrics{
			Touch:       true,
			CompactPane: false,
			MinHit:      hit,
			PadH:        16,
			TitleSize:   18,
			SectionSize: 14,
			BodySize:    13.5,
			SubSize:     11.5,
		}
	}
	pad := core.Points(18)
	if compactPopover {
		pad = 14
	}
	return layoutMetrics{
		Touch:       false,
		CompactPane: compactPopover,
		MinHit:      32,
		PadH:        pad,
		TitleSize:   16,
		SectionSize: 13.5,
		BodySize:    13,
		SubSize:     11.5,
	}
}

func handIconNode(name string, size core.Points, colorFn func() core.Color) core.Node {
	svg := handIcon(name)
	return core.Icon{
		SVG:   svg,
		Style: core.Style{Width: core.Pt(size), Height: core.Pt(size), FlexShrink: core.NoShrink},
		StyleFunc: func() core.Style {
			return core.Style{Color: colorFn()}
		},
	}
}

func hairlineDivider(cx *core.Scope, insetH core.Points) core.Node {
	return core.View{
		Style: core.Style{Padding: core.Symmetric(0, insetH)},
		Children: []core.Node{
			core.View{
				Style: core.Style{Height: core.Pt(1), Width: core.Pct(100)},
				StyleFunc: func() core.Style {
					return core.Style{Background: paletteOf(cx).Hairline}
				},
			},
		},
	}
}

// monoCoreTheme overrides NSGo's default blue accent and system fonts with ONE unified custom hand-drawn
// font family ("Quiet Sketch" Regular 400 + Bold 700) and pure Obsidian/Chalk monochrome across all views.
func monoCoreTheme(fontFamily ...string) *core.Theme {
	fam := unifiedAppFontFamily
	if len(fontFamily) > 0 && fontFamily[0] != "" {
		fam = fontFamily[0]
	}
	t := core.DefaultTheme().Clone()
	t.Dynamic = false
	t.Radius = 10
	t.Sans = fam
	t.Mono = fam
	if t.Tokens == nil {
		t.Tokens = make(map[string]string, 2)
	} else {
		toks := make(map[string]string, len(t.Tokens)+2)
		for k, v := range t.Tokens {
			toks[k] = v
		}
		t.Tokens = toks
	}
	t.Tokens["font-sans"] = fam
	t.Tokens["font-mono"] = fam

	t.Light.Background = core.RGB(0xFFFFFF)
	t.Light.Surface = core.RGB(0xF6F6F6)
	t.Light.SurfaceHover = core.RGB(0xEFEFEF)
	t.Light.SurfacePressed = core.RGB(0xE6E6E6)
	t.Light.Border = core.RGB(0xE6E6E6)
	t.Light.Text = core.RGB(0x111111)
	t.Light.TextMuted = core.RGB(0x767676)
	t.Light.Accent = core.RGB(0x111111)
	t.Light.AccentHover = core.RGB(0x222222)
	t.Light.AccentPressed = core.RGB(0x000000)
	t.Light.AccentText = core.RGB(0xFFFFFF)
	t.Light.Focus = core.RGB(0x111111)
	t.Light.Selection = core.RGBA(0x111111, 0.14)

	t.Dark.Background = core.RGB(0x0D0D0D)
	t.Dark.Surface = core.RGB(0x171717)
	t.Dark.SurfaceHover = core.RGB(0x222222)
	t.Dark.SurfacePressed = core.RGB(0x2A2A2A)
	t.Dark.Border = core.RGB(0x262626)
	t.Dark.Text = core.RGB(0xF5F5F5)
	t.Dark.TextMuted = core.RGB(0x8E8E8E)
	t.Dark.Accent = core.RGB(0xF5F5F5)
	t.Dark.AccentHover = core.RGB(0xE0E0E0)
	t.Dark.AccentPressed = core.RGB(0xFFFFFF)
	t.Dark.AccentText = core.RGB(0x0D0D0D)
	t.Dark.Focus = core.RGB(0xF5F5F5)
	t.Dark.Selection = core.RGBA(0xF5F5F5, 0.18)
	return t
}

type monoMarksKind uint8

const (
	monoMarksNone monoMarksKind = iota
	monoMarksANC11
	monoMarksCenterZero
)

type monoSliderConfig struct {
	TestID    string
	LabelFunc func() string
	Min       float64
	Max       float64
	Step      float64
	MarksKind monoMarksKind
	Value     func() float64
	OnChange  func(float64)
	Style     core.Style
}

// renderMonoSlider builds our bespoke pure B&W ink scrubber directly on base.Slider:
// 4pt rounded obsidian/chalk active track + 18x18pt outlined white-centered ink ring knob + sub-pixel ruler marks.
func renderMonoSlider(cx *core.Scope, cfg monoSliderConfig) core.Node {
	const (
		trackH = core.Points(4)
		knobSz = core.Points(18)
	)
	boxH := knobSz + 6
	if cfg.MarksKind == monoMarksANC11 {
		boxH = knobSz + 16
	}

	var marks []core.Node
	switch cfg.MarksKind {
	case monoMarksANC11:
		marks = append(marks, core.Dynamic(func(cx *core.Scope) core.Node {
			cur := cfg.Value()
			p := paletteOf(cx)
			nodes := make([]core.Node, 0, 11)
			for i := 0; i <= 10; i++ {
				pct := float32(i * 10)
				tall := i%5 == 0
				h := core.Points(4.5)
				if tall {
					h = 7.5
				}
				col := p.Hairline
				if float64(i) <= cur+0.01 {
					col = p.Ink
				}
				nodes = append(nodes, core.View{
					PointerEvents: core.PointerEventsNone,
					Style: core.Style{
						Position:     core.Absolute,
						Top:          core.Pt(11),
						Left:         core.Pct(pct),
						Margin:       core.Edges{Left: -0.75},
						Width:        core.Pt(1.5),
						Height:       core.Pt(h),
						CornerRadius: 1,
						Background:   col,
					},
				})
			}
			return core.Group(nodes)
		}))
	case monoMarksCenterZero:
		marks = append(marks, core.View{
			PointerEvents: core.PointerEventsNone,
			Style: core.Style{
				Position:     core.Absolute,
				Top:          core.Pt(-3),
				Left:         core.Pct(50),
				Margin:       core.Edges{Left: -0.75},
				Width:        core.Pt(1.5),
				Height:       core.Pt(10),
				CornerRadius: 1,
			},
			StyleFunc: func() core.Style {
				return core.Style{Background: paletteOf(cx).Secondary}
			},
		})
	}

	thumbID := ""
	if cfg.TestID != "" {
		thumbID = cfg.TestID + "-thumb"
	}

	return base.Slider{
		TestID:      cfg.TestID,
		ThumbTestID: thumbID,
		LabelFunc:   cfg.LabelFunc,
		Min:         func() float64 { return cfg.Min },
		Max:         func() float64 { return cfg.Max },
		Step:        func() float64 { return cfg.Step },
		Value:       func() base.SliderValue { return base.SingleValue(cfg.Value()) },
		OnChange: func(v base.SliderValue) {
			if cfg.OnChange != nil {
				cfg.OnChange(v.End)
			}
		},
		Marks: marks,
		Style: core.Style{MinWidth: core.Pt(80), Height: core.Pt(boxH)}.Merge(cfg.Style),
		TrackStyle: core.Style{
			Height: core.Pct(100),
		},
		IndicatorStyle: core.Style{
			Height:       core.Pt(trackH),
			CornerRadius: 999,
			Margin:       core.Edges{Top: (knobSz + 4 - trackH) / 2, Left: knobSz / 2, Right: knobSz / 2},
		},
		IndicatorStyleFunc: func() core.Style {
			return core.Style{Background: paletteOf(cx).Wash}
		},
		RangeStyle: core.Style{
			CornerRadius: 999,
		},
		RangeStyleFunc: func() core.Style {
			return core.Style{Background: paletteOf(cx).FillActive}
		},
		ThumbStyle: core.Style{
			Width:        core.Pt(knobSz),
			Height:       core.Pt(knobSz),
			CornerRadius: 999,
			BorderWidth:  2.5,
			Active: &core.Style{
				Transform: core.Transform{Scale: 1.15, TranslateXPercent: -50, TranslateYPercent: -50},
			},
		},
		ThumbStyleFunc: func() core.Style {
			p := paletteOf(cx)
			return core.Style{
				Background:  p.Canvas,
				BorderColor: p.BorderInk,
			}
		},
	}
}
