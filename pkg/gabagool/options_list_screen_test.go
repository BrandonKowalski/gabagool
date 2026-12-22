package gabagool

import (
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/ui"
	"github.com/veandco/go-sdl2/sdl"
)

type olHarness struct {
	t   *testing.T
	s   *OptionsListScreen
	now time.Time
}

func onOff() []Option {
	return []Option{{DisplayName: "Off", Value: "off"}, {DisplayName: "On", Value: "on"}}
}

func olItems(n int) []ItemWithOptions {
	items := make([]ItemWithOptions, n)
	for i := range items {
		items[i] = ItemWithOptions{Item: MenuItem{Text: fmt.Sprintf("Item %d", i)}, Options: onOff()}
	}
	return items
}

func hidden() *atomic.Bool {
	return &atomic.Bool{}
}

func newOLHarness(t *testing.T, settings OptionListSettings, items []ItemWithOptions) *olHarness {
	t.Helper()
	useTestUI(t)
	h := &olHarness{t: t, now: time.Unix(1000, 0)}
	h.s = NewOptionsListScreen("Settings", settings, items)
	h.s.now = func() time.Time { return h.now }
	h.s.keyboard = func(string, string, KeyboardLayout, []URLShortcut) (*KeyboardResult, error) {
		t.Fatal("unexpected keyboard")
		return nil, nil
	}
	h.s.list = func(ListOptions) (*ListResult, error) {
		t.Fatal("unexpected list")
		return nil, nil
	}
	h.frame()
	return h
}

func (h *olHarness) frame() {
	h.s.Tick(testFrame)
	root := h.s.Root()
	root.Layout(sdl.FRect{W: 640, H: 480})
	root.Update(testFrame)
}

func (h *olHarness) press(b constants.VirtualButton) Outcome {
	h.now = h.now.Add(constants.DefaultInputDelay)
	o := h.s.HandleInput(ui.Event{Button: b, Pressed: true})
	h.s.HandleInput(ui.Event{Button: b})
	h.frame()
	return o
}

func (h *olHarness) repeat(b constants.VirtualButton) Outcome {
	o := h.s.HandleInput(ui.Event{Button: b, Pressed: true, Repeat: true})
	h.frame()
	return o
}

func TestColorPickerLayout(t *testing.T) {
	p := NewHexColorPicker(nil)
	p.Layout(sdl.FRect{W: 640, H: 480})
	if p.Size != 384 || p.CellSize != 64 || p.X != 320 || p.Y != 240 {
		t.Fatalf("size %d cell %d x %d y %d", p.Size, p.CellSize, p.X, p.Y)
	}
	p.Layout(sdl.FRect{X: 20, Y: 73, W: 600, H: 331})
	if p.Size != 265 || p.CellSize != 44 || p.X != 320 || p.Y != 239 {
		t.Fatalf("size %d cell %d x %d y %d", p.Size, p.CellSize, p.X, p.Y)
	}
}

func TestColorPickerHandleInput(t *testing.T) {
	p := NewHexColorPicker(nil)
	press := func(b constants.VirtualButton) bool {
		return p.HandleInput(ui.Event{Button: b, Pressed: true})
	}
	if !press(constants.VirtualButtonLeft) || p.SelectedIndex != 24 {
		t.Fatalf("left %d", p.SelectedIndex)
	}
	if !press(constants.VirtualButtonDown) || p.SelectedIndex != 4 {
		t.Fatalf("down %d", p.SelectedIndex)
	}
	if !press(constants.VirtualButtonUp) || p.SelectedIndex != 24 {
		t.Fatalf("up %d", p.SelectedIndex)
	}
	if !press(constants.VirtualButtonRight) || p.SelectedIndex != 0 {
		t.Fatalf("right %d", p.SelectedIndex)
	}
	if p.HandleInput(ui.Event{Button: constants.VirtualButtonRight, Pressed: true, Repeat: true}) || p.SelectedIndex != 0 {
		t.Fatalf("repeat %d", p.SelectedIndex)
	}
	if press(constants.VirtualButtonA) {
		t.Fatal("A handled")
	}
}

