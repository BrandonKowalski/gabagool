package ui

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
)

var white = sdl.Color{R: 255, G: 255, B: 255, A: 255}

func TestLabelTruncatesWithoutScroll(t *testing.T) {
	font := internal.LoadTestFont(18)
	l := NewLabel("A very long label that cannot possibly fit in the box", font, sdl.Color{R: 255, A: 255})
	l.Layout(sdl.FRect{W: 100, H: 30})
	if l.fit == l.Text || !strings.HasSuffix(l.fit, "…") {
		t.Fatalf("fit %q", l.fit)
	}
	if w, _ := sizeText(font, l.fit); w > 100 {
		t.Fatalf("width %v", w)
	}
	if l.scrolling() {
		t.Fatal("scrolling without Scroll")
	}
	l.Update(5 * time.Second)
	if l.marquee.Offset() != 0 {
		t.Fatal("offset moved without Scroll")
	}
}

func TestLabelMarqueeOnlyWhenOverflowing(t *testing.T) {
	font := internal.LoadTestFont(18)
	l := NewLabel("short", font, sdl.Color{A: 255})
	l.Scroll = true
	l.Layout(sdl.FRect{W: 200, H: 30})
	if l.scrolling() {
		t.Fatal("short text scrolls")
	}
	l.Text = "A very long label that cannot possibly fit in the box"
	l.Layout(sdl.FRect{W: 100, H: 30})
	if !l.scrolling() {
		t.Fatal("overflowing text does not scroll")
	}
	l.Update(2 * time.Second)
	if l.marquee.Offset() <= 0 {
		t.Fatal("marquee did not advance")
	}
}

func TestLabelScrollingStaysInsideItsRect(t *testing.T) {
	useTestTheme(t)
	font := internal.LoadTestFont(18)
	l := NewLabel("A very long label that cannot possibly fit in the box", font, white)
	l.Scroll = true
	d := newTestDrawer(t, 320, 60)
	l.Layout(sdl.FRect{X: 100, Y: 10, W: 100, H: 30})
	l.Update(2 * time.Second)
	if !l.scrolling() || l.marquee.Offset() <= 0 {
		t.Fatal("label is not scrolled")
	}
	l.Draw(d)
	if litPixels(t, d, sdl.Rect{X: 100, Y: 0, W: 100, H: 60}) == 0 {
		t.Fatal("nothing drawn inside the rect")
	}
	if litPixels(t, d, sdl.Rect{X: 0, Y: 0, W: 100, H: 60}) != 0 || litPixels(t, d, sdl.Rect{X: 200, Y: 0, W: 120, H: 60}) != 0 {
		t.Fatal("text escaped the clip")
	}
	l.Scroll = false
	l.Layout(sdl.FRect{X: 100, Y: 10, W: 100, H: 30})
	clearCanvas(d)
	l.Draw(d)
	if litPixels(t, d, sdl.Rect{X: 0, Y: 0, W: 100, H: 60}) != 0 || litPixels(t, d, sdl.Rect{X: 200, Y: 0, W: 120, H: 60}) != 0 {
		t.Fatal("clip left active after scrolling draw or truncated text overflowed")
	}
}

func TestContainRectCentersAndKeepsAspect(t *testing.T) {
	got := containRect(sdl.FRect{X: 10, Y: 20, W: 200, H: 100}, 50, 100)
	want := sdl.FRect{X: 10 + 75, Y: 20, W: 50, H: 100}
	if got != want {
		t.Fatalf("got %+v want %+v", got, want)
	}
}

func writeRedPNG(t *testing.T) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			img.Set(x, y, color.RGBA{R: 255, A: 255})
		}
	}
	path := filepath.Join(t.TempDir(), "red.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestImagesWithSamePathShareOneLoadedTexture(t *testing.T) {
	d := newTestDrawer(t, 64, 64)
	path := writeRedPNG(t)
	loads := internal.ImageLoadCount()
	a, b := &Image{Path: path}, &Image{}
	b.Path = path
	for _, i := range []*Image{a, b, a, b} {
		i.Layout(sdl.FRect{W: 64, H: 64})
		i.Draw(d)
	}
	if got := internal.ImageLoadCount() - loads; got != 1 {
		t.Fatalf("loaded %d times", got)
	}
	if internal.ImageCacheLen() != 1 {
		t.Fatalf("cache len %d", internal.ImageCacheLen())
	}
	if litPixels(t, d, sdl.Rect{X: 0, Y: 0, W: 64, H: 64}) != 64*64 {
		t.Fatal("image did not fill its square rect")
	}
}

