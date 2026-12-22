package ui

import (
	"math"
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
	"github.com/veandco/go-sdl2/ttf"
)

const optionFitCacheLimit = 512

type OptionRow struct {
	Label  string
	Value  string
	Swatch *sdl.Color
	Header bool
}

type OptionList struct {
	Font         *ttf.Font
	Rows         []OptionRow
	Focused      int
	First        int
	Scroll       bool
	MarqueeSpeed float32
	MarqueePause time.Duration

	rect      sdl.FRect
	laidOut   bool
	snapNext  bool
	seenFocus int
	seenFirst int
	offset    float32
	pillY     float32
	label     optionMarquee
	value     optionMarquee

	fit     map[optionFitKey]string
	widths  map[string]float32
	fitFont *ttf.Font
}

type optionFitKey struct {
	text string
	w    float32
}

type optionMarquee struct {
	Marquee
	row  int
	text string
	box  float32
}

func (m *optionMarquee) track(row int, text string, textW, box float32) {
	if m.row == row && m.text == text && m.box == box {
		return
	}
	m.row, m.text, m.box = row, text, box
	m.Reset(textW, box)
}

func NewOptionList(font *ttf.Font) *OptionList {
	return &OptionList{
		Font:    font,
		Scroll:  true,
		label:   optionMarquee{row: -1},
		value:   optionMarquee{row: -1},
		Focused: -1,
	}
}

func (o *OptionList) PageSize() int {
	return max(1, int(math.Floor(float64(o.rect.H/T().RowHeight))))
}

func (o *OptionList) Measure(c Constraints) Size {
	w := c.MaxW
	if w == Unbounded {
		w = 0
	}
	h := float32(len(o.Rows)) * T().RowHeight
	if c.MaxH != Unbounded {
		h = min(h, c.MaxH)
	}
	return Size{W: w, H: h}
}

func (o *OptionList) Layout(r sdl.FRect) {
	r = snapRect(r)
	if !o.laidOut || r.Y != o.rect.Y || r.H != o.rect.H {
		o.snapNext = true
	}
	o.laidOut = true
	o.rect = r
}

func (o *OptionList) focusValid() bool {
	return o.Focused >= 0 && o.Focused < len(o.Rows)
}

func (o *OptionList) pillRect() sdl.FRect {
	if !o.focusValid() || o.Rows[o.Focused].Header {
		return sdl.FRect{}
	}
	return sdl.FRect{X: o.rect.X, Y: o.rect.Y + px(o.pillY) - px(o.offset), W: o.rect.W, H: T().RowHeight}
}

func (o *OptionList) swatchSize() float32 {
	return px(0.8 * float32(o.Font.Height()))
}

func (o *OptionList) textWidth(text string) float32 {
	if text == "" {
		return 0
	}
	o.resetCaches()
	if w, ok := o.widths[text]; ok {
		return w
	}
	w, _ := sizeText(o.Font, text)
	o.widths[text] = w
	return w
}

func (o *OptionList) resetCaches() {
	if o.fit == nil || o.fitFont != o.Font || len(o.fit) > optionFitCacheLimit || len(o.widths) > optionFitCacheLimit {
		o.fit = make(map[optionFitKey]string)
		o.widths = make(map[string]float32)
		o.fitFont = o.Font
	}
}

func (o *OptionList) fitText(text string, w float32) string {
	o.resetCaches()
	key := optionFitKey{text, w}
	if s, ok := o.fit[key]; ok {
		return s
	}
	s := internal.Ellipsize(text, int32(w), func(s string) int32 {
		tw, _ := sizeText(o.Font, s)
		return int32(tw)
	})
	o.fit[key] = s
	return s
}

type optionBoxes struct {
	labelW, valueW       float32
	labelBox, valueBox   float32
	swatchExtra, textBox float32
}

func (o *OptionList) boxes(row OptionRow) optionBoxes {
	t := T()
	var b optionBoxes
	if row.Swatch != nil {
		b.swatchExtra = o.swatchSize() + t.SpaceS
	}
	b.labelW = o.textWidth(row.Label)
	b.valueW = o.textWidth(row.Value) + b.swatchExtra
	contentW := o.rect.W - 2*t.TextPaddingX
	b.labelBox, b.valueBox = splitWidths(contentW, t.SpaceXL, b.labelW, b.valueW)
	b.textBox = max(0, b.valueBox-b.swatchExtra)
	return b
}

func splitWidths(contentW, gap, labelW, valueW float32) (float32, float32) {
	avail := contentW - gap
	var labelMax float32
	switch {
	case labelW+valueW <= avail:
		labelMax = labelW
	case valueW <= avail/2:
		labelMax = avail - valueW
	case labelW <= avail/2:
		labelMax = labelW
	default:
		labelMax = avail / 2
	}
	valueMax := max(contentW-min(labelW, labelMax)-gap, contentW/4)
	return float32(math.Floor(float64(labelMax))), float32(math.Floor(float64(valueMax)))
}

