package gabagool

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

const testFrame = 16 * time.Millisecond

func useTestUI(t *testing.T) {
	t.Helper()
	prevTheme := internal.GetTheme()
	prevFonts := internal.Fonts
	internal.SetTheme(internal.DefaultTheme())
	internal.Fonts.SmallFont = internal.LoadTestFont(18)
	internal.Fonts.MediumFont = internal.LoadTestFont(20)
	internal.Fonts.LargeFont = internal.LoadTestFont(24)
	internal.Fonts.ExtraLargeFont = internal.LoadTestFont(28)
	t.Cleanup(func() {
		internal.SetTheme(prevTheme)
		internal.Fonts = prevFonts
	})
}

func testItems(n int) []MenuItem {
	out := make([]MenuItem, n)
	for i := range out {
		out[i] = MenuItem{Text: fmt.Sprintf("Item %d", i)}
	}
	return out
}

func testOptions(n int) ListOptions {
	opts := DefaultListOptions("Title", testItems(n))
	opts.InputDelay = 0
	return opts
}

func newTestScreen(t *testing.T, opts ListOptions) *ListScreen {
	t.Helper()
	useTestUI(t)
	s := NewListScreen(opts)
	layoutFrame(s, 640, 480)
	return s
}

func layoutFrame(s *ListScreen, w, h float32) {
	s.Tick(testFrame)
	root := s.Root()
	root.Layout(sdl.FRect{W: w, H: h})
	root.Update(testFrame)
}

func pressButton(s *ListScreen, b constants.VirtualButton) Outcome {
	o := s.HandleInput(ui.Event{Button: b, Pressed: true})
	s.HandleInput(ui.Event{Button: b})
	layoutFrame(s, 640, 480)
	return o
}

func TestAReturnsSelectedSingle(t *testing.T) {
	s := newTestScreen(t, testOptions(5))
	pressButton(s, constants.VirtualButtonDown)
	pressButton(s, constants.VirtualButtonDown)
	if o := pressButton(s, constants.VirtualButtonA); !o.Done || o.Err != nil {
		t.Fatalf("%+v", o)
	}
	res, err := s.Result()
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != ListActionSelected || !reflect.DeepEqual(res.Selected, []int{2}) || res.VisiblePosition != 2 {
		t.Fatalf("%+v", res)
	}
	for i, item := range res.Items {
		if item.Focused != (i == 2) {
			t.Fatalf("item %d focused %v", i, item.Focused)
		}
	}
}

func TestFocusedTracksSelectionEveryFrame(t *testing.T) {
	opts := testOptions(5)
	s := newTestScreen(t, opts)
	pressButton(s, constants.VirtualButtonDown)
	for i := range opts.Items {
		if opts.Items[i].Focused != (i == 1) {
			t.Fatalf("item %d focused %v", i, opts.Items[i].Focused)
		}
	}
}

func TestBCancelsWithReorderedItems(t *testing.T) {
	opts := testOptions(5)
	opts.ReorderButton = constants.VirtualButtonSelect
	var moves [][2]int
	opts.OnReorder = func(from, to int) { moves = append(moves, [2]int{from, to}) }
	s := newTestScreen(t, opts)
	pressButton(s, constants.VirtualButtonSelect)
	pressButton(s, constants.VirtualButtonDown)
	if o := pressButton(s, constants.VirtualButtonB); o.Done {
		t.Fatal("first B should only leave reorder mode")
	}
	if o := pressButton(s, constants.VirtualButtonB); !o.Done {
		t.Fatal("second B should cancel")
	}
	res, err := s.Result()
	if err != ErrCancelled {
		t.Fatalf("err %v", err)
	}
	if res.Items[0].Text != "Item 1" || res.Items[1].Text != "Item 0" {
		t.Fatalf("%+v", res.Items)
	}
	if !reflect.DeepEqual(moves, [][2]int{{0, 1}}) {
		t.Fatalf("%v", moves)
	}
}

func TestDisableBackButtonIgnoresB(t *testing.T) {
	opts := testOptions(3)
	opts.DisableBackButton = true
	s := newTestScreen(t, opts)
	if o := pressButton(s, constants.VirtualButtonB); o.Done {
		t.Fatal("B ended the screen")
	}
	if _, err := s.Result(); err != nil {
		t.Fatal(err)
	}
}

