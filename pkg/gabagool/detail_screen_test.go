package gabagool

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

type detailHarness struct {
	s   *DetailScreenModel
	now time.Time
	w   float32
	h   float32
}

func newDetailHarness(t *testing.T, opts DetailScreenOptions) *detailHarness {
	t.Helper()
	h := &detailHarness{now: time.Unix(1000, 0), w: 640, h: 480}
	h.s = NewDetailScreen("Details", opts, []FooterHelpItem{{ButtonName: "B", HelpText: "Back"}})
	h.s.now = func() time.Time { return h.now }
	t.Cleanup(h.s.Close)
	return h
}

func (h *detailHarness) frame() {
	h.s.Tick(testFrame)
	root := h.s.Root()
	root.Layout(sdl.FRect{W: h.w, H: h.h})
	root.Update(testFrame)
}

func (h *detailHarness) settle() {
	for i := 0; i < 600 && h.s.scroll.Offset() != h.s.scroll.Target(); i++ {
		h.frame()
	}
	h.frame()
}

func (h *detailHarness) press(b constants.VirtualButton) Outcome {
	h.now = h.now.Add(time.Second)
	o := h.s.HandleInput(press(b))
	h.s.HandleInput(ui.Event{Button: b})
	return o
}

func (h *detailHarness) repeat(b constants.VirtualButton) Outcome {
	return h.s.HandleInput(ui.Event{Button: b, Pressed: true, Repeat: true})
}

func detailOptions(sections ...Section) DetailScreenOptions {
	opts := DefaultInfoScreenOptions()
	opts.Sections = sections
	return opts
}

func detailLongText() string {
	return strings.Repeat("A long line of description text that wraps. ", 60)
}

func detailDropdown(h *detailHarness) *dropdownSection {
	for _, c := range h.s.built() {
		if d, ok := c.(*dropdownSection); ok {
			return d
		}
	}
	return nil
}

func TestDetailButtons(t *testing.T) {
	tests := []struct {
		name   string
		opts   func(o *DetailScreenOptions)
		button constants.VirtualButton
		done   bool
		action DetailAction
	}{
		{"B cancels", nil, constants.VirtualButtonB, true, DetailActionCancelled},
		{"A confirms without dropdown", nil, constants.VirtualButtonA, true, DetailActionConfirmed},
		{"Start confirms", nil, constants.VirtualButtonStart, true, DetailActionConfirmed},
		{"custom confirm X", func(o *DetailScreenOptions) { o.ConfirmButton = constants.VirtualButtonX }, constants.VirtualButtonX, true, DetailActionConfirmed},
		{"A ignored with custom confirm", func(o *DetailScreenOptions) { o.ConfirmButton = constants.VirtualButtonX }, constants.VirtualButtonA, false, DetailActionNone},
		{"action Y triggers", func(o *DetailScreenOptions) {
			o.AllowAction = true
			o.ActionButton = constants.VirtualButtonY
		}, constants.VirtualButtonY, true, DetailActionTriggered},
		{"action Y needs AllowAction", func(o *DetailScreenOptions) { o.ActionButton = constants.VirtualButtonY }, constants.VirtualButtonY, false, DetailActionNone},
		{"defaults A confirms even with AllowAction", func(o *DetailScreenOptions) { o.AllowAction = true }, constants.VirtualButtonA, true, DetailActionConfirmed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			useTestUI(t)
			opts := detailOptions()
			if tc.opts != nil {
				tc.opts(&opts)
			}
			h := newDetailHarness(t, opts)
			h.frame()
			o := h.press(tc.button)
			if o.Done != tc.done || o.Err != nil {
				t.Fatalf("outcome %+v", o)
			}
			if !tc.done {
				return
			}
			res, err := h.s.Result()
			if tc.action == DetailActionCancelled {
				if res != nil || !errors.Is(err, ErrCancelled) {
					t.Fatalf("result %+v err %v", res, err)
				}
				return
			}
			if err != nil || res == nil || res.Action != tc.action {
				t.Fatalf("result %+v err %v", res, err)
			}
		})
	}
	t.Run("window close cancels", func(t *testing.T) {
		useTestUI(t)
		h := newDetailHarness(t, detailOptions())
		res, err := h.s.finish(ErrQuit)
		if res != nil || !errors.Is(err, ErrCancelled) {
			t.Fatalf("result %+v err %v", res, err)
		}
	})
	t.Run("debounce drops a fast second press", func(t *testing.T) {
		useTestUI(t)
		h := newDetailHarness(t, detailOptions())
		h.frame()
		h.s.HandleInput(press(constants.VirtualButtonX))
		if o := h.s.HandleInput(press(constants.VirtualButtonStart)); o.Done {
			t.Fatal("press inside the input delay was accepted")
		}
		h.now = h.now.Add(constants.DefaultInputDelay)
		if o := h.s.HandleInput(press(constants.VirtualButtonStart)); !o.Done {
			t.Fatal("press after the input delay was dropped")
		}
	})
	t.Run("repeat of B does nothing", func(t *testing.T) {
		useTestUI(t)
		h := newDetailHarness(t, detailOptions())
		h.frame()
		if o := h.repeat(constants.VirtualButtonB); o.Done {
			t.Fatal("B repeat cancelled")
		}
	})
}

