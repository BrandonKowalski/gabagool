package internal

import (
	"testing"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/veandco/go-sdl2/sdl"
)

func testProcessor() *Processor {
	return &Processor{
		mapping: &InputMapping{
			KeyboardMap: map[sdl.Keycode]constants.VirtualButton{sdl.K_a: constants.VirtualButtonA},
			JoystickHatMap: map[uint8]constants.VirtualButton{
				sdl.HAT_UP:   constants.VirtualButtonUp,
				sdl.HAT_DOWN: constants.VirtualButtonDown,
			},
		},
		gameControllerJoystickIndices: make(map[int]bool),
		axisStates:                    make(map[uint8]int8),
		hatStates:                     make(map[uint8]uint8),
		buttonStates:                  make(map[constants.VirtualButton]buttonState),
	}
}

func hat(v uint8) *sdl.JoyHatEvent {
	return &sdl.JoyHatEvent{Type: sdl.JOYHATMOTION, Hat: 0, Value: v}
}

type want struct {
	button  constants.VirtualButton
	pressed bool
}

func assertEvents(t *testing.T, got []*Event, w ...want) {
	t.Helper()
	if len(got) != len(w) {
		t.Fatalf("got %d events, want %d", len(got), len(w))
	}
	for i := range w {
		if got[i].Button != w[i].button || got[i].Pressed != w[i].pressed {
			t.Fatalf("event %d = %v/%v, want %v/%v", i, got[i].Button, got[i].Pressed, w[i].button, w[i].pressed)
		}
	}
}

func TestProcessSDLEventAllReturnsHatChangeInOrder(t *testing.T) {
	ip := testProcessor()
	assertEvents(t, ip.ProcessSDLEventAll(hat(sdl.HAT_UP)), want{constants.VirtualButtonUp, true})
	assertEvents(t, ip.ProcessSDLEventAll(hat(sdl.HAT_DOWN)),
		want{constants.VirtualButtonUp, false},
		want{constants.VirtualButtonDown, true},
	)
	if len(ip.eventQueue) != 0 {
		t.Fatalf("queue left with %d events", len(ip.eventQueue))
	}
}

func TestProcessSDLEventAllPutsOwnEventBeforeQueued(t *testing.T) {
	ip := testProcessor()
	ip.eventQueue = []*Event{{Button: constants.VirtualButtonDown, Pressed: true}}
	key := &sdl.KeyboardEvent{Type: sdl.KEYDOWN, Keysym: sdl.Keysym{Sym: sdl.K_a}}
	assertEvents(t, ip.ProcessSDLEventAll(key),
		want{constants.VirtualButtonA, true},
		want{constants.VirtualButtonDown, true},
	)
	if len(ip.eventQueue) != 0 {
		t.Fatalf("queue left with %d events", len(ip.eventQueue))
	}
}

func TestProcessSDLEventAllUnmappedReturnsNothing(t *testing.T) {
	ip := testProcessor()
	key := &sdl.KeyboardEvent{Type: sdl.KEYDOWN, Keysym: sdl.Keysym{Sym: sdl.K_z}}
	if got := ip.ProcessSDLEventAll(key); len(got) != 0 {
		t.Fatalf("got %d events", len(got))
	}
}

func TestProcessSDLEventStillDrainsQueueOneAtATime(t *testing.T) {
	ip := testProcessor()
	ip.ProcessSDLEvent(hat(sdl.HAT_UP))
	first := ip.ProcessSDLEvent(hat(sdl.HAT_DOWN))
	if first == nil || first.Button != constants.VirtualButtonUp || first.Pressed {
		t.Fatalf("first %+v", first)
	}
	second := ip.ProcessSDLEvent(&sdl.KeyboardEvent{Type: sdl.KEYDOWN, Keysym: sdl.Keysym{Sym: sdl.K_a}})
	if second == nil || second.Button != constants.VirtualButtonDown || !second.Pressed {
		t.Fatalf("second %+v", second)
	}
}

func TestMy355IgnoresKeyboardEvents(t *testing.T) {
	t.Setenv("PLATFORM", "my355")
	ip := testProcessor()
	key := &sdl.KeyboardEvent{Type: sdl.KEYDOWN, Keysym: sdl.Keysym{Sym: sdl.K_a}}
	if ev := ip.ProcessSDLEvent(key); ev != nil {
		t.Fatalf("keyboard event on my355 produced %+v", ev)
	}
	if !KeyboardInputDisabled() {
		t.Fatal("KeyboardInputDisabled false on my355")
	}
}
