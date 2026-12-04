package internal

import (
	"github.com/veandco/go-sdl2/sdl"
)

func Abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func HexToColor(hex uint32) sdl.Color {
	r := uint8((hex >> 16) & 0xFF)
	g := uint8((hex >> 8) & 0xFF)
	b := uint8(hex & 0xFF)

	return sdl.Color{R: r, G: g, B: b, A: 255}
}