func TestDetailDropdownTakesA(t *testing.T) {
	useTestUI(t)
	opts := detailOptions(
		NewInfoSection("Info", []MetadataItem{{Label: "Name", Value: "Thing"}}),
		NewDropdownSection("Pick", "pick", dropdownOptions(), 0),
		NewDropdownSection("Hidden", "", dropdownOptions(), 0),
	)
	h := newDetailHarness(t, opts)
	h.frame()
	if o := h.press(constants.VirtualButtonA); o.Done {
		t.Fatal("A confirmed instead of opening the dropdown")
	}
	d := detailDropdown(h)
	if d == nil || !d.expanded {
		t.Fatal("A did not open the dropdown")
	}
	h.frame()
	h.press(constants.VirtualButtonDown)
	if o := h.press(constants.VirtualButtonA); o.Done {
		t.Fatal("A in the open dropdown confirmed")
	}
	h.frame()
	if o := h.press(constants.VirtualButtonStart); !o.Done {
		t.Fatal("Start did not confirm")
	}
	res, err := h.s.Result()
	if err != nil || res == nil || res.Action != DetailActionConfirmed {
		t.Fatalf("result %+v err %v", res, err)
	}
	want := DropdownSelection{ID: "pick", Option: dropdownOptions()[1], Index: 1}
	if len(res.DropdownSelections) != 1 || res.DropdownSelections[0] != want {
		t.Fatalf("selections %+v", res.DropdownSelections)
	}
}

func TestDetailDropdownOffScreenDoesNotTakeA(t *testing.T) {
	useTestUI(t)
	opts := detailOptions(
		NewDescriptionSection("One", detailLongText()),
		NewDropdownSection("Pick", "pick", dropdownOptions(), 2),
	)
	h := newDetailHarness(t, opts)
	h.frame()
	if o := h.press(constants.VirtualButtonA); !o.Done {
		t.Fatal("A did not confirm with the dropdown below the viewport")
	}
	res, err := h.s.Result()
	if err != nil || len(res.DropdownSelections) != 1 || res.DropdownSelections[0].Index != 2 {
		t.Fatalf("result %+v err %v", res, err)
	}
}

func detailTallWithDropdown() DetailScreenOptions {
	return detailOptions(
		NewDescriptionSection("One", detailLongText()),
		NewDescriptionSection("Two", detailLongText()),
		NewDropdownSection("Pick", "pick", dropdownOptions(), 0),
	)
}

func TestDetailScrollClampsWhenContentShrinks(t *testing.T) {
	useTestUI(t)
	h := newDetailHarness(t, detailTallWithDropdown())
	h.frame()
	collapsedMax := h.s.scroll.MaxOffset()
	if collapsedMax <= 0 {
		t.Fatal("content does not overflow")
	}
	h.s.scroll.ScrollTo(ui.Unbounded)
	h.frame()
	h.settle()
	h.press(constants.VirtualButtonA)
	d := detailDropdown(h)
	if !d.expanded {
		t.Fatal("dropdown at the bottom did not open")
	}
	h.frame()
	expandedMax := h.s.scroll.MaxOffset()
	if expandedMax <= collapsedMax {
		t.Fatalf("expanded max %v not above collapsed %v", expandedMax, collapsedMax)
	}
	h.s.scroll.ScrollTo(ui.Unbounded)
	h.frame()
	h.settle()
	if h.s.scroll.Target() != expandedMax {
		t.Fatalf("target %v, want %v", h.s.scroll.Target(), expandedMax)
	}
	h.press(constants.VirtualButtonB)
	if d.expanded {
		t.Fatal("B did not collapse")
	}
	h.frame()
	if got := h.s.scroll.Target(); got != collapsedMax || got != h.s.scroll.MaxOffset() {
		t.Fatalf("target %v after collapse, want %v", got, collapsedMax)
	}
	if h.s.scroll.Offset() > h.s.scroll.MaxOffset() {
		t.Fatalf("offset %v past max %v", h.s.scroll.Offset(), h.s.scroll.MaxOffset())
	}
}

