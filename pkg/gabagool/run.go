package gabagool

import (
	"errors"
	"time"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

var ErrQuit = errors.New("window closed")

type Outcome struct {
	Done bool
	Err  error
}

type Screen interface {
	Root() ui.Component
	HandleInput(ev ui.Event) Outcome
	Tick(dt time.Duration) Outcome
}

type rawInputScreen interface {
	HandleRawInput(ev sdl.Event) Outcome
}

const (
	runRepeatDelay    = 150 * time.Millisecond
	runRepeatInterval = 50 * time.Millisecond
)

var (
	quitRequested bool
	runRepeats    []*internal.DirectionalInput
)

func Run(s Screen) error {
	repeat := internal.NewDirectionalInputWithTiming(runRepeatDelay, runRepeatInterval)
	runRepeats = append(runRepeats, &repeat)
	defer func() {
		runRepeats = runRepeats[:len(runRepeats)-1]
		if n := len(runRepeats); n > 0 {
			runRepeats[n-1].Reset()
		} else {
			quitRequested = false
		}
	}()
	if quitRequested {
		return ErrQuit
	}
	window := internal.GetWindow()
	if window == nil {
		return NewInfrastructureError("run", errors.New("gabagool is not initialized"))
	}
	r := runner{screen: s, repeat: &repeat, window: window}
	return r.loop()
}

type runner struct {
	screen Screen
	repeat *internal.DirectionalInput
	window *internal.Window
}

func (r *runner) loop() error {
	clock := internal.NewFrameClock(internal.FrameInterval(r.window.RefreshRate()), r.window.HasVSync(), time.Now())
	renderer := r.window.Renderer
	drawer := internal.NewDrawer(renderer)
	for {
		if wait := clock.Remaining(time.Now()); wait > 0 {
			if ev := sdl.WaitEventTimeout(max(int(wait/time.Millisecond), 1)); ev != nil {
				if end, err := r.dispatch(ev); end {
					return err
				}
			}
			continue
		}
		for ev := sdl.PollEvent(); ev != nil; ev = sdl.PollEvent() {
			if end, err := r.dispatch(ev); end {
				return err
			}
		}
		if dir := r.repeat.Update(); dir != internal.DirectionNone {
			if end, err := r.deliver(ui.Event{Button: dir.VirtualButton(), Pressed: true, Repeat: true}); end {
				return err
			}
		}

		dt := clock.Tick(time.Now())
		if end, err := r.finish(r.screen.Tick(dt)); end {
			return err
		}
		root := r.screen.Root()
		root.Layout(sdl.FRect{W: float32(r.window.GetWidth()), H: float32(r.window.GetHeight())})
		root.Update(dt)
		renderer.SetDrawColor(0, 0, 0, 255)
		renderer.Clear()
		renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
		root.Draw(drawer)
		drawToast(drawer, renderer, r.window.GetWidth(), r.window.GetHeight())
		r.window.PresentFrame()
	}
}

func (r *runner) dispatch(ev sdl.Event) (bool, error) {
	switch ev.(type) {
	case *sdl.QuitEvent:
		quitRequested = true
		return true, ErrQuit
	case *sdl.KeyboardEvent, *sdl.ControllerButtonEvent, *sdl.ControllerAxisEvent, *sdl.JoyButtonEvent, *sdl.JoyAxisEvent, *sdl.JoyHatEvent:
		if raw, ok := r.screen.(rawInputScreen); ok {
			return r.finish(raw.HandleRawInput(ev))
		}
		for _, in := range internal.GetInputProcessor().ProcessSDLEventAll(ev) {
			r.repeat.SetHeld(in.Button, in.Pressed)
			if end, err := r.deliver(ui.Event{Button: in.Button, Pressed: in.Pressed}); end {
				return true, err
			}
		}
	}
	return false, nil
}

func (r *runner) deliver(ev ui.Event) (bool, error) {
	return r.finish(r.screen.HandleInput(ev))
}

func (r *runner) finish(o Outcome) (bool, error) {
	if quitRequested {
		return true, ErrQuit
	}
	if o.Err != nil {
		return true, o.Err
	}
	return o.Done, nil
}
