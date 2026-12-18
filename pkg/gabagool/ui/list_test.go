package ui

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
)

const frame = 16 * time.Millisecond

func newTestList(t *testing.T, n, selected int) *List {
	t.Helper()
	l := NewList(NewListState(items(n), selected, 0, false), internal.LoadTestFont(18))
	clock := time.Unix(1000, 0)
	l.now = func() time.Time {
		clock = clock.Add(time.Second)
		return clock
	}
	return l
}

func laidOut(t *testing.T, n, selected int) *List {
	t.Helper()
	l := newTestList(t, n, selected)
	l.Layout(sdl.FRect{W: 600, H: 540})
	l.Update(frame)
	return l
}

func press(l *List, b constants.VirtualButton) bool {
	return l.HandleInput(Event{Button: b, Pressed: true})
}

func settle(l *List) {
	for i := 0; i < 100; i++ {
		l.Update(frame)
	}
}

func rowY(l *List, i int) float32 {
	return l.rect.Y + float32(i-l.State.VisibleStart)*l.RowPitch()
}

func screenRowY(l *List, i int) float32 {
	return l.rowTop(i)
}

func assertPillRidesRow(t *testing.T, l *List) {
	t.Helper()
	for f := 0; f < 100; f++ {
		l.Update(frame)
		pill, row := l.pillRect().Y, screenRowY(l, l.State.Selected)
		if d := pill - row; d > 0.5 || d < -0.5 {
			t.Fatalf("frame %d pill %v row %v", f, pill, row)
		}
	}
}

func TestPillRidesRowWhenScrollingPastPageEnd(t *testing.T) {
	l := laidOut(t, 30, 8)
	press(l, constants.VirtualButtonDown)
	assertPillRidesRow(t, l)
	if l.scrollOffset() != l.RowPitch() {
		t.Fatalf("offset %v", l.scrollOffset())
	}
}

func TestPillRidesRowWhenScrollingPastPageTop(t *testing.T) {
	l := laidOut(t, 30, 9)
	press(l, constants.VirtualButtonDown)
	settle(l)
	for i := 0; i < 9; i++ {
		press(l, constants.VirtualButtonUp)
		settle(l)
	}
	if l.State.VisibleStart != 1 {
		t.Fatalf("%+v", l.State)
	}
	press(l, constants.VirtualButtonUp)
	assertPillRidesRow(t, l)
	if l.scrollOffset() != 0 {
		t.Fatalf("offset %v", l.scrollOffset())
	}
}

func TestItemsArrivingAfterEmptyLayoutSnap(t *testing.T) {
	l := newTestList(t, 0, 0)
	l.Layout(sdl.FRect{W: 600, H: 540})
	l.Update(frame)
	l.Update(frame)
	l.State.Items = items(30)
	l.State.Selected = 20
	l.State.ScrollTo(20)
	l.State.lastJump = JumpNone
	l.seenJump = l.State.jumpSeq
	l.Layout(sdl.FRect{W: 600, H: 540})
	l.Update(frame)
	textW, _ := sizeText(l.Font, l.State.RowText(20))
	if l.scrollOffset() != float32(l.State.VisibleStart)*l.RowPitch() || l.pillRect().Y != rowY(l, 20) || l.pillRect().W != textW+2*T().PillPaddingX {
		t.Fatalf("offset %v pill %v", l.scrollOffset(), l.pillRect())
	}
}

func holdDirection(t *testing.T, l *List, b constants.VirtualButton) {
	t.Helper()
	press(l, b)
	var elapsed, nextRepeat time.Duration = 0, 150 * time.Millisecond
	repeats := 0
	for elapsed < 2*time.Second {
		elapsed += frame
		for elapsed >= nextRepeat {
			start := l.State.VisibleStart
			l.HandleInput(Event{Button: b, Pressed: true, Repeat: true})
			if l.State.VisibleStart == start {
				t.Fatalf("repeat %d did not scroll", repeats)
			}
			repeats++
			nextRepeat += 50 * time.Millisecond
		}
		l.Update(frame)
		if repeats == 0 {
			continue
		}
		pill := l.pillRect()
		row := screenRowY(l, l.State.Selected)
		if d := pill.Y - row; d > 0.5 || d < -0.5 {
			t.Fatalf("at %v pill %v row %v", elapsed, pill.Y, row)
		}
		if pill.Y < l.rect.Y-0.5 || pill.Y+pill.H > l.rect.Y+l.rect.H+0.5 {
			t.Fatalf("at %v pill %v outside %v", elapsed, pill, l.rect)
		}
	}
	if repeats < 30 {
		t.Fatalf("only %d repeats", repeats)
	}
}