func TestOptionsListSkipsHiddenItems(t *testing.T) {
	items := olItems(4)
	items[1].VisibleWhen = hidden()
	h := newOLHarness(t, OptionListSettings{}, items)
	h.press(constants.VirtualButtonDown)
	if h.s.selected != 2 || !h.s.Items[2].Item.Selected || h.s.Items[0].Item.Selected {
		t.Fatalf("down selected %d", h.s.selected)
	}
	h.press(constants.VirtualButtonUp)
	h.press(constants.VirtualButtonUp)
	if h.s.selected != 3 {
		t.Fatalf("up selected %d", h.s.selected)
	}
	if len(h.s.Rows.Rows) != 3 || h.s.Rows.Focused != 2 {
		t.Fatalf("rows %d focused %d", len(h.s.Rows.Rows), h.s.Rows.Focused)
	}
}

func TestOptionsListVisibleWhenFromOnUpdate(t *testing.T) {
	items := olItems(3)
	shown := hidden()
	first := &atomic.Bool{}
	first.Store(true)
	items[0].VisibleWhen = first
	items[1].VisibleWhen = shown
	for j := range items[0].Options {
		items[0].Options[j].OnUpdate = func(v interface{}) { shown.Store(v == "on") }
	}
	h := newOLHarness(t, OptionListSettings{}, items)
	if len(h.s.Rows.Rows) != 2 {
		t.Fatalf("rows %d", len(h.s.Rows.Rows))
	}
	h.press(constants.VirtualButtonRight)
	if len(h.s.Rows.Rows) != 3 {
		t.Fatalf("rows %d", len(h.s.Rows.Rows))
	}
	first.Store(false)
	h.frame()
	if h.s.Rows.Focused != -1 {
		t.Fatalf("focused %d", h.s.Rows.Focused)
	}
	h.press(constants.VirtualButtonDown)
	if h.s.selected != 1 || h.s.Rows.Focused != 0 {
		t.Fatalf("selected %d focused %d", h.s.selected, h.s.Rows.Focused)
	}
}

func TestOptionsListAllHidden(t *testing.T) {
	items := olItems(3)
	for i := range items {
		items[i].VisibleWhen = hidden()
	}
	h := newOLHarness(t, OptionListSettings{}, items)
	done := make(chan struct{})
	go func() {
		h.s.HandleInput(ui.Event{Button: constants.VirtualButtonDown, Pressed: true})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("down looped forever")
	}
	if len(h.s.Rows.Rows) != 0 {
		t.Fatalf("rows %d", len(h.s.Rows.Rows))
	}
}

func TestOptionsListCycle(t *testing.T) {
	items := olItems(2)
	items[0].Options = append(items[0].Options, Option{DisplayName: "Auto", Value: "auto"})
	var got []interface{}
	for j := range items[0].Options {
		items[0].Options[j].OnUpdate = func(v interface{}) { got = append(got, v) }
	}
	items[1].Options = []Option{{DisplayName: "Run", Value: "run", Type: OptionTypeClickable, OnUpdate: func(v interface{}) { got = append(got, v) }}}
	h := newOLHarness(t, OptionListSettings{}, items)
	h.press(constants.VirtualButtonLeft)
	if items[0].SelectedOption != 2 {
		t.Fatalf("left option %d", items[0].SelectedOption)
	}
	h.press(constants.VirtualButtonRight)
	if items[0].SelectedOption != 0 {
		t.Fatalf("right option %d", items[0].SelectedOption)
	}
	if len(got) != 2 || got[0] != "auto" || got[1] != "off" {
		t.Fatalf("updates %v", got)
	}
	h.press(constants.VirtualButtonDown)
	h.press(constants.VirtualButtonLeft)
	if items[1].SelectedOption != 0 || len(got) != 2 {
		t.Fatalf("clickable cycled: %d %v", items[1].SelectedOption, got)
	}
}

