package gabagool

import (
	"math"
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

var errorColor = sdl.Color{R: 220, G: 80, B: 80, A: 255}

type windowBackground struct {
	rect sdl.FRect
}

func (b *windowBackground) Measure(c ui.Constraints) ui.Size { return ui.Size{} }

func (b *windowBackground) Layout(r sdl.FRect) { b.rect = r }

func (b *windowBackground) Update(dt time.Duration) {}

func (b *windowBackground) Draw(d *ui.Drawer) {
	if w := internal.GetWindow(); w != nil && w.Background != nil {
		d.Copy(w.Background, nil, b.rect)
	}
}

type pressGate struct {
	last time.Time
}

func (g *pressGate) accept(ev ui.Event, now func() time.Time) bool {
	if !ev.Pressed || ev.Repeat {
		return false
	}
	t := now()
	if !g.last.IsZero() && t.Sub(g.last) < constants.DefaultInputDelay {
		return false
	}
	g.last = t
	return true
}

func round32(v float32) float32 {
	return float32(math.Round(float64(v)))
}

func roundRect(r sdl.FRect) sdl.FRect {
	x0, y0 := round32(r.X), round32(r.Y)
	x1, y1 := round32(r.X+r.W), round32(r.Y+r.H)
	return sdl.FRect{X: x0, Y: y0, W: max(x1-x0, 0), H: max(y1-y0, 0)}
}

type spacer struct{}

func (spacer) Measure(c ui.Constraints) ui.Size { return ui.Size{} }

func (spacer) Layout(r sdl.FRect) {}

func (spacer) Update(dt time.Duration) {}

func (spacer) Draw(d *ui.Drawer) {}

func rowAligned(c ui.Component) ui.Component {
	p := ui.T().TextPaddingX
	return ui.Inset(ui.Insets{Left: p, Right: p}, c)
}

type imageView struct {
	tex     *sdl.Texture
	w, h    int32
	maxW    float32
	maxH    float32
	upscale bool
	rect    sdl.FRect
}

func (v *imageView) fit(boxW, boxH float32) (float32, float32) {
	if v.w <= 0 || v.h <= 0 {
		return 0, 0
	}
	w, h := float32(v.w), float32(v.h)
	scale := ui.Unbounded
	if boxW > 0 && boxW != ui.Unbounded {
		scale = min(scale, boxW/w)
	}
	if boxH > 0 && boxH != ui.Unbounded {
		scale = min(scale, boxH/h)
	}
	if scale == ui.Unbounded || !v.upscale {
		scale = min(scale, 1)
	}
	return round32(w * scale), round32(h * scale)
}

func (v *imageView) Measure(c ui.Constraints) ui.Size {
	boxW, boxH := v.maxW, v.maxH
	if c.MaxW != ui.Unbounded && (boxW <= 0 || c.MaxW < boxW) {
		boxW = c.MaxW
	}
	if c.MaxH != ui.Unbounded && (boxH <= 0 || c.MaxH < boxH) {
		boxH = c.MaxH
	}
	w, h := v.fit(boxW, boxH)
	return ui.Size{W: w, H: h}
}

func (v *imageView) Layout(r sdl.FRect) { v.rect = roundRect(r) }

func (v *imageView) Update(dt time.Duration) {}

func (v *imageView) Draw(d *ui.Drawer) {
	if v.tex == nil {
		return
	}
	w, h := v.fit(v.rect.W, v.rect.H)
	if w <= 0 || h <= 0 {
		return
	}
	d.Copy(v.tex, nil, sdl.FRect{
		X: round32(v.rect.X + (v.rect.W-w)/2),
		Y: round32(v.rect.Y + (v.rect.H-h)/2),
		W: w,
		H: h,
	})
}

func (v *imageView) Close() {
	if v.tex != nil {
		v.tex.Destroy()
		v.tex = nil
	}
}

type centeredBox struct {
	maxW  float32
	child ui.Component
	rect  sdl.FRect
}

func centered(maxW float32, child ui.Component) ui.Component {
	return &centeredBox{maxW: maxW, child: child}
}

func (b *centeredBox) Measure(c ui.Constraints) ui.Size {
	return b.child.Measure(ui.Constraints{MaxW: min(c.MaxW, b.maxW), MaxH: c.MaxH})
}

func (b *centeredBox) Layout(r sdl.FRect) {
	w := min(r.W, b.maxW)
	sz := b.child.Measure(ui.Constraints{MaxW: w, MaxH: r.H})
	h := min(sz.H, r.H)
	b.rect = roundRect(sdl.FRect{X: r.X + (r.W-w)/2, Y: r.Y + (r.H-h)/2, W: w, H: h})
	b.child.Layout(b.rect)
}

func (b *centeredBox) Update(dt time.Duration) { b.child.Update(dt) }

func (b *centeredBox) Draw(d *ui.Drawer) { b.child.Draw(d) }
