package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
)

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

func TestLabelDrawsThroughClip(t *testing.T) {
	useTestTheme(t)
	font := internal.LoadTestFont(18)
	l := NewLabel("A very long label that cannot possibly fit in the box", font, sdl.Color{R: 255, G: 255, B: 255, A: 255})
	l.Scroll = true
	d := newTestDrawer(t, 320, 60)
	l.Layout(sdl.FRect{W: 100, H: 30})
	l.Update(2 * time.Second)
	l.Draw(d)
}

func TestContainRectCentersAndKeepsAspect(t *testing.T) {
	got := containRect(sdl.FRect{X: 10, Y: 20, W: 200, H: 100}, 50, 100)
	want := sdl.FRect{X: 10 + 75, Y: 20, W: 50, H: 100}
	if got != want {
		t.Fatalf("got %+v want %+v", got, want)
	}
}

func TestImageIgnoresMissingFile(t *testing.T) {
	d := newTestDrawer(t, 64, 64)
	i := &Image{}
	i.SetPath("/nonexistent/file.png")
	i.Layout(sdl.FRect{W: 64, H: 64})
	i.Draw(d)
	i.Draw(d)
	i.Close()
}
