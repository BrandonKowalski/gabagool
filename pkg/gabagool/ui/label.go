package ui

import (
	"time"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
	"github.com/veandco/go-sdl2/ttf"
)

type Label struct {
	Text   string
	Font   *ttf.Font
	Color  sdl.Color
	Align  constants.TextAlign
	Scroll bool

	MarqueeSpeed float32
	MarqueePause time.Duration

	rect    sdl.FRect
	marquee Marquee
	fit     string
	synced  bool
	keyText string
	keyFont *ttf.Font
	keyW    float32
}

func NewLabel(text string, font *ttf.Font, color sdl.Color) *Label {
	t := T()
	return &Label{Text: text, Font: font, Color: color, MarqueeSpeed: t.MarqueeSpeed, MarqueePause: t.MarqueePause}
}

func sizeText(font *ttf.Font, text string) (float32, float32) {
	if font == nil || text == "" {
		return 0, 0
	}
	w, h, err := font.SizeUTF8(text)
	if err != nil {
		return 0, 0
	}
	return float32(w), float32(h)
}

func (l *Label) Measure(c Constraints) Size {
	w, h := sizeText(l.Font, l.Text)
	if l.Font != nil {
		h = float32(l.Font.Height())
	}
	if c.MaxW != Unbounded {
		w = min(w, c.MaxW)
	}
	return Size{W: w, H: h}
}

func (l *Label) Layout(r sdl.FRect) {
	l.rect = r
	l.sync()
}

func (l *Label) sync() {
	if l.synced && l.keyText == l.Text && l.keyFont == l.Font && l.keyW == l.rect.W {
		return
	}
	l.synced = true
	l.keyText = l.Text
	l.keyFont = l.Font
	l.keyW = l.rect.W
	textW, _ := sizeText(l.Font, l.Text)
	l.marquee.Reset(textW, l.rect.W)
	l.fit = internal.Ellipsize(l.Text, int32(l.rect.W), func(s string) int32 {
		w, _ := sizeText(l.Font, s)
		return int32(w)
	})
}

func (l *Label) scrolling() bool {
	return l.Scroll && l.marquee.Active()
}

func (l *Label) Update(dt time.Duration) {
	l.sync()
	if l.scrolling() {
		speed, pause := marqueeTiming(l.MarqueeSpeed, l.MarqueePause)
		l.marquee.Update(dt, speed, pause)
	}
}

func (l *Label) Draw(d *Drawer) {
	if l.Font == nil || l.Text == "" || l.rect.W <= 0 {
		return
	}
	l.sync()
	renderer := internal.RendererOf(d)
	if l.scrolling() {
		tex, w, h := internal.RenderTextCached(renderer, l.Font, l.Text, l.Color)
		if tex == nil {
			return
		}
		d.PushClip(l.rect)
		d.Copy(tex, nil, sdl.FRect{
			X: l.rect.X - l.marquee.Offset(),
			Y: l.rect.Y + (l.rect.H-float32(h))/2,
			W: float32(w),
			H: float32(h),
		})
		d.PopClip()
		return
	}
	tex, w, h := internal.RenderTextCached(renderer, l.Font, l.fit, l.Color)
	if tex == nil {
		return
	}
	x := l.rect.X
	switch l.Align {
	case constants.TextAlignCenter:
		x += (l.rect.W - float32(w)) / 2
	case constants.TextAlignRight:
		x += l.rect.W - float32(w)
	}
	d.Copy(tex, nil, sdl.FRect{X: x, Y: l.rect.Y + (l.rect.H-float32(h))/2, W: float32(w), H: float32(h)})
}
