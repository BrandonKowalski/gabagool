package internal

import (
	"errors"
	"reflect"
	"testing"
	"unsafe"

	"github.com/veandco/go-sdl2/sdl"
)

func newTestRenderer(t *testing.T, w, h int32) *sdl.Renderer {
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
		r.Destroy()
		surface.Free()
	})
	r.SetDrawColor(0, 0, 0, 255)
	r.Clear()
	return r
}

func assertPixel(t *testing.T, r *sdl.Renderer, x, y int32, want sdl.Color) {
	t.Helper()
	var px [4]byte
	rect := sdl.Rect{X: x, Y: y, W: 1, H: 1}
	if err := r.ReadPixels(&rect, uint32(sdl.PIXELFORMAT_RGBA32), unsafe.Pointer(&px[0]), 4); err != nil {
		t.Fatalf("read pixels: %v", err)
	}
	got := sdl.Color{R: px[0], G: px[1], B: px[2], A: px[3]}
	if got != want {
		t.Fatalf("pixel (%d,%d) got %v want %v", x, y, got, want)
	}
}

var (
	red   = sdl.Color{R: 255, A: 255}
	black = sdl.Color{A: 255}
)

func TestRoundFRectRoundsEdgesNotSize(t *testing.T) {
	got := RoundFRect(sdl.FRect{X: 10.4, Y: 5.6, W: 20.2, H: 9.8})
	want := sdl.Rect{X: 10, Y: 6, W: 21, H: 9}
	if got != want {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestDrawerFallsBackWhenFloatUnavailable(t *testing.T) {
	r := newTestRenderer(t, 64, 64)
	d := NewDrawer(r)
	d.floatOK = false
	d.FillRect(sdl.FRect{X: 10.4, Y: 10.4, W: 4, H: 4}, red)
	assertPixel(t, r, 10, 10, red)
	assertPixel(t, r, 14, 14, black)
}

func TestDrawerFallsBackAfterFloatCallError(t *testing.T) {
	r := newTestRenderer(t, 64, 64)
	d := NewDrawer(r)
	d.floatOK = true
	d.fillRectF = func(*sdl.FRect) error { return errors.New("unsupported") }
	d.FillRect(sdl.FRect{X: 10, Y: 10, W: 4, H: 4}, red)
	if d.floatOK {
		t.Fatal("floatOK should flip to false after a float call error")
	}
	assertPixel(t, r, 11, 11, red)
}

func TestDrawerCopyFallsBackAfterFloatCallError(t *testing.T) {
	r := newTestRenderer(t, 64, 64)
	tex, err := r.CreateTexture(uint32(sdl.PIXELFORMAT_RGBA32), sdl.TEXTUREACCESS_TARGET, 4, 4)
	if err != nil {
		t.Fatalf("texture: %v", err)
	}
	defer tex.Destroy()
	r.SetRenderTarget(tex)
	r.SetDrawColor(255, 0, 0, 255)
	r.Clear()
	r.SetRenderTarget(nil)

	d := NewDrawer(r)
	d.floatOK = true
	d.copyF = func(*sdl.Texture, *sdl.Rect, *sdl.FRect) error { return errors.New("unsupported") }
	d.Copy(tex, nil, sdl.FRect{X: 20, Y: 20, W: 4, H: 4})
	if d.floatOK {
		t.Fatal("floatOK should flip to false after a float call error")
	}
	assertPixel(t, r, 21, 21, red)
}

func TestPushClipIntersectsAndPopRestores(t *testing.T) {
	r := newTestRenderer(t, 64, 64)
	d := NewDrawer(r)
	d.PushClip(sdl.FRect{X: 10, Y: 10, W: 20, H: 20})
	d.PushClip(sdl.FRect{X: 20.5, Y: 20.5, W: 20, H: 20})
	d.FillRect(sdl.FRect{X: 0, Y: 0, W: 64, H: 64}, red)
	assertPixel(t, r, 15, 15, black)
	assertPixel(t, r, 19, 19, black)
	assertPixel(t, r, 20, 20, red)
	assertPixel(t, r, 29, 29, red)
	assertPixel(t, r, 30, 30, black)

	d.PopClip()
	d.FillRect(sdl.FRect{X: 0, Y: 0, W: 64, H: 64}, sdl.Color{G: 255, A: 255})
	assertPixel(t, r, 15, 15, sdl.Color{G: 255, A: 255})
	assertPixel(t, r, 35, 35, black)

	d.PopClip()
	d.PopClip()
	d.FillRect(sdl.FRect{X: 0, Y: 0, W: 64, H: 64}, sdl.Color{B: 255, A: 255})
	assertPixel(t, r, 60, 60, sdl.Color{B: 255, A: 255})
}

func TestEmptyClipSkipsDrawsUntilPop(t *testing.T) {
	r := newTestRenderer(t, 64, 64)
	d := NewDrawer(r)
	d.PushClip(sdl.FRect{X: 10, Y: 10, W: 10, H: 10})
	d.PushClip(sdl.FRect{X: 40, Y: 40, W: 10, H: 10})
	d.FillRect(sdl.FRect{X: 0, Y: 0, W: 64, H: 64}, red)
	assertPixel(t, r, 15, 15, black)
	assertPixel(t, r, 45, 45, black)

	d.PopClip()
	d.FillRect(sdl.FRect{X: 0, Y: 0, W: 64, H: 64}, red)
	assertPixel(t, r, 15, 15, red)
	assertPixel(t, r, 45, 45, black)
}

func TestDrawerPublicMethodSet(t *testing.T) {
	want := []string{"Copy", "FillRect", "PopClip", "PushClip"}
	typ := reflect.TypeOf(&Drawer{})
	var got []string
	for i := 0; i < typ.NumMethod(); i++ {
		got = append(got, typ.Method(i).Name)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestDrawerLogsFloatFallbackOnce(t *testing.T) {
	prevLog, prevLogged := logFloatFallback, floatFallbackLogged
	t.Cleanup(func() { logFloatFallback, floatFallbackLogged = prevLog, prevLogged })
	floatFallbackLogged = false
	calls := 0
	logFloatFallback = func(error) { calls++ }
	fail := func(*sdl.FRect) error { return errors.New("unsupported") }
	r := newTestRenderer(t, 64, 64)
	for i := 0; i < 2; i++ {
		d := NewDrawer(r)
		d.floatOK = true
		d.fillRectF = fail
		d.FillRect(sdl.FRect{X: 1, Y: 1, W: 2, H: 2}, red)
		d.FillRect(sdl.FRect{X: 1, Y: 1, W: 2, H: 2}, red)
	}
	if calls != 1 {
		t.Fatalf("logged %d times", calls)
	}
}
