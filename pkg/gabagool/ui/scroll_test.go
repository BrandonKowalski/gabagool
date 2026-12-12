package ui

import (
	"math"
	"testing"
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/veandco/go-sdl2/sdl"
)

type fixedChild struct {
	h    float32
	rect sdl.FRect
	ys   []float32
}

func (f *fixedChild) Measure(c Constraints) Size {
	w := c.MaxW
	if w == Unbounded {
		w = 0
	}
	return Size{W: w, H: f.h}
}

func (f *fixedChild) Layout(r sdl.FRect) {
	f.rect = r
	f.ys = append(f.ys, r.Y)
}

func (f *fixedChild) Update(dt time.Duration) {}

func (f *fixedChild) Draw(d *Drawer) {
	d.FillRect(f.rect, sdl.Color{R: 255, G: 255, B: 255, A: 255})
}

func TestScrollClampsTargetOnLayout(t *testing.T) {
	child := &fixedChild{h: 1000}
	s := &Scroll{Content: child}
	r := sdl.FRect{X: 0, Y: 0, W: 200, H: 300}
	s.Layout(r)
	s.ScrollTo(900)
	s.Layout(r)
	if s.Target() != 700 || s.MaxOffset() != 700 {
		t.Fatalf("target %v max %v", s.Target(), s.MaxOffset())
	}
	child.h = 400
	s.Layout(r)
	if s.Target() != 100 {
		t.Fatalf("target %v", s.Target())
	}
	s.ScrollTo(-50)
	s.Layout(r)
	if s.Target() != 0 {
		t.Fatalf("target %v", s.Target())
	}
}

func TestScrollMeasure(t *testing.T) {
	s := &Scroll{Content: &fixedChild{h: 1000}}
	if got := s.Measure(Constraints{MaxW: 200, MaxH: 300}); got != (Size{W: 200, H: 300}) {
		t.Fatalf("%+v", got)
	}
	if got := s.Measure(Constraints{MaxW: 200, MaxH: Unbounded}); got != (Size{W: 200, H: 1000}) {
		t.Fatalf("%+v", got)
	}
}

func TestScrollStepAndRepeat(t *testing.T) {
	s := &Scroll{Content: &fixedChild{h: 1000}, Step: 50}
	s.Layout(sdl.FRect{W: 200, H: 300})
	down := Event{Button: constants.VirtualButtonDown, Pressed: true}
	if !s.HandleInput(down) || s.Target() != 50 {
		t.Fatalf("target %v", s.Target())
	}
	down.Repeat = true
	if !s.HandleInput(down) || s.Target() != 100 {
		t.Fatalf("target %v", s.Target())
	}
	s.ScrollTo(0)
	if !s.HandleInput(Event{Button: constants.VirtualButtonUp, Pressed: true}) || s.Target() != 0 {
		t.Fatalf("target %v", s.Target())
	}
	if s.HandleInput(Event{Button: constants.VirtualButtonA, Pressed: true}) {
		t.Fatal("A consumed")
	}
	if s.HandleInput(Event{Button: constants.VirtualButtonDown}) {
		t.Fatal("release consumed")
	}
	d := &Scroll{Content: &fixedChild{h: 1000}}
	d.Layout(sdl.FRect{W: 200, H: 300})
	d.HandleInput(Event{Button: constants.VirtualButtonDown, Pressed: true})
	if d.Target() != T().RowHeight {
		t.Fatalf("default step %v", d.Target())
	}
}

func TestScrollEasesAndSnaps(t *testing.T) {
	child := &fixedChild{h: 1000}
	s := &Scroll{Content: child}
	r := sdl.FRect{X: 0, Y: 10, W: 200, H: 300}
	s.Layout(r)
	s.ScrollTo(301)
	s.Layout(r)
	s.Update(T().FollowHalfLife)
	if got := s.Offset(); math.Abs(float64(got-150.5)) > 1 {
		t.Fatalf("offset %v after one half life", got)
	}
	s.Layout(r)
	s.Update(time.Second)
	if s.Offset() != s.Target() {
		t.Fatalf("offset %v target %v", s.Offset(), s.Target())
	}
	s.Layout(r)
	if child.rect.Y != r.Y-301 {
		t.Fatalf("content y %v", child.rect.Y)
	}
	for _, y := range child.ys {
		if y != float32(math.Round(float64(y))) {
			t.Fatalf("content y %v not whole", y)
		}
	}
}

func TestScrollNoScrollbarWhenContentFits(t *testing.T) {
	useTestTheme(t)
	d := newTestDrawer(t, 200, 300)
	gutter := sdl.Rect{X: 200 - int32(scrollGutter()), Y: 0, W: int32(scrollGutter()), H: 300}

	fits := &Scroll{Content: &fixedChild{h: 100}, ShowScrollbar: true}
	fits.Layout(sdl.FRect{W: 200, H: 300})
	if fits.MaxOffset() != 0 {
		t.Fatalf("max %v", fits.MaxOffset())
	}
	fits.Draw(d)
	if n := litPixels(t, d, gutter); n != 0 {
		t.Fatalf("%d lit pixels in gutter", n)
	}

	clearCanvas(d)
	long := &Scroll{Content: &fixedChild{h: 1000}, ShowScrollbar: true}
	long.Layout(sdl.FRect{W: 200, H: 300})
	long.Draw(d)
	if n := litPixels(t, d, gutter); n == 0 {
		t.Fatal("no scrollbar drawn")
	}
}

func TestScrollClipsContent(t *testing.T) {
	d := newTestDrawer(t, 200, 400)
	s := &Scroll{Content: &fixedChild{h: 1000}}
	s.Layout(sdl.FRect{X: 0, Y: 50, W: 200, H: 300})
	s.Draw(d)
	if n := litPixels(t, d, sdl.Rect{X: 0, Y: 0, W: 200, H: 50}); n != 0 {
		t.Fatalf("%d lit pixels above", n)
	}
	if n := litPixels(t, d, sdl.Rect{X: 0, Y: 350, W: 200, H: 50}); n != 0 {
		t.Fatalf("%d lit pixels below", n)
	}
}
