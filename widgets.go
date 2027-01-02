package main

import (
	"fmt"
	"strings"
	"sync/atomic"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/widget"

	"cain.com/bosecontrol/internal/bmap"
	"cain.com/bosecontrol/locales"
)

const widgetKindModes = "bose_modes"

var liveBoseApp atomic.Pointer[boseApp]

func registerWidgetActionHandler() {
	if !widget.Available() {
		return
	}
	widget.OnAction(func(act widget.ActivityPress) {
		if !strings.HasPrefix(act.Action, "mode:") {
			return
		}
		var idx int
		if _, err := fmt.Sscanf(act.Action, "mode:%d", &idx); err != nil {
			return
		}
		if app := liveBoseApp.Load(); app != nil && app.cx != nil {
			app.cx.Post(func() {
				app.switchModeAction(uint8(idx))
				publishModesWidget(app.lastWidgetSnapshot())
			})
			return
		}
		publishModesWidget(widgetSnapshot{
			Name:           "Connector",
			ActiveMode:     uint8(idx),
			QuietTitle:     "Quiet",
			AwareTitle:     "Aware",
			ImmersionTitle: "Immersion",
		})
	})
}

type widgetSnapshot struct {
	Name           string
	BatteryText    string
	SourcesText    string
	ActiveMode     uint8
	CncLevel       int
	QuietTitle     string
	AwareTitle     string
	ImmersionTitle string
}

func (a *boseApp) lastWidgetSnapshot() widgetSnapshot {
	st := a.device.GetUntracked()
	name := st.Name
	if name == "" {
		name = locales.AppName(a.cx)
	}
	bat := ""
	if st.HasBattery {
		bat = fmt.Sprintf("%d%%", st.MainBattery)
	}
	var connectedSrcs []string
	for _, src := range st.Sources {
		if src.Connected && src.Name != "" {
			connectedSrcs = append(connectedSrcs, src.Name)
		}
	}
	return widgetSnapshot{
		Name:           name,
		BatteryText:    bat,
		SourcesText:    strings.Join(connectedSrcs, " + "),
		ActiveMode:     st.CurrentMode,
		CncLevel:       st.CncStep,
		QuietTitle:     locales.ModeQuiet(a.cx),
		AwareTitle:     locales.ModeAware(a.cx),
		ImmersionTitle: locales.ModeImmersion(a.cx),
	}
}

func publishModesWidget(snap widgetSnapshot) {
	if !widget.Available() {
		return
	}
	qTitle := snap.QuietTitle
	if qTitle == "" {
		qTitle = "Quiet"
	}
	aTitle := snap.AwareTitle
	if aTitle == "" {
		aTitle = "Aware"
	}
	iTitle := snap.ImmersionTitle
	if iTitle == "" {
		iTitle = "Immersion"
	}
	modeLabel := qTitle
	switch snap.ActiveMode {
	case 1:
		modeLabel = aTitle
	case 2:
		modeLabel = iTitle
	}
	metaLine := snap.BatteryText
	if snap.SourcesText != "" {
		if metaLine != "" {
			metaLine = metaLine + " · " + snap.SourcesText
		} else {
			metaLine = snap.SourcesText
		}
	}

	smallKids := []widget.View{
		widget.Text{
			Content: snap.Name,
			Style:   widget.Style{FontSize: 13, FontWeight: core.FontWeightBold, Color: widget.Primary},
		},
	}
	if snap.BatteryText != "" {
		smallKids = append(smallKids, widget.Text{
			Content: snap.BatteryText,
			Style:   widget.Style{TextStyle: widget.Caption, Color: widget.Secondary},
		})
	}
	smallKids = append(smallKids,
		widget.Spacer{},
		widget.Button{
			Action: fmt.Sprintf("mode:%d", (snap.ActiveMode+1)%3),
			Children: []widget.View{
				widget.Text{
					Content: fmt.Sprintf("● %s · %d", modeLabel, snap.CncLevel),
					Style:   widget.Style{FontSize: 12, FontWeight: core.FontWeightSemibold, Color: widget.Primary},
				},
			},
		},
	)
	smallView := widget.Column{
		Style:    widget.Style{Gap: 6, Padding: core.All(12)},
		Children: smallKids,
	}

	modeBtn := func(idx uint8, title string) widget.View {
		label := title
		weight := core.FontWeightMedium
		if snap.ActiveMode == idx {
			label = "● " + title
			weight = core.FontWeightBold
		}
		return widget.Button{
			Action: fmt.Sprintf("mode:%d", idx),
			Children: []widget.View{
				widget.Text{
					Content: label,
					Style:   widget.Style{FontSize: 12, FontWeight: weight, Color: widget.Primary},
				},
			},
		}
	}

	medKids := []widget.View{
		widget.Text{
			Content: snap.Name,
			Style:   widget.Style{FontSize: 15, FontWeight: core.FontWeightBold, Color: widget.Primary},
		},
	}
	if metaLine != "" {
		medKids = append(medKids, widget.Text{
			Content: metaLine,
			Style:   widget.Style{TextStyle: widget.Caption, Color: widget.Secondary},
		})
	}
	medKids = append(medKids,
		widget.Spacer{},
		widget.Row{
			Style: widget.Style{Gap: 10},
			Children: []widget.View{
				modeBtn(0, qTitle),
				modeBtn(1, aTitle),
				modeBtn(2, iTitle),
			},
		},
	)
	medView := widget.Column{
		Style:    widget.Style{Gap: 8, Padding: core.All(14)},
		Children: medKids,
	}

	_ = widget.Update(widgetKindModes, widget.Entry{
		URL:  "boseconnector://home",
		View: medView,
		Families: map[widget.Family]widget.View{
			widget.Small:  smallView,
			widget.Medium: medView,
		},
	})
}

func modeDisplayLabel(cx *core.Scope, m bmap.ModeSlot) string {
	raw := strings.TrimSpace(m.DisplayName())
	switch strings.ToLower(raw) {
	case "quiet", "安静":
		return modeQuietWord(cx)
	case "aware", "transparent", "transparency", "感知外界", "通透":
		return modeAwareWord(cx)
	case "immersion", "沉浸", "沉浸式音效":
		return modeImmersionWord(cx)
	case "cinema", "影院":
		return modeCinemaWord(cx)
	case "focus", "专注":
		return locales.ModeFocus(cx)
	case "commute", "通勤":
		return locales.ModeCommute(cx)
	case "flight", "飞行":
		return locales.ModeFlight(cx)
	case "work", "办公":
		return locales.ModeWork(cx)
	case "run", "跑步":
		return locales.ModeRun(cx)
	case "outdoor", "户外":
		return locales.ModeOutdoor(cx)
	case "music", "音乐":
		return locales.ModeMusic(cx)
	case "rest", "休息":
		return locales.ModeRest(cx)
	default:
		return raw
	}
}
