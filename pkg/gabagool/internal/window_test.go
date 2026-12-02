package internal

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
	"github.com/veandco/go-sdl2/sdl"
)

// On-device (non-dev mode) non-NextUI apps never start the power-button
// handler, so initPowerButtonHandling — and therefore PowerButtonWG.Add(1) —
// is never called. closeWindow must not call Done() in that case, otherwise
// the WaitGroup counter goes negative and the process panics on exit with
// "sync: negative WaitGroup counter".
func TestStopPowerButtonHandling_NoHandlerStarted_DoesNotPanic(t *testing.T) {
	t.Setenv(constants.EnvironmentEnvVar, "PROD") // force non-dev mode
	if constants.IsDevMode() {
		t.Fatal("test precondition failed: expected non-dev mode")
	}

	w := &Window{} // zero value: no power-button handler started

	w.stopPowerButtonHandling() // must not panic
}

// When the handler was started (Add(1) called), teardown must release the
// WaitGroup exactly once and be safe to call again (e.g. a double cleanup)
// without driving the counter negative.
func TestStopPowerButtonHandling_HandlerStarted_BalancesAndIsIdempotent(t *testing.T) {
	t.Setenv(constants.EnvironmentEnvVar, "PROD") // force non-dev mode

	w := &Window{}
	w.PowerButtonWG.Add(1)
	w.powerButtonStarted = true

	w.stopPowerButtonHandling() // releases the Add(1): counter 1 -> 0
	w.stopPowerButtonHandling() // no-op: must not go negative
}

func TestCloseWindowResetsTextAndImageCaches(t *testing.T) {
	t.Setenv("SDL_VIDEODRIVER", "dummy")
	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		t.Skipf("no dummy video: %v", err)
	}
	win, err := sdl.CreateWindow("test", 0, 0, 64, 64, sdl.WINDOW_HIDDEN)
	if err != nil {
		t.Fatal(err)
	}
	r, err := sdl.CreateRenderer(win, -1, sdl.RENDERER_SOFTWARE)
	if err != nil {
		win.Destroy()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ResetTextCache()
		ResetImageCache()
	})
	if tex, _, _ := RenderTextCached(r, LoadTestFont(18), "cached", sdl.Color{R: 255, A: 255}); tex == nil {
		t.Fatal("text not cached")
	}
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	path := filepath.Join(t.TempDir(), "a.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	f.Close()
	if LoadImageCached(r, path) == nil {
		t.Fatal("image not cached")
	}
	w := &Window{Window: win, Renderer: r}
	w.closeWindow()
	if TextCacheLen() != 0 || ImageCacheLen() != 0 {
		t.Fatalf("text %d image %d left after close", TextCacheLen(), ImageCacheLen())
	}
}
