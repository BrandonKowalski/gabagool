package ui

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
	"github.com/veandco/go-sdl2/ttf"
)

type Text struct {
	Text     string
	Font     *ttf.Font
	Color    sdl.Color
	Align    constants.TextAlign
	MaxWidth float32

	rect      sdl.FRect
	cached    bool
	cacheText string
	cacheFont *ttf.Font
	cacheW    float32
	cacheRows []string
}

func NewText(text string, font *ttf.Font, color sdl.Color) *Text {
	return &Text{Text: text, Font: font, Color: color, Align: constants.TextAlignCenter}
}

func (t *Text) Lines(width float32) []string {
	if t.cached && t.cacheText == t.Text && t.cacheFont == t.Font && t.cacheW == width {
		return t.cacheRows
	}
	t.cached = true
	t.cacheText = t.Text
	t.cacheFont = t.Font
	t.cacheW = width
	t.cacheRows = wrapText(t.Font, t.Text, width)
	return t.cacheRows
}

func wrapText(font *ttf.Font, text string, width float32) []string {
	if text == "" {
		return nil
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	var lines []string
	for _, paragraph := range strings.Split(text, "\n") {
		lines = append(lines, wrapParagraph(font, paragraph, width)...)
	}
	return lines
}

func wrapParagraph(font *ttf.Font, paragraph string, width float32) []string {
	words := strings.Fields(paragraph)
	if len(words) == 0 {
		return []string{""}
	}
	if width == Unbounded {
		return []string{strings.Join(words, " ")}
	}
	fits := func(s string) bool {
		w, _ := sizeText(font, s)
		return w <= width
	}
	var lines []string
	current := ""
	for _, word := range words {
		if current != "" {
			if joined := current + " " + word; fits(joined) {
				current = joined
				continue
			}
			lines = append(lines, current)
			current = ""
		}
		for !fits(word) {
			n := longestPrefix(word, fits)
			lines = append(lines, word[:n])
			word = word[n:]
		}
		current = word
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}

func longestPrefix(word string, fits func(string) bool) int {
	best := 0
	for i := range word {
		if i == 0 {
			continue
		}
		if !fits(word[:i]) {
			break
		}
		best = i
	}
	if best == 0 {
		_, size := utf8.DecodeRuneInString(word)
		return size
	}
	return best
}

func (t *Text) wrapWidth(maxW float32) float32 {
	if t.MaxWidth > 0 {
		return min(maxW, t.MaxWidth)
	}
	return maxW
}

func (t *Text) lineHeight() float32 {
	if t.Font == nil {
		return 0
	}
	return float32(t.Font.Height())
}

func (t *Text) Measure(c Constraints) Size {
	if t.Font == nil || t.Text == "" {
		return Size{}
	}
	lines := t.Lines(t.wrapWidth(c.MaxW))
	var widest float32
	for _, line := range lines {
		w, _ := sizeText(t.Font, line)
		widest = max(widest, w)
	}
	return Size{W: px(ceil32(widest)), H: float32(len(lines)) * t.lineHeight()}
}

func ceil32(v float32) float32 {
	if i := float32(int64(v)); i < v {
		return i + 1
	}
	return v
}

func (t *Text) Layout(r sdl.FRect) {
	t.rect = snapRect(r)
}

func (t *Text) Bounds() sdl.FRect {
	return t.rect
}

func (t *Text) Update(dt time.Duration) {}

func (t *Text) Draw(d *Drawer) {
	if t.Font == nil || t.Text == "" || t.rect.W <= 0 {
		return
	}
	renderer := internal.RendererOf(d)
	lh := t.lineHeight()
	for i, line := range t.Lines(t.wrapWidth(t.rect.W)) {
		tex, w, h := internal.RenderTextCached(renderer, t.Font, line, t.Color)
		if tex == nil {
			continue
		}
		x := t.rect.X
		switch t.Align {
		case constants.TextAlignCenter:
			x += px((t.rect.W - float32(w)) / 2)
		case constants.TextAlignRight:
			x += t.rect.W - float32(w)
		}
		d.Copy(tex, nil, sdl.FRect{X: x, Y: t.rect.Y + float32(i)*lh, W: float32(w), H: float32(h)})
	}
}