func TestHeldDownPastPageEndKeepsPillVisible(t *testing.T) {
	l := laidOut(t, 60, 8)
	holdDirection(t, l, constants.VirtualButtonDown)
}

func TestHeldUpPastPageTopKeepsPillVisible(t *testing.T) {
	l := newTestList(t, 60, 50)
	l.State.VisibleStart = 50
	l.Layout(sdl.FRect{W: 600, H: 540})
	l.Update(frame)
	holdDirection(t, l, constants.VirtualButtonUp)
}

func TestSinglePressPastEdgeStillChases(t *testing.T) {
	l := laidOut(t, 30, 8)
	press(l, constants.VirtualButtonDown)
	prev := l.scrollOffset()
	pitch := l.RowPitch()
	for f := 0; f < 3; f++ {
		l.Update(frame)
		o := l.scrollOffset()
		if o <= prev || o >= pitch {
			t.Fatalf("frame %d offset %v after %v", f, o, prev)
		}
		prev = o
	}
}

func TestPillStartsOnSelectedRowWithoutSliding(t *testing.T) {
	l := newTestList(t, 30, 12)
	l.Layout(sdl.FRect{W: 600, H: 540})
	l.Update(frame)
	if l.pillRect().Y != rowY(l, l.State.Selected) {
		t.Fatalf("%v", l.pillRect())
	}
	if l.scrollOffset() != float32(l.State.VisibleStart)*l.RowPitch() {
		t.Fatalf("offset %v", l.scrollOffset())
	}
}

func TestPillSlidesOnSingleStep(t *testing.T) {
	l := laidOut(t, 30, 0)
	press(l, constants.VirtualButtonDown)
	l.Update(frame)
	y := l.pillRect().Y
	if y <= rowY(l, 0) || y >= rowY(l, 1) {
		t.Fatalf("pill %v not between rows", y)
	}
	settle(l)
	if got := l.pillRect().Y; got != rowY(l, 1) {
		t.Fatalf("settled pill y %v, want %v", got, rowY(l, 1))
	}
}

func TestPillWidthChasesText(t *testing.T) {
	l := laidOut(t, 30, 0)
	l.State.Items[1].Text = "A much longer row label"
	start := l.pillRect().W
	press(l, constants.VirtualButtonDown)
	l.Update(frame)
	mid := l.pillRect().W
	settle(l)
	end := l.pillRect().W
	if !(start < mid && mid < end) {
		t.Fatalf("widths %v %v %v", start, mid, end)
	}
	textW, _ := sizeText(l.Font, "A much longer row label")
	if end != textW+2*T().PillPaddingX {
		t.Fatalf("width %v", end)
	}
}

func TestPillWidthCappedByMaxPillFraction(t *testing.T) {
	l := newTestList(t, 3, 0)
	l.State.Items[0].Text = "A row label that is far too long to fit inside half of the list width"
	l.MaxPillFraction = 0.5
	l.Layout(sdl.FRect{W: 600, H: 540})
	l.Update(frame)
	if l.pillRect().W != 300 {
		t.Fatalf("width %v", l.pillRect().W)
	}
}

func TestWrapSnapsInsteadOfSweeping(t *testing.T) {
	l := laidOut(t, 30, 29)
	press(l, constants.VirtualButtonDown)
	l.Update(frame)
	if l.scrollOffset() != 0 || l.pillRect().Y != rowY(l, 0) {
		t.Fatal("wrap animated")
	}
}

