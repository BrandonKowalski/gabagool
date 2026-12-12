package ui

import (
	"math"
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
	"github.com/veandco/go-sdl2/ttf"
)

const keyFillAlpha = 40

type labelKey struct {
	glyph bool
	text  string
	color sdl.Color
}

type labelTexture struct {
	tex  *sdl.Texture
	w, h int32
}

type Keyboard struct {
	Font      *ttf.Font
	GlyphFont *ttf.Font

	OnType      func(s string)
	OnBackspace func()
	OnEnter     func()

	layout    KeyboardLayout
	rows      [][]*key
	cols      int
	selRow    int
	selCol    int
	anchorX   int32
	anchorSet bool
	shift     bool
	symbols   bool

	bounds sdl.Rect

	labels       map[labelKey]labelTexture
	labelFont    *ttf.Font
	labelGlyph   *ttf.Font
	labelShift   bool
	labelSymbols bool
}

func NewKeyboard(layout KeyboardLayout, shortcuts []URLShortcut) *Keyboard {
	rows, cols := layoutRows(layout, shortcuts)
	return &Keyboard{layout: layout, rows: rows, cols: cols}
}

func (k *Keyboard) ToggleShift() {
	if k.layout == KeyboardLayoutNumeric {
		return
	}
	k.shift = !k.shift
}

func (k *Keyboard) ToggleSymbols() {
	if k.layout == KeyboardLayoutNumeric {
		return
	}
	k.symbols = !k.symbols
}

func (k *Keyboard) Close() {
	k.freeLabels()
}

func (k *Keyboard) freeLabels() {
	for _, l := range k.labels {
		if l.tex != nil {
			_ = l.tex.Destroy()
		}
	}
	k.labels = nil
}

func (k *Keyboard) keyRect(r, c int) sdl.Rect {
	return k.rows[r][c].rect
}

