package ui

import (
	"math"
	"strings"
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
	"github.com/veandco/go-sdl2/ttf"
)

const (
	listFitCacheLimit = 256
	listValueShare    = 0.4
	listDimAlpha      = 140
)

type listFitKey struct {
	text string
	w    float32
}

type List struct {
	State           *ListState
	Font            *ttf.Font
	ItemSpacing     float32
	InputDelay      time.Duration
	EmptyMessage    string
	EmptyColor      sdl.Color
	Scroll          bool
	MarqueeSpeed    float32
	MarqueePause    time.Duration
	MaxPillFraction float32

	onSelect  func(i int, item *MenuItem)
	now       func() time.Time
	lastInput time.Time

	rect      sdl.FRect
	laidOut   bool
	snapNext  bool
	repeatHop bool
	seenJump  uint64
	offset    float32
	pillY     float32
	pillW     float32
	marquee   Marquee
	marqueeOn int
	marqueeT  string
	marqueeW  float32

	fit     map[listFitKey]string
	widths  map[string]float32
	fitFont *ttf.Font
}

func NewList(state *ListState, font *ttf.Font) *List {
	return &List{
		State:           state,
		Font:            font,
		InputDelay:      constants.DefaultInputDelay,
		EmptyColor:      sdl.Color{R: 255, G: 255, B: 255, A: 255},
		Scroll:          true,
		MaxPillFraction: 1,
		marqueeOn:       -1,
	}
}

func (l *List) OnSelect(fn func(i int, item *MenuItem)) {
	l.onSelect = fn
}

func (l *List) RowPitch() float32 {
	return T().RowHeight + px(l.ItemSpacing)
}

func (l *List) pillRect() sdl.FRect {
	if len(l.State.Items) == 0 {
		return sdl.FRect{}
	}
	return sdl.FRect{X: l.rect.X, Y: l.rect.Y + px(l.pillY) - l.drawOffset(), W: px(l.pillW), H: T().RowHeight}
}

func (l *List) scrollOffset() float32 {
	return l.offset
}

func (l *List) drawOffset() float32 {
	return px(l.offset)
}

func (l *List) RowTop(i int) float32 {
	return l.rowTop(i)
}

func (l *List) rowTop(i int) float32 {
	return l.rect.Y + float32(i)*l.RowPitch() - l.drawOffset()
}

func (l *List) rowTextRect(x, top float32, w, h int32) sdl.FRect {
	return sdl.FRect{X: px(x), Y: top + px((T().RowHeight-float32(h))/2), W: float32(w), H: float32(h)}
}

func (l *List) maxPillW() float32 {
	return px(l.rect.W * l.MaxPillFraction)
}

func (l *List) maxTextW() float32 {
	t := T()
	return max(0, l.maxPillW()-t.TextPaddingX-t.PillPaddingX)
}

func (l *List) valueW(item MenuItem) float32 {
	if item.Header || item.Value == "" {
		return 0
	}
	w := min(l.textWidth(item.Value)+T().SpaceXL, listValueShare*l.maxTextW())
	return float32(math.Floor(float64(w)))
}

func (l *List) textW(item MenuItem) float32 {
	return l.maxTextW() - l.valueW(item)
}

func listDimColor(theme internal.Theme) sdl.Color {
	c := theme.TextColor
	c.A = listDimAlpha
	return c
}

func (l *List) Measure(c Constraints) Size {
	w := c.MaxW
	if w == Unbounded {
		w = 0
	}
	h := float32(len(l.State.Items)) * l.RowPitch()
	if c.MaxH != Unbounded {
		h = min(h, c.MaxH)
	}
	return Size{W: w, H: h}
}

func (l *List) Layout(r sdl.FRect) {
	r = snapRect(r)
	pages := int(math.Floor(float64(r.H / l.RowPitch())))
	if pages < 1 {
		pages = 1
	}
	l.State.SetPageSize(pages)
	if !l.laidOut || r.Y != l.rect.Y || r.H != l.rect.H {
		l.snapNext = true
	}
	l.laidOut = true
	l.rect = r
}

