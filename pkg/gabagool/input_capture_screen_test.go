package gabagool

import (
	"testing"
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
)

type captureClock struct {
	t time.Time
}

func (c *captureClock) now() time.Time { return c.t }

func (c *captureClock) advance(d time.Duration) { c.t = c.t.Add(d) }

func captureButtons() []InputCaptureButton {
	return []InputCaptureButton{
		{constants.VirtualButtonA, "A Button"},
		{constants.VirtualButtonB, "B Button"},
		{constants.VirtualButtonX, "X Button"},
	}
}

func newCaptureTestScreen(t *testing.T) (*inputCaptureScreen, *captureClock) {
	t.Helper()
	useTestUI(t)
	clock := &captureClock{t: time.Unix(1000, 0)}
	s := newInputCaptureScreen(InputCaptureOptions{InstructionText: " ", Buttons: captureButtons()})
	s.now = clock.now
	return s, clock
}

func captureAxis(axis uint8, value int16) *sdl.JoyAxisEvent {
	return &sdl.JoyAxisEvent{Type: sdl.JOYAXISMOTION, Axis: axis, Value: value}
}

func captureHat(hat uint8, value uint8) *sdl.JoyHatEvent {
	return &sdl.JoyHatEvent{Type: sdl.JOYHATMOTION, Hat: hat, Value: value}
}

func captureRegister(s *inputCaptureScreen, clock *captureClock, down, up sdl.Event) {
	s.HandleRawInput(down)
	clock.advance(s.holdDuration + time.Millisecond)
	s.Tick(0)
	s.HandleRawInput(up)
}

func TestCaptureRegistersAfterHold(t *testing.T) {
	s, clock := newCaptureTestScreen(t)
	s.HandleRawInput(keyEvent(sdl.K_a, true))
	if s.state != captureHolding {
		t.Fatalf("state %v, want holding", s.state)
	}
	clock.advance(s.holdDuration + time.Millisecond)
	s.Tick(0)
	if s.state != captureRegistered {
		t.Fatalf("state %v, want registered", s.state)
	}
	s.HandleRawInput(keyEvent(sdl.K_a, false))
	if s.index != 1 || s.state != capturePrompting {
		t.Fatalf("index %d state %v", s.index, s.state)
	}
	if got := s.mapping().KeyboardMap[sdl.K_a]; got != constants.VirtualButtonA {
		t.Fatalf("K_a maps to %v", got)
	}
}

func TestCaptureReleaseOfOtherKeyKeepsHold(t *testing.T) {
	s, clock := newCaptureTestScreen(t)
	s.HandleRawInput(keyEvent(sdl.K_a, true))
	s.HandleRawInput(keyEvent(sdl.K_b, true))
	s.HandleRawInput(keyEvent(sdl.K_b, false))
	if s.state != captureHolding {
		t.Fatalf("state %v, want holding", s.state)
	}
	clock.advance(s.holdDuration + time.Millisecond)
	s.Tick(0)
	s.HandleRawInput(keyEvent(sdl.K_a, false))
	m := s.mapping()
	if m.KeyboardMap[sdl.K_a] != constants.VirtualButtonA {
		t.Fatalf("K_a not registered: %v", m.KeyboardMap)
	}
	if _, ok := m.KeyboardMap[sdl.K_b]; ok {
		t.Fatal("K_b registered")
	}
}

func TestCaptureEarlyReleaseRetries(t *testing.T) {
	s, clock := newCaptureTestScreen(t)
	s.HandleRawInput(keyEvent(sdl.K_a, true))
	clock.advance(s.holdDuration / 2)
	s.Tick(0)
	s.HandleRawInput(keyEvent(sdl.K_a, false))
	if s.state != captureReleasedEarly {
		t.Fatalf("state %v, want released early", s.state)
	}
	if s.message.Text != "Released too early" || s.message.Color != errorColor {
		t.Fatalf("message %q color %v", s.message.Text, s.message.Color)
	}
	s.HandleRawInput(keyEvent(sdl.K_a, true))
	if s.state != captureHolding || !s.holdStart.Equal(clock.t) {
		t.Fatalf("state %v holdStart %v", s.state, s.holdStart)
	}
	clock.advance(s.holdDuration / 2)
	s.Tick(0)
	if s.state != captureHolding {
		t.Fatalf("hold ended early, state %v", s.state)
	}
	if f := s.holdFraction(); f < 0.49 || f > 0.51 {
		t.Fatalf("fraction %v", f)
	}
	clock.advance(s.holdDuration / 2)
	s.Tick(0)
	if s.state != captureRegistered {
		t.Fatalf("state %v, want registered", s.state)
	}
}

