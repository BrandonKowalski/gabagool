package gabagool

import (
	"fmt"
	"sync/atomic"

	"github.com/BrandonKowalski/gabagool/v3/pkg/gabagool/constants"
)

type OptionType int

const (
	OptionTypeStandard OptionType = iota
	OptionTypeKeyboard
	OptionTypeClickable
	OptionTypeColorPicker // New option type for the color picker
)

// Option represents a single option for a menu item.
// DisplayName is the text that will be displayed to the user.
// Value is the value that will be returned when the option is submitted.
// Type controls the option's behavior. There are four types:
//   - Standard: A standard option that will be displayed to the user.
//   - Keyboard: A keyboard option that will be displayed to the user.
//   - Clickable: A clickable option that will be displayed to the user.
//   - ColorPicker: A color picker for selecting colors.
//
// KeyboardPrompt is the text that will be displayed to the user when the option is a keyboard option.
// For ColorPicker type, Value should be an sdl.Color.
type Option struct {
	DisplayName    string
	Value          interface{}
	Type           OptionType
	KeyboardPrompt string
	KeyboardLayout KeyboardLayout // Layout to use for keyboard input (default: KeyboardLayoutGeneral)
	URLShortcuts   []URLShortcut  // Custom shortcuts for URL keyboard (up to 10, only used when KeyboardLayout is KeyboardLayoutURL)
	Masked         bool
	OnUpdate       func(newValue interface{})
}

type OptionListSettings struct {
	InitialSelectedIndex  int
	VisibleStartIndex     int
	DisableBackButton     bool
	UseSmallTitle         bool
	FooterHelpItems       []FooterHelpItem
	HelpExitText          string
	ActionButton          constants.VirtualButton
	SecondaryActionButton constants.VirtualButton
	ConfirmButton         constants.VirtualButton // Default: VirtualButtonStart
	StatusBar             StatusBarOptions
	ListPickerButton      constants.VirtualButton // Button to show a list picker for standard options
	FooterFor             func(items []ItemWithOptions, selected int) []FooterHelpItem
}

// ItemWithOptions represents a menu item with multiple choices.
// Item is the menu item itself.
// Options is the list of options for the menu item.
// SelectedOption is the index of the currently selected option.
// Visible is an optional function that determines if the item should be shown.
// If nil, the item is always visible.
// VisibleWhen is an atomic bool that can be toggled dynamically (e.g., by another option's OnUpdate).
// If set, it takes precedence over Visible.
type ItemWithOptions struct {
	Item           MenuItem
	Options        []Option
	SelectedOption int
	Visible        func() bool  // nil = always visible
	VisibleWhen    *atomic.Bool // if set, takes precedence over Visible
}

func (iow *ItemWithOptions) Value() interface{} {
	if iow.Options[iow.SelectedOption].Value == nil {
		return ""
	}

	return fmt.Sprintf("%s", iow.Options[iow.SelectedOption].Value)
}

// IsVisible returns whether the item should be displayed.
// If VisibleWhen is set, it takes precedence.
// Otherwise, returns true if Visible is nil or if Visible() returns true.
func (iow *ItemWithOptions) IsVisible() bool {
	if iow.VisibleWhen != nil {
		return iow.VisibleWhen.Load()
	}
	if iow.Visible == nil {
		return true
	}
	return iow.Visible()
}

// OptionsListResult represents the return value of the OptionsList function.
// Items is the entire list of menu items.
// Selected is the index of the selected item.
// VisibleStartIndex is the index of the first visible item in the list.
// Action is the action taken when exiting (Selected, Triggered, SecondaryTriggered, or Confirmed).
type OptionsListResult struct {
	Items             []ItemWithOptions
	Selected          int
	VisibleStartIndex int
	Action            ListAction
}

// OptionsList presents a list of options to the user.
// This blocks until a selection is made or the user cancels.
func OptionsList(title string, listOptions OptionListSettings, items []ItemWithOptions) (*OptionsListResult, error) {
	s := NewOptionsListScreen(title, listOptions, items)
	return s.finish(Run(s))
}
