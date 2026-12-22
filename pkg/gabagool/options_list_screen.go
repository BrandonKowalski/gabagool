package gabagool

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/internal"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

type OptionsListScreen struct {
	Title     *ui.Label
	StatusBar *ui.StatusBar
	Rows      *ui.OptionList
	Footer    *ui.Footer
	Items     []ItemWithOptions

	settings     OptionListSettings
	confirm      constants.VirtualButton
	selected     int
	visibleStart int
	picker       int
	colorPicker  *ColorPicker
	background   *windowBackground
	gate         pressGate
	now          func() time.Time
	keyboard     func(initial, exitText string, layout KeyboardLayout, shortcuts []URLShortcut) (*KeyboardResult, error)
	list         func(ListOptions) (*ListResult, error)
	result       OptionsListResult
	cancelled    bool
	reveal       bool
}

func NewOptionsListScreen(title string, settings OptionListSettings, items []ItemWithOptions) *OptionsListScreen {
	titleFont := internal.Fonts.ExtraLargeFont
	if settings.UseSmallTitle {
		titleFont = internal.Fonts.LargeFont
	}
	s := &OptionsListScreen{
		Title:     ui.NewLabel(title, titleFont, internal.GetTheme().TextColor),
		StatusBar: &ui.StatusBar{Options: settings.StatusBar},
		Rows:      ui.NewOptionList(internal.Fonts.SmallFont),
		Footer: &ui.Footer{
			Items:        settings.FooterHelpItems,
			Transparent:  true,
			CenterSingle: len(settings.FooterHelpItems) == 1,
		},
		Items:       items,
		settings:    settings,
		confirm:     constants.VirtualButtonStart,
		picker:      -1,
		colorPicker: NewHexColorPicker(nil),
		background:  &windowBackground{},
		now:         time.Now,
		keyboard:    openKeyboard,
		list:        List,
		result:      OptionsListResult{Selected: -1, Action: ListActionSelected},
		reveal:      true,
	}
	if settings.ConfirmButton != constants.VirtualButtonUnassigned {
		s.confirm = settings.ConfirmButton
	}

	for i := range items {
		for j := range items[i].Options {
			if o := &items[i].Options[j]; o.Type == OptionTypeColorPicker && o.Value == nil {
				o.Value = sdl.Color{R: 255, G: 255, B: 255, A: 255}
			}
		}
	}

	s.selected = s.initialSelection()
	if settings.VisibleStartIndex >= 0 && settings.VisibleStartIndex < len(items) {
		s.visibleStart = settings.VisibleStartIndex
	}
	s.syncSelected()
	s.refreshFooter()

	if window := internal.GetWindow(); window != nil {
		s.Root().Layout(sdl.FRect{W: float32(window.GetWidth()), H: float32(window.GetHeight())})
	}
	return s
}

func (s *OptionsListScreen) selectable(i int) bool {
	return i >= 0 && i < len(s.Items) && !s.Items[i].Item.Header && s.Items[i].IsVisible()
}

func (s *OptionsListScreen) initialSelection() int {
	start := 0
	for i := range s.Items {
		if s.Items[i].Item.Selected {
			if s.Items[i].IsVisible() {
				start = i
			}
			break
		}
	}
	if i := s.settings.InitialSelectedIndex; i > 0 && i < len(s.Items) {
		start = i
	}
	for k := range s.Items {
		if i := (start + k) % len(s.Items); s.selectable(i) {
			return i
		}
	}
	return -1
}

func (s *OptionsListScreen) refreshFooter() {
	if s.settings.FooterFor == nil {
		return
	}
	s.Footer.Items = s.settings.FooterFor(s.Items, s.selected)
	s.Footer.CenterSingle = len(s.Footer.Items) == 1
}

func openKeyboard(initial, exitText string, layout KeyboardLayout, shortcuts []URLShortcut) (*KeyboardResult, error) {
	if layout == KeyboardLayoutURL && len(shortcuts) > 0 {
		return URLKeyboard(initial, exitText, URLKeyboardConfig{Shortcuts: shortcuts})
	}
	return Keyboard(initial, exitText, layout)
}

func (s *OptionsListScreen) syncSelected() {
	for i := range s.Items {
		s.Items[i].Item.Selected = i == s.selected
	}
}