func TestPageJumpSnaps(t *testing.T) {
	l := laidOut(t, 30, 0)
	press(l, constants.VirtualButtonRight)
	l.Update(frame)
	if l.State.Selected != 9 || l.State.VisibleStart != 9 {
		t.Fatalf("%+v", l.State)
	}
	if l.scrollOffset() != 9*l.RowPitch() || l.pillRect().Y != rowY(l, 9) {
		t.Fatalf("offset %v pill %v", l.scrollOffset(), l.pillRect())
	}
	press(l, constants.VirtualButtonLeft)
	l.Update(frame)
	if l.State.Selected != 0 || l.scrollOffset() != 0 || l.pillRect().Y != rowY(l, 0) {
		t.Fatalf("offset %v pill %v", l.scrollOffset(), l.pillRect())
	}
}

func TestScrollChasesOnStepPastPageEnd(t *testing.T) {
	l := laidOut(t, 30, 8)
	press(l, constants.VirtualButtonDown)
	l.Update(frame)
	pitch := l.RowPitch()
	if o := l.scrollOffset(); o <= 0 || o >= pitch {
		t.Fatalf("offset %v", o)
	}
	if l.pillRect().Y != screenRowY(l, 9) {
		t.Fatalf("pill %v row %v", l.pillRect(), screenRowY(l, 9))
	}
	settle(l)
	if l.scrollOffset() != pitch {
		t.Fatalf("offset %v", l.scrollOffset())
	}
}

func TestOldFarJumpDoesNotSnapLaterMoves(t *testing.T) {
	l := laidOut(t, 30, 29)
	press(l, constants.VirtualButtonDown)
	l.Update(frame)
	l.Layout(l.rect)
	l.State.Selected = 1
	l.Layout(l.rect)
	l.Update(frame)
	y := l.pillRect().Y
	if y <= rowY(l, 0) || y >= rowY(l, 1) {
		t.Fatalf("pill %v snapped on a stale jump", y)
	}
}

func TestRepeatedLayoutDoesNotSnap(t *testing.T) {
	l := laidOut(t, 30, 0)
	press(l, constants.VirtualButtonDown)
	l.Layout(sdl.FRect{W: 600, H: 540})
	l.Update(frame)
	y := l.pillRect().Y
	if y <= rowY(l, 0) || y >= rowY(l, 1) {
		t.Fatalf("pill %v snapped on an unchanged layout", y)
	}
}

func TestEmptyListDrawsNoPill(t *testing.T) {
	useTestTheme(t)
	d := newTestDrawer(t, 600, 540)
	l := newTestList(t, 0, 0)
	l.EmptyMessage = "Nothing\nhere"
	l.EmptyColor = white
	l.Layout(sdl.FRect{W: 600, H: 540})
	l.Update(frame)
	if l.pillRect().W != 0 || l.pillRect().H != 0 {
		t.Fatalf("pill %v", l.pillRect())
	}
	if press(l, constants.VirtualButtonDown); l.State.Selected != 0 {
		t.Fatal("empty list moved")
	}
	l.Draw(d)
	if litPixels(t, d, sdl.Rect{X: 0, Y: 0, W: 600, H: 200}) != 0 {
		t.Fatal("empty message not centered")
	}
	if litPixels(t, d, sdl.Rect{X: 200, Y: 200, W: 200, H: 140}) == 0 {
		t.Fatal("empty message not drawn")
	}
}

func TestShortListHasNoScroll(t *testing.T) {
	l := laidOut(t, 5, 0)
	for i := 0; i < 4; i++ {
		press(l, constants.VirtualButtonDown)
		settle(l)
		if l.scrollOffset() != 0 || l.State.VisibleStart != 0 {
			t.Fatalf("offset %v", l.scrollOffset())
		}
	}
	press(l, constants.VirtualButtonRight)
	settle(l)
	if l.scrollOffset() != 0 || l.State.Selected != 4 {
		t.Fatalf("offset %v %+v", l.scrollOffset(), l.State)
	}
}

func TestResizeRecomputesPageAndKeepsSelectionVisible(t *testing.T) {
	l := laidOut(t, 30, 8)
	if l.State.PageSize != 9 {
		t.Fatalf("page %d", l.State.PageSize)
	}
	l.Layout(sdl.FRect{Y: 40, W: 600, H: 250})
	if l.State.PageSize != 4 {
		t.Fatalf("page %d", l.State.PageSize)
	}
	if l.State.Selected < l.State.VisibleStart || l.State.Selected >= l.State.VisibleStart+4 {
		t.Fatalf("%+v", l.State)
	}
	l.Update(frame)
	if l.pillRect().Y != rowY(l, 8) || l.scrollOffset() != float32(l.State.VisibleStart)*l.RowPitch() {
		t.Fatalf("pill %v offset %v", l.pillRect(), l.scrollOffset())
	}
}

