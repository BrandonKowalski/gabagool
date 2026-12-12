package ui

import (
	"testing"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
)

func TestStatusBarUsesTextCache(t *testing.T) {
	useTestTheme(t)
	d := newTestDrawer(t, 320, 60)
	sb := &StatusBar{Options: StatusBarOptions{Enabled: true, Icons: []StatusBarIcon{{Text: "W"}, {Text: "X"}}}}
	sb.Layout(sdl.FRect{W: 320, H: 60})
	before := internal.TextCacheLen()
	sb.Draw(d)
	if got := internal.TextCacheLen() - before; got != 2 {
		t.Fatalf("first draw cached %d strings, want 2", got)
	}
	for i := 0; i < 10; i++ {
		clearCanvas(d)
		sb.Draw(d)
		if got := internal.TextCacheLen() - before; got != 2 {
			t.Fatalf("draw %d changed the cache to %d", i, got)
		}
	}
	if litPixels(t, d, sdl.Rect{X: 160, Y: 0, W: 160, H: 60}) == 0 {
		t.Fatal("nothing drawn at the right edge")
	}
	if litPixels(t, d, sdl.Rect{X: 0, Y: 0, W: 160, H: 60}) != 0 {
		t.Fatal("status bar is not right aligned")
	}
}

func TestStatusBarMeasureIsEmptyWhenDisabled(t *testing.T) {
	useTestTheme(t)
	sb := &StatusBar{Options: StatusBarOptions{ShowTime: true}}
	if sb.Measure(Constraints{MaxW: Unbounded, MaxH: Unbounded}) != (Size{}) {
		t.Fatal("disabled status bar has size")
	}
	sb.Options.Enabled = true
	m := sb.Measure(Constraints{MaxW: Unbounded, MaxH: Unbounded})
	if m.W <= 0 || m.H <= 0 {
		t.Fatalf("measure %+v", m)
	}
}

func TestStatusBarReadsDynamicIcon(t *testing.T) {
	useTestTheme(t)
	icon := NewDynamicStatusBarIcon("a")
	sb := &StatusBar{Options: StatusBarOptions{Enabled: true, Icons: []StatusBarIcon{{Dynamic: icon}}}}
	unbounded := Constraints{MaxW: Unbounded, MaxH: Unbounded}
	narrow := sb.Measure(unbounded).W
	icon.SetText("a much longer icon text")
	if sb.Measure(unbounded).W <= narrow {
		t.Fatal("dynamic icon text ignored")
	}
	d := newTestDrawer(t, 320, 60)
	sb.Layout(sdl.FRect{W: 320, H: 60})
	sb.Draw(d)
	wide := litPixels(t, d, sdl.Rect{W: 320, H: 60})
	icon.SetText("a")
	clearCanvas(d)
	sb.Draw(d)
	if litPixels(t, d, sdl.Rect{W: 320, H: 60}) >= wide {
		t.Fatal("draw did not follow the dynamic text")
	}
}

func TestStatusBarPillFilledWithoutShapeAtlas(t *testing.T) {
	useTestTheme(t)
	d := newTestDrawer(t, 320, 60)
	sb := &StatusBar{Options: StatusBarOptions{Enabled: true, Icons: []StatusBarIcon{{Text: "W"}}}}
	sb.Layout(sdl.FRect{W: 320, H: 60})
	sb.Draw(d)
	area := sdl.Rect{X: 316, Y: 4, W: 3, H: 10}
	if got := litPixels(t, d, area); got != int(area.W*area.H) {
		t.Fatalf("status pill lit %d of %d", got, area.W*area.H)
	}
}
