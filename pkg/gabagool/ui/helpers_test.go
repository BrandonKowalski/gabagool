package ui

import (
	"testing"
	"unsafe"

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
		internal.ResetImageCache()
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
	theme := internal.DefaultTheme()
	theme.HintColor = sdl.Color{R: 255, G: 255, B: 255, A: 255}
	theme.ButtonLabelColor = sdl.Color{R: 255, G: 255, B: 255, A: 255}
	internal.SetTheme(theme)
	internal.Fonts.SmallFont = internal.LoadTestFont(18)
	t.Cleanup(func() {
		internal.SetTheme(prev)
		internal.Fonts = prevFonts
	})
}

func clearCanvas(d *Drawer) {
	r := internal.RendererOf(d)
	r.SetDrawColor(0, 0, 0, 255)
	r.Clear()
}

func litPixels(t *testing.T, d *Drawer, rect sdl.Rect) int {
	t.Helper()
	buf := make([]byte, int(rect.W*rect.H)*4)
	if err := internal.RendererOf(d).ReadPixels(&rect, uint32(sdl.PIXELFORMAT_RGBA32), unsafe.Pointer(&buf[0]), int(rect.W)*4); err != nil {
		t.Fatalf("read pixels: %v", err)
	}
	n := 0
	for i := 0; i < len(buf); i += 4 {
		if buf[i] != 0 || buf[i+1] != 0 || buf[i+2] != 0 {
			n++
		}
	}
	return n
}