func TestFirstPressIsNotDebounced(t *testing.T) {
	l := laidOut(t, 30, 0)
	clock := time.Unix(5000, 0)
	l.now = func() time.Time { return clock }
	l.InputDelay = time.Second
	press(l, constants.VirtualButtonDown)
	if l.State.Selected != 1 {
		t.Fatal("first press debounced")
	}
	if !press(l, constants.VirtualButtonDown) || l.State.Selected != 1 {
		t.Fatal("second press not debounced")
	}
	clock = clock.Add(time.Second)
	press(l, constants.VirtualButtonDown)
	if l.State.Selected != 2 {
		t.Fatal("press after delay ignored")
	}
}

func TestRepeatPressMovesWithoutDebounce(t *testing.T) {
	l := laidOut(t, 30, 0)
	clock := time.Unix(5000, 0)
	l.now = func() time.Time { return clock }
	l.InputDelay = time.Second
	press(l, constants.VirtualButtonDown)
	for i := 0; i < 3; i++ {
		if !l.HandleInput(Event{Button: constants.VirtualButtonDown, Pressed: true, Repeat: true}) {
			t.Fatal("repeat not consumed")
		}
	}
	if l.State.Selected != 4 {
		t.Fatalf("selected %d", l.State.Selected)
	}
}

func TestNonDirectionalButtonsNotConsumed(t *testing.T) {
	l := laidOut(t, 30, 0)
	for _, b := range []constants.VirtualButton{constants.VirtualButtonA, constants.VirtualButtonB, constants.VirtualButtonStart} {
		if press(l, b) {
			t.Fatalf("button %v consumed", b)
		}
	}
	if l.HandleInput(Event{Button: constants.VirtualButtonDown}) {
		t.Fatal("release consumed")
	}
	if l.State.Selected != 0 {
		t.Fatal("moved")
	}
}

func TestSelectionChangesBeforeAnimationSettles(t *testing.T) {
	l := laidOut(t, 30, 0)
	var got []int
	l.OnSelect(func(i int, item *MenuItem) {
		if item != &l.State.Items[i] {
			t.Fatal("wrong item")
		}
		got = append(got, i)
	})
	press(l, constants.VirtualButtonDown)
	if l.State.Selected != 1 || len(got) != 1 || got[0] != 1 {
		t.Fatalf("selected %d calls %v", l.State.Selected, got)
	}
	if l.pillRect().Y != rowY(l, 0) {
		t.Fatal("pill moved before Update")
	}
	press(l, constants.VirtualButtonUp)
	press(l, constants.VirtualButtonUp)
	if l.State.Selected != 29 || len(got) != 3 {
		t.Fatalf("selected %d calls %v", l.State.Selected, got)
	}
}

func TestReorderMovesItem(t *testing.T) {
	l := laidOut(t, 30, 0)
	l.State.Reorder = true
	press(l, constants.VirtualButtonDown)
	if l.State.Selected != 1 || l.State.Items[1].Text != "Item 01" {
		t.Fatalf("%+v", l.State.Items[:2])
	}
}

func TestDrawClipsToListRect(t *testing.T) {
	useTestTheme(t)
	d := newTestDrawer(t, 600, 600)
	l := newTestList(t, 30, 0)
	l.Layout(sdl.FRect{Y: 30, W: 600, H: 500})
	l.Update(frame)
	press(l, constants.VirtualButtonDown)
	for i := 0; i < 9; i++ {
		press(l, constants.VirtualButtonDown)
	}
	l.Update(frame)
	l.Draw(d)
	if litPixels(t, d, sdl.Rect{X: 0, Y: 0, W: 600, H: 30}) != 0 {
		t.Fatal("drew above the list")
	}
	if litPixels(t, d, sdl.Rect{X: 0, Y: 530, W: 600, H: 70}) != 0 {
		t.Fatal("drew below the list")
	}
	if litPixels(t, d, sdl.Rect{X: 0, Y: 30, W: 600, H: 500}) == 0 {
		t.Fatal("nothing drawn")
	}
}