func TestCaptureRejectsDuplicate(t *testing.T) {
	s, clock := newCaptureTestScreen(t)
	captureRegister(s, clock, keyEvent(sdl.K_a, true), keyEvent(sdl.K_a, false))
	s.HandleRawInput(keyEvent(sdl.K_a, true))
	if s.state != captureDuplicate {
		t.Fatalf("state %v, want duplicate", s.state)
	}
	if s.message.Text != "Already used for A Button" || s.message.Color != errorColor {
		t.Fatalf("message %q color %v", s.message.Text, s.message.Color)
	}
	clock.advance(s.holdDuration * 2)
	s.Tick(0)
	s.HandleRawInput(keyEvent(sdl.K_a, false))
	if s.index != 1 {
		t.Fatalf("index %d, want 1", s.index)
	}
	m := s.mapping()
	if len(m.KeyboardMap) != 1 || m.KeyboardMap[sdl.K_a] != constants.VirtualButtonA {
		t.Fatalf("mapping %v", m.KeyboardMap)
	}
}

func TestCaptureAxisThresholds(t *testing.T) {
	s, clock := newCaptureTestScreen(t)
	s.HandleRawInput(captureAxis(1, 15000))
	if s.state != capturePrompting {
		t.Fatalf("15000 started a hold: %v", s.state)
	}
	s.HandleRawInput(captureAxis(1, 20000))
	if s.state != captureHolding || s.hold.source != internal.SourceJoystickAxisPositive {
		t.Fatalf("state %v source %v", s.state, s.hold.source)
	}
	s.HandleRawInput(captureAxis(2, 0))
	s.HandleRawInput(captureAxis(1, 6000))
	if s.state != captureHolding {
		t.Fatalf("6000 released: %v", s.state)
	}
	clock.advance(s.holdDuration + time.Millisecond)
	s.Tick(0)
	s.HandleRawInput(captureAxis(1, 6000))
	if s.state != captureRegistered {
		t.Fatalf("state %v, want registered", s.state)
	}
	s.HandleRawInput(captureAxis(1, 4000))
	if s.index != 1 {
		t.Fatalf("4000 did not release, index %d", s.index)
	}
	captureRegister(s, clock, captureAxis(1, -20000), captureAxis(1, -4000))
	m := s.mapping()
	if len(m.JoystickAxisMap) != 1 {
		t.Fatalf("axis map %v", m.JoystickAxisMap)
	}
	got := m.JoystickAxisMap[1]
	if got.PositiveButton != constants.VirtualButtonA || got.NegativeButton != constants.VirtualButtonB || got.Threshold != 16000 {
		t.Fatalf("axis mapping %+v", got)
	}
}

func TestCaptureHatReleasesOnlyForSameHat(t *testing.T) {
	s, clock := newCaptureTestScreen(t)
	s.HandleRawInput(captureHat(0, sdl.HAT_UP))
	s.HandleRawInput(captureHat(1, sdl.HAT_CENTERED))
	if s.state != captureHolding {
		t.Fatalf("other hat released: %v", s.state)
	}
	clock.advance(s.holdDuration + time.Millisecond)
	s.Tick(0)
	s.HandleRawInput(captureHat(0, sdl.HAT_CENTERED))
	if got := s.mapping().JoystickHatMap[sdl.HAT_UP]; got != constants.VirtualButtonA || s.index != 1 {
		t.Fatalf("hat map %v index %d", s.mapping().JoystickHatMap, s.index)
	}
}

func TestCaptureIgnoresKeyRepeat(t *testing.T) {
	s, clock := newCaptureTestScreen(t)
	s.HandleRawInput(keyEvent(sdl.K_a, true))
	start := clock.t
	clock.advance(s.holdDuration / 2)
	repeat := keyEvent(sdl.K_a, true)
	repeat.Repeat = 1
	s.HandleRawInput(repeat)
	if !s.holdStart.Equal(start) {
		t.Fatalf("repeat restarted hold: %v", s.holdStart)
	}
	clock.advance(s.holdDuration/2 + time.Millisecond)
	s.Tick(0)
	if s.state != captureRegistered {
		t.Fatalf("state %v, want registered", s.state)
	}
}

func TestCaptureSecondPressDuringHoldIgnored(t *testing.T) {
	s, clock := newCaptureTestScreen(t)
	s.HandleRawInput(keyEvent(sdl.K_a, true))
	start := clock.t
	clock.advance(s.holdDuration / 2)
	s.HandleRawInput(&sdl.JoyButtonEvent{Type: sdl.JOYBUTTONDOWN, Button: 3, State: sdl.PRESSED})
	if s.hold.code != int(sdl.K_a) || !s.holdStart.Equal(start) {
		t.Fatalf("second press took over hold: %+v", s.hold)
	}
}

func TestCaptureQuitReturnsPartialMapping(t *testing.T) {
	s, clock := newCaptureTestScreen(t)
	captureRegister(s, clock, keyEvent(sdl.K_a, true), keyEvent(sdl.K_a, false))
	m := s.finish(ErrQuit)
	if m == nil {
		t.Fatal("nil mapping")
	}
	if len(m.KeyboardMap) != 1 || m.KeyboardMap[sdl.K_a] != constants.VirtualButtonA {
		t.Fatalf("mapping %v", m.KeyboardMap)
	}
	if m.ControllerButtonMap == nil || m.ControllerHatMap == nil || m.JoystickAxisMap == nil || m.JoystickButtonMap == nil || m.JoystickHatMap == nil {
		t.Fatal("maps not allocated")
	}
}

