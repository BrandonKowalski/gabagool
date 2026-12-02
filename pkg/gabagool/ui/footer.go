package ui

import (
	"sync/atomic"
	"time"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
	"github.com/veandco/go-sdl2/ttf"
	uatomic "go.uber.org/atomic"
)

type FooterGroup int

const (
	FooterGroupAuto FooterGroup = iota
	FooterGroupLeft
	FooterGroupRight
)

type FooterHelpItem struct {
	HelpText        string
	HelpTextDynamic *uatomic.String
	ButtonName      string
	IsConfirmButton bool
	Show            *atomic.Bool
	Group           FooterGroup
}

func (f *FooterHelpItem) GetHelpText() string {
	if f.HelpTextDynamic != nil {
		return f.HelpTextDynamic.Load()
	}
	return f.HelpText
}

type Footer struct {
	Items        []FooterHelpItem
	Transparent  bool
	CenterSingle bool

	rect sdl.FRect
}

type footerItem struct {
	button  string
	help    string
	buttonW float32
	helpW   float32
}

type footerGeometry struct {
	margin   float32
	padLeft  float32
	padRight float32
	gap      float32
	between  float32
	minInner float32
	innerH   float32
}

func (f *Footer) visibleItems() []FooterHelpItem {
	visible := make([]FooterHelpItem, 0, len(f.Items))
	for _, item := range f.Items {
		if item.Show != nil && !item.Show.Load() {
			continue
		}
		visible = append(visible, item)
	}
	return visible
}

func (f *Footer) split(items []FooterHelpItem) (left, right []FooterHelpItem) {
	explicit := false
	for _, item := range items {
		if item.Group != FooterGroupAuto {
			explicit = true
			break
		}
	}
	if explicit {
		for _, item := range items {
			if item.Group == FooterGroupRight {
				right = append(right, item)
			} else {
				left = append(left, item)
			}
		}
		return left, right
	}
	switch len(items) {
	case 0:
	case 1:
		left = items[0:1]
	case 2:
		left, right = items[0:1], items[1:2]
	case 3:
		left, right = items[0:2], items[2:3]
	default:
		left = items[0:2]
		right = items[2:min(4, len(items))]
	}
	return left, right
}

func (f *Footer) geometry(height float32) footerGeometry {
	t := T()
	margin := t.SpaceS
	return footerGeometry{
		margin:   margin,
		padLeft:  t.SpaceM,
		padRight: t.SpaceM + t.SpaceXS,
		gap:      t.SpaceM,
		between:  t.SpaceXL,
		minInner: t.SpaceL,
		innerH:   height - 2*margin,
	}
}

func (g footerGeometry) innerWidth(buttonW float32) float32 {
	if buttonW <= g.innerH-g.minInner {
		return g.innerH
	}
	return buttonW + g.minInner
}

func (g footerGeometry) groupWidth(items []footerItem) float32 {
	if len(items) == 0 {
		return 0
	}
	w := g.padLeft + g.padRight
	for i, it := range items {
		w += g.innerWidth(it.buttonW) + g.gap + it.helpW
		if i > 0 {
			w += g.between
		}
	}
	return w
}

func (f *Footer) measureItems(items []FooterHelpItem, font *ttf.Font, buttonMeasure, helpMeasure textMeasure) []footerItem {
	out := make([]footerItem, 0, len(items))
	for _, item := range items {
		help := item.GetHelpText()
		if item.ButtonName == "" || help == "" {
			continue
		}
		bw, _ := buttonMeasure(font, item.ButtonName)
		hw, _ := helpMeasure(font, help)
		out = append(out, footerItem{button: item.ButtonName, help: help, buttonW: bw, helpW: hw})
	}
	return out
}

func (f *Footer) Measure(c Constraints) Size {
	items := f.visibleItems()
	h := T().FooterHeight
	if len(items) == 0 {
		return Size{H: 0}
	}
	font := internal.Fonts.SmallFont
	g := f.geometry(h)
	left, right := f.split(items)
	l := g.groupWidth(f.measureItems(left, font, sizeMeasure, sizeMeasure))
	r := g.groupWidth(f.measureItems(right, font, sizeMeasure, sizeMeasure))
	w := l + r
	if c.MaxW != Unbounded {
		w = min(w, c.MaxW)
	}
	return Size{W: w, H: h}
}

func (f *Footer) Layout(r sdl.FRect) { f.rect = r }

func (f *Footer) Rect() sdl.FRect { return f.rect }

func (f *Footer) Update(dt time.Duration) {}

func (f *Footer) Draw(d *Drawer) {
	items := f.visibleItems()
	if len(items) == 0 {
		return
	}
	r := f.rect
	if !f.Transparent {
		d.FillRect(sdl.FRect{X: 0, Y: r.Y - T().SpaceS, W: 2*r.X + r.W, H: r.H + T().FooterHeight}, sdl.Color{A: 255})
	}
	font := internal.Fonts.SmallFont
	theme := internal.GetTheme()
	renderer := internal.RendererOf(d)
	buttonMeasure := cachedMeasure(renderer, theme.ButtonLabelColor)
	helpMeasure := cachedMeasure(renderer, theme.HintColor)
	g := f.geometry(r.H)
	left, right := f.split(items)
	leftItems := f.measureItems(left, font, buttonMeasure, helpMeasure)
	rightItems := f.measureItems(right, font, buttonMeasure, helpMeasure)
	if len(leftItems) > 0 {
		x := r.X
		if len(items) == 1 && f.CenterSingle {
			x = r.X + (r.W-g.groupWidth(leftItems))/2
		}
		f.drawGroup(d, font, leftItems, g, x, r.Y, r.H)
	}
	if len(rightItems) > 0 {
		f.drawGroup(d, font, rightItems, g, r.X+r.W-g.groupWidth(rightItems), r.Y, r.H)
	}
}

func (f *Footer) drawGroup(d *Drawer, font *ttf.Font, items []footerItem, g footerGeometry, x, y, h float32) {
	theme := internal.GetTheme()
	renderer := internal.RendererOf(d)
	atlas := internal.Shapes()
	if atlas != nil {
		atlas.DrawRoundedRect(d, sdl.FRect{X: x, Y: y, W: g.groupWidth(items), H: h}, T().PillRadius, theme.AccentColor)
	}
	cx := x + g.padLeft
	for i, it := range items {
		if i > 0 {
			cx += g.between
		}
		innerW := g.innerWidth(it.buttonW)
		if atlas != nil {
			atlas.DrawRoundedRect(d, sdl.FRect{X: cx, Y: y + g.margin, W: innerW, H: g.innerH}, g.innerH/2, theme.HighlightColor)
		}
		if tex, w, th := internal.RenderTextCached(renderer, font, it.button, theme.ButtonLabelColor); tex != nil {
			d.Copy(tex, nil, sdl.FRect{X: cx + (innerW-float32(w))/2, Y: y + g.margin + (g.innerH-float32(th))/2, W: float32(w), H: float32(th)})
		}
		cx += innerW + g.gap
		if tex, w, th := internal.RenderTextCached(renderer, font, it.help, theme.HintColor); tex != nil {
			d.Copy(tex, nil, sdl.FRect{X: cx, Y: y + (h-float32(th))/2, W: float32(w), H: float32(th)})
		}
		cx += it.helpW
	}
}
