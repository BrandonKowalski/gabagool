package gabagool

import (
	"fmt"
	"testing"
	"unsafe"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

type inkBand struct {
	top, bottom, left int
}

func renderBands(t *testing.T, root ui.Component, w, h int32, minX int) []inkBand {
	t.Helper()
	surface, err := sdl.CreateRGBSurfaceWithFormat(0, w, h, 32, uint32(sdl.PIXELFORMAT_RGBA32))
	if err != nil {
		t.Fatal(err)
	}
	defer surface.Free()
	r, err := sdl.CreateSoftwareRenderer(surface)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Destroy()
	t.Cleanup(internal.ResetTextCache)
	r.SetDrawColor(0, 0, 0, 255)
	r.Clear()
	r.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
	root.Layout(sdl.FRect{W: float32(w), H: float32(h)})
	root.Update(0)
	root.Draw(internal.NewDrawer(r))
	buf := make([]byte, int(w*h)*4)
	if err := r.ReadPixels(&sdl.Rect{W: w, H: h}, uint32(sdl.PIXELFORMAT_RGBA32), unsafe.Pointer(&buf[0]), int(w)*4); err != nil {
		t.Fatal(err)
	}
	var bands []inkBand
	open := false
	for y := 0; y < int(h); y++ {
		left := -1
		for x := minX; x < int(w); x++ {
			i := (y*int(w) + x) * 4
			if buf[i] > 200 && buf[i+1] > 200 && buf[i+2] > 200 {
				left = x
				break
			}
		}
		switch {
		case left >= 0 && !open:
			bands = append(bands, inkBand{top: y, bottom: y, left: left})
			open = true
		case left >= 0:
			b := &bands[len(bands)-1]
			b.bottom = y
			b.left = min(b.left, left)
		default:
			open = false
		}
	}
	return bands
}

func assertTitleOverRowText(t *testing.T, bands []inkBand) {
	t.Helper()
	if len(bands) < 3 {
		t.Fatalf("expected title, selected row and a plain row, got %+v", bands)
	}
	title, plain := bands[0].left, bands[2].left
	if d := title - plain; d > 3 || d < -3 {
		t.Fatalf("title ink starts at x=%d, row text at x=%d", title, plain)
	}
}

func TestListTitleAlignsWithRowText(t *testing.T) {
	useTestUI(t)
	for _, size := range [][2]int32{{640, 480}, {1024, 768}, {1280, 720}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			opts := DefaultListOptions("Heading", []MenuItem{{Text: "Hat"}, {Text: "Hello"}, {Text: "Hold"}})
			s := NewListScreen(opts)
			assertTitleOverRowText(t, renderBands(t, s.Root(), size[0], size[1], 0))
		})
	}
}

func TestOptionsListTitleAlignsWithRowText(t *testing.T) {
	useTestUI(t)
	items := []ItemWithOptions{
		{Item: MenuItem{Text: "Hat"}, Options: onOff()},
		{Item: MenuItem{Text: "Hello"}, Options: onOff()},
		{Item: MenuItem{Text: "Hold"}, Options: onOff()},
	}
	s := NewOptionsListScreen("Heading", OptionListSettings{}, items)
	assertTitleOverRowText(t, renderBands(t, s.Root(), 1024, 768, 0))
}

func TestGraphListTitleAlignsWithRowText(t *testing.T) {
	useTestUI(t)
	rows := []GraphRow{{ID: 3, ParentID: 2, Text: "Hat"}, {ID: 2, ParentID: 1, Text: "Hello"}, {ID: 1, Text: "Hold"}}
	s := newGraphListScreen(DefaultGraphListOptions("Heading", rows, 2))
	root := s.Root()
	root.Layout(sdl.FRect{W: 1024, H: 768})
	gutterEnd := int(s.gutter.rect.X + s.gutter.rect.W)
	assertTitleOverRowText(t, renderBands(t, root, 1024, 768, gutterEnd))
}