func TestDetailHeldDownStopsWhileDropdownOpen(t *testing.T) {
	useTestUI(t)
	opts := detailOptions(
		NewDropdownSection("Pick", "pick", dropdownOptions(), 0),
		NewDescriptionSection("One", detailLongText()),
	)
	h := newDetailHarness(t, opts)
	h.frame()
	h.repeat(constants.VirtualButtonDown)
	step := ui.T().RowHeight + ui.T().SpaceL
	if got := h.s.scroll.Target(); got != step {
		t.Fatalf("Down repeat scrolled to %v, want %v", got, step)
	}
	h.s.scroll.ScrollTo(0)
	h.frame()
	h.settle()
	h.press(constants.VirtualButtonA)
	d := detailDropdown(h)
	if !d.expanded {
		t.Fatal("dropdown did not open")
	}
	h.frame()
	h.repeat(constants.VirtualButtonDown)
	h.repeat(constants.VirtualButtonDown)
	if got := h.s.scroll.Target(); got != 0 {
		t.Fatalf("Down repeat scrolled to %v with the dropdown open", got)
	}
	if d.highlighted != 0 {
		t.Fatalf("Down repeat moved the highlight to %d", d.highlighted)
	}
	h.press(constants.VirtualButtonDown)
	if d.highlighted != 1 {
		t.Fatalf("Down press gave highlight %d", d.highlighted)
	}
	if got := h.s.scroll.Target(); got != 0 {
		t.Fatalf("Down press scrolled to %v with the dropdown open", got)
	}
}

func TestDetailLeftRightJumpsSections(t *testing.T) {
	useTestUI(t)
	h := newDetailHarness(t, detailOptions(
		NewDescriptionSection("One", detailLongText()),
		NewDescriptionSection("Two", detailLongText()),
		NewDescriptionSection("Three", detailLongText()),
	))
	h.frame()
	tops := h.s.sectionTops()
	if len(tops) != 3 || tops[0] != 0 || tops[1] <= 0 || tops[2] <= tops[1] {
		t.Fatalf("tops %v", tops)
	}
	if tops[2] > h.s.scroll.MaxOffset() {
		t.Fatalf("third top %v past max %v", tops[2], h.s.scroll.MaxOffset())
	}
	viewTop := func() float32 { return h.s.body.rect.Y }
	h.press(constants.VirtualButtonRight)
	if got := h.s.scroll.Target(); got != tops[1] {
		t.Fatalf("Right gave %v, want %v", got, tops[1])
	}
	h.settle()
	if got := h.s.slots[1].rect.Y; got != viewTop() {
		t.Fatalf("section two at %v, viewport top %v", got, viewTop())
	}
	h.press(constants.VirtualButtonRight)
	if got := h.s.scroll.Target(); got != tops[2] {
		t.Fatalf("second Right gave %v, want %v", got, tops[2])
	}
	h.settle()
	h.press(constants.VirtualButtonLeft)
	if got := h.s.scroll.Target(); got != tops[1] {
		t.Fatalf("Left gave %v, want %v", got, tops[1])
	}
	h.settle()
	h.press(constants.VirtualButtonLeft)
	h.press(constants.VirtualButtonLeft)
	if got := h.s.scroll.Target(); got != 0 {
		t.Fatalf("Left past the first section gave %v", got)
	}
	h.repeat(constants.VirtualButtonRight)
	if got := h.s.scroll.Target(); got != 0 {
		t.Fatalf("Right repeat jumped to %v", got)
	}
}

