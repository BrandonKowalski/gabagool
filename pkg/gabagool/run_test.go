package gabagool

import (
	"errors"
	"testing"
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

var errTimeout = errors.New("timeout")

func useRunWindow(t *testing.T) {
	t.Helper()
	t.Setenv("SDL_VIDEODRIVER", "dummy")
	restore, err := internal.UseTestWindow(640, 480)
	if err != nil {
		t.Skipf("no dummy video: %v", err)
	}
	useTestUI(t)
	sdl.FlushEvents(sdl.FIRSTEVENT, sdl.LASTEVENT)
	t.Cleanup(func() {
		sdl.FlushEvents(sdl.FIRSTEVENT, sdl.LASTEVENT)
		restore()
	})
}

type probeScreen struct {
	started time.Time
	limit   time.Duration
	frames  int
	events  []ui.Event
	onTick  func(p *probeScreen) Outcome
	onInput func(p *probeScreen, ev ui.Event) Outcome
}

func newProbe(limit time.Duration) *probeScreen {
	return &probeScreen{started: time.Now(), limit: limit}
}

func (p *probeScreen) Root() ui.Component { return ui.Column(0) }

func (p *probeScreen) HandleInput(ev ui.Event) Outcome {
	p.events = append(p.events, ev)
	if p.onInput != nil {
		return p.onInput(p, ev)
	}
	return Outcome{}
}

func (p *probeScreen) Tick(dt time.Duration) Outcome {
	p.frames++
	if p.onTick != nil {
		if o := p.onTick(p); o.Done || o.Err != nil {
			return o
		}
	}
	if time.Since(p.started) > p.limit {
		return Outcome{Err: errTimeout}
	}
	return Outcome{}
}

func pushQuit() {
	sdl.PushEvent(&sdl.QuitEvent{Type: sdl.QUIT})
}

func TestRunReturnsOnQuit(t *testing.T) {
	useRunWindow(t)
	pushQuit()
	start := time.Now()
	if err := Run(newProbe(time.Second)); err != ErrQuit {
		t.Fatalf("err %v", err)
	}
	if time.Since(start) > time.Second {
		t.Fatal("quit took too long")
	}
}

func TestRunReturnsNilOnDoneAndErrOnErr(t *testing.T) {
	useRunWindow(t)
	p := newProbe(time.Second)
	p.onTick = func(p *probeScreen) Outcome { return Outcome{Done: p.frames >= 3} }
	if err := Run(p); err != nil {
		t.Fatalf("err %v", err)
	}
	if p.frames != 3 {
		t.Fatalf("frames %d", p.frames)
	}
	boom := errors.New("boom")
	p = newProbe(time.Second)
	p.onTick = func(*probeScreen) Outcome { return Outcome{Done: true, Err: boom} }
	if err := Run(p); err != boom {
		t.Fatalf("err %v", err)
	}
}

func TestQuitInNestedRunIsStickyUntilOutermostReturns(t *testing.T) {
	useRunWindow(t)
	var innerErr, lateErr error
	outer := newProbe(time.Second)
	outer.onTick = func(p *probeScreen) Outcome {
		if p.frames == 2 {
			pushQuit()
			innerErr = Run(newProbe(time.Second))
			late := newProbe(time.Second)
			lateErr = Run(late)
			if late.frames != 0 {
				t.Errorf("late run drew %d frames", late.frames)
			}
			return Outcome{Done: true}
		}
		return Outcome{}
	}
	if err := Run(outer); err != ErrQuit {
		t.Fatalf("outer err %v", err)
	}
	if innerErr != ErrQuit || lateErr != ErrQuit {
		t.Fatalf("inner %v late %v", innerErr, lateErr)
	}
	after := newProbe(time.Second)
	after.onTick = func(*probeScreen) Outcome { return Outcome{Done: true} }
	if err := Run(after); err != nil {
		t.Fatalf("quit flag not cleared: %v", err)
	}
}

func keyEvent(sym sdl.Keycode, down bool) *sdl.KeyboardEvent {
	typ := uint32(sdl.KEYUP)
	state := uint8(sdl.RELEASED)
	if down {
		typ, state = sdl.KEYDOWN, sdl.PRESSED
	}
	return &sdl.KeyboardEvent{Type: typ, State: state, Keysym: sdl.Keysym{Sym: sym}}
}

func TestRunSynthesizesRepeatsForHeldDirections(t *testing.T) {
	useRunWindow(t)
	sdl.PushEvent(keyEvent(sdl.K_DOWN, true))
	p := newProbe(time.Second)
	p.onTick = func(p *probeScreen) Outcome {
		return Outcome{Done: time.Since(p.started) > 400*time.Millisecond}
	}
	if err := Run(p); err != nil {
		t.Fatal(err)
	}
	if len(p.events) < 3 {
		t.Fatalf("events %+v", p.events)
	}
	if p.events[0] != (ui.Event{Button: constants.VirtualButtonDown, Pressed: true}) {
		t.Fatalf("first %+v", p.events[0])
	}
	for _, ev := range p.events[1:] {
		if ev != (ui.Event{Button: constants.VirtualButtonDown, Pressed: true, Repeat: true}) {
			t.Fatalf("repeat %+v", ev)
		}
	}
}

func TestRunDoesNotRepeatNonDirectional(t *testing.T) {
	useRunWindow(t)
	sdl.PushEvent(keyEvent(sdl.K_a, true))
	p := newProbe(time.Second)
	p.onTick = func(p *probeScreen) Outcome {
		return Outcome{Done: time.Since(p.started) > 300*time.Millisecond}
	}
	if err := Run(p); err != nil {
		t.Fatal(err)
	}
	if len(p.events) != 1 {
		t.Fatalf("events %+v", p.events)
	}
}

func TestNestedRunResetsEnclosingRepeat(t *testing.T) {
	useRunWindow(t)
	sdl.PushEvent(keyEvent(sdl.K_DOWN, true))
	outer := newProbe(time.Second)
	outer.onInput = func(p *probeScreen, ev ui.Event) Outcome {
		if len(p.events) == 1 {
			inner := newProbe(time.Second)
			inner.onTick = func(*probeScreen) Outcome { return Outcome{Done: true} }
			Run(inner)
		}
		return Outcome{}
	}
	outer.onTick = func(p *probeScreen) Outcome {
		return Outcome{Done: time.Since(p.started) > 400*time.Millisecond}
	}
	if err := Run(outer); err != nil {
		t.Fatal(err)
	}
	if len(outer.events) != 1 {
		t.Fatalf("enclosing run kept repeating: %+v", outer.events)
	}
}

func TestRunStopsPollingOnceDone(t *testing.T) {
	useRunWindow(t)
	sdl.PushEvent(keyEvent(sdl.K_a, true))
	sdl.PushEvent(keyEvent(sdl.K_a, false))
	p := newProbe(time.Second)
	p.onInput = func(*probeScreen, ui.Event) Outcome { return Outcome{Done: true} }
	if err := Run(p); err != nil {
		t.Fatal(err)
	}
	next := newProbe(time.Second)
	next.onInput = func(*probeScreen, ui.Event) Outcome { return Outcome{Done: true} }
	if err := Run(next); err != nil {
		t.Fatal(err)
	}
	if len(next.events) != 1 || next.events[0].Pressed {
		t.Fatalf("next screen events %+v", next.events)
	}
}

func TestListPresetMapsQuitToCurrentResult(t *testing.T) {
	useRunWindow(t)
	opts := testOptions(5)
	opts.SelectedIndex = 2
	pushQuit()
	res, err := List(opts)
	if err != nil {
		t.Fatalf("err %v", err)
	}
	if res == nil || res.Action != ListActionSelected || len(res.Selected) != 0 || len(res.Items) != 5 {
		t.Fatalf("%+v", res)
	}
	if &res.Items[0] != &opts.Items[0] {
		t.Fatal("result items are not the options items")
	}
}

func TestListPresetReturnsSelection(t *testing.T) {
	useRunWindow(t)
	opts := testOptions(5)
	sdl.PushEvent(keyEvent(sdl.K_DOWN, true))
	sdl.PushEvent(keyEvent(sdl.K_DOWN, false))
	sdl.PushEvent(keyEvent(sdl.K_a, true))
	res, err := List(opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Selected) != 1 || res.Selected[0] != 1 {
		t.Fatalf("%+v", res)
	}
}

type rawProbe struct {
	*probeScreen
	raw []sdl.Event
}

func (r *rawProbe) HandleRawInput(ev sdl.Event) Outcome {
	r.raw = append(r.raw, ev)
	return Outcome{Done: true}
}

func TestRunRawInputBypassesProcessor(t *testing.T) {
	useRunWindow(t)
	sdl.PushEvent(keyEvent(sdl.K_a, true))
	r := &rawProbe{probeScreen: newProbe(time.Second)}
	if err := Run(r); err != nil {
		t.Fatal(err)
	}
	if len(r.raw) != 1 {
		t.Fatalf("raw %+v", r.raw)
	}
	ke, ok := r.raw[0].(*sdl.KeyboardEvent)
	if !ok || ke.Keysym.Sym != sdl.K_a {
		t.Fatalf("raw event %#v", r.raw[0])
	}
	if len(r.events) != 0 {
		t.Fatalf("HandleInput called: %+v", r.events)
	}
}

func TestRunRawInputStillQuits(t *testing.T) {
	useRunWindow(t)
	pushQuit()
	r := &rawProbe{probeScreen: newProbe(time.Second)}
	if err := Run(r); err != ErrQuit {
		t.Fatalf("err %v", err)
	}
	if len(r.raw) != 0 {
		t.Fatalf("raw %+v", r.raw)
	}
}