func TestOptionsListActions(t *testing.T) {
	cases := []struct {
		name     string
		settings OptionListSettings
		clicky   bool
		button   constants.VirtualButton
		action   ListAction
		err      error
		done     bool
	}{
		{"start", OptionListSettings{}, false, constants.VirtualButtonStart, ListActionConfirmed, nil, true},
		{"action", OptionListSettings{ActionButton: constants.VirtualButtonX}, false, constants.VirtualButtonX, ListActionTriggered, nil, true},
		{"secondary", OptionListSettings{SecondaryActionButton: constants.VirtualButtonY}, false, constants.VirtualButtonY, ListActionSecondaryTriggered, nil, true},
		{"clickable", OptionListSettings{}, true, constants.VirtualButtonA, ListActionSelected, nil, true},
		{"action on a", OptionListSettings{ActionButton: constants.VirtualButtonA}, false, constants.VirtualButtonA, ListActionTriggered, nil, true},
		{"clickable with action on a", OptionListSettings{ActionButton: constants.VirtualButtonA}, true, constants.VirtualButtonA, ListActionSelected, nil, true},
		{"a without action", OptionListSettings{}, false, constants.VirtualButtonA, 0, nil, false},
		{"back", OptionListSettings{}, false, constants.VirtualButtonB, 0, ErrCancelled, true},
		{"back disabled", OptionListSettings{DisableBackButton: true}, false, constants.VirtualButtonB, 0, nil, false},
		{"menu", OptionListSettings{}, false, constants.VirtualButtonMenu, 0, nil, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			items := olItems(3)
			if c.clicky {
				items[1].Options = []Option{{DisplayName: "Run", Type: OptionTypeClickable}}
			}
			h := newOLHarness(t, c.settings, items)
			h.press(constants.VirtualButtonDown)
			o := h.press(c.button)
			if o.Done != c.done || o.Err != nil {
				t.Fatalf("outcome %+v", o)
			}
			res, err := h.s.Result()
			if !errors.Is(err, c.err) {
				t.Fatalf("err %v", err)
			}
			if c.err != nil {
				if res != nil {
					t.Fatalf("res %+v", res)
				}
				return
			}
			want := -1
			if c.done {
				want = 1
			}
			if res.Selected != want || res.Action != c.action {
				t.Fatalf("res %+v", res)
			}
		})
	}
}

func TestOptionsListKeyboardOption(t *testing.T) {
	var got []interface{}
	opt := Option{DisplayName: "old", Value: "old", Type: OptionTypeKeyboard, KeyboardPrompt: "old", Masked: true,
		KeyboardLayout: KeyboardLayoutURL, URLShortcuts: []URLShortcut{{Value: ".com"}},
		OnUpdate: func(v interface{}) { got = append(got, v) }}
	items := []ItemWithOptions{{Item: MenuItem{Text: "Name"}, Options: []Option{opt}}}
	h := newOLHarness(t, OptionListSettings{HelpExitText: "Close"}, items)
	var calls int
	h.s.keyboard = func(initial, exit string, layout KeyboardLayout, shortcuts []URLShortcut) (*KeyboardResult, error) {
		calls++
		if initial != "old" || exit != "Close" || layout != KeyboardLayoutURL || len(shortcuts) != 1 {
			t.Fatalf("keyboard %q %q %v %v", initial, exit, layout, shortcuts)
		}
		return &KeyboardResult{Text: "abc"}, nil
	}
	h.press(constants.VirtualButtonA)
	o := items[0].Options[0]
	if calls != 1 || o.DisplayName != "abc" || o.Value != "abc" || o.KeyboardPrompt != "abc" || !o.Masked ||
		o.KeyboardLayout != KeyboardLayoutURL || len(o.URLShortcuts) != 1 || o.OnUpdate == nil {
		t.Fatalf("option %+v", o)
	}
	if len(got) != 1 || got[0] != "abc" {
		t.Fatalf("updates %v", got)
	}
	h.s.keyboard = func(string, string, KeyboardLayout, []URLShortcut) (*KeyboardResult, error) {
		return nil, ErrCancelled
	}
	h.press(constants.VirtualButtonA)
	if o := items[0].Options[0]; o.DisplayName != "abc" || o.Value != "abc" || len(got) != 1 {
		t.Fatalf("cancel changed option %+v %v", o, got)
	}
}

