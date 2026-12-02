package gabagool

import (
	"errors"
	"time"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/constants"
	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool/internal"
	"github.com/veandco/go-sdl2/sdl"
)

// ListOptions configures the behavior and appearance of a List component.
type ListOptions struct {
	Title             string     // Header text displayed at the top
	Items             []MenuItem // Items to display in the list
	SelectedIndex     int        // Initially selected item index
	VisibleStartIndex int        // First visible item index (for scroll position restoration)
	MaxVisibleItems   int        // Maximum items visible at once (auto-calculated if 0)

	ShowImages bool // Display item images on the right side

	InitialMultiSelectMode bool // Start in multi-select mode
	DisableBackButton      bool // Prevent B button from closing the list

	HelpTitle    string   // Title for the help overlay
	HelpText     []string // Lines of help text
	HelpExitText string   // Text shown at bottom of help overlay

	Margins         internal.Padding    // Screen edge margins
	ItemSpacing     int32               // Vertical spacing between items
	UseSmallTitle   bool                // Use smaller font for title
	TitleAlign      constants.TextAlign // Title text alignment
	TitleSpacing    int32               // Space between title and list items
	FooterText      string              // Deprecated: use FooterHelpItems
	FooterColor     sdl.Color           // Footer text color
	FooterHelpItems []FooterHelpItem    // Button hints shown in footer
	StatusBar       StatusBarOptions    // Status icons in top-right corner

	ScrollSpeed     float32 // Pixels per frame for text scrolling
	ScrollPauseTime int     // Milliseconds to pause at scroll boundaries

	InputDelay               time.Duration           // Debounce delay between inputs
	MultiSelectButton        constants.VirtualButton // Button to toggle multi-select mode
	MultiSelectConfirmButton constants.VirtualButton // Button to confirm multi-select (default: Start)
	ReorderButton            constants.VirtualButton // Button to enter reorder mode
	ActionButton             constants.VirtualButton // Primary action button (triggers ListActionTriggered)
	SecondaryActionButton    constants.VirtualButton // Secondary action (triggers ListActionSecondaryTriggered)
	TertiaryActionButton     constants.VirtualButton // Tertiary action (triggers ListActionTertiaryTriggered)
	HelpButton               constants.VirtualButton // Button to show help overlay
	SelectAllButton          constants.VirtualButton // Button to select all items
	DeselectAllButton        constants.VirtualButton // Button to deselect all items

	EmptyMessage      string    // Message shown when Items is empty
	EmptyMessageColor sdl.Color // Color for empty message

	OnSelect  func(index int, item *MenuItem) // Called when selection changes
	OnReorder func(from, to int)              // Called when items are reordered
	OnL1      func(selectedIndex int) int     // Custom handler for L1 button
	OnR1      func(selectedIndex int) int     // Custom handler for R1 button
}

// DefaultListOptions returns a ListOptions with sensible defaults for the given title and items.
func DefaultListOptions(title string, items []MenuItem) ListOptions {
	return ListOptions{
		Title:                    title,
		Items:                    items,
		SelectedIndex:            0,
		MaxVisibleItems:          9,
		Margins:                  internal.UniformPadding(20),
		TitleAlign:               constants.TextAlignLeft,
		TitleSpacing:             constants.DefaultTitleSpacing,
		FooterColor:              sdl.Color{R: 180, G: 180, B: 180, A: 255},
		ScrollSpeed:              4.0,
		ScrollPauseTime:          1250,
		InputDelay:               constants.DefaultInputDelay,
		MultiSelectButton:        constants.VirtualButtonUnassigned,
		MultiSelectConfirmButton: constants.VirtualButtonStart,
		ReorderButton:            constants.VirtualButtonUnassigned,
		ActionButton:             constants.VirtualButtonUnassigned,
		SecondaryActionButton:    constants.VirtualButtonUnassigned,
		TertiaryActionButton:     constants.VirtualButtonUnassigned,
		HelpButton:               constants.VirtualButtonUnassigned,
		SelectAllButton:          constants.VirtualButtonUnassigned,
		DeselectAllButton:        constants.VirtualButtonUnassigned,
		EmptyMessage:             "No items available",
		EmptyMessageColor:        sdl.Color{R: 255, G: 255, B: 255, A: 255},
		StatusBar:                DefaultStatusBarOptions(),
	}
}

// List displays a scrollable, selectable list of items with optional multi-select and reorder modes.
// Returns the selected items and the action that was taken. Returns ErrCancelled if the user backs out.
func List(options ListOptions) (*ListResult, error) {
	s := NewListScreen(options)
	if err := Run(s); err != nil && !errors.Is(err, ErrQuit) {
		return nil, err
	}
	return s.Result()
}