func (o *OptionList) Update(dt time.Duration) {
	if len(o.Rows) == 0 || o.Font == nil {
		o.snapNext = true
		o.offset, o.pillY = 0, 0
		o.label.row, o.value.row = -1, -1
		return
	}
	t := T()
	targetOffset := float32(o.First) * t.RowHeight
	targetY := float32(o.Focused) * t.RowHeight
	jumped := abs(o.Focused-o.seenFocus) > 1 || abs(o.First-o.seenFirst) > 1
	o.seenFocus, o.seenFirst = o.Focused, o.First
	snap := o.snapNext || jumped
	o.snapNext = false

	if snap {
		o.offset, o.pillY = targetOffset, targetY
	} else {
		o.offset = Follow(o.offset, targetOffset, t.FollowHalfLife, dt)
		if o.focusValid() {
			o.pillY = Follow(o.pillY, targetY, t.FollowHalfLife, dt)
			if targetY < o.offset || targetY+t.RowHeight > o.offset+o.rect.H {
				o.pillY = targetY
			}
		}
	}

	if !o.focusValid() {
		o.label.row, o.value.row = -1, -1
		o.snapNext = true
		return
	}
	row := o.Rows[o.Focused]
	b := o.boxes(row)
	o.label.track(o.Focused, row.Label, b.labelW, b.labelBox)
	o.value.track(o.Focused, row.Value, b.valueW-b.swatchExtra, b.textBox)
	if !o.Scroll {
		o.label.Update(dt, 0, 0)
		o.value.Update(dt, 0, 0)
		return
	}
	speed, pause := marqueeTiming(o.MarqueeSpeed, o.MarqueePause)
	o.label.Update(dt, speed, pause)
	o.value.Update(dt, speed, pause)
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func (o *OptionList) Draw(d *Drawer) {
	if o.Font == nil || o.rect.W <= 0 || o.rect.H <= 0 || len(o.Rows) == 0 {
		return
	}
	t := T()
	theme := internal.GetTheme()
	renderer := internal.RendererOf(d)
	clip := o.rect
	clip.H = min(clip.H, float32(o.PageSize())*t.RowHeight)
	d.PushClip(clip)
	defer d.PopClip()

	if pill := o.pillRect(); pill.W > 0 {
		fillRounded(d, pill, t.PillRadius, theme.HighlightColor)
	}

	bottom := o.rect.Y + o.rect.H
	start := max(0, int(math.Floor(float64(px(o.offset)/t.RowHeight))))
	for i := start; i < len(o.Rows); i++ {
		y := o.rect.Y + float32(i)*t.RowHeight - px(o.offset)
		if y >= bottom {
			break
		}
		o.drawRow(d, renderer, i, y, theme)
	}
}

func (o *OptionList) drawRow(d *Drawer, renderer *sdl.Renderer, i int, y float32, theme internal.Theme) {
	t := T()
	row := o.Rows[i]
	left := o.rect.X + t.TextPaddingX
	right := o.rect.X + o.rect.W - t.TextPaddingX
	if row.Header {
		drawHeader(d, renderer, o.Font, o.fitText(row.Label, right-left), listDimColor(theme), left, right, y)
		return
	}
	b := o.boxes(row)
	focused := i == o.Focused
	color := theme.TextColor
	if focused {
		color = theme.HighlightedTextColor
	}

	o.drawText(d, renderer, row.Label, color, left, y, b.labelBox, false, focused, &o.label)

	if row.Swatch != nil {
		sw := o.swatchSize()
		r := sdl.FRect{X: right - sw, Y: y + px((t.RowHeight-sw)/2), W: sw, H: sw}
		d.FillRect(r, theme.TextColor)
		d.FillRect(sdl.FRect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}, *row.Swatch)
	}

	if row.Value == "" {
		return
	}
	o.drawText(d, renderer, row.Value, color, right-b.swatchExtra-b.textBox, y, b.textBox, true, focused, &o.value)
}

func (o *OptionList) drawText(d *Drawer, renderer *sdl.Renderer, text string, color sdl.Color, x, y, box float32, rightAlign, focused bool, m *optionMarquee) {
	if text == "" || box <= 0 {
		return
	}
	scrolling := focused && o.Scroll && m.Active()
	shown := text
	if !scrolling {
		shown = o.fitText(text, box)
	}
	tex, w, h := internal.RenderTextCached(renderer, o.Font, shown, color)
	if tex == nil {
		return
	}
	top := y + px((T().RowHeight-float32(h))/2)
	if !scrolling {
		if rightAlign {
			x += box - float32(w)
		}
		d.Copy(tex, nil, sdl.FRect{X: px(x), Y: top, W: float32(w), H: float32(h)})
		return
	}
	d.PushClip(sdl.FRect{X: px(x), Y: y, W: box, H: T().RowHeight})
	d.Copy(tex, nil, sdl.FRect{X: px(x) - px(m.Offset()), Y: top, W: float32(w), H: float32(h)})
	d.PopClip()
}