func TestDrawLeavesPartialRowBelowLastPageRowEmpty(t *testing.T) {
	useTestTheme(t)
	d := newTestDrawer(t, 600, 300)
	l := newTestList(t, 30, 0)
	l.Layout(sdl.FRect{W: 600, H: 150})
	settle(l)
	l.Draw(d)
	if litPixels(t, d, sdl.Rect{X: 0, Y: 120, W: 600, H: 30}) != 0 {
		t.Fatal("drew a partial row below the page")
	}
	if litPixels(t, d, sdl.Rect{X: 0, Y: 60, W: 600, H: 60}) == 0 {
		t.Fatal("second row not drawn")
	}
}

func TestListZeroOrNegativeMarqueeSpeedFallsBackToTheme(t *testing.T) {
	for _, v := range []float32{0, -5} {
		l := newTestList(t, 3, 0)
		l.State.Items[0].Text = strings.Repeat("Long text ", 20)
		l.MarqueeSpeed = v
		l.Layout(sdl.FRect{W: 300, H: 540})
		l.Update(frame)
		l.Update(T().MarqueePause + 100*time.Millisecond)
		if l.marquee.Offset() <= 0 {
			t.Fatalf("speed %v stopped the marquee", v)
		}
	}
}

func TestStructLiteralListScrollsAtThemeSpeed(t *testing.T) {
	items := items(3)
	items[0].Text = strings.Repeat("Long text ", 20)
	l := &List{State: NewListState(items, 0, 0, false), Font: internal.LoadTestFont(18), Scroll: true, MaxPillFraction: 1}
	l.Layout(sdl.FRect{W: 300, H: 540})
	l.Update(frame)
	l.Update(T().MarqueePause + 100*time.Millisecond)
	if l.marquee.Offset() <= 0 {
		t.Fatal("struct literal list did not scroll")
	}
}

func TestListWithoutScrollEllipsizesFocusedRow(t *testing.T) {
	l := newTestList(t, 3, 0)
	if !l.Scroll {
		t.Fatal("NewList does not scroll by default")
	}
	l.State.Items[0].Text = strings.Repeat("Long text ", 20)
	l.Scroll = false
	l.Layout(sdl.FRect{W: 300, H: 180})
	for i := 0; i < 5000/16; i++ {
		l.Update(frame)
	}
	if l.marquee.Offset() != 0 {
		t.Fatalf("offset %v", l.marquee.Offset())
	}
	text, scrolling := l.focusedText(l.State.RowText(0), l.maxTextW())
	if scrolling || !strings.HasSuffix(text, "…") {
		t.Fatalf("scrolling %v text %q", scrolling, text)
	}
}

func TestStructLiteralListPressDoesNotPanic(t *testing.T) {
	l := &List{State: &ListState{Items: items(5)}, Font: internal.LoadTestFont(18)}
	l.Layout(sdl.FRect{W: 600, H: 540})
	l.Update(frame)
	if !press(l, constants.VirtualButtonDown) || l.State.Selected != 1 {
		t.Fatalf("selected %d", l.State.Selected)
	}
	l.State.MultiSelect = true
	l.State.Reorder = true
	press(l, constants.VirtualButtonDown)
	if l.State.Selected != 2 {
		t.Fatalf("selected %d", l.State.Selected)
	}
}

func TestPillFilledWithoutShapeAtlas(t *testing.T) {
	useTestTheme(t)
	if internal.Shapes() != nil {
		t.Fatal("test expects no shape atlas")
	}
	d := newTestDrawer(t, 600, 300)
	l := newTestList(t, 5, 0)
	l.Layout(sdl.FRect{W: 600, H: 300})
	settle(l)
	l.Draw(d)
	pad := int32(T().TextPaddingX)
	area := sdl.Rect{X: 2, Y: 5, W: pad - 4, H: int32(T().RowHeight) - 10}
	if got := litPixels(t, d, area); got != int(area.W*area.H) {
		t.Fatalf("pill area lit %d of %d", got, area.W*area.H)
	}
}

