package internal

import (
	"sync"
	"testing"
	"time"
)

func TestToastQueueEmpty(t *testing.T) {
	var q toastQueue
	if _, ok := q.active(time.Unix(0, 0)); ok {
		t.Fatal("empty queue returned a toast")
	}
}

func TestToastQueueShowsInOrder(t *testing.T) {
	var q toastQueue
	q.push("first", ToastOptions{Duration: time.Second})
	q.push("second", ToastOptions{Duration: time.Second, Position: ToastTop})
	start := time.Unix(100, 0)

	got, ok := q.active(start)
	if !ok || got.Message != "first" {
		t.Fatalf("first toast = %+v, %v", got, ok)
	}
	got, _ = q.active(start.Add(999 * time.Millisecond))
	if got.Message != "first" {
		t.Fatalf("toast before its duration ended = %q, want first", got.Message)
	}
	got, ok = q.active(start.Add(time.Second))
	if !ok || got.Message != "second" || got.Position != ToastTop {
		t.Fatalf("toast after the first ended = %+v, %v, want second at the top", got, ok)
	}
	if _, ok := q.active(start.Add(2 * time.Second)); ok {
		t.Fatal("queue still showed a toast after both ended")
	}
}

func TestToastQueueDurationStartsWhenShown(t *testing.T) {
	var q toastQueue
	q.push("first", ToastOptions{Duration: time.Second})
	q.push("second", ToastOptions{Duration: time.Second})
	start := time.Unix(100, 0)
	q.active(start)
	late := start.Add(5 * time.Second)
	got, ok := q.active(late)
	if !ok || got.Message != "second" {
		t.Fatalf("toast after a long gap = %+v, %v, want second", got, ok)
	}
	got, ok = q.active(late.Add(500 * time.Millisecond))
	if !ok || got.Message != "second" {
		t.Fatalf("second toast ended early: %+v, %v", got, ok)
	}
}

func TestToastQueueDefaultDuration(t *testing.T) {
	var q toastQueue
	q.push("hello", ToastOptions{})
	start := time.Unix(100, 0)
	q.active(start)
	if _, ok := q.active(start.Add(DefaultToastDuration - time.Millisecond)); !ok {
		t.Fatal("toast ended before the default duration")
	}
	if _, ok := q.active(start.Add(DefaultToastDuration)); ok {
		t.Fatal("toast outlived the default duration")
	}
}

func TestToastQueueNegativeDurationUsesDefault(t *testing.T) {
	var q toastQueue
	q.push("hello", ToastOptions{Duration: -time.Second})
	start := time.Unix(100, 0)
	q.active(start)
	if _, ok := q.active(start.Add(time.Second)); !ok {
		t.Fatal("negative duration did not fall back to the default")
	}
}

func TestToastQueueIgnoresEmptyMessage(t *testing.T) {
	var q toastQueue
	q.push("", ToastOptions{})
	if _, ok := q.active(time.Unix(0, 0)); ok {
		t.Fatal("empty message was queued")
	}
}

func TestToastQueueDefaultPositionIsBottom(t *testing.T) {
	var q toastQueue
	q.push("hello", ToastOptions{})
	got, _ := q.active(time.Unix(0, 0))
	if got.Position != ToastBottom {
		t.Fatalf("default position = %v, want bottom", got.Position)
	}
}

func TestToastQueueClear(t *testing.T) {
	var q toastQueue
	q.push("first", ToastOptions{})
	q.push("second", ToastOptions{})
	q.active(time.Unix(0, 0))
	q.clear()
	if _, ok := q.active(time.Unix(0, 0)); ok {
		t.Fatal("queue showed a toast after clear")
	}
}

func TestToastQueueConcurrentPush(t *testing.T) {
	var q toastQueue
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			q.push("hi", ToastOptions{Duration: time.Millisecond})
		}()
	}
	now := time.Unix(0, 0)
	seen := 0
	for i := 0; i < 1000 && seen < 50; i++ {
		if _, ok := q.active(now); ok {
			seen++
		}
		now = now.Add(time.Millisecond)
	}
	wg.Wait()
	for {
		if _, ok := q.active(now); !ok {
			break
		}
		seen++
		now = now.Add(time.Millisecond)
	}
	if seen != 50 {
		t.Fatalf("saw %d toasts, want 50", seen)
	}
}

func TestToastRectPositions(t *testing.T) {
	const w, h, boxW, boxH int32 = 1024, 768, 300, 60
	bottom := toastRect(ToastBottom, w, h, boxW, boxH, 1)
	top := toastRect(ToastTop, w, h, boxW, boxH, 1)
	center := toastRect(ToastCenter, w, h, boxW, boxH, 1)
	for name, r := range map[string]struct{ X, Y int32 }{"bottom": {bottom.X, bottom.Y}, "top": {top.X, top.Y}, "center": {center.X, center.Y}} {
		if r.X != (w-boxW)/2 {
			t.Errorf("%s toast x = %d, want centred %d", name, r.X, (w-boxW)/2)
		}
	}
	if center.Y != (h-boxH)/2 {
		t.Errorf("center toast y = %d, want %d", center.Y, (h-boxH)/2)
	}
	if !(top.Y < center.Y && center.Y < bottom.Y) {
		t.Errorf("toast rows out of order: top %d, center %d, bottom %d", top.Y, center.Y, bottom.Y)
	}
	if bottom.Y+boxH > h-20-50 {
		t.Errorf("bottom toast reaches %d, into the footer band starting at %d", bottom.Y+boxH, h-20-50)
	}
}
