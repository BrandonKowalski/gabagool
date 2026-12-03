package gabagool

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

type kbHarness struct {
	t   *testing.T
	s   *KeyboardScreen
	now time.Time
}

func newKbHarness(t *testing.T, s *KeyboardScreen) *kbHarness {
	t.Helper()
	h := &kbHarness{t: t, s: s, now: time.Unix(1000, 0)}
	s.now = func() time.Time { return h.now }
	t.Cleanup(func() {
		s.Field.Close()
		s.Keyboard.Close()
	})
	h.frame()
	return h
}

func newKbScreen(t *testing.T, text string, layout KeyboardLayout, shortcuts []URLShortcut) *kbHarness {
	t.Helper()
	useTestUI(t)
	return newKbHarness(t, NewKeyboardScreen(text, "Close", layout, shortcuts))
}

func (h *kbHarness) frame() {
	h.s.Tick(testFrame)
	root := h.s.Root()
	root.Layout(sdl.FRect{W: 640, H: 480})
	root.Update(testFrame)
}

func (h *kbHarness) down(b constants.VirtualButton) Outcome {
	return h.s.HandleInput(ui.Event{Button: b, Pressed: true})
}

func (h *kbHarness) up(b constants.VirtualButton) {
	h.s.HandleInput(ui.Event{Button: b})
}

func (h *kbHarness) repeat(b constants.VirtualButton) Outcome {
	return h.s.HandleInput(ui.Event{Button: b, Pressed: true, Repeat: true})
}

func (h *kbHarness) press(bs ...constants.VirtualButton) Outcome {
	var o Outcome
	for _, b := range bs {
		h.now = h.now.Add(200 * time.Millisecond)
		o = h.down(b)
		h.up(b)
		h.frame()
	}
	return o
}

func (h *kbHarness) typed() string {
	h.t.Helper()
	before := h.s.Field.Text()
	h.press(constants.VirtualButtonA)
	after := h.s.Field.Text()
	if len(after) < len(before) || after[:len(before)] != before {
		h.t.Fatalf("A changed %q to %q", before, after)
	}
	return after[len(before):]
}

func (h *kbHarness) text() string { return h.s.Field.Text() }

func (h *kbHarness) wantText(want string) {
	h.t.Helper()
	if got := h.text(); got != want {
		h.t.Fatalf("text %q, want %q", got, want)
	}
}

const (
	kbUp     = constants.VirtualButtonUp
	kbDown   = constants.VirtualButtonDown
	kbLeft   = constants.VirtualButtonLeft
	kbRight  = constants.VirtualButtonRight
	kbA      = constants.VirtualButtonA
	kbB      = constants.VirtualButtonB
	kbX      = constants.VirtualButtonX
	kbY      = constants.VirtualButtonY
	kbSelect = constants.VirtualButtonSelect
	kbStart  = constants.VirtualButtonStart
	kbMenu   = constants.VirtualButtonMenu
	kbL1     = constants.VirtualButtonL1
	kbR1     = constants.VirtualButtonR1
)

