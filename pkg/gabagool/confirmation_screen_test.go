package gabagool

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

type confirmHarness struct {
	s   *ConfirmationScreen
	now time.Time
}

func newConfirmHarness(t *testing.T, opts MessageOptions) *confirmHarness {
	t.Helper()
	useTestUI(t)
	h := &confirmHarness{now: time.Unix(1000, 0)}
	h.s = NewConfirmationScreen("Are you sure?", []FooterHelpItem{{ButtonName: "A", HelpText: "Yes"}}, opts)
	h.s.now = func() time.Time { return h.now }
	t.Cleanup(h.s.Close)
	return h
}

func (h *confirmHarness) press(b constants.VirtualButton) Outcome {
	return h.s.HandleInput(ui.Event{Button: b, Pressed: true})
}

func TestConfirmationButtons(t *testing.T) {
	tests := []struct {
		name      string
		opts      MessageOptions
		button    constants.VirtualButton
		done      bool
		confirmed bool
	}{
		{"A confirms", MessageOptions{}, constants.VirtualButtonA, true, true},
		{"Start confirms", MessageOptions{}, constants.VirtualButtonStart, true, true},
		{"B cancels", MessageOptions{}, constants.VirtualButtonB, true, false},
		{"A ignored with custom confirm", MessageOptions{ConfirmButton: constants.VirtualButtonX}, constants.VirtualButtonA, false, false},
		{"X confirms with custom confirm", MessageOptions{ConfirmButton: constants.VirtualButtonX}, constants.VirtualButtonX, true, true},
		{"Y cancels with custom cancel", MessageOptions{CancelButton: constants.VirtualButtonY}, constants.VirtualButtonY, true, false},
		{"B ignored with custom cancel", MessageOptions{CancelButton: constants.VirtualButtonY}, constants.VirtualButtonB, false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newConfirmHarness(t, tc.opts)
			o := h.press(tc.button)
			if o.Done != tc.done || o.Err != nil {
				t.Fatalf("outcome %+v", o)
			}
			if !tc.done {
				return
			}
			res, err := h.s.Result()
			if tc.confirmed {
				if err != nil || res == nil || !res.Confirmed {
					t.Fatalf("result %+v err %v", res, err)
				}
				return
			}
			if res != nil || !errors.Is(err, ErrCancelled) {
				t.Fatalf("result %+v err %v", res, err)
			}
		})
	}
	t.Run("repeat of Up does nothing", func(t *testing.T) {
		h := newConfirmHarness(t, MessageOptions{})
		o := h.s.HandleInput(ui.Event{Button: constants.VirtualButtonUp, Pressed: true, Repeat: true})
		if o.Done || o.Err != nil {
			t.Fatalf("outcome %+v", o)
		}
	})
	t.Run("release does nothing", func(t *testing.T) {
		h := newConfirmHarness(t, MessageOptions{})
		if o := h.s.HandleInput(ui.Event{Button: constants.VirtualButtonA}); o.Done {
			t.Fatalf("outcome %+v", o)
		}
	})
}

func TestConfirmationDebounce(t *testing.T) {
	h := newConfirmHarness(t, MessageOptions{})
	t0 := h.now
	if o := h.press(constants.VirtualButtonX); o.Done {
		t.Fatalf("X ended %+v", o)
	}
	h.now = t0.Add(constants.DefaultInputDelay / 2)
	if o := h.press(constants.VirtualButtonA); o.Done {
		t.Fatalf("A ended inside the debounce %+v", o)
	}
	h.now = t0.Add(constants.DefaultInputDelay)
	if o := h.press(constants.VirtualButtonA); !o.Done {
		t.Fatalf("A did not end after the debounce %+v", o)
	}
}

