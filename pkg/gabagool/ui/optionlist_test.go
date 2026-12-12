package ui

import (
	"testing"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
)

func newTestOptionList(t *testing.T, n int, h float32) *OptionList {
	t.Helper()
	useScaledTokens(t, 1024)
	o := NewOptionList(internal.LoadTestFont(18))
	for i := 0; i < n; i++ {
		o.Rows = append(o.Rows, OptionRow{Label: "Label", Value: "Value"})
	}
	o.Layout(sdl.FRect{W: 600, H: h})
	return o
}

func TestOptionListPageSize(t *testing.T) {
	o := newTestOptionList(t, 10, 0)
	rh := T().RowHeight
	o.Layout(sdl.FRect{W: 600, H: 5.5 * rh})
	if got := o.PageSize(); got != 5 {
		t.Fatalf("page size %d", got)
	}
	o.Layout(sdl.FRect{W: 600, H: rh - 1})
	if got := o.PageSize(); got != 1 {
		t.Fatalf("page size %d", got)
	}
}

func TestOptionListSplit(t *testing.T) {
	cases := []struct{ contentW, gap, labelW, valueW, wantL, wantV float32 }{
		{500, 20, 100, 100, 100, 380},
		{500, 20, 400, 100, 380, 125},
		{500, 20, 100, 400, 100, 380},
		{500, 20, 400, 400, 240, 240},
	}
	for _, c := range cases {
		l, v := splitWidths(c.contentW, c.gap, c.labelW, c.valueW)
		if l != c.wantL || v != c.wantV {
			t.Fatalf("%v: got %v %v", c, l, v)
		}
	}
}

func TestOptionListSnapsOnWrap(t *testing.T) {
	rh := T().RowHeight
	o := newTestOptionList(t, 10, 0)
	o.Layout(sdl.FRect{W: 600, H: 5 * rh})
	o.Focused, o.First = 9, 5
	o.Update(frame)
	o.Focused, o.First = 0, 0
	o.Update(frame)
	if o.pillY != 0 || o.offset != 0 {
		t.Fatalf("pill %v offset %v", o.pillY, o.offset)
	}
}

func TestOptionListFollowsOnStep(t *testing.T) {
	rh := T().RowHeight
	o := newTestOptionList(t, 10, 0)
	o.Layout(sdl.FRect{W: 600, H: 5 * rh})
	o.Focused = 0
	o.Update(frame)
	o.Focused = 1
	o.Update(frame)
	if !(o.pillY > 0 && o.pillY < rh) {
		t.Fatalf("pill %v", o.pillY)
	}
}

func TestOptionListNoFocus(t *testing.T) {
	rh := T().RowHeight
	o := newTestOptionList(t, 3, 0)
	o.Layout(sdl.FRect{W: 600, H: 5 * rh})
	d := newTestDrawer(t, 600, int32(5*rh))
	for _, f := range []int{-1, 7} {
		o.Focused = f
		o.Update(frame)
		o.Draw(d)
		if p := o.pillRect(); p.W != 0 {
			t.Fatalf("focused %d pill %v", f, p)
		}
	}
}
