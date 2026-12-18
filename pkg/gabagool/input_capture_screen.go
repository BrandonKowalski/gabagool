package gabagool

import (
	"fmt"
	"math"
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

const (
	captureAxisPress    = 16000
	captureAxisRelease  = 5000
	captureCompleteHold = time.Second
)

type captureState int

const (
	captureInstruction captureState = iota
	capturePrompting
	captureHolding
	captureRegistered
	captureReleasedEarly
	captureDuplicate
	captureComplete
)

type captureInput struct {
	source internal.Source
	code   int
	hat    uint8
}

func (in captureInput) mapped() mappedInput {
	return mappedInput{code: in.code, source: in.source}
}

func (in captureInput) label() string {
	switch in.source {
	case internal.SourceKeyboard:
		return fmt.Sprintf("Keyboard: %d", in.code)
	case internal.SourceJoystick:
		return fmt.Sprintf("Joystick Button: %d", in.code)
	case internal.SourceController:
		return fmt.Sprintf("Game Controller: %d", in.code)
	case internal.SourceJoystickAxisPositive:
		return fmt.Sprintf("Joystick Axis %d (Positive)", in.code)
	case internal.SourceJoystickAxisNegative:
		return fmt.Sprintf("Joystick Axis %d (Negative)", in.code)
	}
	return fmt.Sprintf("Hat Switch %d: %d", in.hat, in.code)
}

func capturePress(ev sdl.Event) (captureInput, bool) {
	switch e := ev.(type) {
	case *sdl.KeyboardEvent:
		return captureInput{source: internal.SourceKeyboard, code: int(e.Keysym.Sym)}, e.State == sdl.PRESSED
	case *sdl.JoyButtonEvent:
		return captureInput{source: internal.SourceJoystick, code: int(e.Button)}, e.State == sdl.PRESSED
	case *sdl.ControllerButtonEvent:
		return captureInput{source: internal.SourceController, code: int(e.Button)}, e.State == sdl.PRESSED
	case *sdl.JoyAxisEvent:
		switch {
		case int(e.Value) > captureAxisPress:
			return captureInput{source: internal.SourceJoystickAxisPositive, code: int(e.Axis)}, true
		case int(e.Value) < -captureAxisPress:
			return captureInput{source: internal.SourceJoystickAxisNegative, code: int(e.Axis)}, true
		}
	case *sdl.JoyHatEvent:
		return captureInput{source: internal.SourceHatSwitch, code: int(e.Value), hat: e.Hat}, e.Value != sdl.HAT_CENTERED
	}
	return captureInput{}, false
}

type inputCaptureScreen struct {
	buttons           []InputCaptureButton
	holdDuration      time.Duration
	releasedEarlyText string
	state             captureState
	index             int
	mapped            map[constants.VirtualButton]mappedInput
	hold              captureInput
	holdStart         time.Time
	completedAt       time.Time
	now               func() time.Time

	title       *ui.Text
	step        *ui.Text
	name        *ui.Text
	message     *ui.Text
	intro       *ui.Text
	introHint   *ui.Text
	complete    *ui.Text
	count       *ui.Text
	confirm     *ui.Text
	confirmLine *reservedLine
	bar         *ui.ProgressBar
	barBox      *centeredBox
}

func newInputCaptureScreen(options InputCaptureOptions) *inputCaptureScreen {
	title := options.Title
	if title == "" {
		title = "Input Configuration"
	}
	holdDuration := options.HoldDuration
	if holdDuration <= 0 {
		holdDuration = 1000 * time.Millisecond
	}
	instruction := options.InstructionText
	state := captureInstruction
	if instruction == " " {
		state = capturePrompting
	} else if instruction == "" {
		holdSeconds := float64(holdDuration) / float64(time.Second)
		instruction = fmt.Sprintf("Press and hold each button when prompted.\nEach input must be held for %.1g seconds to register.", holdSeconds)
	}
	releasedEarly := options.ReleasedEarlyText
	if releasedEarly == "" {
		releasedEarly = "Released too early"
	}
	registered := options.RegisteredText
	if registered == "" {
		registered = "Got it! You can let go"
	}
	complete := options.CompleteText
	if complete == "" {
		complete = "Configuration Complete!"
	}
	buttons := options.Buttons
	if len(buttons) == 0 {
		buttons = defaultInputCaptureButtons()
	}

	theme := internal.GetTheme()
	hint := theme.TextColor
	hint.A = 150
	s := &inputCaptureScreen{
		buttons:           buttons,
		holdDuration:      holdDuration,
		releasedEarlyText: releasedEarly,
		state:             state,
		mapped:            make(map[constants.VirtualButton]mappedInput),
		now:               time.Now,
		title:             ui.NewText(title, internal.Fonts.MediumFont, theme.TextColor),
		step:              ui.NewText("", internal.Fonts.SmallFont, hint),
		name:              ui.NewText("", internal.Fonts.LargeFont, theme.TextColor),
		message:           ui.NewText("", internal.Fonts.SmallFont, errorColor),
		intro:             ui.NewText(instruction, internal.Fonts.SmallFont, theme.TextColor),
		introHint:         ui.NewText("Press any button to continue", internal.Fonts.SmallFont, hint),
		complete:          ui.NewText(complete, internal.Fonts.SmallFont, theme.TextColor),
		count:             ui.NewText("", internal.Fonts.SmallFont, hint),
		confirm:           ui.NewText(registered, internal.Fonts.SmallFont, theme.AccentColor),
	}
	s.confirmLine = &reservedLine{child: s.confirm, shown: func() bool { return s.state == captureRegistered }}
	s.bar = &ui.ProgressBar{Value: s.holdFraction}
	s.barBox = &centeredBox{maxW: ui.T().BarMaxWidth, child: s.bar}
	textW := ui.T().TextMaxWidth
	if window := internal.GetWindow(); window != nil {
		textW = min(float32(math.Floor(float64(0.75*float32(window.GetWidth())))), textW)
	}
	for _, t := range []*ui.Text{s.title, s.step, s.name, s.message, s.intro, s.introHint, s.complete, s.count, s.confirm} {
		t.MaxWidth = textW
	}
	internal.GetInternalLogger().Info("Input logger started", "totalButtons", len(buttons))
	return s
}

func (s *inputCaptureScreen) holdFraction() float64 {
	switch s.state {
	case captureHolding:
		return float64(s.now().Sub(s.holdStart)) / float64(s.holdDuration)
	case captureRegistered:
		return 1
	}
	return 0
}

func (s *inputCaptureScreen) Root() ui.Component {
	t := ui.T()
	var body []ui.Component
	switch s.state {
	case captureInstruction:
		body = []ui.Component{s.title, ui.Grow(centered(ui.Unbounded, s.intro)), s.introHint}
	case captureComplete:
		s.count.Text = fmt.Sprintf("%d of %d buttons mapped", len(s.mapped), len(s.buttons))
		body = []ui.Component{s.title, ui.Grow(centered(ui.Unbounded, ui.Column(t.SpaceM, s.complete, s.count)))}
	default:
		s.step.Text = fmt.Sprintf("Button %d of %d", s.index+1, len(s.buttons))
		s.name.Text = s.buttons[s.index].DisplayName
		var below ui.Component = ui.Column(t.SpaceM, s.barBox, s.confirmLine)
		if s.state == captureReleasedEarly || s.state == captureDuplicate {
			below = s.message
		}
		body = []ui.Component{s.title, s.step, ui.Grow(centered(ui.Unbounded, ui.Column(t.SpaceXL, s.name, below)))}
	}
	m := t.ScreenMargin
	return ui.Inset(ui.Insets{Top: m, Right: m, Bottom: m, Left: m}, ui.Column(t.SpaceM, body...))
}

func (s *inputCaptureScreen) HandleInput(ev ui.Event) Outcome {
	return Outcome{}
}

func (s *inputCaptureScreen) HandleRawInput(ev sdl.Event) Outcome {
	if k, ok := ev.(*sdl.KeyboardEvent); ok && (k.Repeat != 0 || internal.KeyboardInputDisabled()) {
		return Outcome{}
	}
	switch s.state {
	case captureInstruction:
		if _, ok := capturePress(ev); ok {
			s.state = capturePrompting
		}
	case capturePrompting, captureReleasedEarly, captureDuplicate:
		if in, ok := capturePress(ev); ok {
			s.startHold(in)
		}
	case captureHolding:
		if s.released(ev) {
			s.state = captureReleasedEarly
			s.message.Text = s.releasedEarlyText
			internal.GetInternalLogger().Debug("Hold released early",
				"button", s.buttons[s.index].DisplayName,
				"elapsed", s.now().Sub(s.holdStart))
		}
	case captureRegistered:
		if s.released(ev) {
			s.advance()
		}
	}
	return Outcome{}
}

func (s *inputCaptureScreen) startHold(in captureInput) {
	if owner, ok := s.usedBy(in.mapped()); ok {
		s.state = captureDuplicate
		s.message.Text = fmt.Sprintf("Already used for %s", owner)
		return
	}
	s.state = captureHolding
	s.hold = in
	s.holdStart = s.now()
	internal.GetInternalLogger().Debug("Hold started",
		"button", s.buttons[s.index].DisplayName,
		"input", in.label())
}

func (s *inputCaptureScreen) usedBy(in mappedInput) (string, bool) {
	for _, b := range s.buttons[:s.index] {
		if got, ok := s.mapped[b.Button]; ok && got == in {
			return b.DisplayName, true
		}
	}
	return "", false
}

func (s *inputCaptureScreen) released(ev sdl.Event) bool {
	h := s.hold
	switch e := ev.(type) {
	case *sdl.KeyboardEvent:
		return e.State == sdl.RELEASED && h.source == internal.SourceKeyboard && h.code == int(e.Keysym.Sym)
	case *sdl.JoyButtonEvent:
		return e.State == sdl.RELEASED && h.source == internal.SourceJoystick && h.code == int(e.Button)
	case *sdl.ControllerButtonEvent:
		return e.State == sdl.RELEASED && h.source == internal.SourceController && h.code == int(e.Button)
	case *sdl.JoyAxisEvent:
		axis := h.source == internal.SourceJoystickAxisPositive || h.source == internal.SourceJoystickAxisNegative
		return axis && h.code == int(e.Axis) && internal.Abs(int(e.Value)) < captureAxisRelease
	case *sdl.JoyHatEvent:
		return h.source == internal.SourceHatSwitch && h.hat == e.Hat && e.Value == sdl.HAT_CENTERED
	}
	return false
}

func (s *inputCaptureScreen) advance() {
	s.index++
	if s.index < len(s.buttons) {
		s.state = capturePrompting
		return
	}
	s.state = captureComplete
	s.completedAt = s.now()
	internal.GetInternalLogger().Info("All buttons configured successfully",
		"totalConfigured", len(s.mapped))
}

func (s *inputCaptureScreen) Tick(dt time.Duration) Outcome {
	switch s.state {
	case captureHolding:
		if s.now().Sub(s.holdStart) >= s.holdDuration {
			button := s.buttons[s.index]
			s.mapped[button.Button] = s.hold.mapped()
			s.state = captureRegistered
			internal.GetInternalLogger().Debug("Hold completed, registered input",
				"button", button.DisplayName,
				"source", s.hold.source)
		}
	case captureComplete:
		if s.now().Sub(s.completedAt) >= captureCompleteHold {
			return Outcome{Done: true}
		}
	}
	return Outcome{}
}

func (s *inputCaptureScreen) mapping() *InputMapping {
	return buildMapping(s.mapped)
}

func (s *inputCaptureScreen) finish(err error) *InputMapping {
	return s.mapping()
}

type reservedLine struct {
	child ui.Component
	shown func() bool
}

func (l *reservedLine) Measure(c ui.Constraints) ui.Size { return l.child.Measure(c) }

func (l *reservedLine) Layout(r sdl.FRect) { l.child.Layout(r) }

func (l *reservedLine) Update(dt time.Duration) { l.child.Update(dt) }

func (l *reservedLine) Draw(d *ui.Drawer) {
	if l.shown() {
		l.child.Draw(d)
	}
}
