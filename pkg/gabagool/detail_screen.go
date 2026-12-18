package gabagool

import (
	"errors"
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

type DetailScreenModel struct {
	Title     *ui.Label
	StatusBar *ui.StatusBar
	Footer    *ui.Footer

	options DetailScreenOptions
	slots   []*detailSlot
	content *detailSlot
	scroll  *ui.Scroll
	body    *detailBody
	footer  *detailSlot
	root    ui.Component
	images  bool
	gate    pressGate
	now     func() time.Time
	action  DetailAction
}

func NewDetailScreen(title string, options DetailScreenOptions, footerHelpItems []FooterHelpItem) *DetailScreenModel {
	t := ui.T()
	s := &DetailScreenModel{
		Title:     ui.NewLabel(title, internal.Fonts.LargeFont, options.TitleColor),
		StatusBar: &ui.StatusBar{Options: options.StatusBar},
		Footer: &ui.Footer{
			Items:        footerHelpItems,
			CenterSingle: len(footerHelpItems) == 1,
			Background:   options.BackgroundColor,
		},
		options: options,
		now:     time.Now,
	}
	s.Title.Align = constants.TextAlignCenter
	children := make([]ui.Component, 0, len(options.Sections))
	for i, sec := range options.Sections {
		slot := &detailSlot{section: sec}
		if i > 0 {
			slot.gap = t.SpaceL
		}
		if !detailHasImages(sec) {
			slot.c = buildSection(sec, options, 0, 0)
		}
		s.slots = append(s.slots, slot)
		children = append(children, slot)
	}
	s.content = &detailSlot{c: ui.Column(0, children...)}
	s.scroll = &ui.Scroll{Content: s.content, ShowScrollbar: options.ShowScrollbar, Step: t.RowHeight + t.SpaceL}
	s.body = &detailBody{screen: s}
	s.footer = &detailSlot{c: s.Footer}
	m := t.ScreenMargin
	s.root = ui.Layers(
		&screenBackground{show: options.ShowThemeBackground, color: options.BackgroundColor},
		ui.Inset(ui.Insets{Top: m, Right: m, Bottom: m, Left: m}, ui.Column(t.TitleSpacing,
			ui.Row(t.SpaceM, ui.Grow(s.Title), s.StatusBar),
			ui.Grow(s.body),
			s.footer,
		)),
	)
	return s
}

func detailHasImages(sec Section) bool {
	return sec.Type == SectionTypeImage || sec.Type == SectionTypeSlideshow
}

func (s *DetailScreenModel) buildImages(view sdl.FRect) {
	if s.images {
		return
	}
	s.images = true
	maxW, maxH := float32(s.options.MaxImageWidth), float32(s.options.MaxImageHeight)
	if s.options.MaxImageWidth == 0 {
		maxW = float32(int32(view.W / 2))
	}
	if s.options.MaxImageHeight == 0 {
		maxH = float32(int32(view.H / 2))
	}
	for _, slot := range s.slots {
		if slot.c == nil {
			slot.c = buildSection(slot.section, s.options, maxW, maxH)
		}
	}
}

func (s *DetailScreenModel) built() []ui.Component {
	out := make([]ui.Component, 0, len(s.slots))
	for _, slot := range s.slots {
		if slot.c != nil {
			out = append(out, slot.c)
		}
	}
	return out
}

func (s *DetailScreenModel) sectionTops() []float32 {
	tops := make([]float32, len(s.slots))
	for i, slot := range s.slots {
		tops[i] = slot.rect.Y - s.content.rect.Y
	}
	return tops
}

func (s *DetailScreenModel) visible(b sdl.FRect) bool {
	v := s.body.rect
	return b.W > 0 && b.H > 0 && b.Y < v.Y+v.H && b.Y+b.H > v.Y
}

func (s *DetailScreenModel) expandedDropdown() *dropdownSection {
	for _, c := range s.built() {
		if d, ok := c.(*dropdownSection); ok && d.expanded {
			return d
		}
	}
	return nil
}

func (s *DetailScreenModel) openDropdown() bool {
	var target *dropdownSection
	for _, c := range s.built() {
		if d, ok := c.(*dropdownSection); ok && s.visible(d.Bounds()) {
			target = d
		}
	}
	if target == nil {
		return false
	}
	target.open()
	s.reveal(target)
	return true
}

func (s *DetailScreenModel) reveal(d *dropdownSection) {
	if !d.expanded {
		return
	}
	rowH := ui.T().RowHeight
	top := d.Bounds().Y - s.content.rect.Y + float32(d.highlighted)*rowH
	viewH := s.body.rect.H
	if top+rowH > s.scroll.Target()+viewH {
		s.scroll.ScrollTo(top + rowH - viewH)
	}
	if top < s.scroll.Target() {
		s.scroll.ScrollTo(top)
	}
}

func (s *DetailScreenModel) slideshow() *slideshowSection {
	var target *slideshowSection
	for _, c := range s.built() {
		if sh, ok := c.(*slideshowSection); ok && s.visible(sh.Bounds()) {
			target = sh
		}
	}
	return target
}

func (s *DetailScreenModel) horizontal(back bool) {
	if sh := s.slideshow(); sh != nil {
		delta := 1
		if back {
			delta = -1
		}
		sh.step(delta)
		return
	}
	s.jump(back)
}

func (s *DetailScreenModel) jump(back bool) {
	tops := s.sectionTops()
	if len(tops) == 0 {
		return
	}
	cur, threshold, limit := s.scroll.Target(), ui.T().SpaceXS, s.scroll.MaxOffset()
	if back {
		var target float32
		for _, top := range tops {
			if top < cur-threshold {
				target = max(top, 0)
			}
		}
		s.scroll.ScrollTo(target)
		return
	}
	target := limit
	for _, top := range tops {
		if top > cur+threshold {
			target = min(top, limit)
			break
		}
	}
	s.scroll.ScrollTo(target)
}

func (s *DetailScreenModel) Root() ui.Component {
	return s.root
}

func (s *DetailScreenModel) Tick(dt time.Duration) Outcome {
	return Outcome{}
}

func (s *DetailScreenModel) end(action DetailAction) Outcome {
	s.action = action
	return Outcome{Done: true}
}

func (s *DetailScreenModel) HandleInput(ev ui.Event) Outcome {
	if !ev.Pressed {
		return Outcome{}
	}
	if !ev.Repeat && !s.gate.accept(ev, s.now) {
		return Outcome{}
	}
	if d := s.expandedDropdown(); d != nil && d.HandleInput(ev) {
		if !ev.Repeat {
			s.reveal(d)
		}
		return Outcome{}
	}
	switch ev.Button {
	case constants.VirtualButtonUp, constants.VirtualButtonDown:
		s.scroll.HandleInput(ev)
		return Outcome{}
	}
	if ev.Repeat {
		return Outcome{}
	}
	switch ev.Button {
	case constants.VirtualButtonLeft, constants.VirtualButtonRight:
		s.horizontal(ev.Button == constants.VirtualButtonLeft)
	case constants.VirtualButtonB:
		return s.end(DetailActionCancelled)
	case constants.VirtualButtonA:
		if !s.openDropdown() && s.options.ConfirmButton == constants.VirtualButtonA {
			return s.end(DetailActionConfirmed)
		}
	case constants.VirtualButtonStart:
		return s.end(DetailActionConfirmed)
	case s.options.ConfirmButton:
		return s.end(DetailActionConfirmed)
	case s.options.ActionButton:
		if s.options.AllowAction {
			return s.end(DetailActionTriggered)
		}
	}
	return Outcome{}
}

func (s *DetailScreenModel) selections() []DropdownSelection {
	var out []DropdownSelection
	for _, c := range s.built() {
		if d, ok := c.(*dropdownSection); ok {
			if sel, ok := d.selection(); ok {
				out = append(out, sel)
			}
		}
	}
	return out
}

func (s *DetailScreenModel) Result() (*DetailScreenResult, error) {
	if s.action != DetailActionConfirmed && s.action != DetailActionTriggered {
		return nil, ErrCancelled
	}
	return &DetailScreenResult{Action: s.action, DropdownSelections: s.selections()}, nil
}

func (s *DetailScreenModel) finish(err error) (*DetailScreenResult, error) {
	if errors.Is(err, ErrQuit) {
		return nil, ErrCancelled
	}
	if err != nil {
		return nil, err
	}
	return s.Result()
}

func (s *DetailScreenModel) Close() {
	for _, c := range s.built() {
		switch v := c.(type) {
		case *imageSection:
			v.Close()
		case *slideshowSection:
			v.Close()
		case *loadingImageSection:
			v.Close()
		}
	}
}

type detailSlot struct {
	section Section
	gap     float32
	c       ui.Component
	rect    sdl.FRect
}

func (d *detailSlot) Measure(c ui.Constraints) ui.Size {
	if d.c == nil {
		return ui.Size{}
	}
	size := d.c.Measure(c)
	if size.H > 0 {
		size.H += d.gap
	}
	return size
}

func (d *detailSlot) Layout(r sdl.FRect) {
	d.rect = roundRect(r)
	if d.rect.H > 0 {
		d.rect.Y += d.gap
		d.rect.H = max(d.rect.H-d.gap, 0)
	}
	if d.c != nil {
		d.c.Layout(d.rect)
	}
}

func (d *detailSlot) Update(dt time.Duration) {
	if d.c != nil {
		d.c.Update(dt)
	}
}

func (d *detailSlot) Draw(dr *ui.Drawer) {
	if d.c != nil {
		d.c.Draw(dr)
	}
}

type detailBody struct {
	screen *DetailScreenModel
	rect   sdl.FRect
}

func (b *detailBody) Measure(c ui.Constraints) ui.Size { return b.screen.scroll.Measure(c) }

func (b *detailBody) Layout(r sdl.FRect) {
	b.rect = roundRect(r)
	b.screen.buildImages(b.rect)
	b.screen.scroll.Layout(b.rect)
}

func (b *detailBody) Update(dt time.Duration) { b.screen.scroll.Update(dt) }

func (b *detailBody) Draw(d *ui.Drawer) { b.screen.scroll.Draw(d) }

type screenBackground struct {
	show  bool
	color sdl.Color
	rect  sdl.FRect
}

func (b *screenBackground) Measure(c ui.Constraints) ui.Size { return ui.Size{} }

func (b *screenBackground) Layout(r sdl.FRect) { b.rect = roundRect(r) }

func (b *screenBackground) Update(dt time.Duration) {}

func (b *screenBackground) Draw(d *ui.Drawer) {
	if w := internal.GetWindow(); b.show && w != nil && w.Background != nil {
		d.Copy(w.Background, nil, b.rect)
		return
	}
	d.FillRect(b.rect, b.color)
}
