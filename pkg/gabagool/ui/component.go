package ui

import (
	"math"
	"time"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
	"github.com/veandco/go-sdl2/sdl"
)

const Unbounded float32 = math.MaxFloat32

type Event struct {
	Button  constants.VirtualButton
	Pressed bool
	Repeat  bool
}

type Size struct{ W, H float32 }

type Constraints struct{ MaxW, MaxH float32 }

type Component interface {
	Measure(c Constraints) Size
	Layout(r sdl.FRect)
	Update(dt time.Duration)
	Draw(d *Drawer)
}

type Interactive interface {
	Component
	HandleInput(ev Event) bool
}