func TestActionButtonsSetActionAndSelection(t *testing.T) {
	cases := []struct {
		button constants.VirtualButton
		action ListAction
	}{
		{constants.VirtualButtonX, ListActionTriggered},
		{constants.VirtualButtonY, ListActionSecondaryTriggered},
		{constants.VirtualButtonMenu, ListActionTertiaryTriggered},
	}
	for _, c := range cases {
		opts := testOptions(5)
		opts.ActionButton = constants.VirtualButtonX
		opts.SecondaryActionButton = constants.VirtualButtonY
		opts.TertiaryActionButton = constants.VirtualButtonMenu
		s := newTestScreen(t, opts)
		pressButton(s, constants.VirtualButtonDown)
		if o := pressButton(s, c.button); !o.Done {
			t.Fatalf("%v did not end", c.button)
		}
		res, err := s.Result()
		if err != nil || res.Action != c.action || !reflect.DeepEqual(res.Selected, []int{1}) || res.VisiblePosition != 1 {
			t.Fatalf("%v: %+v %v", c.button, res, err)
		}
	}
}

func TestActionButtonInMultiSelectReturnsChosen(t *testing.T) {
	opts := testOptions(5)
	opts.InitialMultiSelectMode = true
	opts.ActionButton = constants.VirtualButtonX
	s := newTestScreen(t, opts)
	pressButton(s, constants.VirtualButtonDown)
	pressButton(s, constants.VirtualButtonA)
	pressButton(s, constants.VirtualButtonDown)
	pressButton(s, constants.VirtualButtonDown)
	pressButton(s, constants.VirtualButtonA)
	pressButton(s, constants.VirtualButtonX)
	res, _ := s.Result()
	if res.Action != ListActionTriggered || !reflect.DeepEqual(res.Selected, []int{1, 3}) || res.VisiblePosition != 1 {
		t.Fatalf("%+v", res)
	}
}

func TestMultiSelectConfirmRequiresChoice(t *testing.T) {
	opts := testOptions(5)
	opts.InitialMultiSelectMode = true
	s := newTestScreen(t, opts)
	if o := pressButton(s, constants.VirtualButtonStart); o.Done {
		t.Fatal("confirm with nothing chosen ended the screen")
	}
	pressButton(s, constants.VirtualButtonDown)
	pressButton(s, constants.VirtualButtonDown)
	pressButton(s, constants.VirtualButtonA)
	pressButton(s, constants.VirtualButtonUp)
	pressButton(s, constants.VirtualButtonUp)
	pressButton(s, constants.VirtualButtonA)
	if o := pressButton(s, constants.VirtualButtonStart); !o.Done {
		t.Fatal("confirm did not end")
	}
	res, err := s.Result()
	if err != nil || res.Action != ListActionSelected || !reflect.DeepEqual(res.Selected, []int{0, 2}) || res.VisiblePosition != 0 {
		t.Fatalf("%+v %v", res, err)
	}
}

func TestMultiSelectToggleAndSelectAll(t *testing.T) {
	opts := testOptions(4)
	opts.MultiSelectButton = constants.VirtualButtonSelect
	opts.SelectAllButton = constants.VirtualButtonL2
	opts.DeselectAllButton = constants.VirtualButtonR2
	s := newTestScreen(t, opts)
	pressButton(s, constants.VirtualButtonSelect)
	if !s.List.State.MultiSelect {
		t.Fatal("multi-select not entered")
	}
	pressButton(s, constants.VirtualButtonL2)
	if len(s.List.State.SelectedIndices()) != 4 {
		t.Fatalf("%v", s.List.State.SelectedIndices())
	}
	pressButton(s, constants.VirtualButtonR2)
	if len(s.List.State.SelectedIndices()) != 0 {
		t.Fatalf("%v", s.List.State.SelectedIndices())
	}
}

