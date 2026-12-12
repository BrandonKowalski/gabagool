package ui

import (
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
	"github.com/veandco/go-sdl2/ttf"
)

const (
	defaultBlinkRate = 500 * time.Millisecond
	cursorWidth      = 2
	fieldFillAlpha   = 40
)

type TextField struct {
	Font      *ttf.Font
	BlinkRate time.Duration

	text    []rune
	cursor  int
	rect    sdl.FRect
	scroll  float32
	blink   time.Duration
	hidden  bool
	tex     *sdl.Texture
	texW    int32
	texH    int32
	texText string
	texFont *ttf.Font
	texCol  sdl.Color
	renders int
}

func NewTextField(font *ttf.Font, text string) *TextField {
	runes := []rune(text)
	return &TextField{Font: font, BlinkRate: defaultBlinkRate, text: runes, cursor: len(runes)}
}

func (f *TextField) Text() string { return string(f.text) }

func (f *TextField) Cursor() int { return f.cursor }

func (f *TextField) restartBlink() {
	f.blink = 0
	f.hidden = false
}

func (f *TextField) Insert(s string) {
	in := []rune(s)
	if len(in) == 0 {
		return
	}
	next := make([]rune, 0, len(f.text)+len(in))
	next = append(next, f.text[:f.cursor]...)
	next = append(next, in...)
	next = append(next, f.text[f.cursor:]...)
	f.text = next
	f.cursor += len(in)
	f.restartBlink()
	f.follow()
}

func (f *TextField) Backspace() {
	if f.cursor == 0 {
		f.restartBlink()
		return
	}
	f.text = append(f.text[:f.cursor-1], f.text[f.cursor:]...)
	f.cursor--
	f.restartBlink()
	f.follow()
}

func (f *TextField) MoveCursor(delta int) {
	f.cursor = min(max(f.cursor+delta, 0), len(f.text))
	f.restartBlink()
	f.follow()
}

func (f *TextField) Close() {
	f.release()
}

func (f *TextField) release() {
	if f.tex != nil {
		_ = f.tex.Destroy()
		f.tex = nil
	}
	f.texText = ""
}

func (f *TextField) fontHeight() float32 {
	if f.Font == nil {
		return 0
	}
	return float32(f.Font.Height())
}

func (f *TextField) Measure(c Constraints) Size {
	h := f.fontHeight() + 2*T().SpaceM
	if c.MaxW != Unbounded {
		return Size{W: c.MaxW, H: h}
	}
	w, _ := sizeText(f.Font, string(f.text))
	return Size{W: w + 2*T().TextPaddingX, H: h}
}

func (f *TextField) Layout(r sdl.FRect) {
	f.rect = snapRect(r)
	f.follow()
}

func (f *TextField) prefixWidth() float32 {
	w, _ := sizeText(f.Font, string(f.text[:f.cursor]))
	return w
}

func (f *TextField) follow() {
	visible := f.rect.W - 2*T().TextPaddingX
	if visible <= 0 {
		f.scroll = 0
		return
	}
	margin := min(T().TextPaddingX, visible/2)
	x := f.prefixWidth()
	if x-f.scroll > visible-margin-cursorWidth {
		f.scroll = x - visible + margin + cursorWidth
	}
	if x-f.scroll < margin {
		f.scroll = x - margin
	}
	f.scroll = px(max(f.scroll, 0))
}

func (f *TextField) cursorVisible() bool { return !f.hidden }

func (f *TextField) Update(dt time.Duration) {
	rate := f.BlinkRate
	if rate <= 0 {
		rate = defaultBlinkRate
	}
	f.blink += dt
	if n := f.blink / rate; n > 0 {
		if n%2 == 1 {
			f.hidden = !f.hidden
		}
		f.blink %= rate
	}
}

func (f *TextField) originX() float32 {
	return f.rect.X + T().TextPaddingX - f.scroll
}

func (f *TextField) textRect() sdl.FRect {
	w, h := sizeText(f.Font, string(f.text))
	if f.tex != nil {
		w, h = float32(f.texW), float32(f.texH)
	}
	return sdl.FRect{X: px(f.originX()), Y: f.rect.Y + px((f.rect.H-h)/2), W: w, H: h}
}

func (f *TextField) cursorRect() sdl.FRect {
	h := f.fontHeight()
	return sdl.FRect{
		X: px(f.originX() + f.prefixWidth()),
		Y: f.rect.Y + px((f.rect.H-h)/2),
		W: cursorWidth,
		H: h,
	}
}

func (f *TextField) sync(d *Drawer, col sdl.Color) {
	text := string(f.text)
	if f.texText == text && f.texFont == f.Font && f.texCol == col {
		return
	}
	f.release()
	f.texText, f.texFont, f.texCol = text, f.Font, col
	if f.Font == nil || text == "" {
		return
	}
	f.renders++
	surface, err := f.Font.RenderUTF8Blended(text, col)
	if err != nil || surface == nil {
		return
	}
	defer surface.Free()
	tex, err := internal.RendererOf(d).CreateTextureFromSurface(surface)
	if err != nil || tex == nil {
		return
	}
	f.tex, f.texW, f.texH = tex, surface.W, surface.H
}

func (f *TextField) Draw(d *Drawer) {
	if f.rect.W <= 0 || f.rect.H <= 0 {
		return
	}
	col := internal.GetTheme().TextColor
	fill := col
	fill.A = fieldFillAlpha
	fillRounded(d, f.rect, T().SpaceS, fill)
	f.sync(d, col)
	d.PushClip(f.rect)
	if f.tex != nil {
		d.Copy(f.tex, nil, f.textRect())
	}
	if !f.hidden {
		d.FillRect(f.cursorRect(), col)
	}
	d.PopClip()
}