func (s *OptionsListScreen) Root() ui.Component {
	s.syncRows()
	t := ui.T()
	m := t.ScreenMargin
	inset := ui.Insets{Top: m, Right: m, Bottom: m, Left: m}
	if s.picker >= 0 {
		content := ui.Column(t.TitleSpacing,
			ui.Row(t.SpaceM, ui.Grow(spacer{}), s.StatusBar),
			ui.Grow(s.colorPicker),
		)
		return ui.Layers(s.background, ui.Inset(inset, content))
	}
	content := ui.Column(t.TitleSpacing,
		ui.Row(t.SpaceM, ui.Grow(rowAligned(s.Title)), s.StatusBar),
		ui.Grow(&optionRowsSlot{screen: s}),
	)
	return ui.Layers(
		s.background,
		ui.Inset(inset, ui.Column(t.FooterGap, ui.Grow(content), s.Footer)),
	)
}

type optionRowsSlot struct {
	screen *OptionsListScreen
}

func (r *optionRowsSlot) Measure(c ui.Constraints) ui.Size { return r.screen.Rows.Measure(c) }

func (r *optionRowsSlot) Layout(rect sdl.FRect) {
	s := r.screen
	s.Rows.Layout(rect)
	if s.reveal {
		s.reveal = false
		s.revealSelected()
	}
}

func (r *optionRowsSlot) Update(dt time.Duration) { r.screen.Rows.Update(dt) }

func (r *optionRowsSlot) Draw(d *ui.Drawer) { r.screen.Rows.Draw(d) }

func (s *OptionsListScreen) revealSelected() {
	if !s.hasSelection() || !s.Items[s.selected].IsVisible() {
		return
	}
	first, row := 0, 0
	for i := range s.Items {
		if !s.Items[i].IsVisible() {
			continue
		}
		if i < s.visibleStart {
			first++
		}
		if i < s.selected {
			row++
		}
	}
	if row < first || row >= first+s.Rows.PageSize() {
		s.scrollTo(s.selected)
		s.syncRows()
	}
}

func (s *OptionsListScreen) syncRows() {
	rows := s.Rows.Rows[:0]
	s.Rows.Focused, s.Rows.First = -1, 0
	for i := range s.Items {
		item := &s.Items[i]
		if !item.IsVisible() {
			continue
		}
		if i < s.visibleStart {
			s.Rows.First++
		}
		if i == s.selected {
			s.Rows.Focused = len(rows)
		}
		rows = append(rows, optionRow(item))
	}
	s.Rows.Rows = rows
}

func hexColor(c sdl.Color) string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

func optionRow(item *ItemWithOptions) ui.OptionRow {
	row := ui.OptionRow{Label: item.Item.Text, Header: item.Item.Header}
	if item.SelectedOption < 0 || item.SelectedOption >= len(item.Options) {
		return row
	}
	o := item.Options[item.SelectedOption]
	row.Value = o.DisplayName
	switch o.Type {
	case OptionTypeKeyboard:
		if o.Masked {
			row.Value = strings.Repeat("*", utf8.RuneCountInString(o.DisplayName))
		}
	case OptionTypeColorPicker:
		if c, ok := o.Value.(sdl.Color); ok {
			row.Swatch = &c
			if row.Value == "" {
				row.Value = hexColor(c)
			}
		}
	}
	return row
}

func (s *OptionsListScreen) Tick(dt time.Duration) Outcome {
	return Outcome{}
}

func (s *OptionsListScreen) Result() (*OptionsListResult, error) {
	if s.cancelled {
		return nil, ErrCancelled
	}
	r := s.result
	r.Items = s.Items
	r.VisibleStartIndex = s.visibleStart
	return &r, nil
}

func (s *OptionsListScreen) finish(err error) (*OptionsListResult, error) {
	if errors.Is(err, ErrQuit) {
		return &OptionsListResult{
			Items:             s.Items,
			Selected:          -1,
			VisibleStartIndex: s.visibleStart,
			Action:            ListActionSelected,
		}, nil
	}
	if err != nil {
		return nil, err
	}
	return s.Result()
}

func (s *OptionsListScreen) HandleInput(ev ui.Event) Outcome {
	if !ev.Pressed {
		return Outcome{}
	}
	o := s.handlePress(ev)
	s.refreshFooter()
	return o
}

