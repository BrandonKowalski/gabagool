package internal

import (
	"image"
	"image/color"
	"testing"
	"unsafe"

	"github.com/srwiley/rasterx"
	"github.com/veandco/go-sdl2/sdl"
)

func TestRasterizedCornerIsAntialiased(t *testing.T) {
	m := RasterizeRoundedRect(130, 130, 64)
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
	a := newTestAtlas(t, r)
	a.DrawRoundedRect(NewDrawer(r), sdl.FRect{X: 0, Y: 0, W: 200, H: 60}, 30, sdl.Color{R: 255, G: 255, B: 255, A: 255})
	assertPixel(t, r, 100, 30, sdl.Color{R: 255, G: 255, B: 255, A: 255})
	assertPixel(t, r, 1, 1, sdl.Color{A: 255})
}

func TestTranslucentPillHasNoDarkFringe(t *testing.T) {
	r := newTestRenderer(t, 200, 100)
	r.SetDrawColor(128, 128, 128, 255)
	r.Clear()
	a := newTestAtlas(t, r)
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

func rasterxRoundedRectAlpha(w, h int, radius float64) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := rasterx.NewScannerGV(w, h, img, img.Bounds())
	filler := rasterx.NewFiller(w, h, scanner)
	filler.SetColor(color.White)
	rasterx.AddRoundRect(0, 0, float64(w), float64(h), radius, radius, 0, rasterx.RoundGap, filler)
	filler.Draw()
	return img
}

func assertMatchesRasterx(t *testing.T, w, h int32, radius float32) {
	t.Helper()
	const ox, oy = 7, 5
	r := newTestRenderer(t, w+2*ox, h+2*oy)
	a := newTestAtlas(t, r)
	a.DrawRoundedRect(NewDrawer(r), sdl.FRect{X: ox, Y: oy, W: float32(w), H: float32(h)}, radius, sdl.Color{R: 255, G: 255, B: 255, A: 255})
	got := make([]byte, int(w+2*ox)*int(h+2*oy)*4)
	if err := r.ReadPixels(nil, uint32(sdl.PIXELFORMAT_RGBA32), unsafe.Pointer(&got[0]), int(w+2*ox)*4); err != nil {
		t.Fatal(err)
	}
	want := rasterxRoundedRectAlpha(int(w), int(h), float64(radius))
	worst, wx, wy := 0, 0, 0
	for y := 0; y < int(h); y++ {
		for x := 0; x < int(w); x++ {
			g := int(got[((y+oy)*int(w+2*ox)+x+ox)*4])
			e := int(want.Pix[y*want.Stride+x*4+3])
			if d := max(g-e, e-g); d > worst {
				worst, wx, wy = d, x, y
			}
		}
	}
	if worst > 24 {
		t.Fatalf("radius %v: alpha differs from rasterx by %d at (%d,%d)", radius, worst, wx, wy)
	}
}

func TestRoundedRectMatchesRasterxAtRadius18(t *testing.T) {
	assertMatchesRasterx(t, 120, 40, 18)
}

func TestRoundedRectMatchesRasterxAtRadius11_5(t *testing.T) {
	assertMatchesRasterx(t, 90, 30, 11.5)
}

func TestCircleMatchesRasterx(t *testing.T) {
	assertMatchesRasterx(t, 27, 27, 13.5)
}

func newTestAtlas(t *testing.T, r *sdl.Renderer) *ShapeAtlas {
	t.Helper()
	a, err := NewShapeAtlas(r)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Destroy)
	return a
}

func TestShapeCacheReusesAndStaysCapped(t *testing.T) {
	r := newTestRenderer(t, 200, 100)
	a := newTestAtlas(t, r)
	d := NewDrawer(r)
	white := sdl.Color{R: 255, G: 255, B: 255, A: 255}
	a.DrawRoundedRect(d, sdl.FRect{W: 100, H: 40}, 18, white)
	first := a.tiles[quantizeRadius(18, 20)]
	if first == nil {
		t.Fatal("radius 18 tile not cached")
	}
	a.DrawRoundedRect(d, sdl.FRect{X: 10, W: 80, H: 50}, 18.05, white)
	if a.tiles[quantizeRadius(18, 20)] != first {
		t.Fatal("radius 18 tile was not reused")
	}
	for i := 0; i < 3*shapeCacheCap; i++ {
		a.DrawRoundedRect(d, sdl.FRect{W: 100, H: 100}, float32(i)+0.5, white)
		if len(a.tiles) > shapeCacheCap || len(a.order) != len(a.tiles) {
			t.Fatalf("cache holds %d tiles, %d ordered", len(a.tiles), len(a.order))
		}
	}
	if _, ok := a.tiles[quantizeRadius(18, 20)]; ok {
		t.Fatal("oldest tile was not evicted")
	}
}

func TestRoundedRectAtFractionalPositionKeepsCornersSymmetric(t *testing.T) {
	r := newTestRenderer(t, 140, 60)
	a := newTestAtlas(t, r)
	a.DrawRoundedRect(NewDrawer(r), sdl.FRect{X: 10.3, Y: 7.4, W: 99.9, H: 36.6}, 18, sdl.Color{R: 255, G: 255, B: 255, A: 255})
	px := make([]byte, 140*60*4)
	if err := r.ReadPixels(nil, uint32(sdl.PIXELFORMAT_RGBA32), unsafe.Pointer(&px[0]), 140*4); err != nil {
		t.Fatal(err)
	}
	for dy := 0; dy < 18; dy++ {
		for dx := 0; dx < 18; dx++ {
			top := int(px[((7+dy)*140+10+dx)*4])
			bottom := int(px[((43-dy)*140+10+dx)*4])
			right := int(px[((7+dy)*140+109-dx)*4])
			if max(top-bottom, bottom-top) > 4 || max(top-right, right-top) > 4 {
				t.Fatalf("corner mismatch at (%d,%d): top %d bottom %d right %d", dx, dy, top, bottom, right)
			}
		}
	}
}
