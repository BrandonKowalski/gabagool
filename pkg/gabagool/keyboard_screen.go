package gabagool

import (
	"math"
	"time"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

const keyboardInputDelay = 100 * time.Millisecond

var generalKeyboardHelpLines = []string{
	"• D-Pad: Navigate between keys",
	"• A: Type the selected key",
	"• B: Backspace",
	"• X: Space",
	"• L1 / R1: Move cursor within text",
	"• Select: Toggle Shift (uppercase/symbols)",
	"• Y: Exit keyboard without saving",
	"• Start: Enter (confirm input)",
}

var numericKeyboardHelpLines = []string{
	"• D-Pad: Navigate between keys",
	"• A: Type the selected digit",
	"• B: Backspace",
	"• L1 / R1: Move cursor within text",
	"• Y: Exit keyboard without saving",
	"• Start: Enter (confirm input)",
}

var urlKeyboardHelpLines = []string{
	"• D-Pad: Navigate between keys",
	"• A: Type the selected key",
	"• B: Backspace",
	"• X: Toggle symbols (0-9)",
	"• L1 / R1: Move cursor within text",
	"• Select: Toggle Shift (uppercase)",
	"• Y: Exit keyboard without saving",
	"• Start: Enter (confirm input)",
}

type KeyboardScreen struct {
	Field    *ui.TextField
	Keyboard *ui.Keyboard
	Footer   *ui.Footer

	layout      KeyboardLayout
	help        *helpOverlay
	showingHelp bool
	swallowed   map[constants.VirtualButton]bool
	background  *windowBackground
	lastMove    time.Time
	now         func() time.Time
	confirmed   bool
}

func NewKeyboardScreen(initialText, helpExitText string, layout KeyboardLayout, shortcuts []URLShortcut) *KeyboardScreen {
	field := ui.NewTextField(internal.Fonts.MediumFont, initialText)
	grid := ui.NewKeyboard(layout, shortcuts)
	grid.Font = internal.Fonts.SmallFont
	grid.GlyphFont = internal.Fonts.LargeFont

	title, lines := "Keyboard Help", generalKeyboardHelpLines
	switch layout {
	case KeyboardLayoutURL:
		title, lines = "URL Keyboard Help", urlKeyboardHelpLines
	case KeyboardLayoutNumeric:
		title, lines = "Numeric Keyboard Help", numericKeyboardHelpLines
	}

	s := &KeyboardScreen{
		Field:    field,
		Keyboard: grid,
		Footer: &ui.Footer{
			Items:        []FooterHelpItem{{ButtonName: "Menu", HelpText: "Help"}},
			Transparent:  true,
			CenterSingle: true,
		},
		layout:     layout,
		help:       newHelpOverlay(title, lines, helpExitText),
		swallowed:  make(map[constants.VirtualButton]bool),
		background: &windowBackground{},
		now:        time.Now,
	}
	grid.OnType = field.Insert
	grid.OnBackspace = field.Backspace
	grid.OnEnter = func() { s.confirmed = true }
	return s
}

func (s *KeyboardScreen) Root() ui.Component {
	t := ui.T()
	content := ui.Column(t.FooterGap,
		ui.Grow(&keyboardBody{field: s.Field, keyboard: s.Keyboard}),
		s.Footer,
	)
	m := t.ScreenMargin
	return ui.Layers(
		s.background,
		ui.Inset(ui.Insets{Top: m, Right: m, Bottom: m, Left: m}, content),
		s.help,
	)
}

func (s *KeyboardScreen) Tick(dt time.Duration) Outcome {
	return Outcome{}
}

func (s *KeyboardScreen) Close() {
	s.Field.Close()
	s.Keyboard.Close()
}

func (s *KeyboardScreen) Result() (*KeyboardResult, error) {
	if !s.confirmed {
		return nil, ErrCancelled
	}
	return &KeyboardResult{Text: s.Field.Text()}, nil
}

func (s *KeyboardScreen) setShowingHelp(on bool) {
	s.showingHelp = on
	s.help.ShowingHelp = on
	if on {
		s.help.ScrollOffset = 0
	}
}

func (s *KeyboardScreen) HandleInput(ev ui.Event) Outcome {
	if !ev.Pressed {
		delete(s.swallowed, ev.Button)
		return Outcome{}
	}
	if ev.Repeat && s.swallowed[ev.Button] {
		return Outcome{}
	}
	if isDirection(ev.Button) && !ev.Repeat {
		now := s.now()
		if !s.lastMove.IsZero() && now.Sub(s.lastMove) < keyboardInputDelay {
			return Outcome{}
		}
		s.lastMove = now
	}

	if s.showingHelp {
		if ev.Repeat {
			return Outcome{}
		}
		s.swallowed[ev.Button] = true
		switch ev.Button {
		case constants.VirtualButtonUp:
			s.help.scroll(-1)
		case constants.VirtualButtonDown:
			s.help.scroll(1)
		default:
			s.setShowingHelp(false)
		}
		return Outcome{}
	}

	switch ev.Button {
	case constants.VirtualButtonMenu:
		s.setShowingHelp(true)
	case constants.VirtualButtonB:
		s.Field.Backspace()
	case constants.VirtualButtonX:
		switch s.layout {
		case KeyboardLayoutGeneral:
			s.Field.Insert(" ")
		case KeyboardLayoutURL:
			s.Keyboard.ToggleSymbols()
		}
	case constants.VirtualButtonSelect:
		if s.layout != KeyboardLayoutNumeric {
			s.Keyboard.ToggleShift()
		}
	case constants.VirtualButtonL1:
		s.Field.MoveCursor(-1)
	case constants.VirtualButtonR1:
		s.Field.MoveCursor(1)
	case constants.VirtualButtonStart:
		s.confirmed = true
	case constants.VirtualButtonY:
		return Outcome{Done: true}
	default:
		s.Keyboard.HandleInput(ev)
	}
	return Outcome{Done: s.confirmed}
}

type windowBackground struct {
	rect sdl.FRect
}

func (b *windowBackground) Measure(c ui.Constraints) ui.Size { return ui.Size{} }

func (b *windowBackground) Layout(r sdl.FRect) { b.rect = r }

func (b *windowBackground) Update(dt time.Duration) {}

func (b *windowBackground) Draw(d *ui.Drawer) {
	if w := internal.GetWindow(); w != nil && w.Background != nil {
		d.Copy(w.Background, nil, b.rect)
	}
}

type keyboardBody struct {
	field    *ui.TextField
	keyboard *ui.Keyboard
}

func (b *keyboardBody) Measure(c ui.Constraints) ui.Size {
	return b.keyboard.Measure(c)
}

func (b *keyboardBody) Layout(r sdl.FRect) {
	gap := ui.T().SpaceL
	fh := b.field.Measure(ui.Constraints{MaxW: r.W, MaxH: ui.Unbounded}).H
	b.keyboard.Layout(sdl.FRect{X: r.X, Y: r.Y + fh + gap, W: r.W, H: max(r.H-fh-gap, 0)})
	kh := float32(b.keyboard.Bounds().H)
	top := r.Y + float32(math.Floor(float64(r.H-(fh+gap+kh))/2))
	b.keyboard.Layout(sdl.FRect{X: r.X, Y: top + fh + gap, W: r.W, H: kh})
	grid := b.keyboard.Bounds()
	b.field.Layout(sdl.FRect{X: float32(grid.X), Y: top, W: float32(grid.W), H: fh})
}

func (b *keyboardBody) Update(dt time.Duration) {
	b.field.Update(dt)
	b.keyboard.Update(dt)
}

func (b *keyboardBody) Draw(d *ui.Drawer) {
	b.field.Draw(d)
	b.keyboard.Draw(d)
}
