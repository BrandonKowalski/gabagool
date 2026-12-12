package internal

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"unsafe"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/veandco/go-sdl2/sdl"
)

const defaultCaptureFrame = 30

type CaptureConfig struct {
	Path  string
	Frame int
}

func CaptureConfigFromEnv() CaptureConfig {
	if !constants.IsDevMode() {
		return CaptureConfig{}
	}
	path := os.Getenv(constants.ScreenshotPathEnvVar)
	if path == "" {
		return CaptureConfig{}
	}
	frame := defaultCaptureFrame
	if v, err := strconv.Atoi(os.Getenv(constants.ScreenshotFrameEnvVar)); err == nil && v > 0 {
		frame = v
	}
	return CaptureConfig{Path: path, Frame: frame}
}

func WritePNG(r *sdl.Renderer, path string) error {
	w, h, err := r.GetOutputSize()
	if err != nil {
		return err
	}
	pitch := int(w) * 4
	px := make([]byte, pitch*int(h))
	if len(px) == 0 {
		return os.ErrInvalid
	}
	if err := r.ReadPixels(nil, uint32(sdl.PIXELFORMAT_ABGR8888), unsafe.Pointer(&px[0]), pitch); err != nil {
		return err
	}
	img := &image.NRGBA{Pix: px, Stride: pitch, Rect: image.Rect(0, 0, int(w), int(h))}
	for i := 3; i < len(px); i += 4 {
		px[i] = 255
	}
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

type frameCapture struct {
	config CaptureConfig
	loaded bool
	count  int
	done   bool
}

func (c *frameCapture) afterFrame(r *sdl.Renderer) {
	if !c.loaded {
		c.config = CaptureConfigFromEnv()
		c.loaded = true
	}
	if c.done || c.config.Path == "" {
		return
	}
	c.count++
	if c.count < c.config.Frame {
		return
	}
	c.done = true
	if err := WritePNG(r, c.config.Path); err != nil {
		GetInternalLogger().Error("Failed to capture frame", "error", err)
	}
	sdl.PushEvent(&sdl.QuitEvent{Type: sdl.QUIT})
}