func TestCaptureSkipsIntroWithSpace(t *testing.T) {
	useTestUI(t)
	if s := newInputCaptureScreen(InputCaptureOptions{InstructionText: " "}); s.state != capturePrompting {
		t.Fatalf("state %v, want prompting", s.state)
	}
	s := newInputCaptureScreen(InputCaptureOptions{})
	if s.state != captureInstruction {
		t.Fatalf("state %v, want instruction", s.state)
	}
	if len(s.buttons) != 15 || s.holdDuration != time.Second {
		t.Fatalf("buttons %d hold %v", len(s.buttons), s.holdDuration)
	}
	s.HandleRawInput(captureAxis(0, 15000))
	if s.state != captureInstruction {
		t.Fatal("weak axis left the intro")
	}
	s.HandleRawInput(captureHat(0, sdl.HAT_LEFT))
	if s.state != capturePrompting {
		t.Fatalf("state %v, want prompting", s.state)
	}
	if len(s.mapped) != 0 {
		t.Fatal("intro press was mapped")
	}
}

func TestCaptureCompletesAfterOneSecond(t *testing.T) {
	s, clock := newCaptureTestScreen(t)
	for _, k := range []sdl.Keycode{sdl.K_a, sdl.K_b, sdl.K_c} {
		captureRegister(s, clock, keyEvent(k, true), keyEvent(k, false))
	}
	if s.state != captureComplete {
		t.Fatalf("state %v, want complete", s.state)
	}
	clock.advance(999 * time.Millisecond)
	if o := s.Tick(0); o.Done {
		t.Fatal("done before one second")
	}
	clock.advance(time.Millisecond)
	if o := s.Tick(0); !o.Done {
		t.Fatal("not done after one second")
	}
	if len(s.mapping().KeyboardMap) != 3 {
		t.Fatalf("mapping %v", s.mapping().KeyboardMap)
	}
}

func TestCaptureLayoutIsWhole(t *testing.T) {
	s, _ := newCaptureTestScreen(t)
	s.HandleRawInput(keyEvent(sdl.K_a, true))
	root := s.Root()
	root.Layout(sdl.FRect{X: 0.5, Y: 0.25, W: 641.5, H: 479.5})
	if !isWhole(s.barBox.rect) || s.barBox.rect.W <= 0 {
		t.Fatalf("bar rect %v", s.barBox.rect)
	}
}

func TestCaptureWindowCloseReturnsMapping(t *testing.T) {
	useRunWindow(t)
	sdl.PushEvent(keyEvent(sdl.K_a, true))
	sdl.PushEvent(&sdl.QuitEvent{Type: sdl.QUIT})
	sdl.PushEvent(keyEvent(sdl.K_a, false))
	m := ShowInputCapture(InputCaptureOptions{InstructionText: " ", Buttons: captureButtons()})
	if m == nil || m.KeyboardMap == nil {
		t.Fatalf("mapping %v", m)
	}
}

func TestCaptureShowsReleaseConfirmationWhenFilled(t *testing.T) {
	s, clock := newCaptureTestScreen(t)
	frame := sdl.FRect{W: 640, H: 480}
	s.HandleRawInput(keyEvent(sdl.K_a, true))
	s.Root().Layout(frame)
	nameY := s.name.Bounds().Y
	if s.confirmLine.shown() {
		t.Fatal("confirmation shown while holding")
	}
	clock.advance(s.holdDuration + time.Millisecond)
	s.Tick(0)
	s.Root().Layout(frame)
	if !s.confirmLine.shown() {
		t.Fatal("confirmation not shown after the bar filled")
	}
	if s.confirm.Text != "Got it! You can let go" {
		t.Fatalf("confirmation text %q", s.confirm.Text)
	}
	if got := s.name.Bounds().Y; got != nameY {
		t.Fatalf("name moved from %v to %v when the confirmation appeared", nameY, got)
	}
	if b := s.confirm.Bounds(); b.H <= 0 || !isWhole(b) {
		t.Fatalf("confirmation rect %v", b)
	}
	s.HandleRawInput(keyEvent(sdl.K_a, false))
	s.Root().Layout(frame)
	if s.confirmLine.shown() {
		t.Fatal("confirmation still shown for the next button")
	}
}

func TestCaptureRegisteredTextOption(t *testing.T) {
	useTestUI(t)
	s := newInputCaptureScreen(InputCaptureOptions{InstructionText: " ", RegisteredText: "Release"})
	if s.confirm.Text != "Release" {
		t.Fatalf("confirmation text %q", s.confirm.Text)
	}
}

func TestCaptureIgnoresKeyboardWhenKeyboardDisabled(t *testing.T) {
	t.Setenv("PLATFORM", "my355")
	s, _ := newCaptureTestScreen(t)
	before := s.state
	s.HandleRawInput(keyEvent(sdl.K_a, true))
	if s.state != before || !s.holdStart.IsZero() {
		t.Fatalf("keyboard press on my355 changed state to %v", s.state)
	}
}
