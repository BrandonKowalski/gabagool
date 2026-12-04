package ui

import (
	"math"
	"testing"
	"time"
)

func TestFollowIsFrameRateIndependent(t *testing.T) {
	a := float32(0)
	for i := 0; i < 6; i++ {
		a = Follow(a, 100, 45*time.Millisecond, 10*time.Millisecond)
	}
	b := float32(0)
	for i := 0; i < 2; i++ {
		b = Follow(b, 100, 45*time.Millisecond, 30*time.Millisecond)
	}
	if math.Abs(float64(a-b)) > 0.01 {
		t.Fatalf("%v vs %v", a, b)
	}
}

func TestFollowHalvesDistancePerHalfLife(t *testing.T) {
	if v := Follow(0, 100, 45*time.Millisecond, 45*time.Millisecond); math.Abs(float64(v-50)) > 0.01 {
		t.Fatalf("%v", v)
	}
}

func TestFollowSnapsWhenClose(t *testing.T) {
	if v := Follow(99.7, 100, 45*time.Millisecond, time.Millisecond); v != 100 {
		t.Fatalf("got %v, want 100", v)
	}
}

func TestFollowZeroHalfLifeReturnsTarget(t *testing.T) {
	if v := Follow(0, 100, 0, time.Millisecond); v != 100 {
		t.Fatalf("got %v, want 100", v)
	}
}
