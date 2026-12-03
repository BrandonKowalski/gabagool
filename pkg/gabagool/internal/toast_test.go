package internal

import (
	"sync"
	"testing"
	"time"
)

func TestToastQueueOrder(t *testing.T) {
	var q toastQueue
	q.push("first", ToastOptions{Duration: time.Second})
	q.push("second", ToastOptions{Duration: time.Second, Position: ToastTop})
	start := time.Unix(100, 0)

	msg, _, ok := q.active(start)
	if !ok || msg != "first" {
		t.Fatalf("first toast = %q, %v", msg, ok)
	}
	msg, _, _ = q.active(start.Add(999 * time.Millisecond))
	if msg != "first" {
		t.Fatalf("toast before its duration ended = %q, want first", msg)
	}
	msg, opts, ok := q.active(start.Add(time.Second))
	if !ok || msg != "second" || opts.Position != ToastTop {
		t.Fatalf("toast after the first ended = %q %+v %v, want second at the top", msg, opts, ok)
	}
	if _, _, ok := q.active(start.Add(2 * time.Second)); ok {
		t.Fatal("queue still showed a toast after both ended")
	}
}

func TestToastDurationFromFirstShow(t *testing.T) {
	var q toastQueue
	t0 := time.Unix(100, 0)
	q.push("first", ToastOptions{})
	q.push("second", ToastOptions{})
	q.active(t0)
	late := t0.Add(2 * time.Second)
	msg, _, ok := q.active(late)
	if !ok || msg != "second" {
		t.Fatalf("toast at t0+2s = %q, %v, want second", msg, ok)
	}
	if msg, _, ok = q.active(t0.Add(3900 * time.Millisecond)); !ok || msg != "second" {
		t.Fatalf("second toast ended early: %q, %v", msg, ok)
	}
	if _, _, ok = q.active(t0.Add(4100 * time.Millisecond)); ok {
		t.Fatal("second toast outlived its duration")
	}
}

func TestToastDefaultsAndEmpty(t *testing.T) {
	for _, d := range []time.Duration{0, -time.Second} {
		var q toastQueue
		q.push("hello", ToastOptions{Duration: d})
		start := time.Unix(100, 0)
		_, opts, _ := q.active(start)
		if opts.Position != ToastBottom {
			t.Fatalf("default position = %v, want bottom", opts.Position)
		}
		if opts.Duration != DefaultToastDuration {
			t.Fatalf("duration %v became %v, want default", d, opts.Duration)
		}
		if _, _, ok := q.active(start.Add(DefaultToastDuration - time.Millisecond)); !ok {
			t.Fatal("toast ended before the default duration")
		}
		if _, _, ok := q.active(start.Add(DefaultToastDuration)); ok {
			t.Fatal("toast outlived the default duration")
		}
	}
	var q toastQueue
	q.push("", ToastOptions{})
	if _, _, ok := q.active(time.Unix(0, 0)); ok {
		t.Fatal("empty message was queued")
	}
}

func TestToastClear(t *testing.T) {
	var q toastQueue
	q.push("first", ToastOptions{})
	q.push("second", ToastOptions{})
	q.active(time.Unix(0, 0))
	q.clear()
	if _, _, ok := q.active(time.Unix(0, 0)); ok {
		t.Fatal("queue showed a toast after clear")
	}
}

func TestToastConcurrentPush(t *testing.T) {
	var q toastQueue
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			q.push("hi", ToastOptions{Duration: time.Millisecond})
		}()
	}
	wg.Wait()
	now := time.Unix(0, 0)
	seen := 0
	for {
		if _, _, ok := q.active(now); !ok {
			break
		}
		seen++
		now = now.Add(time.Millisecond)
	}
	if seen != 50 {
		t.Fatalf("saw %d toasts, want 50", seen)
	}
}
