package ui

import (
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
)

type Drawer = internal.Drawer

func fillRounded(d *Drawer, r sdl.FRect, radius float32, c sdl.Color) {
	internal.FillRounded(d, r, radius, c)
}
