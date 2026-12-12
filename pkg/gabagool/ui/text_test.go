package ui

import (
	"reflect"
	"testing"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
)

func testCharWidth(t *testing.T) float32 {
	t.Helper()
	w, _ := sizeText(internal.LoadTestFont(18), "M")
	if w <= 0 {
		t.Fatal("no glyph width")
	}
	return w
}

func TestTextWrapsAtWords(t *testing.T) {
	cw := testCharWidth(t)
	tx := NewText("aaaa bbbb cccc", internal.LoadTestFont(18), white)
	got := tx.Lines(9 * cw)
	if want := []string{"aaaa bbbb", "cccc"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestTextBreaksLongWords(t *testing.T) {
	cw := testCharWidth(t)
	font := internal.LoadTestFont(18)
	got := NewText("abcdefghijkl", font, white).Lines(5 * cw)
	if want := []string{"abcde", "fghij", "kl"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
	got = NewText("ab", font, white).Lines(cw / 2)
	if want := []string{"a", "b"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestTextNewlines(t *testing.T) {
	cw := testCharWidth(t)
	font := internal.LoadTestFont(18)
	tx := NewText("a\r\n\r\nb\rc", font, white)
	got := tx.Lines(100 * cw)
	if want := []string{"a", "", "b", "c"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
	size := tx.Measure(Constraints{MaxW: 100 * cw, MaxH: Unbounded})
	if size.H != 4*float32(font.Height()) {
		t.Fatalf("height %v", size.H)
	}
}

func TestTextMeasure(t *testing.T) {
	cw := testCharWidth(t)
	font := internal.LoadTestFont(18)
	lh := float32(font.Height())
	tx := NewText("aaaa bbbb cccc", font, white)
	tx.MaxWidth = 5 * cw
	size := tx.Measure(Constraints{MaxW: 100 * cw, MaxH: Unbounded})
	if size.W > 5*cw || size.H != 3*lh {
		t.Fatalf("capped by MaxWidth: %+v", size)
	}
	if got := tx.Lines(5 * cw); !reflect.DeepEqual(got, []string{"aaaa", "bbbb", "cccc"}) {
		t.Fatalf("lines %q", got)
	}

	tx.MaxWidth = 0
	size = tx.Measure(Constraints{MaxW: Unbounded, MaxH: Unbounded})
	if size.H != lh || size.W != 14*cw {
		t.Fatalf("unbounded wrapped: %+v", size)
	}
	size = tx.Measure(Constraints{MaxW: 100 * cw, MaxH: Unbounded})
	if size.H != lh {
		t.Fatalf("zero MaxWidth wrapped: %+v", size)
	}
	if size.W != float32(int32(size.W)) || size.H != float32(int32(size.H)) {
		t.Fatalf("fractional size %+v", size)
	}
	if got := NewText("", font, white).Measure(Constraints{MaxW: 100, MaxH: 100}); got != (Size{}) {
		t.Fatalf("empty text measured %+v", got)
	}
}

func TestTextWrapIsCached(t *testing.T) {
	cw := testCharWidth(t)
	tx := NewText("aaaa bbbb cccc", internal.LoadTestFont(18), white)
	tx.Measure(Constraints{MaxW: 9 * cw, MaxH: Unbounded})
	a := tx.Lines(9 * cw)
	tx.Measure(Constraints{MaxW: 9 * cw, MaxH: Unbounded})
	b := tx.Lines(9 * cw)
	if &a[0] != &b[0] {
		t.Fatal("wrap recomputed for the same text, font and width")
	}
	tx.Text = "aaaa bbbb"
	if c := tx.Lines(9 * cw); len(c) != 1 {
		t.Fatalf("stale cache %q", c)
	}
}

func TestTextDrawsInsideItsRect(t *testing.T) {
	d := newTestDrawer(t, 200, 100)
	tx := NewText("hello world", internal.LoadTestFont(18), white)
	tx.Layout(sdl.FRect{X: 20, Y: 10, W: 160, H: 80})
	tx.Draw(d)
	if litPixels(t, d, sdl.Rect{X: 20, Y: 10, W: 160, H: 80}) == 0 {
		t.Fatal("nothing drawn")
	}
	if tx.Bounds() != (sdl.FRect{X: 20, Y: 10, W: 160, H: 80}) {
		t.Fatalf("bounds %+v", tx.Bounds())
	}
}