func TestOptionsListListPicker(t *testing.T) {
	var got []interface{}
	items := []ItemWithOptions{{Item: MenuItem{Text: "Language"}, Options: []Option{
		{DisplayName: "English", Value: "en"},
		{DisplayName: "Francais", Value: "fr"},
		{DisplayName: "Deutsch", Value: "de", OnUpdate: func(v interface{}) { got = append(got, v) }},
	}}}
	items[0].SelectedOption = 1
	h := newOLHarness(t, OptionListSettings{ListPickerButton: constants.VirtualButtonA}, items)
	var seen ListOptions
	h.s.list = func(opts ListOptions) (*ListResult, error) {
		seen = opts
		return &ListResult{Selected: []int{2}}, nil
	}
	h.press(constants.VirtualButtonA)
	if seen.Title != "Language" || !seen.UseSmallTitle || seen.SelectedIndex != 1 || len(seen.Items) != 3 ||
		len(seen.FooterHelpItems) != 2 || seen.FooterHelpItems[0].ButtonName != "B" || seen.FooterHelpItems[1].HelpText != "Select" {
		t.Fatalf("list opts %+v", seen)
	}
	if items[0].SelectedOption != 2 || len(got) != 1 || got[0] != "de" {
		t.Fatalf("option %d updates %v", items[0].SelectedOption, got)
	}
}

func TestOptionsListListPickerKeyboard(t *testing.T) {
	var got []interface{}
	items := []ItemWithOptions{{Item: MenuItem{Text: "Server"}, Options: []Option{
		{DisplayName: "Default", Value: "default"},
		{DisplayName: "Custom", Value: "", Type: OptionTypeKeyboard, KeyboardPrompt: "host", OnUpdate: func(v interface{}) { got = append(got, v) }},
	}}}
	h := newOLHarness(t, OptionListSettings{ListPickerButton: constants.VirtualButtonX}, items)
	h.s.list = func(ListOptions) (*ListResult, error) { return &ListResult{Selected: []int{1}}, nil }
	text := ""
	h.s.keyboard = func(initial, _ string, _ KeyboardLayout, _ []URLShortcut) (*KeyboardResult, error) {
		if initial != "host" {
			t.Fatalf("initial %q", initial)
		}
		return &KeyboardResult{Text: text}, nil
	}
	h.press(constants.VirtualButtonX)
	if items[0].SelectedOption != 0 || items[0].Options[1].DisplayName != "Custom" || len(got) != 0 {
		t.Fatalf("empty text applied %+v %v", items[0], got)
	}
	text = "example.org"
	h.press(constants.VirtualButtonX)
	o := items[0].Options[1]
	if items[0].SelectedOption != 1 || o.DisplayName != "example.org" || o.Value != "example.org" || len(got) != 1 || got[0] != "example.org" {
		t.Fatalf("option %+v %v", o, got)
	}
}