func TestNonDirectionalExitsReorderWithoutAction(t *testing.T) {
	opts := testOptions(5)
	opts.ReorderButton = constants.VirtualButtonSelect
	s := newTestScreen(t, opts)
	pressButton(s, constants.VirtualButtonSelect)
	if !s.List.State.Reorder {
		t.Fatal("reorder not entered")
	}
	if o := pressButton(s, constants.VirtualButtonA); o.Done {
		t.Fatal("A in reorder mode ended the screen")
	}
	if s.List.State.Reorder {
		t.Fatal("still in reorder mode")
	}
	if o := pressButton(s, constants.VirtualButtonA); !o.Done {
		t.Fatal("A after reorder did not select")
	}
}

func TestOnL1MovesSelectionAndCallsOnSelect(t *testing.T) {
	opts := testOptions(10)
	var calls []int
	opts.OnSelect = func(i int, item *MenuItem) {
		if item.Text != fmt.Sprintf("Item %d", i) {
			t.Fatalf("item %q for %d", item.Text, i)
		}
		calls = append(calls, i)
	}
	opts.OnL1 = func(sel int) int { return sel + 3 }
	opts.OnR1 = func(sel int) int { return sel - 1 }
	s := newTestScreen(t, opts)
	pressButton(s, constants.VirtualButtonL1)
	if s.List.State.Selected != 3 {
		t.Fatalf("selected %d", s.List.State.Selected)
	}
	pressButton(s, constants.VirtualButtonR1)
	if s.List.State.Selected != 2 {
		t.Fatalf("selected %d", s.List.State.Selected)
	}
	if !reflect.DeepEqual(calls, []int{3, 2}) {
		t.Fatalf("%v", calls)
	}
}

func TestOnL1OutOfRangeIsIgnored(t *testing.T) {
	opts := testOptions(3)
	called := false
	opts.OnSelect = func(int, *MenuItem) { called = true }
	opts.OnL1 = func(int) int { return 99 }
	s := newTestScreen(t, opts)
	if o := pressButton(s, constants.VirtualButtonL1); o.Done {
		t.Fatal("L1 ended the screen")
	}
	if s.List.State.Selected != 0 || called {
		t.Fatalf("selected %d called %v", s.List.State.Selected, called)
	}
}

func TestNavigationDoesNotCallOnSelect(t *testing.T) {
	opts := testOptions(5)
	called := false
	opts.OnSelect = func(int, *MenuItem) { called = true }
	s := newTestScreen(t, opts)
	pressButton(s, constants.VirtualButtonDown)
	if called {
		t.Fatal("OnSelect called on navigation")
	}
}

func TestHelpOverlaySwallowsInput(t *testing.T) {
	opts := testOptions(30)
	opts.HelpButton = constants.VirtualButtonMenu
	opts.HelpText = make([]string, 40)
	s := newTestScreen(t, opts)
	pressButton(s, constants.VirtualButtonMenu)
	if !s.showingHelp {
		t.Fatal("help not shown")
	}
	pressButton(s, constants.VirtualButtonDown)
	s.HandleInput(ui.Event{Button: constants.VirtualButtonDown, Pressed: true, Repeat: true})
	if s.List.State.Selected != 0 {
		t.Fatalf("list moved under help: %d", s.List.State.Selected)
	}
	if !s.showingHelp || s.help.scroller.Target() == 0 {
		t.Fatalf("help showing %v scroll %v", s.showingHelp, s.help.scroller.Target())
	}
	if o := pressButton(s, constants.VirtualButtonA); o.Done {
		t.Fatal("A under help ended the screen")
	}
	if s.showingHelp {
		t.Fatal("help still shown")
	}
	if o := pressButton(s, constants.VirtualButtonA); !o.Done {
		t.Fatal("A after help did not select")
	}
}

func TestFooterHidesConfirmWhenNothingChosen(t *testing.T) {
	opts := testOptions(3)
	opts.InitialMultiSelectMode = true
	opts.FooterHelpItems = []FooterHelpItem{
		{ButtonName: "B", HelpText: "Back"},
		{ButtonName: "Start", HelpText: "Confirm", IsConfirmButton: true},
	}
	s := newTestScreen(t, opts)
	if len(s.Footer.Items) != 1 || s.Footer.Items[0].ButtonName != "B" {
		t.Fatalf("%+v", s.Footer.Items)
	}
	pressButton(s, constants.VirtualButtonA)
	if len(s.Footer.Items) != 2 {
		t.Fatalf("%+v", s.Footer.Items)
	}
}