func TestImageRetriesMissingFileAfterOneSecond(t *testing.T) {
	d := newTestDrawer(t, 64, 64)
	now := time.Unix(1000, 0)
	restore := internal.SetImageClock(func() time.Time { return now })
	t.Cleanup(restore)
	path := filepath.Join(t.TempDir(), "late.png")
	loads := internal.ImageLoadCount()
	draw := func() {
		i := &Image{Path: path}
		i.Layout(sdl.FRect{W: 64, H: 64})
		i.Draw(d)
	}
	draw()
	now = now.Add(500 * time.Millisecond)
	draw()
	draw()
	if got := internal.ImageLoadCount() - loads; got != 1 {
		t.Fatalf("attempted %d loads within the second", got)
	}
	if litPixels(t, d, sdl.Rect{W: 64, H: 64}) != 0 {
		t.Fatal("drew something for a missing file")
	}
	data, err := os.ReadFile(writeRedPNG(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	now = now.Add(600 * time.Millisecond)
	draw()
	if got := internal.ImageLoadCount() - loads; got != 2 {
		t.Fatalf("attempted %d loads after the second", got)
	}
	if litPixels(t, d, sdl.Rect{W: 64, H: 64}) == 0 {
		t.Fatal("late file was not displayed")
	}
}

func TestLabelMarqueeUsesItsOwnSpeed(t *testing.T) {
	font := internal.LoadTestFont(18)
	text := "A very long label that cannot possibly fit in the box"
	l := NewLabel(text, font, white)
	l.Scroll = true
	l.MarqueeSpeed = 10
	l.MarqueePause = time.Millisecond
	l.Layout(sdl.FRect{W: 100, H: 30})
	l.Update(time.Second)
	if off := l.marquee.Offset(); off <= 0 || off > 10 {
		t.Fatalf("offset %v at 10 px/s", off)
	}
}

func TestStructLiteralLabelScrollsAtThemeSpeed(t *testing.T) {
	font := internal.LoadTestFont(18)
	l := &Label{Text: "A very long label that cannot possibly fit in the box", Font: font, Color: white, Scroll: true}
	l.Layout(sdl.FRect{W: 100, H: 30})
	l.Update(T().MarqueePause + 100*time.Millisecond)
	if l.marquee.Offset() <= 0 {
		t.Fatal("struct literal label did not scroll")
	}
}

func TestLabelWithoutScrollStaysStillAndEllipsized(t *testing.T) {
	l := NewLabel("A very long label that cannot possibly fit in the box", internal.LoadTestFont(18), white)
	l.Layout(sdl.FRect{W: 100, H: 30})
	for i := 0; i < 5000/16; i++ {
		l.Update(16 * time.Millisecond)
	}
	if l.marquee.Offset() != 0 || l.scrolling() || !strings.HasSuffix(l.fit, "…") {
		t.Fatalf("offset %v fit %q", l.marquee.Offset(), l.fit)
	}
}

func TestLabelNegativeSpeedFallsBackToTheme(t *testing.T) {
	l := NewLabel("A very long label that cannot possibly fit in the box", internal.LoadTestFont(18), white)
	l.Scroll = true
	l.MarqueeSpeed = -60
	l.Layout(sdl.FRect{W: 100, H: 30})
	l.Update(T().MarqueePause + 100*time.Millisecond)
	if l.marquee.Offset() <= 0 {
		t.Fatal("negative speed stopped the marquee")
	}
}

func TestLabelNegativePauseMeansNoPause(t *testing.T) {
	l := &Label{Text: "A very long label that cannot possibly fit in the box", Font: internal.LoadTestFont(18), Color: white, Scroll: true, MarqueePause: -1}
	l.Layout(sdl.FRect{W: 100, H: 30})
	l.Update(100 * time.Millisecond)
	if l.marquee.Offset() <= 0 {
		t.Fatal("negative pause still paused")
	}
}

func TestLabelZeroPauseUsesTheme(t *testing.T) {
	l := &Label{Text: "A very long label that cannot possibly fit in the box", Font: internal.LoadTestFont(18), Color: white, Scroll: true}
	l.Layout(sdl.FRect{W: 100, H: 30})
	l.Update(100 * time.Millisecond)
	if l.marquee.Offset() != 0 {
		t.Fatal("zero pause did not use the theme pause")
	}
}

func TestNewLabelLeavesMarqueeFieldsZero(t *testing.T) {
	l := NewLabel("x", internal.LoadTestFont(18), white)
	if l.MarqueeSpeed != 0 || l.MarqueePause != 0 {
		t.Fatalf("speed %v pause %v", l.MarqueeSpeed, l.MarqueePause)
	}
}
