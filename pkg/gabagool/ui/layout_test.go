package ui

import (
	"math"
	"testing"
	"time"

	"github.com/veandco/go-sdl2/sdl"
)

type fixed struct {
	size Size
	got  sdl.FRect
}

func (f *fixed) Measure(c Constraints) Size { return f.size }
func (f *fixed) Layout(r sdl.FRect)         { f.got = r }
func (f *fixed) Update(dt time.Duration)    {}
func (f *fixed) Draw(d *Drawer)             {}

func TestColumnGivesGrowChildRemainingHeight(t *testing.T) {
	a := &fixed{size: Size{W: 50, H: 30}}
	b := &fixed{size: Size{W: 10, H: 5}}
	c := &fixed{size: Size{W: 50, H: 20}}
	col := Column(10, a, Grow(b), c)
	col.Layout(sdl.FRect{X: 5, Y: 7, W: 100, H: 200})
	if a.got != (sdl.FRect{X: 5, Y: 7, W: 100, H: 30}) {
		t.Fatalf("a %+v", a.got)
	}
	if b.got != (sdl.FRect{X: 5, Y: 47, W: 100, H: 130}) {
		t.Fatalf("b %+v", b.got)
	}
	if c.got != (sdl.FRect{X: 5, Y: 187, W: 100, H: 20}) {
		t.Fatalf("c %+v", c.got)
	}
}

func TestColumnMeasureSumsHeights(t *testing.T) {
	col := Column(4, &fixed{size: Size{W: 20, H: 10}}, &fixed{size: Size{W: 30, H: 15}})
	if s := col.Measure(Constraints{MaxW: 100, MaxH: 100}); s != (Size{W: 30, H: 29}) {
		t.Fatalf("%+v", s)
	}
}

func TestRowGivesGrowChildRemainingWidth(t *testing.T) {
	a := &fixed{size: Size{W: 30, H: 10}}
	b := &fixed{size: Size{W: 1, H: 10}}
	row := Row(10, a, Grow(b))
	row.Layout(sdl.FRect{X: 0, Y: 0, W: 100, H: 40})
	if a.got != (sdl.FRect{X: 0, Y: 0, W: 30, H: 40}) {
		t.Fatalf("a %+v", a.got)
	}
	if b.got != (sdl.FRect{X: 40, Y: 0, W: 60, H: 40}) {
		t.Fatalf("b %+v", b.got)
	}
}

func TestSplitAssignsRightFraction(t *testing.T) {
	l := &fixed{}
	r := &fixed{}
	Split(l, r, 0.25).Layout(sdl.FRect{X: 10, Y: 20, W: 200, H: 80})
	if l.got != (sdl.FRect{X: 10, Y: 20, W: 150, H: 80}) {
		t.Fatalf("l %+v", l.got)
	}
	if r.got != (sdl.FRect{X: 160, Y: 20, W: 50, H: 80}) {
		t.Fatalf("r %+v", r.got)
	}
}

func TestInsetShrinksChildRect(t *testing.T) {
	c := &fixed{}
	Inset(Insets{Top: 1, Right: 2, Bottom: 3, Left: 4}, c).Layout(sdl.FRect{X: 10, Y: 10, W: 100, H: 100})
	if c.got != (sdl.FRect{X: 14, Y: 11, W: 94, H: 96}) {
		t.Fatalf("%+v", c.got)
	}
}

func TestInsetMeasureAddsInsets(t *testing.T) {
	c := &fixed{size: Size{W: 10, H: 10}}
	s := Inset(Insets{Top: 1, Right: 2, Bottom: 3, Left: 4}, c).Measure(Constraints{MaxW: Unbounded, MaxH: Unbounded})
	if s != (Size{W: 16, H: 14}) {
		t.Fatalf("%+v", s)
	}
}