func TestFooterShowsMultiSelectOnlyItemsInMultiSelect(t *testing.T) {
	opts := testOptions(3)
	opts.MultiSelectButton = constants.VirtualButtonSelect
	opts.FooterHelpItems = []FooterHelpItem{
		{ButtonName: "B", HelpText: "Back"},
		{ButtonName: "Start", HelpText: "Download", IsConfirmButton: true, MultiSelectOnly: true},
	}
	s := newTestScreen(t, opts)
	if len(s.Footer.Items) != 1 {
		t.Fatalf("outside multi-select: %+v", s.Footer.Items)
	}
	pressButton(s, constants.VirtualButtonSelect)
	if len(s.Footer.Items) != 1 {
		t.Fatalf("multi-select with nothing chosen: %+v", s.Footer.Items)
	}
	pressButton(s, constants.VirtualButtonA)
	if len(s.Footer.Items) != 2 || s.Footer.Items[1].ButtonName != "Start" {
		t.Fatalf("multi-select with a pick: %+v", s.Footer.Items)
	}
	pressButton(s, constants.VirtualButtonSelect)
	if len(s.Footer.Items) != 1 {
		t.Fatalf("after leaving multi-select: %+v", s.Footer.Items)
	}
}

func TestLegacyScrollSpeedMapsToPixelsPerSecond(t *testing.T) {
	useTestUI(t)
	s := NewListScreen(DefaultListOptions("t", nil))
	if s.List.MarqueeSpeed != 240 {
		t.Fatalf("%v", s.List.MarqueeSpeed)
	}
	if s.List.MarqueePause != 1250*time.Millisecond {
		t.Fatalf("%v", s.List.MarqueePause)
	}
}

func TestFooterSitsInsideWindowWithZeroMargins(t *testing.T) {
	opts := testOptions(30)
	opts.Margins = internal.Padding{}
	opts.FooterHelpItems = []FooterHelpItem{{ButtonName: "A", HelpText: "Select"}, {ButtonName: "B", HelpText: "Back"}}
	s := newTestScreen(t, opts)
	r := s.footerSlot.rect
	if r.H <= 0 || r.X < 0 || r.Y < 0 || r.X+r.W > 640 || r.Y+r.H > 480 {
		t.Fatalf("footer %+v outside 640x480", r)
	}
}

func TestTitleSpacingSetsGapBetweenTitleAndList(t *testing.T) {
	top := func(spacing int32) float32 {
		opts := testOptions(5)
		opts.TitleSpacing = spacing
		s := newTestScreen(t, opts)
		for i := 0; i < 50; i++ {
			layoutFrame(s, 640, 480)
		}
		return pillTop(t, s)
	}
	if d := top(25) - top(5); d != 20 {
		t.Fatalf("list moved %v for 20 px more spacing", d)
	}
}

func TestTitleMarqueeUsesLegacyScrollMapping(t *testing.T) {
	useTestUI(t)
	opts := DefaultListOptions("t", nil)
	opts.ScrollSpeed = 2
	opts.ScrollPauseTime = 500
	s := NewListScreen(opts)
	if s.Title.MarqueeSpeed != 120 || s.Title.MarqueePause != 500*time.Millisecond {
		t.Fatalf("speed %v pause %v", s.Title.MarqueeSpeed, s.Title.MarqueePause)
	}
}

func TestDirectionThatClosesHelpDoesNotRepeatIntoList(t *testing.T) {
	opts := testOptions(30)
	opts.HelpButton = constants.VirtualButtonMenu
	s := newTestScreen(t, opts)
	pressButton(s, constants.VirtualButtonMenu)
	s.HandleInput(ui.Event{Button: constants.VirtualButtonRight, Pressed: true})
	if s.showingHelp {
		t.Fatal("Right did not close help")
	}
	for i := 0; i < 3; i++ {
		s.HandleInput(ui.Event{Button: constants.VirtualButtonRight, Pressed: true, Repeat: true})
	}
	if s.List.State.Selected != 0 || s.List.State.VisibleStart != 0 {
		t.Fatalf("list paged: %+v", s.List.State)
	}
	s.HandleInput(ui.Event{Button: constants.VirtualButtonRight})
	s.HandleInput(ui.Event{Button: constants.VirtualButtonRight, Pressed: true})
	s.HandleInput(ui.Event{Button: constants.VirtualButtonRight, Pressed: true, Repeat: true})
	if s.List.State.VisibleStart == 0 {
		t.Fatal("fresh press after release did not page")
	}
}