func TestKeyboardScreenButtons(t *testing.T) {
	t.Run("A types the selected key", func(t *testing.T) {
		h := newKbScreen(t, "", KeyboardLayoutGeneral, nil)
		if o := h.press(kbA); o.Done {
			t.Fatal("A on a letter should not finish")
		}
		h.wantText("1")
	})
	t.Run("A on backspace deletes", func(t *testing.T) {
		h := newKbScreen(t, "ab", KeyboardLayoutGeneral, nil)
		h.press(kbDown, kbDown, kbDown, kbLeft, kbA)
		h.wantText("a")
	})
	t.Run("A on shift toggles shift", func(t *testing.T) {
		h := newKbScreen(t, "", KeyboardLayoutGeneral, nil)
		h.press(kbDown, kbDown, kbDown, kbA, kbUp, kbUp, kbA)
		h.wantText("Q")
	})
	t.Run("A on symbols toggles symbols", func(t *testing.T) {
		h := newKbScreen(t, "", KeyboardLayoutGeneral, nil)
		h.press(kbDown, kbDown, kbDown, kbDown, kbA, kbDown, kbA)
		h.wantText("!")
	})
	t.Run("A on enter finishes with the text", func(t *testing.T) {
		h := newKbScreen(t, "hi", KeyboardLayoutGeneral, nil)
		h.press(kbDown, kbDown, kbDown, kbDown, kbLeft)
		if o := h.press(kbA); !o.Done || o.Err != nil {
			t.Fatalf("%+v", o)
		}
		res, err := h.s.Result()
		if err != nil || res == nil || res.Text != "hi" {
			t.Fatalf("%+v %v", res, err)
		}
	})
	t.Run("B backspaces", func(t *testing.T) {
		h := newKbScreen(t, "ab", KeyboardLayoutGeneral, nil)
		if o := h.press(kbB); o.Done {
			t.Fatal("B should not finish")
		}
		h.wantText("a")
	})
	t.Run("X types a space on General", func(t *testing.T) {
		h := newKbScreen(t, "a", KeyboardLayoutGeneral, nil)
		h.press(kbX)
		h.wantText("a ")
	})
	t.Run("X toggles symbols on URL", func(t *testing.T) {
		h := newKbScreen(t, "", KeyboardLayoutURL, nil)
		h.press(kbX)
		h.wantText("")
		if got := h.typed(); got != "http://" {
			t.Fatalf("typed %q", got)
		}
	})
	t.Run("X does nothing on Numeric", func(t *testing.T) {
		h := newKbScreen(t, "5", KeyboardLayoutNumeric, nil)
		h.press(kbX)
		h.wantText("5")
		if got := h.typed(); got != "1" {
			t.Fatalf("typed %q", got)
		}
	})
	t.Run("Select toggles shift", func(t *testing.T) {
		h := newKbScreen(t, "", KeyboardLayoutGeneral, nil)
		h.press(kbSelect, kbDown)
		if got := h.typed(); got != "Q" {
			t.Fatalf("typed %q", got)
		}
		h.press(kbSelect)
		if got := h.typed(); got != "q" {
			t.Fatalf("typed %q", got)
		}
	})
	t.Run("Select does nothing on Numeric", func(t *testing.T) {
		h := newKbScreen(t, "", KeyboardLayoutNumeric, nil)
		h.press(kbSelect)
		if got := h.typed(); got != "1" {
			t.Fatalf("typed %q", got)
		}
	})
	t.Run("L1 and R1 move the cursor", func(t *testing.T) {
		h := newKbScreen(t, "ab", KeyboardLayoutGeneral, nil)
		h.press(kbL1)
		if c := h.s.Field.Cursor(); c != 1 {
			t.Fatalf("cursor %d", c)
		}
		h.press(kbA)
		h.wantText("a1b")
		h.press(kbR1)
		if c := h.s.Field.Cursor(); c != 3 {
			t.Fatalf("cursor %d", c)
		}
	})
	t.Run("Start finishes with the text", func(t *testing.T) {
		h := newKbScreen(t, "", KeyboardLayoutGeneral, nil)
		if o := h.press(kbStart); !o.Done || o.Err != nil {
			t.Fatalf("%+v", o)
		}
		res, err := h.s.Result()
		if err != nil || res == nil || res.Text != "" {
			t.Fatalf("%+v %v", res, err)
		}
	})
	t.Run("Y cancels", func(t *testing.T) {
		h := newKbScreen(t, "abc", KeyboardLayoutGeneral, nil)
		if o := h.press(kbY); !o.Done || o.Err != nil {
			t.Fatalf("%+v", o)
		}
		res, err := h.s.Result()
		if res != nil || !errors.Is(err, ErrCancelled) {
			t.Fatalf("%+v %v", res, err)
		}
	})
	t.Run("Menu toggles help", func(t *testing.T) {
		h := newKbScreen(t, "", KeyboardLayoutGeneral, nil)
		h.press(kbMenu)
		if !h.s.help.ShowingHelp {
			t.Fatal("help hidden")
		}
		h.press(kbMenu)
		if h.s.help.ShowingHelp {
			t.Fatal("help shown")
		}
	})
	for _, b := range []constants.VirtualButton{
		constants.VirtualButtonL2, constants.VirtualButtonR2, constants.VirtualButtonF1,
		constants.VirtualButtonF2, constants.VirtualButtonVolumeUp, constants.VirtualButtonVolumeDown,
		constants.VirtualButtonPower,
	} {
		t.Run(b.GetName()+" does nothing", func(t *testing.T) {
			h := newKbScreen(t, "ab", KeyboardLayoutGeneral, nil)
			h.press(kbL1)
			if o := h.press(b); o.Done || o.Err != nil {
				t.Fatalf("%+v", o)
			}
			h.wantText("ab")
			if h.s.Field.Cursor() != 1 || h.s.help.ShowingHelp {
				t.Fatal("state changed")
			}
			h.press(kbA)
			h.wantText("a1b")
		})
	}
}

