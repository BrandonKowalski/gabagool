package ui

import (
	"math"
	"testing"
	"time"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
)

func TestTextFieldRunesNotBytes(t *testing.T) {
	f := NewTextField(internal.LoadTestFont(18), "a€b")
	if f.Cursor() != 3 {
		t.Fatalf("cursor %d", f.Cursor())
	}
	f.MoveCursor(-1)
	f.Backspace()
	if f.Text() != "ab" || f.Cursor() != 1 {
		t.Fatalf("got %q cursor %d", f.Text(), f.Cursor())
	}
	f.Insert("ü")
	if f.Text() != "aüb" || f.Cursor() != 2 {
		t.Fatalf("got %q cursor %d", f.Text(), f.Cursor())
	}
}

func TestTextFieldCursorClamps(t *testing.T) {
	f := NewTextField(internal.LoadTestFont(18), "abc")
	f.MoveCursor(10)
	if f.Cursor() != 3 {
		t.Fatalf("cursor %d", f.Cursor())
	}
	f.MoveCursor(-10)
	if f.Cursor() != 0 {
		t.Fatalf("cursor %d", f.Cursor())
	}
	f.Backspace()
	if f.Text() != "abc" || f.Cursor() != 0 {
		t.Fatalf("got %q cursor %d", f.Text(), f.Cursor())
	}
}

func TestTextFieldScrollsToCursor(t *testing.T) {
	useTestTheme(t)
	f := NewTextField(internal.LoadTestFont(18), "A long line of text that is far wider than the field")
	r := sdl.FRect{X: 40, Y: 10, W: 200, H: 50}
	f.Layout(r)
	c := f.cursorRect()
	if c.X < r.X || c.X+c.W > r.X+r.W {
		t.Fatalf("cursor %+v outside field %+v", c, r)
	}
	if f.scroll <= 0 {
		t.Fatalf("scroll %v", f.scroll)
	}
	f.MoveCursor(-f.Cursor())
	f.Layout(r)
	if f.scroll != 0 {
		t.Fatalf("scroll %v", f.scroll)
	}
	c = f.cursorRect()
	if c.X < r.X || c.X+c.W > r.X+r.W {
		t.Fatalf("cursor %+v outside field %+v", c, r)
	}
}

func TestTextFieldBlink(t *testing.T) {
	f := NewTextField(internal.LoadTestFont(18), "x")
	if !f.cursorVisible() {
		t.Fatal("cursor hidden at start")
	}
	f.Update(500 * time.Millisecond)
	if f.cursorVisible() {
		t.Fatal("cursor still visible after blink rate")
	}
	f.Insert("y")
	if !f.cursorVisible() {
		t.Fatal("cursor hidden after insert")
	}
	f.Update(499 * time.Millisecond)
	if !f.cursorVisible() {
		t.Fatal("blink did not restart")
	}
}

func TestTextFieldWholePixels(t *testing.T) {
	useTestTheme(t)
	f := NewTextField(internal.LoadTestFont(18), "Hello")
	f.Layout(sdl.FRect{X: 10.4, Y: 20.6, W: 300.3, H: 49.5})
	for name, v := range map[string]float32{
		"cursor X": f.cursorRect().X,
		"cursor Y": f.cursorRect().Y,
		"cursor W": f.cursorRect().W,
		"cursor H": f.cursorRect().H,
		"text X":   f.textRect().X,
		"text Y":   f.textRect().Y,
	} {
		if v != float32(math.Round(float64(v))) {
			t.Fatalf("%s %v is fractional", name, v)
		}
	}
}

func TestTextFieldDrawsAndFreesTexture(t *testing.T) {
	useTestTheme(t)
	d := newTestDrawer(t, 320, 80)
	f := NewTextField(internal.LoadTestFont(18), "Hello")
	f.Layout(sdl.FRect{X: 10, Y: 10, W: 300, H: 50})
	f.Draw(d)
	if f.tex == nil {
		t.Fatal("no text texture")
	}
	tex := f.tex
	f.Draw(d)
	if f.tex != tex {
		t.Fatal("texture recreated without a text change")
	}
	if litPixels(t, d, sdl.Rect{X: 10, Y: 10, W: 300, H: 50}) == 0 {
		t.Fatal("nothing drawn")
	}
	f.Close()
	if f.tex != nil {
		t.Fatal("texture not freed")
	}
}

func TestTextFieldDoesNotRetryAFailedRender(t *testing.T) {
	useTestTheme(t)
	d := newTestDrawer(t, 320, 80)
	f := NewTextField(internal.LoadTestFont(18), "\x00")
	f.Layout(sdl.FRect{X: 10, Y: 10, W: 300, H: 50})
	f.Draw(d)
	if f.tex != nil {
		t.Skip("renderer rendered the text")
	}
	if f.renders != 1 {
		t.Fatalf("first frame rendered %d times", f.renders)
	}
	f.Draw(d)
	f.Draw(d)
	if f.renders != 1 {
		t.Fatalf("failed render retried, %d attempts", f.renders)
	}
	f.Backspace()
	f.Insert("x")
	f.Draw(d)
	if f.tex == nil || f.renders != 2 {
		t.Fatalf("text change did not retry, %d attempts", f.renders)
	}
	f.Close()
}

func TestTextFieldCloseTwice(t *testing.T) {
	useTestTheme(t)
	d := newTestDrawer(t, 320, 80)
	f := NewTextField(internal.LoadTestFont(18), "Hello")
	f.Layout(sdl.FRect{X: 10, Y: 10, W: 300, H: 50})
	f.Draw(d)
	f.Close()
	f.Close()
	if f.tex != nil {
		t.Fatal("texture kept")
	}
}