func TestDirectionHeldUnderHelpDoesNotRepeatAfterHelpCloses(t *testing.T) {
	opts := testOptions(30)
	opts.HelpButton = constants.VirtualButtonMenu
	s := newTestScreen(t, opts)
	pressButton(s, constants.VirtualButtonMenu)
	s.HandleInput(ui.Event{Button: constants.VirtualButtonDown, Pressed: true})
	pressButton(s, constants.VirtualButtonA)
	s.HandleInput(ui.Event{Button: constants.VirtualButtonDown, Pressed: true, Repeat: true})
	if s.List.State.Selected != 0 {
		t.Fatalf("list moved: %d", s.List.State.Selected)
	}
}

func TestBackgroundFilenameReplacesThemeOnlyWithShowImages(t *testing.T) {
	opts := testOptions(3)
	opts.Items[1].BackgroundFilename = "bg.png"
	s := newTestScreen(t, opts)
	pressButton(s, constants.VirtualButtonDown)
	if got := s.background.filename(); got != "" {
		t.Fatalf("without ShowImages %q", got)
	}
	opts.ShowImages = true
	s = newTestScreen(t, opts)
	if got := s.background.filename(); got != "" {
		t.Fatalf("item 0 %q", got)
	}
	pressButton(s, constants.VirtualButtonDown)
	if got := s.background.filename(); got != "bg.png" {
		t.Fatalf("item 1 %q", got)
	}
}

func TestSideImageFollowsFocusedItem(t *testing.T) {
	opts := testOptions(3)
	opts.ShowImages = true
	opts.Items[0].ImageFilename = "a.png"
	opts.Items[1].ImageFilename = "b.png"
	s := newTestScreen(t, opts)
	if s.side() == nil || s.image.Path != "a.png" {
		t.Fatalf("side %v path %q", s.side(), s.image.Path)
	}
	pressButton(s, constants.VirtualButtonDown)
	if s.image.Path != "b.png" {
		t.Fatalf("path %q", s.image.Path)
	}
	pressButton(s, constants.VirtualButtonDown)
	if s.side() != nil {
		t.Fatal("item without image still reserves the side")
	}
}

func TestNoSideWithoutShowImages(t *testing.T) {
	opts := testOptions(3)
	opts.Items[0].ImageFilename = "a.png"
	s := newTestScreen(t, opts)
	if s.Side != nil || s.side() != nil {
		t.Fatal("side shown without ShowImages")
	}
}

func TestEmptyListShowsMessageAndOnlyBackWorks(t *testing.T) {
	opts := testOptions(0)
	opts.EmptyMessage = "Nothing"
	s := newTestScreen(t, opts)
	if s.List.EmptyMessage != "Nothing" {
		t.Fatalf("%q", s.List.EmptyMessage)
	}
	for _, b := range []constants.VirtualButton{constants.VirtualButtonA, constants.VirtualButtonDown, constants.VirtualButtonStart} {
		if o := pressButton(s, b); o.Done {
			t.Fatalf("%v ended empty list", b)
		}
	}
	if o := pressButton(s, constants.VirtualButtonB); !o.Done {
		t.Fatal("B did not cancel")
	}
	if _, err := s.Result(); err != ErrCancelled {
		t.Fatal(err)
	}
}

func TestVisiblePositionIsRelativeToVisibleStart(t *testing.T) {
	opts := testOptions(30)
	opts.SelectedIndex = 17
	s := newTestScreen(t, opts)
	start := s.List.State.VisibleStart
	if start == 0 {
		t.Fatal("list did not scroll to the selection")
	}
	pressButton(s, constants.VirtualButtonA)
	res, _ := s.Result()
	if res.VisiblePosition != 17-start || !reflect.DeepEqual(res.Selected, []int{17}) {
		t.Fatalf("%+v start %d", res, start)
	}
}

