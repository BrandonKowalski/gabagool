package gabagool

import (
	"errors"
	"math"
	"time"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
	"github.com/veandco/go-sdl2/ttf"
)

const maxVisibleOptions = 3

var (
	carouselArrowColor      = sdl.Color{R: 180, G: 180, B: 180, A: 255}
	carouselUnselectedColor = sdl.Color{R: 100, G: 100, B: 100, A: 255}
	carouselSeparatorColor  = sdl.Color{R: 80, G: 80, B: 80, A: 255}
)

type SelectionScreen struct {
	Message   *ui.Text
	StatusBar *ui.StatusBar
	Footer    *ui.Footer

	message   string
	options   []SelectionOption
	carousel  *selectionCarousel
	box       *selectionMessageBox
	confirm   constants.VirtualButton
	back      constants.VirtualButton
	disabled  bool
	gate      pressGate
	now       func() time.Time
	confirmed bool
}

func NewSelectionScreen(message string, options []SelectionOption, footerHelpItems []FooterHelpItem, settings SelectionMessageSettings) *SelectionScreen {
	text := ui.NewText(message, internal.Fonts.LargeFont, internal.GetTheme().TextColor)
	s := &SelectionScreen{
		Message:   text,
		StatusBar: &ui.StatusBar{Options: settings.StatusBar},
		Footer: &ui.Footer{
			Items:        footerHelpItems,
			CenterSingle: len(footerHelpItems) == 1,
		},
		message:  message,
		options:  options,
		carousel: newSelectionCarousel(options, settings.InitialSelection),
		confirm:  constants.VirtualButtonA,
		back:     constants.VirtualButtonB,
		disabled: settings.DisableBackButton,
		now:      time.Now,
	}
	if settings.ConfirmButton != constants.VirtualButtonUnassigned {
		s.confirm = settings.ConfirmButton
	}
	if settings.BackButton != constants.VirtualButtonUnassigned {
		s.back = settings.BackButton
	}
	if window := internal.GetWindow(); window != nil {
		text.MaxWidth = min(float32(math.Floor(float64(0.75*float32(window.GetWidth())))), ui.T().TextMaxWidth)
	}
	s.box = &selectionMessageBox{screen: s}
	s.syncMessage()
	return s
}

func (s *SelectionScreen) syncMessage() {
	s.Message.Text = s.messageFor(s.carousel.selected)
}

func (s *SelectionScreen) messageFor(i int) string {
	if i >= 0 && i < len(s.options) && s.options[i].Description != "" {
		return s.options[i].Description
	}
	return s.message
}

func (s *SelectionScreen) Root() ui.Component {
	t := ui.T()
	m := t.ScreenMargin
	group := ui.Column(t.SpaceXL, s.box, s.carousel)
	content := ui.Column(t.FooterGap,
		ui.Row(0, ui.Grow(spacer{}), s.StatusBar),
		ui.Grow(centered(ui.Unbounded, group)),
		s.Footer,
	)
	return ui.Inset(ui.Insets{Top: m, Right: m, Bottom: m, Left: m}, content)
}

func (s *SelectionScreen) Tick(dt time.Duration) Outcome {
	return Outcome{}
}

func (s *SelectionScreen) HandleInput(ev ui.Event) Outcome {
	if !s.gate.accept(ev, s.now) {
		return Outcome{}
	}
	switch ev.Button {
	case constants.VirtualButtonLeft:
		s.carousel.move(-1)
		s.syncMessage()
	case constants.VirtualButtonRight:
		s.carousel.move(1)
		s.syncMessage()
	case s.confirm, constants.VirtualButtonStart:
		if len(s.options) == 0 {
			return Outcome{}
		}
		s.confirmed = true
		return Outcome{Done: true}
	case s.back:
		if !s.disabled {
			return Outcome{Done: true}
		}
	}
	return Outcome{}
}

func (s *SelectionScreen) Result() (*SelectionMessageResult, error) {
	if !s.confirmed || len(s.options) == 0 {
		return nil, ErrCancelled
	}
	i := s.carousel.selected
	return &SelectionMessageResult{SelectedIndex: i, SelectedValue: s.options[i].Value}, nil
}

func (s *SelectionScreen) finish(err error) (*SelectionMessageResult, error) {
	if errors.Is(err, ErrQuit) {
		return nil, ErrCancelled
	}
	if err != nil {
		return nil, err
	}
	return s.Result()
}

type selectionMessageBox struct {
	screen *SelectionScreen
	probes []*ui.Text
}

