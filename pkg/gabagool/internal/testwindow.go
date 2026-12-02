package internal

import "github.com/veandco/go-sdl2/sdl"

func UseTestWindow(w, h int32) (func(), error) {
	if err := sdl.Init(sdl.INIT_VIDEO | sdl.INIT_EVENTS); err != nil {
		return nil, err
	}
	win, err := sdl.CreateWindow("test", 0, 0, w, h, sdl.WINDOW_HIDDEN)
	if err != nil {
		return nil, err
	}
	r, err := sdl.CreateRenderer(win, -1, sdl.RENDERER_SOFTWARE)
	if err != nil {
		win.Destroy()
		return nil, err
	}
	prevWindow, prevProcessor := window, globalInputProcessor
	window = &Window{Window: win, Renderer: r, physW: w, physH: h, logicalW: w, logicalH: h}
	if globalInputProcessor == nil {
		globalInputProcessor = NewInputProcessor()
	}
	return func() {
		window, globalInputProcessor = prevWindow, prevProcessor
		r.Destroy()
		win.Destroy()
	}, nil
}
