package ui

import (
	"sync/atomic"
	"testing"

	"github.com/veandco/go-sdl2/sdl"
	uatomic "go.uber.org/atomic"
)

func TestFooterHidesItemsWithShowFalse(t *testing.T) {
	useTestTheme(t)
	hidden := &atomic.Bool{}
	shown := &atomic.Bool{}
	shown.Store(true)
	f := &Footer{Items: []FooterHelpItem{
		{ButtonName: "A", HelpText: "Select", Show: shown},
		{ButtonName: "B", HelpText: "Back", Show: hidden},
		{ButtonName: "X", HelpText: "Other"},
	}}
	if got := len(f.visibleItems()); got != 2 {
		t.Fatalf("visible %d", got)
	}
	hidden.Store(true)
	if got := len(f.visibleItems()); got != 3 {
		t.Fatalf("visible %d", got)
	}
}

func TestFooterDrawFollowsShow(t *testing.T) {
	useTestTheme(t)
	show := &atomic.Bool{}
	show.Store(true)
	f := &Footer{Items: []FooterHelpItem{
		{ButtonName: "A", HelpText: "Select"},
		{ButtonName: "B", HelpText: "Back", Show: show},
	}}
	d := newTestDrawer(t, 320, 60)
	f.Layout(sdl.FRect{W: 320, H: 60})
	f.Draw(d)
	right := sdl.Rect{X: 160, Y: 0, W: 160, H: 60}
	if litPixels(t, d, right) == 0 {
		t.Fatal("shown item not drawn")
	}
	show.Store(false)
	clearCanvas(d)
	f.Draw(d)
	if litPixels(t, d, right) != 0 {
		t.Fatal("hidden item still drawn")
	}
	if litPixels(t, d, sdl.Rect{W: 160, H: 60}) == 0 {
		t.Fatal("remaining item not drawn")
	}
}

func TestFooterReadsDynamicHelpText(t *testing.T) {
	useTestTheme(t)
	dyn := uatomic.NewString("Go")
	f := &Footer{Items: []FooterHelpItem{{ButtonName: "A", HelpTextDynamic: dyn}}}
	c := Constraints{MaxW: Unbounded, MaxH: Unbounded}
	short := f.Measure(c).W
	d := newTestDrawer(t, 320, 60)
	f.Layout(sdl.FRect{W: 320, H: 60})
	f.Draw(d)
	narrow := litPixels(t, d, sdl.Rect{W: 320, H: 60})
	dyn.Store("A considerably longer help text")
	if f.Measure(c).W <= short {
		t.Fatal("dynamic help text ignored")
	}
	clearCanvas(d)
	f.Draw(d)
	if litPixels(t, d, sdl.Rect{W: 320, H: 60}) <= narrow {
		t.Fatal("draw did not follow the dynamic help text")
	}
}

func TestFooterSplitMatchesLegacyCounts(t *testing.T) {
	f := &Footer{}
	items := make([]FooterHelpItem, 5)
	left, right := f.split(items)
	if len(left) != 2 || len(right) != 2 {
		t.Fatalf("left %d right %d", len(left), len(right))
	}
	items[3].Group = FooterGroupRight
	left, right = f.split(items)
	if len(left) != 4 || len(right) != 1 {
		t.Fatalf("explicit left %d right %d", len(left), len(right))
	}
}

func TestFooterPillsFilledWithoutShapeAtlas(t *testing.T) {
	useTestTheme(t)
	f := &Footer{Items: []FooterHelpItem{{ButtonName: "A", HelpText: "Select"}}}
	d := newTestDrawer(t, 320, 60)
	f.Layout(sdl.FRect{W: 320, H: 60})
	f.Draw(d)
	area := sdl.Rect{X: 2, Y: 20, W: 6, H: 20}
	if got := litPixels(t, d, area); got != int(area.W*area.H) {
		t.Fatalf("group pill lit %d of %d", got, area.W*area.H)
	}
}
