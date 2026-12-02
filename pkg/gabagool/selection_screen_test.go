package gabagool

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

type selectionHarness struct {
	s   *SelectionScreen
	now time.Time
}

func newSelectionHarness(t *testing.T, n int, settings SelectionMessageSettings) *selectionHarness {
	t.Helper()
	useTestUI(t)
	opts := make([]SelectionOption, n)
	for i := range opts {
		opts[i] = SelectionOption{DisplayName: fmt.Sprintf("Option %d", i), Value: i * 10}
	}
	h := &selectionHarness{now: time.Unix(1000, 0)}
	h.s = NewSelectionScreen("Pick one", opts, []FooterHelpItem{{ButtonName: "A", HelpText: "Select"}}, settings)
	h.s.now = func() time.Time { return h.now }
	return h
}

func (h *selectionHarness) press(b constants.VirtualButton) Outcome {
	h.now = h.now.Add(constants.DefaultInputDelay)
	return h.s.HandleInput(ui.Event{Button: b, Pressed: true})
}

func TestSelectionNavigationWraps(t *testing.T) {
	h := newSelectionHarness(t, 5, SelectionMessageSettings{})
	h.press(constants.VirtualButtonLeft)
	if h.s.carousel.selected != 4 || h.s.carousel.start != 3 {
		t.Fatalf("left: selected %d start %d", h.s.carousel.selected, h.s.carousel.start)
	}
	h.press(constants.VirtualButtonRight)
	if h.s.carousel.selected != 0 || h.s.carousel.start != 4 {
		t.Fatalf("right: selected %d start %d", h.s.carousel.selected, h.s.carousel.start)
	}
	for i := 0; i < 4; i++ {
		h.press(constants.VirtualButtonRight)
	}
	h.press(constants.VirtualButtonRight)
	if h.s.carousel.selected != 0 {
		t.Fatalf("selected %d", h.s.carousel.selected)
	}
}

func TestSelectionTwoOptionsStayInPlace(t *testing.T) {
	h := newSelectionHarness(t, 2, SelectionMessageSettings{})
	h.press(constants.VirtualButtonRight)
	h.press(constants.VirtualButtonRight)
	if h.s.carousel.start != 0 || h.s.carousel.selected != 0 {
		t.Fatalf("selected %d start %d", h.s.carousel.selected, h.s.carousel.start)
	}
}

func TestSelectionInitialOutOfRange(t *testing.T) {
	for _, initial := range []int{7, -1} {
		h := newSelectionHarness(t, 3, SelectionMessageSettings{InitialSelection: initial})
		if h.s.carousel.selected != 0 {
			t.Fatalf("initial %d selected %d", initial, h.s.carousel.selected)
		}
	}
	h := newSelectionHarness(t, 5, SelectionMessageSettings{InitialSelection: 2})
	if h.s.carousel.selected != 2 || h.s.carousel.start != 1 {
		t.Fatalf("selected %d start %d", h.s.carousel.selected, h.s.carousel.start)
	}
}

