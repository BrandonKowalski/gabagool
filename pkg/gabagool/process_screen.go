package gabagool

import (
	"errors"
	"math"
	"os"
	"strings"
	"time"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

const (
	processLinger      = 350 * time.Millisecond
	processBarMaxWidth = 900
)

type processResult[T any] struct {
	value T
	err   error
}

type ProcessScreen[T any] struct {
	Message  *ui.Text
	Progress *ui.ProgressBar
	Footer   *ui.Footer

	fn         func() (T, error)
	results    chan processResult[T]
	presented  bool
	started    bool
	finished   bool
	finishedAt time.Time
	value      T
	err        error
	image      *imageView
	bar        *centeredBox
	background *windowBackground
	cancel     constants.VirtualButton
	gate       pressGate
	now        func() time.Time
	windowW    float32
}

func NewProcessScreen[T any](message string, options ProcessMessageOptions, fn func() (T, error)) *ProcessScreen[T] {
	s := &ProcessScreen[T]{
		Message: ui.NewText(message, internal.Fonts.SmallFont, internal.GetTheme().TextColor),
		fn:      fn,
		results: make(chan processResult[T], 1),
		cancel:  options.CancelButton,
		now:     time.Now,
	}
	if len(options.FooterHelpItems) > 0 {
		s.Footer = &ui.Footer{
			Items:        options.FooterHelpItems,
			Transparent:  true,
			CenterSingle: len(options.FooterHelpItems) == 1,
		}
	}
	if options.ShowThemeBackground {
		s.background = &windowBackground{}
	}
	barW := float32(processBarMaxWidth)
	window := internal.GetWindow()
	if window != nil {
		s.windowW = float32(window.GetWidth())
		s.Message.MaxWidth = float32(math.Floor(float64(0.75 * s.windowW)))
		barW = min(s.Message.MaxWidth, processBarMaxWidth)
	}
	if options.ShowProgressBar {
		progress := options.Progress
		s.Progress = &ui.ProgressBar{
			Value: func() float64 {
				if progress == nil {
					return 0
				}
				return progress.Load()
			},
			Font:        internal.Fonts.SmallFont,
			ShowPercent: true,
		}
		s.bar = &centeredBox{maxW: barW, child: s.Progress}
	}
	if window != nil {
		s.image = loadProcessImage(window, options)
	}
	return s
}

func loadProcessImage(window *internal.Window, options ProcessMessageOptions) *imageView {
	load := loadImageTexture
	data := options.ImageBytes
	if len(data) == 0 && options.Image != "" {
		read, err := os.ReadFile(options.Image)
		if err != nil {
			return nil
		}
		data = read
		if !strings.HasSuffix(strings.ToLower(options.Image), ".svg") {
			load = loadRasterTexture
		}
	}
	if len(data) == 0 {
		return nil
	}
	tex, err := load(window.Renderer, data, options.ImageWidth, options.ImageHeight)
	if err != nil || tex == nil {
		return nil
	}
	v := &imageView{tex: tex, w: options.ImageWidth, h: options.ImageHeight}
	if v.w <= 0 || v.h <= 0 {
		if _, _, v.w, v.h, err = tex.Query(); err != nil {
			tex.Destroy()
			return nil
		}
	}
	return v
}

func (s *ProcessScreen[T]) Root() ui.Component {
	t := ui.T()
	group := &processGroup{gap: t.SpaceXL, image: s.image}
	if strings.TrimSpace(s.Message.Text) != "" {
		group.parts = append(group.parts, s.Message)
	}
	if s.bar != nil {
		group.parts = append(group.parts, s.bar)
	}
	maxW := ui.Unbounded
	if s.windowW > 0 {
		maxW = s.windowW
	}
	parts := []ui.Component{ui.Grow(centered(maxW, group))}
	if s.Footer != nil {
		parts = append(parts, s.Footer)
	}
	m := t.ScreenMargin
	var root ui.Component = ui.Inset(ui.Insets{Top: m, Right: m, Bottom: m, Left: m}, ui.Column(t.FooterGap, parts...))
	if s.background != nil {
		root = ui.Layers(s.background, root)
	}
	return root
}

func (s *ProcessScreen[T]) Tick(dt time.Duration) Outcome {
	if !s.presented {
		s.presented = true
		return Outcome{}
	}
	if !s.started {
		s.started = true
		go func(fn func() (T, error), results chan<- processResult[T]) {
			value, err := fn()
			results <- processResult[T]{value: value, err: err}
		}(s.fn, s.results)
	}
	if s.poll() {
		s.finishedAt = s.now()
	}
	if s.finished && s.now().Sub(s.finishedAt) > processLinger {
		return Outcome{Done: true}
	}
	return Outcome{}
}

func (s *ProcessScreen[T]) poll() bool {
	if s.finished {
		return false
	}
	select {
	case r := <-s.results:
		s.value, s.err, s.finished = r.value, r.err, true
		return true
	default:
		return false
	}
}

func (s *ProcessScreen[T]) HandleInput(ev ui.Event) Outcome {
	if s.cancel == constants.VirtualButtonUnassigned || !s.gate.accept(ev, s.now) {
		return Outcome{}
	}
	if ev.Button == s.cancel {
		return Outcome{Err: ErrCancelled}
	}
	return Outcome{}
}

func (s *ProcessScreen[T]) Result() (T, error) {
	s.poll()
	return s.value, s.err
}

func (s *ProcessScreen[T]) finish(err error) (T, error) {
	value, fnErr := s.Result()
	if err == nil || errors.Is(err, ErrQuit) {
		return value, fnErr
	}
	return value, err
}

func (s *ProcessScreen[T]) Close() {
	if s.image != nil {
		s.image.Close()
	}
}

type processGroup struct {
	gap   float32
	image *imageView
	parts []ui.Component
}

func (g *processGroup) measure(c ui.Constraints) (ui.Size, []float32) {
	heights := make([]float32, 0, len(g.parts)+1)
	var size ui.Size
	for _, p := range g.parts {
		sz := p.Measure(c)
		heights = append(heights, sz.H)
		size.W = max(size.W, sz.W)
		size.H += sz.H
	}
	if g.image == nil {
		size.H += g.gap * float32(max(len(heights)-1, 0))
		return size, heights
	}
	size.H += g.gap * float32(len(heights))
	ic := c
	if c.MaxH != ui.Unbounded {
		ic.MaxH = max(c.MaxH-size.H, 1)
	}
	img := g.image.Measure(ic)
	size.W = max(size.W, img.W)
	size.H += img.H
	return size, append([]float32{img.H}, heights...)
}

func (g *processGroup) children() []ui.Component {
	if g.image == nil {
		return g.parts
	}
	return append([]ui.Component{g.image}, g.parts...)
}

func (g *processGroup) Measure(c ui.Constraints) ui.Size {
	size, _ := g.measure(c)
	return size
}

func (g *processGroup) Layout(r sdl.FRect) {
	r = roundRect(r)
	_, heights := g.measure(ui.Constraints{MaxW: r.W, MaxH: r.H})
	y := r.Y
	for i, ch := range g.children() {
		ch.Layout(sdl.FRect{X: r.X, Y: y, W: r.W, H: heights[i]})
		y += heights[i] + g.gap
	}
}

func (g *processGroup) Update(dt time.Duration) {
	for _, ch := range g.children() {
		ch.Update(dt)
	}
}

func (g *processGroup) Draw(d *ui.Drawer) {
	for _, ch := range g.children() {
		ch.Draw(d)
	}
}
