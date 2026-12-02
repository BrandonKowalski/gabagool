package ui

import (
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
)

type Drawer = internal.Drawer

func fillRounded(d *Drawer, r sdl.FRect, radius float32, c sdl.Color) {
	if atlas := internal.Shapes(); atlas != nil {
		atlas.DrawRoundedRect(d, r, radius, c)
		return
	}
	if r.W <= 0 || r.H <= 0 || c.A == 0 {
		return
	}
	d.FillRect(r, c)
}