func TestKeyboardScreenHelpTexts(t *testing.T) {
	useTestUI(t)
	cases := []struct {
		layout KeyboardLayout
		title  string
		lines  []string
	}{
		{KeyboardLayoutGeneral, "Keyboard Help", []string{
			"• D-Pad: Navigate between keys",
			"• A: Type the selected key",
			"• B: Backspace",
			"• X: Space",
			"• L1 / R1: Move cursor within text",
			"• Select: Toggle Shift (uppercase/symbols)",
			"• Y: Exit keyboard without saving",
			"• Start: Enter (confirm input)",
		}},
		{KeyboardLayoutURL, "URL Keyboard Help", []string{
			"• D-Pad: Navigate between keys",
			"• A: Type the selected key",
			"• B: Backspace",
			"• X: Toggle symbols (0-9)",
			"• L1 / R1: Move cursor within text",
			"• Select: Toggle Shift (uppercase)",
			"• Y: Exit keyboard without saving",
			"• Start: Enter (confirm input)",
		}},
		{KeyboardLayoutNumeric, "Numeric Keyboard Help", []string{
			"• D-Pad: Navigate between keys",
			"• A: Type the selected digit",
			"• B: Backspace",
			"• L1 / R1: Move cursor within text",
			"• Y: Exit keyboard without saving",
			"• Start: Enter (confirm input)",
		}},
	}
	for _, c := range cases {
		s := NewKeyboardScreen("", "Bye", c.layout, nil)
		if s.help.Title != c.title || s.help.ExitText != "Bye" || !reflect.DeepEqual(s.help.Lines, c.lines) {
			t.Fatalf("%q %q %q", s.help.Title, s.help.ExitText, s.help.Lines)
		}
	}
}

func TestKeyboardScreenHelp(t *testing.T) {
	t.Run("Up and Down scroll", func(t *testing.T) {
		h := newKbScreen(t, "", KeyboardLayoutGeneral, nil)
		h.s.help = newHelpOverlay("Keyboard Help", make([]string, 40), "Close")
		h.press(kbMenu, kbDown)
		if h.s.help.scroller.Target() <= 0 || !h.s.help.ShowingHelp {
			t.Fatalf("offset %v", h.s.help.scroller.Target())
		}
		h.press(kbUp)
		if h.s.help.scroller.Target() != 0 || !h.s.help.ShowingHelp {
			t.Fatalf("offset %v", h.s.help.scroller.Target())
		}
		h.press(kbMenu)
		if got := h.typed(); got != "1" {
			t.Fatalf("typed %q", got)
		}
	})
	t.Run("reopening resets scroll", func(t *testing.T) {
		h := newKbScreen(t, "", KeyboardLayoutGeneral, nil)
		h.s.help = newHelpOverlay("Keyboard Help", make([]string, 40), "Close")
		h.press(kbMenu, kbDown, kbMenu, kbMenu)
		if h.s.help.scroller.Target() != 0 {
			t.Fatalf("offset %v", h.s.help.scroller.Target())
		}
	})
	t.Run("Y closes help without cancelling", func(t *testing.T) {
		h := newKbScreen(t, "ab", KeyboardLayoutGeneral, nil)
		h.press(kbMenu)
		if o := h.down(kbY); o.Done {
			t.Fatal("Y cancelled while help showed")
		}
		if h.s.help.ShowingHelp {
			t.Fatal("help still showing")
		}
		if o := h.repeat(kbY); o.Done {
			t.Fatal("swallowed Y repeat cancelled")
		}
		h.up(kbY)
		if o := h.press(kbY); !o.Done {
			t.Fatal("Y after release should cancel")
		}
	})
	t.Run("A closes help without typing", func(t *testing.T) {
		h := newKbScreen(t, "", KeyboardLayoutGeneral, nil)
		h.press(kbMenu, kbA)
		h.wantText("")
		if h.s.help.ShowingHelp {
			t.Fatal("help still showing")
		}
	})
	t.Run("Start closes help without finishing", func(t *testing.T) {
		h := newKbScreen(t, "", KeyboardLayoutGeneral, nil)
		h.press(kbMenu)
		if o := h.press(kbStart); o.Done {
			t.Fatal("Start finished while help showed")
		}
		if h.s.help.ShowingHelp {
			t.Fatal("help still showing")
		}
	})
}