func TestDetailSlideshowTakesLeftRight(t *testing.T) {
	useRunWindow(t)
	img := writeTestPNG(t, 40, 20)
	h := newDetailHarness(t, detailOptions(
		NewSlideshowSection("Shots", []string{img, img}, 0, 0),
		NewDescriptionSection("Two", detailLongText()),
	))
	h.frame()
	var show *slideshowSection
	for _, c := range h.s.built() {
		if s, ok := c.(*slideshowSection); ok {
			show = s
		}
	}
	if show == nil {
		t.Fatal("slideshow did not load")
	}
	h.press(constants.VirtualButtonRight)
	if show.index != 1 || h.s.scroll.Target() != 0 {
		t.Fatalf("Right gave index %d target %v", show.index, h.s.scroll.Target())
	}
	h.press(constants.VirtualButtonLeft)
	if show.index != 0 || h.s.scroll.Target() != 0 {
		t.Fatalf("Left gave index %d target %v", show.index, h.s.scroll.Target())
	}
	h.s.scroll.ScrollTo(ui.Unbounded)
	h.frame()
	h.settle()
	if b := show.Bounds(); b.Y+b.H > h.s.body.rect.Y {
		t.Fatalf("slideshow %+v still visible", b)
	}
	before := h.s.scroll.Target()
	h.press(constants.VirtualButtonLeft)
	if show.index != 0 || h.s.scroll.Target() >= before {
		t.Fatalf("Left with slideshow off screen gave index %d target %v", show.index, h.s.scroll.Target())
	}
}

func TestDetailImageDefaultsFromFirstLayout(t *testing.T) {
	useRunWindow(t)
	wide := writeTestPNG(t, 4000, 100)
	tall := writeTestPNG(t, 100, 4000)
	h := newDetailHarness(t, detailOptions(
		NewImageSection("Wide", wide, 0, 0, constants.TextAlignCenter),
		NewImageSection("Tall", tall, 0, 0, constants.TextAlignCenter),
	))
	h.frame()
	var views []*imageView
	for _, c := range h.s.built() {
		if s, ok := c.(*imageSection); ok {
			views = append(views, s.view)
		}
	}
	if len(views) != 2 {
		t.Fatalf("loaded %d images", len(views))
	}
	if want := int32(h.s.body.rect.W / 2); views[0].w != want {
		t.Fatalf("wide image width %d, want %d", views[0].w, want)
	}
	if want := int32(h.s.body.rect.H / 2); views[1].h != want {
		t.Fatalf("tall image height %d, want %d", views[1].h, want)
	}
}

func TestDetailEmptySections(t *testing.T) {
	useRunWindow(t)
	missing := filepath.Join(t.TempDir(), "none.png")
	for name, opts := range map[string]DetailScreenOptions{
		"none": detailOptions(),
		"broken": detailOptions(
			NewSlideshowSection("Shots", []string{missing, missing}, 0, 0),
			NewDropdownSection("Pick", "", dropdownOptions(), 0),
			NewDropdownSection("Empty", "empty", nil, 0),
			NewTableSection("Table", []string{"A", "B"}, nil, TableGridFull),
			NewImageSection("Img", missing, 0, 0, constants.TextAlignLeft),
			NewDescriptionSection("Text", detailLongText()),
			NewDescriptionSection("More", detailLongText()),
		),
	} {
		t.Run(name, func(t *testing.T) {
			drawer := internal.NewDrawer(internal.GetWindow().Renderer)
			h := newDetailHarness(t, opts)
			for _, size := range [][2]float32{{640, 480}, {1280, 720}} {
				h.w, h.h = size[0], size[1]
				h.frame()
				h.s.Root().Draw(drawer)
			}
			if o := h.press(constants.VirtualButtonA); !o.Done {
				t.Fatal("A did not confirm with no usable dropdown")
			}
			res, err := h.s.Result()
			if err != nil || res == nil || len(res.DropdownSelections) != 0 {
				t.Fatalf("result %+v err %v", res, err)
			}
			tops := h.s.sectionTops()
			if len(tops) != len(opts.Sections) {
				t.Fatalf("tops %v for %d sections", tops, len(opts.Sections))
			}
			h.press(constants.VirtualButtonRight)
			h.frame()
			h.s.Root().Draw(drawer)
			if len(tops) > 1 {
				want := min(tops[1], h.s.scroll.MaxOffset())
				for _, top := range tops {
					if top > ui.T().SpaceXS {
						want = min(top, h.s.scroll.MaxOffset())
						break
					}
				}
				if got := h.s.scroll.Target(); got != want {
					t.Fatalf("Right gave %v, want %v", got, want)
				}
			}
			h.press(constants.VirtualButtonLeft)
			if got := h.s.scroll.Target(); got != 0 {
				t.Fatalf("Left gave %v", got)
			}
		})
	}
}

