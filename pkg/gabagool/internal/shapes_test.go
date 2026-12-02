package internal

import (
	"testing"
	"unsafe"

	"github.com/veandco/go-sdl2/sdl"
)

func TestRasterizedCornerIsAntialiased(t *testing.T) {
	m := RasterizeRoundedSquare(130, 64)
	if m.AlphaAt(65, 65).A != 255 {
		t.Fatal("center not opaque")
	}
	if m.AlphaAt(0, 0).A != 0 {
		t.Fatal("corner not clear")
	}
	partial := 0
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			if a := m.AlphaAt(x, y).A; a > 0 && a < 255 {
				partial++
			}
		}
	}
	if partial < 64 {
		t.Fatalf("only %d corner pixels partially covered", partial)
	}
}

func TestDrawRoundedRectFillsInteriorAndClearsCorners(t *testing.T) {
	r := newTestRenderer(t, 200, 100)
	a, err := NewShapeAtlas(r, 64)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Destroy)
	a.DrawRoundedRect(NewDrawer(r), sdl.FRect{X: 0, Y: 0, W: 200, H: 60}, 30, sdl.Color{R: 255, G: 255, B: 255, A: 255})
	assertPixel(t, r, 100, 30, sdl.Color{R: 255, G: 255, B: 255, A: 255})
	assertPixel(t, r, 1, 1, sdl.Color{A: 255})
}

func TestTranslucentPillHasNoDarkFringe(t *testing.T) {
	r := newTestRenderer(t, 200, 100)
	r.SetDrawColor(128, 128, 128, 255)
	r.Clear()
	a, err := NewShapeAtlas(r, 64)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Destroy)
	a.DrawRoundedRect(NewDrawer(r), sdl.FRect{X: 10, Y: 10, W: 180, H: 60}, 30, sdl.Color{R: 255, G: 255, B: 255, A: 128})
	var px [4]byte
	for y := int32(0); y < 100; y++ {
		for x := int32(0); x < 200; x++ {
			rect := sdl.Rect{X: x, Y: y, W: 1, H: 1}
			if err := r.ReadPixels(&rect, uint32(sdl.PIXELFORMAT_RGBA32), unsafe.Pointer(&px[0]), 4); err != nil {
				t.Fatal(err)
			}
			if px[0] < 128 || px[1] < 128 || px[2] < 128 {
				t.Fatalf("pixel (%d,%d) is darker than the background: %v", x, y, px)
			}
		}
	}
}
