package gabagool

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

func sectionHeight(c ui.Component, w float32) float32 {
	return c.Measure(ui.Constraints{MaxW: w, MaxH: ui.Unbounded}).H
}

func headerOnlyHeight(title string) float32 {
	if title == "" {
		return 1
	}
	return float32(internal.Fonts.MediumFont.Height()) + ui.T().SpaceS + 1
}

func writeTestPNG(t *testing.T, w, h int) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "img.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range m.Pix {
		m.Pix[i] = 200
	}
	m.Set(0, 0, color.RGBA{R: 255, A: 255})
	if err := png.Encode(f, m); err != nil {
		t.Fatal(err)
	}
	return path
}

func isWhole(r sdl.FRect) bool {
	for _, v := range []float32{r.X, r.Y, r.W, r.H} {
		if v != float32(int32(v)) {
			return false
		}
	}
	return true
}

func TestInfoSectionShowsValueWithoutLabel(t *testing.T) {
	useTestUI(t)
	opts := DefaultInfoScreenOptions()
	empty := buildSection(NewInfoSection("Info", nil), opts, 320, 240)
	withValue := buildSection(NewInfoSection("Info", []MetadataItem{{Label: "", Value: "v"}}), opts, 320, 240)
	if got, base := sectionHeight(withValue, 600), sectionHeight(empty, 600); got <= base {
		t.Fatalf("value-only item height %v not above empty %v", got, base)
	}
	if got, want := sectionHeight(empty, 600), headerOnlyHeight("Info"); got != want {
		t.Fatalf("empty info height %v, want %v", got, want)
	}
}

func TestInfoLongLabelKeepsHalfForValue(t *testing.T) {
	useTestUI(t)
	opts := DefaultInfoScreenOptions()
	long := strings.Repeat("Very long metadata label ", 20)
	short := buildSection(NewInfoSection("Info", []MetadataItem{{Label: "Size", Value: "12 MB"}}), opts, 320, 240)
	wide := buildSection(NewInfoSection("Info", []MetadataItem{{Label: long, Value: "12 MB"}}), opts, 320, 240).(*infoSection)
	const w = 600
	if got, want := sectionHeight(wide, w), sectionHeight(short, w); got != want {
		t.Fatalf("long label row height %v, want %v", got, want)
	}
	wide.Layout(sdl.FRect{W: w, H: sectionHeight(wide, w)})
	r := wide.rows[0]
	if vw := r.valueWidth(w, r.labelWidth(w)); vw < w/2 {
		t.Fatalf("value width %v under half of %v", vw, w)
	}
}

func TestTableHeaderGrowsWhenWrapped(t *testing.T) {
	useTestUI(t)
	tk := ui.T()
	long := strings.Repeat("Header words ", 12)
	sec := NewTableSection("Table", []string{long, "B"}, []TableRow{{Cells: []string{"a", strings.Repeat("cell text ", 20)}}}, TableGridFull)
	c := buildSection(sec, DefaultInfoScreenOptions(), 320, 240)
	h := sectionHeight(c, 640)
	c.Layout(sdl.FRect{W: 640, H: h})
	tbl := c.(*tableSection)
	oneLine := float32(internal.Fonts.SmallFont.Height()) + 2*tk.SpaceM
	if tbl.headerRect.H <= oneLine {
		t.Fatalf("header height %v not above one line %v", tbl.headerRect.H, oneLine)
	}
	if len(tbl.rowRects) != 1 {
		t.Fatalf("rows %d", len(tbl.rowRects))
	}
	if tbl.rowRects[0].Y < tbl.headerRect.Y+tbl.headerRect.H {
		t.Fatalf("first row at %v overlaps header ending %v", tbl.rowRects[0].Y, tbl.headerRect.Y+tbl.headerRect.H)
	}
	for _, r := range append([]sdl.FRect{tbl.headerRect}, tbl.rowRects...) {
		if !isWhole(r) {
			t.Fatalf("rect %+v not whole pixels", r)
		}
	}
}