func TestWidthChangeKeepsSlide(t *testing.T) {
	l := laidOut(t, 30, 0)
	press(l, constants.VirtualButtonDown)
	l.Layout(sdl.FRect{W: 400, H: 540})
	l.Update(frame)
	if y := l.pillRect().Y; y <= rowY(l, 0) || y >= rowY(l, 1) {
		t.Fatalf("pill %v snapped on a width change", y)
	}
}

func TestHeightChangeSnaps(t *testing.T) {
	l := laidOut(t, 30, 0)
	press(l, constants.VirtualButtonDown)
	l.Layout(sdl.FRect{W: 600, H: 480})
	l.Update(frame)
	if y := l.pillRect().Y; y != rowY(l, 1) {
		t.Fatalf("pill %v did not snap on a height change", y)
	}
}

func TestListNegativePauseMeansNoPause(t *testing.T) {
	l := newTestList(t, 3, 0)
	l.State.Items[0].Text = strings.Repeat("Long text ", 20)
	l.MarqueePause = -1
	l.Layout(sdl.FRect{W: 300, H: 540})
	l.Update(frame)
	l.Update(100 * time.Millisecond)
	if l.marquee.Offset() <= 0 {
		t.Fatal("negative pause still paused")
	}
}

func TestListZeroPauseUsesTheme(t *testing.T) {
	l := newTestList(t, 3, 0)
	l.State.Items[0].Text = strings.Repeat("Long text ", 20)
	l.MarqueePause = 0
	l.Layout(sdl.FRect{W: 300, H: 540})
	l.Update(frame)
	l.Update(100 * time.Millisecond)
	if l.marquee.Offset() != 0 {
		t.Fatal("zero pause did not use the theme pause")
	}
}

func TestNewListLeavesMarqueeFieldsZero(t *testing.T) {
	l := NewList(NewListState(items(1), 0, 0, false), internal.LoadTestFont(18))
	if l.MarqueeSpeed != 0 || l.MarqueePause != 0 {
		t.Fatalf("speed %v pause %v", l.MarqueeSpeed, l.MarqueePause)
	}
}

func TestScrolledPillAndFocusedTextUseWholePixels(t *testing.T) {
	old := T()
	defer SetTokens(old)
	SetTokens(DefaultTokens().Scaled(0.625))
	l := newTestList(t, 30, 0)
	l.Layout(sdl.FRect{X: 12.5, Y: 40.25, W: 400.5, H: 266.2})
	l.Update(frame)
	for l.State.Selected < l.State.PageSize-1 {
		press(l, constants.VirtualButtonDown)
	}
	settle(l)
	press(l, constants.VirtualButtonDown)
	l.Update(frame)
	if o := l.scrollOffset(); o == float32(math.Trunc(float64(o))) {
		t.Fatalf("offset %v is not mid-animation", o)
	}
	pill := l.pillRect()
	if !wholeRect(pill) {
		t.Fatalf("pill %+v", pill)
	}
	sel := l.State.Selected
	want := l.rect.Y + float32(sel)*l.RowPitch() - float32(math.Round(float64(l.scrollOffset())))
	if pill.Y != want || l.rowTop(sel) != pill.Y {
		t.Fatalf("pill %v row %v want %v", pill.Y, l.rowTop(sel), want)
	}
	_, h := sizeText(l.Font, l.State.RowText(sel))
	text := l.rowTextRect(l.rect.X+T().TextPaddingX, l.rowTop(sel), 0, int32(h))
	if !wholeRect(text) || text.Y != pill.Y+float32(math.Round(float64((pill.H-h)/2))) {
		t.Fatalf("text %+v pill %+v", text, pill)
	}
}

func TestTextWidthLeavesRoomForValue(t *testing.T) {
	l := laidOut(t, 3, 0)
	item := MenuItem{Text: "Pokemon", Value: "First sync"}
	valueW, _ := sizeText(l.Font, item.Value)
	if l.textW(item) > l.maxTextW()-valueW {
		t.Fatalf("textW %v maxTextW %v value %v", l.textW(item), l.maxTextW(), valueW)
	}
	if l.textW(MenuItem{Text: "Pokemon"}) != l.maxTextW() {
		t.Fatalf("textW without value %v", l.textW(MenuItem{Text: "Pokemon"}))
	}
}