func TestOptionsListColorPicker(t *testing.T) {
	var got []interface{}
	start := sdl.Color{R: 0, G: 128, B: 128, A: 255}
	items := []ItemWithOptions{{Item: MenuItem{Text: "Accent"}, Options: []Option{
		{DisplayName: "Teal", Value: start, Type: OptionTypeColorPicker, OnUpdate: func(v interface{}) { got = append(got, v) }},
	}}}
	h := newOLHarness(t, OptionListSettings{}, items)
	h.press(constants.VirtualButtonA)
	if h.s.picker != 0 {
		t.Fatalf("picker %d", h.s.picker)
	}
	h.repeat(constants.VirtualButtonRight)
	if len(got) != 0 {
		t.Fatalf("repeat moved %v", got)
	}
	h.press(constants.VirtualButtonRight)
	next := sdl.Color{R: 128, G: 128, B: 0, A: 255}
	if len(got) != 1 || got[0] != next || items[0].Options[0].Value != start {
		t.Fatalf("updates %v value %v", got, items[0].Options[0].Value)
	}
	h.press(constants.VirtualButtonA)
	o := items[0].Options[0]
	if h.s.picker != -1 || o.Value != next || o.DisplayName != "#808000" || len(got) != 2 {
		t.Fatalf("picker %d option %+v %v", h.s.picker, o, got)
	}
	h.press(constants.VirtualButtonA)
	h.press(constants.VirtualButtonRight)
	h.press(constants.VirtualButtonB)
	if o := items[0].Options[0]; h.s.picker != -1 || o.Value != next || o.DisplayName != "#808000" {
		t.Fatalf("B applied: picker %d option %+v", h.s.picker, o)
	}
	if r := h.s.Rows.Rows[0]; r.Value != "#808000" || r.Swatch == nil || *r.Swatch != next {
		t.Fatalf("row %+v", r)
	}
}

func TestOptionsListColorPickerDefaults(t *testing.T) {
	items := []ItemWithOptions{{Item: MenuItem{Text: "Accent"}, Options: []Option{{Type: OptionTypeColorPicker}}}}
	h := newOLHarness(t, OptionListSettings{}, items)
	white := sdl.Color{R: 255, G: 255, B: 255, A: 255}
	if items[0].Options[0].Value != white {
		t.Fatalf("value %v", items[0].Options[0].Value)
	}
	if r := h.s.Rows.Rows[0]; r.Value != "#FFFFFF" || r.Swatch == nil || *r.Swatch != white {
		t.Fatalf("row %+v", r)
	}
}

func TestOptionsListDebounce(t *testing.T) {
	h := newOLHarness(t, OptionListSettings{}, olItems(5))
	h.s.HandleInput(ui.Event{Button: constants.VirtualButtonDown, Pressed: true})
	h.now = h.now.Add(constants.DefaultInputDelay / 2)
	h.s.HandleInput(ui.Event{Button: constants.VirtualButtonDown, Pressed: true})
	if h.s.selected != 1 {
		t.Fatalf("selected %d", h.s.selected)
	}
	h.s.HandleInput(ui.Event{Button: constants.VirtualButtonDown, Pressed: true, Repeat: true})
	if h.s.selected != 2 {
		t.Fatalf("repeat selected %d", h.s.selected)
	}
}

func TestOptionsListMasked(t *testing.T) {
	items := []ItemWithOptions{{Item: MenuItem{Text: "Password"}, Options: []Option{
		{DisplayName: "pässword", Value: "pässword", Type: OptionTypeKeyboard, Masked: true},
	}}}
	h := newOLHarness(t, OptionListSettings{}, items)
	if v := h.s.Rows.Rows[0].Value; v != strings.Repeat("*", 8) {
		t.Fatalf("value %q", v)
	}
}

func TestOptionsListInitialSelection(t *testing.T) {
	items := olItems(4)
	items[0].VisibleWhen = hidden()
	items[2].Item.Selected = true
	items[2].VisibleWhen = hidden()
	h := newOLHarness(t, OptionListSettings{}, items)
	if h.s.selected != 1 || !items[1].Item.Selected || items[2].Item.Selected {
		t.Fatalf("selected %d", h.s.selected)
	}
	items = olItems(5)
	h = newOLHarness(t, OptionListSettings{InitialSelectedIndex: 3, VisibleStartIndex: 2}, items)
	if h.s.selected != 3 || !items[3].Item.Selected || items[0].Item.Selected || h.s.visibleStart != 2 {
		t.Fatalf("selected %d start %d", h.s.selected, h.s.visibleStart)
	}
	h = newOLHarness(t, OptionListSettings{InitialSelectedIndex: 9, VisibleStartIndex: 9}, olItems(5))
	if h.s.selected != 0 || h.s.visibleStart != 0 {
		t.Fatalf("selected %d start %d", h.s.selected, h.s.visibleStart)
	}
}