func TestConfirmationFinish(t *testing.T) {
	h := newConfirmHarness(t, MessageOptions{})
	res, err := h.s.finish(ErrQuit)
	if res != nil || !errors.Is(err, ErrCancelled) {
		t.Fatalf("quit gave %+v, %v", res, err)
	}
	boom := errors.New("x")
	res, err = h.s.finish(boom)
	if res != nil || err != boom {
		t.Fatalf("error gave %+v, %v", res, err)
	}
	h.press(constants.VirtualButtonA)
	res, err = h.s.finish(nil)
	if err != nil || res == nil || !res.Confirmed {
		t.Fatalf("confirmed gave %+v, %v", res, err)
	}
}

func TestConfirmationStacksImageAboveMessage(t *testing.T) {
	useRunWindow(t)
	tex, err := internal.GetWindow().Renderer.CreateTexture(sdl.PIXELFORMAT_RGBA8888, sdl.TEXTUREACCESS_STATIC, 100, 50)
	if err != nil {
		t.Skipf("no texture: %v", err)
	}
	message := strings.Join([]string{"one", "two", "three", "four", "five", "six"}, "\n")
	s := NewConfirmationScreen(message, []FooterHelpItem{{ButtonName: "A", HelpText: "Yes"}}, MessageOptions{})
	defer s.Close()
	s.image = &imageView{tex: tex, w: 100, h: 50, maxW: 640 / 1.75, maxH: 480 / 1.75, upscale: true}
	root := s.Root()
	root.Layout(sdl.FRect{W: 640, H: 480})

	tk := ui.T()
	img := s.image.rect
	msg := s.Message.Bounds()
	if img.W <= 100 || img.H <= 50 {
		t.Fatalf("image not upscaled: %+v", img)
	}
	if img.Y+img.H+tk.SpaceXL > msg.Y {
		t.Fatalf("image %+v and gap overlap message %+v", img, msg)
	}
	statusH := s.StatusBar.Measure(ui.Constraints{MaxW: 600, MaxH: ui.Unbounded}).H
	footerH := s.Footer.Measure(ui.Constraints{MaxW: 600, MaxH: ui.Unbounded}).H
	areaTop := tk.ScreenMargin + statusH + tk.FooterGap
	footerTop := 480 - tk.ScreenMargin - footerH
	areaBottom := footerTop - tk.FooterGap
	top := img.Y - areaTop
	bottom := areaBottom - (msg.Y + msg.H)
	if top < 0 || bottom < 0 {
		t.Fatalf("group leaves the content area: top %v bottom %v", top, bottom)
	}
	if d := top - bottom; d > 1 || d < -1 {
		t.Fatalf("margins differ: top %v bottom %v", top, bottom)
	}
	if msg.Y+msg.H > footerTop {
		t.Fatalf("message %+v overlaps footer at %v", msg, footerTop)
	}
	if lines := s.Message.Lines(msg.W); len(lines) != 6 {
		t.Fatalf("lines %q", lines)
	}
}

func TestConfirmationImageWithoutMessageStaysCentered(t *testing.T) {
	useRunWindow(t)
	tex, err := internal.GetWindow().Renderer.CreateTexture(sdl.PIXELFORMAT_RGBA8888, sdl.TEXTUREACCESS_STATIC, 100, 50)
	if err != nil {
		t.Skipf("no texture: %v", err)
	}
	s := NewConfirmationScreen("", nil, MessageOptions{})
	defer s.Close()
	s.image = &imageView{tex: tex, w: 100, h: 50, maxW: 640 / 1.75, maxH: 480 / 1.75, upscale: true}
	root := s.Root()
	root.Layout(sdl.FRect{W: 640, H: 480})

	tk := ui.T()
	img := s.image.rect
	statusH := s.StatusBar.Measure(ui.Constraints{MaxW: 600, MaxH: ui.Unbounded}).H
	footerH := s.Footer.Measure(ui.Constraints{MaxW: 600, MaxH: ui.Unbounded}).H
	areaTop := tk.ScreenMargin + statusH + tk.FooterGap
	areaBottom := 480 - tk.ScreenMargin - footerH - tk.FooterGap
	top := img.Y - areaTop
	bottom := areaBottom - (img.Y + img.H)
	if d := top - bottom; d > 1 || d < -1 {
		t.Fatalf("image off center: top %v bottom %v", top, bottom)
	}
}
