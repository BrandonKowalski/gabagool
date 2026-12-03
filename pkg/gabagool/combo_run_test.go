package gabagool

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
	"github.com/veandco/go-sdl2/sdl"
)

func registerTestChord(t *testing.T, strict bool, fired *atomic.Bool) {
	t.Helper()
	err := RegisterChord("run-chord", []constants.VirtualButton{
		constants.VirtualButtonL1, constants.VirtualButtonR1,
		constants.VirtualButtonStart, constants.VirtualButtonSelect,
	}, ChordOptions{Window: time.Second, Hold: 80 * time.Millisecond, Strict: strict, OnTrigger: func() { fired.Store(true) }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { UnregisterCombo("run-chord") })
}

func pressChord() {
	for _, k := range []sdl.Keycode{sdl.K_l, sdl.K_r, sdl.K_RETURN, sdl.K_SPACE} {
		sdl.PushEvent(keyEvent(k, true))
	}
}

func TestChordHoldFiresThroughRun(t *testing.T) {
	useRunWindow(t)
	var fired atomic.Bool
	registerTestChord(t, true, &fired)
	pressChord()
	p := newProbe(2 * time.Second)
	p.onTick = func(p *probeScreen) Outcome {
		if time.Since(p.started) < 40*time.Millisecond && fired.Load() {
			t.Error("chord fired before the hold elapsed")
		}
		return Outcome{Done: fired.Load()}
	}
	if err := Run(p); err != nil {
		t.Fatalf("chord never fired: %v", err)
	}
}

func TestStrictChordCancelledByOtherButtonThroughRun(t *testing.T) {
	useRunWindow(t)
	var fired atomic.Bool
	registerTestChord(t, true, &fired)
	pressChord()
	sdl.PushEvent(keyEvent(sdl.K_a, true))
	p := newProbe(time.Second)
	p.onTick = func(p *probeScreen) Outcome {
		return Outcome{Done: time.Since(p.started) > 300*time.Millisecond}
	}
	if err := Run(p); err != nil {
		t.Fatal(err)
	}
	if fired.Load() {
		t.Fatal("strict chord fired although another button was pressed during the hold")
	}
}