func TestTableNoRowsDrawsNothing(t *testing.T) {
	useTestUI(t)
	c := buildSection(NewTableSection("Table", []string{"A", "B"}, nil, TableGridFull), DefaultInfoScreenOptions(), 320, 240)
	if got, want := sectionHeight(c, 640), headerOnlyHeight("Table"); got != want {
		t.Fatalf("height %v, want %v", got, want)
	}
}

func dropdownOptions() []DropdownOption {
	return []DropdownOption{{Label: "Zero", Value: "0"}, {Label: "One", Value: "1"}, {Label: "Two", Value: "2"}}
}

func press(b constants.VirtualButton) ui.Event {
	return ui.Event{Button: b, Pressed: true}
}

func TestDropdownSelectAndCancel(t *testing.T) {
	useTestUI(t)
	var changed []DropdownOption
	sec := NewDropdownSection("Pick", "pick", dropdownOptions(), 0)
	sec.OnChange = func(o DropdownOption) { changed = append(changed, o) }
	d := buildSection(sec, DefaultInfoScreenOptions(), 320, 240).(*dropdownSection)

	if d.HandleInput(press(constants.VirtualButtonDown)) {
		t.Fatal("collapsed dropdown consumed Down")
	}
	d.open()
	if !d.expanded {
		t.Fatal("open did not expand")
	}
	d.HandleInput(press(constants.VirtualButtonDown))
	d.HandleInput(press(constants.VirtualButtonDown))
	if !d.HandleInput(press(constants.VirtualButtonDown)) || d.highlighted != 2 {
		t.Fatalf("Down past the end gave highlight %d", d.highlighted)
	}
	if !d.HandleInput(press(constants.VirtualButtonA)) {
		t.Fatal("A not consumed")
	}
	if d.expanded {
		t.Fatal("A did not collapse")
	}
	if len(changed) != 1 || changed[0].Value != "2" {
		t.Fatalf("onChange calls %+v", changed)
	}
	sel, ok := d.selection()
	if !ok || sel.Index != 2 || sel.ID != "pick" || sel.Option.Value != "2" {
		t.Fatalf("selection %+v %v", sel, ok)
	}

	d.open()
	if d.highlighted != 2 {
		t.Fatalf("open highlight %d", d.highlighted)
	}
	if !d.HandleInput(press(constants.VirtualButtonUp)) || d.highlighted != 1 {
		t.Fatalf("Up gave %d", d.highlighted)
	}
	if !d.HandleInput(ui.Event{Button: constants.VirtualButtonDown, Pressed: true, Repeat: true}) {
		t.Fatal("Down repeat not consumed")
	}
	if d.highlighted != 1 {
		t.Fatalf("Down repeat moved highlight to %d", d.highlighted)
	}
	if d.HandleInput(press(constants.VirtualButtonStart)) {
		t.Fatal("Start consumed")
	}
	if !d.HandleInput(press(constants.VirtualButtonB)) {
		t.Fatal("B not consumed")
	}
	if d.expanded || d.highlighted != 2 {
		t.Fatalf("B left expanded=%v highlight=%d", d.expanded, d.highlighted)
	}
	if sel, _ := d.selection(); sel.Index != 2 {
		t.Fatalf("B changed selection to %d", sel.Index)
	}
	if len(changed) != 1 {
		t.Fatalf("B called onChange: %+v", changed)
	}

	d.open()
	d.HandleInput(press(constants.VirtualButtonA))
	if len(changed) != 2 {
		t.Fatalf("unchanged A did not call onChange: %+v", changed)
	}
}

func TestDropdownMeasuresRows(t *testing.T) {
	useTestUI(t)
	tk := ui.T()
	d := buildSection(NewDropdownSection("Pick", "pick", dropdownOptions(), 1), DefaultInfoScreenOptions(), 320, 240).(*dropdownSection)
	base := headerOnlyHeight("Pick") + tk.SpaceS + tk.SpaceM
	if got := sectionHeight(d, 600); got != base+tk.RowHeight {
		t.Fatalf("collapsed height %v, want %v", got, base+tk.RowHeight)
	}
	d.open()
	h := sectionHeight(d, 600)
	if h != base+3*tk.RowHeight {
		t.Fatalf("expanded height %v, want %v", h, base+3*tk.RowHeight)
	}
	d.Layout(sdl.FRect{X: 20, Y: 30, W: 600, H: h})
	if b := d.Bounds(); b.H != 3*tk.RowHeight || b.W != 600 || !isWhole(b) {
		t.Fatalf("expanded bounds %+v", b)
	}
}