func (b *selectionMessageBox) Measure(c ui.Constraints) ui.Size {
	s := b.screen
	if b.probes == nil {
		b.probes = []*ui.Text{{Text: s.message, Font: s.Message.Font, MaxWidth: s.Message.MaxWidth}}
		for _, o := range s.options {
			if o.Description != "" {
				b.probes = append(b.probes, &ui.Text{Text: o.Description, Font: s.Message.Font, MaxWidth: s.Message.MaxWidth})
			}
		}
	}
	var size ui.Size
	for _, p := range b.probes {
		sz := p.Measure(c)
		size.W = max(size.W, sz.W)
		size.H = max(size.H, sz.H)
	}
	return size
}

func (b *selectionMessageBox) Layout(r sdl.FRect) {
	r = roundRect(r)
	sz := b.screen.Message.Measure(ui.Constraints{MaxW: r.W, MaxH: r.H})
	h := min(sz.H, r.H)
	y := r.Y + round32((r.H-h)/2)
	b.screen.Message.Layout(sdl.FRect{X: r.X, Y: y, W: r.W, H: h})
}

func (b *selectionMessageBox) Update(dt time.Duration) {}

func (b *selectionMessageBox) Draw(d *ui.Drawer) { b.screen.Message.Draw(d) }

type selectionCarousel struct {
	options  []SelectionOption
	selected int
	start    int
	rect     sdl.FRect
	font     *ttf.Font
}

func newSelectionCarousel(options []SelectionOption, initial int) *selectionCarousel {
	c := &selectionCarousel{options: options, font: internal.Fonts.MediumFont}
	if initial >= 0 && initial < len(options) {
		c.selected = initial
	}
	if len(options) >= maxVisibleOptions {
		c.start = (c.selected - maxVisibleOptions/2 + len(options)) % len(options)
	}
	return c
}

func (c *selectionCarousel) move(delta int) {
	n := len(c.options)
	if n == 0 {
		return
	}
	c.selected = (c.selected + delta + n) % n
	if n >= maxVisibleOptions {
		c.start = (c.start + delta + n) % n
	}
}

func (c *selectionCarousel) textWidth(text string) float32 {
	if c.font == nil {
		return 0
	}
	w, _, err := c.font.SizeUTF8(text)
	if err != nil {
		return 0
	}
	return float32(w)
}

type carouselMetrics struct {
	left, right, sep, slot float32
	count                  int
}

func (c *selectionCarousel) metrics(maxW float32) carouselMetrics {
	m := carouselMetrics{
		left:  c.textWidth("<  "),
		right: c.textWidth("  >"),
		sep:   c.textWidth("  |  "),
		count: min(len(c.options), maxVisibleOptions),
	}
	for _, o := range c.options {
		m.slot = max(m.slot, c.textWidth(o.DisplayName))
	}
	if m.count > 0 && m.total() > maxW {
		fixed := m.left + m.right + float32(m.count-1)*m.sep
		m.slot = max(float32(math.Floor(float64((maxW-fixed)/float32(m.count)))), 0)
	}
	return m
}

func (m carouselMetrics) total() float32 {
	if m.count == 0 {
		return 0
	}
	return m.left + float32(m.count)*m.slot + float32(m.count-1)*m.sep + m.right
}

func (c *selectionCarousel) Measure(ct ui.Constraints) ui.Size {
	if c.font == nil || len(c.options) == 0 {
		return ui.Size{}
	}
	return ui.Size{W: round32(c.metrics(ct.MaxW).total()), H: float32(c.font.Height())}
}

func (c *selectionCarousel) Layout(r sdl.FRect) { c.rect = roundRect(r) }

func (c *selectionCarousel) Update(dt time.Duration) {}

func (c *selectionCarousel) Draw(d *ui.Drawer) {
	if c.font == nil || len(c.options) == 0 {
		return
	}
	renderer := internal.RendererOf(d)
	m := c.metrics(c.rect.W)
	x := c.rect.X + round32((c.rect.W-m.total())/2)
	y := c.rect.Y
	draw := func(text string, px float32, color sdl.Color) {
		tex, w, h := internal.RenderTextCached(renderer, c.font, text, color)
		if tex == nil {
			return
		}
		d.Copy(tex, nil, sdl.FRect{X: round32(px), Y: y, W: float32(w), H: float32(h)})
	}
	draw("<  ", x, carouselArrowColor)
	x += m.left
	for j := 0; j < m.count; j++ {
		idx := (c.start + j) % len(c.options)
		color := carouselUnselectedColor
		if idx == c.selected {
			color = internal.GetTheme().TextColor
		}
		name := internal.Ellipsize(c.options[idx].DisplayName, int32(m.slot), func(t string) int32 { return int32(c.textWidth(t)) })
		draw(name, x+(m.slot-c.textWidth(name))/2, color)
		x += m.slot
		if j < m.count-1 {
			draw("  |  ", x, carouselSeparatorColor)
			x += m.sep
		}
	}
	draw("  >", x, carouselArrowColor)
}