func TestKeyboardScreenDebounce(t *testing.T) {
	t.Run("presses within 100 ms are dropped", func(t *testing.T) {
		h := newKbScreen(t, "", KeyboardLayoutGeneral, nil)
		h.down(kbRight)
		h.up(kbRight)
		h.now = h.now.Add(50 * time.Millisecond)
		h.down(kbRight)
		h.up(kbRight)
		h.now = h.now.Add(49 * time.Millisecond)
		h.down(kbRight)
		h.up(kbRight)
		if got := h.typed(); got != "2" {
			t.Fatalf("typed %q", got)
		}
	})
	t.Run("a press 100 ms after the last accepted one passes", func(t *testing.T) {
		h := newKbScreen(t, "", KeyboardLayoutGeneral, nil)
		h.down(kbRight)
		h.up(kbRight)
		h.now = h.now.Add(100 * time.Millisecond)
		h.down(kbRight)
		h.up(kbRight)
		h.s.HandleInput(ui.Event{Button: kbA, Pressed: true})
		h.wantText("3")
	})
	t.Run("the first press is accepted", func(t *testing.T) {
		h := newKbScreen(t, "", KeyboardLayoutGeneral, nil)
		h.down(kbRight)
		h.up(kbRight)
		h.s.HandleInput(ui.Event{Button: kbA, Pressed: true})
		h.wantText("2")
	})
	t.Run("non directional presses are not debounced", func(t *testing.T) {
		h := newKbScreen(t, "", KeyboardLayoutGeneral, nil)
		for range 3 {
			h.down(kbA)
			h.up(kbA)
		}
		h.wantText("111")
	})
	t.Run("repeats bypass the debounce", func(t *testing.T) {
		h := newKbScreen(t, "", KeyboardLayoutGeneral, nil)
		h.down(kbRight)
		h.now = h.now.Add(10 * time.Millisecond)
		h.repeat(kbRight)
		h.now = h.now.Add(10 * time.Millisecond)
		h.repeat(kbRight)
		h.up(kbRight)
		h.s.HandleInput(ui.Event{Button: kbA, Pressed: true})
		h.wantText("4")
	})
	t.Run("repeats of a button swallowed by help are ignored until release", func(t *testing.T) {
		h := newKbScreen(t, "", KeyboardLayoutGeneral, nil)
		h.press(kbMenu)
		h.now = h.now.Add(200 * time.Millisecond)
		h.down(kbRight)
		if h.s.help.ShowingHelp {
			t.Fatal("help still showing")
		}
		h.repeat(kbRight)
		h.repeat(kbRight)
		h.up(kbRight)
		if got := h.typed(); got != "1" {
			t.Fatalf("typed %q", got)
		}
		h.press(kbRight)
		if got := h.typed(); got != "2" {
			t.Fatalf("typed %q", got)
		}
	})
}

