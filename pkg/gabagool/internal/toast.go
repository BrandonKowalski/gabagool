package internal

import (
	"sync"
	"time"
)

type ToastPosition int

const (
	ToastBottom ToastPosition = iota
	ToastTop
	ToastCenter
)

const DefaultToastDuration = 2 * time.Second

type ToastOptions struct {
	Position ToastPosition
	Duration time.Duration
}

type queuedToast struct {
	message string
	opts    ToastOptions
}

type toastQueue struct {
	mu      sync.Mutex
	waiting []queuedToast
	current *queuedToast
	shownAt time.Time
}

var toasts toastQueue

func ShowToast(message string, opts ToastOptions) {
	toasts.push(message, opts)
}

func ClearToasts() {
	toasts.clear()
}

func ActiveToast(now time.Time) (string, ToastOptions, bool) {
	return toasts.active(now)
}

func (q *toastQueue) push(message string, opts ToastOptions) {
	if message == "" {
		return
	}
	if opts.Duration <= 0 {
		opts.Duration = DefaultToastDuration
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.waiting = append(q.waiting, queuedToast{message: message, opts: opts})
}

func (q *toastQueue) clear() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.waiting = nil
	q.current = nil
}

func (q *toastQueue) active(now time.Time) (string, ToastOptions, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.current != nil && now.Sub(q.shownAt) >= q.current.opts.Duration {
		q.current = nil
	}
	if q.current == nil {
		if len(q.waiting) == 0 {
			return "", ToastOptions{}, false
		}
		next := q.waiting[0]
		q.waiting = q.waiting[1:]
		q.current = &next
		q.shownAt = now
	}
	return q.current.message, q.current.opts, true
}