func TestValueWidthCapped(t *testing.T) {
	l := laidOut(t, 3, 0)
	item := MenuItem{Text: "Pokemon", Value: strings.Repeat("v", 200)}
	if w := l.valueW(item); w > 0.4*l.maxTextW() || w <= 0 {
		t.Fatalf("valueW %v maxTextW %v", w, l.maxTextW())
	}
	if l.valueW(MenuItem{Text: "Pokemon"}) != 0 {
		t.Fatal("valueW without value is not 0")
	}
}

func TestPillSpansRowWhenValueSet(t *testing.T) {
	l := newTestList(t, 3, 0)
	l.State.Items[0].Value = "First sync"
	l.Layout(sdl.FRect{W: 600, H: 540})
	l.Update(frame)
	if l.pillRect().W != l.maxPillW() {
		t.Fatalf("pill %v want %v", l.pillRect().W, l.maxPillW())
	}
}

func TestNoPillOnHeaderOnlyList(t *testing.T) {
	headers := items(3)
	for i := range headers {
		headers[i].Header = true
	}
	l := NewList(NewListState(headers, 0, 0, false), internal.LoadTestFont(18))
	l.Layout(sdl.FRect{W: 600, H: 540})
	l.Update(frame)
	if l.pillRect().W != 0 {
		t.Fatalf("pill %v", l.pillRect())
	}
}

func TestMarqueeBoxShrinksForValue(t *testing.T) {
	l := newTestList(t, 3, 0)
	l.State.Items[0].Text = strings.Repeat("Long text ", 20)
	l.State.Items[0].Value = "First sync"
	l.Layout(sdl.FRect{W: 600, H: 540})
	l.Update(frame)
	if want := l.textW(l.State.Items[0]); l.marqueeW != want {
		t.Fatalf("marquee box %v want %v", l.marqueeW, want)
	}
}

func TestFitCacheHoldsSeveralWidths(t *testing.T) {
	l := laidOut(t, 3, 0)
	l.fitText("Alpha", 100)
	l.fitText("Beta", 50)
	l.fitText("Alpha", 100)
	if len(l.fit) != 2 {
		t.Fatalf("cache has %d entries", len(l.fit))
	}
}

func TestHeaderDrawsRuleWithoutPill(t *testing.T) {
	useTestTheme(t)
	d := newTestDrawer(t, 600, 300)
	rows := []MenuItem{{Text: "Hdr", Header: true}, {Text: "Row"}}
	l := NewList(NewListState(rows, 1, 0, false), internal.LoadTestFont(18))
	l.Layout(sdl.FRect{W: 600, H: 300})
	settle(l)
	l.Draw(d)
	rowH := int32(T().RowHeight)
	if got := litPixels(t, d, sdl.Rect{X: 2, Y: 5, W: int32(T().TextPaddingX) - 4, H: rowH - 10}); got != 0 {
		t.Fatalf("header row has a pill, lit %d", got)
	}
	if got := litPixels(t, d, sdl.Rect{X: 300, Y: rowH/2 - 2, W: 200, H: 4}); got == 0 {
		t.Fatal("header rule not drawn")
	}
	if got := litPixels(t, d, sdl.Rect{X: 300, Y: 0, W: 200, H: rowH/2 - 3}); got != 0 {
		t.Fatalf("header rule thicker than expected, lit %d", got)
	}
}

func TestValueDrawnAtRightOfTextBox(t *testing.T) {
	useTestTheme(t)
	d := newTestDrawer(t, 600, 300)
	rows := []MenuItem{{Text: "Row"}, {Text: "Other", Value: "Done"}}
	l := NewList(NewListState(rows, 0, 0, false), internal.LoadTestFont(18))
	l.Layout(sdl.FRect{W: 600, H: 300})
	settle(l)
	l.Draw(d)
	rowH := int32(T().RowHeight)
	right := int32(l.rect.X + l.maxPillW() - T().PillPaddingX)
	if got := litPixels(t, d, sdl.Rect{X: right - 60, Y: rowH, W: 60, H: rowH}); got == 0 {
		t.Fatal("value not drawn at the right")
	}
	if got := litPixels(t, d, sdl.Rect{X: 200, Y: rowH, W: right - 260, H: rowH}); got != 0 {
		t.Fatalf("gap between text and value lit %d", got)
	}
}
