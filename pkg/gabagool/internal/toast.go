package internal

import (
	"sync"
	"time"

	"github.com/veandco/go-sdl2/sdl"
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

type Toast struct {
	Message  string
	Position ToastPosition
	Duration time.Duration
}

type toastQueue struct {
	mu      sync.Mutex
	waiting []Toast
	current *Toast
	shownAt time.Time
}

var toasts toastQueue

func ShowToast(message string, opts ToastOptions) {
	toasts.push(message, opts)
}

func ClearToasts() {
	toasts.clear()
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
	q.waiting = append(q.waiting, Toast{Message: message, Position: opts.Position, Duration: opts.Duration})
}

func (q *toastQueue) clear() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.waiting = nil
	q.current = nil
}

func (q *toastQueue) active(now time.Time) (Toast, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.current != nil && now.Sub(q.shownAt) >= q.current.Duration {
		q.current = nil
	}
	if q.current == nil {
		if len(q.waiting) == 0 {
			return Toast{}, false
		}
		next := q.waiting[0]
		q.waiting = q.waiting[1:]
		q.current = &next
		q.shownAt = now
	}
	return *q.current, true
}

func toastRect(pos ToastPosition, screenW, screenH, boxW, boxH int32, scale float32) sdl.Rect {
	x := (screenW - boxW) / 2
	var y int32
	switch pos {
	case ToastTop:
		y = int32(30 * scale)
	case ToastCenter:
		y = (screenH - boxH) / 2
	default:
		y = screenH - 20 - int32(70*scale) - boxH
	}
	return sdl.Rect{X: x, Y: y, W: boxW, H: boxH}
}

func drawToast(renderer *sdl.Renderer, screenW, screenH int32) {
	toast, ok := toasts.active(time.Now())
	if !ok {
		return
	}
	font := Fonts.SmallFont
	theme := GetTheme()
	texture, textW, textH := RenderTextCached(renderer, font, toast.Message, theme.HighlightedTextColor)
	if texture == nil {
		return
	}
	scale := GetScaleFactor()
	padX := int32(30 * scale)
	padY := int32(14 * scale)
	maxTextW := screenW - 2*int32(40*scale) - 2*padX
	shownW := textW
	if shownW > maxTextW {
		shownW = maxTextW
	}
	box := toastRect(toast.Position, screenW, screenH, shownW+2*padX, textH+2*padY, scale)
	renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND)
	DrawRoundedRect(renderer, &box, box.H/2, theme.HighlightColor)
	src := sdl.Rect{X: 0, Y: 0, W: shownW, H: textH}
	dst := sdl.Rect{X: box.X + padX, Y: box.Y + padY, W: shownW, H: textH}
	renderer.Copy(texture, &src, &dst)
}
