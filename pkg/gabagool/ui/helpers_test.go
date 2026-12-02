package ui

import (
	"testing"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
)

func newTestDrawer(t *testing.T, w, h int32) *Drawer {
	t.Helper()
	surface, err := sdl.CreateRGBSurfaceWithFormat(0, w, h, 32, uint32(sdl.PIXELFORMAT_RGBA32))
	if err != nil {
		t.Fatalf("surface: %v", err)
	}
	r, err := sdl.CreateSoftwareRenderer(surface)
	if err != nil {
		t.Fatalf("renderer: %v", err)
	}
	t.Cleanup(func() {
		internal.ResetTextCache()
		r.Destroy()
		surface.Free()
	})
	r.SetDrawColor(0, 0, 0, 255)
	r.Clear()
	return internal.NewDrawer(r)
}

func useTestTheme(t *testing.T) {
	t.Helper()
	prev := internal.GetTheme()
	prevFonts := internal.Fonts
	internal.SetTheme(internal.DefaultTheme())
	internal.Fonts.SmallFont = internal.LoadTestFont(18)
	t.Cleanup(func() {
		internal.SetTheme(prev)
		internal.Fonts = prevFonts
	})
}

func drawOnce(t *testing.T, c Component) {
	t.Helper()
	d := newTestDrawer(t, 320, 240)
	c.Layout(sdl.FRect{X: 0, Y: 0, W: 320, H: 60})
	c.Draw(d)
}