func (s *OptionsListScreen) handlePress(ev ui.Event) Outcome {
	if s.picker >= 0 {
		if !ev.Repeat {
			s.handlePicker(ev)
		}
		return Outcome{}
	}
	if ev.Repeat {
		s.handleDirection(ev.Button)
		return Outcome{}
	}
	if !s.gate.accept(ev, s.now) {
		return Outcome{}
	}
	switch ev.Button {
	case constants.VirtualButtonMenu:
	case constants.VirtualButtonB:
		if !s.settings.DisableBackButton {
			s.cancelled = true
			return Outcome{Done: true}
		}
	case constants.VirtualButtonA:
		return s.handleA()
	case constants.VirtualButtonUp, constants.VirtualButtonDown, constants.VirtualButtonLeft, constants.VirtualButtonRight:
		s.handleDirection(ev.Button)
	default:
		return s.handleConfigured(ev.Button)
	}
	return Outcome{}
}

func (s *OptionsListScreen) handleDirection(b constants.VirtualButton) {
	switch b {
	case constants.VirtualButtonUp:
		s.moveSelection(-1)
	case constants.VirtualButtonDown:
		s.moveSelection(1)
	case constants.VirtualButtonLeft:
		s.cycleOption(-1)
	case constants.VirtualButtonRight:
		s.cycleOption(1)
	}
}

func (s *OptionsListScreen) hasSelection() bool {
	return s.selected >= 0 && s.selected < len(s.Items)
}

func (s *OptionsListScreen) handleConfigured(b constants.VirtualButton) Outcome {
	if !s.hasSelection() {
		return Outcome{}
	}
	assigned := func(v constants.VirtualButton) bool {
		return v != constants.VirtualButtonUnassigned && b == v
	}
	done := false
	if assigned(s.confirm) {
		done = true
		s.result.Action = ListActionConfirmed
		s.result.Selected = s.selected
	}
	if assigned(s.settings.ActionButton) {
		done = true
		s.result.Action = ListActionTriggered
		s.result.Selected = s.selected
	}
	if assigned(s.settings.SecondaryActionButton) {
		done = true
		s.result.Action = ListActionSecondaryTriggered
		s.result.Selected = s.selected
	}
	if !done && assigned(s.settings.ListPickerButton) {
		s.showListPicker()
	}
	return Outcome{Done: done}
}

func (s *OptionsListScreen) handleA() Outcome {
	if !s.hasSelection() {
		return Outcome{}
	}
	item := &s.Items[s.selected]
	if item.SelectedOption < 0 || item.SelectedOption >= len(item.Options) {
		return Outcome{}
	}
	o := item.Options[item.SelectedOption]
	switch o.Type {
	case OptionTypeKeyboard:
		res, err := s.keyboard(o.KeyboardPrompt, s.settings.HelpExitText, o.KeyboardLayout, o.URLShortcuts)
		if err == nil && res != nil {
			s.applyText(item, item.SelectedOption, res.Text)
		}
	case OptionTypeColorPicker:
		if c, ok := o.Value.(sdl.Color); ok {
			s.colorPicker.selectColor(c)
		}
		s.picker = s.selected
	case OptionTypeClickable:
		s.result.Action = ListActionSelected
		s.result.Selected = s.selected
		return Outcome{Done: true}
	case OptionTypeStandard:
		if s.settings.ActionButton == constants.VirtualButtonA {
			s.result.Action = ListActionTriggered
			s.result.Selected = s.selected
			return Outcome{Done: true}
		}
		if s.settings.ListPickerButton == constants.VirtualButtonA {
			s.showListPicker()
		}
	}
	return Outcome{}
}

func (s *OptionsListScreen) applyText(item *ItemWithOptions, index int, text string) {
	o := item.Options[index]
	item.Options[index] = Option{
		DisplayName:    text,
		Value:          text,
		Type:           OptionTypeKeyboard,
		KeyboardPrompt: text,
		KeyboardLayout: o.KeyboardLayout,
		URLShortcuts:   o.URLShortcuts,
		Masked:         o.Masked,
		OnUpdate:       o.OnUpdate,
	}
	item.SelectedOption = index
	if o.OnUpdate != nil {
		o.OnUpdate(text)
	}
}

