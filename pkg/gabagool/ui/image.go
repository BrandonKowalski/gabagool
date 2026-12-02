package ui

import (
	"time"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
)

type Image struct {
	Path string

	rect sdl.FRect
}

func (i *Image) SetPath(p string) {
	i.Path = p
}

func (i *Image) Measure(c Constraints) Size {
	var s Size
	if c.MaxW != Unbounded {
		s.W = c.MaxW
	}
	if c.MaxH != Unbounded {
		s.H = c.MaxH
	}
	return s
}

func (i *Image) Layout(r sdl.FRect) { i.rect = r }

func (i *Image) Update(dt time.Duration) {}

func containRect(box sdl.FRect, w, h float32) sdl.FRect {
	if w <= 0 || h <= 0 || box.W <= 0 || box.H <= 0 {
		return sdl.FRect{}
	}
	scale := min(box.W/w, box.H/h)
	dw, dh := w*scale, h*scale
	return sdl.FRect{X: box.X + (box.W-dw)/2, Y: box.Y + (box.H-dh)/2, W: dw, H: dh}
}

func (i *Image) Draw(d *Drawer) {
	tex := internal.LoadImageCached(internal.RendererOf(d), i.Path)
	if tex == nil {
		return
	}
	_, _, w, h, err := tex.Query()
	if err != nil {
		return
	}
	dst := containRect(i.rect, float32(w), float32(h))
	if dst.W <= 0 || dst.H <= 0 {
		return
	}
	d.Copy(tex, nil, dst)
}
