package internal

import (
	"testing"
	"time"
)

func TestFrameIntervalDefaultsTo60(t *testing.T) {
	if FrameInterval(0) != time.Second/60 {
		t.Fatalf("FrameInterval(0) = %v, want %v", FrameInterval(0), time.Second/60)
	}
	if FrameInterval(-5) != time.Second/60 {
		t.Fatalf("FrameInterval(-5) = %v, want %v", FrameInterval(-5), time.Second/60)
	}
	if FrameInterval(120) != time.Second/120 {
		t.Fatalf("FrameInterval(120) = %v, want %v", FrameInterval(120), time.Second/120)
	}
}

func TestTickClampsSpikes(t *testing.T) {
	t0 := time.Unix(0, 0)
	c := NewFrameClock(time.Second/60, false, t0)
	if dt := c.Tick(t0.Add(3 * time.Second)); dt != MaxFrameDelta {
		t.Fatalf("dt %v", dt)
	}
}

func TestTickReturnsElapsed(t *testing.T) {
	t0 := time.Unix(0, 0)
	c := NewFrameClock(16*time.Millisecond, false, t0)
	if dt := c.Tick(t0.Add(17 * time.Millisecond)); dt != 17*time.Millisecond {
		t.Fatalf("dt %v", dt)
	}
}

func TestRemainingCountsDownToDeadline(t *testing.T) {
	t0 := time.Unix(0, 0)
	c := NewFrameClock(16*time.Millisecond, false, t0)
	c.Tick(t0)
	if r := c.Remaining(t0.Add(10 * time.Millisecond)); r != 6*time.Millisecond {
		t.Fatalf("%v", r)
	}
	if r := c.Remaining(t0.Add(20 * time.Millisecond)); r != 0 {
		t.Fatalf("%v", r)
	}
}

func TestDeadlineDoesNotDrift(t *testing.T) {
	t0 := time.Unix(0, 0)
	interval := 16 * time.Millisecond
	c := NewFrameClock(interval, false, t0)
	for i := 1; i <= 60; i++ {
		now := t0.Add(time.Duration(i-1)*interval + time.Millisecond)
		c.Tick(now)
		want := time.Duration(i) * interval
		if r := c.Remaining(t0); r != want {
			t.Fatalf("frame %d: deadline at %v, want %v", i, r, want)
		}
	}
}

func TestTickReanchorsWhenFarBehind(t *testing.T) {
	t0 := time.Unix(0, 0)
	interval := 16 * time.Millisecond
	c := NewFrameClock(interval, false, t0)
	now := t0.Add(time.Second)
	c.Tick(now)
	if r := c.Remaining(now); r != interval {
		t.Fatalf("%v", r)
	}
}

func TestVSyncHasNoRemaining(t *testing.T) {
	t0 := time.Unix(0, 0)
	c := NewFrameClock(16*time.Millisecond, true, t0)
	c.Tick(t0)
	if r := c.Remaining(t0); r != 0 {
		t.Fatalf("%v", r)
	}
}
