package gabagool

import (
	"testing"
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

type probeChild struct {
	size    ui.Size
	gotMaxW float32
	rect    sdl.FRect
}

func (p *probeChild) Measure(c ui.Constraints) ui.Size {
	p.gotMaxW = c.MaxW
	return p.size
}
func (p *probeChild) Layout(r sdl.FRect)   { p.rect = r }
func (p *probeChild) Update(time.Duration) {}
func (p *probeChild) Draw(*ui.Drawer)      {}

func TestCenteredPlacesChildRounded(t *testing.T) {
	child := &probeChild{size: ui.Size{W: 101, H: 51}}
	c := centered(400, child)
	c.Layout(sdl.FRect{X: 10, Y: 20, W: 300, H: 200})
	if child.gotMaxW != 300 {
		t.Fatalf("measured at %v, want 300", child.gotMaxW)
	}
	if want := (sdl.FRect{X: 10, Y: 95, W: 300, H: 51}); child.rect != want {
		t.Fatalf("rect %+v, want %+v", child.rect, want)
	}
}

func TestCenteredCapsWidth(t *testing.T) {
	child := &probeChild{size: ui.Size{W: 100, H: 40}}
	c := centered(200, child)
	if sz := c.Measure(ui.Constraints{MaxW: 500, MaxH: ui.Unbounded}); sz.W != 100 || sz.H != 40 {
		t.Fatalf("size %+v", sz)
	}
	if child.gotMaxW != 200 {
		t.Fatalf("measured at %v, want 200", child.gotMaxW)
	}
	c.Layout(sdl.FRect{W: 500, H: 40})
	if child.gotMaxW != 200 || child.rect.X != 150 || child.rect.W != 200 {
		t.Fatalf("maxW %v rect %+v", child.gotMaxW, child.rect)
	}
}

func TestCenteredClampsTallChild(t *testing.T) {
	child := &probeChild{size: ui.Size{W: 50, H: 300}}
	centered(400, child).Layout(sdl.FRect{Y: 10, W: 100, H: 200})
	if child.rect.Y != 10 || child.rect.H != 200 {
		t.Fatalf("rect %+v", child.rect)
	}
}

func TestImageViewFitsWholePixels(t *testing.T) {
	c := ui.Constraints{MaxW: ui.Unbounded, MaxH: ui.Unbounded}
	tests := []struct {
		name         string
		v            imageView
		c            ui.Constraints
		wantW, wantH float32
	}{
		{"upscales to the limit", imageView{w: 100, h: 50, maxW: 320, maxH: 240, upscale: true}, c, 320, 160},
		{"limited by height", imageView{w: 50, h: 100, maxW: 320, maxH: 240, upscale: true}, c, 120, 240},
		{"no upscale keeps size", imageView{w: 100, h: 50, maxW: 320, maxH: 240}, c, 100, 50},
		{"downscales", imageView{w: 400, h: 200, maxW: 320, maxH: 240}, c, 320, 160},
		{"rounds odd sizes", imageView{w: 101, h: 33, maxW: 100, maxH: 100}, c, 100, 33},
		{"constraint tighter than max", imageView{w: 100, h: 50, maxW: 320, maxH: 240, upscale: true}, ui.Constraints{MaxW: 200, MaxH: ui.Unbounded}, 200, 100},
		{"empty image", imageView{maxW: 320, maxH: 240, upscale: true}, c, 0, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sz := tc.v.Measure(tc.c)
			if sz.W != tc.wantW || sz.H != tc.wantH {
				t.Fatalf("got %+v, want %vx%v", sz, tc.wantW, tc.wantH)
			}
		})
	}
}

func TestImageViewLayoutRoundsRect(t *testing.T) {
	v := &imageView{w: 100, h: 50, maxW: 320, maxH: 240}
	v.Layout(sdl.FRect{X: 0.4, Y: 0.6, W: 99.9, H: 50.2})
	if v.rect != (sdl.FRect{X: 0, Y: 1, W: 100, H: 50}) {
		t.Fatalf("rect %+v", v.rect)
	}
}

func TestImageViewCloseIsNilSafeAndIdempotent(t *testing.T) {
	(&imageView{}).Close()
	useRunWindow(t)
	tex, err := internal.GetWindow().Renderer.CreateTexture(sdl.PIXELFORMAT_RGBA8888, sdl.TEXTUREACCESS_STATIC, 10, 10)
	if err != nil {
		t.Skipf("no texture: %v", err)
	}
	v := &imageView{tex: tex, w: 10, h: 10}
	v.Close()
	if v.tex != nil {
		t.Fatal("texture kept")
	}
	v.Close()
}

func TestCenteredKeepsTextWrapCached(t *testing.T) {
	tx := ui.NewText("aaaa bbbb cccc dddd eeee ffff gggg hhhh", internal.LoadTestFont(18), sdl.Color{})
	tx.MaxWidth = 120
	c := centered(ui.Unbounded, tx)
	c.Measure(ui.Constraints{MaxW: 300, MaxH: ui.Unbounded})
	a := tx.Lines(min(float32(300), tx.MaxWidth))
	c.Layout(sdl.FRect{W: 300, H: 200})
	b := tx.Lines(min(tx.Bounds().W, tx.MaxWidth))
	if len(a) < 2 || &a[0] != &b[0] {
		t.Fatalf("wrap recomputed between Measure and Layout: %q %q", a, b)
	}
}
