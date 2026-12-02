package internal

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/veandco/go-sdl2/sdl"
)

func readAll(t *testing.T, r *sdl.Renderer, w, h int32) []byte {
	t.Helper()
	px := make([]byte, w*h*4)
	if err := r.ReadPixels(nil, uint32(sdl.PIXELFORMAT_RGBA32), unsafe.Pointer(&px[0]), int(w)*4); err != nil {
		t.Fatalf("read pixels: %v", err)
	}
	return px
}

func textTexture(t *testing.T, r *sdl.Renderer) (*sdl.Texture, int32, int32) {
	t.Helper()
	font := LoadTestFont(20)
	surf, err := font.RenderUTF8Blended("Item IlI 1", sdl.Color{R: 255, G: 255, B: 255, A: 255})
	if err != nil {
		t.Fatalf("render text: %v", err)
	}
	defer surf.Free()
	tex, err := r.CreateTextureFromSurface(surf)
	if err != nil {
		t.Fatalf("texture: %v", err)
	}
	t.Cleanup(func() { tex.Destroy() })
	return tex, surf.W, surf.H
}

func drawText(t *testing.T, x, y float32) []byte {
	t.Helper()
	r := newTestRenderer(t, 200, 80)
	tex, w, h := textTexture(t, r)
	NewDrawer(r).Copy(tex, nil, sdl.FRect{X: x, Y: y, W: float32(w), H: float32(h)})
	return readAll(t, r, 200, 80)
}

func TestUnscaledCopySnapsToWholePixels(t *testing.T) {
	cases := []struct {
		fx, fy float32
		ix, iy float32
	}{
		{10.5, 10, 11, 10},
		{10.4, 10, 10, 10},
		{10, 10.5, 10, 11},
		{10.6, 20.4, 11, 20},
	}
	for _, c := range cases {
		got := drawText(t, c.fx, c.fy)
		want := drawText(t, c.ix, c.iy)
		if !bytes.Equal(got, want) {
			t.Errorf("copy at (%v,%v) differs from integer copy at (%v,%v)", c.fx, c.fy, c.ix, c.iy)
		}
	}
}

func TestUnscaledCopyWithSrcRectSnaps(t *testing.T) {
	draw := func(x float32) []byte {
		r := newTestRenderer(t, 200, 80)
		tex, _, h := textTexture(t, r)
		src := sdl.Rect{X: 3, Y: 0, W: 30, H: h}
		NewDrawer(r).Copy(tex, &src, sdl.FRect{X: x, Y: 10, W: 30, H: float32(h)})
		return readAll(t, r, 200, 80)
	}
	if !bytes.Equal(draw(10.5), draw(11)) {
		t.Error("src-rect copy at 10.5 differs from integer copy at 11")
	}
}

func TestScaledCopyKeepsFloatPosition(t *testing.T) {
	r := newTestRenderer(t, 64, 64)
	tex, err := r.CreateTexture(uint32(sdl.PIXELFORMAT_RGBA32), sdl.TEXTUREACCESS_TARGET, 4, 4)
	if err != nil {
		t.Fatalf("texture: %v", err)
	}
	defer tex.Destroy()
	var got *sdl.FRect
	d := NewDrawer(r)
	d.floatOK = true
	d.copyF = func(_ *sdl.Texture, _ *sdl.Rect, dst *sdl.FRect) error {
		c := *dst
		got = &c
		return nil
	}
	want := sdl.FRect{X: 10.5, Y: 7.25, W: 8, H: 8}
	d.Copy(tex, nil, want)
	if got == nil || *got != want {
		t.Fatalf("got %v want %v", got, want)
	}
	d.Copy(tex, &sdl.Rect{W: 2, H: 2}, sdl.FRect{X: 3.5, Y: 4.5, W: 4, H: 4})
	if *got != (sdl.FRect{X: 3.5, Y: 4.5, W: 4, H: 4}) {
		t.Fatalf("src-rect scaled copy moved to %v", *got)
	}
}