func TestOptionsListScroll(t *testing.T) {
	h := newOLHarness(t, OptionListSettings{}, olItems(20))
	page := h.s.Rows.PageSize()
	if page < 2 || page >= 20 {
		t.Fatalf("page %d", page)
	}
	context := max(1, page/4)
	for i := 0; i < page+2; i++ {
		h.press(constants.VirtualButtonDown)
	}
	if want := page + 2 - context; h.s.visibleStart != want || h.s.Rows.First != want {
		t.Fatalf("start %d first %d want %d", h.s.visibleStart, h.s.Rows.First, want)
	}
	h.press(constants.VirtualButtonUp)
	for i := 0; i < page+1; i++ {
		h.press(constants.VirtualButtonUp)
	}
	h.press(constants.VirtualButtonUp)
	if h.s.selected != 19 || h.s.visibleStart != 20-page {
		t.Fatalf("selected %d start %d", h.s.selected, h.s.visibleStart)
	}
	h.press(constants.VirtualButtonDown)
	if h.s.selected != 0 || h.s.visibleStart != 0 {
		t.Fatalf("wrap selected %d start %d", h.s.selected, h.s.visibleStart)
	}
}

func TestOptionsListFinish(t *testing.T) {
	items := olItems(3)
	h := newOLHarness(t, OptionListSettings{}, items)
	h.press(constants.VirtualButtonDown)
	res, err := h.s.finish(ErrQuit)
	if err != nil || res == nil || res.Selected != -1 || res.Action != ListActionSelected || len(res.Items) != 3 || &res.Items[0] != &items[0] {
		t.Fatalf("res %+v err %v", res, err)
	}
	boom := errors.New("boom")
	if res, err := h.s.finish(boom); res != nil || err != boom {
		t.Fatalf("res %+v err %v", res, err)
	}
}

func TestOptionsListQuitInNestedKeyboard(t *testing.T) {
	useRunWindow(t)
	items := []ItemWithOptions{{Item: MenuItem{Text: "Name"}, Options: []Option{
		{DisplayName: "x", Value: "x", Type: OptionTypeKeyboard},
	}}}
	s := NewOptionsListScreen("Settings", OptionListSettings{}, items)
	called := false
	s.keyboard = func(string, string, KeyboardLayout, []URLShortcut) (*KeyboardResult, error) {
		called = true
		pushQuit()
		if err := Run(newProbe(time.Second)); err != ErrQuit {
			t.Errorf("nested err %v", err)
		}
		return nil, ErrCancelled
	}
	sdl.PushEvent(keyEvent(sdl.K_a, true))
	res, err := s.finish(Run(s))
	if !called {
		t.Fatal("keyboard not opened")
	}
	if err != nil || res == nil || res.Selected != -1 || res.Action != ListActionSelected {
		t.Fatalf("res %+v err %v", res, err)
	}
	if items[0].Options[0].DisplayName != "x" {
		t.Fatalf("option %+v", items[0].Options[0])
	}
}

type framedScreen struct {
	*OptionsListScreen
	frames int
}

func (f *framedScreen) Tick(dt time.Duration) Outcome {
	f.frames++
	return Outcome{Done: f.frames > 2}
}

func TestOptionsListDrawsListAndPicker(t *testing.T) {
	useRunWindow(t)
	items := olItems(3)
	items[1].Options = []Option{{DisplayName: "Teal", Value: sdl.Color{R: 0, G: 128, B: 128, A: 255}, Type: OptionTypeColorPicker}}
	s := NewOptionsListScreen("Settings", OptionListSettings{FooterHelpItems: []FooterHelpItem{{ButtonName: "B", HelpText: "Back"}}}, items)
	if err := Run(&framedScreen{OptionsListScreen: s}); err != nil {
		t.Fatal(err)
	}
	s.moveSelection(1)
	s.HandleInput(ui.Event{Button: constants.VirtualButtonA, Pressed: true})
	if s.picker != 1 {
		t.Fatalf("picker %d", s.picker)
	}
	if err := Run(&framedScreen{OptionsListScreen: s}); err != nil {
		t.Fatal(err)
	}
}