func TestVisibleStartIndexIsRestored(t *testing.T) {
	opts := testOptions(30)
	opts.SelectedIndex = 6
	opts.VisibleStartIndex = 4
	s := newTestScreen(t, opts)
	if s.List.State.VisibleStart != 4 {
		t.Fatalf("visible start %d", s.List.State.VisibleStart)
	}
}

func TestRepeatEventsMoveTheList(t *testing.T) {
	opts := testOptions(10)
	opts.InputDelay = time.Hour
	s := newTestScreen(t, opts)
	pressButton(s, constants.VirtualButtonDown)
	s.HandleInput(ui.Event{Button: constants.VirtualButtonDown, Pressed: true, Repeat: true})
	s.HandleInput(ui.Event{Button: constants.VirtualButtonDown, Pressed: true, Repeat: true})
	if s.List.State.Selected != 3 {
		t.Fatalf("selected %d", s.List.State.Selected)
	}
}

func TestNonPositiveScrollSpeedTurnsScrollingOff(t *testing.T) {
	for _, speed := range []float32{0, -2} {
		opts := testOptions(3)
		opts.ScrollSpeed = speed
		s := newTestScreen(t, opts)
		if s.Title.Scroll || s.List.Scroll {
			t.Fatalf("speed %v: title scroll %v list scroll %v", speed, s.Title.Scroll, s.List.Scroll)
		}
	}
	s := newTestScreen(t, testOptions(3))
	if !s.Title.Scroll || !s.List.Scroll {
		t.Fatal("default speed does not scroll")
	}
}

func snapshot(t *testing.T, r *sdl.Renderer, rect sdl.Rect) []byte {
	t.Helper()
	buf := make([]byte, int(rect.W*rect.H)*4)
	if err := r.ReadPixels(&rect, uint32(sdl.PIXELFORMAT_RGBA32), unsafe.Pointer(&buf[0]), int(rect.W)*4); err != nil {
		t.Fatal(err)
	}
	return buf
}

func TestZeroScrollPauseStartsMarqueeImmediately(t *testing.T) {
	useTestUI(t)
	surface, err := sdl.CreateRGBSurfaceWithFormat(0, 640, 480, 32, uint32(sdl.PIXELFORMAT_RGBA32))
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
	d := internal.NewDrawer(r)

	opts := testOptions(3)
	opts.Title = strings.Repeat("A very long title ", 6)
	opts.Items[0].Text = strings.Repeat("A very long first row ", 3)
	opts.ScrollPauseTime = 0
	s := NewListScreen(opts)
	root := s.Root()
	root.Layout(sdl.FRect{W: 640, H: 480})
	root.Update(0)
	draw := func() {
		r.SetDrawColor(0, 0, 0, 255)
		r.Clear()
		root.Draw(d)
	}
	top := int32(pillTop(t, s))
	titleBand := sdl.Rect{W: 640, H: top}
	rowBand := sdl.Rect{Y: top, W: 640, H: int32(ui.T().RowHeight)}
	draw()
	title0, row0 := snapshot(t, r, titleBand), snapshot(t, r, rowBand)
	root.Update(100 * time.Millisecond)
	draw()
	if bytes.Equal(title0, snapshot(t, r, titleBand)) {
		t.Fatal("title marquee did not move within 100 ms")
	}
	if bytes.Equal(row0, snapshot(t, r, rowBand)) {
		t.Fatal("row marquee did not move within 100 ms")
	}
}

func TestZeroScrollPauseMapsToNegativePause(t *testing.T) {
	for _, pause := range []int{0, -5} {
		useTestUI(t)
		opts := DefaultListOptions("t", nil)
		opts.ScrollPauseTime = pause
		s := NewListScreen(opts)
		if s.Title.MarqueePause >= 0 || s.List.MarqueePause >= 0 {
			t.Fatalf("pause %d: title %v list %v", pause, s.Title.MarqueePause, s.List.MarqueePause)
		}
	}
}

var pillColor = sdl.Color{R: 1, G: 200, B: 3, A: 255}