func TestSelectionButtons(t *testing.T) {
	for _, b := range []constants.VirtualButton{constants.VirtualButtonA, constants.VirtualButtonStart} {
		h := newSelectionHarness(t, 3, SelectionMessageSettings{})
		h.press(constants.VirtualButtonRight)
		if o := h.press(b); !o.Done {
			t.Fatalf("button %v did not finish", b)
		}
		res, err := h.s.Result()
		if err != nil || res == nil || res.SelectedIndex != 1 || res.SelectedValue != 10 {
			t.Fatalf("result %+v err %v", res, err)
		}
	}
	h := newSelectionHarness(t, 3, SelectionMessageSettings{})
	if o := h.press(constants.VirtualButtonB); !o.Done {
		t.Fatal("B did not finish")
	}
	res, err := h.s.Result()
	if res != nil || !errors.Is(err, ErrCancelled) {
		t.Fatalf("result %+v err %v", res, err)
	}

	h = newSelectionHarness(t, 3, SelectionMessageSettings{DisableBackButton: true})
	if o := h.press(constants.VirtualButtonB); o.Done {
		t.Fatal("B finished with back disabled")
	}

	h = newSelectionHarness(t, 3, SelectionMessageSettings{ConfirmButton: constants.VirtualButtonX, BackButton: constants.VirtualButtonY})
	if o := h.press(constants.VirtualButtonA); o.Done {
		t.Fatal("A finished with custom confirm")
	}
	if o := h.press(constants.VirtualButtonB); o.Done {
		t.Fatal("B finished with custom back")
	}
	if o := h.press(constants.VirtualButtonX); !o.Done {
		t.Fatal("X did not confirm")
	}

	h = newSelectionHarness(t, 3, SelectionMessageSettings{})
	h.now = h.now.Add(constants.DefaultInputDelay)
	h.s.HandleInput(ui.Event{Button: constants.VirtualButtonRight, Pressed: true, Repeat: true})
	if h.s.carousel.selected != 0 {
		t.Fatalf("repeat moved selection to %d", h.s.carousel.selected)
	}

	h = newSelectionHarness(t, 3, SelectionMessageSettings{})
	h.press(constants.VirtualButtonRight)
	h.now = h.now.Add(constants.DefaultInputDelay / 2)
	h.s.HandleInput(ui.Event{Button: constants.VirtualButtonRight, Pressed: true})
	if h.s.carousel.selected != 1 {
		t.Fatalf("debounced press moved selection to %d", h.s.carousel.selected)
	}

	h = newSelectionHarness(t, 3, SelectionMessageSettings{})
	res, err = h.s.finish(ErrQuit)
	if res != nil || !errors.Is(err, ErrCancelled) {
		t.Fatalf("quit gave %+v, %v", res, err)
	}
}

func TestSelectionEmptyCancels(t *testing.T) {
	res, err := SelectionMessage("m", nil, nil, SelectionMessageSettings{})
	if res != nil || !errors.Is(err, ErrCancelled) {
		t.Fatalf("result %+v err %v", res, err)
	}
	useRunWindow(t)
	sc := NewSelectionScreen("m", nil, nil, SelectionMessageSettings{})
	sc.HandleInput(ui.Event{Button: constants.VirtualButtonA, Pressed: true})
	res, err = sc.Result()
	if res != nil || !errors.Is(err, ErrCancelled) {
		t.Fatalf("direct result %+v err %v", res, err)
	}
}

func TestSelectionCarouselDoesNotMove(t *testing.T) {
	useRunWindow(t)
	opts := []SelectionOption{
		{DisplayName: "One"},
		{DisplayName: "Two", Description: "a long description that will certainly wrap across several lines because it keeps going and going and going and going and going and going and going and going"},
	}
	s := NewSelectionScreen("Short", opts, nil, SelectionMessageSettings{})
	root := s.Root()
	root.Layout(sdl.FRect{W: 640, H: 480})
	before := s.carousel.rect
	if before.Y != float32(int32(before.Y)) {
		t.Fatalf("carousel not on a whole pixel: %+v", before)
	}
	s.HandleInput(ui.Event{Button: constants.VirtualButtonRight, Pressed: true})
	root = s.Root()
	root.Layout(sdl.FRect{W: 640, H: 480})
	after := s.carousel.rect
	if before.Y != after.Y {
		t.Fatalf("carousel moved from %v to %v", before.Y, after.Y)
	}
	if lines := s.Message.Lines(s.Message.Bounds().W); len(lines) < 3 {
		t.Fatalf("description did not wrap: %q", lines)
	}
}

func TestSelectionCarouselFitsWidth(t *testing.T) {
	useRunWindow(t)
	opts := []SelectionOption{
		{DisplayName: "North America and the Caribbean"},
		{DisplayName: "Europe"},
		{DisplayName: "Japan"},
	}
	s := NewSelectionScreen("Region", opts, nil, SelectionMessageSettings{})
	s.Root().Layout(sdl.FRect{W: 640, H: 480})
	m := s.carousel.metrics(s.carousel.rect.W)
	if s.carousel.rect.W > 640 || m.total() > s.carousel.rect.W {
		t.Fatalf("carousel %v wide with content %v, overflows", s.carousel.rect.W, m.total())
	}
	if m.slot != float32(int32(m.slot)) || m.slot <= 0 {
		t.Fatalf("slot %v not a positive whole pixel", m.slot)
	}
}
