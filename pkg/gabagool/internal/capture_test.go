package internal

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
	"github.com/veandco/go-sdl2/sdl"
)

func TestCaptureConfigRequiresDevAndPath(t *testing.T) {
	t.Setenv(constants.EnvironmentEnvVar, "")
	t.Setenv(constants.ScreenshotPathEnvVar, "/tmp/x.png")
	if CaptureConfigFromEnv().Path != "" {
		t.Fatal("active outside dev")
	}
	t.Setenv(constants.EnvironmentEnvVar, constants.Development)
	c := CaptureConfigFromEnv()
	if c.Path != "/tmp/x.png" || c.Frame != 30 {
		t.Fatalf("%+v", c)
	}
	t.Setenv(constants.ScreenshotFrameEnvVar, "5")
	if CaptureConfigFromEnv().Frame != 5 {
		t.Fatal("frame override ignored")
	}
}

func TestWritePNGMatchesRenderer(t *testing.T) {
	r := newTestRenderer(t, 8, 6)
	r.SetDrawColor(255, 0, 0, 255)
	r.Clear()
	path := filepath.Join(t.TempDir(), "out.png")
	if err := WritePNG(r, path); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 8 || b.Dy() != 6 {
		t.Fatalf("size %v", b)
	}
	r32, g, b, a := img.At(3, 2).RGBA()
	if r32>>8 != 255 || g != 0 || b != 0 || a>>8 != 255 {
		t.Fatalf("pixel %d %d %d %d", r32, g, b, a)
	}
}

func TestFrameCaptureFiresOnceAtFrame(t *testing.T) {
	t.Cleanup(func() { sdl.FlushEvent(sdl.QUIT) })
	r := newTestRenderer(t, 8, 6)
	path := filepath.Join(t.TempDir(), "frame.png")
	c := &frameCapture{loaded: true, config: CaptureConfig{Path: path, Frame: 3}}
	exists := func() bool {
		_, err := os.Stat(path)
		return err == nil
	}
	c.afterFrame(r)
	c.afterFrame(r)
	if exists() {
		t.Fatal("captured before the target frame")
	}
	c.afterFrame(r)
	if !exists() {
		t.Fatal("no capture at the target frame")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	c.afterFrame(r)
	if exists() {
		t.Fatal("captured again after the target frame")
	}
}