func pillTop(t *testing.T, s *ListScreen) float32 {
	t.Helper()
	theme := internal.GetTheme()
	theme.HighlightColor = pillColor
	internal.SetTheme(theme)
	surface, err := sdl.CreateRGBSurfaceWithFormat(0, 640, 480, 32, uint32(sdl.PIXELFORMAT_RGBA32))
	if err != nil {
		t.Fatal(err)
	}
	defer surface.Free()
	r, err := sdl.CreateSoftwareRenderer(surface)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Destroy()
	defer internal.ResetTextCache()
	r.SetDrawColor(0, 0, 0, 255)
	r.Clear()
	s.Root().Draw(internal.NewDrawer(r))
	buf := snapshot(t, r, sdl.Rect{W: 640, H: 480})
	for y := 0; y < 480; y++ {
		for x := 0; x < 640; x++ {
			i := (y*640 + x) * 4
			if buf[i] == pillColor.R && buf[i+1] == pillColor.G && buf[i+2] == pillColor.B {
				return float32(y)
			}
		}
	}
	t.Fatal("no pill drawn")
	return 0
}

func TestMovingBetweenImageAndNoImageKeepsSlide(t *testing.T) {
	opts := testOptions(5)
	opts.ShowImages = true
	opts.Items[0].ImageFilename = "a.png"
	s := newTestScreen(t, opts)
	from := pillTop(t, s)
	pressButton(s, constants.VirtualButtonDown)
	if s.side() != nil {
		t.Fatal("item without image reserves the side")
	}
	pitch := ui.T().RowHeight + float32(opts.ItemSpacing)
	if y := pillTop(t, s); y <= from || y >= from+pitch {
		t.Fatalf("pill at %v snapped from %v (pitch %v)", y, from, pitch)
	}
}

type rectProbe struct{ rect sdl.FRect }

func (p *rectProbe) Measure(c ui.Constraints) ui.Size { return ui.Size{} }
func (p *rectProbe) Layout(r sdl.FRect)               { p.rect = r }
func (p *rectProbe) Update(time.Duration)             {}
func (p *rectProbe) Draw(*ui.Drawer)                  {}

func TestListScreenDefaultsToScaledMargins(t *testing.T) {
	useTestUI(t)
	prev := ui.T()
	t.Cleanup(func() { ui.SetTokens(prev) })
	ui.SetTokens(ui.DefaultTokens().Scaled(0.625))
	rightEdge := func(opts ListOptions) float32 {
		s := NewListScreen(opts)
		p := &rectProbe{}
		s.Side = p
		s.Root().Layout(sdl.FRect{W: 640, H: 480})
		return 640 - (p.rect.X + p.rect.W)
	}
	if got := rightEdge(DefaultListOptions("Title", []MenuItem{{Text: "a"}})); got != 13 {
		t.Fatalf("right margin %v, want 13", got)
	}
	opts := DefaultListOptions("Title", []MenuItem{{Text: "a"}})
	opts.Margins = internal.UniformPadding(30)
	if got := rightEdge(opts); got != 30 {
		t.Fatalf("explicit margin %v, want 30", got)
	}
}