func TestDropdownWithoutIDOrOptions(t *testing.T) {
	useTestUI(t)
	opts := DefaultInfoScreenOptions()
	for name, sec := range map[string]Section{
		"no id":      NewDropdownSection("Pick", "", dropdownOptions(), 0),
		"no options": NewDropdownSection("Pick", "pick", nil, 0),
	} {
		d := buildSection(sec, opts, 320, 240).(*dropdownSection)
		if got, want := sectionHeight(d, 600), headerOnlyHeight("Pick"); got != want {
			t.Fatalf("%s: height %v, want %v", name, got, want)
		}
		if _, ok := d.selection(); ok {
			t.Fatalf("%s: selection reported", name)
		}
		d.open()
		if d.expanded {
			t.Fatalf("%s: opened", name)
		}
	}
}

func testViews(t *testing.T, n int) []*imageView {
	t.Helper()
	var views []*imageView
	for i := 0; i < n; i++ {
		tex, err := internal.GetWindow().Renderer.CreateTexture(sdl.PIXELFORMAT_RGBA8888, sdl.TEXTUREACCESS_STATIC, 40, 20)
		if err != nil {
			t.Fatalf("no texture: %v", err)
		}
		views = append(views, &imageView{tex: tex, w: 40, h: 20, maxW: 400, maxH: 400})
	}
	return views
}

func TestSlideshowWrapsAndIgnoresSingle(t *testing.T) {
	useRunWindow(t)
	opts := DefaultInfoScreenOptions()
	sec := NewSlideshowSection("Shots", nil, 400, 400)

	three := newSlideshowSection(sec, opts, testViews(t, 3))
	defer three.Close()
	if !three.step(-1) || three.index != 2 {
		t.Fatalf("step(-1) from 0 gave %d", three.index)
	}
	if !three.step(1) || three.index != 0 {
		t.Fatalf("step(1) from 2 gave %d", three.index)
	}
	h := sectionHeight(three, 600)
	three.Layout(sdl.FRect{X: 20, Y: 10, W: 600, H: h})
	b := three.Bounds()
	if b.W != 40 || b.H != 20 || b.X != 20+280 || !isWhole(b) {
		t.Fatalf("slideshow bounds %+v", b)
	}
	d := internal.NewDrawer(internal.GetWindow().Renderer)
	three.Draw(d)

	one := newSlideshowSection(sec, opts, testViews(t, 1))
	defer one.Close()
	if !one.step(1) || one.index != 0 {
		t.Fatalf("single step gave %d", one.index)
	}
	if sectionHeight(one, 600) >= h {
		t.Fatal("single slideshow should have no indicator row")
	}

	missing := buildSection(NewSlideshowSection("Shots", []string{filepath.Join(t.TempDir(), "none.png")}, 400, 400), opts, 320, 240)
	if _, ok := missing.(*slideshowSection); ok {
		t.Fatal("slideshow with no loaded images is a slideshow target")
	}
	if got, want := sectionHeight(missing, 600), headerOnlyHeight("Shots"); got != want {
		t.Fatalf("missing slideshow height %v, want %v", got, want)
	}
}

func TestImageShrinksOnly(t *testing.T) {
	useRunWindow(t)
	opts := DefaultInfoScreenOptions()
	for _, tc := range []struct {
		w, h         int
		align        constants.TextAlign
		wantW, wantH float32
		wantX        float32
	}{
		{100, 50, constants.TextAlignLeft, 100, 50, 20},
		{800, 400, constants.TextAlignCenter, 400, 200, 20 + 100},
		{100, 50, constants.TextAlignRight, 100, 50, 20 + 500},
	} {
		path := writeTestPNG(t, tc.w, tc.h)
		c := buildSection(NewImageSection("Img", path, 400, 400, tc.align), opts, 320, 240)
		s, ok := c.(*imageSection)
		if !ok {
			t.Fatalf("%dx%d did not load", tc.w, tc.h)
		}
		h := sectionHeight(s, 600)
		s.Layout(sdl.FRect{X: 20, Y: 15, W: 600, H: h})
		r := s.view.rect
		if r.W != tc.wantW || r.H != tc.wantH || r.X != tc.wantX || !isWhole(r) {
			t.Fatalf("%dx%d laid out %+v", tc.w, tc.h, r)
		}
		s.Draw(internal.NewDrawer(internal.GetWindow().Renderer))
		s.Close()
		if s.view.tex != nil {
			t.Fatal("Close kept the texture")
		}
	}
	missing := buildSection(NewImageSection("Img", "", 400, 400, constants.TextAlignLeft), opts, 320, 240)
	if got, want := sectionHeight(missing, 600), headerOnlyHeight("Img"); got != want {
		t.Fatalf("missing image height %v, want %v", got, want)
	}
}