func (s *OptionsListScreen) showListPicker() {
	item := &s.Items[s.selected]
	if len(item.Options) <= 1 || item.SelectedOption < 0 || item.SelectedOption >= len(item.Options) {
		return
	}
	if t := item.Options[item.SelectedOption].Type; t != OptionTypeStandard && t != OptionTypeKeyboard {
		return
	}
	menuItems := make([]MenuItem, len(item.Options))
	for i, opt := range item.Options {
		menuItems[i] = MenuItem{Text: opt.DisplayName, Metadata: i}
	}
	opts := DefaultListOptions(item.Item.Text, menuItems)
	opts.SelectedIndex = item.SelectedOption
	opts.UseSmallTitle = true
	opts.FooterHelpItems = []FooterHelpItem{
		{ButtonName: "B", HelpText: "Back"},
		{ButtonName: "A", HelpText: "Select"},
	}
	res, err := s.list(opts)
	if err != nil || res == nil || len(res.Selected) == 0 {
		return
	}
	i := res.Selected[0]
	if i < 0 || i >= len(item.Options) {
		return
	}
	chosen := item.Options[i]
	if chosen.Type == OptionTypeKeyboard {
		kb, err := s.keyboard(chosen.KeyboardPrompt, s.settings.HelpExitText, chosen.KeyboardLayout, chosen.URLShortcuts)
		if err == nil && kb != nil && kb.Text != "" {
			s.applyText(item, i, kb.Text)
		}
		return
	}
	item.SelectedOption = i
	if chosen.OnUpdate != nil {
		chosen.OnUpdate(chosen.Value)
	}
}

func (s *OptionsListScreen) handlePicker(ev ui.Event) {
	item := &s.Items[s.picker]
	opt := &item.Options[item.SelectedOption]
	switch ev.Button {
	case constants.VirtualButtonB:
		s.picker = -1
	case constants.VirtualButtonA:
		c := s.colorPicker.getSelectedColor()
		opt.Value = c
		opt.DisplayName = hexColor(c)
		if opt.OnUpdate != nil {
			opt.OnUpdate(c)
		}
		s.picker = -1
	default:
		if s.colorPicker.HandleInput(ev) && opt.OnUpdate != nil {
			opt.OnUpdate(s.colorPicker.getSelectedColor())
		}
	}
}

func (s *OptionsListScreen) cycleOption(delta int) {
	if !s.hasSelection() {
		return
	}
	item := &s.Items[s.selected]
	n := len(item.Options)
	if n == 0 || item.SelectedOption < 0 || item.SelectedOption >= n {
		return
	}
	if item.Options[item.SelectedOption].Type == OptionTypeClickable {
		return
	}
	item.SelectedOption = (item.SelectedOption + delta + n) % n
	if o := item.Options[item.SelectedOption]; o.OnUpdate != nil {
		o.OnUpdate(o.Value)
	}
}

func (s *OptionsListScreen) moveSelection(delta int) {
	n := len(s.Items)
	i := s.selected
	if i < 0 && delta < 0 {
		i = n
	}
	for range n {
		i += delta
		if i >= n {
			i = 0
			s.visibleStart = 0
		} else if i < 0 {
			i = n - 1
			s.visibleStart = 0
		}
		if s.selectable(i) {
			s.selected = i
			s.syncSelected()
			s.scrollTo(i)
			return
		}
	}
}

func (s *OptionsListScreen) scrollTo(index int) {
	page := s.Rows.PageSize()
	visible, before := 0, 0
	for i := range s.Items {
		if s.Items[i].IsVisible() {
			if i < index {
				before++
			}
			visible++
		}
	}
	if visible <= page {
		s.visibleStart = 0
		return
	}
	target := max(0, before-max(1, page/4))
	start, seen := 0, 0
	if target > 0 {
		for i := range s.Items {
			if s.Items[i].IsVisible() {
				if seen == target {
					start = i
					break
				}
				seen++
			}
		}
	}
	maxStart, fromEnd := 0, 0
	for i := len(s.Items) - 1; i >= 0; i-- {
		if s.Items[i].IsVisible() {
			fromEnd++
			if fromEnd == page {
				maxStart = i
				break
			}
		}
	}
	s.visibleStart = min(start, maxStart)
}