func TestOptionsListRevealsInitialSelection(t *testing.T) {
	h := newOLHarness(t, OptionListSettings{InitialSelectedIndex: 15}, olItems(20))
	page := h.s.Rows.PageSize()
	if h.s.visibleStart > 15 || 15 >= h.s.visibleStart+page || h.s.Rows.First != h.s.visibleStart {
		t.Fatalf("start %d first %d page %d", h.s.visibleStart, h.s.Rows.First, page)
	}
	h = newOLHarness(t, OptionListSettings{InitialSelectedIndex: 15, VisibleStartIndex: 13}, olItems(20))
	if h.s.visibleStart != 13 || h.s.Rows.First != 13 {
		t.Fatalf("consistent start changed: %d first %d", h.s.visibleStart, h.s.Rows.First)
	}
	h = newOLHarness(t, OptionListSettings{InitialSelectedIndex: 2, VisibleStartIndex: 10}, olItems(20))
	if h.s.visibleStart > 2 {
		t.Fatalf("start %d", h.s.visibleStart)
	}
}

func TestColorPickerSelectColorResets(t *testing.T) {
	p := NewHexColorPicker(nil)
	p.SelectedIndex = 12
	p.selectColor(sdl.Color{R: 1, G: 2, B: 3, A: 255})
	if p.SelectedIndex != 0 {
		t.Fatalf("index %d", p.SelectedIndex)
	}
	items := []ItemWithOptions{
		{Item: MenuItem{Text: "A"}, Options: []Option{{Value: sdl.Color{R: 0, G: 128, B: 128, A: 255}, Type: OptionTypeColorPicker}}},
		{Item: MenuItem{Text: "B"}, Options: []Option{{Value: sdl.Color{R: 1, G: 2, B: 3, A: 255}, Type: OptionTypeColorPicker}}},
	}
	h := newOLHarness(t, OptionListSettings{}, items)
	h.press(constants.VirtualButtonA)
	h.press(constants.VirtualButtonRight)
	h.press(constants.VirtualButtonB)
	h.press(constants.VirtualButtonDown)
	h.press(constants.VirtualButtonA)
	if h.s.picker != 1 || h.s.colorPicker.SelectedIndex != 0 {
		t.Fatalf("picker %d index %d", h.s.picker, h.s.colorPicker.SelectedIndex)
	}
}

func TestOptionsListPickerHidesFooter(t *testing.T) {
	pickerY := func(footer []FooterHelpItem) (int32, int32) {
		items := []ItemWithOptions{{Item: MenuItem{Text: "Accent"}, Options: []Option{{Type: OptionTypeColorPicker}}}}
		h := newOLHarness(t, OptionListSettings{FooterHelpItems: footer}, items)
		h.press(constants.VirtualButtonA)
		return h.s.colorPicker.Y, h.s.colorPicker.Size
	}
	y1, s1 := pickerY([]FooterHelpItem{{ButtonName: "B", HelpText: "Back"}})
	y2, s2 := pickerY(nil)
	if y1 != y2 || s1 != s2 {
		t.Fatalf("with footer y %d size %d, without y %d size %d", y1, s1, y2, s2)
	}
}

func olGrouped() []ItemWithOptions {
	header := func(text string) ItemWithOptions {
		return ItemWithOptions{Item: MenuItem{Text: text, Header: true}}
	}
	row := func(text string) ItemWithOptions {
		return ItemWithOptions{Item: MenuItem{Text: text}, Options: onOff()}
	}
	return []ItemWithOptions{header("A"), row("x"), header("B"), row("y")}
}

func TestOptionsListStartsOnFirstRowNotHeader(t *testing.T) {
	useTestUI(t)
	items := olGrouped()
	s := NewOptionsListScreen("Settings", OptionListSettings{}, items)
	if s.selected != 1 || !items[1].Item.Selected || items[0].Item.Selected {
		t.Fatalf("selected %d", s.selected)
	}
}