func TestEmptySectionsDrawWithoutPanic(t *testing.T) {
	useRunWindow(t)
	opts := DefaultInfoScreenOptions()
	d := internal.NewDrawer(internal.GetWindow().Renderer)
	for _, sec := range []Section{
		{},
		NewInfoSection("", []MetadataItem{{Label: "L", Value: ""}, {Label: "", Value: ""}, {Label: "K", Value: strings.Repeat("long value ", 30)}}),
		NewDescriptionSection("D", ""),
		NewDescriptionSection("D", strings.Repeat("words ", 80)),
		NewTableSection("T", nil, []TableRow{{Cells: []string{"a", "", "c"}}, {Cells: []string{"x"}}}, TableGridAlternatingRows),
		NewTableSection("T", []string{"A"}, []TableRow{{}}, TableGridRowDividers),
		NewDropdownSection("P", "p", dropdownOptions(), 7),
		{Type: 99, Title: "Unknown"},
	} {
		c := buildSection(sec, opts, 320, 240)
		h := sectionHeight(c, 600)
		c.Layout(sdl.FRect{X: 20, Y: 0, W: 600, H: h})
		c.Update(0)
		c.Draw(d)
		if dd, ok := c.(*dropdownSection); ok {
			dd.open()
			h = sectionHeight(dd, 600)
			dd.Layout(sdl.FRect{X: 20, W: 600, H: h})
			dd.Draw(d)
			if sel, ok := dd.selection(); !ok || sel.Index != 0 {
				t.Fatalf("out of range default gave %+v", sel)
			}
		}
	}
}

func readPixel(t *testing.T, r *sdl.Renderer, x, y int32) sdl.Color {
	t.Helper()
	px := make([]byte, 4)
	if err := r.ReadPixels(&sdl.Rect{X: x, Y: y, W: 1, H: 1}, uint32(sdl.PIXELFORMAT_ABGR8888), unsafe.Pointer(&px[0]), 4); err != nil {
		t.Fatalf("no pixel read: %v", err)
	}
	return sdl.Color{R: px[0], G: px[1], B: px[2], A: px[3]}
}

func TestDropdownBorderOnlyWhenExpanded(t *testing.T) {
	useRunWindow(t)
	renderer := internal.GetWindow().Renderer
	drawer := internal.NewDrawer(renderer)
	accent := internal.GetTheme().AccentColor
	d := buildSection(NewDropdownSection("Pick", "pick", dropdownOptions(), 0), DefaultInfoScreenOptions(), 320, 240).(*dropdownSection)
	isAccent := func(c sdl.Color) bool { return c.R == accent.R && c.G == accent.G && c.B == accent.B }
	frame := func() sdl.Color {
		h := sectionHeight(d, 600)
		d.Layout(sdl.FRect{X: 20, Y: 10, W: 600, H: h})
		_ = renderer.SetDrawColor(0, 0, 0, 255)
		_ = renderer.Clear()
		d.Draw(drawer)
		b := d.Bounds()
		return readPixel(t, renderer, int32(b.X), int32(b.Y+b.H/2))
	}
	if c := frame(); isAccent(c) {
		t.Fatalf("collapsed edge is accent %+v", c)
	}
	d.open()
	if c := frame(); !isAccent(c) {
		t.Fatalf("expanded edge %+v, want accent %+v", c, accent)
	}
}
