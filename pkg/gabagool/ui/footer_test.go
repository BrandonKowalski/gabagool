package ui

import (
	"sync/atomic"
	"testing"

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
	drawOnce(t, f)
}

func TestFooterReadsDynamicHelpText(t *testing.T) {
	useTestTheme(t)
	dyn := uatomic.NewString("Go")
	f := &Footer{Items: []FooterHelpItem{{ButtonName: "A", HelpTextDynamic: dyn}}}
	c := Constraints{MaxW: Unbounded, MaxH: Unbounded}
	short := f.Measure(c).W
	dyn.Store("A considerably longer help text")
	if f.Measure(c).W <= short {
		t.Fatal("dynamic help text ignored")
	}
	drawOnce(t, f)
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