func TestDetailNothingUnderFooter(t *testing.T) {
	useTestUI(t)
	opts := detailOptions(
		NewInfoSection("Info", []MetadataItem{{Label: "Name", Value: "Thing"}}),
		NewDescriptionSection("One", detailLongText()),
		NewDropdownSection("Pick", "pick", dropdownOptions(), 0),
	)
	opts.StatusBar = DefaultStatusBarOptions()
	opts.StatusBar.Enabled = true
	h := newDetailHarness(t, opts)
	for _, size := range [][2]float32{{640, 480}, {1280, 720}} {
		h.w, h.h = size[0], size[1]
		h.frame()
		view := h.s.body.rect
		footer := h.s.footer.rect.Y
		if view.Y+view.H > footer {
			t.Fatalf("scroll bottom %v below footer top %v", view.Y+view.H, footer)
		}
		if view.H <= 0 {
			t.Fatalf("scroll rect %+v", view)
		}
		rects := []sdl.FRect{view}
		for _, sl := range h.s.slots {
			rects = append(rects, sl.rect)
		}
		for _, r := range rects {
			if !isWhole(r) {
				t.Fatalf("rect %+v not whole pixels", r)
			}
		}
	}
}

func TestDetailOpenDropdownScrollsIntoView(t *testing.T) {
	useTestUI(t)
	options := []DropdownOption{
		{Label: "Zero", Value: "0"},
		{Label: "One", Value: "1"},
		{Label: "Two", Value: "2"},
		{Label: "Three", Value: "3"},
		{Label: "Four", Value: "4"},
	}
	h := newDetailHarness(t, detailOptions(
		NewDescriptionSection("One", detailLongText()),
		NewDescriptionSection("Two", detailLongText()),
		NewDropdownSection("Pick", "pick", options, 0),
	))
	h.frame()
	h.s.scroll.ScrollTo(ui.Unbounded)
	h.frame()
	h.settle()
	d := detailDropdown(h)
	view := h.s.body.rect
	if bottom := d.Bounds().Y + d.Bounds().H; bottom > view.Y+view.H || bottom < view.Y+view.H-2*ui.T().RowHeight {
		t.Fatalf("dropdown box bottom %v not at viewport bottom %v", bottom, view.Y+view.H)
	}
	inView := func(step string) {
		t.Helper()
		row := sdl.FRect{X: d.Bounds().X, Y: d.Bounds().Y + float32(d.highlighted)*ui.T().RowHeight, W: d.Bounds().W, H: ui.T().RowHeight}
		view := h.s.body.rect
		if row.Y < view.Y || row.Y+row.H > view.Y+view.H {
			t.Fatalf("%s: highlighted row %d at %v outside viewport %v", step, d.highlighted, row, view)
		}
	}
	h.press(constants.VirtualButtonA)
	if !d.expanded {
		t.Fatal("dropdown did not open")
	}
	h.frame()
	h.settle()
	inView("open")
	for i := 1; i < len(options); i++ {
		h.press(constants.VirtualButtonDown)
		h.frame()
		h.settle()
		inView("down")
	}
	if d.highlighted != len(options)-1 {
		t.Fatalf("highlight %d, want last", d.highlighted)
	}
}

func TestDetailFooterMaskUsesBackgroundColor(t *testing.T) {
	useRunWindow(t)
	blue := sdl.Color{R: 10, G: 20, B: 120, A: 255}
	opts := detailOptions(NewDescriptionSection("", detailLongText()))
	opts.BackgroundColor = blue
	h := newDetailHarness(t, opts)
	h.frame()
	renderer := internal.GetWindow().Renderer
	renderer.SetDrawColor(0, 0, 0, 255)
	renderer.Clear()
	renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
	h.s.Root().Draw(internal.NewDrawer(renderer))
	for _, y := range []int32{240, int32(h.h) - 2} {
		if got := readPixel(t, renderer, 1, y); got.R != blue.R || got.G != blue.G || got.B != blue.B {
			t.Errorf("pixel at y=%d is %v, want %v", y, got, blue)
		}
	}
}
