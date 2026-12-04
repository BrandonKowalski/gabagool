package ui

import (
	"math/rand"
	"testing"
	"time"
)

func TestMarqueeInactiveWhenTextFits(t *testing.T) {
	var m Marquee
	m.Reset(200, 200)
	if m.Active() {
		t.Fatal("exact fit scrolls")
	}
	m.Reset(201, 200)
	if !m.Active() {
		t.Fatal("1px overflow does not scroll")
	}
}

func TestMarqueePausesThenScrollsThenReturns(t *testing.T) {
	var m Marquee
	m.Reset(300, 200)
	m.Update(1000*time.Millisecond, 100, 1250*time.Millisecond)
	if m.Offset() != 0 {
		t.Fatal("moved during pause")
	}
	m.Update(250*time.Millisecond+500*time.Millisecond, 100, 1250*time.Millisecond)
	if m.Offset() <= 0 || m.Offset() >= 100 {
		t.Fatalf("%v", m.Offset())
	}
	m.Update(2*time.Second, 100, 1250*time.Millisecond)
	if m.Offset() != 100 {
		t.Fatalf("far end pause: %v", m.Offset())
	}
	m.Update(2*time.Second, 100, 1250*time.Millisecond)
	if m.Offset() >= 100 {
		t.Fatalf("did not return: %v", m.Offset())
	}
}

func TestMarqueeNeverExceedsOverflow(t *testing.T) {
	var m Marquee
	m.Reset(517, 200)
	r := rand.New(rand.NewSource(1))
	var total time.Duration
	for total < 10*time.Second {
		dt := time.Duration(1+r.Intn(50)) * time.Millisecond
		total += dt
		m.Update(dt, 240, 1250*time.Millisecond)
		if o := m.Offset(); o < 0 || o > 317 {
			t.Fatalf("offset %v at %v", o, total)
		}
	}
}

func TestMarqueeResetRestartsAtZero(t *testing.T) {
	var m Marquee
	m.Reset(300, 200)
	m.Update(2*time.Second, 100, 500*time.Millisecond)
	m.Reset(300, 200)
	if m.Offset() != 0 {
		t.Fatalf("%v", m.Offset())
	}
}

func TestMarqueeInactiveStaysAtZero(t *testing.T) {
	var m Marquee
	m.Reset(100, 200)
	m.Update(5*time.Second, 100, time.Second)
	if m.Offset() != 0 {
		t.Fatalf("offset %v, want 0", m.Offset())
	}
}

func TestMarqueeTinyCycleDoesNotSpin(t *testing.T) {
	done := make(chan struct{})
	go func() {
		var m Marquee
		m.Reset(1e-8, 0)
		m.Update(16*time.Millisecond, 240, 0)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Update did not return")
	}
}