func TestKeyboardScreenQuit(t *testing.T) {
	t.Run("Keyboard", func(t *testing.T) {
		useRunWindow(t)
		pushQuit()
		res, err := Keyboard("abc", "Close")
		if res != nil || !errors.Is(err, ErrCancelled) {
			t.Fatalf("%+v %v", res, err)
		}
	})
	t.Run("URLKeyboard", func(t *testing.T) {
		useRunWindow(t)
		pushQuit()
		res, err := URLKeyboard("abc", "Close")
		if res != nil || !errors.Is(err, ErrCancelled) {
			t.Fatalf("%+v %v", res, err)
		}
	})
	t.Run("an enclosing screen ends", func(t *testing.T) {
		useRunWindow(t)
		outer := newProbe(2 * time.Second)
		var innerErr error
		outer.onTick = func(p *probeScreen) Outcome {
			pushQuit()
			_, innerErr = Keyboard("", "Close")
			return Outcome{}
		}
		if err := Run(outer); err != ErrQuit {
			t.Fatalf("outer err %v", err)
		}
		if !errors.Is(innerErr, ErrCancelled) {
			t.Fatalf("inner err %v", innerErr)
		}
	})
}

func shortcutRow(h *kbHarness, n int) []string {
	out := make([]string, 0, n)
	for range n {
		out = append(out, h.typed())
		h.press(kbRight)
	}
	return out
}

func values(shortcuts []URLShortcut) []string {
	out := make([]string, len(shortcuts))
	for i, s := range shortcuts {
		out[i] = s.Value
	}
	return out
}

func symbolValues(shortcuts []URLShortcut) []string {
	out := make([]string, len(shortcuts))
	for i, s := range shortcuts {
		out[i] = s.SymbolValue
	}
	return out
}

func TestKeyboardPresetsKeepShortcuts(t *testing.T) {
	useTestUI(t)
	today := []URLShortcut{
		{Value: "https://", SymbolValue: "http://"},
		{Value: ".com", SymbolValue: "192.168."},
		{Value: ".local", SymbolValue: ".home"},
		{Value: ".lan", SymbolValue: "10.0."},
		{Value: ".ts.net", SymbolValue: ":8080"},
	}
	t.Run("Keyboard URL", func(t *testing.T) {
		h := newKbHarness(t, keyboardScreen("", "", KeyboardLayoutURL))
		if got := shortcutRow(h, 5); !reflect.DeepEqual(got, values(today)) {
			t.Fatalf("%q", got)
		}
		if got := h.typed(); got != today[0].Value {
			t.Fatalf("row did not wrap: %q", got)
		}
		h.press(kbX)
		if got := shortcutRow(h, 5); !reflect.DeepEqual(got, symbolValues(today)) {
			t.Fatalf("%q", got)
		}
		h.press(kbX, kbDown)
		if got := h.typed(); got != "/" {
			t.Fatalf("below the shortcuts %q", got)
		}
	})
	t.Run("URLKeyboard defaults", func(t *testing.T) {
		h := newKbHarness(t, urlKeyboardScreen("", ""))
		first := shortcutRow(h, 5)
		h.press(kbDown)
		second := shortcutRow(h, 5)
		if got := append(first, second...); !reflect.DeepEqual(got, values(defaultURLShortcuts)) {
			t.Fatalf("%q", got)
		}
		h.press(kbDown)
		if got := h.typed(); got != "/" {
			t.Fatalf("below the shortcuts %q", got)
		}
	})
	t.Run("URLKeyboard caps at 10", func(t *testing.T) {
		given := make([]URLShortcut, 12)
		for i := range given {
			given[i] = URLShortcut{Value: fmt.Sprintf("s%d", i), SymbolValue: fmt.Sprintf("x%d", i)}
		}
		h := newKbHarness(t, urlKeyboardScreen("", "", URLKeyboardConfig{Shortcuts: given}))
		first := shortcutRow(h, 5)
		h.press(kbDown)
		second := shortcutRow(h, 5)
		if got := append(first, second...); !reflect.DeepEqual(got, values(given[:10])) {
			t.Fatalf("%q", got)
		}
		if got := h.typed(); got != given[5].Value {
			t.Fatalf("row did not wrap: %q", got)
		}
		h.press(kbDown)
		if got := h.typed(); got != "/" {
			t.Fatalf("below the shortcuts %q", got)
		}
	})
}

func TestKeyboardScreenCloseTwice(t *testing.T) {
	h := newKbScreen(t, "Hello", KeyboardLayoutGeneral, nil)
	h.s.Close()
	h.s.Close()
}
