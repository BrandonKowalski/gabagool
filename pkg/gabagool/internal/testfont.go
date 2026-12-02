package internal

import "github.com/veandco/go-sdl2/ttf"

func LoadTestFont(size int) *ttf.Font {
	if !ttf.WasInit() {
		if err := ttf.Init(); err != nil {
			panic(err)
		}
	}
	return loadEmbeddedFont(defaultFont, size)
}
