package ui

import (
	"math"
	"testing"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
)

func TestProgressBarFill(t *testing.T) {
	cases := []struct {
		name string
		v    func() float64
		want float32
	}{
		{"half", func() float64 { return 0.5 }, 151},
		{"negative", func() float64 { return -1 }, 0},
		{"over", func() float64 { return 2 }, 301},
		{"nan", func() float64 { return math.NaN() }, 0},
		{"nil", nil, 0},
	}
	for _, c := range cases {
		p := &ProgressBar{Value: c.v}
		if got := p.fillWidth(301); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}

func TestProgressBarPercent(t *testing.T) {
	p := &ProgressBar{Value: func() float64 { return 0.256 }}
	if got := p.percentText(); got != "26%" {
		t.Fatalf("got %q", got)
	}
	if got := (&ProgressBar{}).percentText(); got != "0%" {
		t.Fatalf("got %q", got)
	}
}

func TestProgressBarMeasure(t *testing.T) {
	p := &ProgressBar{}
	got := p.Measure(Constraints{MaxW: 300, MaxH: Unbounded})
	if got.H != T().RowHeight || got.W != 300 {
		t.Fatalf("got %+v", got)
	}
	if got := p.Measure(Constraints{MaxW: Unbounded, MaxH: Unbounded}); got.W != 0 {
		t.Fatalf("unbounded width %v", got.W)
	}
}

func TestProgressBarDraws(t *testing.T) {
	useTestTheme(t)
	d := newTestDrawer(t, 400, 80)
	p := &ProgressBar{Value: func() float64 { return 0.5 }, Font: internal.LoadTestFont(18), ShowPercent: true}
	p.Layout(sdl.FRect{X: 20, Y: 10, W: 360, H: 60})
	p.Draw(d)
	if litPixels(t, d, sdl.Rect{X: 20, Y: 10, W: 180, H: 60}) == 0 {
		t.Fatal("fill not drawn")
	}
	if litPixels(t, d, sdl.Rect{X: 0, Y: 0, W: 400, H: 10}) != 0 {
		t.Fatal("drew outside rect")
	}
}
