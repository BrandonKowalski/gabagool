package internal

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
)

const testHold = 60 * time.Millisecond

func heldChord(t *testing.T, strict bool) (*Processor, *atomic.Int32, *atomic.Int32) {
	t.Helper()
	ip := NewInputProcessor()
	var triggers, releases atomic.Int32
	err := ip.RegisterChord("unlock", []constants.VirtualButton{constants.VirtualButtonL1, constants.VirtualButtonR1}, ChordOptions{
		Window:    time.Second,
		Hold:      testHold,
		Strict:    strict,
		OnTrigger: func() { triggers.Add(1) },
		OnRelease: func() { releases.Add(1) },
	})
	if err != nil {
		t.Fatal(err)
	}
	return ip, &triggers, &releases
}

func pressChord(ip *Processor) {
	ip.updateButtonState(constants.VirtualButtonL1, true)
	ip.updateButtonState(constants.VirtualButtonR1, true)
}

func releaseChord(ip *Processor) {
	ip.updateButtonState(constants.VirtualButtonL1, false)
	ip.updateButtonState(constants.VirtualButtonR1, false)
}

func waitPastHold() {
	time.Sleep(3 * testHold)
}

func TestChordHoldFiresOnlyAfterHeld(t *testing.T) {
	ip, triggers, _ := heldChord(t, false)
	pressChord(ip)
	if got := triggers.Load(); got != 0 {
		t.Fatalf("triggered %d times before the hold elapsed", got)
	}
	waitPastHold()
	if got := triggers.Load(); got != 1 {
		t.Fatalf("triggered %d times after the hold, want 1", got)
	}
	evt := ip.ProcessComboEvent()
	if evt == nil || evt.ComboID != "unlock" || !evt.Triggered {
		t.Fatalf("combo event after hold = %+v, want a triggered unlock event", evt)
	}
}

func TestChordHoldReleaseBeforeHoldCancels(t *testing.T) {
	ip, triggers, releases := heldChord(t, false)
	pressChord(ip)
	ip.updateButtonState(constants.VirtualButtonR1, false)
	waitPastHold()
	if got := triggers.Load(); got != 0 {
		t.Fatalf("triggered %d times after an early release", got)
	}
	if got := releases.Load(); got != 0 {
		t.Fatalf("released %d times for a chord that never triggered", got)
	}
	if evt := ip.ProcessComboEvent(); evt != nil {
		t.Fatalf("combo event after an early release = %+v, want none", evt)
	}
}

func TestChordHoldReleaseAfterTriggerFiresRelease(t *testing.T) {
	ip, _, releases := heldChord(t, false)
	pressChord(ip)
	waitPastHold()
	ip.updateButtonState(constants.VirtualButtonL1, false)
	if got := releases.Load(); got != 1 {
		t.Fatalf("released %d times, want 1", got)
	}
}

func TestChordHoldStrictOtherPressCancels(t *testing.T) {
	ip, triggers, _ := heldChord(t, true)
	pressChord(ip)
	ip.updateButtonState(constants.VirtualButtonA, true)
	ip.updateButtonState(constants.VirtualButtonA, false)
	waitPastHold()
	if got := triggers.Load(); got != 0 {
		t.Fatalf("triggered %d times after another button was pressed", got)
	}
}

func TestChordHoldStrictNeedsFullReleaseToRetry(t *testing.T) {
	ip, triggers, _ := heldChord(t, true)
	pressChord(ip)
	ip.updateButtonState(constants.VirtualButtonA, true)
	ip.updateButtonState(constants.VirtualButtonA, false)
	ip.updateButtonState(constants.VirtualButtonR1, false)
	ip.updateButtonState(constants.VirtualButtonR1, true)
	waitPastHold()
	if got := triggers.Load(); got != 0 {
		t.Fatalf("triggered %d times without releasing every chord button", got)
	}
	releaseChord(ip)
	pressChord(ip)
	waitPastHold()
	if got := triggers.Load(); got != 1 {
		t.Fatalf("triggered %d times after a clean retry, want 1", got)
	}
}

func TestChordHoldStrictRefusesWhenOtherAlreadyHeld(t *testing.T) {
	ip, triggers, _ := heldChord(t, true)
	ip.updateButtonState(constants.VirtualButtonA, true)
	pressChord(ip)
	waitPastHold()
	if got := triggers.Load(); got != 0 {
		t.Fatalf("triggered %d times while another button was held", got)
	}
}

func TestChordHoldNotStrictIgnoresOtherPress(t *testing.T) {
	ip, triggers, _ := heldChord(t, false)
	pressChord(ip)
	ip.updateButtonState(constants.VirtualButtonA, true)
	waitPastHold()
	if got := triggers.Load(); got != 1 {
		t.Fatalf("triggered %d times, want 1 when not strict", got)
	}
}

func TestChordWithoutHoldFiresImmediately(t *testing.T) {
	ip := NewInputProcessor()
	var triggers atomic.Int32
	if err := ip.RegisterChord("quick", []constants.VirtualButton{constants.VirtualButtonL1, constants.VirtualButtonR1}, ChordOptions{
		Window:    time.Second,
		OnTrigger: func() { triggers.Add(1) },
	}); err != nil {
		t.Fatal(err)
	}
	pressChord(ip)
	if got := triggers.Load(); got != 1 {
		t.Fatalf("triggered %d times, want 1 at once", got)
	}
}

func TestStrictChordWithoutHoldRefusesWhenOtherHeld(t *testing.T) {
	ip := NewInputProcessor()
	var triggers atomic.Int32
	if err := ip.RegisterChord("quick", []constants.VirtualButton{constants.VirtualButtonL1, constants.VirtualButtonR1}, ChordOptions{
		Window:    time.Second,
		Strict:    true,
		OnTrigger: func() { triggers.Add(1) },
	}); err != nil {
		t.Fatal(err)
	}
	ip.updateButtonState(constants.VirtualButtonA, true)
	pressChord(ip)
	if got := triggers.Load(); got != 0 {
		t.Fatalf("triggered %d times while another button was held", got)
	}
}

func TestChordHoldUnregisterCancelsPending(t *testing.T) {
	ip, triggers, _ := heldChord(t, false)
	pressChord(ip)
	ip.UnregisterCombo("unlock")
	waitPastHold()
	if got := triggers.Load(); got != 0 {
		t.Fatalf("triggered %d times after unregister", got)
	}
}