func (l *List) HandleInput(ev Event) bool {
	if !ev.Pressed {
		return false
	}
	page := max(l.State.PageSize, 1)
	var delta int
	switch ev.Button {
	case constants.VirtualButtonUp:
		delta = -1
	case constants.VirtualButtonDown:
		delta = 1
	case constants.VirtualButtonLeft:
		delta = -page
	case constants.VirtualButtonRight:
		delta = page
	default:
		return false
	}
	if len(l.State.Items) == 0 {
		return true
	}
	if !ev.Repeat {
		if l.now == nil {
			l.now = time.Now
		}
		now := l.now()
		if !l.lastInput.IsZero() && now.Sub(l.lastInput) < l.InputDelay {
			return true
		}
		l.lastInput = now
	}
	before := l.State.Selected
	beforeStart := l.State.VisibleStart
	if l.State.Reorder {
		l.State.MoveItem(delta)
	} else {
		l.State.MoveSelection(delta)
	}
	if ev.Repeat && l.State.VisibleStart != beforeStart {
		l.repeatHop = true
	}
	if l.State.Selected != before && l.onSelect != nil {
		l.onSelect(l.State.Selected, &l.State.Items[l.State.Selected])
	}
	return true
}

func (l *List) Update(dt time.Duration) {
	s := l.State
	if len(s.Items) == 0 {
		l.snapNext = true
		l.seenJump = s.jumpSeq
		l.offset, l.pillY, l.pillW = 0, 0, 0
		l.marqueeOn = -1
		return
	}
	s.Clamp()
	t := T()
	pitch := l.RowPitch()
	row := s.Selected - s.VisibleStart
	targetOffset := float32(s.VisibleStart) * pitch
	targetY := float32(s.Selected) * pitch
	item := s.Items[s.Selected]
	text := s.RowText(s.Selected)
	textW, _ := sizeText(l.Font, text)
	targetW := min(l.maxPillW(), textW+2*t.PillPaddingX)
	if l.valueW(item) > 0 {
		targetW = l.maxPillW()
	}
	if !s.Selectable(s.Selected) {
		targetW = 0
	}

	snap := l.snapNext || row < 0 || row >= s.PageSize
	if s.jumpSeq != l.seenJump {
		l.seenJump = s.jumpSeq
		if s.LastJump() == JumpFar {
			snap = true
		}
	}
	l.snapNext = false
	hop := l.repeatHop
	l.repeatHop = false

	if snap {
		l.offset, l.pillY, l.pillW = targetOffset, targetY, targetW
	} else {
		l.offset = Follow(l.offset, targetOffset, t.FollowHalfLife, dt)
		l.pillY = Follow(l.pillY, targetY, t.FollowHalfLife, dt)
		l.pillW = Follow(l.pillW, targetW, t.FollowHalfLife, dt)
		if hop {
			l.offset, l.pillY = targetOffset, targetY
		}
		if targetY < l.offset || targetY+t.RowHeight > l.offset+l.rect.H {
			l.pillY = targetY
		}
	}

	boxW := l.textW(item)
	if s.Selected != l.marqueeOn || text != l.marqueeT || boxW != l.marqueeW {
		l.marqueeOn = s.Selected
		l.marqueeT = text
		l.marqueeW = boxW
		l.marquee.Reset(textW, boxW)
	}
	if !l.Scroll {
		l.marquee.Update(dt, 0, 0)
		return
	}
	speed, pause := marqueeTiming(l.MarqueeSpeed, l.MarqueePause)
	l.marquee.Update(dt, speed, pause)
}

func (l *List) focusedText(text string, boxW float32) (string, bool) {
	if !l.Scroll || !l.marquee.Active() {
		return l.fitText(text, boxW), false
	}
	return text, true
}

func (l *List) resetCaches() {
	if l.fit == nil || l.fitFont != l.Font || len(l.fit) > listFitCacheLimit || len(l.widths) > listFitCacheLimit {
		l.fit = make(map[listFitKey]string)
		l.widths = make(map[string]float32)
		l.fitFont = l.Font
	}
}

func (l *List) textWidth(text string) float32 {
	if text == "" {
		return 0
	}
	l.resetCaches()
	if w, ok := l.widths[text]; ok {
		return w
	}
	w, _ := sizeText(l.Font, text)
	l.widths[text] = w
	return w
}

func (l *List) fitText(text string, w float32) string {
	l.resetCaches()
	key := listFitKey{text, w}
	if s, ok := l.fit[key]; ok {
		return s
	}
	s := internal.Ellipsize(text, int32(w), func(s string) int32 {
		tw, _ := sizeText(l.Font, s)
		return int32(tw)
	})
	l.fit[key] = s
	return s
}

func (l *List) Draw(d *Drawer) {
	if l.Font == nil || l.rect.W <= 0 || l.rect.H <= 0 {
		return
	}
	if len(l.State.Items) == 0 {
		d.PushClip(l.rect)
		l.drawEmpty(d)
		d.PopClip()
		return
	}
	clip := l.rect
	clip.H = min(clip.H, float32(max(l.State.PageSize, 1))*l.RowPitch())
	d.PushClip(clip)
	l.drawRows(d)
	d.PopClip()
}