func TestLayersGiveEveryChildTheFullRect(t *testing.T) {
	a := &fixed{}
	b := &fixed{}
	r := sdl.FRect{X: 1, Y: 2, W: 3, H: 4}
	Layers(a, b).Layout(r)
	if a.got != r || b.got != r {
		t.Fatalf("%+v %+v", a.got, b.got)
	}
}

func TestSplitWithNilRightGivesLeftFullWidth(t *testing.T) {
	l := &fixed{size: Size{W: 30, H: 40}}
	s := Split(l, nil, 0.25)
	s.Layout(sdl.FRect{X: 10, Y: 20, W: 200, H: 80})
	if l.got != (sdl.FRect{X: 10, Y: 20, W: 200, H: 80}) {
		t.Fatalf("%+v", l.got)
	}
	if got := s.Measure(Constraints{MaxW: Unbounded, MaxH: Unbounded}); got != (Size{W: 30, H: 40}) {
		t.Fatalf("%+v", got)
	}
	s.Update(0)
}

func whole(v float32) bool {
	return v == float32(math.Trunc(float64(v)))
}

func wholeRect(r sdl.FRect) bool {
	return whole(r.X) && whole(r.Y) && whole(r.W) && whole(r.H)
}

var fractionalParent = sdl.FRect{X: 12.5, Y: 7.25, W: 615.375, H: 333.6}

func TestColumnTilesFractionalRectWithWholePixels(t *testing.T) {
	a := &fixed{size: Size{W: 10, H: 20.4}}
	b := &fixed{}
	c := &fixed{}
	d := &fixed{size: Size{W: 10, H: 17.7}}
	Column(0, a, Grow(b), Grow(c), d).Layout(fractionalParent)
	kids := []*fixed{a, b, c, d}
	top := float32(math.Round(float64(fractionalParent.Y)))
	bottom := float32(math.Round(float64(fractionalParent.Y + fractionalParent.H)))
	edge := top
	for i, k := range kids {
		if !wholeRect(k.got) || k.got.Y != edge {
			t.Fatalf("child %d %+v edge %v", i, k.got, edge)
		}
		edge = k.got.Y + k.got.H
	}
	if edge != bottom {
		t.Fatalf("ends at %v want %v", edge, bottom)
	}
}

func TestRowTilesFractionalRectWithWholePixels(t *testing.T) {
	a := &fixed{size: Size{W: 33.3, H: 10}}
	b := &fixed{}
	c := &fixed{}
	d := &fixed{}
	Row(0, a, Grow(b), Grow(c), Grow(d)).Layout(fractionalParent)
	kids := []*fixed{a, b, c, d}
	left := float32(math.Round(float64(fractionalParent.X)))
	right := float32(math.Round(float64(fractionalParent.X + fractionalParent.W)))
	edge := left
	for i, k := range kids {
		if !wholeRect(k.got) || k.got.X != edge {
			t.Fatalf("child %d %+v edge %v", i, k.got, edge)
		}
		edge = k.got.X + k.got.W
	}
	if edge != right {
		t.Fatalf("ends at %v want %v", edge, right)
	}
}

func TestSplitTilesFractionalRectWithWholePixels(t *testing.T) {
	l := &fixed{}
	r := &fixed{}
	Split(l, r, 1.0/3).Layout(fractionalParent)
	if !wholeRect(l.got) || !wholeRect(r.got) {
		t.Fatalf("%+v %+v", l.got, r.got)
	}
	if l.got.X+l.got.W != r.got.X || r.got.X+r.got.W != float32(math.Round(float64(fractionalParent.X+fractionalParent.W))) {
		t.Fatalf("%+v %+v", l.got, r.got)
	}
}

func TestInsetAndLayersGiveWholePixels(t *testing.T) {
	a := &fixed{}
	b := &fixed{}
	Layers(Inset(Insets{Top: 1.5, Right: 2.25, Bottom: 3.5, Left: 4.75}, a), b).Layout(fractionalParent)
	if !wholeRect(a.got) || !wholeRect(b.got) {
		t.Fatalf("%+v %+v", a.got, b.got)
	}
}