func TestHelpOverlayScrollsLongText(t *testing.T) {
	opts := testOptions(5)
	opts.HelpButton = constants.VirtualButtonMenu
	opts.HelpText = make([]string, 40)
	for i := range opts.HelpText {
		opts.HelpText[i] = fmt.Sprintf("Help line %d", i)
	}
	s := newTestScreen(t, opts)
	pressButton(s, constants.VirtualButtonMenu)
	if !s.showingHelp || s.help.scroller.Target() != 0 {
		t.Fatalf("help showing %v target %v", s.showingHelp, s.help.scroller.Target())
	}
	pressButton(s, constants.VirtualButtonDown)
	step := s.help.scroller.Target()
	if step <= 0 {
		t.Fatalf("target %v", step)
	}
	if s.help.scroller.MaxOffset() <= 0 {
		t.Fatalf("max %v", s.help.scroller.MaxOffset())
	}
	s.HandleInput(ui.Event{Button: constants.VirtualButtonDown, Pressed: true, Repeat: true})
	if got := s.help.scroller.Target(); got != min(2*step, s.help.scroller.MaxOffset()) {
		t.Fatalf("repeat target %v", got)
	}
	s.HandleInput(ui.Event{Button: constants.VirtualButtonDown})
	if s.List.State.Selected != 0 {
		t.Fatalf("list moved under help: %d", s.List.State.Selected)
	}

	surface, err := sdl.CreateRGBSurfaceWithFormat(0, 640, 480, 32, uint32(sdl.PIXELFORMAT_RGBA32))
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
	theme := internal.GetTheme()
	theme.HighlightColor = pillColor
	internal.SetTheme(theme)
	r.SetDrawColor(0, 0, 0, 255)
	r.Clear()
	s.Root().Draw(internal.NewDrawer(r))
	buf := snapshot(t, r, sdl.Rect{W: 640, H: 480})
	lit := 0
	for i := 0; i < len(buf); i += 4 {
		if buf[i] == pillColor.R && buf[i+1] == pillColor.G && buf[i+2] == pillColor.B {
			t.Fatal("list pill visible under help")
		}
		if buf[i] != 0 || buf[i+1] != 0 || buf[i+2] != 0 {
			lit++
		}
	}
	if lit == 0 {
		t.Fatal("help drew nothing")
	}

	pressButton(s, constants.VirtualButtonB)
	if s.showingHelp || s.help.ShowingHelp {
		t.Fatal("B did not close help")
	}
	pressButton(s, constants.VirtualButtonMenu)
	if s.help.scroller.Target() != 0 || s.help.scroller.Offset() != 0 {
		t.Fatalf("reopen target %v offset %v", s.help.scroller.Target(), s.help.scroller.Offset())
	}
}

func TestHelpButtonWithoutOverlayDoesNotShowHelp(t *testing.T) {
	s := newTestScreen(t, testOptions(5))
	s.Options.HelpButton = constants.VirtualButtonMenu
	pressButton(s, constants.VirtualButtonMenu)
	if s.showingHelp {
		t.Fatal("help shown without an overlay")
	}
	pressButton(s, constants.VirtualButtonDown)
	pressButton(s, constants.VirtualButtonUp)
	if s.List.State.Selected != 0 {
		t.Fatalf("selected %d after Down and Up", s.List.State.Selected)
	}
}

func headerItems(n int, headers ...int) []MenuItem {
	items := testItems(n)
	for _, h := range headers {
		items[h].Header = true
	}
	return items
}

func TestAOnOnlyHeadersDoesNothing(t *testing.T) {
	opts := testOptions(3)
	opts.Items = headerItems(3, 0, 1, 2)
	s := newTestScreen(t, opts)
	if o := pressButton(s, constants.VirtualButtonA); o.Done {
		t.Fatal("A finished on headers")
	}
	res, _ := s.Result()
	if len(res.Selected) != 0 {
		t.Fatalf("selected %v", res.Selected)
	}
}

func TestActionButtonOmitsHeader(t *testing.T) {
	opts := testOptions(3)
	opts.Items = headerItems(3, 0, 1, 2)
	opts.ActionButton = constants.VirtualButtonX
	s := newTestScreen(t, opts)
	if o := pressButton(s, constants.VirtualButtonX); !o.Done {
		t.Fatal("action did not finish")
	}
	res, _ := s.Result()
	if res.Action != ListActionTriggered || len(res.Selected) != 0 {
		t.Fatalf("%+v", res)
	}
}

func TestJumpToHeaderIgnored(t *testing.T) {
	opts := testOptions(5)
	opts.Items = headerItems(5, 2)
	opts.OnL1 = func(sel int) int { return 2 }
	s := newTestScreen(t, opts)
	pressButton(s, constants.VirtualButtonL1)
	if s.List.State.Selected != 0 {
		t.Fatalf("selected %d", s.List.State.Selected)
	}
}

func TestSelectedIndicesStayOnItems(t *testing.T) {
	opts := testOptions(5)
	opts.Items = headerItems(5, 0, 2)
	s := newTestScreen(t, opts)
	pressButton(s, constants.VirtualButtonDown)
	pressButton(s, constants.VirtualButtonA)
	res, _ := s.Result()
	if !reflect.DeepEqual(res.Selected, []int{3}) {
		t.Fatalf("selected %v", res.Selected)
	}
}
