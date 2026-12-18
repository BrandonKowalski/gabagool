package gabagool

import (
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

type ListScreen struct {
	Options   ListOptions
	Title     *ui.Label
	StatusBar *ui.StatusBar
	List      *ui.List
	Side      ui.Component
	Footer    *ui.Footer

	help        *helpOverlay
	showingHelp bool
	swallowed   map[constants.VirtualButton]bool
	image       *ui.Image
	background  *listBackground
	footerSlot  *footerSlot
	result      ListResult
	cancelled   bool
}

func NewListScreen(opts ListOptions) *ListScreen {
	if opts.MaxVisibleItems <= 0 {
		opts.MaxVisibleItems = 9
	}
	state := ui.NewListState(opts.Items, opts.SelectedIndex, opts.VisibleStartIndex, opts.InitialMultiSelectMode)
	state.PageSize = opts.MaxVisibleItems
	state.OnReorder = opts.OnReorder
	opts.SelectedIndex = state.Selected
	if opts.SelectedIndex > 0 {
		state.ScrollTo(opts.SelectedIndex)
	}

	titleFont := internal.Fonts.ExtraLargeFont
	if opts.UseSmallTitle {
		titleFont = internal.Fonts.LargeFont
	}
	title := ui.NewLabel(opts.Title, titleFont, internal.GetTheme().TextColor)
	title.Align = opts.TitleAlign
	title.Scroll = opts.ScrollSpeed > 0
	title.MarqueeSpeed = opts.ScrollSpeed * 60
	title.MarqueePause = time.Duration(opts.ScrollPauseTime) * time.Millisecond
	if opts.ScrollPauseTime <= 0 {
		title.MarqueePause = -1
	}

	list := ui.NewList(state, internal.Fonts.SmallFont)
	list.ItemSpacing = float32(opts.ItemSpacing)
	list.InputDelay = opts.InputDelay
	list.EmptyMessage = opts.EmptyMessage
	list.EmptyColor = opts.EmptyMessageColor
	list.MarqueeSpeed = title.MarqueeSpeed
	list.MarqueePause = title.MarqueePause
	list.Scroll = title.Scroll

	s := &ListScreen{
		Options:   opts,
		Title:     title,
		StatusBar: &ui.StatusBar{Options: opts.StatusBar},
		List:      list,
		Footer: &ui.Footer{
			Items:        opts.FooterHelpItems,
			Transparent:  true,
			CenterSingle: len(opts.FooterHelpItems) == 1,
		},
		result: ListResult{
			Items:    opts.Items,
			Selected: []int{},
			Action:   ListActionSelected,
		},
	}
	s.background = &listBackground{screen: s}
	s.footerSlot = &footerSlot{screen: s}
	s.swallowed = make(map[constants.VirtualButton]bool)
	if opts.ShowImages {
		s.image = &ui.Image{}
		s.Side = s.image
	}
	if opts.HelpButton != constants.VirtualButtonUnassigned {
		s.help = newHelpOverlay(opts.HelpTitle, opts.HelpText, opts.HelpExitText)
	}
	return s
}

func (s *ListScreen) state() *ui.ListState {
	return s.List.State
}

func (s *ListScreen) Root() ui.Component {
	s.Footer.Items = s.footerItems()
	t := ui.T()
	m := s.Options.Margins
	if m == (internal.Padding{}) {
		m = internal.UniformPadding(int32(t.ScreenMargin))
	}
	spacing := float32(s.Options.TitleSpacing)
	if spacing == 0 {
		spacing = t.TitleSpacing
	}
	content := ui.Column(t.FooterGap,
		ui.Grow(ui.Column(spacing,
			ui.Row(t.SpaceM, ui.Grow(rowAligned(s.Title)), s.StatusBar),
			ui.Grow(ui.Split(s.List, s.side(), 1.0/3)),
		)),
		s.footerSlot,
	)
	layers := []ui.Component{
		s.background,
		ui.Inset(ui.Insets{Top: float32(m.Top), Right: float32(m.Right), Bottom: float32(m.Bottom), Left: float32(m.Left)}, content),
	}
	if s.help != nil {
		layers = append(layers, s.help)
	}
	return ui.Layers(layers...)
}

func (s *ListScreen) side() ui.Component {
	if s.Side == nil {
		return nil
	}
	if s.image != nil && s.Side == ui.Component(s.image) {
		st := s.state()
		path := ""
		if st.Selected >= 0 && st.Selected < len(st.Items) {
			path = st.Items[st.Selected].ImageFilename
		}
		s.image.Path = path
		if path == "" {
			return nil
		}
	}
	return s.Side
}

func (s *ListScreen) footerItems() []FooterHelpItem {
	st := s.state()
	filtered := make([]FooterHelpItem, 0, len(s.Options.FooterHelpItems))
	for _, item := range s.Options.FooterHelpItems {
		if item.MultiSelectOnly && !st.MultiSelect {
			continue
		}
		if item.IsConfirmButton && st.MultiSelect && len(st.Chosen) == 0 {
			continue
		}
		filtered = append(filtered, item)
	}
	return filtered
}

func (s *ListScreen) syncFocused() {
	st := s.state()
	for i := range s.Options.Items {
		s.Options.Items[i].Focused = i == st.Selected && st.Selectable(i)
	}
}

func (s *ListScreen) anySelectable() bool {
	st := s.state()
	for i := range st.Items {
		if st.Selectable(i) {
			return true
		}
	}
	return false
}

func (s *ListScreen) Tick(dt time.Duration) Outcome {
	s.syncFocused()
	return Outcome{}
}

func (s *ListScreen) Result() (*ListResult, error) {
	s.syncFocused()
	r := s.result
	r.Items = s.Options.Items
	if s.cancelled {
		return &r, ErrCancelled
	}
	return &r, nil
}

func isDirection(b constants.VirtualButton) bool {
	return b == constants.VirtualButtonUp || b == constants.VirtualButtonDown ||
		b == constants.VirtualButtonLeft || b == constants.VirtualButtonRight
}

func (s *ListScreen) setShowingHelp(on bool) {
	if s.help == nil {
		return
	}
	s.showingHelp = on
	s.help.show(on)
}

func (s *ListScreen) HandleInput(ev ui.Event) Outcome {
	if !ev.Pressed {
		delete(s.swallowed, ev.Button)
		return Outcome{}
	}
	if s.showingHelp {
		switch ev.Button {
		case constants.VirtualButtonUp:
			s.help.scroll(-1)
		case constants.VirtualButtonDown:
			s.help.scroll(1)
		default:
			if !ev.Repeat {
				s.setShowingHelp(false)
			}
		}
		s.swallowed[ev.Button] = true
		return Outcome{}
	}
	if ev.Repeat && s.swallowed[ev.Button] {
		return Outcome{}
	}
	st := s.state()
	items := s.Options.Items

	if st.Reorder && !isDirection(ev.Button) {
		st.Reorder = false
		return Outcome{}
	}

	if !st.MultiSelect && ev.Button == constants.VirtualButtonL1 && s.Options.OnL1 != nil {
		s.jumpTo(s.Options.OnL1(st.Selected))
		return Outcome{}
	}
	if !st.MultiSelect && ev.Button == constants.VirtualButtonR1 && s.Options.OnR1 != nil {
		s.jumpTo(s.Options.OnR1(st.Selected))
		return Outcome{}
	}

	if len(items) > 0 && s.List.HandleInput(ev) {
		return Outcome{}
	}
	if ev.Repeat {
		return Outcome{}
	}
	return s.handleButton(ev.Button)
}

func (s *ListScreen) jumpTo(i int) {
	st := s.state()
	if !st.Selectable(i) {
		return
	}
	st.Selected = i
	st.ScrollTo(i)
	for j := range st.Items {
		st.Items[j].Selected = j == i
	}
	st.Chosen = map[int]bool{i: true}
	if s.Options.OnSelect != nil {
		s.Options.OnSelect(i, &s.Options.Items[i])
	}
}

func (s *ListScreen) finishWith(action ListAction) {
	st := s.state()
	s.result.Action = action
	if !s.anySelectable() {
		return
	}
	if !st.MultiSelect {
		if !st.Selectable(st.Selected) {
			return
		}
		s.result.Selected = []int{st.Selected}
		s.result.VisiblePosition = st.Selected - st.VisibleStart
		return
	}
	if indices := st.SelectedIndices(); len(indices) > 0 {
		s.result.Selected = indices
		s.result.VisiblePosition = indices[0] - st.VisibleStart
	}
}

func (s *ListScreen) handleButton(button constants.VirtualButton) Outcome {
	st := s.state()
	o := s.Options
	hasItems := s.anySelectable()
	assigned := func(b constants.VirtualButton) bool {
		return b != constants.VirtualButtonUnassigned && button == b
	}

	if !hasItems &&
		button != constants.VirtualButtonB &&
		button != constants.VirtualButtonMenu &&
		button != o.ActionButton &&
		button != o.SecondaryActionButton &&
		button != o.TertiaryActionButton {
		return Outcome{}
	}

	done := false

	if button == constants.VirtualButtonA && hasItems && (st.MultiSelect || st.Selectable(st.Selected)) {
		if st.MultiSelect {
			st.ToggleSelection(st.Selected)
		} else {
			done = true
			s.result.Action = ListActionSelected
			s.result.Selected = []int{st.Selected}
			s.result.VisiblePosition = st.Selected - st.VisibleStart
		}
	}

	if button == constants.VirtualButtonB && !o.DisableBackButton {
		done = true
		s.cancelled = true
	}

	if assigned(o.ActionButton) {
		done = true
		s.finishWith(ListActionTriggered)
	}
	if assigned(o.SecondaryActionButton) {
		done = true
		s.finishWith(ListActionSecondaryTriggered)
	}
	if assigned(o.TertiaryActionButton) {
		done = true
		s.finishWith(ListActionTertiaryTriggered)
	}

	if assigned(o.HelpButton) {
		s.setShowingHelp(!s.showingHelp)
	}

	if assigned(o.MultiSelectConfirmButton) && st.MultiSelect && hasItems {
		if indices := st.SelectedIndices(); len(indices) > 0 {
			done = true
			s.result.Action = ListActionSelected
			s.result.Selected = indices
			s.result.VisiblePosition = indices[0] - st.VisibleStart
		}
	}

	if assigned(o.MultiSelectButton) && hasItems {
		st.ToggleMultiSelect()
	}

	if assigned(o.ReorderButton) && hasItems && !o.Items[st.Selected].NotReorderable {
		st.Reorder = !st.Reorder
	}

	if assigned(o.SelectAllButton) && st.MultiSelect && hasItems {
		st.SelectAll()
	}
	if assigned(o.DeselectAllButton) && st.MultiSelect && hasItems {
		st.DeselectAll()
	}

	return Outcome{Done: done}
}

type listBackground struct {
	screen *ListScreen
	rect   sdl.FRect
}

func (b *listBackground) filename() string {
	s := b.screen
	st := s.state()
	if !s.Options.ShowImages || st.Selected < 0 || st.Selected >= len(st.Items) {
		return ""
	}
	return st.Items[st.Selected].BackgroundFilename
}

func (b *listBackground) Measure(c ui.Constraints) ui.Size { return ui.Size{} }

func (b *listBackground) Layout(r sdl.FRect) { b.rect = r }

func (b *listBackground) Update(dt time.Duration) {}

func (b *listBackground) Draw(d *ui.Drawer) {
	if f := b.filename(); f != "" {
		if tex := internal.LoadImageCached(internal.RendererOf(d), f); tex != nil {
			d.Copy(tex, nil, b.rect)
		}
		return
	}
	if w := internal.GetWindow(); w != nil && w.Background != nil {
		d.Copy(w.Background, nil, b.rect)
	}
}

type footerSlot struct {
	screen *ListScreen
	rect   sdl.FRect
}

func (f *footerSlot) Measure(c ui.Constraints) ui.Size { return f.screen.Footer.Measure(c) }

func (f *footerSlot) Layout(r sdl.FRect) {
	f.rect = r
	f.screen.Footer.Layout(r)
}

func (f *footerSlot) Update(dt time.Duration) { f.screen.Footer.Update(dt) }

func (f *footerSlot) Draw(d *ui.Drawer) { f.screen.Footer.Draw(d) }