func TestOptionsListDownSkipsHeaders(t *testing.T) {
	h := newOLHarness(t, OptionListSettings{}, olGrouped())
	h.press(constants.VirtualButtonDown)
	if h.s.selected != 3 {
		t.Fatalf("selected %d", h.s.selected)
	}
	h.press(constants.VirtualButtonDown)
	if h.s.selected != 1 {
		t.Fatalf("wrap selected %d", h.s.selected)
	}
}

func TestOptionsListUpSkipsHeaders(t *testing.T) {
	h := newOLHarness(t, OptionListSettings{InitialSelectedIndex: 3}, olGrouped())
	h.press(constants.VirtualButtonUp)
	if h.s.selected != 1 {
		t.Fatalf("selected %d", h.s.selected)
	}
	h.press(constants.VirtualButtonUp)
	if h.s.selected != 3 {
		t.Fatalf("wrap selected %d", h.s.selected)
	}
}

func TestOptionsListInitialIndexOnHeaderMovesToNextRow(t *testing.T) {
	h := newOLHarness(t, OptionListSettings{InitialSelectedIndex: 2}, olGrouped())
	if h.s.selected != 3 {
		t.Fatalf("selected %d", h.s.selected)
	}
}

func TestOptionsListRowsMarkHeaders(t *testing.T) {
	h := newOLHarness(t, OptionListSettings{}, olGrouped())
	h.s.syncRows()
	r := h.s.Rows.Rows
	if !r[0].Header || !r[2].Header || r[1].Header || r[3].Header {
		t.Fatalf("rows %+v", r)
	}
}

func TestOptionsListHeadersOnly(t *testing.T) {
	items := []ItemWithOptions{{Item: MenuItem{Text: "A", Header: true}}, {Item: MenuItem{Text: "B", Header: true}}}
	h := newOLHarness(t, OptionListSettings{InitialSelectedIndex: 1}, items)
	for _, b := range []constants.VirtualButton{constants.VirtualButtonDown, constants.VirtualButtonUp,
		constants.VirtualButtonLeft, constants.VirtualButtonA, constants.VirtualButtonStart} {
		if o := h.press(b); o.Done {
			t.Fatalf("done on %v", b)
		}
	}
	if h.s.selected != -1 || h.s.Rows.Focused != -1 || items[0].Item.Selected || items[1].Item.Selected {
		t.Fatalf("selected %d focused %d", h.s.selected, h.s.Rows.Focused)
	}
}

func cursorFooter(items []ItemWithOptions, selected int) []FooterHelpItem {
	if selected == 1 {
		return []FooterHelpItem{{ButtonName: "A"}}
	}
	return []FooterHelpItem{{ButtonName: "B"}}
}

func TestOptionsListFooterFollowsCursor(t *testing.T) {
	h := newOLHarness(t, OptionListSettings{FooterFor: cursorFooter}, olGrouped())
	if h.s.Footer.Items[0].ButtonName != "A" || !h.s.Footer.CenterSingle {
		t.Fatalf("footer %+v", h.s.Footer.Items)
	}
	h.press(constants.VirtualButtonDown)
	if h.s.Footer.Items[0].ButtonName != "B" {
		t.Fatalf("footer %+v", h.s.Footer.Items)
	}
	h.repeat(constants.VirtualButtonDown)
	if h.s.Footer.Items[0].ButtonName != "A" {
		t.Fatalf("repeat footer %+v", h.s.Footer.Items)
	}
}

func TestOptionsListWithoutFooterForKeepsStaticFooter(t *testing.T) {
	static := []FooterHelpItem{{ButtonName: "B", HelpText: "Back"}, {ButtonName: "A", HelpText: "Select"}}
	h := newOLHarness(t, OptionListSettings{FooterHelpItems: static}, olGrouped())
	h.press(constants.VirtualButtonDown)
	if len(h.s.Footer.Items) != 2 || h.s.Footer.Items[0].ButtonName != "B" || h.s.Footer.Items[1].ButtonName != "A" || h.s.Footer.CenterSingle {
		t.Fatalf("footer %+v", h.s.Footer.Items)
	}
}