func floorDiv(a, b int32) int32 {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

func (k *Keyboard) Measure(c Constraints) Size {
	var s Size
	if c.MaxW != Unbounded {
		s.W = c.MaxW
	}
	if c.MaxH != Unbounded {
		s.H = c.MaxH
	}
	return s
}

const (
	keyboardWidthShare = 0.86
	keyGapWidth        = 0.014
	keyMaxAspect       = 4.0 / 3
)

func roundPx(v float64) int32 {
	return int32(math.Round(v))
}

func (k *Keyboard) Bounds() sdl.Rect {
	return k.bounds
}

func (k *Keyboard) Layout(r sdl.FRect) {
	a := snapRect(r)
	x, y, w, h := int32(a.X), int32(a.Y), int32(a.W), int32(a.H)
	share := keyboardWidthShare
	if k.layout == KeyboardLayoutNumeric {
		share = 0.5
	}
	w = min(roundPx(float64(w)*share), w)
	g := max(roundPx(float64(a.W)*keyboardWidthShare*keyGapWidth), 1)
	c := int32(k.cols)
	n := int32(len(k.rows))
	u := max(floorDiv(w-(c-1)*g, c), 0)
	rw := c*u + (c-1)*g
	x0 := x + floorDiv(int32(a.W)-rw, 2)
	keyH := max(min(floorDiv(h-(n-1)*g, n), roundPx(float64(u)*keyMaxAspect)), 0)
	gh := n*keyH + (n-1)*g
	y0 := y + floorDiv(h-gh, 2)
	for i, row := range k.rows {
		layoutKeyRow(row, x0, y0+int32(i)*(keyH+g), rw, keyH, u, g)
	}
	k.bounds = sdl.Rect{X: x0, Y: y0, W: rw, H: gh}
}

func layoutKeyRow(row []*key, x0, y, rw, keyH, u, g int32) {
	var fixed, flex int32
	for _, kk := range row {
		if kk.flex {
			flex++
			continue
		}
		span := int32(kk.span)
		fixed += span*u + (span-1)*g
	}
	gaps := int32(len(row)-1) * g
	x := x0
	var each, last int32
	if flex > 0 {
		left := rw - fixed - gaps
		each = floorDiv(left, flex)
		last = left - (flex-1)*each
	} else {
		x += floorDiv(rw-fixed-gaps, 2)
	}
	seen := int32(0)
	for _, kk := range row {
		var kw int32
		switch {
		case kk.flex:
			seen++
			kw = each
			if seen == flex {
				kw = last
			}
		default:
			span := int32(kk.span)
			kw = span*u + (span-1)*g
		}
		kk.rect = sdl.Rect{X: x, Y: y, W: max(kw, 0), H: keyH}
		x += kw + g
	}
}

func (k *Keyboard) HandleInput(ev Event) bool {
	if !ev.Pressed {
		return false
	}
	switch ev.Button {
	case constants.VirtualButtonUp:
		k.moveVertical(-1)
	case constants.VirtualButtonDown:
		k.moveVertical(1)
	case constants.VirtualButtonLeft:
		k.moveHorizontal(-1)
	case constants.VirtualButtonRight:
		k.moveHorizontal(1)
	case constants.VirtualButtonA:
		k.activate()
	default:
		return false
	}
	return true
}

func (k *Keyboard) moveHorizontal(step int) {
	k.anchorSet = false
	n := len(k.rows[k.selRow])
	k.selCol = ((k.selCol+step)%n + n) % n
}

func (k *Keyboard) moveVertical(step int) {
	n := len(k.rows)
	to := ((k.selRow+step)%n + n) % n
	if !k.anchorSet {
		r := k.keyRect(k.selRow, k.selCol)
		k.anchorX = r.X + r.W/2
		k.anchorSet = true
	}
	best, bestGap := 0, int32(-1)
	for c := range k.rows[to] {
		r := k.keyRect(to, c)
		gap := max(r.X-k.anchorX, k.anchorX-(r.X+r.W), 0)
		if bestGap < 0 || gap < bestGap {
			best, bestGap = c, gap
		}
	}
	k.selRow, k.selCol = to, best
}

func (k *Keyboard) value(kk *key) string {
	switch {
	case k.symbols:
		return kk.symbol
	case k.shift:
		return kk.upper
	}
	return kk.lower
}

func (k *Keyboard) activate() {
	kk := k.rows[k.selRow][k.selCol]
	switch kk.kind {
	case keyChar, keyShortcut:
		k.typeText(k.value(kk))
	case keySpace:
		k.typeText(" ")
	case keyBackspace:
		if k.OnBackspace != nil {
			k.OnBackspace()
		}
	case keyEnter:
		if k.OnEnter != nil {
			k.OnEnter()
		}
	case keyShift:
		k.ToggleShift()
	case keySymbols:
		k.ToggleSymbols()
	}
}

func (k *Keyboard) typeText(s string) {
	if k.OnType != nil {
		k.OnType(s)
	}
}

func (k *Keyboard) Update(time.Duration) {}

func (k *Keyboard) active(kk *key) bool {
	switch kk.kind {
	case keyShift:
		return k.shift && !k.symbols
	case keySymbols:
		return k.symbols
	}
	return false
}

func (k *Keyboard) colors(theme internal.Theme, kk *key, selected bool) (sdl.Color, sdl.Color) {
	switch {
	case selected:
		return theme.HighlightColor, theme.HighlightedTextColor
	case k.active(kk):
		return theme.AccentColor, theme.ButtonLabelColor
	}
	fill := theme.TextColor
	fill.A = keyFillAlpha
	return fill, theme.TextColor
}

func (k *Keyboard) label(kk *key) (string, bool) {
	switch kk.kind {
	case keyBackspace:
		return glyphBackspace, true
	case keyEnter:
		return glyphEnter, true
	case keyShift:
		return glyphShift, true
	case keySymbols:
		if k.symbols {
			return lettersLabel, false
		}
		return symbolsLabel, false
	case keySpace:
		return "", false
	}
	return k.value(kk), false
}

func (k *Keyboard) syncLabels() {
	if k.labelFont == k.Font && k.labelGlyph == k.GlyphFont && k.labelShift == k.shift && k.labelSymbols == k.symbols {
		return
	}
	k.freeLabels()
	k.labelFont, k.labelGlyph, k.labelShift, k.labelSymbols = k.Font, k.GlyphFont, k.shift, k.symbols
}

func (k *Keyboard) texture(d *Drawer, text string, glyph bool, col sdl.Color) labelTexture {
	id := labelKey{glyph: glyph, text: text, color: col}
	if l, ok := k.labels[id]; ok {
		return l
	}
	if k.labels == nil {
		k.labels = make(map[labelKey]labelTexture)
	}
	var l labelTexture
	font := k.Font
	if glyph {
		font = k.GlyphFont
	}
	if font != nil && text != "" {
		if surface, err := font.RenderUTF8Blended(text, col); err == nil && surface != nil {
			if tex, err := internal.RendererOf(d).CreateTextureFromSurface(surface); err == nil && tex != nil {
				l = labelTexture{tex: tex, w: surface.W, h: surface.H}
			}
			surface.Free()
		}
	}
	k.labels[id] = l
	return l
}

func rectF(r sdl.Rect) sdl.FRect {
	return sdl.FRect{X: float32(r.X), Y: float32(r.Y), W: float32(r.W), H: float32(r.H)}
}

func (k *Keyboard) Draw(d *Drawer) {
	k.syncLabels()
	theme := internal.GetTheme()
	radius := T().SpaceS
	for r, row := range k.rows {
		for c, kk := range row {
			if kk.rect.W <= 0 || kk.rect.H <= 0 {
				continue
			}
			fill, ink := k.colors(theme, kk, r == k.selRow && c == k.selCol)
			fillRounded(d, rectF(kk.rect), radius, fill)
			k.drawLabel(d, kk, ink)
		}
	}
}

func (k *Keyboard) drawLabel(d *Drawer, kk *key, ink sdl.Color) {
	r := kk.rect
	if kk.kind == keySpace {
		bw, bh := r.W/3, int32(T().SpaceXS)
		d.FillRect(rectF(sdl.Rect{X: r.X + (r.W-bw)/2, Y: r.Y + floorDiv(r.H-bh, 2), W: bw, H: bh}), ink)
		return
	}
	text, glyph := k.label(kk)
	l := k.texture(d, text, glyph, ink)
	if l.tex == nil {
		return
	}
	dst := rectF(sdl.Rect{X: r.X + floorDiv(r.W-l.w, 2), Y: r.Y + floorDiv(r.H-l.h, 2), W: l.w, H: l.h})
	if l.w <= r.W && l.h <= r.H {
		d.Copy(l.tex, nil, dst)
		return
	}
	d.PushClip(rectF(r))
	d.Copy(l.tex, nil, dst)
	d.PopClip()
}
