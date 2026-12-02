package ui

import (
	"fmt"
	"math"
	"time"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
	"github.com/veandco/go-sdl2/ttf"
)

type ProgressBar struct {
	Value       func() float64
	Font        *ttf.Font
	ShowPercent bool

	rect sdl.FRect
}

func (p *ProgressBar) value() float64 {
	if p.Value == nil {
		return 0
	}
	v := p.Value()
	if math.IsNaN(v) {
		return 0
	}
	return math.Min(math.Max(v, 0), 1)
}

func (p *ProgressBar) fillWidth(w float32) float32 {
	return px(float32(float64(w) * p.value()))
}

func (p *ProgressBar) percentText() string {
	return fmt.Sprintf("%.0f%%", p.value()*100)
}

func (p *ProgressBar) Measure(c Constraints) Size {
	w := c.MaxW
	if w == Unbounded {
		w = 0
	}
	return Size{W: w, H: T().RowHeight}
}

func (p *ProgressBar) Layout(r sdl.FRect) {
	p.rect = snapRect(r)
}

func (p *ProgressBar) Update(dt time.Duration) {}

func (p *ProgressBar) Draw(d *Drawer) {
	if p.rect.W <= 0 || p.rect.H <= 0 {
		return
	}
	theme := internal.GetTheme()
	radius := T().PillRadius
	track := theme.TextColor
	track.A = 40
	fillRounded(d, p.rect, min(radius, p.rect.H/2), track)
	if fill := p.fillWidth(p.rect.W); fill >= 1 {
		fillRounded(d, sdl.FRect{X: p.rect.X, Y: p.rect.Y, W: fill, H: p.rect.H}, min(radius, fill/2), theme.AccentColor)
	}
	if !p.ShowPercent || p.Font == nil {
		return
	}
	tex, w, h := internal.RenderTextCached(internal.RendererOf(d), p.Font, p.percentText(), theme.TextColor)
	if tex == nil {
		return
	}
	d.Copy(tex, nil, sdl.FRect{
		X: p.rect.X + px((p.rect.W-float32(w))/2),
		Y: p.rect.Y + px((p.rect.H-float32(h))/2),
		W: float32(w),
		H: float32(h),
	})
}
