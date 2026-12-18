package gabagool

import (
	"math"
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

type graphListScreen struct {
	opts       GraphListOptions
	title      *ui.Label
	statusBar  *ui.StatusBar
	list       *ui.List
	gutter     *graphGutter
	footer     *ui.Footer
	background *windowBackground
	result     GraphListResult
	cancelled  bool
}

func newGraphListScreen(opts GraphListOptions) *graphListScreen {
	t := ui.T()
	items := make([]MenuItem, len(opts.Rows))
	for i, r := range opts.Rows {
		items[i] = MenuItem{Text: r.Text}
	}
	state := ui.NewListState(items, opts.SelectedIndex, opts.VisibleStartIndex, false)
	state.PageSize = 9
	if state.Selected > 0 {
		state.ScrollTo(state.Selected)
	}

	titleFont := internal.Fonts.ExtraLargeFont
	if opts.UseSmallTitle {
		titleFont = internal.Fonts.LargeFont
	}
	title := ui.NewLabel(opts.Title, titleFont, internal.GetTheme().TextColor)
	title.Scroll = true
	title.MarqueeSpeed = t.MarqueeSpeed
	title.MarqueePause = t.MarqueePause

	list := ui.NewList(state, internal.Fonts.SmallFont)
	list.EmptyMessage = opts.EmptyMessage
	list.MarqueeSpeed = t.MarqueeSpeed
	list.MarqueePause = t.MarqueePause

	s := &graphListScreen{
		opts:      opts,
		title:     title,
		statusBar: &ui.StatusBar{Options: opts.StatusBar},
		list:      list,
		footer: &ui.Footer{
			Items:        opts.FooterHelpItems,
			Transparent:  true,
			CenterSingle: len(opts.FooterHelpItems) == 1,
		},
		background: &windowBackground{},
	}
	s.gutter = &graphGutter{screen: s, cells: graphCells(opts.Rows, opts.Lanes)}
	return s
}

func (s *graphListScreen) Root() ui.Component {
	t := ui.T()
	m := t.ScreenMargin
	content := ui.Column(t.FooterGap,
		ui.Grow(ui.Column(t.TitleSpacing,
			ui.Row(t.SpaceM, ui.Grow(ui.Row(t.SpaceS, gutterWidth{s.gutter}, ui.Grow(rowAligned(s.title)))), s.statusBar),
			ui.Grow(ui.Row(t.SpaceS, s.gutter, ui.Grow(s.list))),
		)),
		s.footer,
	)
	return ui.Layers(
		s.background,
		ui.Inset(ui.Insets{Top: m, Right: m, Bottom: m, Left: m}, content),
	)
}

func (s *graphListScreen) Tick(dt time.Duration) Outcome {
	return Outcome{}
}

func (s *graphListScreen) HandleInput(ev ui.Event) Outcome {
	if !ev.Pressed {
		return Outcome{}
	}
	st := s.list.State
	last := len(s.opts.Rows) - 1
	if last >= 0 {
		before := st.Selected
		if s.list.HandleInput(ev) {
			if s.opts.MoreAvailable && st.Selected != before && st.Selected == last {
				s.finish(GraphListLoadMore)
				return Outcome{Done: true}
			}
			return Outcome{}
		}
	}
	if ev.Repeat {
		return Outcome{}
	}
	switch ev.Button {
	case constants.VirtualButtonA:
		if last >= 0 {
			s.finish(GraphListSelected)
			return Outcome{Done: true}
		}
	case constants.VirtualButtonB:
		s.cancelled = true
		return Outcome{Done: true}
	}
	return Outcome{}
}

func (s *graphListScreen) finish(action GraphListAction) {
	st := s.list.State
	s.result = GraphListResult{Action: action, Selected: st.Selected, VisibleStartIndex: st.VisibleStart}
}

func (s *graphListScreen) Result() (*GraphListResult, error) {
	r := s.result
	if s.cancelled {
		return &r, ErrCancelled
	}
	return &r, nil
}

type graphGutter struct {
	screen *graphListScreen
	cells  [][]graphCell
	rect   sdl.FRect
}

var graphBackdrop = sdl.Color{A: 255}

func graphLaneWidth() float32 {
	t := ui.T()
	return t.SpaceL + t.SpaceXS
}

var graphFallbackLaneColors = []sdl.Color{
	{R: 230, G: 160, B: 60, A: 255},
	{R: 200, G: 100, B: 200, A: 255},
	{R: 100, G: 200, B: 100, A: 255},
	{R: 80, G: 150, B: 230, A: 255},
}

func graphSameRGB(a, b sdl.Color) bool {
	return a.R == b.R && a.G == b.G && a.B == b.B
}

func graphLanePalette() []sdl.Color {
	theme := internal.GetTheme()
	candidates := append([]sdl.Color{theme.AccentColor, theme.HighlightColor, theme.TextColor, theme.HintColor}, graphFallbackLaneColors...)
	out := make([]sdl.Color, 0, len(candidates))
	for _, c := range candidates {
		if graphSameRGB(c, graphBackdrop) {
			continue
		}
		unique := true
		for _, have := range out {
			if graphSameRGB(c, have) {
				unique = false
				break
			}
		}
		if unique {
			c.A = 255
			out = append(out, c)
		}
	}
	return out
}

func drawGraphDot(d *ui.Drawer, cx, cy, outer, inner float32, c sdl.Color) {
	for y := float32(math.Floor(float64(cy - outer))); y < cy+outer; y++ {
		dy := y + 0.5 - cy
		if dy <= -outer || dy >= outer {
			continue
		}
		xo := float32(math.Sqrt(float64(outer*outer - dy*dy)))
		if dy <= -inner || dy >= inner {
			d.FillRect(sdl.FRect{X: cx - xo, Y: y, W: 2 * xo, H: 1}, c)
			continue
		}
		xi := float32(math.Sqrt(float64(inner*inner - dy*dy)))
		d.FillRect(sdl.FRect{X: cx - xo, Y: y, W: xo - xi, H: 1}, c)
		d.FillRect(sdl.FRect{X: cx + xi, Y: y, W: xo - xi, H: 1}, c)
	}
}

func (g *graphGutter) Measure(c ui.Constraints) ui.Size {
	if len(g.cells) == 0 {
		return ui.Size{}
	}
	return ui.Size{W: float32(max(g.screen.opts.Lanes, 0)) * graphLaneWidth()}
}

func (g *graphGutter) Layout(r sdl.FRect) { g.rect = r }

type gutterWidth struct{ g *graphGutter }

func (w gutterWidth) Measure(c ui.Constraints) ui.Size { return ui.Size{W: w.g.Measure(c).W} }

func (gutterWidth) Layout(r sdl.FRect) {}

func (gutterWidth) Update(dt time.Duration) {}

func (gutterWidth) Draw(d *ui.Drawer) {}

func (g *graphGutter) Update(dt time.Duration) {}

func (g *graphGutter) Draw(d *ui.Drawer) {
	if len(g.cells) == 0 || g.rect.W <= 0 || g.rect.H <= 0 {
		return
	}
	t := ui.T()
	list := g.screen.list
	rows := g.screen.opts.Rows
	pitch := list.RowPitch()
	laneW := graphLaneWidth()
	lineW := max(t.SpaceXS/2, 1)
	dotR := t.SpaceS
	clip := g.rect
	clip.H = min(clip.H, float32(max(list.State.PageSize, 1))*pitch)
	laneX := func(lane int) float32 { return g.rect.X + laneW*(float32(lane)+0.5) }
	palette := graphLanePalette()

	d.PushClip(clip)
	defer d.PopClip()
	for i, row := range g.cells {
		top := list.RowTop(i)
		if top+pitch < clip.Y {
			continue
		}
		if top >= clip.Y+clip.H {
			break
		}
		mid := top + t.RowHeight/2
		for lane, c := range row {
			x, color := laneX(lane), palette[lane%len(palette)]
			gap := float32(0)
			if c.Dot {
				gap = dotR
			}
			if c.Up {
				d.FillRect(sdl.FRect{X: x - lineW/2, Y: top, W: lineW, H: mid - gap - top}, color)
			}
			if c.Down {
				d.FillRect(sdl.FRect{X: x - lineW/2, Y: mid + gap, W: lineW, H: top + pitch - mid - gap}, color)
			}
			if dot := rows[i].Lane; c.Fork && dot >= 0 && dot < len(row) {
				x0, x1 := laneX(dot)+dotR, x+lineW/2
				if dot > lane {
					x0, x1 = x-lineW/2, laneX(dot)-dotR
				}
				d.FillRect(sdl.FRect{X: x0, Y: mid - lineW/2, W: x1 - x0, H: lineW}, color)
			}
		}
		for lane, c := range row {
			if !c.Dot {
				continue
			}
			inner := dotR - lineW
			if c.Current {
				inner = 0
			}
			drawGraphDot(d, laneX(lane), mid, dotR, inner, palette[lane%len(palette)])
		}
	}
}
