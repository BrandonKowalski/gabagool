package gabagool

import (
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
	"github.com/veandco/go-sdl2/ttf"
)

type TimeFormat = ui.TimeFormat

const (
	TimeFormat24Hour = ui.TimeFormat24Hour
	TimeFormat12Hour = ui.TimeFormat12Hour
)

type DynamicStatusBarIcon = ui.DynamicStatusBarIcon

func NewDynamicStatusBarIcon(initialText string) *DynamicStatusBarIcon {
	return ui.NewDynamicStatusBarIcon(initialText)
}

type StatusBarIcon = ui.StatusBarIcon

type StatusBarOptions = ui.StatusBarOptions

func DefaultStatusBarOptions() StatusBarOptions {
	return ui.DefaultStatusBarOptions()
}

var legacyDrawer *internal.Drawer
var legacyDrawerRenderer *sdl.Renderer

func drawerFor(renderer *sdl.Renderer) *internal.Drawer {
	if legacyDrawer == nil || legacyDrawerRenderer != renderer {
		legacyDrawer = internal.NewDrawer(renderer)
		legacyDrawerRenderer = renderer
	}
	return legacyDrawer
}

func calculateStatusBarWidth(font *ttf.Font, options StatusBarOptions) int32 {
	m := (&ui.StatusBar{Options: options}).Measure(ui.Constraints{MaxW: ui.Unbounded, MaxH: ui.Unbounded})
	if m.W <= 0 {
		return 0
	}
	t := ui.T()
	return int32(t.ScreenMargin + m.W + t.SpaceS)
}

func renderStatusBar(
	renderer *sdl.Renderer,
	font *ttf.Font,
	options StatusBarOptions,
	margins internal.Padding,
) {
	if !options.Enabled {
		return
	}
	margin := ui.T().ScreenMargin
	right := float32(internal.GetWindow().GetWidth()-margins.Right) - margin
	sb := &ui.StatusBar{Options: options}
	sb.Layout(sdl.FRect{X: 0, Y: margin, W: right})
	sb.Draw(drawerFor(renderer))
}