func (l *List) drawRows(d *Drawer) {
	s := l.State
	t := T()
	theme := internal.GetTheme()
	renderer := internal.RendererOf(d)
	pitch := l.RowPitch()

	if pill := l.pillRect(); pill.W > 0 {
		fillRounded(d, pill, t.PillRadius, theme.HighlightColor)
	}

	textX := l.rect.X + t.TextPaddingX
	textRight := textX + l.maxTextW()
	dim := listDimColor(theme)
	bottom := l.rect.Y + l.rect.H
	for i := max(0, int(math.Floor(float64(l.drawOffset()/pitch)))); i < len(s.Items); i++ {
		y := l.rowTop(i)
		if y >= bottom {
			break
		}
		item := s.Items[i]
		text := s.RowText(i)
		if item.Header {
			drawHeader(d, renderer, l.Font, l.fitText(text, textRight-textX), dim, textX, textRight, y)
			continue
		}
		focused := i == s.Selected
		valueColor := dim
		if focused {
			valueColor = theme.HighlightedTextColor
			l.drawFocused(d, renderer, text, theme.HighlightedTextColor, textX, y, l.textW(item))
		} else if tex, w, h := internal.RenderTextCached(renderer, l.Font, l.fitText(text, l.textW(item)), theme.TextColor); tex != nil {
			d.Copy(tex, nil, l.rowTextRect(textX, y, w, h))
		}
		l.drawValue(d, renderer, item, valueColor, textRight, y)
	}
}

func drawHeader(d *Drawer, renderer *sdl.Renderer, font *ttf.Font, text string, color sdl.Color, x, right, y float32) {
	t := T()
	var textEnd float32
	if tex, w, h := internal.RenderTextCached(renderer, font, text, color); tex != nil {
		r := sdl.FRect{X: px(x), Y: y + px((t.RowHeight-float32(h))/2), W: float32(w), H: float32(h)}
		d.Copy(tex, nil, r)
		textEnd = r.X + r.W
	} else {
		textEnd = px(x)
	}
	ruleX := px(textEnd + t.TextPaddingX)
	if ruleEnd := px(right); ruleEnd > ruleX {
		thick := px(1)
		d.FillRect(sdl.FRect{X: ruleX, Y: y + px((t.RowHeight-thick)/2), W: ruleEnd - ruleX, H: thick}, color)
	}
}

func (l *List) drawValue(d *Drawer, renderer *sdl.Renderer, item MenuItem, color sdl.Color, right, y float32) {
	box := l.valueW(item) - T().SpaceXL
	if box <= 0 {
		return
	}
	tex, w, h := internal.RenderTextCached(renderer, l.Font, l.fitText(item.Value, box), color)
	if tex == nil {
		return
	}
	d.Copy(tex, nil, l.rowTextRect(right-float32(w), y, w, h))
}

func (l *List) drawFocused(d *Drawer, renderer *sdl.Renderer, text string, color sdl.Color, x, y, boxW float32) {
	rowH := T().RowHeight
	shown, scrolling := l.focusedText(text, boxW)
	if !scrolling {
		tex, w, h := internal.RenderTextCached(renderer, l.Font, shown, color)
		if tex != nil {
			d.Copy(tex, nil, l.rowTextRect(x, y, w, h))
		}
		return
	}
	tex, w, h := internal.RenderTextCached(renderer, l.Font, shown, color)
	if tex == nil {
		return
	}
	d.PushClip(sdl.FRect{X: x, Y: y, W: boxW, H: rowH})
	d.Copy(tex, nil, l.rowTextRect(x-px(l.marquee.Offset()), y, w, h))
	d.PopClip()
}

func (l *List) drawEmpty(d *Drawer) {
	if l.EmptyMessage == "" {
		return
	}
	renderer := internal.RendererOf(d)
	normalized := strings.ReplaceAll(strings.ReplaceAll(l.EmptyMessage, "\r\n", "\n"), "\r", "\n")
	lines := strings.Split(normalized, "\n")
	lineH := float32(l.Font.Height())
	top := l.rect.Y + px((l.rect.H-float32(len(lines))*lineH)/2)
	for i, line := range lines {
		if line == "" {
			continue
		}
		tex, w, h := internal.RenderTextCached(renderer, l.Font, line, l.EmptyColor)
		if tex == nil {
			continue
		}
		d.Copy(tex, nil, sdl.FRect{
			X: l.rect.X + px((l.rect.W-float32(w))/2),
			Y: top + float32(i)*lineH + px((lineH-float32(h))/2),
			W: float32(w),
			H: float32(h),
		})
	}
}
