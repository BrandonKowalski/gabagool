package ui

import (
	"sync/atomic"
	"time"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
	"github.com/veandco/go-sdl2/ttf"
)

type TimeFormat int

const (
	TimeFormat24Hour TimeFormat = iota
	TimeFormat12Hour
)

type DynamicStatusBarIcon struct {
	text atomic.Value
}

func NewDynamicStatusBarIcon(initialText string) *DynamicStatusBarIcon {
	d := &DynamicStatusBarIcon{}
	d.text.Store(initialText)
	return d
}

func (d *DynamicStatusBarIcon) SetText(s string) {
	d.text.Store(s)
}

func (d *DynamicStatusBarIcon) GetText() string {
	if v := d.text.Load(); v != nil {
		return v.(string)
	}
	return ""
}

type StatusBarIcon struct {
	Text    string
	Dynamic *DynamicStatusBarIcon
}

type StatusBarOptions struct {
	Enabled    bool
	ShowTime   bool
	TimeFormat TimeFormat
	Icons      []StatusBarIcon
}

func DefaultStatusBarOptions() StatusBarOptions {
	return StatusBarOptions{
		Enabled:    false,
		ShowTime:   true,
		TimeFormat: TimeFormat24Hour,
		Icons:      nil,
	}
}

func formatCurrentTime(format TimeFormat) string {
	now := time.Now()
	if format == TimeFormat12Hour {
		return now.Format("3:04 PM")
	}
	return now.Format("15:04")
}

type textMeasure func(font *ttf.Font, text string) (float32, float32)

func sizeMeasure(font *ttf.Font, text string) (float32, float32) {
	return sizeText(font, text)
}

func cachedMeasure(renderer *sdl.Renderer, color sdl.Color) textMeasure {
	return func(font *ttf.Font, text string) (float32, float32) {
		tex, w, h := internal.RenderTextCached(renderer, font, text, color)
		if tex == nil {
			return 0, 0
		}
		return float32(w), float32(h)
	}
}

type StatusBar struct {
	Options StatusBarOptions

	rect sdl.FRect
}

type statusBarGeometry struct {
	texts    []string
	widths   []float32
	contentH float32
	pillW    float32
	pillH    float32
	padX     float32
	padY     float32
	gap      float32
}

func (s *StatusBar) texts() []string {
	if !s.Options.Enabled {
		return nil
	}
	var texts []string
	for i, icon := range s.Options.Icons {
		if i >= 3 {
			break
		}
		text := icon.Text
		if icon.Dynamic != nil {
			text = icon.Dynamic.GetText()
		}
		if text != "" {
			texts = append(texts, text)
		}
	}
	if s.Options.ShowTime {
		texts = append(texts, formatCurrentTime(s.Options.TimeFormat))
	}
	return texts
}

func (s *StatusBar) geometry(font *ttf.Font, measure textMeasure) statusBarGeometry {
	t := T()
	g := statusBarGeometry{padX: t.SpaceM, padY: t.SpaceS, gap: t.SpaceS}
	g.texts = s.texts()
	var contentW float32
	for i, text := range g.texts {
		w, h := measure(font, text)
		g.widths = append(g.widths, w)
		if i > 0 {
			contentW += g.gap
		}
		contentW += w
		g.contentH = max(g.contentH, h)
	}
	if contentW <= 0 {
		return statusBarGeometry{}
	}
	g.pillW = contentW + 2*g.padX
	g.pillH = g.contentH + 2*g.padY
	return g
}

func (s *StatusBar) Width() float32 {
	g := s.geometry(internal.Fonts.SmallFont, sizeMeasure)
	if g.pillW <= 0 {
		return 0
	}
	t := T()
	return t.ScreenMargin + g.pillW + t.SpaceS
}

func (s *StatusBar) Measure(c Constraints) Size {
	g := s.geometry(internal.Fonts.SmallFont, sizeMeasure)
	return Size{W: g.pillW, H: g.pillH}
}

func (s *StatusBar) Layout(r sdl.FRect) { s.rect = r }

func (s *StatusBar) Update(dt time.Duration) {}

func (s *StatusBar) Draw(d *Drawer) {
	if !s.Options.Enabled {
		return
	}
	font := internal.Fonts.SmallFont
	theme := internal.GetTheme()
	renderer := internal.RendererOf(d)
	g := s.geometry(font, cachedMeasure(renderer, theme.HintColor))
	if g.pillW <= 0 {
		return
	}
	pill := sdl.FRect{X: s.rect.X + s.rect.W - g.pillW, Y: s.rect.Y, W: g.pillW, H: g.pillH}
	if atlas := internal.Shapes(); atlas != nil {
		atlas.DrawRoundedRect(d, pill, T().PillRadius, theme.AccentColor)
	}
	x := pill.X + g.padX
	for i, text := range g.texts {
		tex, w, h := internal.RenderTextCached(renderer, font, text, theme.HintColor)
		if tex != nil {
			d.Copy(tex, nil, sdl.FRect{X: x, Y: pill.Y + g.padY + (g.contentH-float32(h))/2, W: float32(w), H: float32(h)})
		}
		x += g.widths[i] + g.gap
	}
}
